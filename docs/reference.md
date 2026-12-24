# 参考资料与事实来源

> 本文是 **Xray-core 已核实事实的唯一登记处**。
> 任何字段的 `source` 都必须能指向 `reference/Xray-core` 下的具体文件与行号；出处不可复现的规范等于没有规范。
> 其他文档（spec、design/*）只引用本文章节，不重述事实本身。

## 1. 参考资料

| 目录 | 来源 | 版本 | 用途 | 是否入库 |
|---|---|---|---|---|
| `reference/Xray-core-261222` | `https://github.com/XTLS/Xray-core.git`（tag `v26.12.22`，commit `cb0b20ee851d7fd68a903756b0c6ae3cd6486349`） | 26.12.22 | 键名、类型、必填性、默认值的唯一事实来源；声明表 `Source` 的解析基线 | 否（`.gitignore`） |
| `reference/Xray-core-latest` | `https://github.com/XTLS/Xray-core.git` | 26.11.9 | 字段级版本边界的对照快照，只用于确认字段新增/移除/改名 | 否（`.gitignore`） |
| `reference/Xray-core-261031` | `https://github.com/XTLS/Xray-core.git` | 26.10.31 | 字段级版本边界的对照快照，只用于确认字段新增/移除 | 否（`.gitignore`） |
| `reference/Xray-examples` | `github.com/XTLS/Xray-examples` | 未记录 | 往返测试样本 | 否 |

### 1.1 版本与获取日期

- 对齐版本 **26.12.22**（2026-12-24 获取，取自 `v26.12.22` tag，commit `cb0b20ee851d7fd68a903756b0c6ae3cd6486349`），版本常量定义在 `common/version/version.go` 的 `Major/Minor/Patch`。
- 对照版本 **26.11.9**、**26.10.31**（本机副本获取日期 **2026-12-07**），取自各快照 `core/core.go` 的 `Version_x` / `Version_y` / `Version_z`。**目录名不作为契约**：出处守护按版本发现快照，不依赖固定目录名（见 `internal/domain/source_test.go`）。
- 上游 tag 形如 `vX.Y.Z`（`.github/workflows/docker.yml` 的 tag 校验正则为 `^v[0-9]+\.[0-9]`）。
- **源码快照 ≠ 本机发行二进制**：26.11.9 时期源码出站结构已无 `vnext` / `servers` JSON 键，但当时的 Homebrew 二进制仍兼容数字端口旧形态；26.12.22 二进制已按迁移提示彻底拒绝旧形态。差异事实见 [ADR-0008](./adr/0008-legacy-outbound-migration.md)；不能用「版本一致」推断行为一致。
- 26.11.9 → 26.12.22 的 `infra/conf` 关键差异：VLESS `settings.multiplex` 的 `concurrency`/`xudpConcurrency` 改名为 `maxInnerConns`/`xudpMaxInnerConns`，新增 `maxReuseTimes`/`xudpMaxReuseTimes`（归一化逻辑从 `proxy/vless/multiplex/client.go` 移至 `proxy/vless/account.go` 的 `NormalizeConfig`）；内部传输协议名 `tcp`→`raw`、`splithttp`→`xhttp`。JSON 键名（如 `network: "tcp"`）未因此改变。

### 1.2 获取方式（可选）

```bash
git clone --depth 1 --branch v26.12.22 https://github.com/XTLS/Xray-core.git reference/Xray-core-261222
git clone --depth 1 --branch v26.11.9 https://github.com/XTLS/Xray-core.git reference/Xray-core-latest
git clone --depth 1 --branch v26.10.31 https://github.com/XTLS/Xray-core.git reference/Xray-core-261031
git clone --depth 1 https://github.com/XTLS/Xray-examples reference/Xray-examples
```

克隆后用 `common/version/version.go`（26.12.22）或 `core/core.go`（旧版）的版本常量二次确认；tag 命名以实际存在为准。

## 2. 样本现状（直接决定 M2 的退出条件）

`reference/Xray-examples` 共 36 个场景目录、**98 个 `.jsonc` 配置文件，0 个 `.json`**。
其中 14 个含 `//` 行注释（含行尾注释），无 `#`、无 `/* */`。

2026-12-07 实测：`VLESS-GRPC/client.jsonc` 与 `Trojan-gRPC-Caddy2／Nginx/client.jsonc`
在注释掉最后一个字段后留下尾逗号，真实 Xray 26.11.9 也以 `invalid character '}' looking for beginning of object key string`
拒绝。因此无损往返语料为 **96 个可解析样本 + 2 个上游无效语法样本**；后者用于语法错误测试，不计入往返通过数。

语法可解析不等于配置可通过 Build：`Shadowsocks-TCP/client.jsonc` 的 `settings.servers[0].port` 是字符串，
真实 `xray run -test` 以 `cannot unmarshal string into ... servers.0.port` 拒绝。
2026-12-08 复核进一步确认：本机 26.11.9 二进制**能接受**数字端口的 `servers` / `vnext`，
但该兼容形态在源码快照的出站结构体中没有 JSON 键（见 [ADR-0008](./adr/0008-legacy-outbound-migration.md)）。
这类样本仍可用于「无损往返」，但不能作为协议正例或语义合法依据；协议正例以源码结构和手工构造为准。

结论：

- 往返样本必须按 `*.jsonc` 收集，不能按 `config.json` 收集。
- **导入器必须支持注释**，否则官方示例全部无法导入。这决定了编解码方案，见 [ADR-0005](./adr/0005-jsonc-ordered-value-tree.md)。

## 3. 已核实事实索引

以下均为 **[已核实]**，出处相对对应版本的源码快照；对齐版本 26.12.22 的快照是声明表 `Source` 的解析基线，目录名不作为契约。未标版本的行号均指对齐版本 26.12.22。

### 3.1 命令行与退出码

| 事实 | 出处 |
|---|---|
| 版本 26.12.22；`xray version` 输出两行，首行形如 `Xray 26.12.22 (…) …` | `common/version/version.go:6-8`、`core/core.go:21`、`:67` |
| `-test` 成功打印 `Configuration OK.` 并退出 0 | `main/run.go:91` |
| 配置被拒打印 `Failed to start: …` 并退出 23 | `main/run.go:85`、`:87` |
| `startXray()` 在 `-test` 判断**之前**执行，因此 `-test` 会完整 Build 配置 | `main/run.go:83`、`:217` |
| `-test` 路径不调用 `server.Start()`，因此**不监听端口** | `main/run.go:95` |
| `-test` 会先打印版本行，解析输出时不能把首行当错误 | `main/run.go:82` |
| 非 test 路径启动失败退出 `-1`（255） | `main/run.go:97` |
| `xray uuid` 无参数输出一行随机 UUIDv4；`-i <文本>` 输出 UUIDv5 | `main/commands/all/uuid.go:10-38` |
| `xray x25519` 无参数输出三行 `PrivateKey:`、`Password (PublicKey):`、`Hash32:`，均为 `base64.RawURLEncoding`；`-i <私钥>` 从既有私钥派生 | `main/commands/all/x25519.go:8-31`、`main/commands/all/curve25519.go:12-35` |
| `xray.location.config` / `XRAY_LOCATION_CONF` 指向的目录会被**并入**配置，与 `-c` 同时生效 | `main/run.go:172` |
| `-format auto` 按扩展名判定；`.json` 与 `.jsonc` 都判为 json | `core/config.go:82`；`main/run.go` 的 `getRegepxByFormat` |

### 3.2 配置读取

| 事实 | 出处 |
|---|---|
| 本地文件用宽松读取器，剥离 `//`、`/* */`、`#` 注释 | `infra/conf/serial/loader.go:46`；`infra/conf/json` |
| 远程来源用严格 JSON，不剥注释 | `infra/conf/serial/loader.go:80` |
| 键匹配**不区分大小写**（Go `encoding/json` 语义）：示例 `"loglevel"` 匹配 `json:"logLevel"` | `infra/conf/log.go:21` |

