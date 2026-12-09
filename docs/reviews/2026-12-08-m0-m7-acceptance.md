# 初版实施验收评审（M0 ~ M7 里程碑）

> 评审对象：`dev` 分支 `ae7b503`（评审开始时 HEAD 为 `271230b`；评审期间合入 `ae7b503`「旧形态出站一键迁移」，已在新 HEAD 复跑全部门禁，见 §8）。
> 评审日期：2026-12-08。评审方式：只读核查 + 真实命令复跑 + 机器化全量比对 + 人工抽样，未修改任何产品代码。
> 本轮覆盖 M0（工程骨架）、M0.5（垂直切片）、M1（规范整理，核心链路与其余）、M2 ~ M7 的退出条件。
> 按 [README.md](./README.md) 规则 5，本文用里程碑与功能名表述，不使用临时批次编号。

## 1. 结论

**总体：M0 ~ M7 的退出条件基本达成，门禁全绿，无 P0/P1 缺陷；主要问题集中在「事实登记的精度」与「退出条件的表述口径」，共 6 项 P2。**

- **门禁层面**：`go build` / `go vet` / `gofmt` / `golangci-lint run`（0 issues）/ `golangci-lint fmt --diff` / `go test -race`（带真实 Xray 26.11.9，原生校验未跳过）全部通过；98 个官方样本逐字节一致；性能基准实测 277 µs / 869 µs，远低于 N-10 的 50 ms。
- **规范整理层面**（M1）：声明表共 213 个字段、196 条 `Source` 出处，其中 **166 条首行即命中上游 `json` tag**。没有发现凭空臆造的出处。
- **主要问题**：出处的行号精度与层级语义不统一（7 条行号偏移、14 条指向结构体或 `Build()` 约束逻辑、9 条无行号粗引用）；M3「每个错误码有正反例」的表述强于实际（warning / info 级码只见触发侧）；另有 3 处文档事实漂移与 1 项依赖清单不实。

| 等级 | 数量 | 编号 |
|---|---|---|
| P0 | 0 | — |
| P1 | 0 | — |
| P2 | 6 | D-01 ~ D-06（已登记 OQ-25 ~ OQ-28） |

## 2. 复跑结果（本次评审实际执行）

```bash
go version                                          # go1.27.4 darwin/arm64
go build ./...                                       # 通过
go vet ./...                                         # 通过
gofmt -l internal cmd                                # 无输出
golangci-lint run                                    # 0 issues.
golangci-lint fmt --diff                             # 无差异
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
#   app / arch / domain / jsonx / serialization / storage / tui / validation / xray 全部 ok（原生校验未跳过）
go test -cover ./...
#   app 79.2%  domain 58.6%  jsonx 72.8%  serialization 77.9%
#   storage 74.9%  tui 59.7%  validation 80.6%  xray 83.0%
go test -bench=. -benchmem -count=1 ./internal/jsonx ./internal/serialization
#   BenchmarkCommonConfigParseEncode     273464 ns/op
#   BenchmarkCommonConfigDecodeEncode    856856 ns/op
```

> 门禁在评审期间的两个基线上各跑过一次：`271230b`（`app` 77.6%、`tui` 58.6%）与 `ae7b503`（上列数字）。两次全绿；上列数字与 [../test.md](../test.md) §9.2 登记的 2026-12-08 快照一致。

样本库完整性（[../test.md](../test.md) §9.3 的脚本原样执行）：`find reference/Xray-examples -name '*.jsonc' | wc -l` = 98，`ls internal/serialization/testdata/configs/*.jsonc | wc -l` = 98，逐个 `cmp` **无 MISSING / DIFF**。

测试规模：9 个包共 184 个 `Test` 函数（`tui` 60、`validation` 30、`app` 34、`storage` 18、`serialization` 16、`xray` 10、`domain` 9、`jsonx` 4、`arch` 3）。

## 3. 退出条件对照

### 3.1 M0 工程骨架

