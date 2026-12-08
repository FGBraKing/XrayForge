# M8 标签引用完整建模（OQ-19）

> 临时计划，不纳入文档体系。实施完成后删除本文件。
> 对应里程碑：`docs/roadmap.md` 的 M8；对应问题：OQ-19（业主已裁决：做完整本地引用图，单独成里程碑）。
> 依据：`docs/design/validation.md` §4.4、`docs/architecture.md` §2（`domain` 的职责含「跨对象引用查询」）与 §4（`internal/domain/refs.go`）。
> 本计划按 `docs/development/workflow.md` §11 的「跨模块」类要求编写。

## 目标

把分散在 `internal/validation` 里的标签引用判断，收敛成 `domain` 层的**本地引用图**：能回答「某个标签被谁声明、被谁引用」，并在此基础上给出精确到路径的引用类问题，包括 `reference.dangling_dns_tag` 的 info。

## 现状（实施前必须知道的）

标签相关逻辑目前散在三处，**没有独立的引用模型**：

| 位置 | 现状 |
|---|---|
| `internal/domain/config.go:272,283` | `InboundTags()` / `OutboundTags()` 只取 inbounds/outbounds 的 `tag` |
| `internal/validation/engine.go:200-240` | `referenceRules()` 组装 `inboundTags`，`auxiliaryHandlerTags()` 临时收集 `api.tag`、`dns.tag`、`dns.servers[].tag`、`reverse.bridges/portals[].tag`，并**无条件放行字符串 `"api"`** |
| `internal/validation/routing.go` | `routingRules()` 处理 `outboundTag`/`balancerTag`/`selector`/`fallbackTag`；`parseRoutingRules`/`parseBalancers` 解析原始 JSON |

已知问题：

1. `engine.go:237` 无条件 `tags = append(tags, "api")`——官方样本确实有「引用 `api` 但未声明 `api` 段」的配置，但这是**未经核实的事实**，没有登记到 `docs/reference.md`，也没有区分「内置名」与「拼写错误」。
2. `reference.dangling_dns_tag`（DNS 客户端标签无路由引用，info）**未实现**，但已登记在 `design/validation.md` §3。
3. `docs/architecture.md` §4 规定标签索引与引用查询放在 `internal/domain/refs.go`，**该文件不存在**，逻辑落在 `validation` 里。这是实现与架构的偏差。

## 步骤

### 1. 先核实事实，再写代码

对照 `reference/Xray-core` 源码核实并登记到 `docs/reference.md`（带行号）：

1. **`api` 的标签名从哪来**：`api.tag` 未设置或 `api` 段未声明时，Xray 内部用什么名字注册 handler？（线索：`infra/conf/api.go`、`app/api` 或 `app/router` 里对 handler 名的使用）
2. **`dns.servers[].tag` 的语义**：确认它是「DNS 客户端发起查询时使用的 inbound 标签」，可被 `routing.inboundTag` 匹配（现状注释称 `app/dns/dns.go:143-146,224-226`，需复核）。
3. **`reverse.bridges/portals[].tag`**：确认它们注册为可路由的 handler 标签的方式。
4. **`dangling` 的判定口径**：`dns.servers[].tag` 没有任何 `routing` 规则的 `inboundTag` 引用它时，Xray 的实际行为是什么（查询仍能发出但不会被路由？），据此定 info 的措辞。

> 这一步产出的是**事实**，不是猜测。凡核实不了的，标 `Verified=false` 并登记 OQ，不要写进代码。

### 2. 建 `internal/domain/refs.go`（引用图）

按 `architecture.md` §4 的位置，把引用查询从 `validation` 下沉到 `domain`：

```go
// TagIndex：标签声明索引，按来源分类
type TagSource int  // Inbound / Outbound / API / DNS / DNSServer / ReverseBridge / ReversePortal
type TagRef struct { Tag string; Source TagSource; Path string }

func BuildTagIndex(cfg *Config) TagIndex
func (t TagIndex) Declared(tag string) (TagRef, bool)
func (t TagIndex) InboundLike() []TagRef   // 可被 inboundTag 匹配的全部来源
func (t TagIndex) OutboundLike() []TagRef  // 可被 outboundTag / selector 匹配的来源
```

要点：

