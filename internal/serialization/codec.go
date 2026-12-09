package serialization

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

// typeError 携带解码时的期望与实际形状，供校验层区分「不是对象」与一般类型不符。
type typeError struct {
	Want domain.Shape
	Got  domain.Shape
}

func (e *typeError) Error() string { return fmt.Sprintf("期望 %s，实际 %s", e.Want, e.Got) }

// shapeOf 把值树节点映射为声明表的 Shape 口径。
func shapeOf(v jsonx.Value) domain.Shape {
	switch v.(type) {
	case *jsonx.Object:
		return domain.ShapeObject
	case *jsonx.Array:
		return domain.ShapeArray
	default:
		return domain.ShapeScalar
	}
}

// Decode 将值树转为领域对象。结构不符的已知字段进入 Extra 并标记 Invalid，不返回错误。
func Decode(v jsonx.Value) (*domain.Config, error) {
	cfg := &domain.Config{}
	obj, ok := v.(*jsonx.Object)
	if !ok {
		return nil, fmt.Errorf("顶层配置必须是对象，实际为 %T", v)
	}
	if err := decodeObject(obj, reflect.ValueOf(cfg).Elem(), domain.ConfigSpec, ""); err != nil {
		return nil, err
	}
	baseOf(reflect.ValueOf(cfg).Elem()).IndentWidth = obj.IndentWidth
	return cfg, nil
}

// DecodeInbound 解码单个入站条目，供会话快照还原使用。
func DecodeInbound(v jsonx.Value) (*domain.Inbound, error) {
	obj, ok := v.(*jsonx.Object)
	if !ok {
		return nil, fmt.Errorf("inbound 必须是对象")
	}
	in := &domain.Inbound{}
	if err := decodeObject(obj, reflect.ValueOf(in).Elem(), domain.InboundSpec, protocolName(obj)); err != nil {
		return nil, err
	}
	return in, nil
}

// EncodeInbound 将单个入站条目编码为值树。
func EncodeInbound(in *domain.Inbound) (jsonx.Value, error) {
	obj := &jsonx.Object{}
	if err := encodeStruct(reflect.ValueOf(in).Elem(), domain.InboundSpec, obj); err != nil {
		return nil, err
	}
	return obj, nil
}

func DecodeOutbound(v jsonx.Value) (*domain.Outbound, error) {
	obj, ok := v.(*jsonx.Object)
	if !ok {
		return nil, fmt.Errorf("outbound 必须是对象")
	}
	out := &domain.Outbound{}
	if err := decodeObject(obj, reflect.ValueOf(out).Elem(), domain.OutboundSpec, protocolName(obj)); err != nil {
		return nil, err
	}
	return out, nil
}

func EncodeOutbound(out *domain.Outbound) (jsonx.Value, error) {
	obj := &jsonx.Object{}
	if err := encodeStruct(reflect.ValueOf(out).Elem(), domain.OutboundSpec, obj); err != nil {
		return nil, err
	}
	return obj, nil
}

// Encode 将领域对象写回值树；未编辑字段复用原始字面量，注释来自 Base.Meta。
func Encode(cfg *domain.Config) (jsonx.Value, error) {
	obj := &jsonx.Object{}
	if err := encodeStruct(reflect.ValueOf(cfg).Elem(), domain.ConfigSpec, obj); err != nil {
		return nil, err
	}
	obj.IndentWidth = baseOf(reflect.ValueOf(cfg).Elem()).IndentWidth
	return obj, nil
}

