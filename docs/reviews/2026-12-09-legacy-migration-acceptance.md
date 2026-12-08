# 旧形态出站迁移独立验收（2026-12-09）

> 评审对象：CB-22「旧出站形态一键迁移」（ADR-0008），对应债务 DEBT-07。
> 评审方式：只读核查代码、测试、上游源码快照与文档，未修改产品代码；真实二进制回归使用本机 Xray 26.11.9。
> 基线：分支 `dev`，提交 `3a74184`。
> 依据：[ADR-0008](../adr/0008-legacy-outbound-migration.md)、[spec.md](../spec.md) §4.2（CB-22）、[design/config-spec.md](../design/config-spec.md) §3、[design/validation.md](../design/validation.md)、[reference.md](../reference.md)。

## 1. 结论

- ADR-0008 的 4 条源码事实全部与 `reference/Xray-core` 快照一致。
- 五种协议的迁移映射与上游 `json` tag 基本一一对应；唯一差异是 VMess/VLESS 的 `multiplex` 不在展开集合，属有意取舍且不产生错误结果（见 §3.2）。
- 5 条安全边界全部有代码与测试证据；幂等性已实现并被测试覆盖（二次迁移报错）。
- 4 条交互断言中，3 条有直接测试，1 条（`u` 还原迁移前快照）只有机制与通用测试、缺迁移专项断言，记为测试缺口，不构成实现缺陷。
- 迁移产物经真实 Xray 26.11.9 原生校验全部通过（五协议）。
- ADR「后果」列出的 7 处文档同步均已写入且无相互矛盾。
- **未发现实现缺陷**，不新增 OQ。DEBT-07 判定可偿还，理由见 §9。

## 2. ADR 源码事实核对

| ADR 主张 | 引用 | 核对结果 |
|---|---|---|
| 五种出站结构只有扁平字段，无 `vnext` / `servers` JSON 键 | `infra/conf/vmess.go:105-114`、`vless.go:259-272`、`shadowsocks.go:180-187`、`trojan.go:21-27`、`socks.go:68-75` | 一致。五个结构体均为扁平 `json` tag，无 `vnext`/`servers` |
| `Vnext` 是 protobuf 内部字段，非 JSON 键 | `infra/conf/vless.go:368` | 一致。该处为 `config.Vnext = spec`（Go 字段赋值），非解码键 |
| VLESS 用户缺 `encryption` 时必补 `"none"` | `infra/conf/vless.go:358-362` | 一致。`encryption` 为空时报 `please add/set "encryption":"none"` |
| 本机二进制仍兼容数字端口旧形态；官方样本被拒因 `port` 为字符串 | `TestLegacyOutboundFormsNativeStatus` | 一致。三个子用例（vnext 数字端口、servers 数字端口、servers 字符串端口）实跑通过，字符串端口报 `cannot unmarshal string into` |

## 3. 迁移映射核对

实现位置：[legacy_migrate.go](../../internal/app/legacy_migrate.go) 的 `legacyFields()`。

### 3.1 逐协议字段集合

| 协议 | 上游 `json` tag | `legacyFields` 展开集合 | 结论 |
|---|---|---|---|
| vmess | address, port, level, email, id, security, experiments, multiplex | address, port, level, email, id, security, experiments | 少 `multiplex`（见 §3.2） |
| vless | address, port, level, email, id, flow, seed, encryption, multiplex, reverse, testpre, testseed | address, port, level, email, id, flow, seed, encryption, reverse, testpre, testseed | 少 `multiplex`（见 §3.2） |
| shadowsocks | address, port, level, email, method, password | 同左，完全一致 | 一一对应 |
| trojan | address, port, level, email, password | 同左，完全一致 | 一一对应 |
| socks | address, port, level, email, user, pass | 同左，完全一致 | 一一对应 |

### 3.2 `multiplex` 有意排除（观察项，非缺陷）

- `vnext[0]` 在旧 v2ray 形态中不携带 `multiplex`；`multiplex` 在扁平结构中是 settings 顶层键。
- 实现把它排除在展开集合外：若旧 `vnext` 中意外出现 `multiplex`，会作为未映射键提升到 settings 顶层并告警（`Unmapped`）。提升后的键仍是合法的扁平顶层键，最终结果可用，只是会多一条「未映射」提示。
- 判定：不影响正确性，属于「严格按旧形态实际字段展开」的保守取舍；不要求修改实现。建议未来若收到旧配置携带 `multiplex` 的反馈，再评估是否纳入展开集合，不阻塞本次验收。

### 3.3 展开层级与无损

- `vnext[0]`、`servers[0]`、`vnext[0].users[0]` 的展开层级由 `migrateLegacySettings` 的 `sources` 构造覆盖。
- 未映射子键不删除、提升到顶层并进入预览告警：`TestMigrateLegacySettingsPreservesCommentsAndUnknownKeys` 断言 `alterId` 被保留且计入 `Unmapped`。
- 注释与键顺序：同测试断言 `// 旧配置`、两处块注释、`"note"` 均保留，且新键落在原 `vnext` 位置（`"note"` 在 `"address"` 之后）。已确认比对的是注释文本，而非仅比对键。

## 4. 安全边界与幂等性

