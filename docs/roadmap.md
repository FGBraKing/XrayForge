# 路线图与里程碑

> **里程碑的唯一出处。** 需求见 [spec.md](./spec.md)，架构见 [architecture.md](./architecture.md)，开放问题见 [oq.md](./oq.md)。
> 状态只能是：未开始 / 进行中 / 已完成（附验证证据）/ 阻塞。

## 1. 路线图

| 阶段 | 目标 | 里程碑 |
|---|---|---|
| 0 · 立项与设计 | 把需求、架构、关键决策与事实基线定下来 | 已完成（文档基线，见 [CHANGELOG.md](../CHANGELOG.md)） |
| 1 · 技术验证 | 先验证风险最高的假设，再投入规范整理 | M0、M0.5 |
| 2 · 规范与模型 | 把 26.11.9 的字段规范变成可执行声明表与无损编解码 | M1、M2 |
| 3 · 校验与集成 | 让工具能说清「配置对不对、错在哪」 | M3、M4 |
| 4 · 管理与界面 | 做成可用的产品 | M5、M6 |
| 5 · 收尾 | 补齐 P1 | M7 |
| 6 · 引用完整性 | 让工具能说清「标签引用对不对」 | M8 |

原则：里程碑之间不并行；每个里程碑的退出条件必须可验证。

## 2. 当前状态

- **26.12.22 对齐、0.3.0 版本提升与开源合规：已完成**（2026-12-24 定版 0.3.0）。发布点 annotated tag `v0.3.0` 指向 `dev` → `main` 的 `--no-ff` 合并提交，`main`、`dev` 与 tag 已推送。范围：① 修复 `TestMoveToTrashMovesBothAndPurgeGroups` 的固定时钟偏差；② 按 [version-compatibility.md](./version-compatibility.md) §5 把对齐版本从 `26.11.9` 升级到 `26.12.22`（`v26.12.22`，commit `cb0b20ee851d7fd68a903756b0c6ae3cd6486349`），复核声明表 `Source` / `ConstraintSource` 与活跃文档基线；③ 更新测试替身与 `TestLegacyOutboundFormsNativeStatus` 的 26.12.22 实测预期；④ 项目版本升至 `0.3.0`，补齐 `LICENSE`、`NOTICE`、`SECURITY.md`、`CONTRIBUTING.md`。退出条件逐条证据：E1 `TestMoveToTrashMovesBothAndPurgeGroups` PASS；E2 `TestSourceProvenance` 在 26.12.22 快照下 0 错误（Source 196、分派槽位 17、ConstraintSource 57）；E3 `TestBuiltinTemplatesPassNativeValidation` 与 `TestLegacyOutboundFormsNativeStatus` 在真实 26.12.22 下通过；E4 `go build ./...`、`go vet ./...`、`gofmt -l internal cmd`（无输出）、`golangci-lint fmt --diff`、`golangci-lint run`（0 issues）通过；E5 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 `ok`；E6 `xrayforge --version` 输出 `xrayforge 0.3.0` 且与 `CHANGELOG.md` 首节一致，`TestRelativeDocLinksResolve` 通过；E7 开发提交均在 `dev` 原子提交，经 `--no-ff` 合回 `main` 并推送 `main` / `dev` / `v0.3.0`。

- **既有 lint 问题清理：已完成**（2026-12-11；已随 `v0.2.1` 发布）。范围：① `domain.ValidateValue` 的枚举取值列表改用 `append(allowed, rule.Enum...)`，消除 S1011；② 删除无引用的 `newRawNumber`（`newRawString` 仍有两处使用，保留）。退出条件：`gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint fmt --diff` 无差异、`golangci-lint run` 输出 `0 issues.`；`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok。无用户可见变化，CHANGELOG 不登记；按 [workflow.md](./development/workflow.md) §11 属缺陷修复，范围与退出条件在本条登记。对应提交 `eaa47be`。

- **条目表单 Xray 生成批次：已完成**（2026-12-11；已随 `v0.2.1` 发布）。范围：VLESS / VMess 的 `users` / `clients` 条目编辑表单按 `Ctrl+N` 调用 `xray uuid` 生成当前聚焦的 id，生成值写回 `huh` 输入缓冲并在 `Esc` 返回时提交；Xray 未配置或命令不可用时给出明确提示且不改动字段，手工编辑照常。退出条件逐条证据：E1 `TestEntryFormGeneratesUUIDFromXray/vless_users` 与 `.../vmess_users` 通过（生成写回、底部提示含 `Ctrl+N`、`Esc` 提交后值不被旧缓冲覆盖）；E2 `TestEntryFormGenerateUnavailableKeepsManualEdit/未配置_Xray` 与 `.../路径不可用` 通过（原 id 不变、提示给出 `,` 设置或手工填写、后续字符输入仍生效）；E3 `TestEntryFormGenerateUUIDWithRealXray` 在 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray` 下通过（真实 26.11.9 生成合法 UUID，导出配置经 `xray run -test` 接受）；E4 `go test ./internal/tui/...` 全绿，帮助面板与按键一致性测试通过；E5 design/tui、keys.go 单一按键来源与 CHANGELOG 已同步；E6 本批次属既有交互向条目表单的纯补齐，按 [workflow.md](./development/workflow.md) §11 豁免独立实施计划，范围与退出条件在本条登记。对应提交 `48c9bd4`。

- **值规则、互斥提示与块预览批次：已完成**（2026-12-11；已随 `v0.2.1` 发布）。范围：① 新增 `domain.ValueShape` / `ValueRule` / `ValidateValue` 作为值合法性的唯一实现，编辑层输入即校验与 `validation` 层规则校验共用；② 声明表扩展 `Value` / `Exclusive`，已核实字段补齐枚举、范围、形态与互斥关系；③ 互斥键在界面提示冲突并拒绝新增，不自动清空已有值；④ 新增 `F5` 块预览，结构体值折叠为摘要不嵌套；⑤ `decryption` / `encryption` 提供 `F1` 选值与 Xray 生成入口；⑥ 传输屏底部新增键位总览；⑦ 修复模板选择屏指针越界（列表按终端高度窗口化）。退出条件逐条证据：E1 `internal/domain/value_rules_test.go` 覆盖合法 / 非法取值、UUID 宽松规则与互斥双向性；E2 `internal/domain/exclusive_test.go` 守护互斥声明必须对应上游硬报错且双向对称；E3 `internal/tui/value_validation_test.go` 覆盖端口字母、非法监听地址、非法 decryption、生成形态与端口列表；E4 `internal/tui/block_preview_test.go` 覆盖折叠语义、列表入口、Esc 返回与按键不冲突；E5 `internal/tui/exclusive_test.go` 覆盖互斥拒绝不删已有值、两键并存标冲突、枚举字段走选值屏；E6 `TestTemplatePickerKeepsSelectionInViewport` 覆盖模板屏窗口化；E7 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...` 通过，`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E8 120×40 真实终端走查见 [test.md](./test.md) §7.18（F5 预览 6 键与折叠摘要、端口 `44a` 被拒、监听地址被拒、decryption 生成后原生校验通过、互斥提示、键位总览）；E9 spec CB-33、design/tui、design/validation、design/config-spec、design/domain-model、development/architecture-rules、CHANGELOG 已同步，临时实施计划已删除。对应提交 `35325ef`、`7ff4e84`、`25d86e9`。

