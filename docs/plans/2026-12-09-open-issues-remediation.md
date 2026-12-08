# 当前问题处置实施计划（2026-12-09）

> 临时计划，不纳入文档体系；实施完成后删除本文件。
> 方案与结论见 [reviews/2026-12-09-open-issues-disposition-review.md](../reviews/2026-12-09-open-issues-disposition-review.md)。
> 覆盖：OQ-30、OQ-31、OQ-29、DEBT-07。

## 目标

按「只读验收 → 低风险缺陷修复 → 引用图严格对齐」的顺序完成 4 项，逐条关闭或偿还，所有结论都有可复核证据。

## 范围

- 代码：`internal/tui/app.go`、`list.go`、`dialogs.go`、`screens.go`、`keys.go` 及相关测试；`internal/domain/refs.go`、`refs_test.go`；`internal/validation/refs_test.go`。
- 文档：`docs/oq.md`、`docs/debt.md`、`docs/test.md`、`docs/reference.md` §3.6、`docs/design/validation.md` §4.4、`docs/roadmap.md` §2 与 M8、`CHANGELOG.md`。
- 验收产物：`docs/reviews/2026-12-09-legacy-migration-acceptance.md`；本计划完成后删除。

## 前置约束

- 一次只推进一个阶段；上一阶段门禁复跑通过后再进入下一阶段。
- 发现新缺陷先登记 `oq.md`，不夹带修复；若为 P0/P1，暂停后续阶段并单独决策。
- 不改无损契约、声明表结构、存储格式与旧形态迁移实现。

## 阶段 0 · 基线

1. 记录 `git status --short` 与 `git rev-parse --short HEAD`。
2. 跑基线门禁：

```bash
go build ./...
go vet ./...
gofmt -l internal cmd
golangci-lint run
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
```

**出口条件**

- [ ] E0.1 工作区改动均为本批预期文件，无未知残留。
- [ ] E0.2 上述门禁全绿；记录 commit 与真实输出，`gofmt -l` 无输出。

## 阶段 1 · DEBT-07 旧形态迁移独立验收（只读）

1. 按 [2026-12-08-11-legacy-migration-acceptance.md](./2026-12-08-11-legacy-migration-acceptance.md) 的步骤 1 ~ 7 执行；不修改产品代码。
2. 对 ADR-0008 的 4 条源码事实逐条打开 `reference/Xray-core` 核对行号与结论。
3. 对 `vmess`、`vless`、`shadowsocks`、`trojan`、`socks` 五种协议核对迁移映射集合与上游 `json` tag 一一对应。
4. 核对 5 条安全边界与幂等性现状；核对 4 条交互断言，缺的记为测试缺口。
5. 跑迁移真实二进制回归，并手工构造旧形态 → 迁移 → `Ctrl+V` 原生校验：

```bash
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/app ./internal/xray -run "Migrat|Legacy"
```

6. 核对 ADR-0008「后果」列出的 7 处文档同步，按单一登记判断有无漂移。
7. 在 `docs/reviews/` 写 `2026-12-09-legacy-migration-acceptance.md`；发现的缺陷登记 OQ，不在本阶段修复。

**出口条件**

- [ ] E1.1 ADR-0008 的 4 条源码事实逐条核对完毕，行号与结论一致或已记为缺陷。
- [ ] E1.2 五种协议的映射字段集合与上游 `json` tag 一一对应。
- [ ] E1.3 5 条安全边界全部有结论，幂等性现状已记录。
- [ ] E1.4 4 条交互断言逐条确认，缺失项记为测试缺口。
- [ ] E1.5 迁移产物通过真实 Xray 26.11.9 原生校验。
- [ ] E1.6 7 处文档同步逐处确认，无漂移或漂移已登记。
- [ ] E1.7 独立验收报告已写入 `docs/reviews/`，缺陷已登记 OQ。
- [ ] E1.8 `docs/debt.md` 的 DEBT-07 标「已偿还」，写偿还日期并链接报告。

## 阶段 2 · OQ-30 / OQ-31 TUI 缺陷修复

1. `SetConfigService` 注入后刷新栈内所有 `configListScreen`，保证首屏列出已有配置。
2. 确认框动作成功后，刷新栈内所有可 `reload()` 的屏幕，覆盖回收站恢复后下层列表不刷新的问题。
3. `helpScreen` 增加滚动偏移，按 `app.listLimit()` 裁剪可见行；支持 `j`/`k`/`PgUp`/`PgDn`，缩放后夹紧偏移，更新底部提示。
4. 增加回归测试：
   - 注入配置服务后首屏显示已有条目。
   - 回收站恢复后返回列表可见恢复项。
   - 120×40 帮助面板可滚到 `t/T/w`，渲染行数不超过可用高度。
5. 120×40 真实终端走查帮助滚动与列表刷新，结果写入 `docs/test.md` 新增的修复复验小节。

**出口条件**

