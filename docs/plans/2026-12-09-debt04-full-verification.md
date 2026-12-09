# DEBT-04 字段级规范全量核实计划

> **临时实施计划**，不属于正式文档体系，任何正式文档不得引用本文件。DEBT-04 偿还后删除本文件，结论回写 [../debt.md](../debt.md)、[../design/config-spec.md](../design/config-spec.md) §3、[../roadmap.md](../roadmap.md) §2。
> 决策依据 [ADR-0010](../adr/0010-full-field-spec-verification.md)。

## 1. 范围与目标

把 [../design/config-spec.md](../design/config-spec.md) §3 中标注「未展开 / 待后续 / 子结构未展开」的子结构全部逐项核实，结论落到 `internal/domain` 声明表（`FieldSpec.Source` / `ConstraintSource` / `Verified=true`）与正反例测试；无法从 26.11.9 源码核实的项目保留 `Verified=false` 并在 §3 写明原因，不猜。

一次只推进一个批次，每批通过全量门禁后再进入下一批。每批都在 §3 更新对应行状态，并在 [../roadmap.md](../roadmap.md) §2 的 DEBT-04 行追加退出条件证据。

## 2. 核实清单与批次

| 批次 | 范围（config-spec §3 行号） | 主要子结构 |
|---|---|---|
| B1 | M1-1 | VLESS 入站 `fallbacks` / `testseed`，VLESS 用户 `reverse` / `testseed`（声明表中 4 处显式 `Verified=false`） |
| B2 | M1-2 | VLESS 出站 `multiplex` / `reverse` / `testseed`，freedom `fragment` / `noise` / `noises` / `firewall` / `ipsBlocked` / `finalRules` |
| B3 | M1-3 | `streamSettings` 安全类：`tlsSettings` / `realitySettings` / `sockopt` |
| B4 | M1-3 | `streamSettings` 传输类：`raw` / `tcp` / `xhttp` / `splithttp` / `kcp` / `grpc` / `ws` / `httpupgrade` / `hysteria` / `masque` / `xdrive` 的 `*Settings` |
| B5 | M1-4、M1-15（部分） | sniffing `domainsExcluded` / `ipsExcluded` 的 geodata 规则语法；DNS `hosts`；routing 匹配条件 |
| B6 | M1-5、M1-6、M1-9、M1-10、M1-15（剩余） | `proxySettings` 语义、Duration 声明字段、未展开的用户/传输子结构、wireguard 透传、policy levels |
| B7 | 收尾 | 逐批核对 §3 无遗留未核实项；DEBT-04 转「已偿还」；删除本计划 |

每批内部按同一流程：`reference/Xray-core` 读 `json` tag + `Build()` → 写 `FieldSpec`（出处精确到行）→ 补类型与编解码（如需要）→ 补正反例与出处守护 → 更新 §3 与本计划状态 → 跑门禁 → 提交。

## 3. 每批统一退出条件

- **C1** 该批每个子结构的源码事实已写入 [../reference.md](../reference.md) 或 config-spec §3；`Source` 指向含 `json` tag 的行，`ConstraintSource` 指向约束逻辑，出处守护 `TestSourceProvenance` 通过。
- **C2** 可核实的字段在声明表中 `Verified=true`，并有对应正反例测试；不可核实的明确保留 `Verified=false` 且在 §3 写明原因。
- **C3** 新增/修改的类型与编解码路径有往返测试，96 个官方样本与手工边界样本不回归。
- **C4** config-spec §3 对应行状态更新；本计划对应批次标「已完成（日期 + 证据）」。
- **C5** 全量门禁通过（§5）。
- **C6** [../roadmap.md](../roadmap.md) §2 的 DEBT-04 行追加本批证据。

## 4. 不做的事

- 不改无损契约与存储格式；Raw 字段改类型时 `Base` 的 `extra` / `KeyMeta` 必须继续保住未知键、注释与键顺序。
- 不把无法核实的行为猜成约束；不引入新生产依赖。
- 不在批次之间并行；不把 P2 功能（Reverse 表单等）夹带进来。

## 5. 全量门禁

```bash
go build ./...
go vet ./...
gofmt -l internal cmd                 # 必须无输出
golangci-lint fmt --diff              # 必须无差异
golangci-lint run                     # 以当次实测输出为准
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
```

本地验证为唯一门禁（DEBT-06 已关闭）；不接入远端 CI，不自动 push。

## 6. 批次状态

| 批次 | 状态 | 证据 |
|---|---|---|
| B1 | 已完成（2026-12-09） | 4 处 `Verified=false` 已置 true；`TestAllJSONFieldsVerified` / `TestSourceProvenance` / `TestVLESSRemainderSubstructuresRoundTrip` 通过；config-spec §3 M1-1 已更新 |
| B2 | 已完成（2026-12-09） | 9 处出站 Raw 子结构事实写入 `ConstraintSource`；`TestVLESSOutboundAndFreedomSubstructureFacts` / `TestVLESSOutboundAndFreedomSubstructuresRoundTrip` / `TestSourceProvenance` / `TestEmbeddedExamplesCodecRoundTrip` 通过；config-spec §3 M1-2 已更新 |
| B3 | 已完成（2026-12-09） | TLS/REALITY/sockopt 三处事实写入 `ConstraintSource`；`TestStreamSettingsSecuritySubstructureFacts` / `TestStreamSettingsSecuritySubstructuresRoundTrip` / `TestSourceProvenance` / `TestEmbeddedExamplesCodecRoundTrip` 通过；config-spec §3 M1-3 已更新（传输类留 B4） |
| B4 | 已完成（2026-12-09） | 11 处传输 `*Settings` 事实写入 `ConstraintSource`；`TestStreamSettingsTransportSubstructureFacts` / `TestStreamSettingsTransportSubstructuresRoundTrip` / `TestSourceProvenance` / `TestEmbeddedExamplesCodecRoundTrip` 通过；config-spec §3 M1-3 已更新 |
| B5 | 已完成（2026-12-09） | sniffing geodata 规则、DNS hosts、routing 匹配条件共 4 处事实写入 `ConstraintSource`；`TestGeodataAndSegmentSubstructureFacts` / `TestGeodataAndSegmentSubstructuresRoundTrip` / `TestSourceProvenance` 通过；config-spec §3 M1-4、M1-15 已更新 |
| B6 | 已完成（2026-12-09） | proxySettings/policy levels/balancer strategy/trojan user 与 fallbacks/VMess default 共 6 处事实写入 `ConstraintSource`；`TestRemainingRawSubstructureFacts` / `TestRemainingRawSubstructuresRoundTrip` / `TestSourceProvenance` 通过；config-spec §3 M1-1/5/6/9/10/15 已更新 |
| B7 | 待开始 | — |
