# 当前问题处置评审（2026-12-09）

> 评审对象：[oq.md](../oq.md) §2 的 3 条开放问题与 [debt.md](../debt.md) §3 的 7 条持有债务。
> 评审方式：只读核查代码与文档，未修改产品代码。
> 本文只写问题判定、处置决策与关闭口径；可执行步骤在临时计划目录，不在本文展开（按 [README.md](./README.md) 规则 4、5）。

## 1. 结论

- 当前需要处理 4 项：OQ-30、OQ-31、OQ-29、DEBT-07；其余 6 条债务按既有触发条件持有，不在本批扩张。
- 分为 3 个工作包：A（OQ-30 + OQ-31）、B（OQ-29）、C（DEBT-07）。
- 执行顺序：C → A → B。C 是只读验收，先给基线；A 是低风险用户可见修复；B 会改变校验输出与官方样本守护，放最后单独同步文档。
- 不新增功能，不改无损契约、声明表结构或存储格式。
- 完成标准：每条 OQ 带日期与测试函数名/命令输出关闭；DEBT-07 以验收报告偿还；用户可见变化进 CHANGELOG；状态只写 [roadmap.md](../roadmap.md) §2。

## 2. 问题总账

| 编号 | 类型 | 现状与证据 | 处置 | 关闭 / 偿还条件 |
|---|---|---|---|---|
| OQ-30 | TUI 缺陷 | 首屏在 `SetConfigService` 注入前构建，注入后未 reload；回收站恢复后只 reload 上层 `trashScreen`，下层配置列表未刷新。证据：`internal/tui/app.go:157-165`、`internal/tui/list.go:31-40`、`internal/tui/dialogs.go:185-194` | 工作包 A | 两个新回归测试通过；120×40 真实终端复验；OQ 关闭 |
| OQ-31 | TUI 缺陷 | `helpScreen.View` 直接返回全文，`App.View` 不裁剪正文；120×40 下后段按键被截断且不可滚动。证据：`internal/tui/screens.go:201-211`、`internal/tui/app.go:291-311` | 工作包 A | 高度裁剪与滚动测试通过；120×40 可滚到 `t/T/w`；OQ 关闭 |
| OQ-29 | 引用图事实边界 | 当前引用图无条件登记 `"api"` 兼容名，并解析本快照已移除的 `reverse.bridges/portals` 标签。证据：`internal/domain/refs.go:109-136`、[reference.md](../reference.md) §3.6 | 工作包 B | 未核实兼容条目移除；样本守护更新；4 处文档同步；OQ 关闭 |
| DEBT-07 | 验收缺口 | 旧形态出站迁移（CB-22）只有实现与自测，缺独立复核。证据：[reviews/2026-12-08-m0-m7-acceptance.md](./2026-12-08-m0-m7-acceptance.md) §8 | 工作包 C | 独立验收评审报告写入 `docs/reviews/`；DEBT-07 标已偿还 |
| DEBT-01 | 无损性限制 | 空白行不保证、注释写回规范化缩进。触发条件：导出 `diff` 噪声影响审阅或重写写回器 | 持有 | 触发时偿还 |
| DEBT-02 | 功能缺失 | 字段级 `since/until` 未实现。触发条件：多版本对齐或字段级兼容需求 | 持有 | 触发时偿还 |
| DEBT-03 | 诊断精度 | `structure.not_object` 由 `structure.type_mismatch` 覆盖。触发条件：需要更精确结构错误定位 | 持有 | 触发时偿还 |
| DEBT-04 | 规范缺口 | 剩余子结构未逐条人工核实。触发条件：表单或校验涉及该子结构 | 持有 | 按需展开 |
| DEBT-05 | 测试缺口 | 无 golden/渲染快照，伪终端不覆盖真实字体与彩色对比度 | 持有 | 引入截图测试或发布前视觉验收 |
| DEBT-06 | 工程缺口 | 文档一致性检查未接入 CI | 持有 | 建立 CI 时纳入 |

> 6 条持有债务不是「未处理」，而是已明确触发条件、当前不投入的取舍；本批不把它们混进缺陷修复，避免范围失控。触发与偿还规则见 [debt.md](../debt.md) §1、§5。

