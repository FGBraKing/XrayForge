# 技术债务分批处理计划

> **临时实施计划。** 本文件不属于正式文档体系，任何正式文档不得引用（规则见 [../development/doc-rules.md](../development/doc-rules.md) §4）。实施完成后删除本文件，结论回写 [../debt.md](../debt.md)、[../roadmap.md](../roadmap.md)、[../../CHANGELOG.md](../../CHANGELOG.md)。

## 1. 范围与业主决策

本次处理 [../debt.md](../debt.md) §3 中全部 6 条**持有**债务（DEBT-01 ~ DEBT-06）。DEBT-07 / DEBT-08 已偿还，不在范围内。

业主 2026-12-09 拍板的四项决策：

| 债务 | 决策 | 批次 |
|---|---|---|
| DEBT-06 | **先把文档一致性检查工具化**，暂不建立 GitHub Actions；远端 CI 待推送授权后另议 | B1（工具化）+ B2（台账） |
| DEBT-01 | 偿还范围 = **保留空白行 + 复用原文件缩进宽度**；因推翻 [../design/serialization.md](../design/serialization.md) §1.4 的「2 空格缩进」约定，须先提 ADR | B4 |
| DEBT-05 | 偿还范围 = **发布前视觉验收制度化 + 关键屏轻量结构快照**；不引入完整 golden 基线体系 | B1 |
| DEBT-02 / DEBT-04 | **改写触发条件、明确不排期**（依据 OQ-21 / OQ-12 既有裁决），不做实现 | B2 |

批次执行顺序：**B1 → B2 → B3 → B4**。B1/B2 零产品行为变更，B3 改诊断码，B4 触及无损契约、成本与风险最高，排在最后。

---

## 2. 现状盘点（2026-12-09 实测，非凭登记文字）

| ID | [../debt.md](../debt.md) 登记表述 | 实测事实 | 处置 |
|---|---|---|---|
| DEBT-01 | 空白行不保留、注释写回用规范化缩进 | 值树与 scanner **完全不记录空白与缩进**：`internal/jsonx/scanner.go:323` 的 `skipLayout` 把空格/制表/CR/LF 一律丢弃；`internal/jsonx/value.go:19-25` 的 `Key` 只有注释槽位；`internal/jsonx/text.go:154-156` 的 `indent` 写死 `strings.Repeat("  ", depth)`。要保留必须穿过 `jsonx → domain → jsonx` 三层 | B4 |
| DEBT-02 | 字段级 `since`/`until` 未实现 | `internal/domain/spec.go:58-59` 的 `Since`/`Until` **字段已存在但全空**，全仓无赋值、无读取。OQ-21 结论④已裁决保持现状 | B2（仅改台账） |
| DEBT-03 | `structure.not_object` 未实现 | 发射点仅 3 处（`internal/validation/engine.go:72`/`:95`/`:120`），触发条件都是 `raw.Invalid`，且**都不知道期望形状**——形状信息在 `internal/serialization/codec.go:139-146` 被丢弃（`typeMismatch` 只产出格式化字符串） | B3 |
| DEBT-04 | 子结构未逐条人工核实 | [../design/config-spec.md](../design/config-spec.md) §3 共 15 行，其中 10 行带未展开项。OQ-12 已裁决改为按需展开 | B2（仅改台账） |
| DEBT-05 | 无 golden / 渲染快照 | `internal/tui/` 5 个测试文件 1746 行，**零快照**、零 `testdata/`；`App.View()` 返回 `tea.View` 且内容**含 ANSI 转义序列**，全仓无 ANSI 剥离层（`internal/` 与 `cmd/` 下 grep `ansi`/`\x1b` 零命中）；`.screenshots/` 目录存在但为空 | B1 |
| DEBT-06 | 检查「只有命令，未接入 CI」 | **仓库完全没有 CI**（无 `.github/`、无 Makefile/Taskfile、无任何脚本）；检查也只是 [../test.md](../test.md) §8 正文里的两条 grep 文本，**连工具都没有**。GitHub remote 存在（`https://github.com/FGBraKing/XrayForge.git`），`dev` 领先 `main` 18 个**未推送** commit | B1（工具化）+ B2（台账） |

辅助事实：

