# 旧形态迁移验收缺陷修复计划

> 临时实施计划，不纳入文档体系；完成后删除。
> 来源：2026-12-09 独立验收复审，评审证据见 `docs/reviews/2026-12-09-legacy-migration-acceptance.md`。
> 范围：OQ-32（P1）、OQ-33、OQ-34、DEBT-08。只修迁移及其测试/文档，不扩展到旧形态结构化编辑。

## 目标

1. SOCKS 标准 `servers[0].users[0]` 的 `user/pass/level` 不再丢失；无法安全展开的 `users` 结构必须中止，不能静默跳过。
2. VMess/VLESS 展开集合与 ADR-0008 所引上游结构体 `json` tag 对齐，`multiplex` 有明确测试结论。
3. 迁移应用后显示专用还原提示；预览、取消、应用、撤销都有精确回归。
4. 真实 Xray 校验直接消费迁移器输出，五种协议均使用有旧形态依据的输入。

## 不做

- 不实现多用户 SOCKS 到扁平单用户之外的自动拆分，不引入 balancer。
- 不把旧形态纳入结构化编辑，不改变导入无损契约。
- 不改声明表结构、存储格式或其他协议的迁移语义。
- 不用 `run -test` 通过来证明认证语义正确；它只证明配置可被当前二进制接受。

## C1 · 先固化失败回归（OQ-32）

1. 在 `internal/app/legacy_migrate_test.go` 增加标准 SOCKS 旧形态：`servers[0].users[0]` 含 `user/pass/level`。输入结构以 `reference/Xray-examples/Socks5-TLS/config_client.jsonc:37-47` 与旧版 SOCKS 出站文档为依据；测试常量可内嵌最小副本，避免普通测试依赖被忽略的 `reference/`。
2. 先运行并确认现有实现失败：预期迁移结果包含扁平 `user/pass/level`，且不再含旧 `users`；当前实际只有 `address/port`、`Unmapped=[]`。
3. 增加安全反例：
   - `users: []`、2 个用户、非数组、元素非对象；
   - 服务器对象与用户对象的同名字段冲突；
   - 顶层已有 `user/pass/level` 或 `users` 时不得覆盖/删除；
   - 错误消息不得包含 `pass` 的值。
4. 增加“未知 `users` 不再被无条件跳过”的协议级守护：只有明确支持的嵌套用户结构才能特判；其他未识别子键必须进入 `Unmapped` 并保留，或按安全边界中止。

**退出条件**：新增测试在未修实现时至少因 OQ-32 失败；失败输出能显示认证键缺失，而不是仅比较 `run -test`。

## C2 · 修复 SOCKS 展开与冲突处理

1. 将 `vnext` 的单用户展开规则泛化为明确的协议分派：VMess/VLESS 读取 `vnext[0].users[0]`；SOCKS 读取 `servers[0].users[0]`。保留无 `users` 时直接位于 `servers[0]` 的 `user/pass` 兼容输入。
2. 对受支持的 `users` 数组执行与现有 `vnext` 相同的恰好一个元素对象校验；错误消息写明 `servers[0].users`，不输出任何字段值。
3. 只有已识别的用户容器在展开后移除；其他 `users` 键不得直接 `continue`。未知子键继续走“保留、提升、告警、冲突中止”路径。
4. 保留现有注释、键顺序、重复映射与顶层冲突行为；SOCKS 用户的 `level` 与服务器级 `level` 同时存在时按重复映射中止，不猜优先级。
5. 用官方 SOCKS 样本的最小形态复核：迁移后 `address/port/user/pass/level` 与原值一致，`Added` 含这些键，`Unmapped` 不含 `users`，完整 JSON 不再含旧 `servers/users` 容器；`u` 仍能恢复原快照。

**退出条件**：C1 的全部正反例通过；既有五协议、注释、未知键、冲突、越界与幂等测试不回归。

## C3 · 对齐 `multiplex`（OQ-33）

