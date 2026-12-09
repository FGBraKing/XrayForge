# 技术债务登记

> **技术债务与已知限制的唯一登记处。** 其他文档只引用 `DEBT-n`，不重述债务内容与偿还条件。
> 登记规则见 [development/doc-rules.md](./development/doc-rules.md) §1。

## 1. 什么算债务

债务是**已知、且当前主动接受**的取舍或缺口，不是待决策事项，也不是可复现缺陷。

| 内容 | 去哪里 |
|---|---|
| 待决策、待核实的技术事实 | [oq.md](./oq.md) |
| 可复现缺陷 | [reviews/](./reviews/) 按评审规则登记，缺陷转 OQ 跟踪 |
| 计划中的功能或范围调整 | [spec.md](./spec.md)、[roadmap.md](./roadmap.md) |
| 决策的完整论证 | [adr/](./adr/) |
| 已接受的实现取舍、已知限制、测试/工具/验收缺口 | **本文** |

判定口径：

- 一条债务必须写清**影响**与**触发偿还条件**；只有「以后优化」而没有触发条件的，不收。
- OQ 关闭后若留下实现取舍，转登本文，只引用 `OQ-n`，不复制决策论证。
- 缺陷不登记为债务；债务偿还也不等于关闭对应缺陷。

## 2. 字段与状态

| 字段 | 取值 |
|---|---|
| 类型 | 无损性 / 功能缺失 / 诊断精度 / 规范缺口 / 测试缺口 / 工程缺口 / 验收缺口 |
| 状态 | 持有 / 偿还中 / 已偿还 |
| ID | `DEBT-n`，递增分配，不复用 |

## 3. 持有

| ID | 债务 | 类型 | 影响 | 触发偿还条件 | 状态 | 出处 |
|---|---|---|---|---|---|---|

## 4. 已偿还

