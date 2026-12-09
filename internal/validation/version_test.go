package validation

import (
	"strings"
	"testing"

	"XrayForge/internal/domain"
)

func TestVersionCompareParsesAndOrders(t *testing.T) {
	cases := []struct {
		in   string
		want [3]int
		ok   bool
	}{
		{"26.11.9", [3]int{26, 11, 9}, true},
		{"26.10.31", [3]int{26, 10, 31}, true},
		{"0.0.0", [3]int{}, true},
		{"26.11", [3]int{}, false},
		{"26.11.", [3]int{}, false},
		{"26.11.x", [3]int{}, false},
		{"26.-1.9", [3]int{}, false},
		{"26.11.9.1", [3]int{}, false},
		{"", [3]int{}, false},
	}
	for _, tc := range cases {
		got, ok := parseVersion(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("parseVersion(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
	older, _ := parseVersion("26.10.31")
	aligned, _ := parseVersion("26.11.9")
	patch, _ := parseVersion("26.11.10")
	minor, _ := parseVersion("26.9.1")
	if compareVersion(older, aligned) >= 0 || compareVersion(aligned, patch) >= 0 || compareVersion(minor, aligned) >= 0 {
		t.Fatalf("数值排序错误: 26.10.31 < 26.9.1 < 26.11.9 < 26.11.10 应成立")
	}
	if compareVersion(aligned, aligned) != 0 || compareVersion(patch, aligned) <= 0 {
		t.Fatal("相等与反向比较错误")
	}
}

func TestVersionBoundIssueHasBothExamples(t *testing.T) {
	sinceOnly := domain.FieldSpec{Name: "multiplex", Since: "26.11.9"}
	untilOnly := domain.FieldSpec{Name: "legacy", Until: "26.11.9"}
	cases := []struct {
		name        string
		field       domain.FieldSpec
		detected    string
		want        bool
		msgContains string
	}{
		{"Since 之前触发", sinceOnly, "26.10.31", true, "自 26.11.9 起才被支持"},
		{"Since 当版不触发", sinceOnly, "26.11.9", false, ""},
		{"Since 之后不触发", sinceOnly, "26.11.10", false, ""},
		{"Until 当版触发", untilOnly, "26.11.9", true, "自 26.11.9 起不再被支持"},
		{"Until 之前不触发", untilOnly, "26.10.31", false, ""},
		{"无边界不触发", domain.FieldSpec{Name: "plain"}, "26.10.31", false, ""},
		{"版本未知不触发", sinceOnly, "", false, ""},
		{"版本非法不触发", sinceOnly, "26.x.1", false, ""},
		{"Since 非法不触发", domain.FieldSpec{Name: "plain", Since: "v26"}, "26.10.31", false, ""},
		{"Until 非法但 Since 有效", domain.FieldSpec{Name: "plain", Since: "26.11.9", Until: "bad"}, "26.10.31", true, "自 26.11.9 起才被支持"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issue, ok := versionBoundIssue(tc.field, "$.outbounds[0].settings.multiplex", tc.detected)
			if ok != tc.want {
				t.Fatalf("触发 = %v, want %v: %#v", ok, tc.want, issue)
			}
			if !ok {
				return
			}
			if issue.Code != "version.unsupported_field" || issue.Severity != SeverityWarning || issue.Source != SourceVersion {
				t.Errorf("Issue 属性错误: %#v", issue)
			}
			if !strings.Contains(issue.Message, tc.detected) || !strings.Contains(issue.Message, tc.msgContains) {
				t.Errorf("消息 %q 应包含 %q 与 %q", issue.Message, tc.detected, tc.msgContains)
			}
		})
	}
}

func TestVersionUnsupportedFieldHasBothExamples(t *testing.T) {
	const src = `{"inbounds":[],"outbounds":[
	  {"protocol":"vless","settings":{"address":"example.com","port":443,"id":"00000000-0000-0000-0000-000000000000","encryption":"none","multiplex":{}}},
	  {"protocol":"vmess","settings":{"address":"example.com","port":443,"id":"00000000-0000-0000-0000-000000000000","multiplex":{}}},
	  {"protocol":"freedom","settings":{"firewall":[{"action":"block"}]}}
	]}`
	cfg := decodeCfg(t, src)
	wantPaths := []string{
		"$.outbounds[0].settings.multiplex",
		"$.outbounds[1].settings.multiplex",
		"$.outbounds[2].settings.firewall",
	}
	collect := func(issues []Issue) []string {
		var paths []string
		for _, issue := range issues {
			if issue.Code != "version.unsupported_field" {
				continue
			}
			paths = append(paths, issue.Path)
			if issue.Severity != SeverityWarning || issue.Source != SourceVersion || issue.Downgraded {
				t.Errorf("版本边界告警属性错误: %#v", issue)
			}
		}
		return paths
	}
	paths := collect(NewEngine().Validate(t.Context(), cfg, Options{DetectedVersion: "26.10.31"}))
	if len(paths) != len(wantPaths) {
		t.Fatalf("旧二进制应有 %d 条版本告警，实际 %v", len(wantPaths), paths)
	}
	for i, want := range wantPaths {
		if paths[i] != want {
			t.Errorf("path[%d] = %s, want %s", i, paths[i], want)
		}
	}
	for _, version := range []string{AlignedVersion, "26.11.10", "not-a-version", ""} {
		var issues []Issue
		if version == "" {
			issues = NewEngine().ValidateLocal(cfg)
		} else {
			issues = NewEngine().Validate(t.Context(), cfg, Options{DetectedVersion: version})
		}
		if got := collect(issues); len(got) != 0 {
			t.Errorf("版本 %q 不应告警，实际 %v", version, got)
		}
	}
	nullCfg := decodeCfg(t, `{"outbounds":[{"protocol":"vless","settings":{"multiplex":null}},{"protocol":"freedom","settings":{}}]}`)
	if got := collect(NewEngine().Validate(t.Context(), nullCfg, Options{DetectedVersion: "26.10.31"})); len(got) != 0 {
		t.Errorf("null 与未出现的字段不应告警，实际 %v", got)
	}
}
