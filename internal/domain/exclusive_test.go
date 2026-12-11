package domain

import "testing"

// TestExclusiveDeclarationsMatchXrayErrors 守护声明表里的互斥关系：
// 每一对互斥键都必须对应上游的硬报错，不能把「优先级覆盖」误写成互斥。
// 事实出处：infra/conf/transport_security.go:188-201、transport_method.go:822-826。
func TestExclusiveDeclarationsMatchXrayErrors(t *testing.T) {
	// Xray 明确报错的互斥对。
	expected := map[string][]string{
		"REALITYSettings": {"serverName", "serverNames", "shortId", "shortIds"},
		"MASQUESettings":  {"user", "pass", "warp"},
	}
	for _, spec := range RawObjectSpecs() {
		for _, field := range spec.Fields {
			for _, other := range field.Exclusive {
				allowed, ok := expected[spec.GoName]
				if !ok {
					t.Errorf("%s.%s 声明了互斥 %q，但该对象没有已核实的互斥关系",
						spec.GoName, field.Name, other)
					continue
				}
				if !containsString(allowed, other) {
					t.Errorf("%s.%s 与 %s 的互斥未在上游核实", spec.GoName, field.Name, other)
				}
			}
		}
	}
}

// TestExclusiveIsSymmetric 守护互斥关系是双向的：
// 只在一侧声明会让界面只报出单向冲突。
func TestExclusiveIsSymmetric(t *testing.T) {
	for _, spec := range RawObjectSpecs() {
		for _, field := range spec.Fields {
			for _, other := range field.Exclusive {
				found := false
				for _, candidate := range spec.Fields {
					if candidate.Name != other {
						continue
					}
					for _, back := range candidate.Exclusive {
						if back == field.Name {
							found = true
						}
					}
				}
				if !found {
					t.Errorf("%s：%s 声明与 %s 互斥，但 %s 未反向声明",
						spec.GoName, field.Name, other, other)
				}
			}
		}
	}
}

// containsString 判断切片是否包含目标值。
func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
