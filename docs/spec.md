# XrayForge 需求规格（Spec）

> 本文回答「做什么、做到什么程度、如何验收」。意图与边界见 [intent.md](./intent.md)。
> 标注约定：
> - **[已核实]** 已在仓库内 vendored 的 Xray-core 源码（`Xray-core/`，26.11.9）中确认，括号内为出处。
> - **[待核实]** 需对照官方文档或源码逐项确认后才能实现。
> - **[待决策]** 需业主拍板，见 intent.md §10。
>
> 优先级：**P0** 首版必须；**P1** 首版应有，可顺延；**P2** 明确不在首版。

## 1. 范围总览

```
XrayForge
├── 配置管理      创建 / 导入 / 编辑 / 导出 / 复制 / 删除 / 列出
├── 配置构建器    log · api · inbounds · outbounds · routing · dns · policy · stats · reverse
├── 校验          结构 / 字段 / 语义 / 引用 / 版本 / 原生
├── Xray 集成     二进制路径、版本探测、可用性、原生校验
└── 应用设置      二进制路径等持久化配置
```

## 2. 已核实的 Xray-core 事实

以下是规格的基础，均来自 `Xray-core/` 源码。

### 2.1 命令行接口

| 能力 | 命令 | 说明 |
|---|---|---|
| 版本 | `xray version` | 输出形如 `Xray 26.11.9 (...)`（`core/core.go`） |
| 配置校验 | `xray run -test -c <file>` | 只测试配置，不启动服务；成功打印 `Configuration OK.` 并退出码 0，失败打印 `Failed to start: …` 并退出码 23（`main/run.go`） |
| 配置格式 | `-format auto` | 另有 `-confdir`、`-dump` |
| 配置来源 | `-config` / `-c`，可多次；或 `-confdir` | |

**[待核实]** `-test` 失败时的所有退出码；`-format` 的取值全集；多文件合并顺序的精确规则。

### 2.2 顶层配置段（`infra/conf/xray.go` `Config`）

| 段 | 状态 | 原始需求是否列出 |
|---|---|---|
| `log` | 存在 | 是 |
| `api` | 存在 | 是 |
| `inbounds` | 存在 | 是 |
| `outbounds` | 存在 | 是 |
| `routing` | 存在 | 是 |
| `dns` | 存在 | 是 |
| `policy` | 存在 | 是 |
| `stats` | 存在 | 是 |
| `reverse` | 存在（`*json.RawMessage`） | 是 |
| `transport` | **已移除**：源码标 Deprecated，非空即报 "Global transport config" 已移除，替代为入站/出站的 `streamSettings` | 是（需修正） |
| `env`、`metrics`、`fakeDns`、`observatory`、`burstObservatory`、`version`、`geodata` | 存在 | 否 |

### 2.3 入站协议（`infra/conf/xray.go` `inboundConfigLoader`）

`tunnel`、`dokodemo-door`、`http`、`shadowsocks`、`mixed`、`socks`、`vless`、`vmess`、`trojan`、`wireguard`、`hysteria`、`masque`、`tun`。

### 2.4 出站协议（`infra/conf/xray.go` `outboundConfigLoader`）

`block`、`blackhole`、`loopback`、`direct`、`freedom`、`http`、`shadowsocks`、`socks`、`vless`、`vmess`、`trojan`、`hysteria`、`masque`、`dns`、`wireguard`。

### 2.5 入站 / 出站条目字段（`infra/conf/xray.go`）

- 入站：`listen`、`port`、`protocol`、`settings`、`streamSettings`、`tag`、`sniffing`。
- 出站：`protocol`、`settings`、`sendThrough`、`tag`、`streamSettings`、`proxySettings`、`mux`、`targetStrategy`。

### 2.6 路由（`infra/conf/router.go`）

- 顶层：`rules`、`domainStrategy`、`balancers`、`script`。
- 规则匹配条件：`domain`、`domains`、`ip`、`port`、`network`、`sourceIP`、`source`、`sourcePort`、`user`、`vlessRoute`、`inboundTag`、`protocol`、`attrs`、`localIP`、`localPort`、`process`、`localOS`、`webhook`。
- 规则目标：`outboundTag`、`balancerTag`；另有 `ruleTag`。
- 负载均衡器：`tag`、`selector`、`strategy`、`fallbackTag`。

### 2.7 其它已确认的段字段

