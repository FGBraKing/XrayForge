package arch_test

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "XrayForge"

type packageInfo struct {
	ImportPath string
	Dir        string
	Imports    []string
}

func TestDependencyRules(t *testing.T) {
	pkgs := listPackages(t)
	internal := make(map[string]bool, len(pkgs))
	for _, p := range pkgs {
		if strings.HasPrefix(p.ImportPath, modulePath+"/internal/") {
			internal[p.ImportPath] = true
		}
	}

	wantPresent := []string{"app", "domain", "jsonx", "logging", "serialization", "storage", "tui", "validation", "xray"}
	for _, name := range wantPresent {
		if !internal[modulePath+"/internal/"+name] {
			t.Errorf("必需包 internal/%s 不存在", name)
		}
	}

	for _, p := range pkgs {
		layer, ok := internalLayer(p.ImportPath)
		if !ok || layer == "arch" {
			continue
		}
		var deps []string
		for _, imp := range p.Imports {
			if internal[imp] {
				depLayer, _ := internalLayer(imp)
				if depLayer == layer {
					continue
				}
				deps = append(deps, depLayer)
			}
		}
		sort.Strings(deps)

		allowed := allowedInternalDeps(layer)
		for _, dep := range deps {
			if !allowed[dep] {
				t.Errorf("%s 不允许依赖 internal/%s（实际内部依赖: %v）", p.ImportPath, dep, deps)
			}
		}
	}
}

func TestNoMutablePackageLevelState(t *testing.T) {
	pkgs := listPackages(t)
	for _, p := range pkgs {
		if !strings.HasPrefix(p.ImportPath, modulePath+"/internal/") || strings.HasSuffix(p.ImportPath, "/arch") {
			continue
		}
		entries, err := filepath.Glob(filepath.Join(p.Dir, "*.go"))
		if err != nil {
			t.Fatalf("读取 %s 目录失败: %v", p.Dir, err)
		}
		for _, file := range entries {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, file, nil, 0)
			if err != nil {
				t.Fatalf("解析 %s 失败: %v", file, err)
			}
			for _, violation := range mutableGlobals(fset, f) {
				t.Errorf("%s: %s", file, violation)
			}
		}
	}
}

func TestMutableGlobalDetectionCatchesViolations(t *testing.T) {
	const src = `package sample

var badMap = map[string]int{}
var badSlice []string
var badChan chan int
var badFunc func()
var badFuncLit = func() {}
var goodErr error
var goodRegexp *regexp.Regexp
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, 0)
	if err != nil {
		t.Fatalf("解析内联样本失败: %v", err)
	}
	got := mutableGlobals(fset, f)
	want := []string{"badMap", "badSlice", "badChan", "badFunc", "badFuncLit"}
	if len(got) != len(want) {
		t.Fatalf("检测到 %d 处违规，期望 %d 处：%v", len(got), len(want), got)
	}
	for i, name := range want {
		if !strings.Contains(got[i], name) {
			t.Errorf("第 %d 条违规应包含 %s，实际为 %q", i, name, got[i])
		}
	}
}

func allowedInternalDeps(layer string) map[string]bool {
	allow := func(names ...string) map[string]bool {
		m := make(map[string]bool, len(names))
		for _, n := range names {
			m[n] = true
		}
		return m
	}
	switch layer {
	case "domain":
		return allow("jsonx")
	case "serialization", "validation":
		return allow("domain", "jsonx")
	case "xray", "storage", "logging":
		return allow()
	case "app":
		return allow("domain", "serialization", "validation", "xray", "storage", "jsonx")
	case "tui":
		// 表现层不得直接读写文件、调用 Xray、操作值树或调用序列化。
		return allow("app", "domain", "validation")
	default:
		return nil
	}
}

func internalLayer(importPath string) (string, bool) {
	prefix := modulePath + "/internal/"
	if !strings.HasPrefix(importPath, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(importPath, prefix)
	if rest == "" {
		return "", false
	}
	return strings.Split(rest, "/")[0], true
}

func listPackages(t *testing.T) []packageInfo {
	t.Helper()
	root := moduleRoot(t)
	cmd := exec.Command("go", "list", "-json", "./internal/...")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list 失败: %v\n%s", err, stderr.String())
	}

	var pkgs []packageInfo
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p packageInfo
		if err := dec.Decode(&p); err != nil {
			t.Fatalf("解析 go list 输出失败: %v", err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	cmd := exec.Command("go", "env", "GOMOD")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go env GOMOD 失败: %v", err)
	}
	gomod := strings.TrimSpace(string(out))
	if gomod == "" || gomod == os.DevNull {
		t.Fatal("当前不在 Go module 内")
	}
	return filepath.Dir(gomod)
}

func mutableGlobals(fset *token.FileSet, f *ast.File) []string {
	var violations []string
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range value.Names {
				if name.Name == "_" {
					continue
				}
				if value.Type != nil {
					if isMutableType(value.Type) && !isWhitelistedType(value.Type) {
						violations = append(violations, formatPos(fset, name.Pos())+" 包级可变类型变量 "+name.Name)
					}
					continue
				}
				if i < len(value.Values) && isMutableValue(value.Values[i]) {
					violations = append(violations, formatPos(fset, name.Pos())+" 包级可变值 "+name.Name)
				}
			}
		}
	}
	return violations
}

func isMutableType(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.MapType, *ast.ChanType, *ast.FuncType:
		return true
	case *ast.ArrayType:
		return t.Len == nil
	default:
		return false
	}
}

func isMutableValue(expr ast.Expr) bool {
	switch v := expr.(type) {
	case *ast.CompositeLit:
		return isMutableType(v.Type)
	case *ast.FuncLit:
		return true
	case *ast.CallExpr:
		if ident, ok := v.Fun.(*ast.Ident); ok && ident.Name == "make" && len(v.Args) > 0 {
			return isMutableType(v.Args[0])
		}
	}
	return false
}

func isWhitelistedType(expr ast.Expr) bool {
	switch typeString(expr) {
	case "error", "*regexp.Regexp", "*domain.TypeSpec":
		return true
	default:
		return false
	}
}

func typeString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		if pkg, ok := t.X.(*ast.Ident); ok {
			return pkg.Name + "." + t.Sel.Name
		}
	case *ast.StarExpr:
		return "*" + typeString(t.X)
	}
	return ""
}

func formatPos(fset *token.FileSet, pos token.Pos) string {
	p := fset.Position(pos)
	return filepath.Base(p.Filename) + ":" + strconv.Itoa(p.Line)
}
