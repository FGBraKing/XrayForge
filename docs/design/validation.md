# 详细设计：校验

> 上位文档：[architecture.md](../architecture.md)。需求：spec.md §4.3。
> 约束：`validation` 只 import `domain` 与 `jsonx`，**不 import `serialization` 与 `xray`**。

## 1. 结果模型

```go
type Severity int // Error / Warning / Info

type Source int // Structural / Field / Semantic / Reference / Version / Xray

type Issue struct {
    Severity   Severity
    Code       string // 见 §3
    Path       string // 如 "outbounds[2].settings.vnext[0].address"；无法定位时为 "$"
    Message    string // 哪里错、为什么错
    Suggestion string // 下一步怎么改；可为空串
    Source     Source
    Downgraded bool   // 因版本不一致被降级（见 §4.5）
}
```

## 2. 管线

```go
type Options struct {
    Native          NativeChecker // nil 表示本次不跑原生校验
    NativeText      []byte        // 由 app 序列化后传入
    DetectedVersion string        // 探测到的二进制版本；空表示未知
}

func (e *Engine) Validate(cfg *domain.Config, opts Options) []Issue
```

```
① structural   输入：Config            输出：结构问题
② field        输入：Config            读取声明表中 Verified 的约束
③ semantic     输入：Config            单对象内的逻辑一致性
④ reference    输入：Config + refs     标签引用
⑤ version      输入：Config + 版本      版本一致性
⑥ xray（可选） 输入：NativeText        调用注入的 NativeChecker
```

规则：

- ① 发现 error 时，②~④ 仍然执行，但跳过结构损坏的子树；⑥ 不执行（原生校验必然失败，没有信息量）。
- ②~⑤ 只使用 `Verified=true` 的声明。
- 各级相互独立，可单独调用；TUI 在表单编辑时只跑 ①~④（快），`Ctrl+V` 或保存/导出时跑全量。
- 校验是纯函数：不修改配置。⑥ 的副作用（临时文件）由 `xray.Runner` 负责清理。

### 2.1 原生校验的注入

```go
type NativeChecker interface {
    Check(ctx context.Context, text []byte) NativeResult
}

type NativeResult struct {
    OK       bool
    Code     string // xray.config_rejected / xray.env_missing / xray.unavailable / xray.timeout / xray.unknown_result
    Message  string // 原始输出，尚未脱敏
    ExitCode int
}
```

`xray.Runner` 实现该接口，`app` 在构造 `validation.Engine` 时注入。原始输出在 `validation` 一侧脱敏后再生成 `Issue`。

## 3. 错误码

