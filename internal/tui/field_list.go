package tui

import (
	"fmt"
	"reflect"
	"strings"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/domain"
)

// fieldListScreen 编辑声明表中的强类型对象列表；新增条目在首次实际写回前不挂载。
type fieldListScreen struct {
	app     *App
	spec    domain.FieldSpec
	value   reflect.Value
	elem    *domain.TypeSpec
	path    string
	cursor  int
	confirm bool
	reveal  bool
	onDirty func()
}

func newFieldListScreen(a *App, spec domain.FieldSpec, value reflect.Value, elem *domain.TypeSpec, path string, onDirty func()) *fieldListScreen {
	return &fieldListScreen{app: a, spec: spec, value: value, elem: elem, path: path, onDirty: onDirty}
}

func (s *fieldListScreen) Kind() screenKind { return screenFieldList }
func (s *fieldListScreen) Footer() string {
	return footerText(keyEnter, "n", "d", "J", "K", keyRevealList, keyBack)
}
func (s *fieldListScreen) count() int { return s.value.Len() }

func (s *fieldListScreen) item(index int) reflect.Value {
	item := s.value.Index(index)
	if item.IsNil() {
		item.Set(reflect.New(item.Type().Elem()))
	}
	return item
}

func (s *fieldListScreen) dirty() {
	if s.app.session != nil {
		s.app.session.MarkDirty()
	}
	if s.onDirty != nil {
		s.onDirty()
	}
}

func (s *fieldListScreen) open(index int) {
	item := s.item(index)
	path := fmt.Sprintf("%s[%d]", s.path, index)
	s.app.push(newFieldNavScreen(s.app, s.spec.Name, path, item, s.elem, s.dirty))
}

func (s *fieldListScreen) add() {
	pointer := reflect.New(s.value.Type().Elem().Elem())
	path := fmt.Sprintf("%s[%d]", s.path, s.count())
	appended := false
	screen := newFieldNavScreen(s.app, s.spec.Name, path, pointer, s.elem, func() {
		if !appended {
			s.value.Set(reflect.Append(s.value, pointer))
			appended = true
		}
		s.dirty()
	})
	s.app.push(screen)
}

func (s *fieldListScreen) remove(index int) {
	value := reflect.AppendSlice(s.value.Slice(0, index), s.value.Slice(index+1, s.value.Len()))
	s.value.Set(value)
	if s.cursor >= s.count() {
		s.cursor = max(0, s.count()-1)
	}
	s.dirty()
}

func (s *fieldListScreen) move(index, delta int) {
	target := index + delta
	if target < 0 || target >= s.count() {
		return
	}
	current := s.value.Index(index)
	s.value.Index(index).Set(s.value.Index(target))
	s.value.Index(target).Set(current)
	s.cursor = target
	s.dirty()
}

func (s *fieldListScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	if s.confirm {
		switch key.String() {
		case "y", keyEnter:
			s.remove(s.cursor)
			s.confirm = false
		case "n", keyBack:
			s.confirm = false
		}
		return s, nil
	}
	switch key.String() {
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < s.count()-1 {
			s.cursor++
		}
	case "J":
		s.move(s.cursor, 1)
	case "K":
		s.move(s.cursor, -1)
	case keyRevealList:
		s.reveal = !s.reveal
	case "n":
		s.add()
	case "d":
		if s.count() > 0 {
			s.confirm = true
		}
	case keyEnter:
		if s.count() > 0 {
			s.open(s.cursor)
		}
	case keyBack:
		s.app.pop()
	}
	return s, nil
}

func (s *fieldListScreen) View(width int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s\n\n", titleStyle.Render(s.spec.Name), hintStyle.Render(s.path))
	start, end := listWindow(s.cursor, s.count(), s.app.listLimit())
	for i := start; i < end; i++ {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		fmt.Fprintf(&b, "%s%d  %s\n", marker, i+1, typedEntryLabel(s.value.Index(i), s.elem, s.reveal))
	}
	if s.count() == 0 {
		b.WriteString("（空；按 n 新增）\n")
	}
	if s.confirm {
		b.WriteString("\n" + warnStyle.Render("确认删除该条目？ y/Enter 删除，n/Esc 取消") + "\n")
	}
	if s.app.message != "" {
		b.WriteString("\n" + s.app.message + "\n")
	}
	return b.String()
}