| 边界 | 证据 | 结论 |
|---|---|---|
| 数组必须恰好一个元素 | `TestMigrateLegacySettingsUnsafeShapes` 的「多元素」「空数组」 | 通过，均中止 |
| 目标扁平键已存在则中止 | 同测试「顶层冲突」（trojan 顶层已有 `password`） | 通过，报「顶层已存在 password」 |
| 未映射子键不丢且告警 | `TestMigrateLegacySettingsPreservesCommentsAndUnknownKeys` | 通过 |
| 错误消息只列键名、不输出值 | 同测试对每个用例断言错误不含 `pw`/`secret`；源码所有错误分支只拼接键名或固定文案 | 通过 |
| 不把旧形态标成受支持协议 | 协议分类按 `protocol` 字段；旧形态在迁移前按 Raw 保留、由原生校验兜底（[design/validation.md](../design/validation.md) §4.4） | 通过，无「旧形态被当成强类型受支持形态」路径 |
| 幂等性（ADR 未明说） | `TestPreviewOutboundMigrationDoesNotMutateBeforeApply` 末段：已迁移出站再次调用迁移返回错误 | 已实现并被覆盖 |

## 5. 交互断言

| 断言 | 证据 | 结论 |
|---|---|---|
| `Ctrl+K` 打开预览，预览期间不改工作副本 | `TestCtrlKShowsMigrationPreviewAndCancelKeepsOriginal`；会话层 `TestPreviewOutboundMigrationDoesNotMutateBeforeApply` | 通过 |
| `Esc` 取消后配置不变 | 同上，断言取消后仍含 `"vnext"` | 通过。脏标记未显式断言，属测试缺口（见 §8） |
| `Ctrl+S` 应用内容等于预览内容 | `TestCtrlKAppliesMigrationAfterConfirm` 只断言已变扁平、落脏 | 形态已覆盖；未做「应用结果 == 预览字符串」的精确比对（测试缺口） |
| 应用后 `u` 还原迁移前快照 | 快照在 `openOutbound` 时保存（[app.go](../../internal/tui/app.go)），`u` 走 `RestoreOutbound`；通用还原由 `app_test.go` 的 `u` 用例覆盖 | 机制可用；缺「迁移→返回列表→u 还原」专项断言（测试缺口） |

## 6. 真实二进制验收

```bash
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/app ./internal/xray -run "Migrat|Legacy" -v
```

- `internal/app`：`TestMigrateLegacySettingsByProtocol`（五协议子用例）、`TestMigrateLegacySettingsPreservesCommentsAndUnknownKeys`、`TestMigrateLegacySettingsUnsafeShapes`（7 子用例）、`TestPreviewOutboundMigrationDoesNotMutateBeforeApply`、`TestMigrateLegacySettingsRejectsOutOfRange` 全部 PASS。
- `internal/xray`：`TestLegacyOutboundFormsNativeStatus`（3 子用例）、`TestMigratedFlatOutboundPassesNativeValidation`（vmess/vless/shadowsocks/trojan/socks 五子用例）全部 PASS。
- 其中 `TestMigratedFlatOutboundPassesNativeValidation` 直接对迁移后的扁平 settings 跑真实 Xray 26.11.9 原生校验，五协议均被接受，满足「迁移产物通过真实二进制」要求。
- 终端 `Ctrl+K` 全流程走查已登记在 [test.md](../test.md) §7.5（2026-12-08，tmux 120×40），与当前实现一致（热键 `Ctrl+K`、预览标题「旧 → 扁平迁移 · settings」、`u` 还原提示）。

## 7. 文档同步核对

| 位置 | 内容 | 结论 |
|---|---|---|
| [reference.md](../reference.md) | §2 记录「源码快照 ≠ 本机二进制」与 ADR 链接 | 已写入 |
| [spec.md](../spec.md) §4.2 | CB-22 验收标准 | 已写入（第 147 行） |
| [design/config-spec.md](../design/config-spec.md) §3 | 旧形态处置说明 | 已写入（M1-9 条目） |
| [design/validation.md](../design/validation.md) §4.4 | 旧形态按 Raw 保留、原生兜底口径 | 已写入（第 142 行） |
| [oq.md](../oq.md) | OQ-22 关闭结论 | 已写入（第 28 行） |
| [roadmap.md](../roadmap.md) | M7 相关表述 | 已写入（第 50、150 行） |
| [CHANGELOG.md](../../CHANGELOG.md) | 用户可见变化 | 已写入（第 41 行及迁移条目） |
| [test.md](../test.md) §7.5 | 终端走查 | 已写入且与实现一致 |

七处同步 + 终端走查均存在，未见相互矛盾或重复登记的实质冲突。

## 8. 发现的问题

### 8.1 实现缺陷

无。

### 8.2 观察项

- VMess/VLESS 的 `multiplex` 不在展开集合（§3.2）：行为正确，仅可能在极少数携带该键的旧配置上产生一条多余「未映射」提示，不登记为缺陷。

### 8.3 测试缺口（不阻塞偿还）

1. 预览阶段 `Dirty` 未被显式断言为 `false`（现有断言只比对 JSON 前后一致）。
2. 「应用结果 == 预览字符串」未做精确比对，仅比对形态。
3. 缺「迁移→返回列表→`u` 还原到迁移前 vnext」的专项端到端断言。

以上属测试覆盖增强，可并入后续 TUI 测试批次，不影响迁移功能正确性，也不改变 DEBT-07 的偿还判定。

## 9. DEBT-07 偿还判定

- 独立验收已按 ADR 事实、映射、安全边界、交互、真实二进制、文档同步六个维度完成，证据可复核。
- 未发现实现缺陷；发现的仅为测试缺口与一个无功能影响的观察项。
- 结论：DEBT-07 满足「独立验收完成并写入 `docs/reviews/`」的偿还条件，标记为**已偿还**（2026-12-09）。
- 上述测试缺口作为已知测试债记录于本报告，不单独立债务条目；若后续决定补齐，并入 TUI 测试增强工作。
