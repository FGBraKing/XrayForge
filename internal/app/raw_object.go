package app

import (
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"XrayForge/internal/jsonx"
)

type rawFieldKind int

const (
	rawString rawFieldKind = iota
	rawStringList
	rawPortList
	rawAddress
	rawInteger
	rawSignedInteger
	rawBool
	rawJSONObject
)

// rawObjectValues 把 Raw 对象的已知键转成表单文本；数组按行展示。
func rawObjectValues(v jsonx.Value, keys []string) map[string]string {
	obj, ok := v.(*jsonx.Object)
	if !ok {
		return nil
	}
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		out[key] = rawFieldText(obj, key)
	}
	return out
}

func rawFieldText(obj *jsonx.Object, key string) string {
	for _, k := range obj.Keys {
		if !strings.EqualFold(k.Name, key) {
			continue
		}
		switch value := k.Value.(type) {
		case *jsonx.String:
			return value.Decoded
		case *jsonx.Number:
			return value.Raw
		case *jsonx.Bool:
			return strconv.FormatBool(value.V)
		case *jsonx.Array:
			parts := make([]string, 0, len(value.Items))
			for _, item := range value.Items {
				if text, ok := item.(*jsonx.String); ok {
					parts = append(parts, text.Decoded)
				} else {
					parts = append(parts, strings.TrimSpace(string(jsonx.Stringify(item))))
				}
			}
			return strings.Join(parts, "\n")
		case *jsonx.Object:
			return strings.TrimSpace(string(jsonx.Stringify(value)))
		case *jsonx.Null:
			return ""
		default:
			return strings.TrimSpace(string(jsonx.Stringify(k.Value)))
		}
	}
	return ""
}

