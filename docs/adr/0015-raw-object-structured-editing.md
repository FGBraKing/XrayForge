# ADR-0015：Raw 子对象的字段级结构化编辑

- 状态：已接受
- 日期：2026-12-11
- 关联：修订 [ADR-0014](./0014-server-templates-and-field-navigation.md) §6「`ShapeRaw` 子对象仍走 F4」；延续 [ADR-0006](./0006-field-spec-single-source.md) 与 [ADR-0010](./0010-full-field-spec-verification.md)；审查来源 [reviews/2026-12-11-ui-compatibility-review.md](../reviews/2026-12-11-ui-compatibility-review.md) B3

## 背景

`streamSettings` 的 TLS、REALITY、各传输设置与 `sockopt` 在领域模型中保持 `jsonx.Value`，用于无损往返（ADR-0006、[config-spec.md](../design/config-spec.md) §3）。TUI 此前对这些字段直接打开整块 JSON 编辑器，用户无法从界面看到键名、类型与当前值，编辑 `serverName` 等单个键也必须手工维护整段 JSON。

审查 B3 要求「Raw 子对象结构化编辑 + 未知键原样保留 + 完整 JSON 兜底」。本批不一次性为全部子对象补齐逐键声明与枚举，而是先建立通用字段级编辑框架，再按对象分批评测补强（B4～B6）。

## 决策

1. **按顶层键展开**：Raw 子对象在 TUI 中先展示为「键 / 类型 / 当前值」列表，`Enter` 只编辑选中的键，不再默认打开整块 JSON。
2. **类型化单值编辑**：`string`、`number`、`bool` 使用单行输入，写回前分别按文本、JSON 数字、布尔做校验；`object`、`array` 逐层进入，`null` 与无法展开的复合值使用 JSON 编辑器。
3. **无损写回**：修改、新增、删除只作用于目标键；其余键的顺序、原始拼写、注释与未知键保持不变。空字段在首次写入时才创建对象，浏览不置脏。
4. **完整 JSON 兜底**：子对象编辑屏保留 `e` / `F4` 入口，可整体替换；替换仍走既有 `jsonx.Parse` 与声明表写回。
5. **分层边界**：值树读写只经 `app.Session` 暴露的读写方法；TUI 不 import `jsonx`，不直接解析或拼接 JSON（架构规则见 [architecture-rules.md](../development/architecture-rules.md)）。
6. **分批推进**：B3 建立顶层键级框架；B4～B6 已补充字段元数据与递归路径导航（对象/数组/字符串列表），但不把全部数值范围复制进 TUI。范围、必填与跨字段约束仍由既有声明规则和 Xray 原生校验兜底；`finalmask` 的类型相关 settings 等复杂结构保留完整 JSON 入口。

## 备选方案

| 方案 | 不采用的原因 |
|---|---|
| 继续只用整块 JSON | 不满足业主「进入后应是已解析字段」的诉求 |
| 一次性为 14 个传输/TLS 子对象补齐全部键声明 | 字段量大（TLS 19、REALITY 22、XHTTP 30 等），需逐键核实类型与枚举；一次交付风险高，违反分批原则 |
| 在 TUI 内解析 JSON 并按值树渲染 | 违反表现层不操作值树的架构边界 |
| 用通用递归树编辑器替代声明表 | 无法给出必填/枚举/出处提示，且容易把未知键误建模 |

## 后果

- 正面：`streamSettings` 子对象的常用顶层键可直接编辑；未知键与注释不丢；完整 JSON 仍可兜底；TUI 与校验层共用同一兼容规则来源（B2）。
- 负面：嵌套对象与数组仍以 JSON 编辑；尚未提供逐键枚举与必填提示；需要 B4～B6 继续补声明与真实 Xray 校验。
- 守护：`TestRawObjectEntriesPreserveOrderAndUnknownKeys`、`TestRawObjectEntryWritesKeepOtherKeys`、`TestStreamRawFieldOpensStructuredEditor`、`TestRawObjectEditKeepsUnknownKeys`、`TestRawObjectFullJSONFallback`。