- **传输子对象完整结构化与提示（UI 兼容性审查 B4～B7）：已完成**（2026-12-11；已随 `v0.2.1` 发布）。范围：① `domain.RawObjectSpecs` / `RawNestedObjectSpec` 覆盖 TLS、REALITY、RAW/TCP、XHTTP/SplitHTTP、mKCP、gRPC、WS、HTTPUpgrade、Hysteria、MASQUE、XDrive、sockopt，以及 certificates、xmux、happyEyeballs、s3、masquerade、warp、customSockopt；② 子对象屏幕支持对象/数组递归、新增键或元素、删除、返回上级、当前节点 JSON 兜底，已核实枚举 F1 选值、字段说明、凭据掩码与未知键标记；③ `address` / `port` 专用表单，`method` 枚举，`finalmask` 的 tcp/udp/quicParams 与 mask 元素可递归编辑，类型相关 settings 保留 JSON；④ 协议表单新增可聚焦传输入口；⑤ JSON 编辑器即时显示语法状态。退出条件逐条证据：E1 `TestRawFieldSpecsCoverEveryStreamObject` 通过（每个可结构化 stream Raw 对象均有声明）；E2 `TestRawNestedCertificateArrayEditing`、`TestRawStringArrayEditsElementAsText`、`TestRawFinalMaskAndQuicParamsEditing` 通过（证书/字符串/finalmask 数组递归、usage 枚举）；E3 `TestRawSecretAndUnknownFieldDisplay` 通过（私钥掩码、未知键提示）；E4 `TestStreamAddressAndPortStructuredEditing` 通过（Optional 地址、uint16 端口与越界拒绝）；E5 `TestProtocolFormStreamEntryOpensStreamScreen` 通过；E6 `TestJSONEditorSyntaxStatus` 通过（合法/非法内容即时状态）；E7 `TestStructuredStreamObjectPassesNativeValidation` 在 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray` 下通过（结构化 TLS/WS/sockopt 写回后 26.11.9 接受）；E8 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint run` 0 issues；E9 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E10 120×40 真实终端走查见 [test.md](./test.md) §7.17；E11 design/tui、usage、review、CHANGELOG 已同步。已知边界：数值范围/必填仍由既有字段规则与 Xray 原生校验负责，未在 TUI 复制范围表；`finalmask` 的类型相关 settings 与未登记的复杂嵌套结构仍可通过 JSON 编辑。对应提交 `f919b7e`、`3568662`、`f9532cd`、`859798a`。

- **兼容规则单一来源与 Raw 子对象结构化编辑（UI 兼容性审查 B2 + B3）：已完成**（2026-12-11；已随 `v0.2.1` 发布）。范围：① 兼容规则收敛到 `domain.StreamSettingActive` / `StreamProtocolName` / `StreamRealityNetwork` / `StreamEffectiveNetwork`，TUI 过滤与校验层共用；② 校验新增 `semantic.inactive_stream_setting`（warning）与 `semantic.reality_network`（error），总览对应段显示 `⚠` 计数；③ 新增通用 Raw 子对象字段级编辑器：按顶层键展示类型与值，标量键单行编辑，对象/数组键进入该键 JSON，`n` 新增、`d` 删除、`e`/`F4` 完整 JSON 兜底；只改写目标键，其余键顺序、注释与未知键保留，空子对象首次写入才创建；④ 传输设置对象字段 `Enter` 接入该编辑器，不再默认打开整块 JSON。设计留痕见 [ADR-0015](./adr/0015-raw-object-structured-editing.md)。退出条件逐条证据：E1 兼容矩阵与过滤 `TestStreamFieldCompatibilityMatrix`、`TestStreamProtocolAliases`、`TestStreamScreenFiltersIncompatibleFields`、`TestStreamEffectiveNetworkFollowsMethod`、`TestStreamScreenWarnsRealityOnUnsupportedNetwork` 通过；E2 校验正反例 `TestStreamCompatibilityRulesBothExamples`、`TestStreamCompatibilityFollowsMethodOverride`、`TestStreamRealityNetworkRuleBothExamples` 通过，错误码目录同步；E3 无损读写 `TestRawObjectEntriesPreserveOrderAndUnknownKeys`、`TestRawObjectEntryWritesKeepOtherKeys`、`TestRawObjectEntryValidation`、`TestRawObjectEntriesRejectNonObject` 通过；E4 结构化交互 `TestStreamRawFieldOpensStructuredEditor`、`TestRawObjectEditKeepsUnknownKeys`、`TestRawObjectFullJSONFallback` 通过；E5 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint run` 0 issues；E6 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E7 120×40 真实终端复验见 [test.md](./test.md) §7.16（tlsSettings 键列表、单键修改、总览 `⚠ 1` 与校验 warning）；E8 design/tui、usage、validation、CHANGELOG、ADR-0015 已同步；对应原子提交 `1fb7e7b`（兼容规则与校验）、`fb1f7b2`（子对象结构化编辑）。B4～B7 已由上方独立批次完成。

- **传输兼容过滤与 JSON 编辑器铺满（UI 兼容性审查 B1）：已完成**（2026-12-11；已随 `v0.2.1` 发布）。范围：① 传输设置默认只显示与当前 `network` / `security` 兼容的字段，`a` 切换全量并在不兼容行标注原因，底部显示隐藏数量；`method` 覆盖 `network`、别名折叠与 `security=reality` 网络限制均按 26.11.9 源码处理，`realitySettings` 在 `security=reality` 时保持可见并给出网络警告；② `F4`/Raw JSON 编辑器按终端高度铺满、随缩放调整，底部显示总行数并在超出可视区时提示 `PgUp`/`PgDn`。审查与后续批次见 [reviews/2026-12-11-ui-compatibility-review.md](./reviews/2026-12-11-ui-compatibility-review.md)。退出条件逐条证据：E1 `TestStreamFieldCompatibilityMatrix`、`TestStreamProtocolAliases` 通过（24 组字段/网络/安全组合、raw/tcp、xhttp/splithttp、kcp/mkcp、ws/websocket 别名）；E2 `TestStreamScreenFiltersIncompatibleFields` 通过（默认过滤、`a` 展开与原因、再次按 `a` 恢复）；E3 `TestStreamEffectiveNetworkFollowsMethod` 通过（`method` 覆盖 `network`）；E4 `TestStreamScreenWarnsRealityOnUnsupportedNetwork` 通过（realitySettings 保留并提示网络限制）；E5 `TestJSONEditorLayoutFillsWindow`、`TestJSONEditorLinesBounds` 通过（初始高度、缩放、行数与滚动提示、最小 5 行）；E6 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint run` 0 issues；E7 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E8 120×40 真实终端复验见 [test.md](./test.md) §7.16；E9 design/tui、usage、CHANGELOG 已同步；对应原子提交 `e84e981`（表单交互）、`9df4741`/`f111e1c`（JSON 编辑器与测试）、`1fb7e7b`（兼容过滤）。