- `log`：`access`、`error`、`logLevel`、`dnsLog`、`maskAddress`。
- `policy`：`levels`（每级含 `handshake`、`connIdle`、`uplinkOnly`、`downlinkOnly`、`statsUserUplink`、`statsUserDownlink`、`statsUserOnline`、`bufferSize`）、`system`（含各类 `statsInbound*/statsOutbound*` 开关）。
- `dns.servers[]`：`address`、`port`、`domains`、`expectedIPs`、`expectIPs`、`queryStrategy`、`skipFallback`、`clientIp`、`tag`、`timeoutMs`、`disableCache`、`serveStale`、`serveExpiredTTL`、`finalQuery`、`unexpectedIPs` 等。
- `dns` 顶层：`servers`、`script`、`hosts`、`clientIp`、`tag`、`queryStrategy`、`disableCache`、`serveStale` 等。
- 未知协议名会报 `unknown config id: <name>`（`infra/conf/loader.go`）。

**[待核实]** 所有段的完整字段清单、类型、必填性、默认值、取值范围、条件依赖。本文只确认了「有哪些键」，未确认其语义与约束，这些必须在 `CONFIGURATION_SPEC` 中逐项带出处整理后才能进入模型实现。

## 3. 对原始需求的修正

| 原始需求 | 修正 | 理由 |
|---|---|---|
| 配置构建器含「Transport」段 | 改为：每个入站/出站的 `streamSettings` 结构化编辑；若导入的配置含顶层 `transport`，原样保留并给出「该段已移除，会导致 Xray 启动失败」的错误级提示 | 见 §2.2 |
| 路由规则列出 11 个字段 | 匹配条件扩至 §2.6 所列；`ruleTag`、`balancerTag`、`balancers` 纳入范围 | 见 §2.6 |
| 校验列 5 级 | 增加「版本校验」一级（原始架构文档已提出，共 6 级） | 与 `archanddesign.md` 对齐 |
| 未提及的协议与顶层段 | 首版只保证无损往返，不提供结构化表单 | **[待决策 Q3]** |

## 4. 功能需求

### 4.1 配置管理

| 编号 | 需求 | 优先级 | 验收标准 |
|---|---|---|---|
| CM-1 | 创建空白配置 | P0 | 可命名并保存；默认不含任何 Xray 未明确规定的默认值 |
| CM-2 | 导入外部 JSON 文件 | P0 | 可导入任意路径的 `.json`；解析失败给出行列位置的错误；导入后未修改即导出与原文件语义等价 |
| CM-3 | 编辑受管配置 | P0 | 从列表进入构建器，修改后可保存或放弃 |
| CM-4 | 导出为 JSON 文件 | P0 | 导出前执行校验；存在校验错误时默认阻止导出，可显式选择「仍然导出」；目标已存在时提示，不静默覆盖 |
| CM-5 | 复制配置 | P1 | 生成副本并要求新名称，内容完全一致 |
| CM-6 | 删除配置 | P1 | 删除前确认；只影响受管副本，不删除用户导入的原始外部文件 |
| CM-7 | 列出受管配置 | P0 | 显示名称、修改时间、入站/出站数量、最近一次校验状态 |
| CM-8 | 重命名 | P1 | 不改变内容 |
| CM-9 | 保存 | P0 | 写入采用「临时文件 + 原子替换」；写入失败时原文件保持不变 |
| CM-10 | 预览原始 JSON | P0 | 只读查看当前配置序列化结果 |

**[待决策 Q5]** 受管配置的存放位置。建议：统一存放于应用数据目录，导入时复制一份进该目录，原文件只读不动。

### 4.2 配置构建器

