# 配置模型规则

> 机制见 [design/domain-model.md](../design/domain-model.md)、[design/serialization.md](../design/serialization.md)；字段规范见 [design/config-spec.md](../design/config-spec.md)。

## 1. 规范是事实来源

- Xray-core 的配置规范是唯一事实来源：字段、类型、必填性、默认值、校验规则都来自官方文档与对应版本源码。
- 不臆造字段、默认值或校验规则。
- 不对 Xray-core 的行为做假设：先对照 `reference/Xray-core` 核实；无法核实的必须标为假设并登记到 [oq.md](../oq.md)。
- 未文档化的行为不得实现，除非明确标注为假设。
- 字段的 `Source` 必须指向 `reference/Xray-core` 下的具体文件与行号；出处见 [reference.md](../reference.md)。
- 未核实的字段（`Verified=false`）可以编辑、可以往返，但**不参与约束校验**——宁可少报，不误报。

## 2. 无损

- 不静默丢弃不支持的字段：未知键、未知协议、未支持段一律原样保留。
- 保留数组的语义顺序；保留对象的键顺序与键的原始拼写。
- 保留注释（按原位写回）。
- 保留数字与字符串的原始字面量。
- 导入不做归一化，不补默认值。

## 3. 三态与默认值

- 区分「键不存在」「值为 `null`」「值为空（`[]` / `{}` / `""`）」与「默认值」，不得互相归一化。
- 界面不把 Xray 的默认值写成显式字段，除非用户主动设置。
- 显式维护配置版本兼容性：首版只对齐一个版本（[version-compatibility.md](../version-compatibility.md)）。

## 4. 凭据

- 不在日志、错误报告、诊断信息中暴露凭据。
- 含凭据的临时文件必须私有（目录 0700 / 文件 0600）并在用完后删除。
- 受管配置文件与数据目录同样使用受限权限。
