# 旧形态出站迁移独立验收（2026-12-09）

> 评审对象：CB-22「旧出站形态一键迁移」（ADR-0008），对应债务 DEBT-07。
> 评审方式：只读核查代码、测试、上游源码快照、官方样本与文档；未修改产品代码。真实二进制回归使用本机 Xray 26.11.9。
> 首轮基线：`3a74184`；复审基线：`60e67e8`。迁移实现与 `protocol_form.go` 自 `ae7b503` 后无产品代码变更。
> 依据：[ADR-0008](../adr/0008-legacy-outbound-migration.md)、[spec.md](../spec.md) §4.2（CB-22）、[design/config-spec.md](../design/config-spec.md) §3、[design/validation.md](../design/validation.md)、[reference.md](../reference.md)。

## 1. 结论（复审修订）

- ADR-0008 的 4 条源码事实全部与 `reference/Xray-core` 快照一致。
- 根数组与 VMess/VLESS 的 `vnext[0].users[0]` 展开层级正确；Shadowsocks/Trojan 的服务器字段映射与上游结构一致。
- **发现 1 个 P1 实现缺陷**：SOCKS 标准旧形态 `servers[0].users[0].user/pass/level` 没有展开，整个 `users` 被跳过且不进入 `Unmapped`，应用后认证信息静默丢失。登记为 **OQ-32**。因此 CB-22 的“五协议、未知子键不丢并告警”不能判定为全部达成。
- **发现 1 个 P2 口径偏差**：VMess/VLESS 的展开表各少 `multiplex`，不满足验收清单要求的与上游 `json` tag 集合一一对应；当前会保留并告警。登记为 **OQ-33**。
- **发现 1 个 P2 交互偏差**：迁移成功后的专用“按 `u` 可还原”提示被通用 JSON 保存提示覆盖；`u` 还原本身可用。登记为 **OQ-34**。
- 其余安全边界与幂等性有代码或测试证据；预览不改会话、取消不落脏、应用文本等于预览、`u` 可恢复旧条目，均由本轮临时探针与真实终端复核。专项自动化仍有缺口，登记为 **DEBT-08**。
- 基础五协议迁移输出的一次性端到端探针均通过真实 Xray 26.11.9；但现有 `TestMigratedFlatOutboundPassesNativeValidation` 使用手写扁平配置，并未调用迁移器，不能单独证明“迁移产物”链路。SOCKS 被剥离后的匿名配置通过 `run -test`，也不证明认证信息已迁移。
- ADR「后果」列出的 7 处文档均有同步；复审同时修正了 CHANGELOG 对 SOCKS 分支的过强表述和 roadmap 的完成状态。
- **DEBT-07 的验收动作已完成，但 CB-22 不能判为无缺陷完成。** DEBT-07 的偿还条件是“独立验收完成并写入报告”，该动作已完成；新缺陷按 OQ-32～34 另行跟踪。

> 初轮报告曾写“未发现实现缺陷”。同日以仓库内官方 `Socks5-TLS` 样本复核后推翻该结论：原测试把 `user/pass` 直接放在 `servers[0]`，没有覆盖标准的 `users[]` 嵌套。本版以复审证据为准。

## 2. ADR 源码事实核对

| ADR 主张 | 引用 | 核对结果 |
|---|---|---|
| 五种出站结构只有扁平字段，无 `vnext` / `servers` JSON 键 | `infra/conf/vmess.go:105-114`、`vless.go:259-272`、`shadowsocks.go:180-187`、`trojan.go:21-27`、`socks.go:68-75` | 一致。五个结构体均为扁平 `json` tag，无 `vnext`/`servers` |
| `Vnext` 是 protobuf 内部字段，非 JSON 键 | `infra/conf/vless.go:368` | 一致。该处为 `config.Vnext = spec`，不是解码键 |
| VLESS 用户缺 `encryption` 时必补 `"none"` | `infra/conf/vless.go:358-362` | 一致。空值报 `please add/set "encryption":"none" for every user` |
| 本机二进制仍兼容数字端口旧形态；官方样本被拒因 `port` 为字符串 | `TestLegacyOutboundFormsNativeStatus` | 一致。vnext 数字端口、servers 数字端口、servers 字符串端口三个子用例通过；字符串端口报 `cannot unmarshal string into` |

## 3. 迁移映射核对

实现位置：[legacy_migrate.go](../../internal/app/legacy_migrate.go) 的 `legacyFields()` 与 `migrateLegacySettings()`。

### 3.1 逐协议字段集合

