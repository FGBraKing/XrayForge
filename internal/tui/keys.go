package tui

// 按键定义的唯一事实来源。帮助面板与底部提示从这里生成。
const (
	keyQuit      = "ctrl+q"
	keySave      = "ctrl+s"
	keyValidate  = "ctrl+v"
	keyPreview   = "ctrl+p"
	keyExport    = "ctrl+e"
	keyStream    = "ctrl+t"
	keyEntryList = "ctrl+g"
	keyLevels    = "ctrl+l"
	keySettings  = ","
	keyHelp      = "?"
	keyBack      = "esc"
	keyRestore   = "u"
	keyEnter     = "enter"
	keyUp        = "up"
	keyDown      = "down"
)

const footerForm = "Tab/Shift+Tab 切换字段  Esc 返回（保留修改）  Ctrl+S 保存"
const footerIssues = "Enter 前往字段  r 重新校验  Esc 返回"
