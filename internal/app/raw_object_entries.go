package app

import (
	"errors"
	"reflect"
	"strconv"
	"strings"

	"XrayForge/internal/jsonx"
)

// RawPathStep 定位 Raw JSON 中的一个节点。AtIndex=true 时使用 Index，否则使用 Key。
type RawPathStep struct {
	Key     string
	Index   int
	AtIndex bool
}

// RawKey 返回对象键路径段。
func RawKey(key string) RawPathStep { return RawPathStep{Key: key, Index: -1} }

// RawIndex 返回数组下标路径段。
func RawIndex(index int) RawPathStep { return RawPathStep{Index: index, AtIndex: true} }

// RawObjectEntry 是 Raw 节点的一个元素：对象成员有 Key，数组元素有 Index。
// Value 对 string/number/bool 是可直接编辑的字面值；object/array 是完整 JSON 文本。
type RawObjectEntry struct {
	Key   string
	Index int
	Kind  string
	Value string
}

// RawObjectEntries 按原顺序返回根对象的顶层成员。
func (s *Session) RawObjectEntries(target any, goName string) ([]RawObjectEntry, error) {
	return s.RawNodeEntries(target, goName, nil)
}

// RawNodeEntries 返回指定对象/数组节点的成员，保持原顺序。
func (s *Session) RawNodeEntries(target any, goName string, path []RawPathStep) ([]RawObjectEntry, error) {
	if target == nil {
		return nil, nil
	}
	field, err := rawObjectField(target, goName)
	if err != nil || field.IsNil() {
		return nil, err
	}
	node, err := rawNodeAt(field, path, false)
	if err != nil {
		return nil, err
	}
	switch value := node.(type) {
	case *jsonx.Object:
		entries := make([]RawObjectEntry, 0, len(value.Keys))
		for _, key := range value.Keys {
			entries = append(entries, RawObjectEntry{
				Key: key.Name, Index: -1, Kind: rawEntryKind(key.Value), Value: rawEntryValue(key.Value),
			})
		}
		return entries, nil
	case *jsonx.Array:
		entries := make([]RawObjectEntry, 0, len(value.Items))
		for i, item := range value.Items {
			entries = append(entries, RawObjectEntry{
				Index: i, Kind: rawEntryKind(item), Value: rawEntryValue(item),
			})
		}
		return entries, nil
	default:
		return nil, errors.New("当前节点不是对象或数组")
	}
}

// SetRawObjectEntry 写入根对象的一个标量成员。
func (s *Session) SetRawObjectEntry(target any, goName, key, kind, value string) error {
	return s.SetRawNodeEntry(target, goName, nil, RawObjectEntry{Key: key, Index: -1, Kind: kind}, value)
}

// SetRawNodeEntry 写入一个对象成员或数组元素；kind 决定标量解析方式。
func (s *Session) SetRawNodeEntry(target any, goName string, path []RawPathStep, entry RawObjectEntry, value string) error {
	parsed, err := rawScalarValue(entry.Kind, value)
	if err != nil {
		return err
	}
	return s.putRawNodeEntry(target, goName, path, entry, parsed)
}

// SetRawObjectEntryJSON 写入根对象的任意 JSON 值。
func (s *Session) SetRawObjectEntryJSON(target any, goName, key, raw string) error {
	parsed, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	return s.putRawNodeEntry(target, goName, nil, RawObjectEntry{Key: key, Index: -1}, parsed)
}

// SetRawNodeEntryJSON 写入任意 JSON 值，供 object/array/null 与完整 JSON 编辑器使用。
func (s *Session) SetRawNodeEntryJSON(target any, goName string, path []RawPathStep, entry RawObjectEntry, raw string) error {
	parsed, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	return s.putRawNodeEntry(target, goName, path, entry, parsed)
}

// AddRawObjectEntry 在根对象追加一个新键；已存在时拒绝，避免静默覆盖。
func (s *Session) AddRawObjectEntry(target any, goName, key, raw string) error {
	return s.AddRawNodeEntry(target, goName, nil, key, raw)
}

