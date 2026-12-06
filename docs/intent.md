# XrayForge 意图说明（Intent）

> 本文回答「为什么做、为谁做、做到什么程度、不做什么」。
> 具体的功能需求与验收标准见 [spec.md](./spec.md)。
> 依据：[原始需求](./legacy/projectoverview.md) 与 `reference/Xray-core` 源码（版本 26.11.9，不入库；版本、提交号与已核实事实索引见 [reference.md](./reference.md)）。

## 1. 一句话定位

XrayForge 是一个运行在终端里的 **Xray-core 配置构建器与管理器**：让用户通过结构化的表单、菜单和向导来创建、编辑、校验、导入导出 Xray-core 的 JSON 配置，而不必手写 JSON。

## 2. 背景与问题

- Xray-core 的配置是嵌套很深的 JSON，顶层十余个段，入站/出站各有十多种协议，每种协议的 `settings` 结构不同，外加 `streamSettings`、`routing.rules`、`dns` 等互相引用的结构。
- 手写配置的典型痛点：
  - 不知道某个协议有哪些字段、哪些必填、默认值是什么；
  - 字段拼错或类型不对，只能启动后看报错再回头找；
  - `inboundTag` / `outboundTag` / `balancerTag` 之间的引用写错，不易发现；
  - 多份配置（不同设备、不同节点）散落各处，复用和修改靠复制粘贴；
  - 改坏一份能用的配置后很难恢复。
- 现有的 Xray 图形面板多为 Web/GUI，偏「运行与订阅管理」；面向终端用户、专注「把配置文件写对」的工具是空缺。

## 3. 目标用户

| 用户 | 场景 | 最看重 |
|---|---|---|
| 自建节点的个人用户 | 写服务端 / 客户端配置，调整传输与路由 | 协议字段有引导、写完能立刻验证 |
| 运维 / 开发者 | 维护多份配置，按版本批量修改 | 可重复、可预览、不丢未知字段 |
| 熟悉 Xray 的高级用户 | 快速微调已有配置 | 导入导出无损、可随时看原始 JSON |

共同前提：习惯在终端工作，以键盘操作为主。

## 4. 目标（Goals）

1. **结构化编辑代替手写 JSON**：层级导航、表单、列表/表格编辑、协议向导，覆盖主要配置段。
2. **以 Xray-core 规范为唯一事实来源**：字段、类型、必填性、默认值、校验规则都来自官方文档与对应版本源码，不臆造。
3. **配置无损**：导入 → 编辑 → 导出，未触及的内容（含 XrayForge 不认识的字段）保持原样。
4. **多级校验**：结构 → 字段 → 语义 → 引用 → Xray-core 原生校验（`xray run -test`），问题定位到配置路径并给出修复建议。
5. **配置文件管理**：创建、导入、编辑、导出、复制、删除、列出受管配置。
6. **数据安全**：不静默覆盖文件，凭据不进日志，尽量原子写入。
7. **可扩展**：新增协议、字段、Xray-core 版本时不需要推翻架构。

## 5. 非目标（Non-Goals）

首版明确不做：

- 代理转发、启动/守护 Xray 进程（XrayForge 不是代理客户端，也不是网络服务）。
- 订阅管理（拉取、解析订阅链接）。
- 远程服务器部署。
- Web 界面、桌面 GUI。
- 常驻后台服务。

说明：会调用 Xray-core 二进制做配置校验，但仅此而已，不管理其运行。

## 6. 设计原则

| 原则 | 含义 | 对实现的约束 |
|---|---|---|
| 交互优先 | 用户面对表单和菜单，而非原始 JSON | TUI 是一等公民；原始 JSON 预览作为辅助 |
| 规范驱动 | Xray-core 规范是事实来源 | 不发明字段、默认值、校验规则；未验证的内容必须标为假设 |
| 结构化领域模型 | 不是一堆 JSON 模板 | TUI 操作领域模型，不直接改序列化后的 JSON |
| 关注点分离 | 表现 / 流程 / 模型 / 序列化 / 校验 / 集成 / 存储互相独立 | 单向依赖，禁止循环依赖 |
| 可扩展 | 支持新协议、新字段、新版本 | 模型不能绑死在单一版本 |
| 数据安全 | 不丢数据、不泄密 | 未支持字段尽量保留；导出前校验 |
| 简单可维护 | 不过度设计 | 没有明确需求不引入抽象 |

## 7. 成功标准

| 编号 | 标准 | 判定方式 |
|---|---|---|
| S1 | 能通过 TUI 从零创建一份包含入站、出站、路由规则的配置，并通过 `xray run -test` | 端到端走查 |
| S2 | 任意现有配置导入后再导出，值树深度相等：未知字段、键顺序、键拼写、注释都不丢 | 往返测试（`reference/Xray-examples` 全部 98 个 `.jsonc` 样本） |
| S3 | 校验错误能定位到配置路径并给出可操作的修复建议 | 用例测试 |
| S4 | 任何会覆盖已有文件的操作都有明确提示 | 文件操作测试 |
| S5 | 支持的协议、字段均有源码或官方文档出处 | 规范文档逐项带引用 |
| S6 | 终端缩放、键盘导航在全流程一致可用 | TUI 走查 |
| S7 | 日志与错误报告中不出现用户凭据 | 测试 |

