package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/domain"
	"XrayForge/internal/validation"
)

type fakeConfigView struct {
	items             []ConfigSummary
	loaded            *app.Session
	saved             int
	deleted           string
	emptied           bool
	renamed           string
	copied            string
	exported          bool
	confirm           bool
	validated         int
	trash             []app.TrashItem
	restored          string
	templates         []app.ConfigTemplate
	createdTemplateID string
	createErr         error
}

func (f *fakeConfigView) ListSummaries() ([]ConfigSummary, error) { return f.items, nil }
func (f *fakeConfigView) Load(string) (*app.Session, error)       { return f.loaded, nil }
func (f *fakeConfigView) Create(name string) (*app.Session, error) {
	return testSessionNamed(name), nil
}
func (f *fakeConfigView) ListTemplates() []app.ConfigTemplate { return f.templates }
func (f *fakeConfigView) CreateFromTemplate(name, templateID string) (*app.Session, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	f.createdTemplateID = templateID
	return testSessionNamed(name), nil
}
func (f *fakeConfigView) ImportPath(string) (*app.Session, error) { return f.loaded, nil }
func (f *fakeConfigView) ImportAndStore(string, string) (*app.Session, error) {
	return f.loaded, nil
}
func (f *fakeConfigView) Save(*app.Session) error { f.saved++; return nil }
func (f *fakeConfigView) Rename(_, name string) error {
	f.renamed = name
	return nil
}
func (f *fakeConfigView) Copy(_, name string) (string, error) {
	f.copied = name
	return "copy", nil
}
func (f *fakeConfigView) MoveToTrash(id string) error { f.deleted = id; return nil }
func (f *fakeConfigView) ListTrash() ([]app.TrashItem, error) {
	return f.trash, nil
}
func (f *fakeConfigView) RestoreFromTrash(key string) (string, error) {
	f.restored = key
	return "", nil
}
func (f *fakeConfigView) EmptyTrash() error { f.emptied = true; return nil }
func (f *fakeConfigView) RecordValidation(string, []validation.Issue) error {
	f.validated++
	return nil
}
func (f *fakeConfigView) ExportView(*app.Session, string, bool) (ExportResult, error) {
	f.exported = true
	if f.confirm {
		return ExportResult{}, app.ErrExportConfirmation
	}
	return ExportResult{}, nil
}

type fakeSettingsView struct {
	saved SettingsView
}

func (f *fakeSettingsView) LoadView() (SettingsView, error) { return SettingsView{}, nil }
func (f *fakeSettingsView) SuggestBinary() string           { return "/opt/homebrew/bin/xray" }
func (f *fakeSettingsView) PrepareSession(*app.Session)     {}
func (f *fakeSettingsView) SaveView(v SettingsView) (XrayProbeView, error) {
	f.saved = v
	return XrayProbeView{Ready: true, Version: "26.12.22"}, nil
}
func (f *fakeSettingsView) Generate(kind app.GenerateKind) (string, error) {
	switch kind {
	case app.GenerateUUID:
		return "11112222-3333-4444-5555-666677778888", nil
	case app.GenerateX25519Private:
		return "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", nil
	case app.GenerateX25519Public:
		return "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB", nil
	}
	return "", fmt.Errorf("unsupported kind %q", kind)
}

func testSessionNamed(name string) *app.Session {
	svc := &app.ConfigService{}
	session, _ := svc.ParseSession([]byte(`{"inbounds":[],"outbounds":[]}`))
	session.ID = name
	return session
}

func TestConfigListOpenCreateDeleteAndSettings(t *testing.T) {
	a := NewEmptyApp()
	fake := &fakeConfigView{
		items:  []ConfigSummary{{ID: "aaaaaaaaaaaa", Name: "server"}},
		loaded: testSessionNamed("loaded"),
	}
	a.SetConfigService(fake)
	a.SetSettingsService(&fakeSettingsView{})
	list := a.stack[0].(*configListScreen)
	list.reload()
	pressKey(a, "enter")
	if a.session == nil || a.stack[len(a.stack)-1].Kind() != screenOverview {
		t.Fatalf("Enter 未打开配置")
	}
	// 返回列表后删除需二次确认。
	a.openSession(testSessionNamed("x"))
	a.stack = []Screen{newConfigListScreen(a)}
	pressKey(a, "d")
	if _, ok := a.stack[len(a.stack)-1].(*confirmScreen); !ok {
		t.Fatal("删除应弹确认")
	}
	pressKey(a, "y")
	if fake.deleted != "aaaaaaaaaaaa" {
		t.Fatalf("deleted=%q", fake.deleted)
	}
	a.stack = []Screen{newConfigListScreen(a)}
	pressKey(a, "T")
	if _, ok := a.stack[len(a.stack)-1].(*confirmScreen); !ok {
		t.Fatal("清空回收站应弹确认")
	}
	pressKey(a, "y")
	if !fake.emptied {
		t.Fatal("确认后未清空回收站")
	}
	a.stack = []Screen{newConfigListScreen(a)}
	pressKey(a, ",")
	if a.stack[len(a.stack)-1].Kind() != screenSettings {
		t.Fatal("未进入设置页")
	}
}

