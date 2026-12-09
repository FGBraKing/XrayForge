package arch_test

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	mdLinkRe     = regexp.MustCompile(`\]\(([^)]*)\)`)
	inlineCodeRe = regexp.MustCompile("`[^`]*`")
)

// docLink 是从 Markdown 中提取的一条链接，line 用于报错定位。
type docLink struct {
	target string
	line   int
}

// extractDocLinks 提取 Markdown 链接目标，跳过围栏代码块与行内代码。
func extractDocLinks(content string) []docLink {
	var links []docLink
	inFence := false
	for i, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		visible := inlineCodeRe.ReplaceAllString(line, "")
		for _, m := range mdLinkRe.FindAllStringSubmatch(visible, -1) {
			links = append(links, docLink{target: strings.TrimSpace(m[1]), line: i + 1})
		}
	}
	return links
}

// linkPath 剥离链接目标中的标题、锚点与 URL 转义，得到用于定位文件的路径。
func linkPath(target string) string {
	if strings.HasPrefix(target, "<") {
		if end := strings.Index(target, ">"); end >= 0 {
			target = target[1:end]
		}
	}
	if i := strings.IndexAny(target, " \t"); i >= 0 {
		target = target[:i]
	}
	if i := strings.Index(target, "#"); i >= 0 {
		target = target[:i]
	}
	if decoded, err := url.PathUnescape(target); err == nil {
		target = decoded
	}
	return target
}

func isExternalLink(target string) bool {
	return target == "" || strings.HasPrefix(target, "#") ||
		strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") ||
		strings.HasPrefix(target, "//")
}

func isAbsoluteLink(target string) bool {
	return filepath.IsAbs(target) || strings.HasPrefix(target, "/")
}

// plansLinkViolations 返回指向 docs/plans/ 的链接，格式为 "文件:行: 目标"。
func plansLinkViolations(path, content string) []string {
	var out []string
	for _, link := range extractDocLinks(content) {
		if strings.Contains(linkPath(link.target), "plans/") {
			out = append(out, fmt.Sprintf("%s:%d: %s", path, link.line, link.target))
		}
	}
	return out
}

// brokenLinkViolations 返回目标不存在的相对链接。
func brokenLinkViolations(root, path, content string) []string {
	var out []string
	for _, link := range extractDocLinks(content) {
		target := linkPath(link.target)
		if isExternalLink(link.target) || target == "" || isAbsoluteLink(target) {
			continue
		}
		full := filepath.Join(root, filepath.Dir(path), target)
		rel, err := filepath.Rel(root, full)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			out = append(out, fmt.Sprintf("%s:%d: %s（越出仓库根）", path, link.line, link.target))
			continue
		}
		if _, err := os.Stat(full); err != nil {
			out = append(out, fmt.Sprintf("%s:%d: %s（解析为 %s）", path, link.line, link.target, full))
		}
	}
	return out
}

// formalDocFiles 返回 docs/ 下除 plans/ 外的全部 Markdown，路径相对仓库根。
func formalDocFiles(t *testing.T) []string {
	t.Helper()
	root := moduleRoot(t)
	plansDir := filepath.Join(root, "docs", "plans")
	var files []string
	err := filepath.WalkDir(filepath.Join(root, "docs"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == plansDir {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".md") {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 docs 失败: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("守护覆盖不完整：docs 下未找到正式 Markdown")
	}
	return files
}

func readDoc(t *testing.T, root, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", path, err)
	}
	return string(data)
}

// TestNoFormalDocLinksIntoPlans 断言正式文档不得链接到 docs/plans/ 下的临时计划。
func TestNoFormalDocLinksIntoPlans(t *testing.T) {
	root := moduleRoot(t)
	var checked int
	for _, path := range formalDocFiles(t) {
		for _, violation := range plansLinkViolations(path, readDoc(t, root, path)) {
			t.Error(violation)
		}
		checked += len(extractDocLinks(readDoc(t, root, path)))
	}
	if checked == 0 {
		t.Fatal("守护覆盖不完整：未提取到任何 Markdown 链接")
	}
	t.Logf("守护覆盖：正式文档 %d 份，链接 %d 条", len(formalDocFiles(t)), checked)
}

// TestRelativeDocLinksResolve 断言正式文档中的相对链接目标存在（剥离锚点后）。
func TestRelativeDocLinksResolve(t *testing.T) {
	root := moduleRoot(t)
	var checked int
	for _, path := range formalDocFiles(t) {
		content := readDoc(t, root, path)
		if violations := brokenLinkViolations(root, path, content); len(violations) > 0 {
			for _, violation := range violations {
				t.Error(violation)
			}
		}
		for _, link := range extractDocLinks(content) {
			if !isExternalLink(link.target) && !isAbsoluteLink(linkPath(link.target)) {
				checked++
			}
		}
	}
	if checked == 0 {
		t.Fatal("守护覆盖不完整：未提取到任何相对链接")
	}
	t.Logf("守护覆盖：相对链接 %d 条", checked)
}

// TestDocLinkGuardCatchesViolations 以内联样例自检守护逻辑本身：
// 指向 plans 的链接与不存在的相对链接都必须被判失败，代码块与合法链接不得误报。
func TestDocLinkGuardCatchesViolations(t *testing.T) {
	t.Run("指向临时计划的链接被判失败", func(t *testing.T) {
		content := "见 [临时计划](../plans/2026-12-09-debt-disposition.md)。\n"
		got := plansLinkViolations("docs/test.md", content)
		if len(got) != 1 {
			t.Fatalf("应判 1 处违规，实际 %d: %v", len(got), got)
		}
		if !strings.Contains(got[0], "docs/test.md:1") {
			t.Errorf("违规定位错误: %q", got[0])
		}
	})

	t.Run("不存在的相对链接被判失败", func(t *testing.T) {
		root := t.TempDir()
		content := "见 [缺失](./no-such-file.md)。\n"
		got := brokenLinkViolations(root, "docs/test.md", content)
		if len(got) != 1 {
			t.Fatalf("应判 1 处违规，实际 %d: %v", len(got), got)
		}
	})

	t.Run("代码块与合法链接不误报", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "docs", "ok.md"), []byte("# ok\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		content := "[正常](./ok.md#标题)\n\n`[行内](../plans/x.md)`\n\n```md\n[围栏](../plans/y.md)\n```\n"
		if got := plansLinkViolations("docs/test.md", content); len(got) != 0 {
			t.Errorf("代码块中的链接不应被扫描: %v", got)
		}
		if got := brokenLinkViolations(root, "docs/test.md", content); len(got) != 0 {
			t.Errorf("合法链接不应被误报: %v", got)
		}
	})

	t.Run("锚点剥离后仍解析到真实文件", func(t *testing.T) {
		got := linkPath("../test.md#8-文档一致性检查")
		if got != "../test.md" {
			t.Errorf("锚点剥离错误: %q", got)
		}
	})
}