| 协议 | 上游出站结构 `json` tag | `legacyFields` 展开集合 | 结论 |
|---|---|---|---|
| vmess | address, port, level, email, id, security, experiments, multiplex | address, port, level, email, id, security, experiments | 少 `multiplex`，OQ-33 |
| vless | address, port, level, email, id, flow, seed, encryption, multiplex, reverse, testpre, testseed | address, port, level, email, id, flow, seed, encryption, reverse, testpre, testseed | 少 `multiplex`，OQ-33 |
| shadowsocks | address, port, level, email, method, password | 同左 | 顶层集合一致 |
| trojan | address, port, level, email, password | 同左 | 一致 |
| socks | address, port, level, email, user, pass | 同左 | 顶层集合一致，但标准旧 `users[]` 未展开，见 §3.3 |

“顶层集合一致”不等于完整旧形态覆盖。VMess/VLESS 的 `vnext[0].users[0]` 会作为第二来源展开；SOCKS 的 `servers[0].users[0]` 没有对应处理。

### 3.2 `multiplex` 差异（OQ-33）

- `multiplex` 是当前源码认可的 settings 顶层键（`vmess.go:113`、`vless.go:268`），但不在迁移白名单。
- 若旧节点携带该键，它会进入 `Unmapped` 并提升到 settings 顶层，键和值不丢失，预览会告警；一次性真实 Xray 探针接受 VMess/VLESS 的该结果。
- 初轮报告称其为“有意排除”，但 ADR-0008 决策 2 写的是允许键取自五个结构体的 `json` tag，未批准排除；历史计划中也没有找到该豁免。因此本轮按验收清单登记为口径偏差，而不是把它直接认定为已批准设计。
- 建议修复时纳入白名单并补正例；若业主决定继续排除，则需在 ADR 与字段规范中明确理由，并修订“一一对应”的验收口径。

### 3.3 SOCKS `users` 静默丢失（OQ-32，P1）

标准旧形态证据：

- 仓库内官方样本 [config_client.jsonc](../../reference/Xray-examples/Socks5-TLS/config_client.jsonc) 的 `outbounds[0].settings.servers[0]` 含 `users[0].user/pass`（第 37～47 行）。
- V2Ray 旧版 SOCKS 出站文档同样定义 `servers[].users[]`，用户对象含 `user/pass/level`。这不是凭空构造的边缘键。

代码路径：