- **编辑交互缺陷修复批次：已完成**（2026-12-11；已随 `v0.2.1` 发布）。范围：① `F1` 选值后立即刷新表单视图；② 单行表单末字段按 `Enter` 等同应用并返回，修复 `huh` 完成表单后的空白页；③ 传输设置按「基础 / 安全 / 传输 / 高级」分组展示字段与当前值，支持 `Tab` / `Shift+Tab` 切换与列表内 `F1` 选值，JSON 编辑器 `Enter` 只换行；④ 字段标题增加 `（必填）` / `（可选）` 提示。退出条件逐条证据：E1 `TestValuePickerRefreshesRenderedForm` 通过（选值后渲染视图立即包含新值）；E2 `TestEntryFormEnterOnLastFieldAppliesAndReturns` 通过（末字段回车提交并返回列表，无空白页）；E3 `TestJSONEditEnterKeepsViewAndAddsNewline` 通过（Enter 换行、视图非空）；E4 `TestStreamScreenShowsGroupedFieldsAndTabSwitches` 通过（分组与当前值可见，Tab / Shift+Tab 切换）；E5 `TestFieldTitleMarksRequiredAndOptional` 通过（必填 / 可选 / 未核实三种标题）；E6 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint fmt --diff` 无差异、`golangci-lint run` 0 issues；E7 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E8 120×40 真实终端复验见 [test.md](./test.md) §7.15（`F1` 选值即时刷新、传输分组与 `Tab` 切换、单字段 / 条目末字段 `Enter` 返回、JSON 编辑器换行、必填 / 可选标题）；E9 design/tui、usage、CHANGELOG 已同步；对应原子提交 `e84e981`（表单交互）、`9df4741`/`f111e1c`（JSON 编辑器与测试）、`1fb7e7b`（兼容过滤）。

- **嵌套字段导航批次：已完成**（2026-12-11；已随 `v0.2.1` 发布）。范围：总览 `F3` 打开字段导航，按声明表逐层展开强类型对象、列表与标量；标量支持 `F1` 选值、`F3` 规则说明、`Ctrl+N` 调用 Xray 生成 UUID / X25519；强类型列表支持新增、编辑、删除、排序与凭据显隐。退出条件逐条证据：E1 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test ./internal/tui ./internal/xray -run 'TestFieldNav|TestFieldList|TestGenerate|TestTypedEntryLabel|TestGeneratorKind' -v` 通过（`TestGenerateFromFakeBinary`、`TestGenerateRejectsBadOutput`、`TestGenerateWithRealBinary` 覆盖 fake 与真实二进制，x25519 输出按 reference 登记为 43 字符）；E2 `TestFieldNavDrillsIntoTypedStructAndList`、`TestFieldNavEnumAndGeneratorWriteValue`、`TestFieldListAddEditDeleteReorder` 通过（逐层展开、枚举/生成写回、列表增删改序）；E3 `TestFieldNavScalarUnsetKeepsTriState`、`TestFieldNavRawIsReadOnly`、`TestTypedEntryLabelFromSpec` 通过（三态保留、Raw 只读提示、凭据掩码）；E4 `go test ./internal/arch -run TestDependencyRules -v` 通过：生成类型改由 app 层 `GenerateKind` 暴露，TUI 不再直接依赖 `internal/xray`；E5 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint fmt --diff` 无差异、`golangci-lint run` 0 issues；E6 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E7 `TestNoFormalDocLinksIntoPlans` / `TestRelativeDocLinksResolve` 通过（正式文档 52 份、链接 552 条、相对链接 551 条），[ADR-0014](./adr/0014-server-templates-and-field-navigation.md)、OQ-40、OQ-41、spec CB-32、reference、usage、design/tui、CHANGELOG 已同步，临时实施计划已删除。

- **服务端模板批次：已完成**（2026-12-11；已随 `v0.2.1` 发布）。交付 14 份服务端整份配置模板，与 14 份客户端模板镜像，配置库 `n` 选择时同列展示。退出条件逐条证据：E1 `TestBuiltinTemplatesDeclaredAndSanitized` 通过（28 个唯一 ID，客户端/服务端各 14，上游 URL 出处，零 UUID 与脱敏占位）；E2 `TestBuiltinTemplatesRoundTrip` 通过（28 份值树往返等价）；E3 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test ./internal/app -run TestBuiltinTemplatesPassNativeValidation -v` 通过（28 份模板真实 26.11.9 无 error；REALITY 服务端按源码使用 `serverNames`、`dest` 与可解析的非秘密私钥占位）；E4 `TestCreateFromTemplateAndUnknownID`、`TestTemplatePickerCreatesBlankAndTemplate` 通过；E5 全量门禁与文档链接守护通过，证据见下方批次 A 与整体验证记录；E6 [ADR-0014](./adr/0014-server-templates-and-field-navigation.md)、OQ-38、spec CB-31、usage、design/tui、CHANGELOG 已同步，临时实施计划已删除。

- **编辑交互修复批次：已完成**（2026-12-11；已随 `v0.2.1` 发布）。范围：`F1` 选值后继续输入保留选中值、选值屏文字输入给出明确提示、协议表单直接列出 `users` / `clients` / `accounts` 条目入口并可用 `Enter` 进入。退出条件逐条证据：E1 `TestPickerSelectionKeepsTyping` 通过（选中 `xtls-rprx-vision` 后输入 `-udp443` 保留完整值）；E2 `TestValuePickerPrintableKeyShowsHint` 通过（选值屏打字给出 `Esc` 提示、不改值、`Esc` 返回表单）；E3 `TestProtocolFormListEntryOpensClients` 通过（`list.clients` 聚焦 `Enter` 直达 clients 列表并编辑写回）；E4 `go test ./internal/tui -run 'TestProtocolForm|TestEnumPicker|TestEntryFormEnumPicker|TestFormTabWraps|TestProtocolFieldF1'` 通过；E5 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint fmt --diff` 无差异、`golangci-lint run` 0 issues；E6 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E7 `TestNoFormalDocLinksIntoPlans` / `TestRelativeDocLinksResolve` 通过（正式文档 52 份 / 548 条链接）；E8 [ADR-0014](./adr/0014-server-templates-and-field-navigation.md)、OQ-39、spec CB-30、usage、design/tui、CHANGELOG 已同步，临时实施计划已删除。

- **通用字段选值批次：已完成**（2026-12-10；已随 `v0.2.1` 发布）。F1 作用于当前聚焦字段，覆盖协议与已声明的标量枚举值；模板继续内嵌。退出条件逐条证据：E1 `TestEnumChoicesFromDeclaredSpec` 通过（只取 `FieldSpec.Enum`、过滤 `RemovedEnum`、排除 `ShapeRaw` 与未知字段）；E2 `TestProtocolListSelectsSupportedProtocol`、`TestProtocolFormEnumPickerWritesValue` 通过（协议默认模板行为不变，枚举写回后提交持久）；E3 `TestScalarAndSegmentEnumPickers`、`TestStreamEnumPicker`、`TestEntryFormEnumPicker` 通过（四类表单均可写回并按原 `commit()` 持久化）；E4 `TestEnumPickerNoChoicesKeepsValue` 与既有 `TestUnknownFieldViewerReadOnly` 通过（无选项不改值，`F2` / `F4` 不变）；E5 按键单一来源与帮助/footer 同步，`TestNoFormalDocLinksIntoPlans` / `TestRelativeDocLinksResolve` 通过；E6 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint fmt --diff` 无差异、`golangci-lint run` 0 issues、`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E7 [ADR-0013](./adr/0013-generic-field-value-picker.md)、OQ-37、spec CB-29、usage、design/tui、CHANGELOG 已同步，临时实施计划已删除。

- **模板扩充与协议选择批次：已完成**（2026-12-10；已随 `v0.2.1` 发布）。交付 14 份客户端模板（出处只写上游 `https://github.com/XTLS/Xray-examples`）、F1 可选协议清单与按协议显隐字段。退出条件逐条证据：E1 `TestBuiltinTemplatesDeclaredAndSanitized` 通过（14 个唯一 ID、Source 均为上游 URL 且无 `reference` 字样）；E2 `TestBuiltinTemplatesRoundTrip`、`TestBuiltinTemplatesPassNativeValidation` 在 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray` 下通过，两例无 TLS 的 VLESS 模板改用 `127.0.0.1` 占位后真实 26.11.9 全部接受；E3 `TestProtocolListSelectsSupportedProtocol`、`TestProtocolListEscKeepsFormDraft` 与既有 `TestProtocolFieldF1OpensProtocolList` 通过；E4 `TestApplyProtocolDefaultOnlyToBlankSettings`、`TestWizardSettingsMatchProtocolDefaults` 与既有 `TestChangeProtocolPreservesRaw` 通过（空白套默认、已有 `Raw` 保留）；E5 `TestProtocolFormShowsOnlyCurrentProtocolFields`、`TestUnknownFieldViewerReadOnly`、`TestProtocolFormExposesTypedLists` 通过（`F2` / `F4` 入口不占主表单步骤）；E6 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint fmt --diff` 无差异、`golangci-lint run` 0 issues、`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E7 [ADR-0012](./adr/0012-template-expansion-and-protocol-picker.md)、OQ-36、spec CB-27/CB-28、usage、design/tui、architecture、CHANGELOG 已同步，`TestNoFormalDocLinksIntoPlans` / `TestRelativeDocLinksResolve` 通过，临时实施计划已删除。