- 本机工具链齐备：`go1.27.4`、`golangci-lint 2.15.0`、`tmux 3.8`、`xray 26.11.9`（均在 `/opt/homebrew/bin/`）。这与 [../test.md](../test.md) §7.2 记录的「golangci-lint 未安装」已不符，实际执行时以当次实测为准。
- 测试规模：9 个包、30 个 `*_test.go`、203 个 `func Test*`、2 个 benchmark。
- 覆盖率门槛（[../test.md](../test.md) §9.2）**由人工核对，无脚本强制**；已登记的包为 app/domain/jsonx/serialization/storage/tui/validation/xray，**不含 `internal/arch`**——`internal/arch` 是纯测试包（只有 `arch_test.go`），把文档检查放进该包不会引入新的覆盖率门槛问题。

---

## 3. 批次计划

### B1 · 守护与制度化（DEBT-06 工具化 + DEBT-05 偿还）

**目标**：把「文档漂移」与「界面视觉退化」从纯人工抽查变成可执行的仓库内守护。零产品行为变更，不触碰无损契约与声明表结构，按 [../development/workflow.md](../development/workflow.md) §11 属「纯补齐 / 文档同步类」豁免详细计划的范围（本计划已覆盖）。

#### B1-a 文档一致性检查工具化（DEBT-06 第一步）

新增 `internal/arch/doc_test.go`（与既有 `arch_test.go` 同包；该包已是纯测试包，不在 §9.2 覆盖率表内）：

| 测试 | 内容 |
|---|---|
| `TestNoFormalDocLinksIntoPlans` | 扫描 `docs/**/*.md`（**排除 `docs/plans/`**），断言无任何 Markdown 链接指向 `docs/plans/`；跳过围栏代码块（``` ）与行内代码（`` `…` ``）内的内容 |
| `TestRelativeDocLinksResolve` | 解析每条相对链接（`](…)`），按所在文件目录解析路径、剥离 `#` 锚点，断言目标文件或目录存在；跳过 `http(s)://`、`mailto:` 等外部链接 |
| `TestDocLinkGuardCatchesViolations` | 守护自检：以内联样例（构造一条指向 `docs/plans/` 的链接与一个不存在的相对链接）验证检查器会判失败，参照 `internal/domain/source_test.go:197` `TestSourceGuardCatchesViolations` 的既有范式 |

配套改 [../test.md](../test.md) §8：把「建议接进 CI」改为「已由 `go test ./internal/arch/...` 执行」，原两条 grep 命令保留为手工复核附录。

#### B1-b 关键屏轻量结构快照 + 视觉验收制度化（DEBT-05）

1. `internal/tui/testutil_test.go` 新增 ANSI 剥离助手 `stripANSI(s string) string`，配套测试 `TestStripANSIRemovesEscapeSequences`（断言转义序列被去除、中文与空格不受影响）。
2. 在 `internal/tui/` 新增 `snapshot_test.go`，对**至少 3 个关键屏**做结构快照断言。快照定义为：剥离 ANSI → 逐行裁掉尾部空白 → 得到 `[]string`。断言内容限定为**结构性事实**，不做逐字节全量基线（避免脆弱基线）：
   - 渲染行数 ≤ `app.listLimit()`（不超可用高度）；
   - 关键标记存在/不存在（配置库首屏的空态提示、总览的面包屑、帮助面板的滚动提示）；
   - 关键行的规范化文本相等（限于标题与 footer 行）。
   建议覆盖屏：`TestConfigListScreenSnapshot`、`TestOverviewScreenSnapshot`、`TestHelpPanelSnapshot`。
3. [../test.md](../test.md) §6.1 发版检查单新增一步「发布前视觉验收」，并在 §7 新增**走查记录模板**小节（沿用 §7.3 / §7.6 的表格格式：项 / 结果 / 证据），把 [../debt.md](../debt.md) DEBT-05 的第二个触发条件「把发布前视觉验收制度化」落为可执行步骤。

#### B1 退出条件