| 退出条件 | 结论 | 证据 |
|---|---|---|
| build / vet / lint / test 全绿 | **达成** | §2 复跑输出 |
| 空界面可启动、可退出 | 达成（现已为完整 TUI） | `cmd/xrayforge/main.go` |
| 架构测试覆盖依赖矩阵且有自检用例 | **达成** | `internal/arch/arch_test.go`：`TestDependencyRules`（`go list -json` 取 Imports 断言矩阵）、`TestNoMutablePackageLevelState`（`go/ast` 扫描包级 var + 白名单）、`TestMutableGlobalDetectionCatchesViolations`（内联源码自检，含 `badMap`/`badSlice`/`badChan`/`badFunc` 与 `goodErr`/`goodRegexp` 白名单） |
| 依赖精确锁版本 | **达成（有偏差）** | `go.mod`：bubbletea v2.2.0、huh v2.0.3、lipgloss v2.1.1、go-cmp v0.7.0；`bubbles/v2` 实为 **indirect v2.0.0**（经 `huh → filepicker` 引入），见 D-06 |
| `.gitignore` 含 Go 产物 | **达成** | `/xrayforge`、`/bin/`、`*.test`、`*.out`；`go.sum` 未被忽略 |
| lint 配置 | **达成** | `.golangci.yml`（v2）启用 govet / staticcheck / errcheck / ineffassign / unused + gofmt / goimports formatter，无风格类 linter |

### 3.2 M0.5 垂直切片

| 退出条件 | 结论 | 证据 |
|---|---|---|
| 六项风险各有结论并写入 roadmap | **达成** | [../roadmap.md](../roadmap.md)「M0.5 结论」六行表格，逐项含「结论 + 代价/后续」 |
| 界面测试方案已定并同步文档 | **达成（有一处未同步）** | 选定方案 A（直接驱动 `Update`/`View`），已同步 [../test.md](../test.md) §4 与 [../architecture.md](../architecture.md) §1.1 第 19 行；同节第 28 行仍写「待定」，见 D-05(a) |
| 真实 xray 跑通原生校验、临时目录已清理 | **达成** | `TestRealBinaryIntegration`（`XRAYFORGE_TEST_XRAY` 启用）、`TestCheckBranchesAndCleanup`；`internal/xray/testdata/fakebin/` 覆盖分支 |
| 带注释示例导入导出注释保留在原位 | **达成（人工项部分覆盖）** | `TestOfficialExamplesRoundTrip`、`TestSaveAndLoadPreservesComments`；[../test.md](../test.md) §7.3 如实标注「部分通过」 |
| 结论与设计冲突处提 ADR | **达成** | 六项结论与设计无可调和冲突，roadmap 已写明「因此未新增 ADR」 |

### 3.3 M1 规范整理

| 退出条件 | 结论 | 证据 |
|---|---|---|
| 字段全部核实或记录未核实原因 | **达成** | 213 个字段：196 条带 `Source`；4 个 `Verified=false`（`reverse`、`testseed`、`fallbacks` 等）均写明「子结构未展开」 |
| 每个协议至少一个正例样本 | **达成** | `internal/serialization/testdata/configs/` 98 个样本；`TestProtocolExamplesRoundTrip` 等 |
| 声明表与结构体双向一致 | **达成** | `MustRegister` 初始化期双向校验 + `TestInvariantSpecCoversAllRegisteredStructs` |
| config-spec §3 与 roadmap 范围同步 | **达成** | M1-13 标注「执行时机：M4」；roadmap M1 范围为「M1-1 ~ M1-12、M1-14、M1-15」 |
| `Secret` 覆盖凭据字段并有脱敏测试 | **达成** | 13 处 `Secret: true`（`settings.go` 12、`config.go` 1）；`TestRedactSecretValueAndKey`、`TestRedactTransparentProtocolAndRealitySecrets` |

**出处核查（本项为 M1 的核心验收）**：对全部 196 条 `Source` 做机器化比对——解析引用行，检查该行是否含该字段的 `json` tag。

| 结果 | 条数 | 说明 |
|---|---|---|
| 首行即命中 `json` tag | **166** | 精确可复现 |
| 行号偏移 1 ~ 3 行（文件与结构正确） | 7 | 见 D-01 |
| 指向段结构体或 `Build()` 约束逻辑，非键定义行 | 14 | 见 D-02 |
| 无行号粗引用（整文件） | 9 | 见 D-03 |
| 引用文件/路径不存在 | **0** | — |
| 凭空或指向无关代码 | **0** | `security` 一条指向 REALITY 分支，属约束引用，见 D-02 |

### 3.4 M2 ~ M7

