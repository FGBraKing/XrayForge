# 详细设计：配置规范（Configuration Spec）

> 上位文档：[architecture.md](../architecture.md)。模型机制见 [domain-model.md](./domain-model.md)，编解码见 [serialization.md](./serialization.md)。
> 本文是 **26.11.9 单一版本** 的规范清单。决策见 [ADR-0003](../adr/0003-single-version-alignment.md)，版本策略见 [version-compatibility.md](../version-compatibility.md)。
> 事实出处与已核实索引见 [reference.md](../reference.md)。

## 1. 规范的来源与规则

| 来源 | 用途 | 可信度 |
|---|---|---|
| `infra/conf/*.go` 中各结构体的 `json:"..."` 标签 | 键名、字段存在性 | 最高，直接事实 |
| 同文件的 `Build()` 与构造函数 | 必填性、条件依赖、默认值 | 最高 |
| `core/*.proto` 及 `infra/conf` 的 loader（如 `inboundConfigLoader`） | 协议名、枚举取值 | 最高 |
| `Xray-examples` 与 `infra/conf/*_test.go` | 取值形态的实际用法 | 高 |
| 官方文档（xtls.github.io） | 语义解释、字段用途 | 中，仅用于说明文字 |

规则：

1. 键名只认源码标签，不认文档。
2. 每个字段的 `Required`、取值约束、默认值必须指向具体的源码位置，否则 `Verified=false`。
3. 未核实的字段可以存在于模型中，但其约束不参与校验。
4. 不从示例反推规则；示例只能作为「这样写是合法的」的正例。
5. **键名匹配不区分大小写**（Go `encoding/json` 语义 **[已核实]**）：规范拼写以源码 tag 为准，但用户可能写任意大小写（官方示例写 `loglevel`，源码是 `logLevel`）。声明表必须能匹配并记住原始拼写，见 [ADR-0005](../adr/0005-jsonc-ordered-value-tree.md)。
6. `Source` 写成相对 `reference/Xray-core/` 的路径加行号（如 `infra/conf/xray.go:463`），且该版本与获取日期记录在 [reference.md](../reference.md)。

## 2. 已核实的清单

以下均为 **[已核实]**。

### 2.1 协议名

| 入站协议名 | 首版范围 | 对应结构体 |
|---|---|---|
| `socks` | 表单 | `SocksServerConfig` |
| `http` | 表单 | `HTTPServerConfig` |
| `vless` | 表单 | `VLessInboundConfig` |
| `vmess` | 表单 | `VMessInboundConfig` |
| `trojan` | 表单 | `TrojanServerConfig` |
| `shadowsocks` | 表单 | `ShadowsocksServerConfig` |
| `dokodemo-door` | 表单 | `DokodemoConfig` |
| `mixed` | 透传（优先转表单） | 复用 `SocksServerConfig` |
| `tunnel` | 透传（优先转表单） | `dokodemo-door` 的别名，复用 `DokodemoConfig` |
| `wireguard`、`hysteria`、`masque`、`tun` | 透传 | 对应 `*ServerConfig` |

| 出站协议名 | 首版范围 | 对应结构体 |
|---|---|---|
| `freedom` | 表单 | `FreedomConfig` |
| `blackhole` | 表单 | `BlackholeConfig` |
| `socks` | 表单 | `SocksClientConfig` |
| `http` | 表单 | `HTTPClientConfig` |
| `vless` | 表单 | `VLessOutboundConfig` |
| `vmess` | 表单 | `VMessOutboundConfig` |
| `trojan` | 表单 | `TrojanClientConfig` |
| `shadowsocks` | 表单 | `ShadowsocksClientConfig` |
| `direct` | 透传（优先转表单） | `freedom` 的别名 |
| `block` | 透传（优先转表单） | `blackhole` 的别名 |
| `loopback`、`dns`、`wireguard`、`hysteria`、`masque` | 透传 | 对应 `*ClientConfig` |

**别名规则与优先级**：别名是两个独立的协议名，共用同一结构体。确认 `FreedomConfig` / `BlackholeConfig` / `SocksServerConfig` / `DokodemoConfig` 的行为不依赖协议名之后，别名协议应与正名同等对待。

> 修订说明：别名协议原计划「确认前只做透传」。但 `direct` / `block` 是实际配置里最常见的写法（官方示例即用 `"protocol": "freedom"` + `"tag": "direct"` 这类组合，`block` 同理），把它们留作透传等于首版无法编辑最常见的配置。因此把「确认别名与结构体无关」列入 M1 首批（M1-14），确认后直接支持。

### 2.2 顶层段与条目字段

见 [spec.md §2](../spec.md) 与 [reference.md §3.5](../reference.md)，本文不重复。模型清单见 [domain-model.md §9](./domain-model.md)。

### 2.3 已确认键名的段

