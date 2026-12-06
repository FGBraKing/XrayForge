# 详细设计：配置规范（Configuration Spec）

> 上位文档：[architecture.md](../architecture.md)。模型机制见 [domain-model.md](./domain-model.md)。
> 本文是 **26.11.9 单一版本** 的规范清单。决策见 [ADR-0003](../adr/0003-single-version-alignment.md)。

## 1. 规范的来源与规则

| 来源 | 用途 | 可信度 |
|---|---|---|
| `Xray-core/infra/conf/*.go` 中各结构体的 `json:"..."` 标签 | 键名、字段存在性 | 最高，直接事实 |
| 同文件的 `Build()` 与构造函数 | 必填性、条件依赖、默认值 | 最高 |
| `core/*.proto` 及 `infra/conf` 的 loader（如 `inboundConfigLoader`） | 协议名、枚举取值 | 最高 |
| Xray-examples 与 `infra/conf/*_test.go` | 取值形态的实际用法 | 高 |
| 官方文档（xtls.github.io） | 语义解释、字段用途 | 中，仅用于说明文字 |

规则：

1. 键名只认源码标签，不认文档。
2. 每个字段的 `required`、取值约束、默认值必须指向具体的源码位置，否则 `verified=False`。
3. 未核实的字段可以存在于模型中，但其约束不参与校验。
4. 不从示例反推规则；示例只能作为「这样写是合法的」的正例。

## 2. 已核实的清单

以下均为 **[已核实]**，出处 `Xray-core/infra/conf/`。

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
| `mixed` | 透传 | 复用 `SocksServerConfig` |
| `tunnel` | 透传 | `dokodemo-door` 的别名，复用 `DokodemoConfig` |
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
| `direct` | 透传 | `freedom` 的别名 |
| `block` | 透传 | `blackhole` 的别名 |
| `loopback`、`dns`、`wireguard`、`hysteria`、`masque` | 透传 | 对应 `*ClientConfig` |

别名规则：别名是两个独立的协议名，共用同一结构体。首版表单是否把别名协议也当作可编辑，取决于 M1 确认 `FreedomConfig`/`BlackholeConfig` 不依赖协议名；确认前别名协议只做透传。

### 2.2 顶层段与条目字段

见 [spec.md §2](../spec.md)，本文不重复。模型清单见 [domain-model.md §5](./domain-model.md)。

### 2.3 已确认键名的段

| 段 | 已确认的键 |
|---|---|
| `log` | `access`、`error`、`logLevel`、`dnsLog`、`maskAddress` |
| `policy.levels[]` | `handshake`、`connIdle`、`uplinkOnly`、`downlinkOnly`、`statsUserUplink`、`statsUserDownlink`、`statsUserOnline`、`bufferSize` |
| `policy.system` | `statsInboundUplink`、`statsInboundDownlink`、`statsOutboundUplink`、`statsOutboundDownlink`，其余 **[待核实]** |
| `policy` 顶层 | `levels`、`system` |
| `routing` | `rules`、`domainStrategy`、`balancers`、`script` |
| `routing.rules[]` | `domain`、`domains`、`ip`、`port`、`network`、`sourceIP`、`source`、`sourcePort`、`user`、`vlessRoute`、`inboundTag`、`protocol`、`attrs`、`localIP`、`localPort`、`process`、`localOS`、`webhook`、`outboundTag`、`balancerTag`、`ruleTag` |
| `routing.balancers[]` | `tag`、`selector`、`strategy`、`fallbackTag` |
| `dns` | `servers`、`script`、`hosts`、`clientIp`、`tag`、`queryStrategy`、`disableCache`、`serveStale`，其余 **[待核实]** |
| `dns.servers[]` | `address`、`port`、`domains`、`expectedIPs`、`expectIPs`、`queryStrategy`、`skipFallback`、`clientIp`、`tag`、`timeoutMs`、`disableCache`、`serveStale`、`serveExpiredTTL`、`finalQuery`、`unexpectedIPs` |

`expectedIPs` / `expectIPs` 两个键同时存在于结构体，哪个是现行写法 **[待核实]**。

## 3. 待核实清单（M1 工作内容）

以下各项只有「存在」，没有「约束」。M1 逐项补齐后才能打开对应字段的校验。

| 编号 | 范围 | 需要核实的内容 |
|---|---|---|
| M1-1 | 入站表单的 7 个协议的 `settings` | 每个字段：类型、必填、默认值、条件依赖、敏感标记 |
| M1-2 | 出站表单的 8 个协议的 `settings` | 同上 |
| M1-3 | `streamSettings` | `network` 取值、`security` 取值、各 `*Settings` 子结构的键 |
| M1-4 | `sniffing` | 全部键、`destOverride` 取值 |
| M1-5 | `mux`、`proxySettings` | 全部键 |
| M1-6 | 通用值类型的合法形态 | `PortList`、`Address`、`StringList`、`NetworkList` |
| M1-7 | `log.logLevel`、`dns.queryStrategy`、`routing.domainStrategy` | 枚举取值 |
| M1-8 | 标签规则 | 入站/出站是否必须有 `tag`、重复标签的处理、无匹配规则时的默认出站 |
| M1-9 | `Config.Build()` 中的全部前置校验 | 这是「语义校验」规则的直接来源 |
| M1-10 | 凭据字段清单 | 所有 `id`、`password`、`privateKey`、`psk` 之类的字段名 |
| M1-11 | `api`、`stats` 段 | 全部键 |
| M1-12 | JSON 读取器 | 注释、尾逗号、数字形态（对应 domain-model 的 D-1、D-2） |
| M1-13 | `run -test` 的运行时依赖 | 是否读取 geo 资产、是否占用端口 |

## 4. M1 的工作方法

1. 以 §2 的清单为索引，逐结构体阅读 `infra/conf/<段>.go`：先看结构体标签，再看 `Build()`。
2. 每核实一个字段，在模型的 `Field(...)` 声明上补 `source`、`required`、约束，并置 `verified=True`。
3. 每个协议至少配一个来自 `Xray-examples` 或 `*_test.go` 的正例样本，进入 `tests/fixtures/configs/`。
4. 约束有疑问的字段保持 `verified=False`，并在本文 §3 记录原因，不猜。
5. 每完成一段，跑该段的往返测试与字段校验测试。

## 5. 版本策略

- 模型、校验、规范清单只对应 26.11.9。
- 检测到其他版本时只提示，不阻止。
- 升级对齐版本时的工作是：重新执行 §4，对比差异，更新 `since`/`until`。首版不提供自动化工具。