func decodeObject(obj *jsonx.Object, target reflect.Value, spec *domain.TypeSpec, protocol string) error {
	base := baseOf(target)
	base.BeforeClose = append(jsonx.Comments(nil), obj.BeforeClose...)
	base.Trailing = append(jsonx.Comments(nil), obj.Trailing...)
	positions := map[string]int{}

	for idx, k := range obj.Keys {
		field, known := spec.Field(k.Name)
		duplicate := false
		canonical := k.Name
		if known {
			canonical = field.Name
			if _, ok := positions[canonical]; ok {
				duplicate = true
			} else {
				positions[canonical] = idx
			}
			if !duplicate {
				meta := base.EnsureMeta()[canonical]
				meta.Original = k.Name
				meta.Before = append(meta.Before, k.Before...)
				meta.ValueBefore = append(meta.ValueBefore, k.ValueBefore...)
				meta.After = append(meta.After, k.After...)
				meta.OriginalValue = k.Value
				meta.BlankBefore = k.BlankBefore
				meta.BlankAfter = k.BlankAfter
				if arr, ok := k.Value.(*jsonx.Array); ok {
					meta.ArrayTrailing = append(jsonx.Comments(nil), arr.BeforeClose...)
				}
				meta.Pos = idx
				base.Meta[canonical] = meta
			}
		}

		if !known {
			base.Extra = append(base.Extra, rawFromKey(k, idx, false))
			base.RawOrder = append(base.RawOrder, domain.RawRef{Kind: domain.RawExtra, Pos: len(base.Extra) - 1})
			continue
		}
		if duplicate {
			raw := rawFromKey(k, idx, false)
			raw.Duplicate = true
			if previousCaseDiffers(base.Meta[canonical].Original, k.Name) {
				raw.DuplicateCI = true
			}
			base.Extra = append(base.Extra, raw)
			base.RawOrder = append(base.RawOrder, domain.RawRef{Kind: domain.RawExtra, Pos: len(base.Extra) - 1})
			continue
		}

		fv := target.FieldByName(field.GoName)
		if !fv.IsValid() || !fv.CanSet() {
			raw := rawFromKey(k, idx, false)
			raw.Invalid = true
			base.Extra = append(base.Extra, raw)
			base.RawOrder = append(base.RawOrder, domain.RawRef{Kind: domain.RawExtra, Pos: len(base.Extra) - 1})
			continue
		}
		var err error
		if field.Shape == domain.ShapeSettings {
			err = decodeSettings(k.Value, fv, protocol)
		} else {
			err = decodeField(k.Value, fv, field)
		}
		if err != nil {
			raw := rawFromKey(k, idx, false)
			raw.Invalid = true
			var shapeErr *typeError
			if errors.As(err, &shapeErr) {
				raw.WantShape = shapeErr.Want
				raw.GotShape = shapeErr.Got
			}
			base.Extra = append(base.Extra, raw)
			base.RawOrder = append(base.RawOrder, domain.RawRef{Kind: domain.RawExtra, Pos: len(base.Extra) - 1})
			fv.SetZero()
			continue
		}
		base.Order = append(base.Order, canonical)
		base.RawOrder = append(base.RawOrder, domain.RawRef{Kind: domain.RawKnown, Name: canonical})
	}
	return nil
}

func decodeField(v jsonx.Value, fv reflect.Value, field domain.FieldSpec) error {
	if fv.Type() == reflect.TypeOf((*jsonx.Value)(nil)).Elem() {
		fv.Set(reflect.ValueOf(v))
		return nil
	}
	if isOptional(fv.Type()) {
		return decodeOptional(v, fv, field)
	}
	switch fv.Kind() {
	case reflect.String:
		s, ok := v.(*jsonx.String)
		if !ok {
			return &typeError{Want: domain.ShapeScalar, Got: shapeOf(v)}
		}
		fv.SetString(s.Decoded)
		return nil
	case reflect.Bool:
		b, ok := v.(*jsonx.Bool)
		if !ok {
			return &typeError{Want: domain.ShapeScalar, Got: shapeOf(v)}
		}
		fv.SetBool(b.V)
		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, ok := v.(*jsonx.Number)
		if !ok {
			return &typeError{Want: domain.ShapeScalar, Got: shapeOf(v)}
		}
		value, err := strconv.ParseInt(n.Raw, 10, 64)
		if err != nil {
			return fmt.Errorf("不是整数: %s", n.Raw)
		}
		fv.SetInt(value)
		return nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, ok := v.(*jsonx.Number)
		if !ok {
			return &typeError{Want: domain.ShapeScalar, Got: shapeOf(v)}
		}
		value, err := strconv.ParseUint(n.Raw, 10, 64)
		if err != nil {
			return fmt.Errorf("不是非负整数: %s", n.Raw)
		}
		fv.SetUint(value)
		return nil
	case reflect.Slice:
		arr, ok := v.(*jsonx.Array)
		if !ok {
			return &typeError{Want: domain.ShapeArray, Got: shapeOf(v)}
		}
		if fv.Type().Elem().Kind() != reflect.Pointer || fv.Type().Elem().Elem().Kind() != reflect.Struct {
			return typeMismatch(v, fv.Type().String())
		}
		return decodeStructSlice(arr, fv)
	case reflect.Pointer:
		if _, ok := v.(*jsonx.Null); ok {
			fv.SetZero()
			return nil
		}
		if fv.IsNil() {
			fv.Set(reflect.New(fv.Type().Elem()))
		}
		spec, ok := domain.SpecOf(fv.Type().Elem())
		if !ok {
			return fmt.Errorf("类型 %s 未注册声明表", fv.Type().Elem())
		}
		obj, ok := v.(*jsonx.Object)
		if !ok {
			return &typeError{Want: domain.ShapeObject, Got: shapeOf(v)}
		}
		return decodeObject(obj, fv.Elem(), spec, "")
	default:
		return fmt.Errorf("不支持的字段类型 %s", fv.Type())
	}
}