| 级别 | 错误码 | 含义 | 严重级别 |
|---|---|---|---|
| structural | `structure.syntax` | JSON / JSONC 语法错误；CLI 结果的 path 带行列（TUI 导入仍直接显示 `jsonx.SyntaxError`） | error |
| structural | `structure.type_mismatch` | 字段类型不符（如 `inbounds` 不是数组） | error |
| structural | `structure.not_object` | 期望对象，实际是标量或数组 | error |
| structural | `structure.unknown_protocol` | `protocol` 不在 26.12.22 的 loader 清单中 | error |
| structural | `structure.removed_section` | 顶层 `transport` 或 `reverse` 存在（触发条件见 §4.1） | error |
| structural | `structure.duplicate_key` | 同一对象内出现重复键 | warning |
| structural | `structure.duplicate_key_ci` | 同一对象内出现仅大小写不同的键 | warning |
| field | `field.required` | 必填字段缺失（含显式空串/`null`） | error |
| field | `field.enum` | 取值不在允许集合内，或命中 `RemovedEnum` | error |
| field | `field.enum_fallback` | 未知值会被 Xray 静默回退（logLevel/queryStrategy/domainStrategy/vmess security/socks auth） | warning |
| field | `field.range` | 数值越界 | error |
| field | `field.pattern` | 字符串格式不符（如 UUID、端口范围） | error |
| field | `field.condition` | 条件依赖不满足 | error |
| field | `field.type_mismatch` | 字段原始值与声明表类型不符（如数字字段收到字符串） | error |
| semantic | `semantic.duplicate_tag` | 入站或出站非空 `tag` 重复 | error（[已核实] `app/proxyman/inbound/inbound.go:43-47`、`outbound/outbound.go:113-118`：`existing tag found`；空 tag 允许且不进入标签表） |
| semantic | `semantic.port_conflict` | 同一监听地址上的端口区间重叠 | warning |
| semantic | `semantic.target_conflict` | 路由规则同时写了 `outboundTag` 和 `balancerTag`，Xray 优先 outboundTag | warning |
| semantic | `semantic.inactive_stream_setting` | `streamSettings` 中的 TLS / REALITY / 传输设置在所选 `network` / `security` 下不生效 | warning（`infra/conf/transport_internet.go:82-152`；原值保留，不自动删除） |
| semantic | `semantic.reality_network` | `security=reality` 但 `network` 不是 raw/tcp/xhttp/splithttp/grpc，Xray 会拒绝启动 | error（`infra/conf/transport_internet.go:117-120`：`REALITY only supports RAW, XHTTP and gRPC for now.`） |
| reference | `reference.unknown_inbound_tag` | `inboundTag` 引用不存在的入站 | error |
| reference | `reference.unknown_outbound_tag` | `outboundTag` 引用不存在的出站 | error |
| reference | `reference.unknown_balancer_tag` | `balancerTag` 引用不存在的负载均衡器 | error |
| reference | `reference.empty_selector` | 负载均衡器 `selector` 为空，或没有任何前缀能匹配出站标签 | error |
| reference | `reference.dangling_dns_tag` | DNS 客户端标签无 `routing[].inboundTag` 引用；查询照常发出并走默认出站，仅提示不影响解析结果 | info |
| version | `version.binary_mismatch` | 二进制版本与 26.12.22 不一致 | info |
| structural | `structure.inbound_port_required` | 入站监听 IP/AnyIP 但缺少 `port`（Unix socket 与 TUN 除外） | error（`infra/conf/xray.go:131-159`） |
| version | `version.unsupported_field` | 显式写出的字段超出其 `since` / `until` 版本边界（仅在检测到可解析版本时） | warning |
| xray | `xray.config_rejected` | `run -test` 判定配置无效 | error |
| xray | `xray.env_missing` | 环境缺失（geo 资产、证书文件等），非配置错误 | warning |
| xray | `xray.unavailable` | 二进制未配置 / 路径无效 / 无法执行 | error |
| xray | `xray.timeout` | 超过超时时间 | error |
| xray | `xray.unknown_result` | 退出码或输出不在已知集合内 | warning |

标注「见 M1-n」的条目取决于 Xray 自身的处理方式：如果 Xray 对该情况有自己的报错，本工具给出同级别的提示即可；如果 Xray 允许，则降为 warning 或删除该规则。

`xray.unavailable` 与 `xray.timeout` 是 error 而不是 info：原生校验没有完成，就不能把配置标为「校验通过」。`xray.env_missing` 是 warning：配置本身可能完全正确，缺的是本机文件（见 §5）。

**目录与实现的一致性**（2026-12-09 复核，2026-12-11 增补传输兼容码）：上表每个错误码均有实现与正反例测试（`internal/validation/engine_test.go`、`rules_test.go`、`native_test.go`、`negative_test.go`、`version_test.go`、`stream_test.go`、`coverage_test.go`）。`version.unsupported_field` 的正反例为 `TestVersionBoundIssueHasBothExamples` 与 `TestVersionUnsupportedFieldHasBothExamples`；`semantic.inactive_stream_setting` 与 `semantic.reality_network` 见 `TestStreamCompatibilityRulesBothExamples`、`TestStreamRealityNetworkRuleBothExamples`。

新增或移除错误码时，须同步更新本表与对应测试，避免目录漂移。