| 里程碑 | 结论 | 关键证据 |
|---|---|---|
| M2 领域模型与序列化 | **达成** | 98 样本逐字节在库且全量往返（`TestOfficialExamplesRoundTrip`）；六条不变式各有测试（`TestInvariantManualBoundarySamples`、`TestInvariantUnsetKeysNotWrittenAndNullPreserved`、`TestInvariantArrayOrderAndUnknownExtra`、`TestInvariantInvalidRawSurvives`、`TestDependencyRules`、`TestInvariantSpecCoversAllRegisteredStructs`） |
| M3 校验前四级 | **达成（口径偏强）** | 26 个错误码；`field.type_mismatch` 已补齐（`TestFieldTypeMismatchHasBothExamples`）；`structure.not_object` / `reference.dangling_dns_tag` / `version.unsupported_field` 在 [../design/validation.md](../design/validation.md) §3 诚实标注「未实现/不触发」并单列成表；但 warning / info 级码缺显式反例，见 D-04 |
| M4 Xray 集成 | **达成** | `TestProbeStates`、`TestParseVersion`、`TestCheckBranchesAndCleanup`、`TestCheckTimeoutKillsProcessGroup`、`TestSafeEnvExcludesConfDir`（显式排除 `XRAY_LOCATION_CONF`）、`TestNativeOutputIsRedacted`、`TestRealBinaryIntegration` |
| M5 存储与配置管理 | **达成** | 原子写失败注入 `TestWriteAtomicRenameFailureLeavesTargetIntact` / `TestWriteAtomicMkdirFailureLeavesNoTemp`（M5 退出条件曾缺项，已闭合）；`TestImportLeavesSourceUntouchedAndListExcludesMeta`、`TestMoveToTrashMovesBothAndPurgeGroups`、`TestSettingsCorruptRenamedAndDefault`、`TestExportSameConfirmAndSingleBackup` |
| M6 TUI 核心 | **达成** | §8 七类测试齐全；九条界面契约各有测试：`TestBreadcrumbShowsStackPath`（三级路径逐层断言）、`TestHelpPanelMatchesKeys`、`TestGlobalKeyBindingsConsistent`、`TestUnknownFieldViewerReadOnly`、`TestDefaultHintOnlyWhenVerified`、`TestOverviewShowsUnverifiedCount`、`TestPreviewSearchAndScroll`、`TestIssuesRRevalidates`、`TestNavigateToIssueCoversAllSegments`（覆盖 log/policy/api/sniffing/streamSettings 六种落点，断言屏幕种类而非仅「已打开」） |
| M7 收尾 | **达成** | P0 协议表单可独立产出可用配置（`TestUICreatedConfigPassesRealXrayValidation` 真实二进制通过）；协议向导 `TestInboundWizardGeneratesEditableEntry` / `TestOutboundWizardGeneratesFreedom` / `TestWizardCancelKeepsConfiguration`；回收站单份恢复 `TestTrashScreenListsAndRestores` / `TestRestoreFromTrashRejectsOccupiedIDAndBadKey` |

## 4. 缺陷清单

### D-01 · P2 · `Source` 行号偏移 1 ~ 3 行

- 现象：7 条出处的行号指到相邻字段。实测：`tag` 标 `infra/conf/xray.go:112`（该行是 `json:"port"`，`json:"tag"` 实际在 115）；`sniffing` 标 `:114`（实际 117）；另一处 `tag` 标 `xray.go:207`（实际 206）；`level` / `email` 标 `common.go:280-283`，实测偏移 1 ~ 2 行。
- 影响：项目自定的引用规范是「相对路径 + 行号」（[../reference.md](../reference.md) §4），行号失效会削弱「出处可复现」，而这条规范的立论就是「出处不可复现的规范等于没有规范」。
- 建议：补一条 `go test` 内的出处守护测试——断言每条 `Source` 的首行确实含该字段的 `json` tag（本次评审的比对脚本可直接转为测试），把行号漂移变成构建期失败。

### D-02 · P2 · `Source` 同时承担「键名出处」与「约束出处」两种语义

- 现象：14 条出处指向段结构体定义或 `Build()` 校验逻辑，而非键定义行。例如 `api` 标 `api.go:16-20`（该处是 `APIConfig` 结构体，不是顶层 `api` 键）、`routing` / `dns` / `policy` 同理；`security` 标 `transport_internet.go:117-124`（REALITY 分支的 `Build()` 逻辑）；`id` / `flow` / `encryption` / `reverse` / `testseed` 标 `vless.go` 的 `Build()` 段。
- 附带正面评价：其中多数带语义注释（「入站禁填」「子结构未展开」「仅 users==nil 且 clients==nil 时走单用户分支」），作为**约束出处**是准确且有价值的——问题在于它与键名出处共用一个 `Source` 字段，读者无法区分「这里讲键名」还是「这里讲约束」。
- 建议：拆为 `Source`（键名出处，须含 `json` tag）与约束出处（可指 `Build()` 行），或统一写法为 `键名出处；约束见 xxx:行`。

