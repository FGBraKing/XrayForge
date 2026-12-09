package jsonx

import "testing"

// TestEqualDetectsBlankLineLoss 守护 B4-4：空行纳入 Equal，缩进宽度不纳入。
func TestEqualDetectsBlankLineLoss(t *testing.T) {
	src := "{\n  \"a\": 1,\n\n  \"b\": 2\n}\n"
	v, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	obj, ok := v.(*Object)
	if !ok {
		t.Fatalf("根不是对象: %T", v)
	}
	clone := Clone(v).(*Object)
	if !Equal(v, clone) {
		t.Fatal("克隆应相等")
	}
	if len(clone.Keys) != 2 || clone.Keys[1].BlankBefore != 1 {
		t.Fatalf("键前空行未被解析: %#v", clone.Keys)
	}

	// IndentWidth 是输出格式属性，不参与值树相等判定。
	clone.IndentWidth = 8
	if !Equal(v, clone) {
		t.Error("IndentWidth 不应影响 Equal")
	}
	clone.IndentWidth = obj.IndentWidth

	// 丢失空行必须被判失败。
	clone.Keys[1].BlankBefore = 0
	if Equal(v, clone) {
		t.Error("丢失空行未被 Equal 判失败")
	}
}

// TestEqualDetectsArrayBlankLineLoss 守护数组元素空行同样纳入 Equal。
func TestEqualDetectsArrayBlankLineLoss(t *testing.T) {
	src := "{\n  \"a\": [\n    1,\n\n    2\n  ]\n}\n"
	v, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	clone := Clone(v)
	if !Equal(v, clone) {
		t.Fatal("克隆应相等")
	}
	arr := clone.(*Object).Keys[0].Value.(*Array)
	if len(arr.BlankBefore) != 2 || arr.BlankBefore[1] != 1 {
		t.Fatalf("数组元素空行未被解析: %#v", arr.BlankBefore)
	}
	arr.BlankBefore[1] = 0
	if Equal(v, clone) {
		t.Error("丢失数组元素空行未被 Equal 判失败")
	}
}