## 4. 各级细则

### 4.1 结构校验

遍历 `Config` 树，对照声明表的形状：

- 期望对象、实际不是对象 → `structure.not_object`，该子树不再深入。解码期把期望/实际形状记入 `RawField.WantShape` / `GotShape`，校验层据此分流。
- 其余形状不符（如期望数组、实际是对象）→ `structure.type_mismatch`，该子树不再深入。
- 入站/出站的 `protocol` 不在 26.12.22 清单中 → `structure.unknown_protocol`，建议「改为受支持的协议名，或删除该条目」。
  - **区分**：协议名存在于 26.12.22 但首版不支持（如 `wireguard`）→ 不报错，走透传结构，TUI 标「未支持」；协议名根本不存在 → error。
- 已移除段 **[已核实]**：
  - `transport`：值是**非空对象**时报错（空对象 `{}` 与 `null` 不报）。
  - `reverse`：值**不是 `null`** 即报错（`{}` 会报）。
  - 建议文案统一为「Xray 已移除该段，当前配置会导致启动失败」并给出替代方案（`streamSettings` / VLESS Reverse Proxy）。

### 4.2 字段校验

读取声明表，逐字段执行。对通用值类型（`PortList` 等）校验其解析视图；解析失败即报错，原始值保留不动。条件依赖来自声明表的 `Condition`（见 [domain-model.md](./domain-model.md) §3.2），每条注明源码出处。

#### 4.2.1 值规则

字段的值约束由 `domain.ValueRule` 表达，声明表是唯一来源：

| 组成 | 含义 |
|---|---|
| `Kind` | 值形态：`int` / `port` / `port-list` / `ip` / `ipv4` / `domain` / `hex` / `hex-list` / `duration` / `base64` / `json` / `listen` |
| `Enum` | 全部合法取值；有 `Pattern` 时只作选值屏的可选集合，不据此判错 |
| `Min` / `Max` | 数值范围；只在未登记 `Kind` 时从 `FieldSpec` 带入 |
| `Pattern` | 命名规则：`xray-uuid` / `vless-decryption` / `vless-encryption` |

`domain.ValidateValue` 是唯一实现，编辑层（输入即校验）与校验层（本节）共用，避免两处漂移。校验层在 `Enum` 与 `Pattern` 同时存在时以 `Pattern` 判定：`decryption` / `encryption` 既接受 `none`，也接受 `xray vlessenc` 生成的复杂形态。

`listen` 按 Xray 的 `Address` 语义校验（`infra/conf/xray.go:136-151`）：接受 IP 字面量、`localhost` 与 Unix socket 路径（绝对路径或 `@` 开头）；其他域名会被上游拒绝（`unable to listen on domain address`）。

#### 4.2.2 互斥关系

部分键在 Xray 侧是硬报错，声明表用 `Exclusive` 登记，界面在两键并存时标注冲突并阻止新增冲突值（**不删除任何已有数据**）：

| 对象 | 互斥对 | 上游出处 |
|---|---|---|
| `realitySettings` | `serverName` ↔ `serverNames` | `transport_security.go:188-190` |
| `realitySettings` | `shortId` ↔ `shortIds` | `transport_security.go:199-201` |
| `masqueSettings` | `warp` ↔ `user` / `pass` | `transport_method.go:822-826` |

「优先级覆盖」不是互斥，不得登记为互斥：`target` 覆盖 `dest`、`password` 覆盖 `publicKey`（`transport_security.go:59-60,191-193`），两者同时填写是合法的，只是前者生效。

26.12.22 实测/源码确认的例外：

