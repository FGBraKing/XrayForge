package app

import (
	"bytes"
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
	"XrayForge/internal/validation"
	"XrayForge/internal/xray"
)

const zeroTemplateUUID = "00000000-0000-0000-0000-000000000000"

func TestBuiltinTemplatesDeclaredAndSanitized(t *testing.T) {
	tpls := ListTemplates()
	if len(tpls) != 28 {
		t.Fatalf("模板数量 = %d，期望 28", len(tpls))
	}
	clients, servers := 0, 0
	seen := map[string]bool{}
	uuidPattern := regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	blocked := []string{"{{", "/path/to/", "your password", "1.2.3.4", "love@example.com"}
	for _, tpl := range tpls {
		if tpl.ID == "" || seen[tpl.ID] {
			t.Fatalf("模板 ID 为空或重复: %q", tpl.ID)
		}
		seen[tpl.ID] = true
		if strings.HasSuffix(tpl.ID, "-server") {
			servers++
			if !strings.HasSuffix(tpl.Name, "服务端") || tpl.File != tpl.ID+".jsonc" {
				t.Errorf("服务端模板 %s 名称或文件名不符: %+v", tpl.ID, tpl)
			}
		} else {
			clients++
		}
		if !strings.HasPrefix(tpl.Source, templateSourceBase) || strings.Contains(tpl.Source, "reference") || tpl.File == "" {
			t.Fatalf("模板 %s 出处不是上游仓库 URL 或缺少嵌入文件名: %+v", tpl.ID, tpl)
		}
		text, err := TemplateText(tpl.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range blocked {
			if bytes.Contains(text, []byte(bad)) {
				t.Errorf("模板 %s 含未脱敏占位 %q", tpl.ID, bad)
			}
		}
		for _, id := range uuidPattern.FindAllString(string(text), -1) {
			if id != zeroTemplateUUID {
				t.Errorf("模板 %s 含非零 UUID %q", tpl.ID, id)
			}
		}
		if tpl.ID == "trojan-tls-client" && !bytes.Contains(text, []byte("CHANGE_ME")) {
			t.Error("Trojan 模板应含 CHANGE_ME 密码占位")
		}
	}
	if clients != 14 || servers != 14 {
		t.Fatalf("模板角色数量 = %d 客户端 / %d 服务端，期望各 14", clients, servers)
	}
	tpls[0].ID = "mutated"
	if ListTemplates()[0].ID == "mutated" {
		t.Fatal("ListTemplates 返回了声明表本身，调用方可污染内置数据")
	}
}

func TestBuiltinTemplatesRoundTrip(t *testing.T) {
	for _, tpl := range ListTemplates() {
		text, err := TemplateText(tpl.ID)
		if err != nil {
			t.Fatal(err)
		}
		v, err := jsonx.Parse(text)
		if err != nil {
			t.Fatalf("%s parse: %v", tpl.ID, err)
		}
		cfg, err := serialization.Decode(v)
		if err != nil {
			t.Fatalf("%s decode: %v", tpl.ID, err)
		}
		out, err := serialization.Encode(cfg)
		if err != nil {
			t.Fatalf("%s encode: %v", tpl.ID, err)
		}
		v2, err := jsonx.Parse(jsonx.Stringify(out))
		if err != nil {
			t.Fatalf("%s 二次 parse: %v", tpl.ID, err)
		}
		cfg2, err := serialization.Decode(v2)
		if err != nil {
			t.Fatalf("%s 二次 decode: %v", tpl.ID, err)
		}
		out2, err := serialization.Encode(cfg2)
		if err != nil {
			t.Fatalf("%s 二次 encode: %v", tpl.ID, err)
		}
		if !jsonx.Equal(v, out) || !jsonx.Equal(out, out2) {
			t.Errorf("%s 往返不等价", tpl.ID)
		}
	}
}

func TestBuiltinTemplatesPassNativeValidation(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制校验")
	}
	svc, _, _ := testConfigService(t)
	for _, tpl := range ListTemplates() {
		s, err := svc.CreateFromTemplate(tpl.Name, tpl.ID)
		if err != nil {
			t.Fatal(err)
		}
		s.SetNativeChecker(NewNativeAdapter(xray.NewRunner(bin)), validation.AlignedVersion)
		issues, err := s.ValidateAll(context.Background())
		if err != nil {
			t.Fatalf("%s ValidateAll: %v", tpl.ID, err)
		}
		for _, issue := range issues {
			if issue.Severity == validation.SeverityError {
				t.Errorf("%s 真实 Xray 出现 error: %#v", tpl.ID, issue)
			}
		}
	}
}

func TestCreateFromTemplateAndUnknownID(t *testing.T) {
	svc, _, _ := testConfigService(t)
	blank, err := svc.Create("空白配置")
	if err != nil || len(blank.Working.Inbounds) != 0 || len(blank.Working.Outbounds) != 0 {
		t.Fatalf("空白配置回退失败: session=%+v err=%v", blank, err)
	}
	for _, tpl := range ListTemplates() {
		s, err := svc.CreateFromTemplate(tpl.Name, tpl.ID)
		if err != nil {
			t.Fatalf("%s 创建失败: %v", tpl.ID, err)
		}
		if len(s.Working.Inbounds) == 0 || len(s.Working.Outbounds) == 0 {
			t.Errorf("%s 模板缺少 inbounds/outbounds", tpl.ID)
		}
		if s.Dirty {
			t.Errorf("%s 新会话应标记为未修改", tpl.ID)
		}
		if err := svc.Save(s); err != nil {
			t.Fatal(err)
		}
		loaded, err := svc.Load(s.ID)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := s.JSON()
		got, _ := loaded.JSON()
		if !bytes.Equal(want, got) {
			t.Errorf("%s 保存重载后内容不一致", tpl.ID)
		}
	}
	before, err := svc.List()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateFromTemplate("未知", "no-such-template"); err == nil {
		t.Fatal("未知模板 ID 应返回错误")
	}
	after, err := svc.List()
	if err != nil || len(before) != len(after) {
		t.Fatalf("未知模板不应落盘: before=%d after=%d err=%v", len(before), len(after), err)
	}
}
