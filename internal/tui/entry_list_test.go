package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/validation"
	"XrayForge/internal/xray"
)

const testUUIDA = "aaaaaaaabbbbccccddddeeeeffff0000"
const testUUIDB = "11112222333344445555666677778888"

func openProtocolForm(t *testing.T, cfg string) (*App, *protocolForm) {
	t.Helper()
	session, err := (&app.ConfigService{}).ParseSession([]byte(cfg))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.openInbound(0)
	form := a.stack[len(a.stack)-1].(*inboundForm).protocolForm
	return a, form
}

func pressCtrl(a *App, letter rune) {
	_, _ = a.Update(tea.KeyPressMsg{Code: letter, Mod: tea.ModCtrl})
}

func TestProtocolFormExposesTypedLists(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none","users":[{"id":"aaaaaaaabbbbccccddddeeeeffff0000"}],
		"fallbacks":[{"dest":"80"}]}}],"outbounds":[]}`)
	if len(form.lists) != 2 || form.lists[0].spec.Name != "users" || form.lists[1].spec.Name != "clients" {
		t.Fatalf("可编辑列表 = %#v", form.lists)
	}
	if form.values["settings.users"] != nil {
		t.Fatal("列表字段不应生成标量输入框")
	}
	if form.values["settings.decryption"] == nil {
		t.Fatal("标量字段仍应生成输入框")
	}
	view := form.View(100)
	for _, want := range []string{"users", "clients", "Ctrl+G"} {
		if !strings.Contains(view, want) {
			t.Errorf("表单未显示 %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "fallbacks") {
		t.Errorf("未展开字段不应占主表单步骤:\n%s", view)
	}
	if !strings.Contains(form.Footer(), "F2") {
		t.Error("底部提示应提供 F2 未支持字段入口")
	}
	_ = a
}

func TestProtocolFormListsAcrossProtocols(t *testing.T) {
	cases := []struct {
		protocol string
		settings string
		want     []string
	}{
		{"vless", `{"decryption":"none"}`, []string{"users", "clients"}},
		{"vmess", `{}`, []string{"users", "clients"}},
		{"trojan", `{}`, []string{"users", "clients"}},
		{"shadowsocks", `{"method":"aes-256-gcm"}`, []string{"users", "clients"}},
		{"socks", `{"auth":"noauth"}`, []string{"users", "accounts"}},
		{"http", `{}`, []string{"users", "accounts"}},
	}
	for _, tc := range cases {
		t.Run(tc.protocol, func(t *testing.T) {
			cfg := fmt.Sprintf(`{"inbounds":[{"protocol":%q,"listen":"127.0.0.1","port":443,"settings":%s}],"outbounds":[]}`,
				tc.protocol, tc.settings)
			_, form := openProtocolForm(t, cfg)
			var got []string
			for _, field := range form.lists {
				got = append(got, field.spec.Name)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("列表字段 = %v，期望 %v", got, tc.want)
			}
			view := form.View(100)
			for _, name := range tc.want {
				if !strings.Contains(view, name) {
					t.Errorf("表单未显示 %s:\n%s", name, view)
				}
			}
		})
	}
}

func TestEntryListAddEditReorderDelete(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none","users":[{"id":"` + testUUIDA + `"},{"id":"` + testUUIDB + `"}]}}],"outbounds":[]}`
	a, form := openProtocolForm(t, cfg)
	pressCtrl(a, 'g')
	list, ok := a.stack[len(a.stack)-1].(*entryListScreen)
	if !ok || list.count() != 2 {
		t.Fatalf("未打开条目列表: %#v", a.stack[len(a.stack)-1])
	}
	if list.label(0) != "********************************" {
		t.Fatalf("凭据默认应掩码: %q", list.label(0))
	}
	pressKey(a, "J")
	if got := a.session.Working.Inbounds[0].Settings.VLESS.Users[0].ID; got != testUUIDB {
		t.Fatalf("J 未下移条目: %q", got)
	}
	pressKey(a, "k")
	pressKey(a, "d")
	if !list.confirm {
		t.Fatal("d 应进入删除确认")
	}
	pressKey(a, "y")
	if list.count() != 1 || a.session.Working.Inbounds[0].Settings.VLESS.Users[0].ID != testUUIDA {
		t.Fatalf("删除结果不符: count=%d", list.count())
	}
	pressKey(a, "n")
	entry, ok := a.stack[len(a.stack)-1].(*entryFormScreen)
	if !ok {
		t.Fatalf("n 未打开条目表单: %#v", a.stack[len(a.stack)-1])
	}
	if entry.values["id"] == nil {
		t.Fatal("条目表单缺少 id 字段")
	}
	*entry.values["id"] = "ccccddddeeeeffff0000111122223333"
	pressKey(a, "esc")
	if list.count() != 2 {
		t.Fatalf("新增后条目数 = %d", list.count())
	}
	pressKey(a, "esc")
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatal("Esc 应回到协议表单")
	}
	if _, ok := a.stack[len(a.stack)-1].(*inboundForm); !ok {
		t.Fatal("协议表单被替换")
	}
	if form.lists[0].value.Len() != 2 {
		t.Fatalf("协议表单未刷新列表: %d", form.lists[0].value.Len())
	}
	users := a.session.Working.Inbounds[0].Settings.VLESS.Users
	if users[1].ID != "ccccddddeeeeffff0000111122223333" {
		t.Fatalf("新条目未写回: %#v", users[1])
	}
}

