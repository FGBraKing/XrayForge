# B5 ~ B10 验收结论与后续推进计划

> 本文件属于 `docs/plans/` 下的临时计划，**不纳入文档体系，其他文档不得引用**（规则见 [README.md](./README.md)）。
> 里程碑定义以 [../roadmap.md](../roadmap.md) 为准；本文件只做验收与批次细化。
> 验收日期：2026-12-07。验收方式：只读核查 + 真实命令复跑，未修改任何代码。

## 0. 结论摘要

| 批次 | 里程碑 | 标记状态 | 验收结论 | 一句话理由 |
|---|---|---|---|---|
| B5 | M2 | 已完成 | **达成** | 98 个官方样本逐字节在库并全量往返，六条不变式各有测试 |
| B6 | M3 | 已完成 | **部分达成** | 规则与降级测试齐全，但「每个错误码正反例」未满足，另有错误码文档/实现漂移 |
| B7 | M4 | 已完成 | **达成**（含小缺口） | 假二进制分支、环境变量白名单、超时杀进程组、真实二进制回归均有测试 |
| B8 | M5 | 已完成 | **部分达成** | 服务层功能与存储测试基本到位，但原子写失败注入缺失、`internal/app` 覆盖率仅 13.4% |
| B9 | M6 | 已完成 | **未达成** | 设计要求的界面测试缺 2 类、手工清单 7 项未走查、多条设计条款未实现 |
| B10 | M7 | 已完成（主体） | **未达成** | P1 关键项（协议向导、字段级版本规则）未做，且 P0 协议表单仍无法独立产出可用配置 |

同时发现三处**环境/文档事实偏差**，与代码无关但会让「已完成」的说法失去可复核性：

1. `golangci-lint` 本机未安装（`command -v` 无结果），但 [../roadmap.md](../roadmap.md) §3 写「本机 v2.15.0」、[../test.md](../test.md) §7.2 写「`golangci-lint run`（0 issues）」。
2. `go.mod` 实际锁定 `charm.land/bubbles/v2 v2.0.0`，而 [../oq.md](../oq.md) OQ-7 与批次文件写 `v2.2.2`。
3. [../design/tui.md](../design/tui.md) §8 仍要求三种尺寸的 golden 输出与 `-update` 机制，而 OQ-17 已决定「暂不引入 golden」——设计文档未随之修订，属未留痕的设计偏离。

**总体判断**：B5/B7 的「已完成」站得住；B6/B8 需要补齐退出条件；B9/B10 的「已完成」是**虚假完成**，M6/M7 应回退为「进行中」。

## 1. 验收方法与可复核命令

以下命令在验收时实际执行，输出可复现：

```bash
go build ./...                                   # 通过
go vet ./...                                     # 通过
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray \
  go test -race ./...                            # 9 个包全部 ok（未跳过原生校验）
go test -cover ./...                             # 见 §2 各包覆盖率
go test -coverpkg=./internal/... -coverprofile=/tmp/xf.out ./internal/... \
  && go tool cover -func=/tmp/xf.out             # 跨包覆盖率
golangci-lint run                                # 无法执行：本机未安装
```

规模基线：非测试代码 11106 行、测试代码 3199 行、117 个测试函数；`internal/serialization/testdata/configs/` 含 98 个 `.jsonc` + 1 个 `README.md`。

## 2. 逐批次验收

### B5 · M2 领域模型与序列化 —— 达成

退出条件：98 个官方样本 + 手工样本往返通过；domain-model §10 六条不变式各有测试。

- 样本库**真实全量**：`reference/Xray-examples` 的 98 个 `.jsonc` 全部在库，md5 逐个比对**内容完全一致**（仅 `Trojan-gRPC-Caddy2／Nginx__*` 因全角斜杠改名为 `_`）。不存在「只放了一部分样本」的情况。
- 六条不变式均有对应测试：`TestOfficialExamplesRoundTrip` / `TestInvariantManualBoundarySamples`（不变式 1）、`TestInvariantUnsetKeysNotWrittenAndNullPreserved`（2）、`TestInvariantArrayOrderAndUnknownExtra`（3、4）、`TestInvariantInvalidRawSurvives`（4）、`TestDependencyRules`（5）、`TestInvariantSpecCoversAllRegisteredStructs`（6）。
- 覆盖率：`jsonx` 72.8%、`serialization` 77.7%、`domain` 58.4%。