- **B1-1** `go test ./internal/arch/ -run 'TestNoFormalDocLinksIntoPlans|TestRelativeDocLinksResolve|TestDocLinkGuardCatchesViolations' -v` 通过，三项测试各至少一条断言。
- **B1-2** `go test ./internal/tui/ -run 'TestStripANSI|TestConfigListScreenSnapshot|TestOverviewScreenSnapshot|TestHelpPanelSnapshot' -v` 通过。
- **B1-3** `go test ./internal/arch/... ./internal/tui/...` 全绿；既有 64 个 TUI 测试无一回归（`internal/tui` 现有 `func Test*` 计数 64，B1 后不得减少）。
- **B1-4** 手工复核 [../test.md](../test.md) §8 的两条 grep 命令仍无输出（作为工具化后的交叉验证）。
- **B1-5** [../test.md](../test.md) §6.1 含新增的「发布前视觉验收」步骤，§7 含走查记录模板；[../debt.md](../debt.md) DEBT-05 的两个触发条件均已被覆盖。
- **B1-6** 全量门禁通过（命令见 §5）。

---

### B2 · 台账对齐（DEBT-02、DEBT-04 触发条件改写；DEBT-06 状态更新）

**目标**：把三条债务的触发条件写成**可判定的具体事件**，去掉「以后优化」式表述，使 [../debt.md](../debt.md) §1 的登记口径成立。纯文档改动。

| 债务 | 改写内容 |
|---|---|
| DEBT-02 | 触发条件改为「**引入第二个对齐版本**（`AlignedVersion` 不再是唯一对齐目标）时启动字段级 `since`/`until` 规则」。类型、状态不变；在「影响」中补一句现状事实：`FieldSpec.Since/Until` 已预留但全空，零赋值零读取 |
| DEBT-04 | 触发条件明确为「**表单或校验需要某子结构时**按需展开，展开前在 [../design/config-spec.md](../design/config-spec.md) §3 登记，展开完成单独记账」；补注「不作为独立批次，每次展开由对应功能需求驱动」（依据 OQ-12） |
| DEBT-06 | 状态改「**偿还中**」；触发条件改为「文档一致性检查已工具化并随 `go test ./internal/arch/...` 执行；**接入远端 CI 待业主授权推送后另议**」；证据列 B1-1 的测试函数名 |

同步核对：DEBT-01 / DEBT-03 / DEBT-05 的条目在 B1/B3/B4 完成后再改状态（见 §6）。

#### B2 退出条件

- **B2-1** [../debt.md](../debt.md) §3 中 DEBT-02、DEBT-04、DEBT-06 三条的新增触发条件均含**可判定事件**，无「以后优化」「视情况」式表述。
- **B2-2** [../oq.md](../oq.md) OQ-21 结论④与 OQ-12 结论、[../version-compatibility.md](../version-compatibility.md) §4、[../design/config-spec.md](../design/config-spec.md) §3 与新触发条件**无矛盾表述**；必要时在 OQ 条目上补「本条已并入 DEBT-n 台账」的指引（引用 ID，不复制论证）。
- **B2-3** [../design/validation.md](../design/validation.md) §3 的例外表在 B3 完成前仍如实列出 `structure.not_object` 为「未实现」，不提前改动。
- **B2-4** `go test ./internal/arch/... ./internal/validation/...` 通过（确保文档守护与错误码目录守护未被文档改动破坏）。
- **B2-5** 纯文档改动未触及任何 `.go` 文件，故不跑全量测试——理由：本批次只改 Markdown，被改动的语义全部由 B2-1/B2-2 的人工核对项覆盖，且文档漂移由 B1-1 的守护测试在后续任何一次 `go test ./...` 中兜底。

---

### B3 · 诊断精度（DEBT-03：`structure.not_object`）

**目标**：区分「期望对象、实际不是对象」与「期望类型不符」，让结构错误定位更精确。跨 `domain` / `serialization` / `validation` 三层 + 文档目录 + 守护测试，属 [../development/workflow.md](../development/workflow.md) §11 的「跨模块改动」，本小节即为该批次的详细计划。

#### 设计与实现要点