- **路径用 `domain.Cursor`**，与现有 `Issue.Path` 一致（`validation/model.go`）。
- `api` 内置名要显式建模：若第 1 步核实出「Xray 用固定名 `api` 注册」，则在索引里注册一个 `Source: APIBuiltin` 的条目，并把「内置名」与「用户写的 `api.tag`」区分开；不要再用 `append(tags, "api")` 这种放行写法。
- `domain` 只依赖 `jsonx`，不 import `validation`（依赖规则不变）。

### 3. `validation` 改为消费引用图

- `referenceRules()` 改为调用 `domain.BuildTagIndex`，删掉 `auxiliaryHandlerTags()` 的临时收集逻辑。
- 保持现有错误码语义不变：`reference.unknown_inbound_tag`、`unknown_outbound_tag`、`unknown_balancer_tag`、`empty_selector` 的触发条件与消息**不得改变**（OQ-26 刚补的反例是它们的守护）。
- 新增 `reference.dangling_dns_tag`（info）：对每个 `dns.servers[].tag`，若 `routing` 中没有任何规则的 `inboundTag` 引用它 → info 一条，路径指向该 server 的 `tag`。

### 4. 测试

| 测试 | 要求 |
|---|---|
| `TestTagIndexCoversAllSources` | 七类来源（inbound/outbound/api/dns/dnsServer/reverseBridge/reversePortal）各有一个标签，索引全部能找到且路径正确 |
| `TestDanglingDNSTagBothExamples` | 无 `inboundTag` 引用时出 info（OQ-26 的正反例标准同样适用）；有引用时不出 |
| `TestAPIBuiltinNameHandled` | 未声明 `api` 段但规则引用 `api` 时不误报（按第 1 步的核实结论断言） |
| `TestOfficialSamplesNoFalseReferenceIssues` | 96 个可解析官方样本逐个跑引用图，**不得产生任何 `reference.*` 问题**（误报守护） |

最后一项是本里程碑最重要的守护：官方样本是真实世界的基线，任何误报都会直接打击工具的可信度。

### 5. 文档同步

- `docs/reference.md` 登记第 1 步核实出的事实（带行号）。
- `docs/design/validation.md` §4.4 改为描述引用图，`§3` 的 `reference.dangling_dns_tag` 去掉「未实现」标注。
- `docs/architecture.md` §2/§4：`refs.go` 从「规划」变为「已实现」。
- `docs/roadmap.md` M8 状态、`CHANGELOG.md`。

## 验证

```bash
go test ./internal/domain/... -run TestTagIndex -v
go test ./internal/validation/... -run "Dangling|APIBuiltin|OfficialSamples" -v
go build ./... && go vet ./...
golangci-lint run
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
go test -cover ./internal/domain ./internal/validation
```

## 出口检查

- [ ] 第 1 步的 4 项事实已登记 `docs/reference.md` 并带行号；无法核实的已登记 OQ
- [ ] `internal/domain/refs.go` 存在，`architecture.md` §2 的职责表与实现一致
- [ ] 引用图覆盖 7 类标签来源与 3 类引用点（`inboundTag` / `outboundTag` / `balancerTag`）
- [ ] `reference.dangling_dns_tag` 有正反例测试
- [ ] 96 个可解析官方样本在引用图下**零误报**
- [ ] 既有 `reference.*` 错误码语义与消息未变（OQ-26 的反例测试仍全绿）
- [ ] `go test -race ./...` 全绿，`validation` 覆盖率 ≥ 80.6%、`domain` ≥ 55%

## 不做

- 不做 DNS 单栈 `queryStrategy` 组合校验（OQ-20 已裁决不做）
- 不改路由规则的其他校验（`target_conflict`、`fallbackTag` 等保持现状）
- 不展开 `vnext`/`servers` 旧形态（OQ-22 已关闭为一键迁移）
- 不实现字段级 `since`/`until`（V-5 保持现状）

## 风险

- **误报风险最高**。96 样本零误报的守护必须先跑起来，再谈补规则。
- 引用图下沉到 `domain` 会动 `validation` 的核心路径，需保证 OQ-26 的反例测试全程绿灯（它们是语义回归的护栏）。

## 完成后

- 更新 `docs/roadmap.md` M8 状态（逐条附证据）、`CHANGELOG.md`
- 关闭 OQ-19（写结论与日期），删除本文件
