package tui

import (
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/domain"
)

func openFieldNav(t *testing.T, cfg string) *App {
	t.Helper()
	session, err := (&app.ConfigService{}).ParseSession([]byte(cfg))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.SetSettingsService(&fakeSettingsView{})
	pressKey(a, "f3")
	if _, ok := a.stack[len(a.stack)-1].(*fieldNavScreen); !ok {
		t.Fatalf("F3 未打开字段导航: %T", a.stack[len(a.stack)-1])
	}
	return a
}

func focusNavField(t *testing.T, a *App, name string) *fieldNavScreen {
	t.Helper()
	nav := a.stack[len(a.stack)-1].(*fieldNavScreen)
	for i := 0; i < len(nav.entries); i++ {
		if nav.entries[i].spec.Name == name {
			nav.cursor = i
			return nav
		}
	}
	t.Fatalf("字段导航缺少 %q", name)
	return nil
}

func TestFieldNavDrillsIntoTypedStructAndList(t *testing.T) {
	a := openFieldNav(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none","clients":[{"id":"aaaaaaaabbbbccccddddeeeeffff0000"}]}}],"outbounds":[]}`)
	focusNavField(t, a, "inbounds")
	pressKey(a, "enter")
	list, ok := a.stack[len(a.stack)-1].(*fieldListScreen)
	if !ok || list.count() != 1 {
		t.Fatalf("未打开 inbounds 列表: %T", a.stack[len(a.stack)-1])
	}
	pressKey(a, "enter")
	focusNavField(t, a, "settings")
	pressKey(a, "enter")
	focusNavField(t, a, "vless")
	pressKey(a, "enter")
	if top := a.stack[len(a.stack)-1].(*fieldNavScreen); top.path != "$.inbounds[0].settings.vless" {
		t.Fatalf("字段路径 = %q", top.path)
	}
	focusNavField(t, a, "clients")
	pressKey(a, "enter")
	clients, ok := a.stack[len(a.stack)-1].(*fieldListScreen)
	if !ok || clients.count() != 1 {
		t.Fatalf("未打开 clients 列表: %T", a.stack[len(a.stack)-1])
	}
	if label := typedEntryLabel(clients.value.Index(0), clients.elem, false); label == "" || label == "（空条目）" {
		t.Fatalf("clients 标签 = %q", label)
	}
}

func TestFieldNavEnumAndGeneratorWriteValue(t *testing.T) {
	a := openFieldNav(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none","clients":[{"id":"aaaaaaaabbbbccccddddeeeeffff0000"}]}}],"outbounds":[]}`)
	focusNavField(t, a, "inbounds")
	pressKey(a, "enter")
	pressKey(a, "enter")
	focusNavField(t, a, "settings")
	pressKey(a, "enter")
	focusNavField(t, a, "vless")
	pressKey(a, "enter")
	focusNavField(t, a, "flow")
	pressKey(a, "f1")
	selectPickerValue(t, a, "xtls-rprx-vision")
	if got := a.session.Working.Inbounds[0].Settings.VLESS.Flow; got != "xtls-rprx-vision" {
		t.Fatalf("枚举写回 flow = %q", got)
	}

	focusNavField(t, a, "clients")
	pressKey(a, "enter")
	pressKey(a, "enter")
	focusNavField(t, a, "id")
	pressCtrl(a, 'n')
	if got := a.session.Working.Inbounds[0].Settings.VLESS.Clients[0].ID; got != "11112222-3333-4444-5555-666677778888" {
		t.Fatalf("生成写回 id = %q", got)
	}
	if !strings.Contains(a.message, "xray") {
		t.Fatalf("生成提示 = %q", a.message)
	}
}

func TestFieldListAddEditDeleteReorder(t *testing.T) {
	a := openFieldNav(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none","clients":[
		{"id":"aaaaaaaabbbbccccddddeeeeffff0000","email":"one@example.com"},
		{"id":"11112222333344445555666677778888","email":"two@example.com"}]}}],"outbounds":[]}`)
	focusNavField(t, a, "inbounds")
	pressKey(a, "enter")
	pressKey(a, "enter")
	focusNavField(t, a, "settings")
	pressKey(a, "enter")
	focusNavField(t, a, "vless")
	pressKey(a, "enter")
	focusNavField(t, a, "clients")
	pressKey(a, "enter")
	list := a.stack[len(a.stack)-1].(*fieldListScreen)
	if list.count() != 2 {
		t.Fatalf("clients 数量 = %d", list.count())
	}

	pressKey(a, "J")
	if got := a.session.Working.Inbounds[0].Settings.VLESS.Clients[0].Email; got != "two@example.com" {
		t.Fatalf("J 排序后首项 = %q", got)
	}

	pressKey(a, "d")
	pressKey(a, "y")
	if list.count() != 1 {
		t.Fatalf("删除后 clients 数量 = %d", list.count())
	}

	pressKey(a, "n")
	focusNavField(t, a, "email")
	pressKey(a, "enter")
	typeText(a, "new@example.com")
	pressKey(a, "esc")
	if list.count() != 2 {
		t.Fatalf("新增写回后 clients 数量 = %d", list.count())
	}
	if got := a.session.Working.Inbounds[0].Settings.VLESS.Clients[1].Email; got != "new@example.com" {
		t.Fatalf("新增 clients email = %q", got)
	}
}

func TestFieldNavScalarUnsetKeepsTriState(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none"}}],"outbounds":[]}`
	a := openFieldNav(t, cfg)
	focusNavField(t, a, "inbounds")
	pressKey(a, "enter")
	pressKey(a, "enter")
	focusNavField(t, a, "listen")
	pressKey(a, "enter")
	if _, ok := a.stack[len(a.stack)-1].(*fieldScalarForm); !ok {
		t.Fatalf("未打开标量表单: %T", a.stack[len(a.stack)-1])
	}
	typeText(a, "127.0.0.1")
	pressKey(a, "esc")
	if value, ok := a.session.Working.Inbounds[0].Listen.Value(); !ok || value != "127.0.0.1" {
		t.Fatalf("listen = %q, %v", value, ok)
	}
	pressKey(a, "enter")
	for i := 0; i < len("127.0.0.1"); i++ {
		pressKey(a, "backspace")
	}
	pressKey(a, "esc")
	if a.session.Working.Inbounds[0].Listen.IsSet() {
		t.Fatal("清空后 Optional 应为未设置")
	}
}