// AddRawNodeEntry 在对象中追加键，或在数组末尾追加元素。
func (s *Session) AddRawNodeEntry(target any, goName string, path []RawPathStep, key, raw string) error {
	parsed, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	field, err := rawObjectField(target, goName)
	if err != nil {
		return err
	}
	node, err := rawNodeAt(field, path, true)
	if err != nil {
		return err
	}
	switch parent := node.(type) {
	case *jsonx.Object:
		key = strings.TrimSpace(key)
		if key == "" {
			return errors.New("键名不能为空")
		}
		if _, ok := rawObjectKeyIndex(parent, key); ok {
			return errors.New("键 " + key + " 已存在")
		}
		parent.Keys = append(parent.Keys, jsonx.Key{Name: key, Value: parsed})
	case *jsonx.Array:
		parent.Items = append(parent.Items, parsed)
	default:
		return errors.New("当前节点不支持新增成员")
	}
	s.Dirty = true
	return nil
}

// DeleteRawObjectEntry 删除根对象的一个顶层键。
func (s *Session) DeleteRawObjectEntry(target any, goName, key string) error {
	return s.DeleteRawNodeEntry(target, goName, nil, RawObjectEntry{Key: key, Index: -1})
}

// DeleteRawNodeEntry 删除对象成员或数组元素，其余成员顺序与注释保持不变。
func (s *Session) DeleteRawNodeEntry(target any, goName string, path []RawPathStep, entry RawObjectEntry) error {
	field, err := rawObjectField(target, goName)
	if err != nil {
		return err
	}
	if field.IsNil() {
		return nil
	}
	node, err := rawNodeAt(field, path, false)
	if err != nil {
		return err
	}
	switch parent := node.(type) {
	case *jsonx.Object:
		index, ok := rawObjectKeyIndex(parent, entry.Key)
		if !ok {
			return nil
		}
		parent.Keys = append(parent.Keys[:index], parent.Keys[index+1:]...)
	case *jsonx.Array:
		index := entry.Index
		if index < 0 || index >= len(parent.Items) {
			return nil
		}
		parent.Items = append(parent.Items[:index], parent.Items[index+1:]...)
	default:
		return errors.New("当前节点不支持删除")
	}
	s.Dirty = true
	return nil
}

// RawNodeKind 返回节点的 JSON 类型（object/array/string/number/bool/null）。
func (s *Session) RawNodeKind(target any, goName string, path []RawPathStep) (string, error) {
	if target == nil {
		return "object", nil
	}
	field, err := rawObjectField(target, goName)
	if err != nil || field.IsNil() {
		return "object", err
	}
	node, err := rawNodeAt(field, path, false)
	if err != nil {
		return "", err
	}
	return rawEntryKind(node), nil
}

// RawNodeJSON 返回任意节点的完整 JSON；空根对象返回空串。
func (s *Session) RawNodeJSON(target any, goName string, path []RawPathStep) (string, error) {
	if target == nil {
		return "", nil
	}
	field, err := rawObjectField(target, goName)
	if err != nil || field.IsNil() {
		return "", err
	}
	node, err := rawNodeAt(field, path, false)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(jsonx.Stringify(node))), nil
}

// SetRawNodeJSON 整体替换根字段或指定节点。
func (s *Session) SetRawNodeJSON(target any, goName string, path []RawPathStep, raw string) error {
	parsed, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	if len(path) == 0 {
		return s.SetRawField(target, goName, raw)
	}
	field, err := rawObjectField(target, goName)
	if err != nil {
		return err
	}
	parent, err := rawNodeAt(field, path[:len(path)-1], true)
	if err != nil {
		return err
	}
	step := path[len(path)-1]
	switch node := parent.(type) {
	case *jsonx.Object:
		index, ok := rawObjectKeyIndex(node, step.Key)
		if !ok {
			return errors.New("目标键不存在")
		}
		node.Keys[index].Value = parsed
	case *jsonx.Array:
		if step.Index < 0 || step.Index >= len(node.Items) {
			return errors.New("目标下标不存在")
		}
		node.Items[step.Index] = parsed
	default:
		return errors.New("目标节点不可写")
	}
	s.Dirty = true
	return nil
}