| 编号 | 需求 | 优先级 | 验收标准 |
|---|---|---|---|
| CB-1 | 顶层各段总览，显示各段是否有内容、是否有校验问题 | P0 | 进入每段前可看到问题数 |
| CB-2 | Log 段编辑 | P0 | 可编辑 §2.7 所列字段 |
| CB-3 | API 段编辑 | P1 | 字段 **[待核实]** |
| CB-4 | Inbound 增删改 | P0 | 可添加、编辑、删除、调整顺序的入站条目 |
| CB-5 | Outbound 增删改 | P0 | 同上，针对出站 |
| CB-6 | 协议表单：socks、http、vless、vmess、trojan、shadowsocks（入站 + 出站） | P0 | 每个协议一张结构化表单；字段与约束 **[待核实]** |
| CB-7 | 协议表单：dokodemo-door（入站）、freedom、blackhole（出站） | P0 | 同上 |
| CB-8 | `streamSettings` 编辑（network、security、传输与 TLS/REALITY 相关设置） | P0 | 可为任意入站/出站配置；字段 **[待核实]** |
| CB-9 | `sniffing` 编辑 | P1 | 字段 **[待核实]** |
| CB-10 | 路由规则增删改与排序 | P0 | 规则顺序即匹配顺序，可上下移动且导出顺序一致 |
| CB-11 | 路由规则匹配条件与目标编辑 | P0 | 覆盖 §2.6 所列条件；`outboundTag` 从现有出站标签中选择 |
| CB-12 | 负载均衡器 `balancers` | P1 | `selector` 可从现有出站标签中选择 |
| CB-13 | `domainStrategy` 编辑 | P0 | 取值 **[待核实]** |
| CB-14 | DNS 服务器增删改 | P0 | 覆盖 §2.7 所列字段 |
| CB-15 | DNS `hosts`、`queryStrategy` 等顶层字段 | P0 | 字段 **[待核实]** |
| CB-16 | Policy `levels` / `system` 编辑 | P1 | 覆盖 §2.7 所列字段 |
| CB-17 | Stats 段编辑 | P1 | 字段 **[待核实]** |
| CB-18 | Reverse 段编辑 | P2 | 首版仅保留往返，不提供表单 |
| CB-19 | 协议向导（按使用场景逐步引导生成入站或出站） | P1 | 向导结束后生成可继续编辑的条目；向导产物与手工编辑等价 |
| CB-20 | 未支持协议 / 未支持段 / 未知字段 | P0 | 在界面上标为「未支持（原样保留）」；可查看但不可结构化编辑；保存导出后内容与顺序不变 |
| CB-21 | 脚本类字段（`routing.script`、`dns.script`） | **[待决策 Q4]** | 建议首版只提供多行文本编辑 |

### 4.3 校验

| 编号 | 层级 | 检查内容 | 优先级 |
|---|---|---|---|
| V-1 | 结构 | JSON 语法、字段类型、数组/对象形状 | P0 |
| V-2 | 字段 | 必填、取值范围、字段间依赖 | P0 |
| V-3 | 语义 | 单个配置对象内部的逻辑一致性 | P0 |
| V-4 | 引用 | `inboundTag` ↔ 入站 `tag`、`outboundTag`/`balancerTag`/`selector` ↔ 出站 `tag`、DNS 服务器 `tag` 等 | P0 |
| V-5 | 版本 | 字段是否被目标 Xray-core 版本支持、是否已弃用 | P1 |
| V-6 | 原生 | 调用 `xray run -test -c <临时文件>`，解析输出 | P0 |

统一校验结果模型（`archanddesign.md` §5）：

| 字段 | 说明 |
|---|---|
| 严重级别 | error / warning / info |
| 错误码 | 稳定的机器可读标识 |
| 配置路径 | 如 `outbounds[2].settings.vnext[0].address` |
| 描述 | 面向用户的说明 |
| 建议修复 | 可操作的下一步 |
| 校验来源 | structural / field / semantic / reference / version / xray |

验收标准：

- 每条结果都能在 TUI 中跳转到对应位置。
- V-6 在 Xray 不可用时返回明确的「原生校验不可用」提示，而不是当作通过。
- V-6 有超时，且临时文件在校验后清理。
- 原生校验的原始输出不包含凭据脱敏所不能覆盖的明文时，按「不暴露凭据」原则截断显示。**[待核实]** Xray 报错信息是否会回显密码、UUID 等字段值。

### 4.4 Xray-core 集成

| 编号 | 需求 | 优先级 | 验收标准 |
|---|---|---|---|
| XI-1 | 配置 Xray 二进制路径 | P0 | 路径持久化；校验文件存在且可执行 |
| XI-2 | 探测版本 | P0 | 解析 `xray version` 输出得到 `x.y.z` |
| XI-3 | 检查可用性 | P0 | 列表页显示：可用（版本）/ 未配置 / 路径无效 / 无法执行 |
| XI-4 | 调用原生校验 | P0 | 见 V-6 |
| XI-5 | 显示校验结果 | P0 | 见 §4.3 |
| XI-6 | 自动查找二进制（`PATH` 中的 `xray`） | P1 | 仅作为建议值，需用户确认 |

约束：只调用 `version` 与 `run -test`，绝不调用 `xray run` 启动服务；不下载、不安装、不更新 Xray-core。

### 4.5 TUI 交互