1. `sources` 初始只包含 `servers[0]`；只有 `vnext` 会读取并追加 `users[0]`（[legacy_migrate.go:90-105](../../internal/app/legacy_migrate.go#L90-L105)）。
2. 遍历来源时，任何名为 `users` 的键都被直接 `continue`（[legacy_migrate.go:114-122](../../internal/app/legacy_migrate.go#L114-L122)）。
3. 因此 SOCKS 的 `users` 既不展开，也不进入 `unmappedKeys`，最终随旧 `servers` 容器一起删除。

2026-12-09 一次性 Go 探针使用：

```json
{"servers":[{"address":"example.com","port":1080,"users":[{"user":"u","pass":"p","level":0}]}]}
```

实际结果：

```text
added=[address port]
unmapped=[]
preview={
  "address": "example.com",
  "port": 1080
}
```

迁移前的完整会话 JSON 仍含 `users`，故可排除导入或编码阶段已经丢失。真实终端打开同一结构的官方样本并按 `Ctrl+K`，预览同样只有 `address`、`port`，且没有“未映射字段”提示。

影响：用户确认应用后，SOCKS 用户名、密码和用户级别被删除；原生 `run -test` 仍可能通过，无法据此发现认证语义丢失。修复前，含 `servers[].users[]` 的 SOCKS 出站不应使用该迁移入口。

### 3.4 其他展开与无损断言

- `vnext[0]`、`servers[0]`、`vnext[0].users[0]` 的基本层级由 `TestMigrateLegacySettingsByProtocol` 覆盖；但该测试的 SOCKS 输入把 `user/pass` 直接放在服务器对象上，未覆盖 §3.3。
- `TestMigrateLegacySettingsPreservesCommentsAndUnknownKeys` 断言 `alterId` 被保留且计入 `Unmapped`，并比对 `// 旧配置`、两处块注释、`"note"` 与键顺序；确实检查注释文本，不只是键集合。
- 未映射键提升前会检查顶层同名冲突；但被跳过的 SOCKS `users` 不经过该检查，也不检查顶层 `users` 冲突，属于 OQ-32 的一部分。

## 4. 安全边界与幂等性

| 边界 | 证据 | 结论 |
|---|---|---|
| 根数组必须恰好一个元素 | `TestMigrateLegacySettingsUnsafeShapes` 的“多元素”“空数组” | 五种协议共用路径，通过 |
| `vnext[0].users` 必须恰好一个元素对象 | 同测试“用户多元素”及源码 `:91-103` | 通过；缺失、非数组、零/多元素和非对象均有错误 |
| SOCKS `servers[].users` 的同类边界 | 源码不读取该数组，直接跳过 `users` | **未执行，OQ-32** |
| 目标扁平键已存在则中止 | “顶层冲突”用例；映射键与未映射键均有顶层冲突检查 | 对实际遍历到的键通过；被跳过的 `users` 例外 |
| 未映射子键不丢且告警 | `alterId` 测试；`multiplex` 探针 | 对实际遍历到的未知键通过；SOCKS `users` 例外 |
| 错误消息只列键名、不输出值 | 测试对错误断言不含 `pw`/`secret`；源码错误分支只拼接键名或固定文案 | 通过。未发现把 settings 值拼入错误的路径 |
| 不把旧形态标成受支持协议 | 协议分类仍按 `protocol`；旧 `vnext`/`servers` 作为 Raw/Extra 保留，原生校验按真实结果呈现（[validation.md](../design/validation.md) §4.2） | 通过；没有新增“旧协议”分类 |
| 幂等性 | 二次调用时旧根键已不存在，返回“没有 vnext/servers 旧形态，无需迁移” | 通过；不会二次展开或静默成功 |

## 5. 交互断言

| 断言 | 证据 | 结论 |
|---|---|---|
| `Ctrl+K` 打开预览，预览期间不改工作副本 | `TestCtrlKShowsMigrationPreviewAndCancelKeepsOriginal`；会话层 `TestPreviewOutboundMigrationDoesNotMutateBeforeApply`；本轮探针比较迁移前后完整 JSON | 通过 |
| `Esc` 取消后配置与脏标记不变 | 既有测试断言仍含 `"vnext"`；本轮探针比较取消前后 `Dirty`，未变化 | 功能通过；脏标记断言尚未固化，DEBT-08 |
| `Ctrl+S` 应用后的内容等于预览内容 | 既有测试只断言变扁平；本轮探针做字符串精确比较，二者相同 | 功能通过；精确相等断言尚未固化，DEBT-08 |
| 应用后 `u` 还原迁移前快照 | 本轮模型探针完成“迁移→返回列表→`u`”，恢复 `"vnext"`；2026-12-08 §7.5 与本轮真实终端也确认 | 功能通过；缺专项自动化，DEBT-08 |
| 应用后提示可用 `u` 还原 | ADR-0008 决策 4 要求专用提示；代码先设置迁移消息，但 `jsonEditScreen.Update` 随后覆盖为“已应用 JSON 修改” | **不符合，OQ-34**。真实终端同样显示通用消息 |

## 6. 真实二进制与终端验收

当前 HEAD 实跑：

```bash
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/app ./internal/xray \
  -run 'Migrat|Legacy' -count=1 -v
```

结果：

- `internal/app`：`TestMigrateLegacySettingsByProtocol`（5 子用例）、`TestMigrateLegacySettingsPreservesCommentsAndUnknownKeys`、`TestMigrateLegacySettingsUnsafeShapes`（7 子用例）、`TestPreviewOutboundMigrationDoesNotMutateBeforeApply`、`TestMigrateLegacySettingsRejectsOutOfRange` 全部 PASS。
- `internal/xray`：`TestLegacyOutboundFormsNativeStatus`（3 子用例）、`TestMigratedFlatOutboundPassesNativeValidation`（5 子用例）全部 PASS。
- 本机二进制：`Xray 26.11.9 ... darwin/arm64`。

补充的一次性端到端探针直接调用 `PreviewOutboundMigration`、应用 `preview.JSON`、再把完整会话交给同一个 Xray Runner：

- VMess、VLESS、Shadowsocks、Trojan、Socks 的基础构造均通过。
- VMess/VLESS 旧节点携带 `multiplex` 的两种构造也通过。
- SOCKS `users` 构造返回 `OK`，但输出已删除认证块；该 `OK` 不能作为映射正确的证据。
- 探针文件执行后已删除，未留下产品或测试代码改动；上述输入/输出即为复核证据。将这条链路永久固化属于 DEBT-08。

真实终端（tmux 120×40，隔离 `HOME`，当前 HEAD 构建）：

- VMess：`Ctrl+K` 显示“旧 → 扁平迁移 · settings”；`Ctrl+S` 应用成功；`Ctrl+V` 显示“✗ 0 ⚠ 0 / ✓ 未发现问题”；返回 outbounds 列表按 `u` 显示“已还原本条目”并恢复旧形态。
- 应用后底部消息实际为“已应用 JSON 修改”，不是“返回列表后按 u 可还原”（OQ-34）。
- SOCKS：打开官方 `Socks5-TLS` 样本并按 `Ctrl+K`，预览只剩 `address`、`port`，`users` 消失且无未映射告警（OQ-32）；未应用即退出。
- 两轮均放弃未保存修改并退出；tmux 会话结束，`pgrep` 无对应进程，未新增 `xrayforge-check-*` 临时配置。详情见 [test.md](../test.md) §7.8。

## 7. 文档同步核对

| 位置 | 核对结果 |
|---|---|
| [reference.md](../reference.md) §1、§2 | 已记录源码快照与本机二进制差异、旧形态被拒原因及 ADR 链接 |
| [spec.md](../spec.md) §4.2 CB-22 | 已写入预览、确认、`u` 还原、冲突中止、未知子键保留等验收要求；这些要求不因其实现缺陷而降低 |
| [design/config-spec.md](../design/config-spec.md) §3 | M1-9 已记录未展开旧 `servers/vnext` 由原生校验兜底 |
| [design/validation.md](../design/validation.md) §4.2 | 已明确迁移前旧形态按 Raw 保留、原生校验按真实结果呈现 |
| [oq.md](../oq.md) | OQ-22 的关闭结论仍成立（关闭的是方案选择）；本轮新增开放的 OQ-32～34 跟踪实现偏差 |
| [roadmap.md](../roadmap.md) §2 | 原有 M7/OQ-22 表述存在；复审将 CB-22 当前状态改为“进行中”，避免与 OQ-32 矛盾 |
| [CHANGELOG.md](../../CHANGELOG.md) | 已有用户可见功能条目；复审补充 SOCKS 认证丢失风险与停用提示，避免继续声称所有未知子键均保留 |
| [test.md](../test.md) §7.5、§7.8 | §7.5 的预览、应用、`u` 还原与清理事实仍可复核；§7.8 追加本轮消息偏差、真实 Xray 与 SOCKS 缺陷证据 |

七处同步均存在，未发现 ADR 事实性引用错误。缺陷详情只在 OQ 登记，测试缺口只在 DEBT-08 与本报告的证据表记录。

## 8. 问题清单

### 8.1 实现缺陷

1. **OQ-32 / P1**：SOCKS 标准 `servers[].users[]` 被静默删除，且不告警。违反 ADR-0008 决策 3 与 CB-22 的无损保留要求；修复前应避免在含认证块的 SOCKS 出站上执行迁移。
2. **OQ-34 / P2**：迁移后的专用还原提示被通用 JSON 保存提示覆盖。还原功能可用，问题限于用户可见引导与 ADR 决策 4 的符合性。

### 8.2 待裁决的口径偏差

- **OQ-33 / P2**：`multiplex` 未进入展开白名单。键和值仍保留，当前无数据丢失；需按既有 ADR 补齐，或正式记录排除决定。

### 8.3 测试缺口（DEBT-08）

1. 预览阶段 `Dirty == false`、取消前后脏标记不变缺少显式持久断言。
2. “应用结果 == 预览字符串”缺少精确断言。
3. 缺“迁移→返回列表→`u` 恢复 vnext”的专项自动化；真实终端已证明路径可用。
4. 现有真实 Xray 测试没有直接消费迁移器输出；应补“旧配置→预览/应用→完整配置→原生校验”的固定回归。
5. 五种协议的测试输入应来自各协议真实旧形态文档或官方样本，不能只按当前扁平结构体反推；SOCKS `users[]` 是本次漏报的直接原因。

## 9. 偿还与后续判定

- DEBT-07 的独立验收已实际完成，证据即本报告；保持“已偿还”，并在偿还记录中注明复审发现的新 OQ。
- CB-22 在 OQ-32 修复并补充回归前为**进行中**；OQ-33、OQ-34 关闭且 DEBT-08 的必要回归固化后，再按 roadmap 规则恢复“已完成”。
- 修复不得顺带改变导入无损契约、声明表结构或存储格式；多用户/无法安全展开的 SOCKS 结构必须中止而不是猜测或丢弃。
