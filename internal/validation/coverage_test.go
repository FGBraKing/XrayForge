package validation

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var errorCodeRe = regexp.MustCompile(`^(?:structure|field|semantic|reference|version|xray)\.[a-z_]+$`)

// examplePair 记录每个错误码的「触发侧」与「不触发侧」断言所在测试函数。
type examplePair struct{ trigger, negative string }

var codeExamples = map[string]examplePair{
	"structure.syntax":                 {"TestStructureSyntaxBothExamples", "TestStructureSyntaxBothExamples"},
	"structure.type_mismatch":          {"TestStructuralTypeMismatchHasBothExamples", "TestStructuralTypeMismatchHasBothExamples"},
	"structure.not_object":             {"TestStructuralNotObjectHasBothExamples", "TestStructuralNotObjectHasBothExamples"},
	"structure.unknown_protocol":       {"TestUnknownVersusUnsupportedProtocol", "TestUnknownVersusUnsupportedProtocol"},
	"structure.removed_section":        {"TestRemovedSectionTriggers", "TestRemovedSectionTriggers"},
	"structure.duplicate_key":          {"TestDuplicateKeyWarnings", "TestErrorCodesHaveNegativeExamples"},
	"structure.duplicate_key_ci":       {"TestDuplicateKeyWarnings", "TestErrorCodesHaveNegativeExamples"},
	"structure.inbound_port_required":  {"TestInboundPortRequiredHasBothExamples", "TestInboundPortRequiredHasBothExamples"},
	"field.required":                   {"TestRequiredDecryptionAndPath", "TestErrorCodesHaveNegativeExamples"},
	"field.enum":                       {"TestFieldRequiredEnumRangePattern", "TestErrorCodesHaveNegativeExamples"},
	"field.enum_fallback":              {"TestEnumFallbackWarnings", "TestErrorCodesHaveNegativeExamples"},
	"field.range":                      {"TestFieldRequiredEnumRangePattern", "TestErrorCodesHaveNegativeExamples"},
	"field.pattern":                    {"TestFieldRequiredEnumRangePattern", "TestFieldRequiredEnumRangePattern"},
	"field.condition":                  {"TestFieldRequiredEnumRangePattern", "TestShadowsocksConditionalRequired"},
	"field.type_mismatch":              {"TestFieldTypeMismatchHasBothExamples", "TestFieldTypeMismatchHasBothExamples"},
	"semantic.duplicate_tag":           {"TestDowngradeAppliesToSemanticErrors", "TestErrorCodesHaveNegativeExamples"},
	"semantic.port_conflict":           {"TestPortConflictAndUnixSocketExcluded", "TestPortConflictAndUnixSocketExcluded"},
	"semantic.target_conflict":         {"TestRoutingTargetBalancerAndSelectorRules", "TestErrorCodesHaveNegativeExamples"},
	"semantic.inactive_stream_setting": {"TestStreamCompatibilityRulesBothExamples", "TestStreamCompatibilityRulesBothExamples"},
	"semantic.reality_network":         {"TestStreamRealityNetworkRuleBothExamples", "TestStreamRealityNetworkRuleBothExamples"},
	"reference.unknown_inbound_tag":    {"TestReferenceUnknownTagsInRawRouting", "TestErrorCodesHaveNegativeExamples"},
	"reference.unknown_outbound_tag":   {"TestReferenceUnknownTagsInRawRouting", "TestErrorCodesHaveNegativeExamples"},
	"reference.unknown_balancer_tag":   {"TestRoutingTargetBalancerAndSelectorRules", "TestErrorCodesHaveNegativeExamples"},
	"reference.empty_selector":         {"TestRoutingTargetBalancerAndSelectorRules", "TestBalancerSelectorUsesPrefixMatch"},
	"reference.dangling_dns_tag":       {"TestDanglingDNSTagBothExamples", "TestDanglingDNSTagBothExamples"},
	"version.binary_mismatch":          {"TestDowngradeOnlyFieldAndSemantic", "TestBinaryMismatchHasBothExamples"},
	"version.unsupported_field":        {"TestVersionBoundIssueHasBothExamples", "TestVersionUnsupportedFieldHasBothExamples"},
}