- **内置配置模板批次：已完成**（2026-12-10；已随 `v0.2.1` 发布）。交付 3 份从官方示例精选脱敏的整份配置模板（配置库 `n` 选择）与 6 个条目级场景（入站/出站 `w` 向导），模板产物走既有 `Parse → domain.Config → Session → Save` 管线。退出条件逐条证据：E1 `TestBuiltinTemplatesRoundTrip` 通过（解析→解码→编码→二次解析值树等价）；E2 `TestBuiltinTemplatesDeclaredAndSanitized` 通过（3 个唯一 ID、出处登记、零 UUID / `CHANGE_ME` 占位与视图副本守护）；E3 `TestBuiltinTemplatesPassNativeValidation` 在 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray` 下通过——Trojan 模板的上游 `servers` 旧形态改为已核实的扁平字段后，本地必填校验与真实 26.11.9 均接受；E4 `TestCreateFromTemplateAndUnknownID`、`TestSaveLoadListRenameAndValidationCounts` 通过（空白模板回退、保存重载一致、未知 ID 不落盘）；E5 `TestTemplatePickerCreatesBlankAndTemplate`、`TestTemplatePickerCancelKeepsList` 通过；E6 `TestWizardExpandedScenariosFromExamples` 与既有四个向导测试通过；E7 `gofmt -l internal cmd` 无输出、`go build ./...`、`go vet ./...`、`golangci-lint fmt --diff` 无差异、`golangci-lint run` 0 issues、`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 11 个包全部 ok；E8 [ADR-0011](./adr/0011-builtin-config-templates.md)、OQ-35、spec CB-25/CB-26、usage、CHANGELOG、architecture 与 design/tui 已同步，`TestNoFormalDocLinksIntoPlans` / `TestRelativeDocLinksResolve` 在 E7 全量中通过，临时实施计划已删除。

- **编辑交互优化批次：已完成**（2026-12-10；已随 `v0.2.1` 发布）。① 所有多字段 `huh` 表单末字段按 `Tab` 循环回第一字段，条目列表 `Tab` / `Shift+Tab` 双向循环；证据：`TestFormTabWrapsToFirstField`、`TestEntryFormTabSwitchesFocusedField`、`TestEntryListEmptyAndTabSwitch` 通过。② 协议表单 protocol 字段新增 `F1` 只读协议清单，区分支持与未支持；证据：`TestProtocolFieldF1OpensProtocolList`、`TestProtocolNamesShareInfoRegistry` 通过。③ 底部操作提示不再被消息替换，改为两行同时显示；证据：`TestCtrlGWithoutListsKeepsFooterAndMessage` 通过。门禁：`gofmt -l internal cmd` 无输出，`go build ./...`、`go vet ./...`、`golangci-lint fmt --diff`、`golangci-lint run`（0 issues）、`go test -race ./...`（11 个包）通过。临时实施计划已按文档规则删除；用户可见变化见 [CHANGELOG.md](../CHANGELOG.md) `0.2.1` 节。