### D-03 · P2 · 26 条出处缺精确行号

- 现象：17 个字段无 `Source`——均为协议分派槽位（`vless` / `socks` / `http` / `trojan` / `dokodemo` / `vmess` / `shadowsocks` / `freedom` / `blackhole` / `raw`），它们不是 JSON 键而是 Go 侧的 settings 分派键，缺出处可理解但未标注原因。另有 9 条为整文件粗引用（`inbounds`、`outbounds`、`listen`、`port`、`protocol`、`settings`、`streamSettings`，`Source` 只有 `infra/conf/xray.go`，无行号）。
- 建议：分派槽位改用 `GoName` 标注或加注「非 JSON 键」；粗引用补上行号（这些键的定义位置在 `xray.go` 的 `XrayConfig` / `InboundDetourConfig` 中，行号明确）。

### D-04 · P2 · M3「每个错误码有正反例」的表述强于实际

- 现象：[../roadmap.md](../roadmap.md) §2 的 M3 证据写「每个错误码有正反例测试……及其余用例」。按测试中出现次数与断言内容核对：
  - 有明确正反例的：`structure.type_mismatch`、`field.type_mismatch`、`structure.inbound_port_required`（三个 `*HasBothExamples`）、`structure.removed_section`（表格含 `want=false`）、`field.required` / `field.pattern` / `field.range`、`structure.unknown_protocol`（含 wireguard「不应报未知协议」）。
  - **只见触发侧**：`field.enum_fallback`（`TestEnumFallbackWarnings` 只断言 warning 出现）、`semantic.duplicate_tag`、`semantic.target_conflict`、`reference.unknown_inbound_tag` / `unknown_balancer_tag` / `empty_selector`、`version.binary_mismatch`、`structure.duplicate_key` / `_ci`。
- 缓解因素：`TestFieldPositiveExamples` 作为聚合反例，断言合法样本不产生任何 error 级问题，覆盖了 error 级码的反面；但上述只见触发侧的码多为 warning / info 级，聚合正例管不到它们。
- 建议（二选一，需业主定）：补 warning / info 级码的「不触发」断言；或把退出条件改写为「error 级逐码正反例 + warning/info 级触发例 + 合法样本零 error」，并同步 roadmap 表述。

### D-05 · P2 · 三处文档事实漂移

| 位置 | 文档写的 | 实测 |
|---|---|---|
| [../architecture.md](../architecture.md) §1.1 第 28 行 | 「界面测试工具待定（OQ-17）」 | 同文件第 19 行、[../design/tui.md](../design/tui.md) §8、[../test.md](../test.md) §4 均写「OQ-17 已关闭」，**同一文件内自相矛盾** |
| [../test.md](../test.md) §9.2 | 2026-12-07 快照记 `tui` 覆盖率 58.5% | 该时点复测两次均为 **58.6%**（其余 7 个包一致）。同段 2026-12-08 快照与本次实测完全一致，仅历史数字有 0.1pp 偏差 |
| [../roadmap.md](../roadmap.md) M2 退出条件、[../spec.md](../spec.md) N-1、[../intent.md](../intent.md) S2 | 「全部 98 个 `.jsonc` 样本往返测试通过」 | 实为 **96 个可解析样本往返 + 2 个上游无效语法样本**（[../reference.md](../reference.md) §2 已如实记录）。退出条件字面不可满足，读者会认为未达成 |

### D-06 · P2 · 依赖清单把间接依赖列为运行时依赖

- 现象：[../architecture.md](../architecture.md) §1.1 的运行时依赖清单含 `charm.land/bubbles/v2`，但全仓库 `grep` **无任何 `bubbles` import**；`go mod why` 显示它是经 `charm.land/huh/v2 → bubbles/v2/filepicker` 间接引入，`go.mod` 亦标记 `// indirect`（v2.0.0）。
- 影响：依赖清单是「业主批准的依赖」清单（OQ-1），列一个未使用的直接依赖会让「新增依赖需确认」的边界失真。
- 建议：从运行时依赖清单移出，或注明「经 huh 间接引入，非直接使用」。