### 3.3 顶层段

| 事实 | 出处 |
|---|---|
| `transport` 已移除：`len(map) > 0` 才报错（空对象与 `null` 不报） | `infra/conf/xray.go:451`、`:716-717` |
| `reverse` 已移除：指针非 `nil` 即报错（`null` 不报，`{}` 会报） | `infra/conf/xray.go:463`、`:663-664` |

> 两者触发条件不对称，实现与测试用例必须分别覆盖。

### 3.4 运行时依赖

| 事实 | 出处 |
|---|---|
| 路由/DNS 规则中的 `geoip:` / `geosite:` 在 **Build 阶段**读取资产文件，因此 `-test` 会读 geo 资产 | `infra/conf/router.go:183` 起 |
| 目录环境变量：`xray.location.asset`、`xray.location.cert`、`xray.location.config`（同时接受 `XRAY_LOCATION_*` 形式） | `common/platform/platform.go:11`、`:13`、`:14` |
| 资产与证书路径的基准是这些目录或**可执行文件所在目录**，不是配置文件所在目录 | `common/platform/others.go` 的 `GetAssetLocation` / `GetCertLocation` |

### 3.5 条目字段

- 入站 `InboundDetourConfig`：`protocol`、`port`、`listen`、`settings`、`tag`、`streamSettings`、`sniffing`。
- 出站 `OutboundDetourConfig`：`protocol`、`sendThrough`、`tag`、`settings`、`streamSettings`、`proxySettings`、`mux`、`targetStrategy`。
- `settings` 在两侧都是 `*json.RawMessage`，内部结构由 `protocol` 决定。
- 示例中 `listen` 可以是 Unix socket 路径（如 `/dev/shm/Xray-VLESS-gRPC.socket,0666`），因此地址类型不能假定为 IP 或域名。