1. **期望形状的单一事实来源取 `FieldSpec.Shape`**（[../adr/0006-field-spec-single-source.md](../adr/0006-field-spec-single-source.md)），而不是解码期的 Go 反射类型。当前两者一致但无守护，改动时需在解码侧把反射类型**映射**到 `domain.Shape`（`Pointer→object`、`Slice→array`、标量→`scalar`），使声明表仍是唯一出处。
2. `internal/serialization/codec.go`：新增结构化错误类型 `typeError{ Want domain.Shape; Got domain.Shape }`（实现 `error`），`decodeField` / `decodeSettings` / `decodeStructSlice` 改为返回它；`decodeObject` 用 `errors.As` 捕获后写入 `RawField`，替代当前只保留 `Invalid=true`、丢弃形状信息的做法（`codec.go:139-146`）。既有 `typeMismatch` 格式化字符串保留用于其它调用点的错误文本。
3. `internal/domain/rawfield.go`：`RawField` 增加 `WantShape` / `GotShape`（类型 `domain.Shape`）。
4. `internal/validation/engine.go`：3 处发射点（`:72`、`:95`、`:120`）按形状分流——
   - `Want == object` 且 `Got != object` → `structure.not_object`；
   - 其余全部维持 `structure.type_mismatch`（含 `Want == array` 实际是对象、`Want == scalar` 实际是对象等）。
5. **守护测试联动**（必须同批完成，否则门禁红）：`internal/validation/coverage_test.go` 的 `implementedCodes` 用 AST 扫描**非测试** `.go` 文件的字面量；一旦源码里出现 `"structure.not_object"` 字面量即被判定为「已实现」，随即要求在 `codeExamples`（`coverage_test.go:21-44`）登记正反例测试函数，并在 [../design/validation.md](../design/validation.md) §3 的反引号码列表中出现。故本批次**必须**同时更新 `codeExamples` 与 §3 目录，不能只改校验逻辑。

#### B3 退出条件

- **B3-1** `internal/domain/rawfield.go` 出现 `WantShape` / `GotShape`；`internal/serialization/codec.go` 出现 `typeError` 且 `decodeObject` 用 `errors.As` 捕获——形状信息不再以格式化字符串形式丢失。
- **B3-2** 新增 `TestStructuralNotObjectHasBothExamples`：正例——期望对象的位置收到标量 → 报 `structure.not_object`；反例——期望数组的位置收到对象 → 报 `structure.type_mismatch` 且**不**报 `structure.not_object`。
- **B3-3** `TestStructuralTypeMismatchHasBothExamples`（`internal/validation/engine_test.go:166-174`）仍通过，分流未回归。
- **B3-4** `internal/validation/coverage_test.go` 的 `codeExamples` 已登记 `structure.not_object`；`go test ./internal/validation/ -run 'TestErrorCodeExamplesCovered|TestErrorCodeCatalogMatchesImplementation' -v` 通过。
- **B3-5** [../design/validation.md](../design/validation.md) §3 把 `structure.not_object` 从「未实现」改为已实现；§3 例外表只剩 `version.unsupported_field` 一行，且该行仍写明首版不触发。
- **B3-6** `go test ./internal/validation/... ./internal/serialization/... ./internal/domain/...` 全绿。
- **B3-7** 全量门禁通过（§5）。
- **B3-8** [../debt.md](../debt.md) DEBT-03 状态改「已偿还」，附 B3-2/B3-4 的测试函数名作为证据。

---

### B4 · 无损输出（DEBT-01：空白行 + 原缩进宽度）

**目标**：消除导出 `diff` 噪声。**前置条件：ADR 未获批不得动代码**（见 [../development/workflow.md](../development/workflow.md) §9）。

#### B4-0 前置：提 ADR-0009

必须提 ADR，因为本批次推翻两项已批准设计：

- [../design/serialization.md](../design/serialization.md) §1.4「写出可预测：2 空格缩进」→ 改为「复用源文件缩进宽度，无源文件时默认 2 空格」；
- [../design/serialization.md](../design/serialization.md) §6 等价性定义中「空行不保证」→ 纳入无损范围；
- [../adr/0005-jsonc-ordered-value-tree.md](../adr/0005-jsonc-ordered-value-tree.md) §后果中「空白行与缩进不保证保留」条款需注明修订原因与新口径（按 §3 规则，决策修订不静默改写历史，原 ADR 加修订说明并新建 ADR-0009）。

ADR-0009 需写明：背景 / 决策 / 备选方案（含「只保留空白行」「引入完整 golden」等被否方案与原因）/ 后果 / 状态与日期。

#### B4-1 数据模型