| 段 | 已确认的键 |
|---|---|
| `log` | `access`、`error`、`logLevel`、`dnsLog`、`maskAddress` |
| `policy.levels[]` | `handshake`、`connIdle`、`uplinkOnly`、`downlinkOnly`、`statsUserUplink`、`statsUserDownlink`、`statsUserOnline`、`bufferSize` |
| `policy.system` | `statsInboundUplink`、`statsInboundDownlink`、`statsOutboundUplink`、`statsOutboundDownlink`，其余见 M1-15 |
| `policy` 顶层 | `levels`、`system` |
| `routing` | `rules`、`domainStrategy`、`balancers`、`script` |
| `routing.rules[]` | `domain`、`domains`、`ip`、`port`、`network`、`sourceIP`、`source`、`sourcePort`、`user`、`vlessRoute`、`inboundTag`、`protocol`、`attrs`、`localIP`、`localPort`、`process`、`localOS`、`webhook`、`outboundTag`、`balancerTag`、`ruleTag` |
| `routing.balancers[]` | `tag`、`selector`、`strategy`、`fallbackTag` |
| `dns` | `servers`、`script`、`hosts`、`clientIp`、`tag`、`queryStrategy`、`disableCache`、`serveStale`，其余见 M1-15 |
| `dns.servers[]` | `address`、`port`、`domains`、`expectedIPs`、`expectIPs`、`queryStrategy`、`skipFallback`、`clientIp`、`tag`、`timeoutMs`、`disableCache`、`serveStale`、`serveExpiredTTL`、`finalQuery`、`unexpectedIPs` |

`expectedIPs` / `expectIPs` 两个键同时存在于结构体，哪个是现行写法见 M1-15。

### 2.4 已移除的顶层段

| 段 | 触发条件 | 替代 |
|---|---|---|
| `transport` | 值为**非空对象**（`{}` 与 `null` 不触发） | 入站/出站的 `streamSettings` |
| `reverse` | 值**不是 `null`**（`{}` 会触发） | VLESS Reverse Proxy |

两者都会让 Xray 启动失败，模型把它们放进 `extra` 并由校验报 `structure.removed_section`（error）。**触发条件不对称，测试用例必须分别覆盖。**

### 2.5 配置读取

- 本地文件接受 `//`、`/* */`、`#` 注释；扩展名 `.json` 与 `.jsonc` 都判为 JSON。
- 不接受尾逗号、不接受单引号字符串。
- 官方示例库 98 个配置文件全部是 `.jsonc`。

## 3. 待核实清单（M1 工作内容）

以下各项只有「存在」，没有「约束」。M1 逐项补齐后才能打开对应字段的校验。

| 编号 | 范围 | 需要核实的内容 |
|---|---|---|
| M1-1 | 入站表单的 7 个协议的 `settings` | 每个字段：类型、必填、默认值、条件依赖、敏感标记 |
| M1-2 | 出站表单的 8 个协议的 `settings` | 同上 |
| M1-3 | `streamSettings` | `network` 取值、`security` 取值、各 `*Settings` 子结构的键 |
| M1-4 | `sniffing` | 全部键、`destOverride` 取值 |
| M1-5 | `mux`、`proxySettings` | 全部键 |
| M1-6 | 通用值类型的合法形态 | `PortList`、`Address`、`StringList`、`NetworkList`、`Duration` |
| M1-7 | `log.logLevel`、`dns.queryStrategy`、`routing.domainStrategy` | 枚举取值 |
| M1-8 | 标签规则 | 入站/出站是否必须有 `tag`、重复标签的处理、无匹配规则时的默认出站 |
| M1-9 | `Config.Build()` 中的全部前置校验 | 这是「语义校验」规则的直接来源 |
| M1-10 | 凭据字段清单 | 所有 `id`、`password`、`privateKey`、`psk` 之类的字段名 |
| M1-11 | `api`、`stats` 段 | 全部键 |
| M1-12 | 数字形态 | Xray 是否对整数与浮点有区分要求（对应 [serialization.md](./serialization.md) D-1） |
| M1-13 | 证书文件 | `certificateFile` 是否在 Build 阶段读取（对应 [xray-integration.md](./xray-integration.md) §5 的未实测项） |
| M1-14 | 别名协议 | `direct` / `block` / `tunnel` / `mixed` 是否与结构体行为无关（**优先**，见 §2.1） |
| M1-15 | 段级字段约束 | `log` / `policy` / `dns` / `routing` 各段的字段级约束：必填、取值范围、默认值、条件依赖（§2.3 目前只确认了键名） |

## 4. M1 的工作方法

1. 可选：先用 `tools/specgen` 生成键名与类型的草稿（[ADR-0007](../adr/0007-specgen-dev-tool.md)），**人工核对后**才采纳；草稿不等于已核实。
2. 以 §2 的清单为索引，逐结构体阅读 `infra/conf/<段>.go`：先看结构体标签，再看 `Build()`。
3. 每核实一个字段，在声明表的 `FieldSpec` 上补 `Source`、`Required`、约束，并置 `Verified=true`。
4. 每个协议至少配一个来自 `Xray-examples`（`.jsonc`）或 `*_test.go` 的正例样本，进入 `internal/serialization/testdata/configs/`。
5. 约束有疑问的字段保持 `Verified=false`，并在 §3 记录原因，不猜。
6. 每完成一段，跑该段的往返测试与字段校验测试。

## 5. 版本策略

模型、校验、规范清单只对应 26.11.9；检测到其他版本时的降级规则与升级流程统一见 [version-compatibility.md](../version-compatibility.md)，本文不重复。