### 3.6 标签引用与 handler 注册（2026-12-08 M8 核实）

| 事实 | 出处 |
|---|---|
| `api` 只是顶层 JSON 键；默认 App 列表不含 commander，只有 `api` 段存在时才构建它 | `infra/conf/xray.go:460`、`:601-605`、`:607-613` |
| `api.tag` 为空时 `Build()` 直接报错，没有默认值；也没有固定名 `"api"` 的内置 handler | `infra/conf/api.go:22-25` |
| `api.tag` 原样注册为 **outbound handler** 的 tag（不是 inbound handler） | `infra/conf/api.go:45-49`；`app/commander/config.proto:11-14`；`app/commander/commander.go:108-115` |
| 官方样本存在引用 `"api"` 却未声明 `api` 段的写法；本快照无源码依据支持「内置名」。2026-12-09 起严格对齐源码，不再放行（OQ-29 已关闭），该样本按未知引用报错 | `reference/Xray-examples/VLESS-gRPC-REALITY/config_client.jsonc:105-107` |
| `dns.servers[].tag` 在查询时写入 `session.Inbound.Tag`，可被 `routing.inboundTag` 匹配 | `app/dns/dns.go:143-146`；`app/dns/nameserver.go:187-189`；`features/routing/session/context.go:18-24`；`app/router/condition.go:220-230` |
| `app/dns/dns.go:224-226` 仅用该 tag 做防环比较，不是路由匹配证据；`dns.tag` 未设置时生成 `xray.system.<uuid>` | `app/dns/dns.go:90-93`、`:224-226`；`app/dns/config.go:37-40` |
| 本快照没有 `reverse.bridges` / `reverse.portals` 字段；`reverse` 段在 Build 时报「已移除」 | `infra/conf/xray.go:463`、`:663-665` |
| 替代机制 VLESS Reverse Proxy：portal 的 tag 注册为 outbound handler，bridge 的 tag 写入 `session.Inbound.Tag` | `proxy/vless/account.proto:11-14`；`proxy/vless/inbound/inbound.go:192-204`；`proxy/vless/outbound/outbound.go:107-115` |
| `dns.servers[].tag` 无路由引用时查询照常发出并走默认出站；`+local` 变体直连系统网络；源码无 dangling 检测或告警 | `app/dispatcher/default.go:463-490`；`app/dns/nameserver.go:62-74` |

> 严格对齐（2026-12-09，OQ-29 已关闭）：引用图不再放行未声明的 `"api"`，也不再解析 `reverse.bridges/portals` 标签；两者都按未知引用处理。受影响的官方样本与计数见 [design/validation.md](./design/validation.md) §4.4。

## 4. 引用写法

文档与声明表统一写相对对应版本源码快照的路径加行号，例如对齐版本 26.12.22 的 `infra/conf/xray.go:463`；目录名不作为契约，版本以各快照 `common/version/version.go`（26.12.22）或 `core/core.go`（旧版）为准。