- **发布候选、高频编辑与非交互校验批次：已完成**（2026-12-10；已随 `v0.2.0` 发布，发布证据见下方发布状态快照）。A：输入焦点冲突、panic 脱敏落盘、旧目录迁移演练与 0.2.0 版本冻结已完成，证据见 [test.md](./test.md) §7.12–7.13；B：outbound/规则复制、删除引用提示、路由目标选择器、VLESS 单用户/clients 覆盖提示、DNS tag 关联规则已完成，终端记录见 [test.md](./test.md) §7.14，`TestDNSFlowConfigPassesNativeValidation` 经真实 Xray 26.11.9 通过；C：`validate` 子命令支持本地/`--native`、文本/JSON、`--fail-on-warning` 与退出码 0/1/2/3，`TestValidateRealXraySuccessAndRejection` 等通过，CLI 实测 `ok=0 syntax=1 read=2 native=3` 且不创建数据目录。全量 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...`、`go vet`、`gofmt`、`golangci-lint run` 通过，覆盖率见 [test.md](./test.md) §9.2。临时实施计划已按文档规则删除。

- **0.2.0 发布候选 A：已完成**（2026-12-10；候选验收时位于 `dev`，其后已随 `v0.2.0` 合并、打 tag 并推送）。① 文本输入不再被 `e` 等字符键截获，协议表单完整 settings JSON 改用 `F4`；`TestProtocolFormTextInputAcceptsCharacterKeys`、`TestF4OpensSettingsJSONWhileInputFocused` 通过，真实终端记录见 [test.md](./test.md) §7.12。② 入口 panic 恢复并把脱敏堆栈写入轮转日志；`TestPanicRecoveryLogsStackAndReturnsFailure`、`TestPanicLogRedactsSecretLikeText` 通过。③ 旧 macOS / Linux 数据目录手动复制到 `~/.xrayforge` 后，配置、校验计数、回收站与 Xray 设置均可读；主流程、缩放、单色、导出与回收站恢复走查见 [test.md](./test.md) §7.13。④ `version.txt` 与 CHANGELOG 冻结为 `0.2.0`；`cmd/xrayforge` 覆盖率 71.7%，全量真实 Xray `-race` 测试通过。该条是候选验收记录；实际发布动作以下方 0.2.0 发布状态快照为准。

> 状态约定：只允许「未开始 / 进行中 / 已完成（逐条附退出条件证据）/ 阻塞」，禁止「主体完成」这类模糊表述（见 [workflow.md](./development/workflow.md) §10）。
> 0.2.1 发布状态（2026-12-11 首次推送后复核快照）：版本号为 `0.2.1`；**发布点**为 annotated tag `v0.2.1`（tag 对象 `d7ec71d`）→ `df8f66b`，即 `dev` → `main` 的 `--no-ff` 合并提交；`main`、`dev` 与 tag 均已推送。首次复核结果：`origin/main` = `df8f66b`、`origin/dev` = `f9d7859`、远端 `refs/tags/v0.2.1^{}` = `df8f66b`，`git merge-base --is-ancestor df8f66b origin/main` 成立；临时构建 `--version` 输出 `xrayforge 0.2.1`。本快照只记录首次推送后的状态，后续发布记录文档合回不改变 tag 指向。本次按业主要求未触发或等待远端 CI，发布前门禁与真实 Xray 26.11.9 测试证据见 [test.md](./test.md) §6.1 与 §9.1。
> 0.2.0 发布状态（2026-12-10 首次推送后复核快照）：版本号为 `0.2.0`；**发布点**为 annotated tag `v0.2.0`（tag 对象 `9105a0e`）→ `8269e12`，即 `dev` → `main` 的 `--no-ff` 合并提交；`main`、`dev` 与 tag 均已推送。首次复核结果：`origin/main` = `8269e12`、`origin/dev` = `770abae`、远端 `refs/tags/v0.2.0^{}` = `8269e12`，`git merge-base --is-ancestor 8269e12 origin/main` 成立；临时构建执行 `xrayforge --version` 输出 `xrayforge 0.2.0`。本快照只记录首次推送后的状态，后续主线继续前进属正常，tag 固定在发布点。本次按业主要求未触发或等待远端 CI，发布前本地门禁与真实 Xray 26.11.9 测试证据见 [test.md](./test.md) §9.2。

> 2026-12-07 定版 0.1.0 结论：M0 ~ M7 全部完成。M6 的七项走查见 [test.md](./test.md) §7.3；M7 的 P1 逐项核对与顺延见 OQ-21（已关闭）。2026-12-08 针对验收评审 §6 的未核实项做了真实终端复验（M6/M7 走查重放、视觉两项、迁移记录核对），结果与发现的两个缺陷见 [test.md](./test.md) §7.6（OQ-30、OQ-31）。证据命令与门槛见 [test.md](./test.md) §9。同日发布 0.1.1 补丁：修复回收站崩溃、表单按键吞字符、新增空用户、恢复部分失败与向导残留，并补齐格式门禁；用户可见变化见 [CHANGELOG.md](../CHANGELOG.md)。
> 0.1.1 发布状态（2026-12-07 复核快照）：版本号为 `0.1.1`；**发布点**为 tag `v0.1.1` → `61d2f67`，已合回 `main`（`--no-ff`，合并提交 `cce1128`）并推送；**当前主线** `origin/main` = `b8a6a7f`（含发布后的文档提交）。`git merge-base --is-ancestor 61d2f67 origin/main` 成立；发布后 main 继续前进属正常，tag 固定在发布点。另有一项凭据显隐焦点修复已合入 `main` 但未包含在 tag 中，登记在 CHANGELOG「未发布」小节。评审证据见 [reviews/2026-12-07-0.1.1-closure-review.md](./reviews/2026-12-07-0.1.1-closure-review.md) 与 [reviews/2026-12-07-post-0.1.1-review.md](./reviews/2026-12-07-post-0.1.1-review.md)。

- **M0、M0.5：已完成**（2026-12-07）。工程骨架、JSONC 有序值树、声明表编解码、四级校验、xray 子进程、最小存储、会话与切片 TUI 均已落地；96 个 Xray 可解析的官方 `.jsonc` 样本经 `parse → decode → encode → parse` 值树等价（另 2 个上游尾逗号样本被 Xray 同样拒绝，不计入），真实 xray 26.11.9 原生校验与伪终端交互通过。
- **M1：已完成**。P0 协议与段顶层声明、通用类型/枚举/标签/凭据清单已核实；嵌套子结构的剩余核实项在 config-spec §3 登记。
- **M2：已完成**。官方样本以 `go:embed` 固化为测试资产（96 个可解析样本往返、2 个上游无效样本明确排除），六条无损不变式均有测试；新增 PortList/Address/StringList/NetworkList/Duration 解析视图与共享 Cursor，显式 `null` 的已知对象段也能原样保留。
- **M3：已完成**（2026-12-07）。声明驱动的 required/enum/range/pattern/condition 覆盖已建声明表，routing target/balancer/selector/fallback、端口冲突、内部 handler/DNS 标签引用均有正反例；枚举按 Xray 实际语义区分 error 与静默回退 warning。退出条件证据：每个错误码有正反例测试（`TestStructuralTypeMismatchHasBothExamples`、`TestFieldTypeMismatchHasBothExamples`、`TestInboundPortRequiredHasBothExamples` 及 `engine_test.go` / `rules_test.go` / `native_test.go` 其余用例），`field.type_mismatch` 零测试缺口已消除；未核实字段不产生规则的测试 `TestUnverifiedFieldProducesNoRules` 通过；版本降级测试 `TestDowngradeOnlyFieldAndSemantic` / `TestDowngradeAppliesToSemanticErrors` 通过；错误码目录与实现已在 `design/validation.md` §3 对齐。未展开的嵌套结构继续由 Raw 与原生校验兜底；标签引用的完整建模已定为独立里程碑（OQ-19），DNS 多 server 组合校验不做（OQ-20 已关闭），二者均不阻塞本里程碑。2026-12-08 OQ-26 收口：9 个仅触发侧错误码补齐反例，`TestFieldPositiveExamples` 不再给 `reference.unknown_outbound_tag` 开例外；`TestErrorCodeExamplesCovered` / `TestErrorCodeCatalogMatchesImplementation` 守护 26 个已实现码的正反例与目录一致性，mutation 验证反例能抓规则回归，`validation` 覆盖率 80.6%。
- **M4：已完成**。Runner 覆盖成功/拒绝/超时/未知退出/不可用分支，环境缺失由 validation 统一分类，原生输出可提取常见数组路径并继续脱敏；真实 Xray 26.11.9 的成功、routing 拒绝、证书缺失回归通过，OQ-9 已关闭。版本探测已接入启动装配。
- **M5：已完成**（2026-12-07）。配置/元数据、复制/重命名/回收站、按份保留策略、设置损坏恢复、导出确认与单份 `.bak` 均有测试；ConfigService 接通来源、最近校验计数与设置到 Runner 的应用，启动时读取 `settings.json` 并清理回收站。退出条件证据：[design/storage.md](./design/storage.md) §7 全部测试通过，其中原子写失败注入由 `TestWriteAtomicRenameFailureLeavesTargetIntact` / `TestWriteAtomicMkdirFailureLeavesNoTemp` 覆盖（原文件不变、无临时文件残留，spec CM-9）；覆盖率门槛与当前实测值只登记在 [test.md](./test.md) §9.2。
- **M6：已完成**（2026-12-07）。配置库、总览、入站/出站表单与排序还原、路由顺序、设置、导入摘要与导出确认均已接入；问题可跳转入站/出站/routing/DNS/log/policy/api/stats/sniffing/streamSettings；面包屑、帮助同源、未知字段只读查看器、默认值灰字、总览未核实计数、预览搜索与滚动、`r` 重新校验及 [design/tui.md](./design/tui.md) §8 的七类界面测试均已补齐。退出条件证据：[test.md](./test.md) §7 手工清单七项逐项走查并记录于 §7.3（键盘导航、缩放、单色、中文对齐、真实 Xray 校验与临时目录/进程检查逐帧通过；三选一退出由自动化覆盖、注释保留由往返测试覆盖，已如实标注）。字段级精确聚焦仍以路径匹配替代（OQ-21 结论③，huh v2 无公开 API，不阻塞里程碑）。
- **M7：已完成**（2026-12-07，定版 0.1.0）。路由规则覆盖 `RawFieldRule` 全部键并支持完整 JSON；balancer、DNS server、policy levels/system、sniffing、stats 空对象与 stream 标量/Raw 均可编辑；脚本字段使用多行文本；配置复制要求命名，列表区分「未校验」，切换配置取消会清除 pending，PATH 二进制仅作为设置建议；Ctrl+S 在 JSON/设置页不再误触发整配置保存。P0 协议表单的 `users`/`clients`/`accounts` 条目列表控件已在 M7 收尾补齐并通过真实 Xray 原生校验。M7 收尾另补齐：CB-19 协议向导（入站/出站按场景生成、产物可继续编辑）、回收站单份恢复（storage/app/TUI 三层，原 id 不变、占用拒绝覆盖）、真实终端七项走查（见 test.md §7.3）。退出条件「spec P1 逐项核对、未做的移入后续计划并更新 spec.md」已满足：OQ-21 已关闭，`vnext`/`servers` 旧形态转 OQ-22，V-5 字段级版本规则按业主裁决保持现状，字段级精确聚焦受 huh v2 API 限制不做，Reverse 表单为 P2 不做。
- **OQ-22 旧出站形态迁移：已完成**（2026-12-08 实现；2026-12-09 独立验收复审并完成缺陷修复）。出站协议表单 `Ctrl+K` 已提供「旧 → 扁平」预览与应用，单服务器五协议的基础构造、冲突中止与 `u` 还原可用；不做旧形态结构化编辑，导入仍无损。SOCKS `servers[0].users[0]` 的认证块已按官方样本展开，VMess/VLESS `multiplex` 已纳入展开集合，迁移成功提示恢复「按 `u` 还原」。OQ-32～34 与 DEBT-08 均已关闭/偿还；`TestMigratedOutputPassesNativeValidation` 直接消费迁移输出并由真实 Xray 26.11.9 接受，TUI 精确断言见 `TestCtrlKShowsMigrationPreviewAndCancelKeepsOriginal`、`TestCtrlKAppliesMigrationAfterConfirm`、`TestMigrationUndoRestoresLegacyShapeFromOutboundsList`。独立验收报告见 [reviews/2026-12-09-legacy-migration-acceptance.md](./reviews/2026-12-09-legacy-migration-acceptance.md)。
- **M8：已完成**（2026-12-08，2026-12-09 严格对齐修订）。`internal/domain/refs.go` 建立本地标签引用图（`inbounds[].tag`、`outbounds[].tag`、`api.tag`、`dns.tag`、`dns.servers[].tag`），`referenceRules` 改为消费索引并删除 `auxiliaryHandlerTags` 与无条件 `"api"` 放行；新增 `reference.dangling_dns_tag` info。退出条件证据：`TestTagIndexCoversAllSources` / `TestDanglingDNSTagBothExamples` / `TestAPICompatNameRemoved` / `TestOfficialSamplesNoFalseReferenceIssues` 通过。2026-12-09 严格对齐（OQ-29 已关闭）：移除内置 `"api"` 兼容名与 `reverse.bridges/portals` 标签解析，样本守护更新为 **88/96 零 error 级引用问题 + 8 个显式例外**（1 个引用未声明 `proxy`、1 个引用未声明 `"api"`、6 个 ReverseProxy 模板引用已移除 `reverse` 段标签）；`TestOfficialSamplesNoFalseReferenceIssues` 逐条校验每个例外确实触发 error，避免例外失效。样本中无 `dns.servers[].tag`，故 dangling info 为 0；OQ-26 反例全绿，既有 `reference.*` 语义与消息未变。事实见 reference.md §3.6。
- **OQ-25 出处守护与语义分层：已完成**（2026-12-08）。`internal/domain/source_test.go` 的 `TestSourceProvenance` / `TestSourceGuardCatchesViolations` 把「出处可复现」变成构建期约束：196 条 `Source` 全部指向含 `json` tag 的行，9 条粗引用补行号、7 处偏移修正、14 处语义混用迁到新增的 `FieldSpec.ConstraintSource`（18 条约束出处文件与行号有效），17 个协议分派槽位显式标 `FieldKindDispatch` 并跳过。213 字段 = 196 + 17，无隐式无出处。门禁：`go test ./internal/domain/... -run TestSource -v` 通过、`go build ./...`、`go vet ./...`、`gofmt -l internal cmd` 无输出、`golangci-lint fmt --diff` 无差异、`golangci-lint run` 0 issues、`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...` 全绿（9 个包），`domain` 覆盖率 59.9%（≥ 55%）。OQ-25 已关闭；设计写法同步至 `design/config-spec.md` §1 与 `design/domain-model.md` §3.1。
- **2026-12-09 问题处置批次：已完成**。原定四项的范围与证据：① OQ-30 配置列表刷新——`TestConfigListRefreshesAfterServiceInjection`、`TestTrashRestoreRefreshesConfigList` 通过；② OQ-31 帮助面板裁剪与滚动——`TestHelpPanelScrollsWithinHeight` 通过，120×40 真实终端复验见 [test.md](./test.md) §7.7；③ OQ-29 引用图严格对齐——`TestAPICompatNameRemoved`、`TestTagIndexCoversAllSources`、`TestOfficialSamplesNoFalseReferenceIssues` 通过，样本 88/96 零 error + 8 例外；④ DEBT-07 旧形态迁移独立验收——报告 [reviews/2026-12-09-legacy-migration-acceptance.md](./reviews/2026-12-09-legacy-migration-acceptance.md)，DEBT-07 已偿还。方案与关闭口径见 [reviews/2026-12-09-open-issues-disposition-review.md](./reviews/2026-12-09-open-issues-disposition-review.md)。验收复审随后新增的 OQ-32～34 与 DEBT-08 已于同日修复并关闭/偿还，证据见 OQ 已关闭表与上方 CB-22 行。
- **2026-12-09 技术债务分批处理：已完成**。B1 守护与制度化——`TestNoFormalDocLinksIntoPlans` / `TestRelativeDocLinksResolve` / `TestDocLinkGuardCatchesViolations` 工具化文档一致性检查（44 份正式文档 / 459 条链接），`TestConfigListScreenSnapshot` / `TestOverviewScreenSnapshot` / `TestHelpPanelSnapshot` 补关键屏结构快照，发布前视觉验收写入 [test.md](./test.md) §6.1 / §7.10，DEBT-05 已偿还。DEBT-06 于 2026-12-09 关闭：业主裁决暂无免费条件执行远端 CI，以本地验证为门禁，证据见 [debt.md](./debt.md) §4。B2 台账对齐——DEBT-02 / DEBT-04 / DEBT-06 触发条件改写为可判定事件，OQ-21 / OQ-12 补台账指引。B3 诊断精度——`TestStructuralNotObjectHasBothExamples` 先红后绿，DEBT-03 已偿还。B4 无损输出——[ADR-0009](./adr/0009-lossless-blank-lines-and-indent.md) 修订 ADR-0005 与 [serialization.md](./design/serialization.md) §1.4/§6，`TestRoundTripPreservesBlankLinesAndIndent` 逐字节往返、98 样本往返、`TestEqualDetectsBlankLineLoss` 守护，真实终端只改 `tag` 后导出的 `diff` 无格式噪声（[test.md](./test.md) §7.11），DEBT-01 已偿还；六条不变式逐条证据见 [domain-model.md](./design/domain-model.md) §10。每批均通过全量门禁，未 push。
- **DEBT-04 字段级规范全量核实：已完成**（2026-12-09）。按 [ADR-0010](./adr/0010-full-field-spec-verification.md) 以 B1～B6 六个独立批次核实 config-spec §3 全部子结构：B1 VLESS 入站四处 `Verified=false`；B2 VLESS 出站与 freedom 九处；B3 TLS / REALITY / sockopt；B4 11 处传输 `*Settings`；B5 sniffing geodata / DNS hosts / routing 匹配条件；B6 proxySettings / policy levels / trojan / VMess / wireguard / Duration。退出条件证据：`TestAllJSONFieldsVerified`（声明表零 `Verified=false`）、`TestSourceProvenance`（53 处约束出处）及六组子结构往返测试（`TestVLESSRemainderSubstructuresRoundTrip`、`TestVLESSOutboundAndFreedomSubstructuresRoundTrip`、`TestStreamSettingsSecuritySubstructuresRoundTrip`、`TestStreamSettingsTransportSubstructuresRoundTrip`、`TestGeodataAndSegmentSubstructuresRoundTrip`、`TestRemainingRawSubstructuresRoundTrip`），98 个官方样本不回归。DEBT-04 已偿还，临时计划按文档规则删除。
- **DEBT-02 字段级版本边界：已完成**（2026-12-09）。触发条件（本地同时存在 26.10.31 与 26.11.9 快照）已满足，按 [version-compatibility.md](./version-compatibility.md) §4 偿还：VLESS/VMess 出站 `multiplex` 与 freedom `firewall` 三处写入 `Since: "26.11.9"`；`unsupportedFieldRules` 在检测到可解析版本时按 `[Since, Until)` 生成 `version.unsupported_field` warning，`ValidateLocal` 不触发。退出条件证据：`TestVersionCompareParsesAndOrders`（解析与数值排序）、`TestVersionBoundIssueHasBothExamples` / `TestVersionUnsupportedFieldHasBothExamples`（Since/Until 正反例、旧版三字段与对齐版/未知/非法版本/null/缺省）、`TestErrorCodeExamplesCovered`（门槛 26→27）与 `TestErrorCodeCatalogMatchesImplementation`、`TestSourceProvenance`（按版本发现快照并真实执行，Source 196 / 分派槽位 17 / ConstraintSource 53；出处行号按 26.11.9 快照校正 71 处）。门禁：`go build ./...`、`go vet ./...`、`gofmt -l internal cmd` 无输出、`golangci-lint fmt --diff` 无差异、`golangci-lint run` 0 issues、`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...` 全绿（9 个包）。临时计划按文档规则删除。
- **验收环境**：`go build ./...`、`go vet ./...`、`gofmt -l internal cmd` 无输出、`golangci-lint fmt --diff`、`golangci-lint run` 0 issues、`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...` 通过（9 个包）。lint 是否可用以当次实测为准。技术栈见 [ADR-0001](./adr/0001-go-bubbletea-stack.md)。

## 3. 前置条件

- [x] 技术栈与关键决策定稿（[ADR-0001](./adr/0001-go-bubbletea-stack.md)、[ADR-0005](./adr/0005-jsonc-ordered-value-tree.md)、[ADR-0006](./adr/0006-field-spec-single-source.md)、[ADR-0007](./adr/0007-specgen-dev-tool.md)）
- [x] 依赖批准（OQ-1）
- [x] `go mod init`（module path `XrayForge`，OQ-2），并精确锁定依赖版本（OQ-7）
- [x] `golangci-lint` 提交前门禁已就位：`.golangci.yml` 配置与 `gofmt -l internal cmd`、`golangci-lint fmt --diff`、`golangci-lint run` 三条命令见 [test.md](./test.md) §6；是否可用以当次实测为准（2026-12-07 复核已执行，0 issues）
- [x] 记录 `reference/` 的版本与获取日期到 [reference.md](./reference.md)

## 4. 里程碑

### M0 · 工程骨架

范围：`go.mod`、目录结构、空入口、架构约束测试、测试框架、lint 配置。

退出条件：`go build ./...`、`go vet ./...`、`go test ./...` 通过（仅架构测试）；`go run ./cmd/xrayforge` 能显示空界面。

### M0.5 · 垂直切片（技术验证）

**目的**：在投入规范整理与全量模型之前，先用一条真实链路验证本项目风险最高的几个假设。

**范围**：只覆盖**已核实的字段子集**——`vless` 入站 + `streamSettings` + 一张表单 + 四级校验 + 原生校验 + 最小存储。不做规范整理，不碰未核实字段。

必须给出结论的风险项：

1. `jsonx` scanner 能否保住注释、键顺序、键拼写、数字字面量（最小可用版即可）。
2. 反射 + 声明表的编解码能否正确处理 `Optional[T]`、切片、指针。
3. huh v2 表单能否由声明表生成；切换协议后能否重建；问题列表能否跳到具体字段。
4. 屏幕栈、草稿保留、`u` 还原、三选一在 Bubble Tea 里的实现成本。
5. Lip Gloss 的中文对齐与终端缩放表现。
6. 界面测试方案：`teatest` 在当前 Charm v2 生态中找不到（OQ-17），需确定替代方案并验证能否支撑界面断言。

**退出条件**：上述六项各有明确结论；`go test ./...` 通过；结论与现有设计冲突处**必须提 ADR**，不得就地改设计。

**产出**：可运行的切片 + 结论清单（写入本文档「M0.5 结论」小节）。

#### M0.5 结论（2026-12-07）

| 风险项 | 结论 | 代价 / 后续 |
|---|---|---|
| 1. scanner 保真 | **可行**。`//`、`/* */`、`#`、键顺序/原始拼写、数字与字符串字面量均保留；96 个 Xray 可解析官方样本经值树与领域模型两次往返均深度相等 | 空行不保证；数组元素/闭合前注释需要专门槽位；注释写回采用规范化缩进。M2 继续覆盖手工边界样本（OQ-18⑧）。另 2 个上游无效尾逗号样本与 Xray 一样被拒绝 |
| 2. 反射 + 声明表 | **可行**。`Optional[T]`、`*Struct`、`[]*Inbound`、`jsonx.Value` 接口、标量整数/布尔、协议 settings 分派均可处理；结构不符进 `Extra.Invalid` 不中断导入 | 反射代码需集中并继续补支持类型；重复键目前保留首次绑定、其余进 `extra`，告警已实现；嵌套结构待 M1/M2 |
| 3. huh 表单 | **基本可行**。字段可由 `FieldSpec` 生成并双向写回；协议变化可重建 `huh.Form`；问题列表可按 `$.inbounds[n].settings.decryption` 打开表单并定位条目 | huh v2 没有公开的「按 key 聚焦字段」API，精确字段聚焦暂以路径匹配 + 表单底部该字段提示替代；后续可自写焦点适配或给 huh 提 issue。`users` 等复杂列表不适合 Input，仍需专用控件 |
| 4. 屏幕栈 / 草稿 / `u` / 三选一 | **可行，成本中等**。根模型持有栈，屏幕为有状态指针；进入表单保存值树快照，Esc 保留修改，`u` 重建快照，Ctrl+Q 弹三选一 | 快照以条目指针为键，排序后需迁移；删除/移动的完整语义在 M6 处理（OQ-18③） |
| 5. Lip Gloss 中文对齐 / 缩放 | **切片内可行**。标签交给 Lip Gloss 渲染，80×24 / 120×40 / 200×60 下模型与视图测试通过，真实伪终端可启动、导航、退出 | 尚未做逐列 golden 与单色终端走查；M6 按 [test.md](./test.md) §7 人工验证 |
| 6. 界面测试方案 | **选定方案 A**：直接驱动 `Update` / `View` + 标准 `testing`，不引入新依赖；伪终端脚本仅用于真实终端冒烟 | 不验证真实输入解析与渲染差异，M6 仍需真实终端手工清单；暂不引入 golden，避免大量 ANSI 噪声（OQ-17 已关闭） |