## 8. 关键假设

1. 用户本机已安装（或愿意安装）Xray-core；XrayForge 只需要其可执行文件路径。未安装时结构/字段/语义/引用校验仍可用，原生校验不可用并明确提示。
2. 配置文件为 JSON 或 JSONC（可带 `//`、`/* */`、`#` 注释）；YAML / TOML 不在首版范围。
3. 目标平台以 macOS / Linux 为主，终端支持 UTF-8。
4. 单份配置以单个 JSON 文件为主；`-confdir` 多文件合并的管理不在首版范围（可作为导入手段）。

## 9. 与原始需求的偏差说明

对照 `reference/Xray-core` 26.11.9 源码，原始需求有几处需要修正（详见 spec.md §3）：

- **顶层 `transport` 段已被移除**：源码中标注 Deprecated，出现即返回 "removed feature" 错误；传输配置现在位于每个入站/出站的 `streamSettings`。因此「Transport」作为顶层段不再是编辑目标，改为编辑 `streamSettings`。
- **顶层段不止 10 个**：还有 `env`、`metrics`、`fakeDns`、`observatory`、`burstObservatory`、`version`、`geodata`。首版是否纳入需决策。
- **顶层 `reverse` 段也已被移除**：源码中只要该段不是 `null` 就返回 "removed feature" 错误（`infra/conf/xray.go:663`）。因此「Reverse」不再是编辑目标，改为「存在即报错」。
- **配置文件的实际格式是 JSONC**：Xray 接受 `//`、`/* */`、`#` 注释，官方示例库 98 个配置文件全部是 `.jsonc`。注释必须保留，否则导入官方示例即丢内容。
- **键匹配不区分大小写**：`"loglevel"` 与源码的 `logLevel` 等价（Go `encoding/json` 语义）。工具需按同样规则匹配并保留原始拼写。
- **协议不止需求所列**：入站还有 `mixed`、`tunnel`（`dokodemo-door` 别名）、`wireguard`、`hysteria`、`masque`、`tun`；出站还有 `block`/`direct` 别名、`loopback`、`dns`、`wireguard`、`hysteria`、`masque`。首版按需求列出的协议优先，其余只保证「不丢」；其中 `direct` / `block` / `tunnel` / `mixed` 因最常见，优先确认后纳入表单。

## 10. 决策记录

2026-12-07 业主确认，均按建议执行。技术方案见 [architecture.md](./architecture.md)。

| 编号 | 问题 | 结论 | 落地位置 |
|---|---|---|---|
| Q1 | 实现语言与 TUI 框架 | Go + Bubble Tea v2 / huh v2（原定 Python + Textual，同日废弃） | [ADR-0001](./adr/0001-go-bubbletea-stack.md) |
| Q2 | 首版支持的 Xray-core 版本范围 | 只对齐仓库内源码版本 26.11.9 | [ADR-0003](./adr/0003-single-version-alignment.md) |
| Q3 | `env`、`metrics`、`fakeDns`、`observatory` 等顶层段首版是否提供结构化编辑 | 不提供，只保证原样保留 | [design/config-spec.md](./design/config-spec.md) |
| Q4 | `routing.script`、`dns.script` 等脚本字段如何编辑 | 只提供多行文本编辑，不做语法检查 | [design/tui.md](./design/tui.md) §4.5 |
| Q5 | 受管配置的存放位置 | 应用数据目录，导入时复制，原文件不动 | [design/storage.md](./design/storage.md) |
| Q6 | 是否提供「模板」与版本间迁移 | 不进入首版任何里程碑 | [development-plan.md](./development-plan.md) |
| Q7 | 导入带注释的配置后，注释是否保留 | **保留**，按原位写回；缩进与空白行不保证 | [ADR-0005](./adr/0005-jsonc-ordered-value-tree.md) |
| Q8 | 键名大小写不一致如何处理 | 精确匹配优先、大小写不敏感兜底，并保留原始拼写 | [ADR-0005](./adr/0005-jsonc-ordered-value-tree.md) |
| Q9 | 字段声明放在哪里 | 声明表是键名与约束的唯一事实来源，结构体不参与编解码 | [ADR-0006](./adr/0006-field-spec-single-source.md) |

仍然待确认的事项：依赖批准、module path、分发渠道、最低 Go 版本、`reference/` 的上游提交号（见 [architecture.md](./architecture.md) §9）；以及 `vmess` / `shadowsocks` 是否降为 P1（见 [development-plan.md](./development-plan.md)）。
