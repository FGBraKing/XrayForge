# 详细设计：配置规范（Configuration Spec）

> 上位文档：[architecture.md](../architecture.md)。模型机制见 [domain-model.md](./domain-model.md)，编解码见 [serialization.md](./serialization.md)。
> 本文是 **26.12.22 单一版本** 的规范清单。决策见 [ADR-0003](../adr/0003-single-version-alignment.md)，版本策略见 [version-compatibility.md](../version-compatibility.md)。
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
6. `Source` 写成相对对应版本源码快照的路径加行号（如对齐版本 26.11.9 的 `infra/conf/xray.go:454`），目录名不作为契约；版本与获取日期记录在 [reference.md](../reference.md)。`Source` **只指键定义行**（该行含 `json:"..."` tag），必须有行号，不允许粗引用；`Build()` / 结构体定义等约束逻辑另写 `ConstraintSource`（同样相对路径 + 行号，可附语义说明）。协议分派槽位是 Go 侧 settings 选择键、非 JSON 键，标 `Kind: FieldKindDispatch` 且不填出处。`internal/domain/source_test.go` 在构建期守护这三条规则。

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

`expectedIPs` 与 `expectIPs` **均仍被接受**（`dns.go:26-27`）：先使用 `expectedIPs`，为空时回退到 `expectIPs`（`dns.go:97-99`）；新配置应写 `expectedIPs`，工具保留两个原始键，不做静默改名。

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

> 2026-12-07：M1 已完成 M1-1/2/3/4/5/6/7/8/14 的核心链路核实并落入 `internal/domain` 声明表；M1-9/12 完成首轮。
> vless / vmess 的 `users` / `clients` 用户结构已在 M7 收尾补充核实（见下方 M1-1），用于 P0 协议表单补齐。
> 2026-12-09：按 [ADR-0010](../adr/0010-full-field-spec-verification.md) 以 B1～B6 六个独立批次完成全量核实，原列在本节的子结构均已对照当时源码核实并写入声明表 `ConstraintSource`，DEBT-04 已偿还。2026-12-24 随对齐版本升级至 26.12.22 复核了受影响的行号与 `multiplex` 键名（差异见 [reference.md](../reference.md) §1.1）；geosite/geoip 数据文件内部语义不在源码内，仍由原生校验兜底——这是核实结论，不是未核实项。
> 2026-12-11：已核实的键补齐**值规则**（形态 / 枚举 / 范围 / 命名 Pattern）与**互斥关系**，使「哪些键值合法、哪些键不能同时出现」可在界面直接判定；规则口径见 [validation.md](./validation.md) §4.2。取值形态与互斥关系同样只认源码。

