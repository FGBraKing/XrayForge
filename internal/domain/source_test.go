package domain

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var (
	sourceJSONTagRe = regexp.MustCompile(`json:"([^"]*)"`)
	sourceAllRefsRe = regexp.MustCompile(`([\w./-]+\.go):(\d+)`)
)

// sourceRef 是 Source 中第一个位置的解析结果。出处守护只约束键定义所在的首行；
// 若 Source 还带后续行号（Build/约束逻辑），语义分层后应迁到 ConstraintSource。
type sourceRef struct {
	File string
	Line int
}

func parseSourceRef(src string) (sourceRef, error) {
	src = strings.TrimSpace(src)
	if src == "" {
		return sourceRef{}, fmt.Errorf("Source 为空")
	}
	idx := strings.IndexByte(src, ':')
	if idx < 0 {
		return sourceRef{}, fmt.Errorf("Source %q 缺少行号", src)
	}
	file := strings.TrimSpace(src[:idx])
	if !strings.HasSuffix(file, ".go") {
		return sourceRef{}, fmt.Errorf("Source %q 的文件部分不是 .go 路径", src)
	}
	rest := src[idx+1:]
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	if end == 0 {
		return sourceRef{}, fmt.Errorf("Source %q 缺少行号", src)
	}
	line, err := strconv.Atoi(rest[:end])
	if err != nil || line < 1 {
		return sourceRef{}, fmt.Errorf("Source %q 行号无效", src)
	}
	return sourceRef{File: filepath.ToSlash(file), Line: line}, nil
}

// normalizeJSONKey 去掉 ,omitempty 等选项，并统一驼峰/下划线拼写。
func normalizeJSONKey(s string) string {
	s, _, _ = strings.Cut(s, ",")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '_' || r == '-':
			continue
		case r >= 'A' && r <= 'Z':
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

func sourceLineKeys(line string) []string {
	matches := sourceJSONTagRe.FindAllStringSubmatch(line, -1)
	keys := make([]string, 0, len(matches))
	for _, m := range matches {
		keys = append(keys, normalizeJSONKey(m[1]))
	}
	return keys
}

type sourceReader func(file string, line int) (string, error)

func referenceSourceReader(root string) sourceReader {
	base, err := filepath.Abs(root)
	if err != nil {
		return func(string, int) (string, error) { return "", err }
	}
	return func(file string, line int) (string, error) {
		path, err := filepath.Abs(filepath.Join(base, filepath.FromSlash(file)))
		if err != nil {
			return "", err
		}
		if path != base && !strings.HasPrefix(path, base+string(os.PathSeparator)) {
			return "", fmt.Errorf("Source 路径 %q 越出 %s", file, base)
		}
		f, err := os.Open(path)
		if err != nil {
			return "", fmt.Errorf("打开 %s 失败: %w", file, err)
		}
		defer func() { _ = f.Close() }()
		scanner := bufio.NewScanner(f)
		for n := 1; scanner.Scan(); n++ {
			if n == line {
				return scanner.Text(), nil
			}
		}
		if err := scanner.Err(); err != nil {
			return "", fmt.Errorf("读取 %s 失败: %w", file, err)
		}
		return "", fmt.Errorf("%s:%d 超出文件范围", file, line)
	}
}

func checkSourceKey(src, name string, read sourceReader) error {
	ref, err := parseSourceRef(src)
	if err != nil {
		return err
	}
	line, err := read(ref.File, ref.Line)
	if err != nil {
		return err
	}
	want := normalizeJSONKey(name)
	for _, got := range sourceLineKeys(line) {
		if got == want {
			return nil
		}
	}
	return fmt.Errorf("%s:%d 不含 json:%q（实际内容 %q）",
		ref.File, ref.Line, name, strings.TrimSpace(line))
}

// checkConstraintSource 只校验每处引用的文件存在且行号在范围内，不要求含 json tag。
func checkConstraintSource(src string, read sourceReader) error {
	refs := sourceAllRefsRe.FindAllStringSubmatch(src, -1)
	if len(refs) == 0 {
		return fmt.Errorf("ConstraintSource %q 不含任何 .go:行号 引用", src)
	}
	for _, ref := range refs {
		line, err := strconv.Atoi(ref[2])
		if err != nil {
			return fmt.Errorf("ConstraintSource %q 行号无效: %w", src, err)
		}
		if _, err := read(ref[1], line); err != nil {
			return fmt.Errorf("ConstraintSource %q 的 %s:%d 无效: %w", src, ref[1], line, err)
		}
	}
	return nil
}

// referenceSnapshotRoot 从 reference/ 子目录读取版本常量，按版本而非目录名定位源码快照；
// 26.12.22 起版本常量在 common/version/version.go（Major/Minor/Patch），旧快照在
// core/core.go（Version_x/y/z）。同版本多个快照按目录序取第一个并记录日志。
func referenceSnapshotRoot(t *testing.T, want string) string {
	t.Helper()
	base := filepath.Join("..", "..", "reference")
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Skipf("reference 目录不存在: %v", err)
	}
	sources := []struct {
		path  string
		names [3]string
	}{
		{filepath.Join("common", "version", "version.go"), [3]string{"Major", "Minor", "Patch"}},
		{filepath.Join("core", "core.go"), [3]string{"Version_x", "Version_y", "Version_z"}},
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		root := filepath.Join(base, entry.Name())
		for _, src := range sources {
			data, err := os.ReadFile(filepath.Join(root, src.path))
			if err != nil {
				continue
			}
			var parts [3]string
			for i, name := range src.names {
				re := regexp.MustCompile(`(?m)^\s*` + name + `\s+byte\s*=\s*(\d+)\s*$`)
				match := re.FindSubmatch(data)
				if len(match) < 2 {
					break
				}
				parts[i] = string(match[1])
			}
			if parts[0] == "" || parts[1] == "" || parts[2] == "" {
				continue
			}
			if strings.Join(parts[:], ".") == want {
				t.Logf("版本 %s 使用源码快照 %s", want, root)
				return root
			}
			break
		}
	}
	t.Skipf("reference/ 下未找到版本 %s 的源码快照", want)
	return ""
}

