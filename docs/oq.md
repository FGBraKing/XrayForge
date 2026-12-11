# 开放问题登记

> **开放问题的唯一登记处。** 其他文档只引用 OQ 编号，不重述问题内容，避免同一问题在多处漂移。
> 登记规则见 [development/doc-rules.md](./development/doc-rules.md)。

| 字段 | 取值 |
|---|---|
| 类型 | 决策（需业主拍板）/ 核实（技术事实待查）/ 实测（需在环境里跑）/ 评估（里程碑内评估后决定） |
| 状态 | 开放 / 已关闭（必须附结论与日期）/ 阻塞 |

## 1. 已关闭

| ID | 问题 | 类型 | 结论 | 详细出处 |
|---|---|---|---|---|
| OQ-1 | 运行时与开发期依赖是否批准 | 决策 | 2026-12-07 业主批准，清单见 architecture.md §1.1 | [architecture.md](./architecture.md) §1.1 |
| OQ-2 | module path 用什么 | 决策 | 2026-12-07 决定：用 `XrayForge`。本地 `go build` / `go vet` / `go test` 均正常，**开发不需要 GitHub 账户**；只有将来需要 `go install` 远程安装、`go get` 拉取或发布时，才需改成可解析路径（如 `github.com/<账号>/XrayForge`）并同步修改 `go.mod` 与全部 import | [architecture.md](./architecture.md) §1.1 |
| OQ-3 | 分发渠道 | 决策 | 2026-12-07 决定：**默认不分发，分发暂不排期**。将来若要分发再决策渠道，届时可能需要调整 module path（见 OQ-2） | [architecture.md](./architecture.md) §1.1 |
| OQ-4 | 最低 Go 版本 | 决策 | `go 1.27`（本机 go1.27.4） | [architecture.md](./architecture.md) §1.1 |
| OQ-5 | `vmess` / `shadowsocks` 是否降为 P1 | 决策 | 保留 P0，实现顺序排在最后 | [roadmap.md](./roadmap.md) §5 |
| OQ-6 | 是否需要记录 `reference/` 的上游提交号 | 决策 | 不需要核实 git 历史；改为记录版本与获取日期 | [reference.md](./reference.md) §1.1 |
| OQ-7 | Charm 系依赖的具体版本 | 评估 | 2026-12-07 已在 `go.mod` 精确锁定：bubbletea/v2 v2.2.0、bubbles/v2 **v2.0.0**（indirect）、lipgloss/v2 v2.1.1、huh/v2 v2.0.3、go-cmp v0.7.0；间接依赖由 `go.sum` 锁定。2026-12-07 复核更正：原文 bubbles v2.2.2 与 `go.mod` 不符，以 `go.mod` 为准。已按 v2 API 验证 `View() tea.View`、`KeyPressMsg`、`tea.Quit` | [architecture.md](./architecture.md) §1.1 |
| OQ-13 | 是否支持 Windows | 决策 | 首版不支持（目标平台 macOS / Linux；假 `xray` 测试脚本为 shell） | [design/xray-integration.md](./design/xray-integration.md) §7 |
| OQ-8 | 注释保留成本过高时是否降级 | 评估 | 2026-12-07 M2 结论：**不降级**。已保留段前/行尾/数组元素间/容器闭合前注释；96 个可解析官方样本和手工边界样本往返值树等价。空行仍不保证、注释写回采用规范化缩进，作为已知限制由 OQ-18⑧ 跟踪 | [ADR-0005](./adr/0005-jsonc-ordered-value-tree.md) |
| OQ-17 | 界面测试工具用什么 | 决策 | 2026-12-07 选定方案 A：直接驱动 `App.Update(tea.Msg)` / `App.View()`，标准 `testing` 断言；暂不引入 golden 依赖。已覆盖导航、草稿、还原、跳转、三选一、缩放。真实终端冒烟仍用伪终端人工/脚本走查。结论同步 [test.md](./test.md)、[architecture.md](./architecture.md) §1.1、[design/tui.md](./design/tui.md) §8 | [design/tui.md](./design/tui.md) §8 |
| OQ-9 | `certificateFile` 是否在 Build 阶段读取 | 实测 | 2026-12-07 确认：会。真实 `xray run -test` 在 TLS Build 阶段读取，缺失时输出 `failed to parse certificate … no such file or directory`；M4 已加入真实二进制自动化回归（`TestRealBinaryIntegration`，由 `XRAYFORGE_TEST_XRAY` 启用），validation 将其归类为 `xray.env_missing` warning | [design/xray-integration.md](./design/xray-integration.md) §5 |
| OQ-23 | spec N-10「解析 + 编码 < 50 ms」无基准测试 | 实测 | 2026-12-07 关闭：已补 `BenchmarkCommonConfigParseEncode` / `BenchmarkCommonConfigDecodeEncode`（40 入站、40 出站、150 规则），实测 281.2 µs / 890.3 µs，均 < 50 ms，N-10 达成；数据只登记在 test.md §9.4 | [test.md](./test.md) §9.4 |
| OQ-24 | 覆盖率门槛「其余包 ≥ 70%」与 `domain` 实测不符 | 评估 | 2026-12-07 关闭：门槛改为按包分档（`app`/`tui` ≥ 50%、`domain` ≥ 55%、其余 ≥ 70%），复测各包均达标；数字与门槛只登记在 test.md §9.2 | [test.md](./test.md) §9.2 |
| OQ-22 | `vnext` / `servers` 旧形态如何处置 | 决策 | 2026-12-08 业主裁决后关闭：不做旧形态结构化编辑，改为「旧 → 扁平」一键迁移（CB-22）；导入仍无损原样，用户显式触发并先预览确认。事实依据：源码出站结构无旧 JSON 键，本机 26.11.9 二进制仍兼容数字端口旧形态（见 ADR-0008 与 `TestLegacyOutboundFormsNativeStatus`） | [ADR-0008](./adr/0008-legacy-outbound-migration.md)、[spec.md](./spec.md) §4.2 |
| OQ-21 | M7 后仍未结构化的 P1/P2 交互何时清偿 | 评估 | 2026-12-07 业主裁决后关闭：① 协议向导 CB-19 已完成（M7 收尾）；② `vnext`/`servers` 旧形态不做结构化编辑，改为用户显式的一键迁移（OQ-22 已关闭，见 ADR-0008）；③ 字段级精确聚焦受 huh v2 无公开 API 限制，不做；④ V-5 字段级 `since/until` 原裁决为**保持现状**——`version-compatibility.md` §4（ADR-0003）规定首版全留空、`version.unsupported_field` 不触发，不提 ADR（偿还条件已并入 DEBT-02 台账）；2026-12-09 修订：偿还条件已触发并完成，DEBT-02 已偿还，字段级边界已实现，本项不重开，见 `version-compatibility.md` §4 与 `roadmap.md` §2；⑤ 真实终端七项走查已记录于 `test.md` §7.3（5 项逐帧通过，三选一退出与注释保留由自动化覆盖）；⑥ 回收站单份恢复已完成（M7 收尾）；⑦ Reverse 表单是 P2，不提供。表中 P1 表示目标优先级，不代表均已实现。 | [spec.md](./spec.md) §4.2、[test.md](./test.md) §7 |
| OQ-26 | M3「每个错误码有正反例」的口径 | 评估 | 2026-12-08 关闭：**补反例，退出条件不动**。9 个仅触发侧错误码补齐对照式反例（另为 `field.required`/`enum`/`range` 补显式反例），`TestFieldPositiveExamples` 不再给 `reference.unknown_outbound_tag` 开例外。新增 `TestErrorCodeExamplesCovered` / `TestErrorCodeCatalogMatchesImplementation` 目录守护：26 个已实现码各有触发与不触发侧断言，`xray.*` 白名单写明理由。先红后绿已验证：临时把 `semantic.target_conflict` 条件从 `&&` 改为 `||` 后反例测试失败，复位后通过。`validation` 覆盖率 80.6%，`go test -race ./...` 全绿 | [design/validation.md](./design/validation.md) §3 |
| OQ-19 | 内部 handler 与 DNS 标签引用如何完整建模 | 核实 | 2026-12-08 关闭：已建 `internal/domain/refs.go` 本地引用图（7 类计划来源 + 1 个 `api` 兼容条目），`referenceRules` 改为消费索引，删除 `auxiliaryHandlerTags` 临时收集与无条件 `append(tags, "api")`。新增 `reference.dangling_dns_tag` info（查询照常发出、走默认出站，`+local` 直连）；`TestTagIndexCoversAllSources` / `TestDanglingDNSTagBothExamples` / `TestAPIBuiltinNameHandled` / `TestOfficialSamplesNoFalseReferenceIssues` 通过。既有 `reference.*` 错误码语义与消息未变，OQ-26 反例全绿。样本守护：95/96 零 error 级引用问题，1 个上游模板缺陷（`ReverseProxy__Shadowsocks-2022__client.jsonc` 引用 `proxy` 但无任何 tag 声明）显式登记为例外；样本中无 `dns.servers[].tag`，故 dangling info 为 0。事实与兼容边界见 reference.md §3.6，遗留问题登记 OQ-29。**2026-12-09 修订**：OQ-29 已严格对齐，`"api"` 兼容条目与 legacy `reverse.bridges/portals` 标签解析均已移除，相关测试改为 `TestAPICompatNameRemoved` | [design/validation.md](./design/validation.md) §4.4 |
| OQ-25 | 声明表 `Source` 出处的精度与语义分层 | 核实 | 2026-12-08 关闭：`TestSourceProvenance` + `TestSourceGuardCatchesViolations` 把出处变成构建期约束（无行号、行号偏移、指向非键定义三类均判失败，并有内联自检）。196 条键名出处全部指向含 `json` tag 的行；9 条粗引用补齐行号、7 处行号偏移修正、14 处语义混用拆到新增的 `FieldSpec.ConstraintSource`（18 条约束出处只校验文件与行号有效）；17 个协议分派槽位显式标 `FieldKindDispatch` 并由守护测试跳过，不再隐式无出处。213 字段 = 196 + 17；`go test -race ./...` 全绿，`domain` 覆盖率 59.9% | [design/config-spec.md](./design/config-spec.md) §1、[design/domain-model.md](./design/domain-model.md) §3.1 |
| OQ-11 | 是否需要「显式写 `null`」的表单入口 | 核实 | 2026-12-08 业主裁决后关闭：**不提供入口**。导入保留 `null` 并原样写回（M2 不变式 2 有测试），目前无「必须显式 `null` 才有意义」的字段；将来遇到再重开 | [design/serialization.md](./design/serialization.md) §9、[design/tui.md](./design/tui.md) §4.4 |
| OQ-12 | 字段级规范待核实清单 | 核实 | 2026-12-08 业主裁决后关闭：**改为按需展开**——只有表单或校验需要某个子结构时才展开并核实，不再追求全部字段核完；剩余子结构继续列在 config-spec §3，本表不复制（按需展开的登记规则已并入 DEBT-04 台账）。**2026-12-09 修订**：业主裁决改为全量核实、独立批次推进，原「按需展开」结论保留为历史，不再作为不排期依据 | [design/config-spec.md](./design/config-spec.md) §3、[ADR-0010](./adr/0010-full-field-spec-verification.md) |
| OQ-14 | 诊断日志轮转参数（3 份 × 1 MB）是否合适 | 评估 | 2026-12-08 业主裁决后关闭：**确认 3 份 × 1 MB**。本地诊断日志足够排障，不引第三方轮转库 | [architecture.md](./architecture.md) §7.4 |
| OQ-15 | 回收站保留策略（最近 50 份 / 90 天）是否合适 | 评估 | 2026-12-08 业主裁决后关闭：**确认 50 份 / 90 天**双条件保留（先到先清、启动时清理、支持清空），维持现状实现 | [design/storage.md](./design/storage.md) §3.3 |
| OQ-16 | 导出覆盖时 `.bak` 只保留一份是否够用 | 评估 | 2026-12-08 业主裁决后关闭：**确认单份**。误操作恢复只需一步，多版本属版本管理工具职责 | [design/storage.md](./design/storage.md) §3.1 |
| OQ-18 | M0.5 遗留实现债务何时清偿 | 评估 | 2026-12-08 业主裁决后关闭：8 项均已解决（快照迁移、端口区间、专用列表控件、设置重探测、导入入库、注释往返）或转为一键迁移（CB-22 / ADR-0008） | [roadmap.md](./roadmap.md) M0.5 结论 |
| OQ-20 | DNS 单栈 queryStrategy 的组合校验是否需要 | 核实 | 2026-12-08 业主裁决后关闭：**不做**。多 server 组合是运行时行为，本地推断易误报，交由原生校验 | [design/validation.md](./design/validation.md) §4.2 |
| OQ-28 | 后续里程碑是否恢复「进入前写详细计划」 | 决策 | 2026-12-08 业主裁决后关闭：**按类型分档恢复**——新交互、跨模块、改无损契约的工作必须进入前写详细计划与编号化退出条件；纯补齐、修缺陷类可豁免，但在 roadmap 写明范围与退出条件 | [reviews/2026-12-08-m0-m7-acceptance.md](./reviews/2026-12-08-m0-m7-acceptance.md) D-07 |
| OQ-27 | 文档事实漂移清理（4 处） | 核实 | 2026-12-08 业主裁决后关闭：4 处已全修——① architecture.md §1.1 的 OQ-17 表述统一为「已关闭，直接驱动 `Update` / `View`」；② test.md §9.2 的 2026-12-07 快照 `tui` 更正为 58.6%；③ roadmap M2 退出条件、spec N-1、intent S2、serialization 往返行与 test.md 样本表统一为「96 个可解析 + 2 个上游无效」口径（与代码断言 `checked==96 && invalid==2` 一致）；④ architecture.md §1.1 的 `bubbles/v2` 改注为「仅经 huh 间接引入，不直接 import」 | [reviews/2026-12-08-m0-m7-acceptance.md](./reviews/2026-12-08-m0-m7-acceptance.md) D-05、D-06 |
| OQ-10 | 是否实施 `tools/specgen` | 评估 | 2026-12-09 关闭（确认 2026-12-08 裁决）：**保留但暂不实施**，用途为对齐 Xray-core 新版本时生成字段差异草稿；触发条件：对齐新版本的里程碑立项时。关闭以从开放列表移除「已裁决延期」项 | [ADR-0007](./adr/0007-specgen-dev-tool.md) |
| OQ-30 | 配置库列表在启动与回收站恢复后不刷新 | 实测 | 2026-12-09 关闭：`SetConfigService` 注入后对栈内所有 `configListScreen` 执行 `reload()`；确认框动作后统一 `reloadListScreens()`，覆盖回收站恢复时下层列表不刷新。回归测试 `TestConfigListRefreshesAfterServiceInjection`、`TestTrashRestoreRefreshesConfigList` 通过；120×40 真实终端首屏不再出现「配置库未连接」 | [test.md](./test.md) §7.7 |
| OQ-31 | 帮助面板在 120×40 下截断且不可滚动 | 实测 | 2026-12-09 关闭：`helpScreen` 增加 `offset`，按 `app.listLimit()` 裁剪可见行，支持 `j`/`k`/`PgUp`/`PgDn` 并在缩放后夹紧偏移，底部提示改为「j/k 滚动 PgUp/PgDn 翻页 Esc 返回」。回归测试 `TestHelpPanelScrollsWithinHeight` 通过；120×40 真实终端可滚到 `t`/`T`/`w` 且渲染行数不超过可用高度 | [test.md](./test.md) §7.7 |
| OQ-29 | `"api"` 兼容名与 legacy reverse 标签的事实边界 | 核实 | 2026-12-09 关闭：**严格对齐源码**——移除 `TagAPILegacyCompat`、`TagReverseBridge`/`TagReversePortal` 与 `reverse.bridges/portals` 扫描，`DeclaredOut`/`OutboundLike` 只保留 `TagOutbound`/`TagAPI`。`TestAPICompatNameRemoved`、`TestTagIndexCoversAllSources`、`TestOfficialSamplesNoFalseReferenceIssues` 通过；官方 96 个可解析样本为 **88 个零 error + 8 个显式例外**（REALITY 引用未声明 `"api"`、6 个 ReverseProxy 模板引用已移除 `reverse` 段标签、既有 `proxy` 模板缺陷），测试逐条校验例外确实触发 error。同步 reference.md §3.6、design/validation.md §4.4、roadmap.md M8 | [reference.md](./reference.md) §3.6 |
| OQ-32 | SOCKS 旧形态的嵌套 `users` 认证块在迁移时丢失 | 实测 | 2026-12-09 关闭：迁移改为按协议分派嵌套用户容器，VMess/VLESS 读 `vnext[0].users[0]`，SOCKS 读 `servers[0].users[0]`；无 `users` 时保留 `servers[0]` 顶层 user/pass 兼容输入。受支持容器执行「恰好一个元素对象」校验，错误只列路径与键名，不输出值；服务器与用户同名冲突、顶层已有 `user/pass/level/users` 时中止。未识别的 `users` 不再静默跳过，进入 `Unmapped` 原样保留。回归 `TestMigrateSOCKSStandardNestedUsers`、`TestMigrateSOCKSUnsafeUsersShapes`、`TestMigrateUnknownUsersNotSilentlyDropped`、`TestMigratedOutputPassesNativeValidation` 通过；真实 26.11.9 接受含嵌套认证的 SOCKS 迁移输出 | [reviews/2026-12-09-legacy-migration-acceptance.md](./reviews/2026-12-09-legacy-migration-acceptance.md) §3.3、§8.1；[test.md](./test.md) §7.9 |
| OQ-33 | VMess/VLESS 的 `multiplex` 未纳入迁移展开表，是否构成偏差 | 评估 | 2026-12-09 关闭：按 ADR-0008 决策 2，将 `multiplex` 纳入 VMess/VLESS 展开集合（上游 `infra/conf/vmess.go:113`、`vless.go:268`）；旧节点携带时值与注释保留，不再进入 `Unmapped`。`TestMigrateMultiplexField`、`TestMigratedOutputPassesNativeValidation` 通过 | [ADR-0008](./adr/0008-legacy-outbound-migration.md) 决策 2 |
| OQ-34 | 迁移应用后的「按 `u` 可还原」提示被通用 JSON 保存提示覆盖 | 实测 | 2026-12-09 关闭：`jsonEditScreen` 增加独立成功消息入口，迁移预览传入「已迁移为扁平 settings；返回列表后按 u 可还原」，通用 JSON 编辑仍显示「已应用 JSON 修改」。`TestCtrlKAppliesMigrationAfterConfirm` 断言消息含 `u` 与「还原」，`TestMigrationUndoRestoresLegacyShapeFromOutboundsList` 覆盖列表 `Enter` 进入→迁移→`u` 还原。真实终端记录见 [test.md](./test.md) §7.9 | [test.md](./test.md) §7.9 |
| OQ-35 | 是否推翻 intent Q6 并内置配置模板 | 决策 | 2026-12-10 业主裁决后关闭：**推翻 Q6 的模板非范围结论**，本批内置整份配置模板与条目级场景模板；模板从上游 `https://github.com/XTLS/Xray-examples` 精选、脱敏、26.11.9 校验，产物走既有领域模型管线；Q6 的另一半「版本间迁移」仍未排期。数量与出处口径的后续修订见 OQ-36 | [ADR-0011](./adr/0011-builtin-config-templates.md) |
| OQ-36 | 模板扩充范围、出处口径与 F1 交互 | 决策 | 2026-12-10 业主裁决后关闭：模板扩到 14 份客户端场景（典型 + 趋势协议），出处只写上游 GitHub 仓库路径、不写 `reference` 或 commit；F1 改为可选协议清单，仅空白条目套用默认协议模板，已有 `Raw` 保留；主表单只显示当前协议字段，未展开 Raw / 未知字段改用 `F2` / `F4` 入口查看。F1 后续泛化为字段选值键，见 OQ-37 | [ADR-0012](./adr/0012-template-expansion-and-protocol-picker.md) |
| OQ-37 | F1 是否泛化为通用字段选值键 | 决策 | 2026-12-10 业主裁决后关闭：F1 作用于当前聚焦字段，有 `Enum` 的标量字段展示声明表允许值，协议字段仍展示协议；不臆造取值，不覆盖 ShapeRaw 与无声明字段；模板继续内嵌，不引入外置目录 | [ADR-0013](./adr/0013-generic-field-value-picker.md) |
| OQ-38 | 服务端模板范围 | 决策 | 2026-12-11 业主裁决后关闭：镜像全部 14 份客户端模板，补齐 14 份服务端整份配置模板；证书/私钥与密码仍脱敏，保持上游出处与原生校验门禁 | [ADR-0014](./adr/0014-server-templates-and-field-navigation.md) |
| OQ-39 | `clients` 编辑入口 | 决策 | 2026-12-11 业主裁决后关闭：协议表单直接列出已展开条目列表入口并可用 `Enter` 进入编辑；保留 `Ctrl+G` 总入口；同时修复 F1 选值后输入覆盖 | [ADR-0014](./adr/0014-server-templates-and-field-navigation.md) |
| OQ-40 | 嵌套字段逐层编辑第一版范围 | 决策 | 2026-12-11 业主裁决后关闭：先覆盖强类型对象与列表，逐层展开到基础字段；Raw 子对象仍走 F4，规则字符串补可获取提示，特殊字符串提供 xray 子命令生成入口 | [ADR-0014](./adr/0014-server-templates-and-field-navigation.md) |
| OQ-41 | uuid / x25519 快捷生成实现 | 决策 | 2026-12-11 业主裁决后关闭：优先调用本机 `xray uuid` / `xray x25519`；命令事实先登记 reference，二进制不可用时禁用入口并给出明确提示 | [ADR-0014](./adr/0014-server-templates-and-field-navigation.md) |

## 2. 开放

> 2026-12-09 首轮处置方案见 [reviews/2026-12-09-open-issues-disposition-review.md](./reviews/2026-12-09-open-issues-disposition-review.md)；同日独立验收报告见 [reviews/2026-12-09-legacy-migration-acceptance.md](./reviews/2026-12-09-legacy-migration-acceptance.md)。验收新增的 OQ-32～34 已于 2026-12-09 全部关闭。

| ID | 问题 | 类型 | 下一步 / 触发条件 | 详细出处 |
|---|---|---|---|---|

## 3. 维护规则

- 新增开放问题时先在此登记并分配 ID，再在相关文档中引用该 ID；不要在文档里写「待定」而不登记。
- 关闭问题时必须写结论与日期，并同步更新引用它的文档（去掉「待」字样）。
- 属于**里程碑工作项**的核实清单（如字段级规范）不在此展开，只登记一条指向清单所在文档的条目，避免两处维护。