**保留意见**（不阻塞达成）：`jsonx/value.go` 跨包覆盖率仅 9.8%，是值树核心类型，建议在后续批次补测。

### B6 · M3 校验前四级 —— 部分达成

退出条件：每个错误码有正反例测试；未核实字段不产生规则的测试通过；版本降级规则有测试。

已达成的部分：

- 「未核实字段不产生规则」：`TestUnverifiedFieldProducesNoRules` 存在。
- 版本降级：`TestDowngradeAppliesToSemanticErrors`、`TestDowngradeOnlyFieldAndSemantic` 存在。
- 覆盖率 `validation` 81.1%，为全项目最高。

未达成的部分：

- **正反例不全**。按错误码统计测试中的出现次数，以下码只出现 1 次，抽查均为「只测触发侧」，未见「不应触发」的反例：`field.enum_fallback`（`rules_test.go:78-87`）、`semantic.duplicate_tag`（`rules_test.go:222-229`）、`semantic.target_conflict`（`rules_test.go:158`）、`reference.unknown_inbound_tag`（`engine_test.go:119-130`）、`reference.unknown_balancer_tag`（`rules_test.go:160`）、`version.binary_mismatch`（`engine_test.go:106`）。`field.type_mismatch` 在测试中出现 **0** 次。
- **错误码目录与实现漂移**：
  - 代码产出 `field.type_mismatch`（`internal/validation/raw_rules.go:137,173,184,248`），但 [../design/validation.md](../design/validation.md) §3 未登记。
  - 文档登记 `structure.not_object`，代码中不存在。
  - `reference.dangling_dns_tag`、`version.unsupported_field` 文档已注明未实现/首版不触发（诚实），但意味着 M3 的「错误码清单」尚未闭合。

### B7 · M4 Xray 集成与原生校验 —— 达成（含小缺口）

- 假二进制 `internal/xray/testdata/fakebin/xray-fake` 存在；分支测试齐全：`TestCheckBranchesAndCleanup`、`TestCheckTimeoutKillsProcessGroup`、`TestProbeStates`、`TestProbeRejectsNonXrayAndMissingBinary`、`TestParseVersion`、`TestNativeResultCodesAndSeverities`、`TestNativePathExtractionAndFallback`。
- 环境变量白名单：`TestSafeEnvExcludesConfDir` 存在，`internal/xray/runner.go:131` 显式排除 `XRAY_LOCATION_CONF`，并按设置注入 `XRAY_LOCATION_ASSET` / `XRAY_LOCATION_CERT`（`runner.go:125-129`）。
- 真实二进制：`TestRealBinaryIntegration` 在设置 `XRAYFORGE_TEST_XRAY` 时实际执行，本次验收已跑通（未跳过）。
- 脱敏：`TestNativeOutputIsRedacted`、`TestRedactSecretValueAndKey`、`TestRedactTransparentProtocolAndRealitySecrets` 存在。
- 覆盖率 `xray` 83.0%。

小缺口：资产/证书目录的**原生校验生效路径**没有专门的正反例测试（只有设置持久化与注入代码），建议随 B14 补。

### B8 · M5 存储与配置管理 —— 部分达成

已达成的部分（对照 [../design/storage.md](../design/storage.md) §7 十项）：