func TestSourceProvenance(t *testing.T) {
	// 声明表 Source 以 26.12.22（对齐版本）的源码为准。
	root := referenceSnapshotRoot(t, "26.12.22")
	read := referenceSourceReader(root)

	specs := make([]*TypeSpec, 0, len(registry.m))
	for _, spec := range registry.m {
		specs = append(specs, spec)
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].TypeName < specs[j].TypeName })

	var checked, dispatched, constrained int
	for _, spec := range specs {
		for _, field := range spec.Fields() {
			if field.Kind == FieldKindDispatch {
				dispatched++
				if field.Source != "" || field.ConstraintSource != "" {
					t.Errorf("%s.%s 是非 JSON 键的分派槽位，不应有出处", spec.TypeName, field.Name)
				}
				continue
			}
			if field.Source == "" {
				t.Errorf("%s.%s 非分派槽位却无 Source（粗引用不允许）", spec.TypeName, field.Name)
				continue
			}
			checked++
			if err := checkSourceKey(field.Source, field.Name, read); err != nil {
				t.Errorf("%s.%s 的 Source %q 无效: %v", spec.TypeName, field.Name, field.Source, err)
			}
			if field.ConstraintSource != "" {
				constrained++
				if err := checkConstraintSource(field.ConstraintSource, read); err != nil {
					t.Errorf("%s.%s 的 ConstraintSource 无效: %v", spec.TypeName, field.Name, err)
				}
			}
		}
	}
	if checked == 0 || dispatched == 0 || constrained == 0 {
		t.Fatalf("守护覆盖不完整：Source %d、分派槽位 %d、ConstraintSource %d", checked, dispatched, constrained)
	}
	t.Logf("守护覆盖：Source %d、分派槽位 %d、ConstraintSource %d", checked, dispatched, constrained)
}

// TestSourceGuardCatchesViolations 用内联样例自检守护逻辑本身，参照
// internal/arch/arch_test.go:94 的写法：三类违规都必须被判失败。
func TestSourceGuardCatchesViolations(t *testing.T) {
	inline := map[int]string{
		10: "type Demo struct {",
		11: "\tTag string `json:\"tag\"`",
		12: "}",
		13: "\tSomeField string `json:\"some_field,omitempty\"`",
	}
	read := func(file string, line int) (string, error) {
		text, ok := inline[line]
		if !ok {
			return "", fmt.Errorf("demo.go:%d 不存在", line)
		}
		return text, nil
	}

	cases := []struct {
		name    string
		src     string
		wantErr string
	}{
		{"无行号", "infra/conf/demo.go", "缺少行号"},
		{"行号偏移", "infra/conf/demo.go:10", `json:"tag"`},
		{"指向非键定义", "infra/conf/demo.go:12", `json:"tag"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkSourceKey(tc.src, "tag", read)
			if err == nil {
				t.Fatalf("守护逻辑未判失败：Source %q", tc.src)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("错误信息 %q 应包含 %q", err.Error(), tc.wantErr)
			}
		})
	}

	t.Run("下划线与omitempty", func(t *testing.T) {
		if err := checkSourceKey("infra/conf/demo.go:13", "someField", read); err != nil {
			t.Errorf("合法的下划线/选项 tag 被误判: %v", err)
		}
	})

	t.Run("ConstraintSource 行号越界", func(t *testing.T) {
		if err := checkConstraintSource("infra/conf/demo.go:99", read); err == nil {
			t.Fatal("越界行号未被判失败")
		}
	})
	t.Run("ConstraintSource 多处引用", func(t *testing.T) {
		if err := checkConstraintSource("infra/conf/demo.go:11；逻辑见 demo.go:12", read); err != nil {
			t.Errorf("有效的约束引用被误判: %v", err)
		}
	})
}