func (s *Session) putRawNodeEntry(target any, goName string, path []RawPathStep, entry RawObjectEntry, value jsonx.Value) error {
	field, err := rawObjectField(target, goName)
	if err != nil {
		return err
	}
	node, err := rawNodeAt(field, path, true)
	if err != nil {
		return err
	}
	switch parent := node.(type) {
	case *jsonx.Object:
		index, ok := rawObjectKeyIndex(parent, entry.Key)
		if ok {
			parent.Keys[index].Value = value
		} else {
			parent.Keys = append(parent.Keys, jsonx.Key{Name: entry.Key, Value: value})
		}
	case *jsonx.Array:
		if entry.Index < 0 || entry.Index >= len(parent.Items) {
			return errors.New("目标下标不存在")
		}
		parent.Items[entry.Index] = value
	default:
		return errors.New("当前节点不可写")
	}
	s.Dirty = true
	return nil
}

func rawObjectField(target any, goName string) (reflect.Value, error) {
	if target == nil {
		return reflect.Value{}, errors.New("子对象不可用")
	}
	value := reflect.ValueOf(target)
	if value.Kind() != reflect.Pointer || value.IsNil() || value.Elem().Kind() != reflect.Struct {
		return reflect.Value{}, errors.New("子对象不可用")
	}
	field := value.Elem().FieldByName(goName)
	if !field.IsValid() || !field.CanSet() {
		return reflect.Value{}, errors.New("字段不可写")
	}
	return field, nil
}

// rawNodeAt 从 Raw 字段出发按路径定位；create=true 时允许空根对象。
func rawNodeAt(field reflect.Value, path []RawPathStep, create bool) (jsonx.Value, error) {
	if field.IsNil() {
		if !create {
			return &jsonx.Object{}, nil
		}
		object := &jsonx.Object{}
		field.Set(reflect.ValueOf(object))
		return object, nil
	}
	value, ok := field.Interface().(jsonx.Value)
	if !ok {
		return nil, errors.New("字段不是 JSON 值")
	}
	for _, step := range path {
		switch parent := value.(type) {
		case *jsonx.Object:
			index, ok := rawObjectKeyIndex(parent, step.Key)
			if !ok {
				return nil, errors.New("路径中的键不存在：" + step.Key)
			}
			value = parent.Keys[index].Value
		case *jsonx.Array:
			if step.Index < 0 || step.Index >= len(parent.Items) {
				return nil, errors.New("路径中的数组下标不存在")
			}
			value = parent.Items[step.Index]
		default:
			return nil, errors.New("路径穿过了标量节点")
		}
	}
	if value == nil {
		return &jsonx.Object{}, nil
	}
	return value, nil
}

// ValidateRawJSON 检查 JSON/JSONC 语法，供表现层显示即时状态而不接触值树。
func ValidateRawJSON(raw string) error {
	_, err := jsonx.Parse([]byte(raw))
	return err
}

func rawObjectKeyIndex(object *jsonx.Object, key string) (int, bool) {
	for i, item := range object.Keys {
		if item.Name == key {
			return i, true
		}
	}
	return 0, false
}

func rawEntryKind(value jsonx.Value) string {
	switch value.(type) {
	case *jsonx.String:
		return "string"
	case *jsonx.Number:
		return "number"
	case *jsonx.Bool:
		return "bool"
	case *jsonx.Object:
		return "object"
	case *jsonx.Array:
		return "array"
	default:
		return "null"
	}
}

func rawEntryValue(value jsonx.Value) string {
	switch x := value.(type) {
	case *jsonx.String:
		return x.Decoded
	case *jsonx.Number:
		return x.Raw
	case *jsonx.Bool:
		return strconv.FormatBool(x.V)
	case *jsonx.Null:
		return "null"
	default:
		return strings.TrimSpace(string(jsonx.Stringify(value)))
	}
}

func rawScalarValue(kind, value string) (jsonx.Value, error) {
	switch kind {
	case "string":
		return &jsonx.String{Decoded: value}, nil
	case "number":
		parsed, err := jsonx.Parse([]byte(value))
		if err != nil {
			return nil, err
		}
		if _, ok := parsed.(*jsonx.Number); !ok {
			return nil, errors.New("不是合法数字")
		}
		return parsed, nil
	case "bool":
		parsed, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return nil, errors.New("不是合法布尔值（true / false）")
		}
		return &jsonx.Bool{V: parsed}, nil
	case "null":
		return &jsonx.Null{}, nil
	default:
		return nil, errors.New("复杂值请使用 JSON 编辑器")
	}
}
