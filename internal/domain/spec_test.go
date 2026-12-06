package domain

import "testing"

type specSample struct {
	Base
	Name Optional[string]
}

func TestMustRegisterAcceptsConsistentSpec(t *testing.T) {
	spec := MustRegister[specSample]("specSample", []FieldSpec{{Name: "name", GoName: "Name"}})
	if got, ok := spec.Field("NAME"); !ok || got.Name != "name" {
		t.Fatalf("大小写不敏感匹配失败: %#v, %v", got, ok)
	}
}

func TestMustRegisterRejectsMissingGoField(t *testing.T) {
	type missing struct {
		Base
	}
	defer func() {
		if recover() == nil {
			t.Fatal("不存在的 GoName 应 panic")
		}
	}()
	MustRegister[missing]("missingGoField", []FieldSpec{{Name: "x", GoName: "X"}})
}

func TestMustRegisterRejectsUnregisteredExportedField(t *testing.T) {
	type extra struct {
		Base
		Name string
	}
	defer func() {
		if recover() == nil {
			t.Fatal("未登记的导出字段应 panic")
		}
	}()
	MustRegister[extra]("extraField", nil)
}

func TestFieldSpecReturnsDeepCopy(t *testing.T) {
	min := 1.0
	spec := &TypeSpec{fields: []FieldSpec{{
		Name: "n", Enum: []string{"a"}, Min: &min,
		Condition: &Condition{Is: []string{"x"}},
	}}}
	got, _ := spec.Field("n")
	got.Enum[0] = "changed"
	*got.Min = 99
	got.Condition.Is[0] = "changed"
	again, _ := spec.Field("n")
	if again.Enum[0] != "a" || *again.Min != 1 || again.Condition.Is[0] != "x" {
		t.Fatal("调用方修改 FieldSpec 会污染声明表")
	}
}