func TestEntryFormSecretRevealToggle(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"trojan","listen":"127.0.0.1","port":443,
		"settings":{"users":[{"password":"secret01"}]}}],"outbounds":[]}`
	a, _ := openProtocolForm(t, cfg)
	pressCtrl(a, 'g')
	pressKey(a, "enter")
	entry, ok := a.stack[len(a.stack)-1].(*entryFormScreen)
	if !ok {
		t.Fatalf("未打开条目表单: %#v", a.stack[len(a.stack)-1])
	}
	if strings.Contains(entry.View(100), "secret01") || !strings.Contains(entry.View(100), "********") {
		t.Fatalf("密码默认应掩码:\n%s", entry.View(100))
	}
	pressCtrl(a, 'b')
	if !entry.reveal {
		t.Fatal("Ctrl+B 未打开回显")
	}
	if !strings.Contains(entry.View(100), "secret01") {
		t.Fatalf("回显后应显示明文:\n%s", entry.View(100))
	}
	pressCtrl(a, 'b')
	if entry.reveal || !strings.Contains(entry.View(100), "********") {
		t.Fatal("再次 p 应恢复掩码")
	}
}

func TestEntryFormAcceptsLetterPWithoutTogglingReveal(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none","users":[{"id":"` + testUUIDA + `"}]}}],"outbounds":[]}`
	a, _ := openProtocolForm(t, cfg)
	pressCtrl(a, 'g')
	pressKey(a, "enter")
	entry, ok := a.stack[len(a.stack)-1].(*entryFormScreen)
	if !ok {
		t.Fatalf("未打开条目表单: %T", a.stack[len(a.stack)-1])
	}
	before := *entry.values["id"]
	pressKey(a, "p")
	if got := *entry.values["id"]; got == before || !strings.Contains(got, "p") {
		t.Fatalf("字母 p 应进入输入框: before=%q after=%q", before, got)
	}
	if entry.reveal {
		t.Fatal("单字母 p 不应切换凭据显隐")
	}
}