func TestOutboundFormEditAndRestoreAfterReorder(t *testing.T) {
	svc := &app.ConfigService{}
	session, _ := svc.ParseSession([]byte(`{"outbounds":[{"protocol":"vless","settings":{"address":"example.com","port":443,"id":"abc","encryption":"none"}}]}`))
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.push(newOutboundsScreen(a))
	list := a.stack[len(a.stack)-1].(*itemListScreen)
	if list.count() != 1 {
		t.Fatalf("outbounds = %d", list.count())
	}
	list.open(0)
	form := a.stack[len(a.stack)-1].(*protocolForm)
	if form.values["settings.address"] == nil {
		t.Fatalf("缺少 address 字段: %v", form.values)
	}
	*form.values["settings.address"] = "example.com"
	*form.values["settings.id"] = "abc"
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	if a.session.Working.Outbounds[0].Tag.IsSet() {
		t.Fatal("不应意外写 tag")
	}
	// 新增第二个出站，排序后按指针还原第一个出站快照。
	a.session.Working.Outbounds = append(a.session.Working.Outbounds,
		a.session.Working.Outbounds[0])
	list = &itemListScreen{app: a, kind: 1}
	list.move(0, 1)
	if !a.session.Dirty {
		t.Fatal("排序应标记 dirty")
	}
	if restored := a.session.RestoreOutbound(1); !restored {
		t.Fatal("排序后应仍能按指针还原")
	}
}

func TestInboundPortListStringPreserved(t *testing.T) {
	a := testApp(t)
	a.openInbound(0)
	form := a.stack[len(a.stack)-1].(*inboundForm)
	*form.values["port"] = "8000-8010"
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	if got := a.session.Working.Inbounds[0].PortText(); got != "8000-8010" {
		t.Fatalf("port = %q", got)
	}
}

func TestRoutingReorderMarksDirty(t *testing.T) {
	a := testApp(t)
	cfg := a.session.Working
	cfg.Routing = nil
	svc := &app.ConfigService{}
	session, _ := svc.ParseSession([]byte(`{"outbounds":[],"routing":{"rules":[{"outboundTag":"a"},{"outboundTag":"b"}]}}`))
	a.session = session
	screen := newRoutingScreen(a).(*routingScreen)
	screen.cursor = 0
	screen.Update(tea.KeyPressMsg{Code: 'J', Text: "J"})
	if !session.Dirty {
		t.Fatal("routing 重排应标记 dirty")
	}
}

func TestSettingsSaveUpdatesStatus(t *testing.T) {
	a := NewEmptyApp()
	fake := &fakeSettingsView{}
	a.SetSettingsService(fake)
	screen := newSettingsScreen(a)
	*screen.values["binary"] = "/opt/xray"
	screen.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if fake.saved.Binary != "/opt/xray" || a.xrayStatus == "" {
		t.Fatalf("saved=%#v status=%q", fake.saved, a.xrayStatus)
	}
}

func TestExportConfirmationFlow(t *testing.T) {
	a := testApp(t)
	fake := &fakeConfigView{confirm: true}
	a.SetConfigService(fake)
	screen := newExportScreen(a)
	screen.value = "/tmp/out.json"
	screen.doExport(false)
	if screen.step != exportConfirmStep {
		t.Fatalf("应进入覆盖确认，step=%v msg=%s", screen.step, screen.message)
	}
	screen.doExport(true)
	if !fake.exported {
		t.Fatal("确认后应导出")
	}
}

func TestProtocolSwitchKeepsRawSettings(t *testing.T) {
	a := testApp(t)
	a.openInbound(0)
	form := a.stack[len(a.stack)-1].(*inboundForm)
	*form.values["protocol"] = "socks"
	*form.values["tag"] = "renamed-before-switch"
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	in := a.session.Working.Inbounds[0]
	if in.Protocol != "socks" || in.Settings == nil || in.Settings.Raw == nil {
		t.Fatalf("协议切换丢失 settings: %#v", in.Settings)
	}
	if tag, _ := in.Tag.Value(); tag != "renamed-before-switch" {
		t.Fatalf("协议切换丢失 tag: %q", tag)
	}
}