与设计无不可调和冲突，因此未新增 ADR。切片债务曾统一登记在 OQ-18（已关闭：8 项均已解决或转为一键迁移）。另实测确认 `certificateFile` 在 Build 阶段读取（OQ-9），环境缺失分类有效。

### M1 · 规范整理

范围：[design/config-spec.md](./design/config-spec.md) §3 的 M1-1 ~ M1-12、M1-14、M1-15；M1-13 为实测项，随 M4 完成（已提前实测）。

交付物：各协议与段的字段定义，带 `Source` 与 `Verified`；每个协议至少一个正例样本。

退出条件：P0 协议与段的字段全部核实；未核实项在 config-spec.md 中记录原因。**只写规范与声明表，不写界面。**

> 说明：M1 的产物直接落在 `domain` 的声明表上，与 M2 的范围有重叠是设计使然——声明表是规范的可执行形式（[ADR-0006](./adr/0006-field-spec-single-source.md)）。

### M2 · 领域模型与序列化

范围：`jsonx/`、`domain/`、`serialization/` 全量。

退出条件：`reference/Xray-examples` 的 96 个可解析 `.jsonc` 样本与手工构造样本的往返测试通过（另 2 个上游无效语法样本用于语法错误测试，不计入往返通过数，见 [reference.md](./reference.md) §2）；[design/domain-model.md](./design/domain-model.md) §10 的六条不变式有对应测试。

