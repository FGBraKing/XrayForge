package tui

import (
	"strings"
	"testing"

	"XrayForge/internal/domain"
)

// TestRawObjectRejectsExclusiveKey 验证互斥键：已存在 serverNames 时，
// 新增 serverName 被拒绝，且已有值不被静默删除。
func TestRawObjectRejectsExclusiveKey(t *testing.T) {
	a := rawObjectTestApp(t)
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := a.session.SetRawField(stream, "REALITYSettings", `{"serverNames":["example.com"]}`); err != nil {
		t.Fatal(err)
	}
	screen := newRawObjectScreen(a, "reality", func() any { return stream }, func() any { return stream }, "REALITYSettings")
	a.push(screen)

	// 只有 serverNames 存在时不算冲突。
	view := stripANSI(screen.View(120))
	if strings.Contains(view, "互斥") {
		t.Fatalf("只有一方存在时不应标注冲突：\n%s", view)
	}

	// 新增互斥的 serverName 应被拒绝。
	pressKey(a, "n")
	addScreen, ok := a.stack[len(a.stack)-1].(*rawObjectAddScreen)
	if !ok {
		t.Fatalf("未进入新增屏: %T", a.stack[len(a.stack)-1])
	}
	addScreen.key = "serverName"
	addScreen.value = `"other.example.com"`
	if addScreen.commit() {
		t.Fatal("互斥键应被拒绝写入")
	}
	if !strings.Contains(addScreen.message, "互斥") {
		t.Fatalf("错误信息应说明互斥，实际 %q", addScreen.message)
	}
	// 已有值不应被静默删除。
	entry := screen.entries[indexOfRawEntry(screen.entries, "serverNames")]
	if !strings.Contains(entry.Value, "example.com") {
		t.Fatalf("互斥拒绝不应删除已有值，实际 %q", entry.Value)
	}
}

// TestRawObjectMarksMutualConflict 验证两键并存时界面标注冲突。
func TestRawObjectMarksMutualConflict(t *testing.T) {
	a := rawObjectTestApp(t)
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := a.session.SetRawField(stream, "REALITYSettings",
		`{"serverNames":["example.com"],"serverName":"other.example.com"}`); err != nil {
		t.Fatal(err)
	}
	screen := newRawObjectScreen(a, "reality", func() any { return stream }, func() any { return stream }, "REALITYSettings")
	view := stripANSI(screen.View(120))
	if !strings.Contains(view, "互斥") {
		t.Fatalf("两键并存时应标注冲突：\n%s", view)
	}
}

// TestRawObjectAllowsNonExclusiveKey 验证非互斥键照常可写。
func TestRawObjectAllowsNonExclusiveKey(t *testing.T) {
	a := rawObjectTestApp(t)
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := a.session.SetRawField(stream, "REALITYSettings", `{"serverNames":["example.com"]}`); err != nil {
		t.Fatal(err)
	}
	screen := newRawObjectScreen(a, "reality", func() any { return stream }, func() any { return stream }, "REALITYSettings")
	a.push(screen)
	pressKey(a, "n")
	addScreen := a.stack[len(a.stack)-1].(*rawObjectAddScreen)
	addScreen.key = "fingerprint"
	addScreen.value = `"chrome"`
	if !addScreen.commit() {
		t.Fatalf("非互斥键应可写入: %s", addScreen.message)
	}
}

// TestRawObjectValidatesValueRule 验证 Raw 子对象的值规则在写入前生效：
// 非法值被拒绝，已有值不被覆盖。
func TestRawObjectValidatesValueRule(t *testing.T) {
	a := rawObjectTestApp(t)
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := a.session.SetRawField(stream, "REALITYSettings", `{"shortId":"aabb"}`); err != nil {
		t.Fatal(err)
	}
	screen := newRawObjectScreen(a, "reality", func() any { return stream }, func() any { return stream }, "REALITYSettings")
	a.push(screen)
	screen.cursor = indexOfRawEntry(screen.entries, "shortId")
	pressKey(a, "enter")
	form, ok := a.stack[len(a.stack)-1].(*rawValueForm)
	if !ok {
		t.Fatalf("未进入值编辑表单: %T", a.stack[len(a.stack)-1])
	}
	form.value = "zzzz" // shortId 必须是十六进制
	if form.commit() {
		t.Fatal("非十六进制 shortId 应被拒绝")
	}
	if !strings.Contains(form.message, "十六进制") {
		t.Fatalf("错误信息应说明十六进制要求，实际 %q", form.message)
	}
	// 已有值不被覆盖。
	if got := screen.entries[indexOfRawEntry(screen.entries, "shortId")].Value; got != "aabb" {
		t.Fatalf("非法值不应写回，实际 %q", got)
	}
}

// TestRawObjectEnumFieldOffersPicker 验证已声明枚举的字段走选值屏而非自由输入。
func TestRawObjectEnumFieldOffersPicker(t *testing.T) {
	a := rawObjectTestApp(t)
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := a.session.SetRawField(stream, "REALITYSettings", `{"xver":"1"}`); err != nil {
		t.Fatal(err)
	}
	screen := newRawObjectScreen(a, "reality", func() any { return stream }, func() any { return stream }, "REALITYSettings")
	a.push(screen)
	screen.cursor = indexOfRawEntry(screen.entries, "xver")
	pressKey(a, "enter")
	picker, ok := a.stack[len(a.stack)-1].(*valuePickerScreen)
	if !ok {
		t.Fatalf("枚举字段应打开选值屏: %T", a.stack[len(a.stack)-1])
	}
	if len(picker.choices) != 3 {
		t.Fatalf("xver 应有 3 个可选值，实际 %d", len(picker.choices))
	}
}