func TestEntryListCancelAddLeavesNoEmptyUser(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none","users":[{"id":"` + testUUIDA + `"}]}}],"outbounds":[]}`
	a, _ := openProtocolForm(t, cfg)
	pressCtrl(a, 'g')
	list := a.stack[len(a.stack)-1].(*entryListScreen)
	before := list.count()
	pressKey(a, "n")
	if _, ok := a.stack[len(a.stack)-1].(*entryFormScreen); !ok {
		t.Fatalf("n 未打开条目表单: %T", a.stack[len(a.stack)-1])
	}
	if list.count() != before {
		t.Fatalf("新增应先编辑临时对象，实际条目数 = %d", list.count())
	}
	pressKey(a, "esc")
	if list.count() != before {
		t.Fatalf("放弃新增留下空条目: %d", list.count())
	}
	if got := len(a.session.Working.Inbounds[0].Settings.VLESS.Users); got != before {
		t.Fatalf("配置里出现空用户: %d", got)
	}
}

func TestEntryListEmptyAndTabSwitch(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none","clients":[{"id":"` + testUUIDB + `"}]}}],"outbounds":[]}`
	a, _ := openProtocolForm(t, cfg)
	pressCtrl(a, 'g')
	list := a.stack[len(a.stack)-1].(*entryListScreen)
	if !strings.Contains(list.View(100), "1/2") {
		t.Fatalf("缺少列表位置:\n%s", list.View(100))
	}
	if !strings.Contains(list.View(100), "空；按 n 新增") {
		t.Fatalf("空列表未提示:\n%s", list.View(100))
	}
	updateAppWithCmds(a, keyMsg("tab"))
	if list.fieldIndex != 1 || !strings.Contains(list.View(100), "2/2") {
		t.Fatalf("Tab 未切换列表: %d\n%s", list.fieldIndex, list.View(100))
	}
	updateAppWithCmds(a, keyMsg("tab"))
	if list.fieldIndex != 0 {
		t.Fatalf("末项 Tab 未循环回首项: %d", list.fieldIndex)
	}
	updateAppWithCmds(a, keyMsg("shift+tab"))
	if list.fieldIndex != 1 {
		t.Fatalf("Shift+Tab 未反向循环: %d", list.fieldIndex)
	}
	if list.label(0) != "********************************" {
		t.Fatalf("clients 标签不符: %q", list.label(0))
	}
}

func TestCtrlGCommitsScalarBeforeList(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none"}}],"outbounds":[]}`
	a, form := openProtocolForm(t, cfg)
	*form.values["settings.decryption"] = "none"
	*form.values["tag"] = "before-list"
	pressCtrl(a, 'g')
	if tag, _ := a.session.Working.Inbounds[0].Tag.Value(); tag != "before-list" {
		t.Fatalf("Ctrl+G 未先提交标量: %q", tag)
	}
	if _, ok := a.stack[len(a.stack)-1].(*entryListScreen); !ok {
		t.Fatal("Ctrl+G 未打开列表")
	}
}