func decodeOptional(v jsonx.Value, fv reflect.Value, field domain.FieldSpec) error {
	if _, ok := v.(*jsonx.Null); ok {
		fv.Addr().MethodByName("SetNull").Call(nil)
		return nil
	}
	inner := reflect.New(fv.FieldByName("value").Type()).Elem()
	if err := decodeField(v, inner, field); err != nil {
		return err
	}
	setMethod := fv.Addr().MethodByName("Set")
	setMethod.Call([]reflect.Value{inner})
	return nil
}

func decodeStructSlice(arr *jsonx.Array, fv reflect.Value) error {
	out := reflect.MakeSlice(fv.Type(), 0, len(arr.Items))
	elemType := fv.Type().Elem()
	spec, ok := domain.SpecOf(elemType.Elem())
	if !ok {
		return fmt.Errorf("切片元素 %s 未注册", elemType.Elem())
	}
	for i, item := range arr.Items {
		obj, ok := item.(*jsonx.Object)
		if !ok {
			return &typeError{Want: domain.ShapeObject, Got: shapeOf(item)}
		}
		elem := reflect.New(elemType.Elem())
		protocol := protocolName(obj)
		if err := decodeObject(obj, elem.Elem(), spec, protocol); err != nil {
			return err
		}
		base := baseOf(elem.Elem())
		if i < len(arr.Before) {
			base.ItemBefore = append(jsonx.Comments(nil), arr.Before[i]...)
		}
		if i < len(arr.After) {
			base.ItemAfter = append(jsonx.Comments(nil), arr.After[i]...)
		}
		if i < len(arr.BlankBefore) {
			base.ItemBlankBefore = arr.BlankBefore[i]
		}
		if i < len(arr.BlankAfter) {
			base.ItemBlankAfter = arr.BlankAfter[i]
		}
		out = reflect.Append(out, elem)
	}
	fv.Set(out)
	return nil
}

// DecodeInboundSettings 在协议切换时重建 settings 强类型视图；失败时调用方保留 Raw。
func DecodeInboundSettings(v jsonx.Value, protocol string) (*domain.InboundSettings, error) {
	fv := reflect.New(reflect.TypeOf((*domain.InboundSettings)(nil))).Elem()
	if err := decodeSettings(v, fv, protocol); err != nil {
		return nil, err
	}
	return fv.Interface().(*domain.InboundSettings), nil
}

func DecodeOutboundSettings(v jsonx.Value, protocol string) (*domain.OutboundSettings, error) {
	fv := reflect.New(reflect.TypeOf((*domain.OutboundSettings)(nil))).Elem()
	if err := decodeSettings(v, fv, protocol); err != nil {
		return nil, err
	}
	return fv.Interface().(*domain.OutboundSettings), nil
}