- 权限 0700/0600：`atomic_test.go:29-34,54-59`、`settings_test.go:35-36`。
- 导入不动原文件、`*.meta.json` 不列出：`TestImportLeavesSourceUntouchedAndListExcludesMeta`。
- 删除进回收站、按份与按 90 天清理：`TestMoveToTrashMovesBothAndPurgeGroups`（含 `os.Chtimes` 造 100 天前文件）、`TestPurgeTrashKeepsLatestNEntries`。
- 元数据/设置损坏恢复、重复 name、单份 `.bak`：`TestRenameCopyDuplicateNamesAndCorruptMeta`、`TestSettingsCorruptRenamedAndDefault`、`TestExportSameConfirmAndSingleBackup`、`TestMetaJSONShape`。
- 启动装配属实：`cmd/xrayforge/main.go:33` 启动清理回收站、`:37-52` 读取 `settings.json`、`:73-85` 探测版本。

未达成的部分：

- **原子写失败注入缺失**。`TestWriteAtomicReplacesAndLeavesNoTemp` 只覆盖成功路径；设计 §7 要求「写入过程中模拟失败，原文件内容不变，无临时文件残留」，spec CM-9 的验收标准同样要求。**这是 M5 退出条件的明确未满足项。**
- **`internal/app` 覆盖率 13.4%**，与 [../test.md](../test.md) §2「`app`：每个用例的成功路径与每种失败路径；`UserError` 三要素完整」不符。包内 0 覆盖文件：`session_views.go`（795 行）、`raw_object.go`（299 行）、`stream_access.go`（150 行）、`protocol_change.go`、`native_adapter.go`、`tui_adapters.go`、`errors.go`。跨包覆盖后 `session_views.go` 46.9%、`stream_access.go` 7.4%，仍远低于其他包。
- 无基准测试：spec N-10（解析+编码 < 50 ms）**无任何 `Benchmark`**，未验证。

### B9 · M6 TUI 核心 —— 未达成

退出条件：design/tui.md §8 界面测试通过 + test.md §7 手工清单走查完成并记录。

**(1) §8 要求的七类测试，缺 2 类、弱 1 类**

| §8 要求 | 实际 | 证据 |
|---|---|---|
| 导航 | 有 | `TestNavigationAndDraftPreservedOnEsc` |
| 草稿保留 | 有 | 同上 |
| 还原条目 | 有 | 同上（`u` 还原） |
| 离开表态 | 有 | `TestExitThreeWayChoices` |
| 校验跳转 | **弱** | `TestIssueListJumpToInbound` 只断言「打开了表单」，未断言定位到字段 |
| 缩放 golden（80×24 / 120×40 / 200×60） | **缺** | `TestResizeAndChineseLabels`（`app_test.go:138-153`）只断言输出含 `XrayForge` 与 `inbounds[0]`，不校验布局；OQ-17 决定不引入 golden，但 tui.md §8 未改 |
| 按键一致性（遍历所有屏幕断言全局绑定一致） | **缺** | `internal/tui/*_test.go` 中无任何按键绑定一致性测试 |

**(2) 手工验证清单 7 项未走查**：test.md §7.1/§7.2 自述「单色配色、中文视觉对齐与缩放**逐帧**走查仍未完成」，其余项（真实终端键盘导航、缩放过程、三选一、临时目录与残留进程、带注释示例导入导出）也没有逐项记录。M6 退出条件的第二半未满足。

**(3) 已实现但与设计条款不符的界面契约**（设计有、代码无）：

