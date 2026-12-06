package domain

import (
	"testing"
	"time"

	"XrayForge/internal/jsonx"
)

func parseValue(t *testing.T, src string) jsonx.Value {
	t.Helper()
	v, err := jsonx.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if obj, ok := v.(*jsonx.Object); ok {
		return obj.Keys[0].Value
	}
	return v
}

func TestPortListFormsAndInvalid(t *testing.T) {
	cases := []struct {
		src    string
		ranges int
		ok     bool
	}{
		{`443`, 1, true},
		{`"443"`, 1, true},
		{`"8000-8010"`, 1, true},
		{`"80,443,8000-8010"`, 3, true},
		{`["443"]`, 0, false},
		{`"0"`, 1, true},
		{`"9000-8000"`, 1, true},
		{`70000`, 1, true}, // 数字形态由 encoding/json 解到 uint32，Xray 不检查上界
		{`"70000"`, 0, false},
		{`1.5`, 0, false},
	}
	for _, tc := range cases {
		got, err := ParsePortList(parseValue(t, tc.src))
		if tc.ok && (err != nil || len(got.Ranges) != tc.ranges) {
			t.Errorf("%s: ranges=%v err=%v", tc.src, got.Ranges, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("%s 应失败", tc.src)
		}
	}
}

func TestStringAndNetworkListForms(t *testing.T) {
	list, err := ParseStringList(parseValue(t, `["a","b"]`))
	if err != nil || len(list.Values) != 2 {
		t.Fatalf("array: %v %v", list.Values, err)
	}
	list, err = ParseStringList(parseValue(t, `"a,b"`))
	if err != nil || len(list.Values) != 2 {
		t.Fatalf("csv: %v %v", list.Values, err)
	}
	if _, err := ParseStringList(parseValue(t, `[1]`)); err == nil {
		t.Error("非字符串数组应失败")
	}
	networks, err := ParseNetworkList(parseValue(t, `"tcp,udp"`))
	if err != nil || len(networks.Networks) != 2 {
		t.Fatalf("networks: %v %v", networks.Networks, err)
	}
	if _, err := ParseNetworkList(parseValue(t, `"quic"`)); err == nil {
		t.Error("quic 不是 NetworkList 的合法网络")
	}
}

func TestValidXrayUUIDMatchesUpstreamLooseParser(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		{"", false},
		{"abc", true}, // Xray 会派生 UUID
		{"12345678-1234-1234-1234-123456789012", true},
		{"12345678123412341234123456789012", true},
		{"12345678-1234-1234-1234-12345678901", false},
		{"12345678-1234-1234-1234-1234567890123", false},
		{"zzzzzzzz-zzzz-zzzz-zzzz-zzzzzzzzzzzz", false},
		{"12345678-1234-1234-1234-123456789012-extra-long", false},
	}
	for _, tc := range cases {
		if got := ValidXrayUUID(tc.value); got != tc.want {
			t.Errorf("ValidXrayUUID(%q) = %v, want %v", tc.value, got, tc.want)
		}
	}
}

func TestCursorPathsAndForking(t *testing.T) {
	root := &Cursor{}
	inbounds := root.Field("inbounds")
	first := inbounds.Index(0)
	if got := first.Field("settings").Field("decryption").String(); got != "$.inbounds[0].settings.decryption" {
		t.Fatalf("path = %s", got)
	}
	if got := inbounds.Index(1).Field("tag").String(); got != "$.inbounds[1].tag" {
		t.Fatalf("fork path = %s", got)
	}
	if root.String() != "$" {
		t.Fatalf("root = %s", root.String())
	}
}

func TestDurationAndAddress(t *testing.T) {
	d, err := ParseDuration(parseValue(t, `"30s"`))
	if err != nil || d.D != 30*time.Second {
		t.Fatalf("duration=%v err=%v", d.D, err)
	}
	if _, err := ParseDuration(parseValue(t, `30`)); err == nil {
		t.Error("数字时长应拒绝")
	}
	a, err := ParseAddress(parseValue(t, `"/dev/shm/socket,0666"`))
	if err != nil || a.Address == "" {
		t.Fatalf("unix socket 形态不应被地址解析拒绝: %v", err)
	}
}
