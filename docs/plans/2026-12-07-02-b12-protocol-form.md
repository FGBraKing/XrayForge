# B12 · P0 协议表单补齐计划

> 本文件属于 `docs/plans/` 下的临时计划，**不纳入文档体系，其他文档不得引用**（规则见 [README.md](./README.md)）。
> 范围与退出条件来自 [2026-12-07-01-b5-b10-audit-and-next.md](./2026-12-07-01-b5-b10-audit-and-next.md) §5；本文件把它展开为可执行子任务。
> 制定日期：2026-12-07。状态：待实施。

## 0. 要解决的问题

`internal/tui/protocol_form.go:76-81` 跳过 `ShapeArray` / `ShapeRaw` / `ShapeObject` 字段，导致 `users` / `clients` / `vnext` / `servers` / `accounts` 完全不出现在表单里。结果是：**用户无法仅用界面创建一条可用的 vless / vmess / trojan / shadowsocks 入站，只能按 `e` 手写整段 settings JSON**。这冲击 spec CB-5 / CB-6 / CB-7（P0），不能记为「专用控件未做的 P1 余项」。

## 1. 现状（已核实的代码事实）

| 协议 | 字段 | Go 类型 | 位置 | 需展开 domain |
|---|---|---|---|---|
| vless（入/出） | `users`、`clients` | `jsonx.Value`（Raw） | `internal/domain/config.go:73-74` | **是** |
| vmess（入/出） | `users`、`clients` | `jsonx.Value`（Raw） | `internal/domain/settings.go:97-98` | **是** |
| trojan（入/出） | `users`、`clients` | `[]*TrojanUser` | `internal/domain/settings.go:39-40` | 否 |
| shadowsocks（入/出） | `users`、`clients` | `[]*ShadowsocksUser` | `internal/domain/settings.go:130-131` | 否 |
| socks / http（入） | `users`、`accounts` | `[]*SocksAccount` | `internal/domain/settings.go:15-16,24-25` | 否 |
| freedom（出） | 无用户列表 | — | — | 否（退出条件里的对照组） |

可复用的界面模式：`internal/tui/balancer.go` 的「列表屏幕 + huh 表单 + `n`/`d`/`e`」；`internal/tui/items.go` 的 `J/K` 排序与确认删除。不另造第二套列表范式。

## 2. 子任务（按依赖顺序）

1. **核实字段规范**：对 `reference/Xray-core/infra/conf/vless.go`、`vmess.go` 逐字段核实用户/客户端结构（`id`、`level`、`email`、`flow`、`alterId` 等），只登记已核实的 `Verified=true` 字段；未核实的一律 `Verified=false` 并写入 `design/config-spec.md` §3（OQ-12）。凡源码未写明的一律不猜。
2. **domain 展开**：为 VLESS / VMess 增加强类型 `User` / `Client` 结构并注册 `TypeSpec`；把 `Users` / `Clients` 从 `jsonx.Value` 改为强类型切片；保留 `Base` 的 `extra` 与未知字段透传，确保 B5 的六条不变式仍成立（尤其「未知键不丢」「无效原始值存活」）。
3. **通用列表控件**：在 `internal/tui` 增加按 `TypeSpec` 驱动的条目列表屏幕（增删、`J/K` 排序、逐条表单、密码字段回显开关），支持上述 8 个字段位（`users` × 6、`accounts` × 2、`vnext`、`servers`）；`vnext` / `servers` 若为嵌套 Raw 且本批无法安全展开，必须明确写「不做 + 理由」，不得用 JSON 透传冒充完成。
4. **接入协议表单**：`protocolForm` 不再跳过 `ShapeArray`；标量字段与列表字段共存，`Ctrl+S` / `Esc` 提交路径覆盖列表改动，`e` 完整 JSON 入口保留且不被列表控件破坏。
5. **界面测试**：每个新增控件有 `Update` / `View` 断言（导航、增删、排序、密码回显、空列表、提交后配置内容）；沿用 OQ-17 方案 A，不引入新依赖。
6. **端到端验收**：从空配置仅用界面创建 vless 入站（1 用户）+ freedom 出站，再用真实 Xray 26.11.9 跑 `Ctrl+V` 原生校验。

## 3. 退出条件（逐条可复核）

- [ ] 子任务 1 的核实项写入 `design/config-spec.md` §3；`Verified=true` 的字段均有 `reference/Xray-core` 路径与行号。
- [ ] `protocol_form.go` 不再因 `ShapeArray` 跳过字段；vless / vmess / trojan / shadowsocks 的 `users`/`clients` 与 socks / http 的 `accounts` 在表单中可见。
- [ ] 从空配置出发，仅用界面创建 vless 入站（含 1 个用户）+ freedom 出站；`Ctrl+V` 在真实 Xray 26.11.9 下通过（非 skip）。
- [ ] 每个新增控件有界面测试；`go test -race ./internal/tui ./internal/domain ./internal/validation` 通过。
- [ ] B5 六条不变式与官方样本往返测试不回归（`go test ./internal/serialization/...`）。
- [ ] 未展开的字段明确登记 `Verified=false` / OQ-12，不伪装成已实现。

## 4. 验证命令

```bash
go build ./...
go vet ./...
go test -race ./internal/tui ./internal/domain ./internal/validation
go test -race ./internal/serialization/...
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/xray ./internal/validation
# 端到端：伪终端从空配置创建 vless 入站 + freedom 出站，Ctrl+V 观察结果
```

`golangci-lint` 本机未安装（见 test.md §9），该步注明「未执行」。

## 5. 风险与边界

- **中高风险**：domain 展开会改动 `config.go` / `settings.go` 的字段类型，影响序列化编解码；必须先用样本往返 + 不变式测试守住无损契约，再改 TUI。
- **不做**：CB-19 协议向导（留 B15）；字段级 `since/until`（V-5，留 B15）；`fallbacks` / `testseed` 等 `Verified=false` 的子结构（本批只保证不丢数据）。
- **设计变更**：若核实后发现 Xray 对某字段的处理与当前 `FieldSpec` 约束冲突，停下提 ADR，不静默改设计（workflow §9）。
- **状态纪律**：本批完成前 roadmap M7 保持「进行中」；退出条件逐条附证据后才改状态（workflow §10）。