func uiCreateVLESSAndFreedom(t *testing.T) *App {
	t.Helper()
	session, err := (&app.ConfigService{}).ParseSession([]byte(`{"inbounds":[],"outbounds":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.push(newInboundsScreen(a))
	pressKey(a, "n") // 新增 socks 入站并打开表单
	form := a.stack[len(a.stack)-1].(*inboundForm)
	*form.values["protocol"] = "vless"
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	form = a.stack[len(a.stack)-1].(*inboundForm)
	if len(form.lists) != 2 {
		t.Fatalf("切换协议后未建立列表字段: %d", len(form.lists))
	}
	*form.values["listen"] = "127.0.0.1"
	*form.values["port"] = "443"
	*form.values["settings.decryption"] = "none"
	*form.values["tag"] = "vless-in"
	pressCtrl(a, 'g')
	pressKey(a, "n")
	entry := a.stack[len(a.stack)-1].(*entryFormScreen)
	*entry.values["id"] = "d34db33f000040008000000000000001"
	*entry.values["email"] = "user@example.com"
	pressKey(a, "esc")
	pressKey(a, "esc")

	pressKey(a, "esc") // 返回 inbounds 列表
	pressKey(a, "esc") // 返回 overview
	a.stack[0].(*overviewScreen).cursor = 1
	pressKey(a, "enter") // outbounds
	pressKey(a, "n")     // 新增 freedom 出站
	pressKey(a, "esc")
	return a
}

func TestUICreatesVLESSInboundWithUser(t *testing.T) {
	a := uiCreateVLESSAndFreedom(t)
	cfg := a.session.Working
	if len(cfg.Inbounds) != 1 || len(cfg.Outbounds) != 1 {
		t.Fatalf("入站/出站数量 = %d/%d", len(cfg.Inbounds), len(cfg.Outbounds))
	}
	if cfg.Inbounds[0].Protocol != "vless" || cfg.Outbounds[0].Protocol != "freedom" {
		t.Fatalf("协议不符: %s/%s", cfg.Inbounds[0].Protocol, cfg.Outbounds[0].Protocol)
	}
	users := cfg.Inbounds[0].Settings.VLESS.Users
	if len(users) != 1 || users[0].ID != "d34db33f000040008000000000000001" {
		t.Fatalf("用户未写入: %#v", users)
	}
	issues := a.session.ValidateLocal()
	for _, issue := range issues {
		if issue.Severity == validation.SeverityError {
			t.Errorf("本地校验报错 %s: %s", issue.Path, issue.Message)
		}
	}
	text, err := a.session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"protocol": "vless"`, `"decryption": "none"`, `"id": "d34db33f000040008000000000000001"`, `"protocol": "freedom"`} {
		if !strings.Contains(string(text), want) {
			t.Errorf("配置缺少 %s:\n%s", want, text)
		}
	}
}

func TestUICreatedConfigPassesRealXrayValidation(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制校验")
	}
	a := uiCreateVLESSAndFreedom(t)
	a.session.SetNativeChecker(app.NewNativeAdapter(xray.NewRunner(bin)), validation.AlignedVersion)
	issues, err := a.session.ValidateAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range issues {
		if is.Severity == validation.SeverityError {
			t.Errorf("真实 Xray 校验报错 %s [%s]: %s", is.Path, is.Code, is.Message)
		}
	}
	// 退出条件：条目列表新建用户 → 导出 → xray run -test。
	text, err := a.session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if res := xray.NewRunner(bin).Check(context.Background(), text); !res.OK {
		t.Fatalf("导出配置未通过 xray run -test: %#v", res)
	}
}

// updateEntryFormWithCmds 只回灌首个有效 cmd：huh 把 NextField 排在批次首位，
// 其余多为光标 blink 定时器，全部执行会让测试空等数十秒。
func updateEntryFormWithCmds(e *entryFormScreen, msg tea.Msg) {
	screen, cmd := e.Update(msg)
	if cmd == nil {
		return
	}
	next := cmd()
	if batch, ok := next.(tea.BatchMsg); ok {
		next = nil
		for _, sub := range batch {
			if sub == nil {
				continue
			}
			next = sub()
			break
		}
	}
	if next != nil {
		_, _ = screen.Update(next)
	}
}

func TestEntryFormRevealKeepsFocusedField(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none","users":[{"id":"` + testUUIDA + `"}]}}],"outbounds":[]}`
	a, _ := openProtocolForm(t, cfg)
	pressCtrl(a, 'g')
	pressKey(a, "enter")
	entry, ok := a.stack[len(a.stack)-1].(*entryFormScreen)
	if !ok {
		t.Fatalf("未打开条目表单: %T", a.stack[len(a.stack)-1])
	}
	entry.form.NextField()
	if got := entry.form.GetFocusedField().GetKey(); got != "level" {
		t.Fatalf("焦点未落到第 2 个字段: %q", got)
	}
	pressCtrl(a, 'b')
	if !entry.reveal {
		t.Fatal("Ctrl+B 未打开回显")
	}
	if got := entry.form.GetFocusedField().GetKey(); got != "level" {
		t.Fatalf("Ctrl+B 后焦点跳到 %q，应保持 level", got)
	}
	if view := entry.View(100); !strings.Contains(view, testUUIDA) {
		t.Fatalf("回显后应显示明文 id:\n%s", view)
	}
	pressCtrl(a, 'b')
	if got := entry.form.GetFocusedField().GetKey(); got != "level" {
		t.Fatalf("再次 Ctrl+B 后焦点跳到 %q", got)
	}
	if view := entry.View(100); strings.Contains(view, testUUIDA) || !strings.Contains(view, "********") {
		t.Fatalf("再次 Ctrl+B 应恢复掩码:\n%s", view)
	}
}