- **无面包屑**：spec T-2 要求层级路径可见。`app.go:207` 标题只有 `XrayForge <version>`，各屏幕只渲染自身标题，全仓库无路径/面包屑渲染。
- **帮助面板硬编码**：tui.md §2 要求「帮助面板从同一来源生成」，实际 `screens.go:121-136` 是一段手写文本，与 `keys.go` 无关联。
- **按键模型漂移**：`keys.go` 已有 `Ctrl+E`（导出）、`Ctrl+T`（传输）、`Ctrl+L`（policy 级别）、`,`（设置），tui.md §2 的按键表里没有这些键，也没有 ADR 记录这次扩展。
- **未知字段查看器缺失**：tui.md §4.4 要求表单底部「未支持字段：N 个 [Enter 查看]」只读列出；代码中无此实现（`internal/tui` 内无 `Extra`/未知字段查看器）。spec N-12「未知字段可见」因此未达成。
- **默认值灰字缺失**：tui.md §4.4 要求「字段下方以灰字显示 Xray 默认值（仅 `Verified=true`）」，`internal/tui` 中无任何 `Default` 使用。
- **总览未核实计数缺失**：tui.md §4.2 要求段名右侧显示 `未核实 N`，`overview.go` 无此渲染。
- **JSON 预览无搜索且不可滚动**：tui.md §4.7 要求「支持搜索」；`screens.go:101-109` 只显示前 `height-6` 行并截断，无滚动、无搜索。
- **问题面板底部提示与实现不符**：`keys.go` 的 `footerIssues` 写「`r` 重新校验」，但 `issuesScreen.Update`（`screens.go:19-38`）没有 `r` 分支——按键无效。
- **问题跳转覆盖不全**：`NavigateToIssue`（`app.go:253-278`）只处理 `inbounds` / `outbounds` / `routing` / `dns`；`log` / `policy` / `api` / `stats` / `streamSettings` 路径一律提示「无法自动定位」。spec §4.3 验收标准「每条结果都能在 TUI 中跳转到对应位置」未满足。

**(4) 覆盖率**：`internal/tui` 45.2%；跨包视角下 `tui/json_edit.go` **0%**、`tui/dialogs.go` 11.9%、`tui/balancer.go` 17.6%、`tui/segments.go` 21.8%、`tui/screens.go` 22.1%。

### B10 · M7 收尾与 P1 —— 未达成

退出条件：spec 中 P1 条目逐项核对，未做的移入后续计划并更新 spec.md。

OQ-21 的自述与代码基本一致（没有明显夸大），但「主体完成」的判断站不住：

- **P0 协议表单无法独立产出可用配置**。`protocol_form.go:75-83` 明确跳过 `ShapeArray` / `ShapeRaw` / `ShapeObject` 字段，因此 `users`、`clients`、`fallbacks` 等**完全不出现在表单里**。而 `vless` 入站的 `users`（`domain/config.go:177-184`）、`vmess` 入站的 `users`/`clients`（`domain/settings.go`，`ShapeRaw`）、`trojan` 入站的 `users`/`clients`、`socks`/`http` 的 `accounts` 都是必填或常用结构。结果是：**用户无法用界面创建一条可用的 vless/vmess/trojan/shadowsocks 入站，只能按 `e` 手写整段 settings JSON**。这直接冲击 spec CB-5/CB-6/CB-7（P0），不能记为「专用控件未做」的 P1 余项。
- **CB-19 协议向导未做**（P1，OQ-21① 已登记）。
- **V-5 字段级 `since`/`until` 版本规则未做**（P1，OQ-21④ 已登记），当前只有整体版本不一致提示。
- **回收站单份恢复未提供**（OQ-21⑥），只有 `T` 清空。
- **真实终端走查未完成**（OQ-21⑤），因此 M7 的发布前置条件不成立。

## 3. 缺口清单（按严重度）

### P0 · 阻断「可用的首版」

1. 协议表单缺 `users` / `clients` / `vnext` / `servers` 专用列表控件，P0 协议表单不能独立产出可用配置（B9/B10）。
2. M6 手工验证清单 7 项未走查，M6 退出条件未达成（B9）。
3. `design/tui.md` §8 的「按键一致性」测试缺失、「缩放 golden」被单方面取消且设计未修订（B9）。

### P1 · 退出条件明确未满足

4. 原子写失败注入测试缺失（design/storage §7、spec CM-9）（B8）。
5. 错误码正反例不全，6 个码疑似只有触发侧；`field.type_mismatch` 零测试（B6）。
6. 错误码目录漂移：`field.type_mismatch` 未登记、`structure.not_object` 未实现（B6）。
7. 界面契约缺口：面包屑、帮助面板来源、未知字段查看器、默认值灰字、总览未核实计数、预览搜索与滚动、`r` 重新校验、问题跳转覆盖 log/policy/api/stats/stream（B9）。
8. `internal/app` 覆盖率 13.4%，多个文件 0 覆盖，与 test.md §2 对 `app` 的要求不符（B8）。

