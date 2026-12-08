# 出处守护测试与出处语义分层（OQ-25）

> 临时计划，不纳入文档体系。实施完成后删除本文件。
> 对应问题：OQ-25；验收评审 D-01 / D-02 / D-03。
> 依据：`docs/design/config-spec.md` §1（出处写法）、`docs/reference.md` §4（引用规范「相对路径 + 行号」）、`docs/development/go-style.md`。

## 目标

让「出处可复现」从**人工约定**变成**构建期约束**：任何 `Source` 行号漂移、指向非键定义、缺行号的情况都会让测试失败，而不是等到下次评审才发现。

同时把 `Source` 目前混用的两种语义拆开——「键名出处」（必须指向含 `json` tag 的行）与「约束出处」（可指向 `Build()` 校验逻辑）。

## 背景事实（评审实测，2026-12-08）

`internal/domain/{config,segments,settings}.go` 共 **213 个字段**：

| 类别 | 条数 | 说明 |
|---|---|---|
| 首行即命中上游 `json` tag | 166 | 合格 |
| 行号偏移 1 ~ 3 行 | 7 | 见 §2 表，全部要修 |
| 指向段结构体或 `Build()` 约束逻辑 | 14 | 见 §3 表，需分语义 |
| 无行号粗引用 | 9 | `inbounds`/`outbounds`/`listen`/`port`/`protocol`×2/`settings`×2/`streamSettings` |
| 协议分派槽位，无 `Source` | 17 | `InboundSettings` 8 个 + `OutboundSettings` 9 个，非 JSON 键 |
| 引用文件不存在 / 凭空出处 | **0** | — |

声明表结构见 `internal/domain/spec.go:32` 的 `FieldSpec`（现有字段：`Name`、`GoName`、`Shape`、`Required`、`Enum`/`EnumFold`/`EnumFallback`/`RemovedEnum`、`Min`/`Max`/`Pattern`、`Condition`、`Secret`、`Since`/`Until`、`Source`、`Verified`、`Default`）。

## 步骤

### 1. 先写守护测试（红）

新增 `internal/domain/source_test.go`：

- 遍历所有已注册 `TypeSpec` 的 `Fields()`，对每个非空 `Source` 解析出「文件 + 行号集合」。
- 打开 `reference/Xray-core/<file>` 对应行，断言该行**包含该字段的 `json` tag**（同时容忍驼峰与下划线拼写；比对 tag 时忽略 `,omitempty` 等选项）。
- `Source` 无行号 → **直接失败**，不允许粗引用。
- 逐条失败信息要打印：字段名、`Source`、该行实际内容，方便定位。
- `reference/Xray-core` 不存在时 `t.Skip`（与 `internal/jsonx/scanner_test.go:168` 同样处理，保持无 `reference/` 也能跑）。
- 表驱动写法，失败要能一眼看出是哪一条。

**这一步必须先跑出失败**，否则后面的修正无法证明有效。

### 2. 出处语义分层

`FieldSpec` 增加字段（`internal/domain/spec.go`）：

```go
Source           string // 键名出处：必须指向含 json tag 的行
ConstraintSource string // 约束出处：可指向 Build() 等校验逻辑，含语义说明
```

迁移规则：

- 现有 `Source` 若指向键定义 → 保持在 `Source`。
- 若指向 `Build()` / 结构体定义 → 移到 `ConstraintSource`，并在 `Source` 补上真正的键定义行号。
- 两者都有 → 分别填写，不再混在一行。
- 守护测试只约束 `Source`；`ConstraintSource` 只校验「文件存在 + 行号在范围内」，不要求含 `json` tag。

> 取舍说明：不改成「统一写法 `键名出处；约束见 xxx:行`」，因为解析字符串更脆弱；拆字段后 `GoName`/`Shape` 那样的结构化约束能被测试直接消费。

### 3. 修正已知偏差

**3a. 行号偏移（7 条，全部要改对）**