func TestEntryFormTabSwitchesFocusedField(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none","users":[{"id":"` + testUUIDA + `"}]}}],"outbounds":[]}`
	a, _ := openProtocolForm(t, cfg)
	pressCtrl(a, 'g')
	pressKey(a, "enter")
	entry, ok := a.stack[len(a.stack)-1].(*entryFormScreen)
	if !ok {
		t.Fatalf("未打开条目表单: %T", a.stack[len(a.stack)-1])
	}
	if got := entry.form.GetFocusedField().GetKey(); got != "id" {
		t.Fatalf("初始焦点 = %q，期望 id", got)
	}
	updateEntryFormWithCmds(entry, keyMsg("tab"))
	if got := entry.form.GetFocusedField().GetKey(); got != "level" {
		t.Fatalf("Tab 后焦点 = %q，期望 level", got)
	}
	updateEntryFormWithCmds(entry, keyMsg("tab"))
	if got := entry.form.GetFocusedField().GetKey(); got != "email" {
		t.Fatalf("第二次 Tab 后焦点 = %q，期望 email", got)
	}
	updateEntryFormWithCmds(entry, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if got := entry.form.GetFocusedField().GetKey(); got != "level" {
		t.Fatalf("Shift+Tab 后焦点 = %q，期望 level", got)
	}
	var last = entry.formFields[0]
	for _, field := range entry.formFields {
		if !field.Skip() {
			last = field
		}
	}
	for i := 0; i < len(entry.formFields) && entry.form.GetFocusedField() != last; i++ {
		updateEntryFormWithCmds(entry, keyMsg("tab"))
	}
	if got := entry.form.GetFocusedField(); got != last {
		t.Fatalf("回到末字段失败: %q", got.GetKey())
	}
	updateEntryFormWithCmds(entry, keyMsg("tab"))
	if got := entry.form.GetFocusedField().GetKey(); got != "id" {
		t.Fatalf("末字段 Tab 未循环回首字段: %q", got)
	}
}

var generatedUUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

func TestEntryFormGenerateUUIDWithRealXray(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制生成")
	}
	cfg := `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none","users":[{"id":"` + testUUIDA + `"}]}}],"outbounds":[]}`
	a, _ := openProtocolForm(t, cfg)
	a.SetSettingsService(app.NewSettingsService(nil, xray.NewRunner(bin)))
	pressCtrl(a, 'g')
	pressKey(a, "enter")
	entry := a.stack[len(a.stack)-1].(*entryFormScreen)
	pressCtrl(a, 'n')
	generated := *entry.values["id"]
	if generated == testUUIDA || !generatedUUIDPattern.MatchString(generated) {
		t.Fatalf("真实 xray 生成的 id = %q", generated)
	}
	pressKey(a, "esc")
	if got := a.session.Working.Inbounds[0].Settings.VLESS.Users[0].ID; got != generated {
		t.Fatalf("Esc 提交后 id = %q，期望 %q", got, generated)
	}
	text, err := a.session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if res := xray.NewRunner(bin).Check(context.Background(), text); !res.OK {
		t.Fatalf("生成 id 的配置未通过 xray run -test: %#v", res)
	}
}

type failingSettingsView struct{ fakeSettingsView }

func (f *failingSettingsView) Generate(app.GenerateKind) (string, error) {
	return "", &app.UserError{
		Path:  "值生成",
		Cause: errors.New("xray 无法执行"),
		Hint:  "检查 , 中的 Xray 路径与执行权限；也可手工填写该字段",
	}
}