| 层 | 变更 |
|---|---|
| `internal/jsonx/value.go` | `Key` 增 `BlankBefore`（键前、**前导注释之前**的空行数）与 `BlankAfter`（键前、**前导注释之后**的空行数）；`Array` 增与元素一一对应的空行计数（与现有 `Before`/`After` 同构）；`Object` 增 `IndentWidth`（**仅根对象有效**，承载源文件缩进宽度）；`Clone` 同步复制新字段 |
| `internal/jsonx/scanner.go` | `skipLayout` 改为逐行消费：跳过水平空白后紧跟 `\n` 即判定该行为空行并计数；注释会打断空行序列，因此需分别累计「注释前空行」与「注释后空行」 |
| `internal/domain/rawfield.go` | `RawField` 增 `BlankBefore`/`BlankAfter`（未知键路径）；`KeyMeta` 增 `BlankBefore`/`BlankAfter`（已知键路径）；`Base` 增 `ItemBlankBefore`/`ItemBlankAfter`（数组元素路径，挂在元素自身，避免下标变动后错位，与现有 `ItemBefore`/`ItemAfter` 同思路）与 `IndentWidth`（文件级，根 `Base` 承载） |
| `internal/serialization/codec.go` | `decodeObject` 把键/元素的空行写入 `KeyMeta` / `RawField` / 元素 `Base`；把 `Object.IndentWidth` 写入 `base.IndentWidth`；`encodeStruct` / `encodeKnownField` 写回时对称还原 |

**空行归属规则（写入 ADR-0009 与 [../design/serialization.md](../design/serialization.md) §6）**：空行归属于**它后面最近的条目**；条目含前导注释时，注释前的空行写在注释之前，注释后的空行写在注释之后。这样「分组空行」与「注释后空行」两类常见写法都能原位还原。

#### B4-2 写出器

`internal/jsonx/text.go`：`indent()` 由写死 `strings.Repeat("  ", depth)` 改为按 `IndentWidth` 重复；根对象的 `IndentWidth` 沿递归传递；`writeObject` / `writeArray` 在写每个条目前按 `BlankBefore` / `BlankAfter` 输出对应数量的空行。

#### B4-3 等价性定义与 `Equal`

- `jsonx.Equal` 的比较范围分两步走：**B4 实施期间先不把空行纳入 `Equal`**，避免既有往返/不变式测试（`internal/serialization/invariants_test.go`、`internal/jsonx/scanner_test.go`）因 domain 层尚未携带空行而集体变红；在 B4 全量通过后，**单独一条子步骤**把空行纳入 `Equal` 并补守护测试。`IndentWidth` 属输出格式属性，**始终不纳入** `Equal`。
- [../design/domain-model.md](../design/domain-model.md) §10 的六条不变式需**逐条复核**，在完成报告里给出每条的测试函数名。

#### B4-4 影响面复核

`jsonx.Stringify` 有 12 处业务调用点（`internal/app/session_views.go` 6 处、`internal/app/raw_object.go` 4 处、`internal/app/stream_access.go` 2 处、`internal/app/legacy_migrate.go` 1 处、`internal/domain/config.go` 1 处、`internal/domain/types.go` 1 处），其中大部分是**单条目预览**。缩进宽度变化会让预览更贴近源文件（低风险，属预期改进）。真正的文件导出路径是 `Session.JSON()`（`internal/app/session.go:139-146`）→ `serialization.Encode` → `jsonx.Stringify` → `storage.ExportFile`，B4 的改动必须在这条链路上生效。

#### B4 退出条件