// xray.* 由 xray.Runner 产生，validation 只做 NativeResult → Issue 映射：
// 触发侧断言在 native_test.go，OK（不触发）侧由 internal/xray/runner_test.go
// 的 TestCheckBranchesAndCleanup 与 TestNativeSkippedOnStructuralError 覆盖。
var xrayWhitelist = map[string]bool{
	"xray.config_rejected": true,
	"xray.env_missing":     true,
	"xray.unavailable":     true,
	"xray.timeout":         true,
	"xray.unknown_result":  true,
}

func stringLiteralsIn(files []string) (map[string]bool, error) {
	codes := make(map[string]bool)
	for _, path := range files {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err == nil && errorCodeRe.MatchString(s) {
				codes[s] = true
			}
			return true
		})
	}
	return codes, nil
}

func goFilesIn(dir string, tests bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") != tests {
			continue
		}
		paths = append(paths, filepath.Join(dir, name))
	}
	sort.Strings(paths)
	return paths, nil
}

// testLiterals 以测试函数为单位收集错误码字面量，用于确认断言确实写在指定函数里。
func testLiterals(dir string) (map[string]map[string]bool, error) {
	files, err := goFilesIn(dir, true)
	if err != nil {
		return nil, err
	}
	out := make(map[string]map[string]bool)
	for _, path := range files {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !strings.HasPrefix(fn.Name.Name, "Test") || fn.Body == nil {
				continue
			}
			lits := make(map[string]bool)
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				s, err := strconv.Unquote(lit.Value)
				if err == nil && errorCodeRe.MatchString(s) {
					lits[s] = true
				}
				return true
			})
			out[fn.Name.Name] = lits
		}
	}
	return out, nil
}

func implementedCodes(dir string) ([]string, error) {
	files, err := goFilesIn(dir, false)
	if err != nil {
		return nil, err
	}
	codes, err := stringLiteralsIn(files)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(codes))
	for code := range codes {
		out = append(out, code)
	}
	sort.Strings(out)
	return out, nil
}

func TestErrorCodeExamplesCovered(t *testing.T) {
	codes, err := implementedCodes(".")
	if err != nil {
		t.Fatal(err)
	}
	funcs, err := testLiterals(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range codes {
		if xrayWhitelist[code] {
			if _, ok := funcs["TestNativeResultCodesAndSeverities"][code]; !ok {
				t.Errorf("%s 在白名单中，但 native_test.go 未断言该码", code)
			}
			continue
		}
		pair, ok := codeExamples[code]
		if !ok {
			t.Errorf("已实现错误码 %s 未登记正反例测试函数", code)
			continue
		}
		for side, name := range map[string]string{"触发侧": pair.trigger, "不触发侧": pair.negative} {
			lits, exists := funcs[name]
			if !exists {
				t.Errorf("%s 的%s测试函数 %s 不存在", code, side, name)
				continue
			}
			if !lits[code] {
				t.Errorf("%s 的%s测试函数 %s 未断言该码", code, side, name)
			}
		}
	}
	if len(codes) < 28 {
		t.Errorf("实现错误码只有 %d 个，守护覆盖面可能退化: %v", len(codes), codes)
	}
}

// TestErrorCodeCatalogMatchesImplementation 确保设计目录覆盖全部已实现的错误码。
func TestErrorCodeCatalogMatchesImplementation(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "design", "validation.md"))
	if err != nil {
		t.Skipf("设计文档不存在: %v", err)
	}
	section := string(data)
	start := strings.Index(section, "## 3. 错误码")
	if start < 0 {
		t.Fatal("设计文档缺少 §3 错误码")
	}
	section = section[start:]
	if end := strings.Index(section, "\n## 4."); end >= 0 {
		section = section[:end]
	}
	catalog := make(map[string]bool)
	for _, m := range regexp.MustCompile("`([a-z]+\\.[a-z_]+)`").FindAllStringSubmatch(section, -1) {
		catalog[m[1]] = true
	}
	codes, err := implementedCodes(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range codes {
		if !catalog[code] {
			t.Errorf("设计目录 §3 缺少已实现错误码 %s", code)
		}
	}
}