### P2 · 事实与流程偏差

9. `golangci-lint` 未安装，但 roadmap/test.md 声称已配置并跑通 0 issues。
10. `bubbles/v2` 实际 `v2.0.0`，OQ-7 写 `v2.2.2`。
11. spec N-10 性能要求无基准测试。
12. `jsonx/value.go` 跨包覆盖率 9.8%。
13. B5 ~ B10 在**没有详细计划**的情况下被标记完成，违反批次文件自身「每个批次进入前编写或重写该批次计划」的规则。

## 4. 建议的文档状态修正（需业主确认后执行）

| 位置 | 现值 | 建议值 |
|---|---|---|
| `docs/plans/2026-12-07-00-batches.md` B6 | 已完成 | 部分完成（错误码正反例与目录待补） |
| 同上 B8 | 已完成 | 部分完成（原子写失败注入、app 层测试待补） |
| 同上 B9 | 已完成 | **未完成**（界面测试与手工清单未达成） |
| 同上 B10 | 已完成（主体） | **未完成**（P0 协议表单与 P1 关键项未达成） |
| `docs/roadmap.md` §2 当前状态 | M6/M7 完成叙述 | 回退 M6、M7 为「进行中」，并写明未达成项 |
| `docs/roadmap.md` §3 前置条件 | `golangci-lint` 已就位 | 改为「配置已就位，本机未安装，提交前检查暂无法执行」 |
| `docs/oq.md` OQ-7 | bubbles v2.2.2 | 改为 v2.0.0（或升级依赖后更新） |
| `docs/design/tui.md` §8 | 要求 golden | 二选一：改文档（记 ADR）或补 golden |
| `docs/design/validation.md` §3 | 无 `field.type_mismatch`、有 `structure.not_object` | 与实现对齐 |

> 说明：本文件**未修改**上述任何正式文档，等业主确认后再改。

## 5. 下一步推进方案（B11 ~ B15）

原则沿用现有约定：严格串行、每批进入前写详细计划、退出条件可验证、完成后删除计划文件。**每个批次都必须在进入前把范围、退出条件与验证命令写死**，避免再次出现「无计划即标记完成」。

### B11 · 状态纠偏与验收基线固化（无代码改动）

- 范围：按 §4 修正 roadmap / oq / design 文档与批次索引；把本文件 §2 的证据命令固化到 `docs/test.md`（覆盖率门槛、跨包覆盖率、样本 md5 比对脚本）；补一条「里程碑状态只能在退出条件逐条附证据时标记完成」的流程规则。
- 退出条件：文档与实现零已知漂移；`docs/test.md` §8 的两条一致性检查命令通过。
- 验证：文档检查命令 + 人工复核 §4 表格。
- 风险：低。**建议先做这一批**，否则后续批次的「完成」仍然无法复核。

### B12 · P0 协议表单补齐（最高优先级）

- 范围：为 `users` / `clients` / `vnext` / `servers` / `accounts` 提供**专用列表控件**（增删、上下移动、逐条字段表单、凭据字段密码回显），覆盖 vless / vmess / trojan / shadowsocks 的入站与出站，以及 socks / http 的 accounts；对应 `domain` 侧补齐 `VMess` 用户等子结构的声明表条目（当前 `VMessInboundSpec` 的 `users`/`clients` 是 `ShapeRaw`，需按 `reference/Xray-core` 核实后展开，核实项登记到 config-spec §3）。
- 不做：协议向导（留给 B15）。
- 退出条件：从空配置出发，**仅用界面**创建一条 vless 入站（含 1 个用户）+ freedom 出站，`Ctrl+V` 原生校验在真实 Xray 26.11.9 下通过；每个新增控件有界面测试；`protocol_form.go` 不再跳过 `ShapeArray` 字段。
- 验证：`go test -race ./internal/tui ./internal/domain ./internal/validation` + 伪终端走查 + 真实二进制原生校验。
- 风险：中高。声明表展开需要逐字段对照源码，凡未核实的字段必须标 `Verified=false`，不得顺手加约束。