| 字段 | 现 `Source` | 问题 | 应指向 |
|---|---|---|---|
| `tag`（入站） | `infra/conf/xray.go:112` | 112 是 `json:"port"` | 115（`InboundDetourConfig.Tag`） |
| `sniffing` | `infra/conf/xray.go:114` | 114 是 `settings` | 117（`SniffingConfig`） |
| `tag`（出站） | `infra/conf/xray.go:207` | 207 是 `settings` | 206（`OutboundDetourConfig.Tag`） |
| `level` | `infra/conf/common.go:280-283` | 偏移 2 行 | 按实际行号重取 |
| `email` | `infra/conf/common.go:280-283` | 偏移 1 行 | 按实际行号重取 |

> 表中行号以实施时的实际源码为准；上表是评审时的实测值，`reference/Xray-core` 若有变化以守护测试报出的位置为准。

**3b. 无行号粗引用（9 条）补行号**：`inbounds`、`outbounds` 取 `XrayConfig` 结构体行；`listen`、`port`、`protocol`、`settings`、`streamSettings`、`tag`、`sniffing` 取 `InboundDetourConfig` / `OutboundDetourConfig` 行。

**3c. 语义混用（14 条）迁到 `ConstraintSource` 并补 `Source`**：

| 字段 | 现指向 | 性质 |
|---|---|---|
| `api`、`routing`、`dns`、`policy` | 各段结构体定义 | 补顶层键的 `Source`，结构体定义作 `ConstraintSource` |
| `stats` | `StatsConfig struct{}` | 保留为 `ConstraintSource`（空对象语义），补顶层键 `Source` |
| `security` | `transport_internet.go` REALITY 分支 | 补 `json:"security"` 的 `Source`，分支逻辑作约束 |
| `id`、`flow`、`encryption`、`reverse`、`testseed` | `vless.go` 的 `Build()` | 补键定义 `Source`，`Build()` 逻辑作约束（含「入站禁填」等语义） |
| `method`、`password`（shadowsocks 两处 `method`） | `Build()` / `cipherFromString` | 补键定义 `Source`，分支条件作约束 |

**3d. 17 个协议分派槽位**（`vless`/`socks`/`http`/`trojan`/`dokodemo`/`vmess`/`shadowsocks`/`freedom`/`blackhole`/`raw`）：它们是 Go 侧的 settings 分派键，不是 JSON 键。加 `Kind` 或注释标注「非 JSON 键」，并让守护测试跳过它们（跳过要有显式判断，不要靠「无 Source」隐式跳过）。

### 4. 同步文档

- `docs/design/config-spec.md` §1 的出处写法：补「`Source` 指键定义行、`ConstraintSource` 指约束逻辑」的规则。
- `docs/design/domain-model.md` 的 `FieldSpec` 说明同步新字段。
- **不改** `docs/reference.md` §4 的引用格式（相对路径 + 行号仍是对的）。

## 验证

```bash
go test ./internal/domain/... -run TestSource -v
go build ./... && go vet ./...
golangci-lint run
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
```

## 出口检查

- [ ] 守护测试存在，且对「行号偏移」「无行号」「指向非键定义」三类都能判失败（用内联样例自检，参照 `internal/arch/arch_test.go:94` 的自检用例写法）
- [ ] 全部 `Source` 通过守护测试；`ConstraintSource` 各条文件与行号有效
- [ ] 213 个字段中：有出处的全部含行号，无出处的只剩标注为「非 JSON 键」的分派槽位
- [ ] `go test -race ./...` 全绿，覆盖率不低于当前值（`domain` ≥ 55%）

## 不做

- 不改任何校验规则、不改编解码行为（本计划只动声明表与文档）
- 不展开「子结构未展开」的字段（那是 OQ-12 的按需展开，另说）
- 不为 `verified=false` 的字段补约束

## 完成后

- 更新 `docs/roadmap.md` 「当前状态」与 `CHANGELOG.md`
- 关闭 OQ-25（写结论与日期），删除本文件