func legacyMigrationApp(t *testing.T) *App {
	t.Helper()
	svc := &app.ConfigService{}
	session, err := svc.ParseSession([]byte(`{"inbounds":[],"outbounds":[{"protocol":"vmess","tag":"proxy",
    "settings":{"vnext":[{"address":"example.com","port":443,"users":[{"id":"b831381d-6324-4d53-ad4f-8cda48b30811","alterId":0}]}]}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return a
}

func TestCtrlKShowsMigrationPreviewAndCancelKeepsOriginal(t *testing.T) {
	a := legacyMigrationApp(t)
	before, err := a.session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	dirtyBefore := a.session.Dirty
	a.openOutbound(0)
	pressKey(a, "ctrl+k")
	top := a.stack[len(a.stack)-1]
	screen, ok := top.(*jsonEditScreen)
	if !ok {
		t.Fatalf("未进入迁移预览: %T", top)
	}
	if strings.Contains(screen.value, `"vnext"`) || !strings.Contains(screen.value, `"address"`) {
		t.Errorf("预览不是扁平形态: %s", screen.value)
	}
	if !strings.Contains(screen.message, "alterId") {
		t.Errorf("未映射字段未告警: %q", screen.message)
	}
	afterPreview, err := a.session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(afterPreview) {
		t.Error("预览阶段不应修改会话")
	}
	if a.session.Dirty != dirtyBefore {
		t.Error("预览阶段不应改变脏标记")
	}
	pressKey(a, "esc")
	afterCancel, err := a.session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(afterCancel) {
		t.Errorf("取消后原配置被改动:\n%s", afterCancel)
	}
	if a.session.Dirty != dirtyBefore {
		t.Error("取消后不应改变脏标记")
	}
}

func TestCtrlKAppliesMigrationAfterConfirm(t *testing.T) {
	a := legacyMigrationApp(t)
	a.openOutbound(0)
	pressKey(a, "ctrl+k")
	preview := a.stack[len(a.stack)-1].(*jsonEditScreen).value
	pressKey(a, "ctrl+s")
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("应用后未回到表单: %v", a.stack[len(a.stack)-1].Kind())
	}
	got := a.session.ProtocolSettingsJSON(domain.ProtocolOutbound, 0)
	if got != preview {
		t.Errorf("应用文本与预览不一致:\npreview=%s\napplied=%s", preview, got)
	}
	if strings.Contains(got, `"vnext"`) || !strings.Contains(got, `"address"`) {
		t.Errorf("迁移未生效: %s", got)
	}
	if !a.session.Dirty {
		t.Error("应用迁移后应落脏标记")
	}
	if !strings.Contains(a.message, "u") || !strings.Contains(a.message, "还原") {
		t.Errorf("迁移成功提示缺少还原指引: %q", a.message)
	}
}

func TestMigrationUndoRestoresLegacyShapeFromOutboundsList(t *testing.T) {
	a := legacyMigrationApp(t)
	a.stack[0].(*overviewScreen).cursor = 1 // outbounds
	pressKey(a, "enter")
	if a.stack[len(a.stack)-1].Kind() != screenOutbounds {
		t.Fatalf("未进入出站列表: %v", a.stack[len(a.stack)-1].Kind())
	}
	pressKey(a, "enter") // 经 SnapshotOutbound 打开表单
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("未进入表单: %v", a.stack[len(a.stack)-1].Kind())
	}
	pressKey(a, "ctrl+k")
	pressKey(a, "ctrl+s")
	if got := a.session.ProtocolSettingsJSON(domain.ProtocolOutbound, 0); strings.Contains(got, `"vnext"`) {
		t.Fatalf("迁移未生效: %s", got)
	}
	pressKey(a, "esc")
	if a.stack[len(a.stack)-1].Kind() != screenOutbounds {
		t.Fatalf("Esc 未返回出站列表: %v", a.stack[len(a.stack)-1].Kind())
	}
	pressKey(a, "u")
	if a.message != "已还原本条目" {
		t.Errorf("还原提示 = %q", a.message)
	}
	if got := a.session.ProtocolSettingsJSON(domain.ProtocolOutbound, 0); !strings.Contains(got, `"vnext"`) {
		t.Errorf("u 未恢复迁移前形态: %s", got)
	}
}

func TestCtrlKRejectsInboundAndFlatOutbound(t *testing.T) {
	a := testApp(t)
	a.openInbound(0)
	pressKey(a, "ctrl+k")
	if !strings.Contains(a.message, "仅适用于出站") || len(a.stack) != 2 {
		t.Errorf("入站不应提供迁移: msg=%q stack=%d", a.message, len(a.stack))
	}
	a2 := testApp(t)
	a2.openOutbound(0)
	pressKey(a2, "ctrl+k")
	if !strings.Contains(a2.message, "不支持旧形态迁移") || len(a2.stack) != 2 {
		t.Errorf("扁平出站不应提供迁移: msg=%q stack=%d", a2.message, len(a2.stack))
	}
}

func TestIssueJumpToOutboundAndRouting(t *testing.T) {
	a := testApp(t)
	a.NavigateToIssue("$.outbounds[0].settings.address")
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatal("outbound issue 未进入表单")
	}
	a.NavigateToIssue("$.routing.rules[0].outboundTag")
	if a.stack[len(a.stack)-1].Kind() != screenRouting {
		t.Fatal("routing issue 未进入路由页")
	}
}

func TestTrashScreenListsAndRestores(t *testing.T) {
	a := NewEmptyApp()
	fake := &fakeConfigView{
		trash: []app.TrashItem{{Key: "aaaaaaaaaaaa-20261207-100000000", ID: "aaaaaaaaaaaa", Name: "老配置"}},
	}
	a.SetConfigService(fake)
	list := a.stack[0].(*configListScreen)
	list.reload()
	pressKey(a, "t")
	trash, ok := a.stack[len(a.stack)-1].(*trashScreen)
	if !ok {
		t.Fatalf("按 t 未进入回收站: %T", a.stack[len(a.stack)-1])
	}
	if !containsText(trash.View(120), "老配置") {
		t.Fatalf("回收站未显示条目: %s", trash.View(120))
	}
	pressKey(a, "enter")
	confirm, ok := a.stack[len(a.stack)-1].(*confirmScreen)
	if !ok || confirm.kind != confirmRestoreTrash {
		t.Fatalf("恢复未弹确认: %T %+v", a.stack[len(a.stack)-1], confirm)
	}
	if !containsText(confirm.View(120), "恢复") {
		t.Fatalf("确认文案错误: %s", confirm.View(120))
	}
	pressKey(a, "y")
	if fake.restored != "aaaaaaaaaaaa-20261207-100000000" {
		t.Fatalf("restored=%q", fake.restored)
	}
	if _, ok := a.stack[len(a.stack)-1].(*trashScreen); !ok {
		t.Fatal("恢复后应回到回收站列表")
	}
}

func TestSmallTerminalShowsHint(t *testing.T) {
	a := testApp(t)
	a.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	view := a.View().Content
	if !containsText(view, "终端过小") {
		t.Fatalf("small view = %s", view)
	}
}

func containsText(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

// restoreAwareConfigView 在恢复时把回收站条目并回配置列表，用于验证下层列表刷新。
type restoreAwareConfigView struct {
	*fakeConfigView
}

func (f *restoreAwareConfigView) RestoreFromTrash(key string) (string, error) {
	f.restored = key
	for i, item := range f.trash {
		if item.Key == key {
			f.items = append(f.items, ConfigSummary{ID: item.ID, Name: item.Name})
			f.trash = append(f.trash[:i], f.trash[i+1:]...)
			break
		}
	}
	return "", nil
}

// 注入配置服务后首屏应列出已有配置，而不是停留在「配置库未连接」。
func TestConfigListRefreshesAfterServiceInjection(t *testing.T) {
	a := NewEmptyApp()
	if list := a.stack[0].(*configListScreen); len(list.items) != 0 {
		t.Fatalf("注入前不应有配置: %#v", list.items)
	}
	fake := &fakeConfigView{items: []ConfigSummary{{ID: "aaaaaaaaaaaa", Name: "server"}}}
	a.SetConfigService(fake)
	list := a.stack[0].(*configListScreen)
	if len(list.items) != 1 || list.items[0].Name != "server" {
		t.Fatalf("注入后首屏未刷新: %#v", list.items)
	}
	if containsText(a.View().Content, "配置库未连接") {
		t.Error("注入后仍显示未连接提示")
	}
}

// 从回收站恢复后返回配置库，下层列表应能看到恢复的条目。
func TestTrashRestoreRefreshesConfigList(t *testing.T) {
	a := NewEmptyApp()
	fake := &restoreAwareConfigView{fakeConfigView: &fakeConfigView{
		trash: []app.TrashItem{{Key: "k1", ID: "aaaaaaaaaaaa", Name: "restored"}},
	}}
	a.SetConfigService(fake)
	pressKey(a, "t")
	if a.stack[len(a.stack)-1].Kind() != screenTrash {
		t.Fatalf("未进入回收站: %v", a.stack[len(a.stack)-1].Kind())
	}
	pressKey(a, "enter")
	pressKey(a, "y")
	if a.stack[len(a.stack)-1].Kind() != screenTrash {
		t.Fatalf("确认后未回到回收站: %v", a.stack[len(a.stack)-1].Kind())
	}
	pressKey(a, "esc")
	list, ok := a.stack[len(a.stack)-1].(*configListScreen)
	if !ok {
		t.Fatalf("未返回配置库: %T", a.stack[len(a.stack)-1])
	}
	found := false
	for _, item := range list.items {
		if item.Name == "restored" {
			found = true
		}
	}
	if !found {
		t.Fatalf("恢复后配置列表未刷新: %#v", list.items)
	}
}