- **B4-0** ADR-0009 已写入 [../adr/](../adr/) 且状态为「已接受」；[../adr/0005-jsonc-ordered-value-tree.md](../adr/0005-jsonc-ordered-value-tree.md) 附修订说明；[../design/serialization.md](../design/serialization.md) §1.4 与 §6 已同步新口径。**未满足本条不得进入 B4-1**。
- **B4-1** 新增往返测试：含空行（含注释前后两类）的样例，解析→编码后**逐字节**与原文一致；含 4 空格缩进的样例，往返后缩进宽度仍为 4。
- **B4-2** 98 个官方样本（[../test.md](../test.md) §9.3 清单）全量往返仍通过，值树等价不变式不回归。
- **B4-3** `internal/serialization` 六条不变式逐条给出测试函数名（见 [../design/domain-model.md](../design/domain-model.md) §10）。
- **B4-4** `jsonx.Equal` 纳入空行比较后，新增守护测试确认「丢失空行会被 `Equal` 判失败」。
- **B4-5** 真实终端验收：用 tmux 120×40 启动 `go build` 产物，导入一份 4 空格 + 含空行的样例 → 导出 → `diff` 输出**只剩内容变化**，无缩进与空行噪声；记录写入 [../test.md](../test.md) §7 新小节。
- **B4-6** `go test -cover ./...` 各包覆盖率仍达 [../test.md](../test.md) §9.2 分档下限。
- **B4-7** 全量门禁通过（§5）。
- **B4-8** [../debt.md](../debt.md) DEBT-01 状态改「已偿还」，附 B4-1/B4-5 的证据。

---

## 4. 不排期项

### DEBT-02（字段级 `since`/`until`）

OQ-21 结论④已由业主裁决「保持现状、不实现」。本计划不安排实现工作，只把触发条件改写为可判定事件：「引入第二个对齐版本时启动」。届时的前提条件已由 `FieldSpec.Since/Until` 预留字段满足，实现成本主要在**版本序比较**（当前 `internal/validation/engine.go:27` 只有字符串相等比较，无 semver 比较工具）与把 `DetectedVersion` 透传进 `fieldRules`（当前 `internal/validation/fields.go:14` 的 `fieldRules` 不接收 `Options`）。

### DEBT-04（子结构未逐条人工核实）

OQ-12 已裁决改为按需展开。展开清单的唯一出处是 [../design/config-spec.md](../design/config-spec.md) §3，本计划不在此处复制。规则：每次因功能需求需要某子结构时，先在 §3 登记 → 对照 `reference/Xray-core` 源码核实 → 落入声明表 → 补出处守护；单次展开单独记账，不作为本计划的批次。

---

## 5. 执行顺序与门禁

顺序：**B1 → B2 → B3 → B4**。B3 与 B4 可独立开发，但按 [../development/workflow.md](../development/workflow.md) §2「一次一个目标」不并行推进。

每个批次结束时执行全量门禁（[../test.md](../test.md) §9.1）：

```bash
go build ./...
go vet ./...
gofmt -l internal cmd                 # 必须无输出
golangci-lint fmt --diff              # 必须无差异
golangci-lint run                     # 以当次实测输出为准
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
```

提交约定：`dev` 分支、Conventional Commits、一个批次一个 commit、**不自动 push**（`dev` 当前领先 `main` 18 个未推送 commit，推送须业主明确授权）。

---

## 6. 批次完成后的文档回写清单

| 批次 | 需回写的正式文档 |
|---|---|
| B1 | [../test.md](../test.md) §6.1 / §7 / §8；[../debt.md](../debt.md) DEBT-05（状态与证据）、DEBT-06（状态改为偿还中） |
| B2 | [../debt.md](../debt.md) DEBT-02 / DEBT-04 触发条件；必要时 [../oq.md](../oq.md) 与 [../version-compatibility.md](../version-compatibility.md) §4 的一致性指引 |
| B3 | [../design/validation.md](../design/validation.md) §3 错误码目录与例外表；[../debt.md](../debt.md) DEBT-03；[../../CHANGELOG.md](../../CHANGELOG.md)（新增错误码属用户可见变化） |
| B4 | ADR-0009 新 ADR、[../adr/0005-jsonc-ordered-value-tree.md](../adr/0005-jsonc-ordered-value-tree.md) 修订说明、[../design/serialization.md](../design/serialization.md) §1/§6、[../design/domain-model.md](../design/domain-model.md) §10 不变式说明、[../test.md](../test.md) §7 走查记录、[../debt.md](../debt.md) DEBT-01、[../../CHANGELOG.md](../../CHANGELOG.md)（导出格式变化属用户可见变化） |
| 全部 | [../roadmap.md](../roadmap.md) §2「当前状态」追加本次批次行；全部批次完成后**删除本文件** |

> 提示：[../reviews/README.md](../reviews/README.md) §4 规定评审目录不得引用本目录下的临时计划；本计划实施完成后如需保留结论，应移入正式文档或 ADR，不得留在 `docs/plans/`。