## 3. 工作包

### 3.1 工作包 A：OQ-30 / OQ-31 TUI 缺陷修复

**根因**

1. `NewEmptyApp` 先创建 `configListScreen` 并调用 `reload()`，此时 `configs` 为空，界面留下「配置库未连接」；随后 `SetConfigService` 只赋值，不重新加载。
2. 恢复确认框关闭后只对栈顶屏幕做一次 `reload()`；从回收站恢复时栈顶是 `trashScreen`，下层的 `configListScreen` 不会刷新。
3. `helpScreen` 没有滚动状态，`View` 返回全文；`App.View` 只补空行、不裁剪，正文超过终端高度时底部提示被推出屏幕。

**修复策略**

- 注入配置服务后，对栈内所有 `configListScreen` 执行一次 `reload()`；不改变服务接口。
- 确认框动作成功后，对栈内所有可 `reload()` 的屏幕统一刷新，覆盖「列表删除」与「回收站恢复」两条路径，不只为栈顶刷新。
- 帮助面板增加滚动偏移，按 `app.listLimit()` 裁剪可见行；`j`/`k`/`PgUp`/`PgDn` 滚动并在缩放后夹紧偏移，底部提示改为「j/k 滚动  Esc 返回」。

**验收**

- 新增测试：注入后首屏列出已有配置；回收站恢复后返回列表可见恢复项；120×40 帮助可滚到回收站与向导按键，且渲染行数不超过可用高度。
- 既有 `TestHelpPanelMatchesKeys`、`TestTrashScreenListsAndRestores` 等保持通过。
- 120×40 真实终端复验结果写入 [test.md](../test.md) 新增的修复复验小节。
- OQ-30、OQ-31 以测试函数名与日期关闭。

**风险**

- 统一刷新会多调用一次 `ListSummaries`；只在注入与确认动作后发生，频率可忽略。
- 帮助滚动偏移必须在窗口缩放时夹紧，避免越界空屏。

### 3.2 工作包 B：OQ-29 引用图严格对齐

**事实依据**

- 本快照没有名为 `"api"` 的内置 handler；`api.tag` 必填并注册为 outbound handler（[reference.md](../reference.md) §3.6）。
- 本快照没有 `reverse.bridges/portals` 字段；`reverse` 段非 `null` 会报「已移除」（[reference.md](../reference.md) §3.6、[design/validation.md](../design/validation.md) §3）。
- 官方样本 `reference/Xray-examples/VLESS-gRPC-REALITY/config_client.jsonc:104-107` 在 `inboundTag` 与 `outboundTag` 中都引用 `"api"`，但未声明 `api` 段。

**决策**

- 移除未核实的兼容条目：`TagAPILegacyCompat`，以及 `TagReverseBridge` / `TagReversePortal` 的来源登记与 `reverse.bridges/portals` 扫描。
- 保留 `TagAPI`（`api.tag` 是源码事实）、`TagInbound`、`TagOutbound`、`TagDNS`、`TagDNSServer`。
- 本批**不**把 VLESS `account.reverse.tag` 纳入引用图：当前没有 Reverse 编辑入口，纳入需要额外的 settings 解析；将来需要时另立 OQ，不在本次夹带。

**影响**

- 上述官方样本将新增 2 条 error 级引用问题（`reference.unknown_inbound_tag`、`reference.unknown_outbound_tag`），登记为已知样本缺陷；样本守护从「95/96 零 error、1 例外」改为「94/96 零 error、2 例外」。
- 依赖隐式 `"api"` 或 legacy reverse 标签的配置会开始显示未知引用。这是严格对齐源码后的预期行为，属于用户可见变化，必须进 CHANGELOG。

**文档同步（单一登记）**