| 编号 | 需求 | 优先级 | 验收标准 |
|---|---|---|---|
| T-1 | 统一按键模型 | P0 | 导航、确认、取消、返回、保存、帮助在所有界面一致，并有帮助面板 |
| T-2 | 主导航 | P0 | 配置列表 → 配置总览 → 段 → 条目 → 表单，层级清晰，面包屑可见 |
| T-3 | 返回不丢未保存修改 | P0 | 从表单返回上级时草稿保留；可再次进入继续编辑 |
| T-4 | 显式保存 / 放弃 | P0 | 有未保存修改时，退出或切换配置前提示保存、放弃、取消 |
| T-5 | 错误信息可操作 | P0 | 说明哪里错、为什么错、怎么改 |
| T-6 | 不设多余确认 | P0 | 可逆操作不弹确认；仅不可逆操作（删除、覆盖）确认 |
| T-7 | 终端缩放 | P0 | 任意合理尺寸下布局正确，无硬编码尺寸 |
| T-8 | 列表与表格编辑 | P0 | 支持增删、上下移动、就地编辑 |
| T-9 | 校验反馈 | P0 | 问题列表与表单联动 |
| T-10 | 导入 / 导出流程 | P0 | 含路径输入、校验、覆盖提示 |
| T-11 | 不强制线性流程 | P0 | 可直接跳到任意段编辑，不必走完向导 |
| T-12 | 键盘优先 | P0 | 全功能仅用键盘可达 |

### 4.6 应用设置

| 编号 | 需求 | 优先级 | 验收标准 |
|---|---|---|---|
| AS-1 | Xray 二进制路径 | P0 | 见 XI-1 |
| AS-2 | 默认导出目录 | P2 | — |

## 5. 非功能需求

| 编号 | 类别 | 需求 | 验收方式 |
|---|---|---|---|
| N-1 | 无损往返 | 导入 → 不修改 → 导出，JSON 解析后深度相等；数组的语义顺序不变 | 对 `Xray-examples/` 全部样本及构造样本做往返测试 |
| N-2 | 缺失 / null / 空值区分 | 字段「未写」「写为 null」「写为空」不被归一化 | 专项测试 |
| N-3 | 默认值不臆造 | 界面不把 Xray 的默认值写成显式字段，除非用户主动设置 | 用例测试 |
| N-4 | 未知字段保留 | 未知键挂在对应节点上并随导出写回 | 用例测试 |
| N-5 | 凭据保护 | 日志、错误报告、崩溃信息不输出 `id`、`password`、`privateKey` 等字段的值 | 用例测试；敏感字段名清单 **[待核实]** |
| N-6 | 文件安全 | 不静默覆盖；原子写；失败不留下半成品 | 文件操作测试 |
| N-7 | 分层 | TUI / 流程 / 模型 / 序列化 / 校验 / 集成 / 存储单向依赖，无循环 | 依赖检查 + 代码评审 |
| N-8 | 模型独立性 | 配置模型不依赖具体序列化格式 | 代码评审 |
| N-9 | 无后台服务 | 进程退出后不残留任何进程 | 人工验证 |
| N-10 | 性能 | 常见规模配置（< 50 条入站/出站、< 200 条规则）交互无明显延迟 | 人工验证 |

## 6. 测试要求

- 所有新领域逻辑都有单元测试。
- 序列化 / 反序列化、往返保持、非法配置、引用校验、版本兼容、文件操作安全必须有测试。
- 修改共享组件后跑回归。
- 原生校验的集成测试依赖真实 Xray 二进制，在不可用时显式跳过并在报告中注明。
- TUI 工作流需实际走查，不以「能编译」为完成。

## 7. 里程碑（建议）

| 里程碑 | 内容 | 退出条件 |
|---|---|---|
| M0 | 技术方案：语言与 TUI 框架比选、架构、目录结构 | 业主批准 |
| M1 | 规范整理：对照源码逐项产出 `CONFIGURATION_SPEC`，带出处 | P0 协议与段全部有字段级定义 |
| M2 | 领域模型 + 序列化：无损往返、未知字段保留 | `Xray-examples/` 全样本往返测试通过 |
| M3 | 校验 V-1 ~ V-4 | 用例测试通过 |
| M4 | Xray 集成 + V-6 | 集成测试通过 |
| M5 | TUI：列表、总览、入站/出站、路由、DNS | 端到端走查 |
| M6 | 配置管理全流程、导入导出 | 端到端走查 |
| M7 | 向导、Policy / Stats / API、版本校验 | 按需 |

## 8. 风险

| 风险 | 说明 | 应对 |
|---|---|---|
| 规范漂移 | Xray-core 迭代快，字段频繁增删 | 规范带版本与出处；模型对未知字段有扩展点 |
| 「已核实」范围不足 | 本文只核实了键名，未核实约束 | M1 完成前不实现对应模型 |
| 原生校验的副作用 | `-test` 是否会占用端口、读取 geo 资产 **[待核实]** | 在隔离环境实测 |
| 多版本支持成本 | 旧版本字段差异大 | **[待决策 Q2]** 建议首版只对齐一个版本，其余版本只做保留 + 版本警告 |
| 强类型模型 vs 无损 | 两者有张力 | 已知字段强类型，未知字段挂载保留 |