### B13 · 界面契约补齐与测试加固

- 范围：面包屑（层级路径）、帮助面板改为从 `keys.go` 生成、未知字段只读查看器、默认值灰字、总览 `未核实 N`、JSON 预览搜索与滚动、问题面板 `r` 重新校验、`NavigateToIssue` 覆盖 log/policy/api/stats/streamSettings；补 `design/tui.md` §8 的「按键一致性」测试；把「缩放」测试从「输出含标题」升级为可断言的结构检查（列宽、截断、窄屏提示）。
- 退出条件：§8 七类测试全部存在且通过；本文件 §2-B9(3) 的九条契约缺口逐条消除或书面改为「不做 + 理由」。
- 验证：`go test -race ./internal/tui` + 覆盖率不得低于当前值。
- 风险：中。面包屑与预览滚动涉及所有屏幕的布局，建议先改 `app.go` 的头部渲染再逐屏适配。

### B14 · 校验与存储退出条件补齐

- 范围：错误码逐条补正反例（含 `field.type_mismatch`）；把 `field.type_mismatch` 登记进 validation.md §3、删除或实现 `structure.not_object`；实现或明确放弃 `reference.dangling_dns_tag`；原子写失败注入测试；`internal/app` 补服务层成功/失败路径测试（目标覆盖率 ≥ 60%）；补 spec N-10 基准测试（解析+编码 < 50 ms）；补资产/证书目录对原生校验影响的正反例。
- 退出条件：M3、M5 退出条件逐条可复核；`go test -race ./...` 与覆盖率门槛通过。
- 验证：`go test -race ./...`、`go test -bench=. ./internal/jsonx ./internal/serialization`。
- 风险：低到中。主要是工作量，单点风险小。

### B15 · 真实终端走查、P1 余项与 0.1.0

- 范围：按 `docs/test.md` §7 逐项走查并记录（单色、中文对齐、缩放逐帧、三选一、残留进程、带注释示例导入导出）；CB-19 协议向导；V-5 字段级 `since`/`until`；回收站单份恢复；`golangci-lint` 安装与首次真实跑通；发布 0.1.0 与合回 main（需业主明确授权）。
- 退出条件：M6/M7 退出条件逐条达成；test.md §7 七项全部有记录；CHANGELOG 与 roadmap 同步。
- 风险：中。协议向导是全新交互，建议在 B12/B13 完成后再做，避免与表单控件重复返工。

### 建议的执行顺序

`B11 → B12 → B13 → B14 → B15`。

理由：B11 成本极低但决定后续「完成」是否可复核；B12 是唯一影响「首版是否可用」的缺口；B13/B14 是退出条件补齐，可与 B12 的测试工作复用；B15 含发布动作，必须最后做且需业主授权。

## 6. 流程建议（防止再次出现虚假完成）

1. **退出条件编号化**：把 `design/*.md` 的测试条款逐条编号（如 `TUI-§8-6`），里程碑报告必须逐条给出测试函数名或「无」。本文件 §2 就是按这个方式核的。
2. **状态三态化**：`roadmap.md` 的「当前状态」只允许写「已完成（附证据）/ 部分完成（列出未达成项）/ 未开始」，禁止「主体完成」这类模糊表述。
3. **覆盖率门槛**：在 `docs/test.md` §6 增加提交前覆盖率下限（建议 `app`/`tui` ≥ 50%，其余 ≥ 70%），并把跨包覆盖率命令固化。
4. **环境事实定期复核**：`golangci-lint`、依赖版本、xray 版本属于「已核实的环境事实」，建议每次里程碑结束时重跑一次并更新，避免文档长期失真。
5. **计划不可省略**：批次文件已规定「进入前编写或重写该批次计划」，B5 ~ B10 违反了这条；后续批次应在开工前把 §5 的范围与退出条件展开成可执行的子任务清单。
