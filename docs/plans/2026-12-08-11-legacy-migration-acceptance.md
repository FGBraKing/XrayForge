# 旧形态出站迁移的独立验收（评审 §8 建议项）

> 临时计划，不纳入文档体系。实施完成后删除本文件。
> 对应问题：验收评审 `docs/reviews/2026-12-08-m0-m7-acceptance.md` §8「建议单独评审」——`ae7b503`（`feat(migration): add one-click legacy outbound settings migration`）自身的验收不在 M0~M7 报告范围内。
> 依据：`docs/adr/0008-legacy-outbound-migration.md`（该功能的决策与安全边界）、`docs/spec.md` §4.2（CB-22）、`docs/design/config-spec.md` §3。

## 目标

对「旧 → 扁平迁移」做一次独立、可复核的验收：ADR-0008 的每条事实与决策都能在代码、测试或真实二进制里找到对应证据；发现的问题登记 OQ 并单独修复，**不在本计划里改代码**。

## 范围

- 代码：`internal/app/legacy_migrate.go`（236 行）、`internal/app/legacy_migrate_test.go`（168 行）、`internal/tui/protocol_form.go`（`Ctrl+K` 入口）、`internal/tui/keys.go`。
- 事实：`docs/adr/0008-legacy-outbound-migration.md` 的全部源码引用。
- 文档同步：ADR-0008「后果」一节列的 7 处（`reference.md`、`spec.md`、`design/config-spec.md`、`design/validation.md`、`oq.md`、`roadmap.md`、`CHANGELOG.md`）+ `test.md` 的终端走查。

## 步骤

### 1. 核对 ADR 的源码事实

逐条打开 `reference/Xray-core`，确认 ADR-0008 引用的行号与结论一致：

| ADR 主张 | 引用 | 核对点 |
|---|---|---|
| 五种出站结构只有扁平字段，无 `vnext`/`servers` JSON 键 | `infra/conf/vmess.go:105-114`、`vless.go:259-272`、`shadowsocks.go:180-187`、`trojan.go:21-27`、`socks.go:68-75` | 行号存在；结构体确无 `vnext`/`servers` tag |
| `Vnext` 是 protobuf 内部字段 | `infra/conf/vless.go:368` | 该处是 Go 字段而非 JSON 键 |
| VLESS 用户缺 `encryption` 时必补 `"none"` | `infra/conf/vless.go:358-362` | 确实对每个 user 要求 `encryption` |
| 本机二进制仍兼容数字端口旧形态；官方样本被拒是 `port` 为字符串 | `TestLegacyOutboundFormsNativeStatus` | 跑该测试，读断言，确认两种情形都覆盖 |

> 任何一条对不上，记为缺陷（D-xx），并判断是「ADR 写错」还是「实现写错」。

### 2. 核对迁移映射

对五种协议（`vmess`、`vless`、`shadowsocks`、`trojan`、`socks`）各构造一个旧形态出站，检查：

- 展开的字段集合**恰好等于**对应上游结构体的 `json` tag 集合，不多不少（`legacyFields()` 的 `fields` 表要与第 1 步抄下的 tag 一一对应）。
- `vnext[0]` / `servers[0]` / `vnext[0].users[0]` 的展开层级正确。
- 未映射的子键**不删除**，提升到 settings 顶层并在预览中告警。
- 注释与键顺序经迁移后仍保留（`TestMigrateLegacySettingsPreservesCommentsAndUnknownKeys` 已覆盖，读断言确认真的比对注释而非只比对键）。

### 3. 核对安全边界

| 边界（ADR 决策 3） | 验证方法 |
|---|---|
| 数组必须恰好一个元素 | 0 个、2 个元素都应中止并给出可读错误 |
| 目标扁平键已存在则中止 | 构造「旧形态 + 已存在扁平键」，确认不静默覆盖 |
| 未映射子键不丢且告警 | 构造带未知子键的旧形态，确认键仍在且预览列出 |
| 错误消息只列键名、不输出值 | 用含 `id`/`password` 的旧形态触发各错误分支，检查错误文本无凭据值 |
| 不把旧形态标成「受支持协议」 | 检查迁移后协议分类与未迁移时的呈现 |

**幂等性**（ADR 未明说，但属必然风险）：对已迁移的扁平配置再次执行迁移，应提示「无需迁移」或拒绝，而不是二次展开或静默成功。若行为不符，登记 OQ 并给出建议。

### 4. 核对交互

`internal/tui/management_test.go:251,272` 已有两个测试，读断言确认它们验证的是：

- `Ctrl+K` 打开的是**预览**，预览期间不修改工作副本；
- `Esc` 取消后配置与脏标记都不变；
- `Ctrl+S` 应用后的内容等于预览内容；
- 应用后 `u` 能还原到迁移前快照（撤销路径真的可用，不只是「提示可还原」）。

若缺哪条，记为测试缺口（不是缺陷）。

### 5. 真实二进制验收

```bash
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/app ./internal/xray -run "Migrat|Legacy"
```

并手工走一遍：构造一个旧形态出站 → 迁移 → `Ctrl+V` 原生校验，确认产物被真实 Xray 26.11.9 接受。走查的终端证据按计划「真实终端走查」记录。

### 6. 核对文档同步

ADR-0008「后果」要求同步 7 处文档。逐处确认结论已写入且**单一登记**（不重复、不矛盾）：

- `docs/reference.md`：旧形态兼容性事实 + 行号
- `docs/spec.md` §4.2：CB-22 的验收标准
- `docs/design/config-spec.md` §3：旧形态的处置说明
- `docs/design/validation.md`：旧形态不被标成未知协议的口径
- `docs/oq.md`：OQ-22 的关闭结论（已确认存在）
- `docs/roadmap.md`：M7 的相关表述
- `CHANGELOG.md`：用户可见变化
- `docs/test.md`：§7.5 已有 2026-12-08 的迁移终端走查，核对内容与实现一致（热键 `Ctrl+K`、预览标题、`u` 还原、无残留进程）

### 7. 产出

在 `docs/reviews/` 写一份独立评审（`YYYY-MM-DD-legacy-migration-review.md`），按评审目录规则：只写证据与结论，缺陷登记 OQ（规则 3），修复计划另开（规则 4）。

## 验证

只读核查 + 上述命令复跑；不修改产品代码。

## 出口检查

- [ ] ADR-0008 的 4 条源码事实逐条核对完毕，行号与结论一致或已记为缺陷
- [ ] 五种协议的映射集合与上游 `json` tag 一一对应
- [ ] 5 条安全边界全部有验证结论；幂等性的现状已记录
- [ ] 4 条交互断言逐条确认（缺的记为测试缺口）
- [ ] 迁移产物通过真实 Xray 26.11.9 原生校验
- [ ] 7 处文档同步逐处确认，无漂移
- [ ] 独立评审报告已写入 `docs/reviews/`，缺陷已登记 OQ

## 不做

- 不改迁移实现（发现问题另开修复计划）
- 不扩展到多服务器旧配置的拆分逻辑（ADR 已明确不在范围内）
- 不评估旧形态的长期兼容策略（那是版本升级时的事）

## 完成后

- 删除本文件；若发现缺陷，另起临时计划