func TestFieldNavRawIsReadOnly(t *testing.T) {
	a := openFieldNav(t, `{"inbounds":[{"protocol":"vless","settings":{}}],"outbounds":[]}`)
	focusNavField(t, a, "stats")
	pressKey(a, "enter")
	if !strings.Contains(a.message, "F4") {
		t.Fatalf("Raw 字段提示 = %q", a.message)
	}
}

func TestGeneratorKindFromSpec(t *testing.T) {
	id, _ := domain.VLESSUserSpec.Field("id")
	if got := generatorKind(id); string(got) != "uuid" {
		t.Fatalf("id 生成类型 = %q", got)
	}
	private := domain.FieldSpec{Name: "privateKey", Verified: true, Shape: domain.ShapeScalar}
	if got := generatorKind(private); got != "x25519-private" {
		t.Fatalf("privateKey 生成类型 = %q", got)
	}
	public := domain.FieldSpec{Name: "publicKey", Verified: true, Shape: domain.ShapeScalar}
	if got := generatorKind(public); got != "x25519-public" {
		t.Fatalf("publicKey 生成类型 = %q", got)
	}
	if got := generatorKind(domain.FieldSpec{Name: "tag", Verified: true, Shape: domain.ShapeScalar}); got != "" {
		t.Fatalf("普通字段不应生成: %q", got)
	}
}

func TestTypedEntryLabelFromSpec(t *testing.T) {
	obj := reflect.New(domain.VLESSUserSpec.GoType)
	obj.Elem().FieldByName("ID").SetString("11112222-3333-4444-5555-666677778888")
	if got := typedEntryLabel(obj, domain.VLESSUserSpec, true); got != "11112222-3333-4444-5555-666677778888" {
		t.Fatalf("标签 = %q", got)
	}
	if got := typedEntryLabel(obj, domain.VLESSUserSpec, false); got == "11112222-3333-4444-5555-666677778888" {
		t.Fatal("凭据标签应掩码")
	}
}