- [reference.md](../reference.md) §3.6：兼容边界改为「严格对齐，不再放行 `"api"`；legacy reverse 仅作为已移除段处理」。
- [design/validation.md](../design/validation.md) §4.4：删除 `TagAPILegacyCompat` 与 reverse 兼容行，更新命名空间说明。
- [roadmap.md](../roadmap.md) M8 退出条件与状态证据：样本计数改为 94/96 + 2 例外；补记 2026-12-09 严格对齐。
- [oq.md](../oq.md)：给 OQ-19 历史结论加一行修订注记；关闭 OQ-29 并写结论与日期。
- [CHANGELOG.md](../../CHANGELOG.md)：在「未发布」记录校验行为变化与受影响的官方样本。

**验收**

- 新增/改写测试：`api` 不再被当作内置名，参考样本同时报 inbound/outbound 未知引用；标签索引不再登记 `api` 兼容名与 legacy reverse 标签。
- 官方样本守护测试输出 96 个可解析样本、94 个零 error、2 个显式例外。
- `go test -race ./...` 全绿；`domain`、`validation` 覆盖率不低于既有门槛。
- OQ-29 以测试函数名、样本计数与日期关闭。

**风险**

- 这是校验结果的行为变化，可能让旧配置出现新的 error。缓解：CHANGELOG 明示、样本例外写明原因、错误码语义不变。
- 若扫描发现不止一个官方样本引用未声明的 `"api"`，先登记清单并暂停关闭 OQ-29，不静默扩大例外。

### 3.3 工作包 C：DEBT-07 旧形态迁移独立验收

**方法**

- 按 [ADR-0008](../adr/0008-legacy-outbound-migration.md)、[spec.md](../spec.md) §4.2（CB-22）与既有独立验收计划执行只读核查，不修改产品代码。
- 覆盖：ADR-0008 的源码事实、五种协议的映射集合、五条安全边界与幂等性、四条交互断言、真实 Xray 26.11.9 原生校验、ADR「后果」列出的 7 处文档同步。

**交付**

- 在 `docs/reviews/` 写入 `2026-12-09-legacy-migration-acceptance.md`，只写证据与结论；发现的缺陷按评审规则登记 OQ，不在此修复。

**验收**

- 报告逐条覆盖 ADR 事实、映射、安全边界、交互、真实二进制与文档同步。
- 缺陷有 OQ 编号；测试缺口与实现缺陷分开记录。
- DEBT-07 在 [debt.md](../debt.md) 标「已偿还」并链接报告；新缺陷另行排期，不阻塞偿还本身。

**风险**

- 可能发现新的迁移缺陷。处理原则：先登记，不夹带修复；若属 P0/P1，暂停 A/B 并另行决策。

## 4. 顺序与依赖

1. **C（只读验收）**：先固定迁移功能的基线结论，避免后续代码改动影响判断。
2. **A（TUI 缺陷）**：与 C 无代码依赖，但放在 B 前，先恢复主流程可用性。
3. **B（引用图严格对齐）**：行为与文档面最大，最后做，单独复跑全量门禁。
4. **收尾**：OQ 关闭、债务偿还、CHANGELOG、roadmap 状态、临时计划删除。

阶段之间不并行；每个阶段完成并复跑门禁后再进入下一阶段。

## 5. 关闭口径

- OQ 关闭必须写日期、结论与证据（测试函数名或命令输出），并同步引用它的文档。
- DEBT-07 只在报告存在且链接可复核时标「已偿还」；报告发现的新缺陷不改变偿还判定。
- 用户可见变化只登记在 CHANGELOG；里程碑/批次状态只登记在 roadmap §2；问题本身只登记在 oq.md；债务只登记在 debt.md。
- 任何「已修复」都必须能在测试或真实终端记录中找到对应证据；没有证据的写「无」并保持开放。

## 6. 不做

- 不新增 Reverse 表单、不改 VLESS reverse 建模，不把 `account.reverse.tag` 纳入本批引用图。
- 不做字段级全量人工核实、不引入 golden/截图测试、不建 CI。
- 不改无损契约、声明表结构、存储格式与旧形态迁移实现。
- 不把 6 条持有债务塞进本批；它们的触发条件已经明确，触发时另立计划。

## 7. 结论

10 项问题全部有归属：4 项进入 3 个工作包，6 项按触发条件持有。范围、顺序、关闭口径与风险都已明确，可以进入实施。
