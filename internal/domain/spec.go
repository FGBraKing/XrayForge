package domain

import (
	"fmt"
	"reflect"
)

// Shape 描述字段的 JSON 结构形状。
type Shape string

const (
	ShapeAuto     Shape = ""
	ShapeScalar   Shape = "scalar"
	ShapeObject   Shape = "object"
	ShapeArray    Shape = "array"
	ShapeRaw      Shape = "raw"
	ShapeSettings Shape = "settings"
)

// Condition 描述条件依赖；仅在 Verified=true 时参与校验。
type Condition struct {
	When string
	Is   []string
	// UnlessPresent 中任一字段存在且非 null 时，条件不成立（如 clients 覆盖 users）。
	UnlessPresent []string
	Require       []string
	Forbid        []string
	Source        string
}

// FieldKind 区分 JSON 键与协议分派槽位；后者不是上游 JSON 键，不参与出处守护。
type FieldKind string

const (
	FieldKindJSON     FieldKind = ""
	FieldKindDispatch FieldKind = "dispatch"
)

// FieldSpec 是键名与约束的唯一事实来源。约束只在 Verified 时生效。
type FieldSpec struct {
	Name     string
	GoName   string
	Shape    Shape
	Required bool
	Enum     []string
	// EnumFold 表示 Xray 比较前会 strings.ToLower；否则大小写敏感。
	EnumFold bool
	// EnumFallback 表示未知值不会让 Build 失败，而是回退到默认行为；校验给 warning。
	EnumFallback bool
	// RemovedEnum 列出仍能在旧文档/样本中见到、但 26.11.9 明确报错的取值。
	RemovedEnum []string
	Min         *float64
	Max         *float64
	// Pattern 目前支持 "xray-uuid"（common/uuid.ParseString 的宽松规则）。
	Pattern string
	// Value 是标量值的形态；空串表示不做形态校验。
	Value ValueShape
	// Exclusive 列出与本字段互斥的同层键名；两键同时出现时界面提示冲突。
	Exclusive []string
	Condition *Condition
	Secret    bool
	Since     string
	Until     string
	Kind      FieldKind
	// Source 是键名出处，必须指向含 json tag 的行。
	Source string
	// ConstraintSource 是约束出处，可指向 Build() 等校验逻辑，含语义说明。
	ConstraintSource string
	Verified         bool
	Default          string
}

// Rule 汇总本字段的值规则，供编辑与校验共用。
// Min / Max 只在没有登记 Value 形态时带入：登记了形态的字段由形态自身表达范围，
// 避免把「校验层的数值下限」误当成「文本层不可为 0」——例如端口的 Min=1
// 表示「填了就要 ≥1」，而 0 在声明表里是未设置的零值。
// EnumFallback 字段不把 Enum 计入规则：未知取值在 Xray 侧是静默回退而非错误，
// 由校验层给 warning；这里放行与之一致。
func (f FieldSpec) Rule() ValueRule {
	rule := ValueRule{
		Kind:     f.Value,
		EnumFold: f.EnumFold,
		Pattern:  f.Pattern,
	}
	if f.Value == "" {
		rule.Min = f.Min
		rule.Max = f.Max
	}
	if !f.EnumFallback {
		rule.Enum = f.Enum
	}
	return rule
}

// TypeSpec 是一个结构体类型的不可变声明表。
type TypeSpec struct {
	TypeName string
	GoType   reflect.Type
	fields   []FieldSpec
	byName   map[string]int
	byGoName map[string]int
}

func (s *TypeSpec) Fields() []FieldSpec {
	out := make([]FieldSpec, len(s.fields))
	for i, f := range s.fields {
		out[i] = cloneField(f)
	}
	return out
}

func (s *TypeSpec) Field(name string) (FieldSpec, bool) {
	if i, ok := s.byName[name]; ok {
		return cloneField(s.fields[i]), true
	}
	// Xray 的键匹配大小写不敏感；声明表同时保存规范拼写。
	for i, f := range s.fields {
		if equalFoldASCII(f.Name, name) {
			return cloneField(s.fields[i]), true
		}
	}
	return FieldSpec{}, false
}

func cloneField(f FieldSpec) FieldSpec {
	f.Enum = append([]string(nil), f.Enum...)
	f.RemovedEnum = append([]string(nil), f.RemovedEnum...)
	f.Exclusive = append([]string(nil), f.Exclusive...)
	if f.Min != nil {
		v := *f.Min
		f.Min = &v
	}
	if f.Max != nil {
		v := *f.Max
		f.Max = &v
	}
	if f.Condition != nil {
		c := *f.Condition
		c.Is = append([]string(nil), c.Is...)
		c.UnlessPresent = append([]string(nil), c.UnlessPresent...)
		c.Require = append([]string(nil), c.Require...)
		c.Forbid = append([]string(nil), c.Forbid...)
		f.Condition = &c
	}
	return f
}

func (s *TypeSpec) FieldByGoName(goName string) (FieldSpec, bool) {
	i, ok := s.byGoName[goName]
	if !ok {
		return FieldSpec{}, false
	}
	return s.fields[i], true
}

// registry 只允许在包初始化阶段写入；初始化完成后只读。
var registry = newSpecRegistry()

type specRegistry struct {
	m map[reflect.Type]*TypeSpec
}

func newSpecRegistry() *specRegistry {
	return &specRegistry{m: make(map[reflect.Type]*TypeSpec)}
}

// MustRegister 注册声明表并双向校验：GoName 必须存在，导出字段必须全部覆盖。
func MustRegister[T any](typeName string, fields []FieldSpec) *TypeSpec {
	var zero T
	t := reflect.TypeOf(zero)
	if t.Kind() != reflect.Struct {
		panic(fmt.Sprintf("domain: %s 必须是结构体", typeName))
	}
	spec := &TypeSpec{
		TypeName: typeName,
		GoType:   t,
		byName:   make(map[string]int, len(fields)),
		byGoName: make(map[string]int, len(fields)),
	}
	for _, f := range fields {
		spec.fields = append(spec.fields, cloneField(f))
	}
	for i, f := range fields {
		if f.Name == "" || f.GoName == "" {
			panic(fmt.Sprintf("domain: %s 第 %d 个字段缺少 Name/GoName", typeName, i))
		}
		if _, exists := spec.byName[f.Name]; exists {
			panic(fmt.Sprintf("domain: %s 重复声明键 %s", typeName, f.Name))
		}
		sf, ok := t.FieldByName(f.GoName)
		if !ok {
			panic(fmt.Sprintf("domain: %s.%s 不存在（键 %s）", typeName, f.GoName, f.Name))
		}
		if sf.PkgPath != "" {
			panic(fmt.Sprintf("domain: %s.%s 必须导出", typeName, f.GoName))
		}
		spec.byName[f.Name] = i
		spec.byGoName[f.GoName] = i
	}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.PkgPath != "" || sf.Anonymous && sf.Type == reflect.TypeOf(Base{}) {
			continue
		}
		if _, ok := spec.byGoName[sf.Name]; !ok {
			panic(fmt.Sprintf("domain: %s 的导出字段 %s 未在声明表登记", typeName, sf.Name))
		}
	}
	if _, exists := registry.m[t]; exists {
		panic(fmt.Sprintf("domain: 类型 %s 重复注册", t))
	}
	registry.m[t] = spec
	return spec
}

// SpecOf 返回已注册类型的声明表。
func SpecOf(t reflect.Type) (*TypeSpec, bool) {
	s, ok := registry.m[t]
	return s, ok
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