### M3 · 校验（结构、字段、语义、引用）

范围：`validation/` 的前四级。

退出条件：每个错误码有正反例测试；未核实字段不产生规则的测试通过；版本降级规则有测试。

### M4 · Xray 集成与原生校验

范围：`xray/`、`validation` 第五、六级。

退出条件：假二进制脚本覆盖全部分支；OQ-9 已实测并更新 [design/xray-integration.md](./design/xray-integration.md)；真实二进制集成测试通过（或在报告中注明跳过）。

### M5 · 存储与配置管理

范围：`storage/`、`app/config_service`、`app/settings_service`。

退出条件：[design/storage.md](./design/storage.md) §7 的测试通过。

> 与 spec 的差异：spec 把「配置管理全流程」与 TUI 放在同一阶段。这里把存储与用例层提前，原因是界面需要真实的服务层可调用，先做服务层可以避免在界面层写临时桩代码。

### M6 · TUI 核心

范围：配置列表、总览、入站/出站、路由、DNS 的屏幕；导航栈与草稿；校验面板；JSON 预览；导入导出；设置。

退出条件：[design/tui.md](./design/tui.md) §8 的界面测试通过；[test.md](./test.md) §7 的手工验证清单走查完成并记录。

### M7 · 收尾

范围：协议向导、Policy / API / Stats 表单、版本校验提示。