### D-07 · 流程事项（非缺陷，登记为 OQ-28）

M2 ~ M7 在没有逐里程碑详细计划的情况下推进，与「每个批次进入前编写该批次计划」的既定约定不一致；且当时的验收结论写在临时计划目录、随后按规则删除，导致「完成」一度不可复核。本次评审补记了证据。后续里程碑建议恢复「进入前写计划、退出条件编号化、完成后逐条附证据」。

## 5. 值得肯定的部分

1. **无损契约在强类型化后仍守住**。`users` / `clients` 从 Raw 展开为强类型后，未知键与非法元素仍有回归守护（`TestInvariantTypedUserArraysRoundTrip` 含 `"futureField":"keep"`、`TestInvariantInvalidUserArraySurvives`、`TestTypedUserIDRulesAndClientsOverride`）。
2. **声明表出处不是摆设**。196 条出处中 166 条可直接对到上游 `json` tag，且 `Verified=false` 的字段一律写明原因（「子结构未展开」），符合「不猜」的约定。
3. **错误码目录诚实**。三个不触发的码单列成表并写明后续出处（OQ-19、OQ-21 结论），没有把「已登记」冒充「已实现」。
4. **界面契约测试断言真实行为**。面包屑逐层断言三级路径、问题跳转覆盖六种落点并断言屏幕种类，不是「只断言打开了表单」。
5. **验收基线可复核**。[../test.md](../test.md) §9 固化了门禁命令、覆盖率门槛、样本逐字节比对脚本与性能基准，本次评审的复跑全部照此执行并通过。

## 6. 未能核实的部分

- **真实终端走查**：[../test.md](../test.md) §7.3 的逐帧记录只能追溯其文字，本次无法重放 `tmux` 走查过程。
- **视觉表现**：中文对齐、单色配色、缩放逐帧属于人工判断，本次未重新走查。
- **字段声明的逐条人工核对**：本次做的是机器化全量比对（196 条）+ 人工抽样（9 条），未逐条打开上游源码对照全部 213 个字段的类型与必填性。
- **旧形态出站迁移功能**（评审期间合入，见 §8）：CB-22 的交互与 ADR-0008 的迁移无损性未在本次验收范围内，未评估。

## 7. 复现方法

```bash
# D-01 / D-02 / D-03：出处精度
#   解析 internal/domain/{config,segments,settings}.go 的 (Name, Source) 对，
#   打开 reference/Xray-core/<Source 文件> 的引用行，检查是否含 json:"<name>"；
#   见 §3.3 的结果表
# D-04：错误码正反例
grep -rho '"\(structure\|field\|semantic\|reference\|version\|xray\)\.[a-z_]*"' \
  --include='*_test.go' internal | sort | uniq -c
# D-05：文档漂移
grep -n "OQ-17" docs/architecture.md          # 第 19 行与第 28 行矛盾
go test -cover ./internal/tui                  # 58.6% vs test.md §9.2 的 58.5%
# D-06：依赖清单
grep -rn "charm.land/bubbles" --include='*.go' .   # 无输出
go mod why -m charm.land/bubbles/v2                # 经 huh/v2 → filepicker 引入
```

## 8. 评审期间合入的提交

评审进行到一半时合入 `ae7b503`（`feat(migration): add one-click legacy outbound settings migration`）：新增 `internal/app/legacy_migrate.go`（236 行）与其测试（168 行）、[../adr/0008-legacy-outbound-migration.md](../adr/0008-legacy-outbound-migration.md)，并在 TUI 侧接入旧形态出站的一键迁移；同时关闭 OQ-22、改写 OQ-21 与 OQ-18 的相关表述，并删除临时计划文件。

处理方式：本文的里程碑验收范围是 M0 ~ M7 的初版实施，该提交不属于本次验收对象；但它改变了被测状态，因此**在新 HEAD 上重跑了全部门禁**（§2 的第二组数字），结论仍为全绿，覆盖率与 [../test.md](../test.md) §9.2 的 2026-12-08 快照一致。该提交自身的验收（CB-22 交互、ADR-0008 结论、迁移的无损性）不在本文范围，建议单独评审。

未修缺陷已按 [README.md](./README.md) 规则 3 登记为 OQ-25 ~ OQ-28，本文只写证据与结论，不重复登记。