func decodeSettings(v jsonx.Value, fv reflect.Value, protocol string) error {
	obj, ok := v.(*jsonx.Object)
	if !ok {
		return &typeError{Want: domain.ShapeObject, Got: shapeOf(v)}
	}
	wrapper := reflect.New(fv.Type().Elem())
	isInbound := fv.Type().Elem().Name() == "InboundSettings"
	protocol = canonicalProtocol(protocol)

	var target any
	var spec *domain.TypeSpec
	field := ""
	if isInbound {
		switch protocol {
		case "vless":
			target, spec, field = &domain.VLESSInboundSettings{}, domain.VLESSInboundSpec, "VLESS"
		case "socks", "mixed":
			target, spec, field = &domain.SocksInboundSettings{}, domain.SocksInboundSpec, "Socks"
		case "http":
			target, spec, field = &domain.HTTPInboundSettings{}, domain.HTTPInboundSpec, "HTTP"
		case "trojan":
			target, spec, field = &domain.TrojanInboundSettings{}, domain.TrojanInboundSpec, "Trojan"
		case "dokodemo-door", "tunnel":
			target, spec, field = &domain.DokodemoSettings{}, domain.DokodemoSpec, "Dokodemo"
		case "vmess":
			target, spec, field = &domain.VMessInboundSettings{}, domain.VMessInboundSpec, "VMess"
		case "shadowsocks":
			target, spec, field = &domain.ShadowsocksInboundSettings{}, domain.ShadowsocksInboundSpec, "Shadowsocks"
		}
	} else {
		switch protocol {
		case "socks":
			target, spec, field = &domain.SocksOutboundSettings{}, domain.SocksOutboundSpec, "Socks"
		case "http":
			target, spec, field = &domain.HTTPOutboundSettings{}, domain.HTTPOutboundSpec, "HTTP"
		case "trojan":
			target, spec, field = &domain.TrojanOutboundSettings{}, domain.TrojanOutboundSpec, "Trojan"
		case "vless":
			target, spec, field = &domain.VLESSOutboundSettings{}, domain.VLESSOutboundSpec, "VLESS"
		case "vmess":
			target, spec, field = &domain.VMessOutboundSettings{}, domain.VMessOutboundSpec, "VMess"
		case "shadowsocks":
			target, spec, field = &domain.ShadowsocksOutboundSettings{}, domain.ShadowsocksOutboundSpec, "Shadowsocks"
		case "freedom", "direct":
			target, spec, field = &domain.FreedomSettings{}, domain.FreedomSpec, "Freedom"
		case "blackhole", "block":
			target, spec, field = &domain.BlackholeSettings{}, domain.BlackholeSpec, "Blackhole"
		}
	}
	if target != nil {
		if err := decodeObject(obj, reflect.ValueOf(target).Elem(), spec, protocol); err != nil {
			return err
		}
		wrapper.Elem().FieldByName(field).Set(reflect.ValueOf(target))
	}
	// Raw 保存完整值：强类型用于表单与规则，写回时未编辑字段复用原字面量。
	wrapper.Elem().FieldByName("Raw").Set(reflect.ValueOf(v))
	fv.Set(wrapper)
	return nil
}

func canonicalProtocol(protocol string) string {
	switch strings.ToLower(protocol) {
	case "mixed":
		return "socks"
	case "tunnel":
		return "dokodemo-door"
	case "direct":
		return "freedom"
	case "block":
		return "blackhole"
	default:
		return strings.ToLower(protocol)
	}
}

func encodeStruct(target reflect.Value, spec *domain.TypeSpec, obj *jsonx.Object) error {
	if target.Kind() == reflect.Pointer {
		target = target.Elem()
	}
	base := baseOf(target)
	obj.BeforeClose = append(jsonx.Comments(nil), base.BeforeClose...)
	obj.Trailing = append(jsonx.Comments(nil), base.Trailing...)
	written := map[string]bool{}

	appendKnown := func(canonical string) error {
		field, ok := spec.Field(canonical)
		if !ok || written[field.Name] {
			return nil
		}
		fv := target.FieldByName(field.GoName)
		if !fv.CanInterface() {
			return fmt.Errorf("字段 %s.%s 不可访问", spec.TypeName, field.GoName)
		}
		meta := base.Meta[field.Name]
		name := field.Name
		if meta.Original != "" {
			name = meta.Original
		}
		key, present, err := encodeKnownField(name, fv, field, meta)
		if err != nil {
			return err
		}
		if present {
			obj.Keys = append(obj.Keys, key)
			written[field.Name] = true
		}
		return nil
	}

	if len(base.RawOrder) > 0 {
		for _, ref := range base.RawOrder {
			switch ref.Kind {
			case domain.RawKnown:
				if err := appendKnown(ref.Name); err != nil {
					return err
				}
			case domain.RawExtra:
				if ref.Pos < 0 || ref.Pos >= len(base.Extra) {
					continue
				}
				raw := base.Extra[ref.Pos]
				obj.Keys = append(obj.Keys, jsonx.Key{
					Name:        raw.Key,
					Value:       raw.Value,
					Before:      append(jsonx.Comments(nil), raw.Before...),
					After:       append(jsonx.Comments(nil), raw.After...),
					BlankBefore: raw.BlankBefore,
					BlankAfter:  raw.BlankAfter,
				})
			}
		}
	} else {
		for _, canonical := range base.Order {
			if err := appendKnown(canonical); err != nil {
				return err
			}
		}
		for _, raw := range base.Extra {
			obj.Keys = append(obj.Keys, jsonx.Key{
				Name: raw.Key, Value: raw.Value,
				Before:      append(jsonx.Comments(nil), raw.Before...),
				After:       append(jsonx.Comments(nil), raw.After...),
				BlankBefore: raw.BlankBefore,
				BlankAfter:  raw.BlankAfter,
			})
		}
	}
	for _, field := range spec.Fields() {
		if written[field.Name] {
			continue
		}
		fv := target.FieldByName(field.GoName)
		key, present, err := encodeKnownField(field.Name, fv, field, base.Meta[field.Name])
		if err != nil {
			return err
		}
		if present {
			obj.Keys = append(obj.Keys, key)
			written[field.Name] = true
		}
	}
	return nil
}