| 编号 | 范围 | 状态与结论 |
|---|---|---|
| M1-1 | 入站表单协议 `settings` | **P0 顶层字段已核实**：socks/mixed、http、vless、vmess、trojan、shadowsocks、dokodemo/tunnel 的顶层键见 `domain/settings.go`、`domain/config.go`，Source 精确到行。**已核实 vless/vmess 的 `users`/`clients` 用户结构**（共用 `infra/conf/common.go:280-283` 的 `email`/`level`）：VLESS 每个元素解成 `protocol.User` + `vless.Account`（`id` 必填且为 UUID、`flow` 仅 `""`/`xtls-rprx-vision`、`encryption` 入站禁填、`reverse`/`testseed` 见 `infra/conf/vless.go:33-100` 与 `proxy/vless/account.pb.go:77-92`）；VMess 每个元素解成 `protocol.User` + `VMessAccount`（`id` 必填 UUID、`security` 默认 auto、`experiments` 见 `infra/conf/vmess.go:18-22,57-97`）；两者 `clients` 非 `null` 时覆盖 `users`（`vless.go:46-48`、`vmess.go:73-75`）。**2026-12-09 B1 已核实原四处 `Verified=false`**：VLESS 用户 `reverse` 子结构为 `tag` + `sniffing`（`proxy/vless/account.pb.go:27-28`），`tag` 必填且入站禁止 `sniffing`（`infra/conf/vless.go:88-95`）；`testseed` 为 `uint32` 数组，用户侧少于 4 项时回退入站值（`infra/conf/vless.go:39,80-82`）；入站 `fallbacks` 元素含 `name`/`alpn`/`path`/`type`/`dest`/`xver` 六键（`infra/conf/vless.go:24-31`，`dest` 为原始 JSON、`xver` 为 uint64）。四处已置 `Verified=true` 并补 `ConstraintSource`，值仍按 Raw 原样保留以维持无损；守护 `TestAllJSONFieldsVerified` / `TestVLESSRemainderSubstructuresRoundTrip` 通过。**2026-12-09 B6 已核实**：trojan 入站 Build 直接构造 Account、不检查空密码（`trojan.go:85-107`），故不设必填；同批核实 trojan `fallbacks` 与 VLESS 同构 |
| M1-2 | 出站表单协议 `settings` | **P0 顶层字段已核实**：socks、http、vless、vmess、trojan、shadowsocks、freedom/direct、blackhole/block。**2026-12-09 B2 已核实出站剩余 Raw 子结构**：VLESS `multiplex` 在 26.12.22 为 `maxInnerConns` / `xudpMaxInnerConns`（int16、非负）、`maxReuseTimes` / `xudpMaxReuseTimes`（int32、非负，0 时归一化为 1024）与 `xudpProxyUDP443`（`reject`/`allow`/`skip`，空默认 `reject`，双 0 时不启用，见 `infra/conf/vless.go:198-221`、`proxy/vless/account.go:77-98`；26.11.9 的 `concurrency` / `xudpConcurrency` 已更名）；`reverse` 为 `tag`（必填）与可选 `sniffing`（`infra/conf/vless.go:223-226,228-242`）；`testseed` 为 uint32 数组。freedom `fragment` 四键（`packets` / `length` / `interval` / `maxSplit`，取值为整数或 `"a-b"` 的 `Int32Range`）；`noise` 在 `Build()` 中直接报已移除，应改用 `noises`；`noises` 元素的 `type` 取 `rand`/`str`/`hex`/`base64`、`applyTo` 取 `ip`/`ipv4`/`ipv6`（大小写不敏感）；`ipsBlocked` 为 `StringList`，已移除并迁移到 `firewall`，`Build()` 仅告警；`firewall` 与 `finalRules` 共用 `FreedomFirewallConfig`（`action` 取 `allow`/`block`，键含 `network`/`port`/`ip`/`delay`/`logLevel`/`reply`/`blockDelay`），后者是废弃别名且仅在 `firewall` 为空时接管。值仍按 Raw 原样保留，未转成局部校验的事实由原生校验兜底；守护 `TestVLESSOutboundAndFreedomSubstructureFacts` / `TestVLESSOutboundAndFreedomSubstructuresRoundTrip`。**不提供旧 `vnext` / `servers` 列表控件，改为一键迁移（CB-22 / ADR-0008）**：`infra/conf/vmess.go:105-114` 等出站结构体只有扁平键；本机 26.12.22 二进制已按迁移提示彻底拒绝数字端口旧形态（26.11.9 曾兼容），源码无对应字段。导入含这些键的配置仍由 `extra` 原样保留，按 `e` 可查看/编辑；用户在出站表单按 `Ctrl+K` 显式迁移为扁平键，不伪装旧形态为已支持 |
| M1-3 | `streamSettings` | **顶层键与 network/security 已核实**（`transport_internet.go:18-71,94-134`）。**2026-12-09 B3 已核实安全类子结构**：`tlsSettings` 19 键（`transport_security.go:300-320`，`allowInsecure` 已移除、`fingerprint` 仅已知值或 `unsafe`、`pinnedPeerCertSha256` 为逗号分隔的 32 字节 hex），`realitySettings` 22 键（同文件 `:27-52`，`target` 优先于 `dest`、`xver` 仅 0/1/2、`shortIds` 每项≤16 个 hex 字符），`sockopt` 20 键（`transport_sockopt.go:45-66`，`tcpFastOpen` 接受布尔或整数、`domainStrategy` / `addressPortStrategy` 有枚举约束、`happyEyeballs` 默认 `interleave=1` / `maxConcurrentTry=4`）。值仍按 Raw 原样保留；`TestStreamSettingsSecuritySubstructureFacts` / `TestStreamSettingsSecuritySubstructuresRoundTrip` 通过。**2026-12-09 B4 已核实 11 处传输类子结构**：`rawSettings` / `tcpSettings` 共用 `TCPConfig`（`header` / `acceptProxyProtocol`）；`xhttpSettings` / `splithttpSettings` 共用 `SplitHTTPConfig`（30 键，`mode` 取 `auto`/`packet-up`/`stream-up`/`stream-one`，含 `xmux` 6 键与 `extra` 覆盖）；`kcpSettings` 8 键（`mtu`≥21、`tti` 10..1000）；`grpcSettings` 8 键（`idle_timeout` 等下划线键）；`wsSettings` 5 键（`headers` 中的 `host` 已废弃）；`httpupgradeSettings` 4 键（`headers` 含 `host` 直接报错）；`hysteriaSettings` 4 键（`version` 必须为 2、`udpIdleTimeout` 0 或 2..600）；`masqueSettings` 7 键（`warp` 与 `user`/`pass` 互斥）；`xdriveSettings` 14 键（`service` 枚举与 `s3` 4 键对象）。出处与约束见 `transport_method.go` 各结构体；`TestStreamSettingsTransportSubstructureFacts` / `TestStreamSettingsTransportSubstructuresRoundTrip` 通过。至此 `streamSettings` 全部 `*Settings` 已核实 |
| M1-4 | `sniffing` | **已核实并落地**：6 个键与 `destOverride` 取值（`xray.go:63-87`），未知协议报 `field.enum`；**2026-12-09 B5 已核实 geodata 规则语法**：`domainsExcluded` 按 `common/geodata/rule_parser.go:161-190` 的域名规则解析（`xray.go:90-93` 默认子串匹配，支持 `geosite:` / `ext:` 与 `!` 取反）；`ipsExcluded` 按同文件 `:16-48` 的 IP 规则解析（`xray.go:95-98`，支持 `geoip:` / `ext-ip:` 与 `!` 取反）。规则内容语义仍交由原生校验；`TestGeodataAndSegmentSubstructureFacts` / `TestGeodataAndSegmentSubstructuresRoundTrip` 通过 |
| M1-5 | `mux`、`proxySettings` | **已核实顶层事实**：出站 `mux` 是已废弃且被忽略的原始字段（`xray.go:210,368-370`）；VLESS 现行 multiplex 位于 `settings.multiplex`（`vless.go:198-221`）。**2026-12-09 B6 已核实**：出站 `proxySettings` 在 `xray.go:303-306` 直接报已移除，替代为 `streamSettings.sockopt.dialerProxy`，值仍原样保留 |
| M1-6 | 通用值类型形态 | **已核实并落地**：`StringList` 接受字符串数组或逗号分隔字符串（`common.go:27-42`）；`Address` 只接受字符串，支持 `env:` 前缀（`common.go:53-65`）；`NetworkList` 同理且缺省 Build 为 TCP（`common.go:89-123`）；`PortList` 接受数字、字符串及逗号/区间，不接受数组（`common.go:246-278`）；`Duration` 只接受 Go duration 字符串（`cfgcommon/duration/duration.go:17-34`）。解析视图位于 `domain/types.go`，字段校验接入 PortList/NetworkList/Address；**2026-12-09 B6 已核实**：Duration 在 26.11.9 用于 `router_strategy.go:37,41,50,52` 的 `baselines` / `maxRTT` / `interval` / `timeout` 与 `observatory.go:15` 的 `probeInterval`；本模型无声明字段直接使用 Duration，balancer strategy 按 Raw 原样保留，故不新增字段 |
| M1-7 | 枚举 | **已核实并落地**：logLevel/queryStrategy/routing domainStrategy/vmess security/socks auth 的未知值静默回退，使用 `field.enum_fallback` warning；transport/security/freedom strategy 未知值报错，使用 `field.enum` error；`h2/h3/http/quic/xtls` 标为 `RemovedEnum` 并给迁移建议。DNS 多 server 单栈组合不做本地校验（OQ-20 已关闭，交由原生校验） |
| M1-8 | 标签规则 | **已核实并落地**：tag 可省略；非空 tag 重复报 `existing tag found`；首个出站成为默认 handler。路由无匹配或未指定目标时回退默认出站（`app/dispatcher/default.go:480-490`）；指定了不存在的 outTag 则中断连接、**不**回退默认出站（同文件 :474-479）。因此只对显式引用报 error，不做「缺少 direct 出站」类猜测 |
| M1-9 | `Config.Build()` 前置校验 | **M3 完成首轮规则**：入站端口条件、主要出站 address/port/id/password/method、VLESS decryption/encryption/flow、shadowsocks 单用户条件、routing target/script 互斥、balancer tag/strategy/selector/fallback、端口冲突均已落地并有正反例。UUID 采用上游宽松解析；`inbound.settings` 可省略。**2026-12-09 B6 收口**：用户子结构已逐项核实（trojan user 3 键与 `fallbacks` 6 键、VMess `default` 仅 `level`，P0 其余见 M1-1）；传输子结构见 M1-3，无需新增局部规则的部分由 Raw 与原生校验兜底 |
| M1-10 | 凭据字段清单 | **首轮完成**：声明表标记 socks/http `pass`、trojan/vmess/vless/shadowsocks 的 `id/password/seed`；`validation.redact` 递归扫描 settings 与 TLS/REALITY 原始值，并按键名兜底 `privateKey/publicKey/shortId(s)/mldsa65Seed/psk/apiKey/token`。M6 表单继续复用 `FieldSpec.Secret`；**2026-12-09 B6 已核实 wireguard 键集合**：`wireguard.go:59-69` 的 7 个 JSON 键（`noKernelTun` / `secretKey` / `address` / `peers` / `mtu` / `reserved` / `remoteDNS`），peer 7 键（同文件 `:17-26`），`secretKey` 经 `ParseWireGuardKey` 校验；该协议仍按透传由 `extra` 与通用键名兜底 |
| M1-11 | `api`、`stats` 段 | **已核实**：api 为 `tag/listen/services`，tag 必填（`api.go:16-25`）；`stats` 是空结构 `{}`（`xray.go:433-438`），保留原样。`metrics` 另有 `tag/listen`，至少一项非空（`metrics.go:8-20`） |
| M1-12 | 数字形态 | **已核实并落地**：Go 结构使用 `uint16/uint32/int16` 等整数反序列化；浮点/指数不能作为整型字段。反射写入前以原始字面量复核目标位宽，溢出报 `field.range`，不会被静默截断。PortList 的数字/字符串边界例外见 validation.md §4.2 |
| M1-13 | 证书文件 | **执行时机：M4**。已提前实测确认会读取，见 OQ-9 与 [xray-integration.md](./xray-integration.md) §5；M4 补自动化回归 |
| M1-14 | 别名协议 | **已核实**：loader 中 `mixed → SocksServerConfig`、`tunnel → DokodemoConfig`、`direct → FreedomConfig`、`block → BlackholeConfig`（`xray.go:28-60`），Build 不依赖协议名字符串；编解码按同一结构处理，协议名原样保留 |
| M1-15 | 段级字段约束 | **M3 完成可执行部分**：log/api/dns/routing 顶层与 policy.system 走声明驱动；dns servers、routing rules/balancers 以 Raw 扫描 address/clientIp/queryStrategy、target、tag、selector、strategy、fallbackTag；`expectedIPs` 优先/`expectIPs` 回退仅记录，不额外告警。**2026-12-09 B5 已核实 DNS hosts 与 routing 匹配条件**：`dns.hosts` 为对象（`dns.go:248-270`），键按 `ParseDomainRule(Domain_Full)` 解析，值为单个地址或地址数组（`:180-214`），非对象报 `invalid DNS hosts`；`routing.rules[]` 为 `RawFieldRule` 22 键（`router.go:127-160`），`outboundTag` 优先于 `balancerTag`（都空报错，`:167-180`），`domains` 覆盖 `domain`（`:182-196`），`sourceIP` 为空时回退 `source`（`:214-216`）。**2026-12-09 B6 已核实 policy levels**：`policy.go:7-16,73-88` 的 8 键 Policy 对象、数字字符串键、`null` 值跳过；balancer `strategy` 的 Duration 字段见 M1-6。geosite/geoip 文件内部语义仍未展开，由原生校验兜底；`TestGeodataAndSegmentSubstructureFacts` / `TestGeodataAndSegmentSubstructuresRoundTrip` 通过 |

## 4. M1 的工作方法

1. 可选：先用 `tools/specgen` 生成键名与类型的草稿（[ADR-0007](../adr/0007-specgen-dev-tool.md)），**人工核对后**才采纳；草稿不等于已核实。
2. 以 §2 的清单为索引，逐结构体阅读 `infra/conf/<段>.go`：先看结构体标签，再看 `Build()`。
3. 每核实一个字段，在声明表的 `FieldSpec` 上补 `Source`、`Required`、约束，并置 `Verified=true`。
4. 每个协议至少配一个来自 `Xray-examples`（`.jsonc`）或 `*_test.go` 的正例样本，进入 `internal/serialization/testdata/configs/`。
5. 约束有疑问的字段保持 `Verified=false`，并在 §3 记录原因，不猜。
6. 每完成一段，跑该段的往返测试与字段校验测试。

## 5. 版本策略

模型、校验、规范清单只对应 26.12.22；检测到其他版本时的降级规则与升级流程统一见 [version-compatibility.md](../version-compatibility.md)，本文不重复。字段级版本边界写在 `FieldSpec.Since` / `Until`，只对两份快照可确证的字段登记，规则执行与取舍见 [version-compatibility.md](../version-compatibility.md) §4。