| ID | 债务 | 偿还日期 | 证据 |
|---|---|---|---|
| DEBT-02 | 字段级 `since` / `until` 版本规则未实现，`version.unsupported_field` 首版不触发 | 2026-12-09 | 本地同时存在 26.10.31 与 26.11.9 两份快照，触发条件已满足；三处可确证字段写入 `Since: "26.11.9"`（VLESS/VMess 出站 `multiplex`、freedom `firewall`），`unsupportedFieldRules` 按 `[Since, Until)` 在检测到版本时生成 warning。`TestVersionCompareParsesAndOrders`、`TestVersionBoundIssueHasBothExamples`、`TestVersionUnsupportedFieldHasBothExamples` 通过，`TestErrorCodeExamplesCovered` 门槛 26→27 且 `TestErrorCodeCatalogMatchesImplementation` 通过；`TestSourceProvenance` 改为按版本发现快照并真实执行（Source 196、分派槽位 17、ConstraintSource 53），出处行号按 26.11.9 快照校正 71 处。全量门禁通过，见 [roadmap.md](./roadmap.md) §2 |
| DEBT-08 | 旧形态迁移缺真实旧样本到 Xray 的链路测试及三项 TUI 精确断言 | 2026-12-09 | `TestMigrateSOCKSStandardNestedUsers` / `TestMigrateSOCKSUnsafeUsersShapes` / `TestMigrateUnknownUsersNotSilentlyDropped` 覆盖官方 SOCKS 嵌套认证；`TestMigratedOutputPassesNativeValidation` 直接消费迁移输出提交真实 Xray 26.11.9；`TestCtrlKShowsMigrationPreviewAndCancelKeepsOriginal` 断言预览/取消的完整 JSON 与脏标记，`TestCtrlKAppliesMigrationAfterConfirm` 断言应用文本与预览完全相等及成功消息，`TestMigrationUndoRestoresLegacyShapeFromOutboundsList` 覆盖列表进入→迁移→`u` 还原。真实终端见 [test.md](./test.md) §7.9 |
| DEBT-07 | 旧形态出站迁移（CB-22）的独立验收 | 2026-12-09 | [reviews/2026-12-09-legacy-migration-acceptance.md](./reviews/2026-12-09-legacy-migration-acceptance.md)；验收已完成，复审新发现 OQ-32～34 与 DEBT-08，不把“验收完成”等同于“实现无缺陷” |
| DEBT-04 | 字段规范只完成机器化比对与抽样，剩余子结构未逐条人工核实 | 2026-12-09 | 按 [ADR-0010](./adr/0010-full-field-spec-verification.md) 以 B1～B6 六个独立批次完成全量核实：VLESS 入站/出站、freedom、streamSettings 安全与传输、sniffing / DNS / routing、proxySettings / policy levels / trojan / VMess / wireguard 与 Duration 使用位置均对照 26.11.9 源码写入 `ConstraintSource`；`TestAllJSONFieldsVerified`（声明表零 `Verified=false`）、`TestSourceProvenance`（53 处约束出处）与六组子结构往返测试通过，98 个官方样本不回归。[config-spec §3](./design/config-spec.md) 各行已更新；geosite/geoip 数据文件内部语义不属源码可核范围，由原生校验兜底，作为核实结论登记 |
| DEBT-06 | 文档一致性检查已工具化，远端 CI 尚未接入 | 2026-12-09 | `TestNoFormalDocLinksIntoPlans` / `TestRelativeDocLinksResolve` / `TestDocLinkGuardCatchesViolations` 已随 `go test ./internal/arch/...` 在本地执行（44 份正式文档 / 459 条链接，见 [test.md](./test.md) §8）。业主 2026-12-09 裁决：暂无免费条件执行远端 CI，**以本地验证为门禁**，不再把「接入远端 CI」作为偿还条件；远端流水线如将来具备条件再另立事项 |
| DEBT-05 | 界面测试无 golden / 渲染快照；伪终端走查不覆盖真实字体渲染与彩色对比度 | 2026-12-09 | `TestConfigListScreenSnapshot` / `TestOverviewScreenSnapshot` / `TestHelpPanelSnapshot` 对配置库、总览、帮助面板做结构快照（剥离 ANSI、逐行裁尾部空白，只断言行数上限、关键标记、标题与 footer）；`TestStripANSIRemovesEscapeSequences` 守护剥离助手。发布前视觉验收已写入 [test.md](./test.md) §6.1 第 4 步与 §7.10 走查记录模板。真实字体渲染与彩色对比度仍依赖人工走查，自动化不覆盖 |
| DEBT-03 | `structure.not_object` 错误码未实现，由 `structure.type_mismatch` 覆盖 | 2026-12-09 | `TestStructuralNotObjectHasBothExamples` 正例（期望对象的 `settings` 收到标量报 `structure.not_object`）与反例（期望数组的 `inbounds` 收到对象仍报 `structure.type_mismatch`）；`TestStructuralTypeMismatchHasBothExamples` 未回归，`TestErrorCodeExamplesCovered` / `TestErrorCodeCatalogMatchesImplementation` 通过。错误码目录见 [design/validation.md](./design/validation.md) §3 |
| DEBT-01 | 导出时空白行不保留，注释写回采用规范化缩进 | 2026-12-09 | [ADR-0009](./adr/0009-lossless-blank-lines-and-indent.md) 已接受；`TestRoundTripPreservesBlankLinesAndIndent` 对 4 空格缩进 + 注释前后空行 + 数组元素空行逐字节往返，`TestEmbeddedExamplesCodecRoundTrip` 98 个官方样本仍通过，`TestEqualDetectsBlankLineLoss` / `TestEqualDetectsArrayBlankLineLoss` 守护空行纳入 `Equal`（`IndentWidth` 不纳入）；真实终端 4 空格 + 空行样例只改 `tag` 后导出的 `diff` 无格式噪声，见 [test.md](./test.md) §7.11 |

## 5. 维护规则

- 新增债务先在此登记并分配 ID，再在相关文档中引用 `DEBT-n`。
- 偿还后保留条目，状态改「已偿还」，补偿还日期与证据（提交、测试函数或评审链接）。
- 债务内容或触发条件变化时直接更新本表；不再成立的债务写明原因后标「已偿还」，不静默删除。