func encodeKnownField(name string, fv reflect.Value, field domain.FieldSpec, meta domain.KeyMeta) (jsonx.Key, bool, error) {
	if !fv.CanInterface() {
		return jsonx.Key{}, false, fmt.Errorf("字段 %s.%s 不可访问（类型 %s）", field.Name, field.GoName, fv.Type())
	}
	k := jsonx.Key{
		Name:        name,
		Before:      append(jsonx.Comments(nil), meta.Before...),
		ValueBefore: append(jsonx.Comments(nil), meta.ValueBefore...),
		After:       append(jsonx.Comments(nil), meta.After...),
		BlankBefore: meta.BlankBefore,
		BlankAfter:  meta.BlankAfter,
	}
	if fv.Kind() == reflect.Interface && fv.Type() == reflect.TypeOf((*jsonx.Value)(nil)).Elem() {
		if fv.IsNil() {
			return k, false, nil
		}
		current := fv.Interface().(jsonx.Value)
		k.Value = current
		if jsonx.Equal(current, meta.OriginalValue) {
			k.Value = meta.OriginalValue
		}
		return k, true, nil
	}
	if isOptional(fv.Type()) {
		addr := fv.Addr()
		if !addr.MethodByName("IsSet").Call(nil)[0].Bool() {
			return k, false, nil
		}
		if addr.MethodByName("IsNull").Call(nil)[0].Bool() {
			k.Value = &jsonx.Null{}
			return k, true, nil
		}
		inner := addr.MethodByName("Value").Call(nil)[0]
		if sameOptionalScalar(inner, meta.OriginalValue) {
			k.Value = meta.OriginalValue
			return k, true, nil
		}
		fv = inner
	} else if sameScalar(fv, meta.OriginalValue) {
		k.Value = meta.OriginalValue
		return k, true, nil
	}
	if meta.OriginalValue == nil && isZeroScalar(fv) {
		return k, false, nil
	}

	switch fv.Kind() {
	case reflect.Interface:
		if fv.IsNil() {
			return k, false, nil
		}
		k.Value = fv.Interface().(jsonx.Value)
		return k, true, nil
	case reflect.String:
		k.Value = &jsonx.String{Decoded: fv.String()}
		return k, true, nil
	case reflect.Bool:
		k.Value = &jsonx.Bool{V: fv.Bool()}
		return k, true, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		k.Value = &jsonx.Number{Raw: strconv.FormatInt(fv.Int(), 10)}
		return k, true, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		k.Value = &jsonx.Number{Raw: strconv.FormatUint(fv.Uint(), 10)}
		return k, true, nil
	case reflect.Slice:
		if fv.IsNil() {
			return k, false, nil
		}
		arr := &jsonx.Array{BeforeClose: append(jsonx.Comments(nil), meta.ArrayTrailing...)}
		for i := 0; i < fv.Len(); i++ {
			item := fv.Index(i)
			if item.Kind() != reflect.Pointer || item.IsNil() {
				continue
			}
			obj := &jsonx.Object{}
			spec, ok := domain.SpecOf(item.Elem().Type())
			if !ok {
				return k, false, fmt.Errorf("类型 %s 未注册", item.Elem().Type())
			}
			if err := encodeStruct(item.Elem(), spec, obj); err != nil {
				return k, false, err
			}
			itemBase := baseOf(item.Elem())
			arr.Before = append(arr.Before, itemBase.ItemBefore)
			arr.After = append(arr.After, itemBase.ItemAfter)
			arr.BlankBefore = append(arr.BlankBefore, itemBase.ItemBlankBefore)
			arr.BlankAfter = append(arr.BlankAfter, itemBase.ItemBlankAfter)
			arr.Trailing = append(arr.Trailing, obj.Trailing...)
			obj.Trailing = nil
			arr.Items = append(arr.Items, obj)
		}
		k.Value = arr
		return k, true, nil
	case reflect.Pointer:
		if fv.IsNil() {
			if _, ok := meta.OriginalValue.(*jsonx.Null); ok {
				k.Value = &jsonx.Null{}
				return k, true, nil
			}
			return k, false, nil
		}
		if settings, ok := fv.Interface().(*domain.InboundSettings); ok {
			return encodeSettings(name, settings, meta, k)
		}
		if settings, ok := fv.Interface().(*domain.OutboundSettings); ok {
			return encodeSettings(name, settings, meta, k)
		}
		obj := &jsonx.Object{}
		spec, ok := domain.SpecOf(fv.Elem().Type())
		if !ok {
			return k, false, fmt.Errorf("类型 %s 未注册", fv.Elem().Type())
		}
		if err := encodeStruct(fv.Elem(), spec, obj); err != nil {
			return k, false, err
		}
		k.Value = obj
		return k, true, nil
	default:
		return k, false, fmt.Errorf("不支持的编码类型 %s", fv.Type())
	}
}

