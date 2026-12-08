# 错误码反例补齐（OQ-26）

> 临时计划，不纳入文档体系。实施完成后删除本文件。
> 对应问题：OQ-26；验收评审 D-04。
> 依据：`docs/design/validation.md` §3（错误码目录）、`docs/test.md` §2、`docs/roadmap.md` 的 M3 退出条件「每个错误码有正反例测试」。

## 目标

让 M3 的退出条件**字面成立**：26 个已实现的错误码，每个都有「会触发」与「不应触发」两组断言。退出条件表述不动（业主已裁决：补反例，不改口径）。

## 背景事实（评审实测，2026-12-08）

按错误码在 `internal/validation/*_test.go` 中的出现次数与断言内容分类：

**已有明确正反例的（不改）**：`structure.type_mismatch`、`field.type_mismatch`、`structure.inbound_port_required`（三个 `*HasBothExamples`）、`structure.removed_section`（`engine_test.go` 表格含 `want=false`）、`structure.unknown_protocol`（`engine_test.go:77` 「wireguard 不应报未知协议」）、`field.required` / `field.pattern` / `field.range`（`rules_test.go:33,36,71,136` 有「不应报错」断言）。

**只见触发侧、需补反例的 9 个**：

| 错误码 | 现有测试 | 现状 |
|---|---|---|
| `field.enum_fallback` | `TestEnumFallbackWarnings`（`rules_test.go:99`） | 只断言 warning 出现在 3 个路径 |
| `semantic.duplicate_tag` | `TestDowngradeAppliesToSemanticErrors`（`rules_test.go:243`） | 只断言降级，无「标签唯一时不报」 |
| `semantic.target_conflict` | `TestRoutingTargetBalancerAndSelectorRules`（`rules_test.go:179`） | 只断言触发 |
| `reference.unknown_inbound_tag` | `engine_test.go:124` | 只在过滤条件里出现 |
| `reference.unknown_outbound_tag` | `rules_test.go:93,180` | `TestFieldPositiveExamples` 把它列为**允许出现**的例外，不是反例 |
| `reference.unknown_balancer_tag` | `rules_test.go:181` | 只断言触发 |
| `reference.empty_selector` | `rules_test.go:182` | 只断言触发 |
| `version.binary_mismatch` | `engine_test.go:106` | 只断言触发 |
| `structure.duplicate_key` / `structure.duplicate_key_ci` | `TestDuplicateKeyWarnings`（`engine_test.go:111`） | 只断言触发 |

**缓解因素**：`TestFieldPositiveExamples`（`rules_test.go:75`）是合法样本的聚合反例，断言不产生任何 error 级问题——但它管不到 warning / info 级，而上面 9 个恰恰多为 warning / info 级。

## 步骤

### 1. 约定反例写法

统一为两种形式之一，一个错误码至少一种：

- **对照式**：同一个测试里先跑「会触发」的配置，再跑「去掉问题」的最小改动配置，断言第二个不产生该码。优点是两例语义相邻，将来改规则时不会漏。
- **独立式**：单独一个 `Test<Code>NotTriggered`，用合法配置断言 `!hasCode(issues, "<code>")`。

优先用**对照式**；只有触发条件不便做最小改动时才用独立式。

### 2. 逐码补反例

写在 `internal/validation/rules_test.go`（或必要时新增 `internal/validation/negative_test.go`，不改现有测试的结构）：

| 错误码 | 反例做法 |
|---|---|
| `field.enum_fallback` | 把 `logLevel` 换成合法值（如 `warning`），断言 `$.log.logLevel` 无 warning |
| `semantic.duplicate_tag` | 两个入站标签改成不同值，断言无 `duplicate_tag` |
| `semantic.target_conflict` | 规则只写 `outboundTag`（不写 `balancerTag`），断言无 `target_conflict` |
| `reference.unknown_inbound_tag` | `inboundTag` 指向真实存在的入站标签，断言无该码 |
| `reference.unknown_outbound_tag` | `outboundTag` 指向真实存在的出站标签，断言无该码；并把 `TestFieldPositiveExamples:93` 的例外改为「无 error」，让聚合反例不再给它开口子 |
| `reference.unknown_balancer_tag` | `balancerTag` 指向已声明的 balancer，断言无该码 |
| `reference.empty_selector` | balancer 的 `selector` 能匹配到某个出站标签前缀，断言无该码 |
| `version.binary_mismatch` | `Options{DetectedVersion: validation.AlignedVersion}`，断言无 `binary_mismatch` |
| `structure.duplicate_key` / `_ci` | 同一对象内各键唯一、且无仅大小写不同的键，断言两个码都不出现 |

> 注意 `reference.unknown_outbound_tag` 的处理顺序：先补反例，再收掉 `TestFieldPositiveExamples` 的例外——否则那个正例测试会一直掩盖问题。

### 3. 校验「每个错误码都有正反例」

加一个**目录守护测试**（`internal/validation/coverage_test.go`）：

- 枚举 `internal/validation` 源码中出现的错误码字面量（或维护一个与 `design/validation.md` §3 对应的码表）。
- 断言每个码在测试代码中至少有一处「触发」断言与一处「不触发」断言。
- 允许显式白名单（如 `xray.*` 系列由 `runner_test` 的假二进制分支覆盖），白名单要写理由。

这样「正反例」本身也有了构建期守护，和 OQ-25 的出处守护是同一思路。

## 验证

```bash
go test ./internal/validation/... -run "BothExamples|NotTriggered|NoIssue" -v
go build ./... && go vet ./...
golangci-lint run
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
go test -cover ./internal/validation/
```

## 出口检查

- [ ] 9 个码各有反例测试，且**先红后绿**（反例测试写完先确认能抓住问题：临时改坏规则看它是否失败）
- [ ] 目录守护测试通过：每个已实现错误码都有触发侧与不触发侧断言
- [ ] `TestFieldPositiveExamples` 不再给 `reference.unknown_outbound_tag` 开例外
- [ ] `validation` 覆盖率不低于当前值（80.6%）
- [ ] [../design/validation.md](../design/validation.md) §3 的错误码目录无需改动（实现与目录本来就对齐，本次只补测试）

## 不做

- 不新增错误码、不改错误码语义或严重级别
- 不实现 `reference.dangling_dns_tag`（那是 M8 的范围）
- 不改退出条件表述（业主已裁决）

## 完成后

- 更新 `docs/roadmap.md` 的 M3 证据条目与 `CHANGELOG.md`
- 关闭 OQ-26（写结论与日期），删除本文件
