# ADR-0013：F1 泛化为字段可选值选择器

- 状态：已接受
- 日期：2026-12-10
- 修订：[ADR-0012](./0012-template-expansion-and-protocol-picker.md) 中 F1 仅用于协议选择的描述由本 ADR 泛化；原 ADR 保留为历史

## 背景

ADR-0012 把 `F1` 从只读协议清单改为协议选择器。业主 2026-12-10 进一步要求：凡是取值范围有限且确定的字段（包括协议），都应通过类似快捷键展示可选值并供用户选择；`F1` 不应专属协议。

当前 `FieldSpec.Enum` 已在 `internal/domain` 声明 17 处（10 个键名），覆盖 SOCKS auth、VLESS flow、VMess security、Shadowsocks method、freedom 策略、logLevel、DNS queryStrategy、routing domainStrategy、stream network/security；但 `internal/tui` 从未消费这些 Enum，相关字段都是普通文本框。协议名单来自 `domain.ProtocolNames`，不属于 `FieldSpec.Enum`。

## 决策

1. **F1 语义改为「当前聚焦字段的可选值」**：协议字段列出协议，其他有 `Enum` 的字段列出该字段允许值；无可选值时给出提示且不修改配置。`F2` / `F4` 语义不变。
2. **取值只来自已核实声明表**：枚举值取 `FieldSpec.Enum`，过滤 `RemovedEnum` 与 `ShapeRaw`；空串仅在声明显式包含时展示；`EnumFallback` 不构成可选项，不按 `Default` 补值。
3. **范围**：本批覆盖协议与 17 个 `ShapeScalar` 枚举声明；`sniffing.destOverride` 是 ShapeRaw 数组，仍用 `F4`；`dns.servers[].queryStrategy` 与 `ShadowsocksUser.method` 尚无 Enum 声明，本批不补值、不猜值。
4. **写回复用现有绑定**：选中值写回各表单已有的 `*string` / `streamScalarForm.value`，由原 `commit()` 序列化进会话；`Esc` 取消不写回。不改 `domain` / `serialization` / `jsonx`。
5. **协议行为保持**：协议字段的 `F1` 仍走原清单、默认模板只用于空白条目、已有 `Raw` 保留；本 ADR 只改变入口语义，不改变 ADR-0012 的数据决策。
6. **模板存储不变**：14 份模板继续内嵌；外置目录若要做，另立批次。

## 备选方案

| 方案 | 不采用的原因 |
|---|---|
| 用 `huh.NewSelect` 替换输入框 | 其默认键位与项目按键语义存在冲突（如 `/`、`Ctrl+E`），且要重写四类表单的提交绑定 |
| 从校验规则或 Xray 源码实时推导取值 | 绕过声明表这一唯一事实来源，无法保证已核实与可复现 |
| F1 打开全局字段面板先选字段再选值 | 多一步交互、需要构造字段路径与上下文；用户确认按当前聚焦字段操作 |
| 新增 F3 作为选值键 | 与 F1 新语义重复，增加按键负担 |

## 后果

- 正面：有限取值字段统一用同一快捷键操作；值只来自声明表，不会写出未核实值；无损往返与三态保持原样。
- 负面：F1 变成上下文相关键，必须在所有相关表单 Footer、帮助与文档中同步说明；Raw 类型枚举（destOverride）和无声明字段仍需 `F4` 或后续补声明。