// updateRawObject 只触碰 values 中的键；文本未变化时保留原始字面量、注释与键位置。
func updateRawObject(v jsonx.Value, values map[string]string, kinds map[string]rawFieldKind) error {
	obj, ok := v.(*jsonx.Object)
	if !ok {
		return errors.New("JSON 值必须是对象")
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	type pending struct {
		remove bool
		value  jsonx.Value
	}
	pendingUpdates := make(map[string]pending)
	// 先校验全部新值，再统一写入，避免合法字段已改、非法字段报错的半更新状态。
	for _, key := range keys {
		text := strings.TrimSpace(values[key])
		if text == rawFieldText(obj, key) {
			continue
		}
		if text == "" {
			pendingUpdates[key] = pending{remove: true}
			continue
		}
		v, err := parseRawField(text, kinds[key])
		if err != nil {
			return errors.New(key + ": " + err.Error())
		}
		pendingUpdates[key] = pending{value: v}
	}
	for _, key := range keys {
		update, ok := pendingUpdates[key]
		if !ok {
			continue
		}
		if update.remove {
			removeRawObjectKey(obj, key)
		} else {
			writeRawValue(obj, key, update.value)
		}
	}
	return nil
}

func setRawField(obj *jsonx.Object, key, text string, kind rawFieldKind) error {
	if text == "" {
		removeRawObjectKey(obj, key)
		return nil
	}
	value, err := parseRawField(text, kind)
	if err != nil {
		return err
	}
	writeRawValue(obj, key, value)
	return nil
}

func writeRawValue(obj *jsonx.Object, key string, value jsonx.Value) {
	for i := range obj.Keys {
		if strings.EqualFold(obj.Keys[i].Name, key) {
			obj.Keys[i].Value = value
			return
		}
	}
	obj.Keys = append(obj.Keys, jsonx.Key{Name: key, Value: value})
}

func parseRawField(text string, kind rawFieldKind) (jsonx.Value, error) {
	switch kind {
	case rawString:
		return jsonString(text), nil
	case rawStringList:
		parts := splitLinesOrComma(text)
		arr := &jsonx.Array{}
		for _, part := range parts {
			arr.Items = append(arr.Items, jsonString(part))
		}
		return arr, nil
	case rawPortList:
		if isDecimal(text) {
			return &jsonx.Number{Raw: text}, nil
		}
		return jsonString(text), nil
	case rawAddress:
		if strings.HasPrefix(text, "{") {
			v, err := jsonx.Parse([]byte(text))
			if err != nil {
				return nil, err
			}
			return v, nil
		}
		return jsonString(text), nil
	case rawInteger, rawSignedInteger:
		if kind == rawSignedInteger && strings.HasPrefix(text, "-") {
			if !isDecimal(strings.TrimPrefix(text, "-")) {
				return nil, errors.New("必须是整数")
			}
		} else if !isDecimal(text) {
			return nil, errors.New("必须是非负整数")
		}
		return &jsonx.Number{Raw: text}, nil
	case rawBool:
		b, err := strconv.ParseBool(text)
		if err != nil {
			return nil, errors.New("必须是 true 或 false")
		}
		return &jsonx.Bool{V: b}, nil
	case rawJSONObject:
		v, err := jsonx.Parse([]byte(text))
		if err != nil {
			return nil, err
		}
		if _, ok := v.(*jsonx.Object); !ok {
			return nil, errors.New("必须是 JSON 对象")
		}
		return v, nil
	default:
		return nil, errors.New("不支持的字段类型")
	}
}

func jsonString(value string) *jsonx.String {
	data, _ := json.Marshal(value)
	return &jsonx.String{Decoded: value, Raw: string(data)}
}

func isDecimal(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// RawFieldJSON 返回域结构中 Raw 字段的可编辑 JSON；空值返回空串。
func (s *Session) RawFieldJSON(target any, goName string) string {
	if target == nil {
		return ""
	}
	field := reflect.ValueOf(target).Elem().FieldByName(goName)
	if !field.IsValid() || !field.CanInterface() {
		return ""
	}
	switch field.Kind() {
	case reflect.Interface, reflect.Pointer, reflect.Slice, reflect.Map:
		if field.IsNil() {
			return ""
		}
	default:
		return ""
	}
	value, ok := field.Interface().(jsonx.Value)
	if !ok {
		return ""
	}
	return strings.TrimSpace(string(jsonx.Stringify(value)))
}

// SetStringField 写入已建模的字符串字段（用于多行 script）。
func (s *Session) SetStringField(target any, goName, value string) error {
	field := reflect.ValueOf(target).Elem().FieldByName(goName)
	if !field.IsValid() || !field.CanSet() || field.Kind() != reflect.String {
		return errors.New("字符串字段不可写")
	}
	if field.String() == value {
		return nil
	}
	field.SetString(value)
	s.Dirty = true
	return nil
}

// SetRawField 解析段表单中的 Raw JSON，并写入声明表对应的接口字段。
// target 必须是指向域结构的指针；TUI 不直接接触 jsonx。
func (s *Session) SetRawField(target any, goName, raw string) error {
	if target == nil {
		return errors.New("段结构不可用")
	}
	field := reflect.ValueOf(target).Elem().FieldByName(goName)
	if !field.IsValid() || !field.CanSet() {
		return errors.New("字段不可写")
	}
	if strings.TrimSpace(raw) == "" {
		field.SetZero()
		s.Dirty = true
		return nil
	}
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	if reflect.TypeOf(v).AssignableTo(field.Type()) {
		field.Set(reflect.ValueOf(v))
	} else if field.Kind() == reflect.Interface && reflect.TypeOf(v).Implements(field.Type()) {
		field.Set(reflect.ValueOf(v))
	} else {
		return errors.New("JSON 形状与字段不符")
	}
	s.Dirty = true
	return nil
}

func removeRawObjectKey(obj *jsonx.Object, key string) {
	for i := range obj.Keys {
		if strings.EqualFold(obj.Keys[i].Name, key) {
			obj.Keys = append(obj.Keys[:i], obj.Keys[i+1:]...)
			return
		}
	}
}

func splitLinesOrComma(text string) []string {
	parts := strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == ',' })
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