- `inbound.settings` 可省略、为 `null` 或 `{}`，Xray 以空对象载入，**不是必填**。
- `PortList` 的 JSON 数字形态直接进入 `uint32`，不检查上界；字符串形态经 `PortFromString` 要求 0..65535。区间不要求 `From<=To`。本工具按这一实际行为校验，不把数字 `70000` 误报为 `field.pattern`（其是否可监听由 Xray/系统决定）。
- Xray UUID 解析并非严格 RFC 4122：1~30 字符的字符串会派生 UUID；32/36 位按十六进制组解析；31 及 33~35 字符通常失败。`domain.ValidXrayUUID` 复刻该边界。
- `routing.rules[].outboundTag` 是字符串而不是数组；引用扫描同时接受字符串与数组以兼容旧样本。空 `outboundTag` 表示默认出站，不报错。
- `routing.balancers[].selector` 按 `strings.HasPrefix(出站 tag, selector)` 匹配（`app/proxyman/outbound/outbound.go:164-188`），不是精确匹配。
- `api.tag`、`dns.tag`、`dns.servers[].tag` 可作为路由标签；其中 DNS server tag 是 DNS 客户端查询时的 inbound 标签。本 Xray 快照没有内置 `api` handler，也未实现 legacy `reverse.bridges/portals`；`domain.TagIndex` 只登记实际声明的 `api.tag`，不再隐式放行 `"api"`，也不解析 reverse 标签。事实与边界见 reference.md §3.6 与 OQ-29。
- 未展开的 `servers`/`vnext` 等旧形态在用户显式迁移（CB-22）前仍按 Raw 原样保留；顶层单服务器必填规则只对相应强类型结构生效，避免对旧形态误报。26.11.9 二进制曾兼容数字端口旧形态，26.12.22 已按迁移提示彻底拒绝；源码出站结构始终无这些键，差异事实见 ADR-0008 与 reference.md §2；原生校验按真实结果呈现。

### 4.3 语义校验

`semantic.port_conflict` 是 warning 而不是 error：端口重叠是否真的冲突取决于监听地址（`127.0.0.1` 与 `0.0.0.0` 同端口在多数系统上可以并存），本工具只在监听地址相同、任一方为 AnyIP、或 loopback/localhost 之间提示「可能重叠」。Unix socket 与 TUN 不参与。

### 4.4 引用校验

`internal/domain/refs.go` 建立本地引用图，按来源分类并保留精确路径（`domain.Cursor`）：

| `TagSource` | 声明位置 | 命名空间 |
|---|---|---|
| `TagInbound` | `inbounds[].tag` | inbound |
| `TagOutbound` | `outbounds[].tag` | outbound |
| `TagAPI` | `api.tag` | outbound（源码事实，`app/commander`） |
| `TagDNS` | `dns.tag` | inbound-like |
| `TagDNSServer` | `dns.servers[].tag` | inbound |

`DeclaredIn` 保持 M3 既有口径：除 `TagOutbound` 外全部来源允许出现在 `inboundTag`；`DeclaredOut` 只接受 `TagOutbound` 与 `TagAPI`。未声明的 `"api"` 与已移除 `reverse` 段的标签都不再登记，引用时按未知引用报错。`referenceRules` 消费索引；`routingRules` 仍按 `routing.balancers[].tag` 校验 `balancerTag`，selector/fallbackTag 口径未变。

| 引用点 | 校验 |
|---|---|
| `routing.rules[].inboundTag` | `reference.unknown_inbound_tag` |
| `routing.rules[].outboundTag` | `reference.unknown_outbound_tag`（空串表示默认出站） |
| `routing.rules[].balancerTag` | `reference.unknown_balancer_tag`（§4.2 的 balancer 表） |
| `dns.servers[].tag` | 无 `inboundTag` 引用时 `reference.dangling_dns_tag`（info） |

`selector` 按前缀匹配 `outbounds[].tag`，`fallbackTag` 非空时校验出站存在；规则不匹配任何目标时走哪个出站、是否要求 `direct`，见 M1-8。源码事实见 reference.md §3.6。

### 4.5 版本校验与降级规则

比较 `Options.DetectedVersion` 与常量 `AlignedVersion = "26.12.22"`：