func encodeSettings(name string, settings any, parentMeta domain.KeyMeta, k jsonx.Key) (jsonx.Key, bool, error) {
	if settings == nil {
		return k, false, nil
	}
	value := reflect.ValueOf(settings).Elem()
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		if field.Name == "Base" || field.Name == "Raw" {
			continue
		}
		ptr := value.Field(i)
		if ptr.Kind() != reflect.Pointer || ptr.IsNil() {
			continue
		}
		spec, ok := domain.SpecOf(ptr.Elem().Type())
		if !ok {
			continue
		}
		obj := &jsonx.Object{}
		if err := encodeStruct(ptr.Elem(), spec, obj); err != nil {
			return k, false, err
		}
		k.Value = obj
		return k, true, nil
	}
	raw := value.FieldByName("Raw")
	if raw.IsValid() && !raw.IsNil() {
		k.Value = raw.Interface().(jsonx.Value)
		return k, true, nil
	}
	if obj, ok := parentMeta.OriginalValue.(*jsonx.Object); ok {
		k.Value = obj
		return k, true, nil
	}
	return k, false, nil
}

func baseOf(target reflect.Value) *domain.Base {
	return target.FieldByName("Base").Addr().Interface().(*domain.Base)
}

func rawFromKey(k jsonx.Key, pos int, duplicate bool) domain.RawField {
	return domain.RawField{
		Key: k.Name, Value: k.Value, Before: k.Before, After: k.After,
		Pos: pos + 1, Duplicate: duplicate,
		BlankBefore: k.BlankBefore, BlankAfter: k.BlankAfter,
	}
}

func previousCaseDiffers(original, current string) bool {
	return original != current && strings.EqualFold(original, current)
}

func isOptional(t reflect.Type) bool {
	return t.Kind() == reflect.Struct && strings.HasPrefix(t.Name(), "Optional[")
}

func protocolName(obj *jsonx.Object) string {
	for _, k := range obj.Keys {
		if strings.EqualFold(k.Name, "protocol") {
			if s, ok := k.Value.(*jsonx.String); ok {
				return s.Decoded
			}
		}
	}
	return ""
}

func sameOptionalScalar(v reflect.Value, original jsonx.Value) bool {
	return sameScalar(v, original)
}

func isZeroScalar(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	default:
		return false
	}
}

func sameScalar(v reflect.Value, original jsonx.Value) bool {
	if original == nil {
		return false
	}
	switch v.Kind() {
	case reflect.String:
		s, ok := original.(*jsonx.String)
		return ok && s.Decoded == v.String()
	case reflect.Bool:
		b, ok := original.(*jsonx.Bool)
		return ok && b.V == v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, ok := original.(*jsonx.Number)
		return ok && n.Raw == strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, ok := original.(*jsonx.Number)
		return ok && n.Raw == strconv.FormatUint(v.Uint(), 10)
	default:
		return false
	}
}

func typeMismatch(v jsonx.Value, want string) error {
	return fmt.Errorf("期望 %s，实际 %T", want, v)
}
