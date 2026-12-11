# 2026-12-11 UI 兼容性检测与友好显示审查

> 范围：XrayForge TUI 的编辑完整性、传输设置结构、字段兼容性与整体提示。本文只做审查与分批设计，不代替实施计划；批次计划待批准后按 [doc-rules.md](../development/doc-rules.md) §4 放入 `docs/plans/` 并随实施删除。

## 1. 业主裁决

| 问题 | 裁决 |
|---|---|
| `F4` 显示不全 | 指 JSON 编辑器高度固定、长内容看不全；按屏幕高度铺满并支持滚动。 |
| `streamSettings` 子对象 | 全部子对象都要结构化字段编辑，不接受长期停留在原始 JSON。 |
| 不兼容字段 | 默认只显示与当前 `network` / `security` 兼容的字段；按 `a` 切换显示全部。 |
| 整体审查 | 先出本报告，再按批次修复。 |

## 2. 发现

### F1（P0）`F4` JSON 编辑器显示不全

- [json_edit.go](../../internal/tui/json_edit.go#L20-L27) 创建 `huh.Text` 时未设置高度，`textarea` 使用默认高度（约 6 行）。
- [json_edit.go](../../internal/tui/json_edit.go#L34-L61) 未处理 `tea.WindowSizeMsg`，窗口缩放后高度不变；`View` 也没有行数/滚动提示。
- 结果：settings 较大时只能看到前几行，用户感知为「配置不完全」。
- 修复方向：打开时按 `app.height` 计算高度（最少 5 行），缩放时重建/调整；底部显示行数与 `PgUp/PgDn` 提示；保留 `Ctrl+S` 保存。

### F2（P0）`streamSettings` 子对象只能编辑原始 JSON

- [config.go](../../internal/domain/config.go#L96-L118) 中 `StreamSettings` 的 TLS / REALITY / 各传输设置全部是 `jsonx.Value`；[config.go](../../internal/domain/config.go#L216-L229) 将 14 个字段标为 `ShapeRaw`。
- [stream.go](../../internal/tui/stream.go#L96-L110) 对这些字段直接打开 JSON 编辑器。
- 影响：用户无法从表单发现键名、枚举、必填与约束；错误只能在保存或原生校验时暴露。
- 这是既有设计的直接结果：此前为无损往返刻意保留 Raw（见 [ADR-0006](../adr/0006-field-spec-single-source.md) 与 [config-spec.md](../design/config-spec.md) §3）。改为结构化编辑需要新增声明表与「未知键保留」策略，属于设计变更，应先补 ADR。
- 修复方向：建立通用「声明驱动的 Raw 子对象表单」：已知字段用字段控件，未知键原样保留，并提供「完整 JSON」入口兜底。

### F3（P0）传输设置没有兼容性过滤

- [stream.go](../../internal/tui/stream.go#L20-L31) 固定展示全部 16 个字段，与 `network` / `security` 无关。
- `security=reality` 时仍显示 `wsSettings`、`grpcSettings` 等；`network=ws` 时仍显示 `kcpSettings` 等。
- 校验层只有 `realitySettings` 的必填条件与 `network` 枚举，没有「设置了不匹配的传输设置」提示（[fields.go](../../internal/validation/fields.go#L315-L370) 的 `Condition` 支持 `Require` / `Forbid`，但声明表未配置流兼容规则）。
- 结果：与用户描述一致，配置清单被无关字段干扰。
- 修复方向：按 §3 矩阵默认过滤；`a` 切换全量；被隐藏字段显示计数与原因；校验层补 warning。

### F4（P1）兼容性检测分散，UI 缺少统一出口

- 协议表单按协议声明表显隐字段（[protocol_form.go](../../internal/tui/protocol_form.go#L80-L108)），但没有把「为什么隐藏」「当前选择与已有配置是否冲突」展示给用户。
- 总览只统计未核实字段，不提示传输兼容性；`streamSettings` 在协议表单里只是一个不可聚焦的 Note（[protocol_form.go](../../internal/tui/protocol_form.go#L120-L122)），用户必须记住 `Ctrl+T`。
- 校验层没有流兼容规则，导出/保存前的本地校验不会提醒「wsSettings 在 grpc 下不会生效」。
- 修复方向：把兼容规则收敛为单一来源，同时供 TUI 过滤、字段提示与校验 warning 使用；总览显示兼容性问题计数。

### F5（P1）术语与入口不一致

- `F4` 标题与 Note 文案混用「settings JSON」「完整 settings」「streamSettings」；用户容易误以为 `F4` 会展示整份入站/出站配置。
- 修复方向：统一为「协议 settings JSON」；传输设置统一称「传输设置（streamSettings）」；在协议表单提供可聚焦的传输设置入口行。

### F6（P2）JSON 编辑器缺少编辑反馈

- 无行号、无语法状态、保存失败信息追加在表单下方可能被裁剪（[json_edit.go](../../internal/tui/json_edit.go#L63-L69)）。
- 修复方向：显示「行数 / 语法检查状态」，错误固定显示在底部操作提示上方。

### F7（P2）别名与优先级未展示

- `raw` / `tcp` 都映射到 `tcp`；`xhttp` / `splithttp` 都映射到 `splithttp`；`kcp` / `mkcp`、`ws` / `websocket` 亦然。
- 同时填写时 Xray 有明确优先级：`rawSettings` 覆盖 `tcpSettings`、`xhttpSettings` 覆盖 `splithttpSettings`（见 §3 出处）。
- 修复方向：在字段提示与校验 warning 中说明别名与覆盖关系，避免用户误以为两份都生效。

### F8（P2）整体提示密度

- 传输列表、协议表单、JSON 编辑器的底部提示各自手写，缺少统一的「当前模式 / 被隐藏字段数 / 兼容性问题数」摘要。
- 修复方向：本轮只补传输设置与 JSON 编辑器的摘要；其余在后续批次统一。

## 3. 传输兼容矩阵

依据对齐版本 26.11.9 源码：

- 网络别名与协议映射：[transport_internet.go](../../reference/Xray-core-latest/infra/conf/transport_internet.go#L18-L48)
- `method` 覆盖 `network`：[transport_internet.go](../../reference/Xray-core-latest/infra/conf/transport_internet.go#L82-L92)
- `security` 分派与 REALITY 网络限制：[transport_internet.go](../../reference/Xray-core-latest/infra/conf/transport_internet.go#L94-L134)
- 传输设置覆盖顺序：[transport_internet.go](../../reference/Xray-core-latest/infra/conf/transport_internet.go#L137-L152)

| `network`（含别名） | 相关传输字段 | 说明 |
|---|---|---|
| `raw` / `tcp`（未设置按 `tcp`） | `rawSettings`、`tcpSettings` | 二者都是 TCPConfig；同时填写时 `rawSettings` 覆盖 `tcpSettings` |
| `xhttp` / `splithttp` | `xhttpSettings`、`splithttpSettings` | 同时填写时 `xhttpSettings` 覆盖 `splithttpSettings` |
| `kcp` / `mkcp` | `kcpSettings` | |
| `grpc` | `grpcSettings` | |
| `ws` / `websocket` | `wsSettings` | |
| `httpupgrade` | `httpupgradeSettings` | |
| `hysteria` | `hysteriaSettings` | |
| `masque` | `masqueSettings` | |
| `xdrive` | `xdriveSettings` | |
| 任意 | `sockopt` | 高级选项，始终显示 |

| `security` | 相关字段 | 额外限制 |
|---|---|---|
| 空 / `none` | 无 | |
| `tls` | `tlsSettings` | 任意 `network` |
| `reality` | `realitySettings` | `network` 只能是 `raw` / `tcp` / `xhttp` / `splithttp` / `grpc`；否则 Xray 报错 |
| `xtls` | 无 | 已移除，枚举中应报错 |

判定原则：

- 默认视图只显示「与当前 `network` / `security` 兼容」的字段与 `sockopt`。
- `a` 切换后显示全量，并在不兼容字段后标注原因（如「当前 network=ws，不生效」）。
- 不兼容字段若已存在值，不自动删除；在列表与校验中给出 warning，避免静默丢配置。
- `security=reality` 且 `network` 为不支持的传输时，给出 error 级兼容问题（与 Xray 行为一致）。

## 4. 分批建议

| 批次 | 范围 | 退出条件 |
|---|---|---|
| B1 | `F4` 编辑器铺满与滚动；传输设置默认兼容过滤 + `a` 切换；字段旁显示隐藏原因与计数 | 长 JSON 可滚动看全；reality/ws 等组合下默认列表只含兼容字段；`a` 可看全量；自动化测试覆盖过滤矩阵 |
| B2 | 兼容规则单一来源；校验层新增流兼容 warning/error；总览显示兼容问题计数 | 规则只登记一处；TUI 与校验共用；正反例测试通过 |
| B3 | 通用 Raw 子对象结构化表单框架；未知键保留；完整 JSON 兜底 | TLS 以外任一子对象可结构化编辑并无损往返 |
| B4 | TLS / REALITY 字段表单（含枚举、必填、证书列表等） | 已完成（2026-12-11）：字段说明、枚举、私钥掩码；certificates 可递归到对象与数组元素。必填/范围由 `field.condition` 与 Xray 原生校验负责 |
| B5 | `raw` / `tcp` / `xhttp` / `splithttp` / `kcp` / `grpc` / `ws` / `httpupgrade` 字段表单 | 已完成（2026-12-11）：顶层字段与 xmux/headers 等对象可编辑；`Int32Range` 等复合值使用 JSON；已核实枚举可 F1 选择 |
| B6 | hysteria / masque / xdrive / sockopt / finalmask / address / port / method 字段表单 | 已完成（2026-12-11）：hysteria/masque/xdrive/sockopt 及 masquerade/warp/s3/happyEyeballs 可递归编辑；address/port 专用表单、method 枚举；finalmask 的 tcp/udp/quicParams 与 mask 元素已结构化，类型相关的 mask.settings 保留 JSON |
| B7 | `F4` 编辑器行号、语法状态、错误固定位置；协议表单传输入口行；提示统一 | 已完成（2026-12-11）：即时语法状态与错误固定在编辑区下方；协议表单新增可聚焦传输入口；子对象底部显示上级键与未登记键数量。textarea 默认显示行号，未另做行号开关 |

## 5. 风险与约束

- **无损优先**：结构化编辑不得丢掉未知键、键顺序、注释走既有 JSONC 策略；写回沿用当前 Raw 存储，未知键保留。
- **设计变更留痕**：B3 前补 ADR，说明「Raw 子对象结构化编辑」与既有 ADR-0006 / ADR-0010 的关系。
- **不假设 Xray 行为**：兼容矩阵只依据 §3 登记的 26.11.9 源码；如遇未登记分支，先补 [reference.md](../reference.md)。
- **分批交付**：B3～B6 字段量大，必须按子对象分批，每批独立测试与文档更新。

## 6. 当前状态

- 本报告已完成审查与分批设计。
- B1 已完成（2026-12-11）：`F4`/Raw JSON 编辑器按终端高度铺满并支持滚动提示；传输设置默认按 `network` / `security` 过滤，`a` 切换全量并标注不生效原因；`method` 覆盖、别名与 REALITY 网络限制已纳入提示。
- B2 已完成（2026-12-11）：兼容规则收敛到 `domain.StreamSettingActive` 等单一来源，TUI 与校验层共用；新增 `semantic.inactive_stream_setting`（warning）与 `semantic.reality_network`（error）；总览按段显示兼容问题计数。
- B3 已完成（2026-12-11）：新增通用 Raw 子对象字段级编辑器，按顶层键展示类型与值，标量键单行编辑，对象/数组键进入该键 JSON，`n` 新增、`d` 删除、`e`/`F4` 完整 JSON 兜底；只改目标键，未知键与顺序保留。传输设置对象字段已接入。设计留痕见 [ADR-0015](../adr/0015-raw-object-structured-editing.md)。
- 证据：`TestStreamFieldCompatibilityMatrix`、`TestStreamProtocolAliases`、`TestStreamScreenFiltersIncompatibleFields`、`TestStreamEffectiveNetworkFollowsMethod`、`TestStreamScreenWarnsRealityOnUnsupportedNetwork`、`TestStreamCompatibilityRulesBothExamples`、`TestStreamCompatibilityFollowsMethodOverride`、`TestStreamRealityNetworkRuleBothExamples`、`TestRawObjectEntriesPreserveOrderAndUnknownKeys`、`TestRawObjectEntryWritesKeepOtherKeys`、`TestRawObjectEntryValidation`、`TestRawObjectEntriesRejectNonObject`、`TestStreamRawFieldOpensStructuredEditor`、`TestRawObjectEditKeepsUnknownKeys`、`TestRawObjectFullJSONFallback`、`TestJSONEditorLayoutFillsWindow` 通过；门禁与真实终端复验见 [test.md](../test.md) §7.16，批次状态见 [roadmap.md](../roadmap.md) §2。
- B4～B7 已完成（2026-12-11）：`domain.RawObjectSpecs` / `RawNestedObjectSpec` 覆盖全部 stream 子对象及主要嵌套结构；对象/数组可递归进入，支持新增/删除、枚举、说明、掩码与未知键标记；address/port 可编辑；协议表单增加传输入口；JSON 编辑器增加即时语法状态。真实 Xray 26.11.9 接受结构化写回的 TLS/WS/sockopt 配置（`TestStructuredStreamObjectPassesNativeValidation`）。范围类约束仍由本地字段规则与原生校验兜底，未把全部数值范围复制进 TUI；finalmask 的类型相关 settings 保留 JSON。证据见 [test.md](../test.md) §7.17，状态见 [roadmap.md](../roadmap.md) §2。