- 相等：不产生 Issue。
- 不等：产生 `version.binary_mismatch`（info），说明「本工具的字段规则按 26.12.22 整理，当前二进制为 x.y.z」。
- 未能探测：不产生 Issue（可用性问题已由 `xray.unavailable` 报告）。

**字段级边界**：`unsupportedFieldRules` 遍历已核实字段，按 `[Since, Until)` 判断显式写出的字段是否被当前二进制支持；命中时给 `version.unsupported_field`（warning），路径精确到字段。字段缺失、值为 `null`、版本未知或版本串非法都不触发。`ValidateLocal` 不执行此规则。该 warning 与降级无关，也不阻止导出；边界数据与不标边界的取舍见 [version-compatibility.md](../version-compatibility.md) §4。

**降级规则**（避免误报阻止导出）：版本不一致时，把 `field.*` 与 `semantic.*` 的 error 降级为 warning，并置 `Downgraded=true`。
`structure.*`、`reference.*`、`xray.*` 不降级——它们描述的是键是否存在、引用是否对得上、以及 Xray 自己的判定，不依赖本工具的字段规则版本。

> 修订说明：原方案在版本不一致时只给 info 提示，但字段规则仍会按 26.12.22 报 error，而导出又默认被 error 阻止，用户会陷入「工具说错、但导不出去」。降级规则是这条链路的必要补环。

## 5. 原生校验

`xray.Runner.Check` 返回 `NativeResult` 后，本层负责：

1. 用 `redact` 脱敏 `Message`；
2. 按 `Code` 生成 `Issue`；
3. 尝试从脱敏后的文本中提取路径片段（正则匹配 `inbounds[0]`、`outbounds[2].settings`、`routing.rules[0]` 一类带数组下标的片段），成功则填 `Path`，否则填 `"$"`；不追求精确定位，原始输出完整保留在 `Message` 中。

**环境缺失的识别**（`xray.env_missing`）：`-test` 会读取 geo 资产与证书文件 **[已核实，见 reference.md §3.4]**，缺失时输出形如「failed to open file … geoip.dat」。Runner 只返回 `xray.config_rejected`，本层用关键词启发式识别（`geoip.dat`、`geosite.dat`、`no such file`、`certificate`、`permission denied`、`failed to open file`、`failed to parse certificate`），命中则改判为 warning 并提示「这是本机缺少资产/证书文件，不是配置错误；可在设置中指定资产/证书目录」。启发式未命中时退回 `xray.config_rejected`，宁可多报也不错报。

## 6. 凭据脱敏（`validation/redact.go`）

- 输入：任意文本（原生校验输出、日志行）。
- 步骤：
  1. 从配置中收集所有 `Secret=true` 字段的**值**，建立敏感值集合；
  2. 对文本中出现的每个敏感值做替换，替换为 `<redacted>`；
  3. 额外按键名做一次正则兜底（`"password"\s*:\s*"[^"]*"` 等）。
- 步骤 2 很关键：原生校验的报错可能直接回显字段值而不带键名，按键名匹配挡不住。
- 敏感值为空串或长度小于 4 时不做替换，避免把 `1` 之类的值全替换掉导致信息不可读。

## 7. 测试

| 测试 | 内容 |
|---|---|
| 每个错误码一个正例一个反例 | 确认规则在应报时报、不应报时不报 |
| 未核实字段 | 构造一个 `Verified=false` 的字段，确认不产生 `field.*` |
| 路径准确性 | 嵌套结构的 `Issue.Path` 与遍历游标一致 |
| 版本降级 | 版本不一致时 `field.*` 降级且 `Downgraded=true`；`structure.*` 不降级 |
| 已移除段 | `transport` 的 `{}` / `null` 不报、非空报；`reverse` 的 `null` 不报、`{}` 报 |
| 脱敏 | 值回显、键名回显两种报错文本都被脱敏 |
| 原生校验 | 注入假 `NativeChecker` 覆盖全部 `Code` 分支；有真实二进制时另跑集成测试，无二进制时 `t.Skip` 并在报告中注明 |
