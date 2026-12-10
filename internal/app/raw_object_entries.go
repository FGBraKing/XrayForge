package app

import (
	"errors"
	"reflect"
	"strconv"
	"strings"

	"XrayForge/internal/jsonx"
)

// RawObjectEntry 是 Raw 子对象的一个顶层键，供 TUI 做字段级结构化编辑。
// Value 对 string/number/bool 是可直接编辑的字面值；object/array 是完整 JSON 文本。
type RawObjectEntry struct {
	Key   string
	Kind  string
	Value string
}

// RawObjectEntries 按原键顺序返回 Raw 子对象的顶层键；未设置时返回空列表。
func (s *Session) RawObjectEntries(target any, goName string) ([]RawObjectEntry, error) {
	if target == nil {
		return nil, nil
	}
	field, err := rawObjectField(target, goName)
	if err != nil || field.IsNil() {
		return nil, err
	}
	object, err := rawObjectOf(field, false)
	if err != nil {
		return nil, err
	}
	entries := make([]RawObjectEntry, 0, len(object.Keys))
	for _, key := range object.Keys {
		entries = append(entries, RawObjectEntry{
			Key:   key.Name,
			Kind:  rawEntryKind(key.Value),
			Value: rawEntryValue(key.Value),
		})
	}
	return entries, nil
}

// SetRawObjectEntry 写入字段级标量值；string 按原文保存，number/bool 做语法校验。
func (s *Session) SetRawObjectEntry(target any, goName, key, kind, value string) error {
	parsed, err := rawScalarValue(kind, value)
	if err != nil {
		return err
	}
	return s.putRawObjectEntry(target, goName, key, parsed)
}

// SetRawObjectEntryJSON 写入任意 JSON 值，供 object/array/null 与完整 JSON 编辑器使用。
func (s *Session) SetRawObjectEntryJSON(target any, goName, key, raw string) error {
	parsed, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	return s.putRawObjectEntry(target, goName, key, parsed)
}

// AddRawObjectEntry 追加一个新键；已存在时拒绝，避免静默覆盖。
func (s *Session) AddRawObjectEntry(target any, goName, key, raw string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("键名不能为空")
	}
	parsed, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	object, err := s.rawObjectForWrite(target, goName)
	if err != nil {
		return err
	}
	if _, ok := rawObjectKeyIndex(object, key); ok {
		return errors.New("键 " + key + " 已存在")
	}
	object.Keys = append(object.Keys, jsonx.Key{Name: key, Value: parsed})
	s.Dirty = true
	return nil
}

// DeleteRawObjectEntry 删除一个顶层键，其余键的顺序与注释保持不变。
func (s *Session) DeleteRawObjectEntry(target any, goName, key string) error {
	field, err := rawObjectField(target, goName)
	if err != nil {
		return err
	}
	if field.IsNil() {
		return nil
	}
	object, err := rawObjectOf(field, false)
	if err != nil {
		return err
	}
	index, ok := rawObjectKeyIndex(object, key)
	if !ok {
		return nil
	}
	object.Keys = append(object.Keys[:index], object.Keys[index+1:]...)
	s.Dirty = true
	return nil
}

func (s *Session) putRawObjectEntry(target any, goName, key string, value jsonx.Value) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("键名不能为空")
	}
	object, err := s.rawObjectForWrite(target, goName)
	if err != nil {
		return err
	}
	if index, ok := rawObjectKeyIndex(object, key); ok {
		object.Keys[index].Value = value
	} else {
		object.Keys = append(object.Keys, jsonx.Key{Name: key, Value: value})
	}
	s.Dirty = true
	return nil
}

// rawObjectForWrite 在字段为空时创建空对象；只应在用户实际写入时调用。
func (s *Session) rawObjectForWrite(target any, goName string) (*jsonx.Object, error) {
	field, err := rawObjectField(target, goName)
	if err != nil {
		return nil, err
	}
	return rawObjectOf(field, true)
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

func rawObjectOf(field reflect.Value, create bool) (*jsonx.Object, error) {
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
	object, ok := value.(*jsonx.Object)
	if !ok {
		return nil, errors.New("子对象不是 JSON 对象")
	}
	return object, nil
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