func TestEntryFormGeneratesUUIDFromXray(t *testing.T) {
	const generated = "11112222-3333-4444-5555-666677778888"
	tests := []struct {
		name    string
		cfg     string
		current func(*app.Session) string
	}{
		{
			name: "vless users",
			cfg: `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
				"settings":{"decryption":"none","users":[{"id":"` + testUUIDA + `"}]}}],"outbounds":[]}`,
			current: func(s *app.Session) string {
				return s.Working.Inbounds[0].Settings.VLESS.Users[0].ID
			},
		},
		{
			name: "vmess users",
			cfg: `{"inbounds":[{"protocol":"vmess","listen":"127.0.0.1","port":443,
				"settings":{"users":[{"id":"` + testUUIDA + `"}]}}],"outbounds":[]}`,
			current: func(s *app.Session) string {
				return s.Working.Inbounds[0].Settings.VMess.Users[0].ID
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := openProtocolForm(t, tc.cfg)
			a.SetSettingsService(&fakeSettingsView{})
			if got := tc.current(a.session); got != testUUIDA {
				t.Fatalf("初始 id = %q", got)
			}
			pressCtrl(a, 'g')
			pressKey(a, "enter")
			entry, ok := a.stack[len(a.stack)-1].(*entryFormScreen)
			if !ok {
				t.Fatalf("未打开条目表单: %T", a.stack[len(a.stack)-1])
			}
			if !strings.Contains(entry.Footer(), "Ctrl+N") {
				t.Errorf("条目表单底部缺少生成键: %q", entry.Footer())
			}
			if got := focusedFieldKey(entry.form); got != "id" {
				t.Fatalf("初始焦点 = %q，期望 id", got)
			}
			pressCtrl(a, 'n')
			if got := *entry.values["id"]; got != generated {
				t.Fatalf("生成后 id = %q，期望 %q", got, generated)
			}
			if !strings.Contains(a.message, "xray") {
				t.Errorf("生成提示 = %q", a.message)
			}
			pressKey(a, "esc")
			if got := tc.current(a.session); got != generated {
				t.Fatalf("Esc 提交后 id = %q，期望 %q（huh 缓冲未同步）", got, generated)
			}
		})
	}
}

func TestEntryFormGenerateUnavailableKeepsManualEdit(t *testing.T) {
	cfg := `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none","users":[{"id":"` + testUUIDA + `"}]}}],"outbounds":[]}`
	t.Run("未配置 Xray", func(t *testing.T) {
		a, _ := openProtocolForm(t, cfg)
		pressCtrl(a, 'g')
		pressKey(a, "enter")
		entry := a.stack[len(a.stack)-1].(*entryFormScreen)
		pressCtrl(a, 'n')
		if got := *entry.values["id"]; got != testUUIDA {
			t.Fatalf("未配置 Xray 时不应改动 id: %q", got)
		}
		if !strings.Contains(a.message, "按 , 配置路径") {
			t.Errorf("提示 = %q", a.message)
		}
		pressKey(a, "p")
		if got := *entry.values["id"]; !strings.Contains(got, "p") {
			t.Errorf("手工输入仍应可用: %q", got)
		}
	})
	t.Run("路径不可用", func(t *testing.T) {
		a, _ := openProtocolForm(t, cfg)
		a.SetSettingsService(&failingSettingsView{})
		pressCtrl(a, 'g')
		pressKey(a, "enter")
		entry := a.stack[len(a.stack)-1].(*entryFormScreen)
		pressCtrl(a, 'n')
		if got := *entry.values["id"]; got != testUUIDA {
			t.Fatalf("生成失败不应改动 id: %q", got)
		}
		if !strings.Contains(a.message, "手工填写") {
			t.Errorf("提示 = %q", a.message)
		}
		pressKey(a, "esc")
		if got := a.session.Working.Inbounds[0].Settings.VLESS.Users[0].ID; got != testUUIDA {
			t.Fatalf("Esc 提交后 id = %q", got)
		}
	})
}