退出条件：spec 中 P1 条目逐项核对，未做的移入后续计划并更新 spec.md。

> 2026-12-07 定版核对：CB-3、CB-9、CB-12、CB-16、CB-17（stats 为空对象开关，无字段）、CB-21、XI-6 已有入口；CB-5/CB-6/CB-7 所需的 `users`/`clients`/`accounts` 专用列表控件与 CB-19 协议向导均已在 M7 收尾补齐；`vnext`/`servers` 旧形态仍以完整 settings JSON 编辑，转 OQ-22，不记为专用控件完成。V-5 字段级版本规则按业主裁决保持现状（OQ-21 结论）。M7 的真实终端走查见 test.md §7.3。spec 中保留 P1 优先级与验收标准。

### M8 · 标签引用完整建模

范围：`routing` 的 `inboundTag` / `outboundTag` / `balancerTag`、`dns.servers[].tag`、`api.tag` 纳入本地引用图；实现 `reference.dangling_dns_tag` 的 info 提示。`reverse.bridges/portals` 标签与内置 `"api"` 兼容名在 2026-12-09 严格对齐中移除（OQ-29 已关闭）。

退出条件：引用图覆盖上述全部标签来源与引用点；`reference.dangling_dns_tag` 有正反例测试；官方 96 个可解析样本在引用图下不产生新增误报——**2026-12-09 严格对齐后为 88 个零 error 级 `reference.*`，8 个上游样本显式登记为例外**（1 个引用未声明的 `proxy`、1 个引用未声明的 `"api"`、6 个 ReverseProxy 模板引用已移除 `reverse` 段的标签）。源码核实结果与边界见 reference.md §3.6，严格对齐结论见 OQ-29。

> 本里程碑属「新交互 / 跨模块」类，**进入前必须写详细计划**（见 [development/workflow.md](./development/workflow.md) §11）。

## 5. P0 协议的实现顺序

P0 协议范围不变（OQ-5 已关闭），实现顺序按复杂度排：`socks`、`http`、`vless`、`trojan`、`dokodemo-door`、`freedom`、`blackhole` 先行；`vmess`、`shadowsocks` 最后（settings 最复杂）。

## 6. 每个里程碑的完成报告格式

- 实现的功能
- 修改的模块
- 重要实现决策（偏离设计的需先提 ADR）
- 执行的测试与真实输出
- 退出条件逐条给出证据（测试函数名或命令输出；未达成写「无」并说明），状态只写「已完成 / 部分完成 / 进行中 / 阻塞」
- 已知限制
- 遗留事项

同时更新本文档的「当前状态」与 [CHANGELOG.md](../CHANGELOG.md)。

## 7. 范围控制

- 不在里程碑之间并行推进。
- 里程碑内发现设计需变更时，停下来说明并提 ADR，不静默改设计。
- spec 中的 P2 条目（Reverse 表单、默认导出目录）不进入任何里程碑。
- M0.5 的切片代码若与 M1 / M2 的正式实现冲突，以正式实现为准；切片结论必须保留在本文档。