建议按 ADR-0008 决策 2 的字面要求，将 `multiplex` 加入 VMess/VLESS 展开集合，并补“旧节点携带 `multiplex` 时值与注释保留、不再列入 `Unmapped`”的测试。

若业主决定继续排除，则停止本步实现，先修订 ADR 与 `docs/reviews/2026-12-09-legacy-migration-acceptance.md` 之外的正式口径（ADR 本身记录理由，配置规范引用结论），再调整验收清单；不得只修改测试来绕过“一一对应”。

**退出条件**：OQ-33 有关闭结论与日期；两个协议的字段集合与上游 `json` tag 逐一核对，测试与最终决策一致。

## C4 · 修复迁移提示并补齐 TUI/链路测试（OQ-34、DEBT-08）

1. 为 JSON 编辑器提供显式的保存成功消息入口，迁移预览传入“已迁移为扁平 settings；返回列表后按 u 可还原”；通用 JSON 编辑仍显示“已应用 JSON 修改”。不要依赖可能残留的全局 `a.message` 判断。
2. 在 `internal/tui/management_test.go` 将现有两个迁移测试补强：
   - `Ctrl+K` 后比较完整会话 JSON，并断言 `Dirty` 与进入预览前一致；
   - `Esc` 后再次比较 JSON 与 `Dirty`；
   - `Ctrl+S` 后断言应用文本与预览字符串完全相等、`Dirty=true`、成功消息包含 `u` 与“还原”；
   - 从真实 outbounds 列表 Enter 打开（经过 `SnapshotOutbound`），迁移、返回列表、按 `u`，断言恢复迁移前的 `vnext` 且出现“已还原本条目”。
3. 新增直接消费迁移结果的真实二进制测试：旧配置 → `PreviewOutboundMigration` → 应用 `preview.JSON` → `Session.JSON()` → `xray.Runner.Check`。五协议均使用有旧形态依据的输入，SOCKS 必须包含嵌套认证；测试由 `XRAYFORGE_TEST_XRAY` 显式启用，未设置时按现有约定跳过。
4. 保留 `TestLegacyOutboundFormsNativeStatus` 对旧形态兼容性的独立记录，不把手写扁平配置测试误称为“迁移链路”。

**退出条件**：新增 TUI 与迁移输出测试全部通过；真实 Xray 26.11.9 接受五协议输出；测试名与输出可写入 OQ/DEBT 关闭证据。

## C5 · 文档、终端走查与门禁

1. 关闭 OQ-32～34：逐条写日期、结论、测试函数名或真实命令输出；DEBT-08 按实际补齐情况偿还，未补齐项保留并写触发条件。
2. `roadmap.md` 的 CB-22 仅在 P1 修复、OQ-33/34 关闭及必要回归完成后恢复“已完成”；若仅修 P1，则保持“进行中”，明确剩余项。
3. `CHANGELOG.md` 将未发布条目的“已知风险”更新为最终行为；若保留独立修复条目，避免重复描述同一事实。
4. `test.md` 增加修复后的真实终端记录：SOCKS 预览含认证字段、冲突/多用户错误不泄密、迁移提示、`Ctrl+V`、`u` 还原、退出后无残留进程；不声称进行了真实 SOCKS 代理连接认证测试。
5. 复跑：

```bash
go build ./...
go vet ./...
gofmt -l internal cmd
golangci-lint fmt --diff
golangci-lint run
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
```

6. 检查正式文档无 `docs/plans/` 链接、相对链接有效、问题与债务没有在多处复制登记。

**退出条件**：上述命令有真实结果；所有关闭项均有证据；临时探针与临时配置不在仓库内；删除本计划。

## 执行顺序与风险

C1 → C2 → C3 → C4 → C5，一次只推进一个工作包。C2 是数据丢失修复，优先于提示与测试美化。若发现其他协议也有嵌套用户容器，先停下核对旧版本文档与官方样本，不把当前扁平结构反推为旧结构。
