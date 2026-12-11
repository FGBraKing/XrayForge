package tui

import (
	"fmt"
	"strings"
)

// 按键定义的唯一事实来源。帮助面板与底部提示从这里生成。
const (
	keyQuit         = "ctrl+q"
	keySave         = "ctrl+s"
	keyValidate     = "ctrl+v"
	keyPreview      = "ctrl+p"
	keyExport       = "ctrl+e"
	keyStream       = "ctrl+t"
	keyEntryList    = "ctrl+g"
	keyMigrate      = "ctrl+k"
	keyReveal       = "ctrl+b"
	keyJSON         = "f4"
	keyBlockPreview = "f5"
	keyProtocols    = "f1"
	keyUnknown      = "f2"
	keyLevels       = "ctrl+l"
	keySettings     = ","
	keyHelp         = "?"
	keyBack         = "esc"
	keyRestore      = "u"
	keyEnter        = "enter"
	keyTab          = "tab"
	keyShiftTab     = "shift+tab"
	keyRevealList   = "p"
	keyUp           = "up"
	keyDown         = "down"
	keyRevalidate   = "r"
	keyGenerate     = "ctrl+n"
	keyFieldNav     = "f3"
	keySearch       = "/"
	keyShowAll      = "a"
	keyPageUp       = "pgup"
	keyPageDown     = "pgdown"
)

// keyHint 是按键在帮助面板与底部提示中的展示信息。
type keyHint struct {
	key   string
	label string
	desc  string
	short string
	scope string
}

func keyHints() []keyHint {
	return []keyHint{
		{keyQuit, "Ctrl+Q", "退出（有修改时三选一）", "退出", "全局"},
		{keySave, "Ctrl+S", "保存当前配置", "保存", "全局"},
		{keyValidate, "Ctrl+V", "运行全量校验", "校验", "全局"},
		{keyPreview, "Ctrl+P", "预览将写出的 JSON", "预览 JSON", "全局"},
		{keyExport, "Ctrl+E", "导出文件", "导出", "全局"},
		{keyStream, "Ctrl+T", "编辑传输设置", "传输", "协议表单"},
		{keyEntryList, "Ctrl+G", "打开协议条目列表", "条目列表", "协议表单"},
		{keyMigrate, "Ctrl+K", "旧形态迁移为扁平 settings（出站）", "迁移", "协议表单"},
		{keyProtocols, "F1", "选择当前聚焦字段的可选值（协议 / 枚举）", "可选值", "表单"},
		{keyUnknown, "F2", "查看未支持字段（只读）", "未支持字段", "协议表单"},
		{keyFieldNav, "F3", "逐层浏览并编辑配置字段", "字段导航", "总览 / 字段"},
		{keyGenerate, "Ctrl+N", "用 Xray 生成当前聚焦字段的 UUID / X25519 值", "生成值", "字段 / 条目表单"},
		{keyReveal, "Ctrl+B", "显示/隐藏凭据", "凭据显隐", "条目表单"},
		{keyLevels, "Ctrl+L", "编辑 policy 级别", "级别", "policy 表单"},
		{keySettings, ",", "Xray 设置", "设置", "配置库"},
		{keyHelp, "?", "帮助", "帮助", "全局"},
		{keyBack, "Esc", "返回（表单修改保留）", "返回", "全局"},
		{keyEnter, "Enter", "进入 / 下一项；表单末项应用并返回", "前往", "全局"},
		{keyUp, "↑ / k", "上移光标", "上移", "列表"},
		{keyDown, "↓ / j", "下移光标", "下移", "列表"},
		{keyTab, "Tab/Shift+Tab", "切换字段或列表", "切换字段", "表单 / 列表"},
		{keyRestore, "u", "还原当前条目", "还原", "条目列表"},
		{keyRevealList, "p", "显示/隐藏凭据（列表态）", "凭据显隐", "条目列表"},
		{"J", "J", "下移条目", "下移排序", "有序列表"},
		{"K", "K", "上移条目", "上移排序", "有序列表"},
		{"n", "n", "新建配置（空白 / 模板）/ 添加条目", "新建", "列表"},
		{"c", "c", "复制当前出站 / 路由规则", "复制", "出站 / routing"},
		{"d", "d", "删除（需确认）", "删除", "列表"},
		{"t", "t", "修改规则目标 / 打开回收站", "上下文 t", "routing / 配置库"},
		{"T", "T", "清空回收站（需确认）", "清空回收站", "配置库"},
		{"w", "w", "按使用场景引导生成条目", "向导", "列表"},
		{"e", "e", "编辑完整 JSON（列表）", "完整 JSON", "列表"},
		{keyJSON, "F4", "编辑完整 settings JSON（协议表单）", "完整 JSON", "协议表单"},
		{"b", "b", "管理 balancer", "balancer", "routing"},
		{"f", "f", "段设置", "段设置", "段表单"},
		{keyRevalidate, "r", "重新校验", "重新校验", "校验面板"},
		{keyShowAll, "a", "显示全部传输字段 / 仅显示兼容字段", "全部/兼容", "streamSettings"},
		{"R", "R", "查看 DNS tag 关联的路由规则", "DNS 关联", "dns"},
		{keySearch, "/", "搜索预览内容", "搜索", "JSON 预览"},
		{keyPageUp, "PgUp", "向上滚动预览", "上翻", "JSON 预览"},
		{keyPageDown, "PgDn", "向下滚动预览", "下翻", "JSON 预览"},
		// F5 放在最后：帮助面板是按可用高度裁剪的定长窗口，
		// 末尾新增一行只会扩大可滚动范围，不会把既有条目挤出窗口。
		{keyBlockPreview, "F5", "预览当前块的键值（结构体折叠）", "块预览", "块预览"},
	}
}

// helpText 从 keyHints 生成帮助面板，避免与按键定义分叉。
func helpText() string {
	var b strings.Builder
	b.WriteString("按键帮助\n")
	scope := ""
	for _, h := range keyHints() {
		if h.scope != scope {
			scope = h.scope
			b.WriteString("\n" + scope + "\n")
		}
		fmt.Fprintf(&b, "  %-10s %s\n", h.label, h.desc)
	}
	return b.String()
}

// footerText 从 keyHints 生成底部提示；缺失的按键静默跳过，便于各屏幕组合。
func footerText(keys ...string) string {
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		for _, h := range keyHints() {
			if h.key == key {
				short := h.short
				if short == "" {
					short = h.desc
				}
				parts = append(parts, h.label+" "+short)
				break
			}
		}
	}
	return strings.Join(parts, "  ")
}

var footerForm = footerText(keyTab, keyBack, keySave)

var footerIssues = footerText(keyEnter, keyRevalidate, keyBack)