- [ ] E2.1 注入后首屏回归测试通过（测试函数名待实现后填入）。
- [ ] E2.2 回收站恢复后列表刷新回归测试通过。
- [ ] E2.3 帮助面板高度裁剪与滚动测试通过；120×40 可滚到 `t/T/w`。
- [ ] E2.4 既有 `TestHelpPanelMatchesKeys`、`TestTrashScreenListsAndRestores` 等保持通过。
- [ ] E2.5 `go test ./internal/tui` 与 `go test -race ./...` 通过。
- [ ] E2.6 `oq.md` 关闭 OQ-30 / OQ-31（附测试名与日期）；`test.md` 复验记录已写；`CHANGELOG.md` 记录用户可见修复。

## 阶段 3 · OQ-29 引用图严格对齐

1. 删除 `internal/domain/refs.go` 的 `TagAPILegacyCompat`、`TagReverseBridge`、`TagReversePortal` 与 `reverse.bridges/portals` 扫描；同步 `DeclaredOut` / `OutboundLike` 的命名空间判断。
2. 改写测试：
   - `api` 不再被当作内置名；未声明 `api` 段时，`inboundTag` 与 `outboundTag` 都报未知引用。
   - 标签索引不再登记 `"api"` 兼容名与 legacy reverse 标签。
3. 更新官方样本守护：先跑测试枚举全部新增 error 级 `reference.*` 样本；预期为 `VLESS-gRPC-REALITY/config_client.jsonc`（2 条），与既有 `ReverseProxy__Shadowsocks-2022__client.jsonc` 一起构成 2 个显式例外，零 error 样本数为 94/96。若出现更多样本，暂停并登记清单后再决定。
4. 同步文档：
   - `docs/reference.md` §3.6 兼容边界。
   - `docs/design/validation.md` §4.4 的 `TagSource` 表与命名空间说明。
   - `docs/roadmap.md` M8 退出条件与状态证据：95/96 + 1 例外 → 94/96 + 2 例外，并补记 2026-12-09 严格对齐。
   - `docs/oq.md`：给 OQ-19 历史结论加修订注记；关闭 OQ-29。
   - `CHANGELOG.md`：记录校验行为变化与受影响的官方样本。

**出口条件**

- [ ] E3.1 未核实兼容条目与 reverse 扫描已删除，命名空间判断已同步。
- [ ] E3.2 `api` 未知引用测试与标签索引测试通过。
- [ ] E3.3 官方样本守护输出 96 个可解析样本、94 个零 error、2 个显式例外；例外原因写在测试注释里。
- [ ] E3.4 `go test -race ./...` 全绿，`domain` / `validation` 覆盖率不低于既有门槛。
- [ ] E3.5 5 处文档同步完成，OQ-19 修订注记已加。
- [ ] E3.6 `CHANGELOG.md` 已记录用户可见行为变化。
- [ ] E3.7 `oq.md` 关闭 OQ-29（附测试名、样本计数与日期）。

## 阶段 4 · 收尾

1. `docs/roadmap.md` §2 的维护批次状态改为「已完成」，逐条附证据（测试名、报告链接、门禁输出）。
2. 复核 `docs/debt.md`：DEBT-07 已偿还；其余 6 条保持持有，触发条件不变。
3. 复跑全量门禁：`go build ./...`、`go vet ./...`、`gofmt -l internal cmd`、`golangci-lint run`、`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...`。
4. 删除本计划文件；保留 `docs/reviews/2026-12-09-open-issues-disposition-review.md` 与 `docs/reviews/2026-12-09-legacy-migration-acceptance.md`。

**出口条件**

- [ ] E4.1 roadmap 维护批次状态与证据已更新。
- [ ] E4.2 debt.md 复核完成，无静默删除或状态漂移。
- [ ] E4.3 全量门禁最终复跑通过，输出已记录。
- [ ] E4.4 本计划文件已删除，两份评审报告保留。
- [ ] E4.5 `git status --short` 只包含本批预期变更。

## 验证命令汇总

```bash
# 阶段 0 / 4 全量门禁
go build ./...
go vet ./...
gofmt -l internal cmd
golangci-lint run
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...

# 阶段 1 迁移回归
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/app ./internal/xray -run "Migrat|Legacy"

# 阶段 2 TUI 定向
go test ./internal/tui -run "ConfigService|RestoreFromTrash|HelpPanel" -v

# 阶段 3 引用图定向
go test ./internal/domain ./internal/validation -run "TagIndex|API|OfficialSamples|Reverse" -v
```

## 不做

- 不做 Reverse 表单，不把 VLESS `account.reverse.tag` 纳入引用图。
- 不做字段级全量人工核实、不引入 golden/截图测试、不建 CI。
- 不改无损契约、声明表结构、存储格式与旧形态迁移实现。
- 不在阶段之间并行推进，不把 6 条持有债务塞进本批。

## 完成后

- 4 项处置完成并逐条有证据；6 条持有债务的触发条件未变。
- 删除本计划；长期结论已落到 oq.md、debt.md、roadmap.md、CHANGELOG.md 与两份 reviews 报告。
