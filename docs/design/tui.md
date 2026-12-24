# 详细设计：TUI 交互

> 上位文档：[architecture.md](../architecture.md)。需求：spec.md §4.5。
> 框架：Bubble Tea v2 + Bubbles v2 + Lip Gloss v2，表单用 huh v2（[ADR-0001](../adr/0001-go-bubbletea-stack.md)）。

## 1. 设计原则

交互的硬性规则见 [development/tui-rules.md](../development/tui-rules.md)（唯一出处）。本文件描述实现方式与屏幕结构，不重复规则。

### 1.1 框架与实现要点

Textual 自带的屏幕栈、焦点管理、模态与控件，在 Bubble Tea 里需要自己搭：

| 能力 | 实现方式 |
|---|---|
| 屏幕栈 | 根模型 `tui.App` 持有 `[]Screen`；每个 `Screen` 实现 `Update(msg) (Screen, tea.Cmd)` 与 `View() string`。`Esc` 出栈，进入子屏幕入栈 |
| 全局按键 | 在根模型拦截（`Ctrl+S` / `Ctrl+V` / `Ctrl+P` / `?` / `Ctrl+Q`），其余消息转发给栈顶屏幕 |
| 终端缩放 | `tea.WindowSizeMsg` 广播给栈上所有屏幕（布局需要提前知道尺寸） |
| 模态 | 确认框、三选一作为栈顶 overlay 屏幕，出栈后恢复下层 |
| 布局 | Lip Gloss（`JoinHorizontal` / `JoinVertical` / `Place` + 百分比宽度），不写死列数行数 |
| 表单 | huh v2 的 `Form` + `Group`，字段由声明表生成 |
| 自写控件 | 标签选择器、有序列表（`J`/`K`）、端口列表、未知字段查看器、问题列表 |

**M0.5 切片必须验证的风险点**：huh 的表单模型与本项目的屏幕栈如何配合；切换协议后字段集合变化时表单如何重建；问题列表 `Enter` 跳转到具体字段的焦点定位。

## 2. 按键模型

按键定义只在 `tui/keys.go` 中出现一次，各屏幕引用；帮助面板与校验面板底部提示从同一来源生成（见 `keyHints()` / `helpText()` / `footerText()`）。

| 按键 | 作用 | 适用 |
|---|---|---|
| `↑` `↓` `←` `→` | 移动焦点 / 选择 | 全局 |
| `Enter` | 进入 / 下一项；表单最后一个可聚焦字段上等同应用并返回 | 全局 |
| `Tab` / `Shift+Tab` | 表单字段间移动；末字段按 `Tab` 循环回第一字段 | 表单 |
| `Esc` | 取消当前输入；无输入时返回上级 | 全局 |
| `n` | 新建配置（空白 / 模板）或添加条目 | 配置库 / 条目列表 |
| `c` | 复制当前出站 / 路由规则，插入到源条目之后 | 出站 / routing 列表 |
| `t` | 选择 outboundTag / balancerTag，或打开回收站（配置库） | routing / 配置库 |
| `R` | 查看 DNS server tag 关联的 routing 规则 | DNS 列表 |
| `d` | 删除（弹确认） | 列表 |
| `J` / `K` | 下移 / 上移当前项 | 有序列表（入站、出站、规则） |
| `u` | 还原当前条目的未保存修改 | 条目列表 |
| `Ctrl+G` | 打开协议 settings 的条目列表 | 协议表单 |
| `Ctrl+S` | 保存当前配置 | 全局 |
| `Ctrl+V` | 运行全量校验 | 全局 |
| `Ctrl+P` | 预览原始 JSON | 全局 |
| `Ctrl+E` | 导出文件 | 全局 |
| `Ctrl+T` | 编辑传输设置 | 协议表单 |
| `F4` | 编辑完整 settings JSON；文本输入期间也不与字符输入冲突 | 协议表单 |
| `F5` | 预览当前编辑块的键值；结构体与数组折叠为摘要，不嵌套展开 | 条目列表 / 协议表单 |
| `F1` | 选择当前聚焦字段的可选值（协议 / `FieldSpec.Enum`） | 表单 |
| `F2` | 查看未支持字段（只读） | 协议表单 |
| `F3` | 打开字段导航；在字段屏查看规则说明与出处 | 总览 / 字段 |
| `Ctrl+N` | 用本机 Xray 生成 UUID / X25519 值并写入当前聚焦字段 | 字段 / 条目表单 |
| `p` | 显示 / 隐藏凭据 | 条目 / 字段列表 |
| `e` | 编辑当前条目的完整 JSON | routing / DNS / balancer 等段列表 |
| `Ctrl+L` | 编辑 policy 级别 | policy 表单 |
| `,` | Xray 设置 | 配置库 |
| `r` | 重新校验 | 校验面板 |
| `/` | 搜索预览内容 | JSON 预览 |
| `PgUp` / `PgDn` | 向上 / 向下滚动预览 | JSON 预览 |
| `?` | 帮助 | 全局 |
| `Ctrl+Q` | 退出 | 全局 |

约定：

- 小写字母是上下文操作，`Ctrl+` 组合是全局操作。
- 同一按键在所有屏幕含义一致；某屏幕需要额外按键时，必须在其底部状态栏显示。
- 与 Bubbles / huh 内置绑定冲突的按键在 `tui/app.go` 中统一处理，避免两套行为。

## 3. 屏幕与导航结构

```
ConfigList（配置列表）
 ├─ ImportDialog / ExportDialog
 ├─ Settings（设置）
 └─ ConfigOverview（配置总览）
     ├─ FieldNav ── FieldNav / FieldList ── FieldScalarForm
     │    └─ FieldInfo（只读说明）
     ├─ LogForm
     ├─ InboundList ── InboundForm ── ProtocolForm ── StreamForm / EntryList ── EntryForm
     ├─ OutboundList ─ OutboundForm ─ ProtocolForm ── StreamForm / EntryList ── EntryForm
     ├─ RoutingList ── RuleForm / BalancerForm
     ├─ DnsForm ── DnsServerForm
     ├─ PolicyForm
     ├─ JsonPreview
     └─ ValidationPanel（问题列表）
```

### 3.1 导航栈

- 屏幕按栈管理，`Esc` 出栈，进入子屏幕入栈。
- 所有编辑直接作用于 `AppSession.Working`（当前配置的工作副本），不维护多份副本。

### 3.2 草稿与还原

- 进入某个条目的表单时，为该条目保存一份 `jsonx.Value` 快照。
- `Esc` 返回列表：**修改保留**，该条目带 `*` 标记。
- 再次进入表单，看到的就是当前工作副本里的值。
- 在列表中按 `u`：**还原该条目**，写回快照并清除 `*`。
- 对列表执行保存、切换配置或退出时，对所有带 `*` 的条目统一提示。

> 修订说明：原方案是「每表单一份工作副本 + 应用/取消」的两级提交，需要按路径（如 `inbounds[1]`）维护多份副本，而列表的删除与 `J`/`K` 排序会让路径键错位。改为「单一工作副本 + 进入时快照」后，草稿归属不再依赖下标，也不需要多份副本，同时仍满足 T-3（返回不丢修改）并额外提供了逐条还原。

### 3.3 离开时的表态

有未保存修改时，弹出三选一：**保存并继续 / 放弃修改 / 取消**。在任一子屏幕按 `Ctrl+Q` 同样触发。

## 4. 关键屏幕

### 4.1 配置列表

```
┌─ XrayForge ─────────────────────────── Xray: 可用 (26.12.22) ─┐
│  配置                                  修改时间      问题      │
│ › server-vless                        12-07 11:30   ⚠ 2      │
│   client-home                         12-06 09:12   ✓ 0      │
│   lab-dokodemo                        11-28 22:40   ✗ 1      │
│                                                              │
│                                                              │
├──────────────────────────────────────────────────────────────┤
│ Enter 打开  n 新建  i 导入  d 删除  , 设置  ? 帮助  Ctrl+Q 退出│
└──────────────────────────────────────────────────────────────┘
```

Xray 状态显示来自 [xray-integration.md](./xray-integration.md) §2。非 `Ready` 时显示为高亮警告，例如 `Xray: 未配置（按 , 设置）`。

配置库 `n` 先进入模板选择屏：首项是空白配置，其后是 `app.ListTemplates()` 返回的 28 份内置模板（14 份客户端、14 份服务端）；`Enter` 调用 `CreateFromTemplate` 并打开新会话，`Esc` 只返回列表不创建。模板声明留在 `app` 层，TUI 仅通过 `ConfigServiceView` 读取，不在表现层解析 JSONC。模板出处统一写上游 `https://github.com/XTLS/Xray-examples`，不以本地路径指代；产物与手工配置共用同一工作副本与表单，来源说明见 [ADR-0012](../adr/0012-template-expansion-and-protocol-picker.md) 与 [ADR-0014](../adr/0014-server-templates-and-field-navigation.md)。

### 4.2 配置总览

```
┌─ server-vless * ────────────────────────────── Xray: 可用 ──┐
│  段                       条目        问题                     │
│ › log                     —           0                      │
│   inbounds                2           ⚠ 1                     │
│   outbounds               3           ✗ 1                     │
│   routing                 5 条规则    0                      │
│   dns                     2           0                      │
│   policy                  —           0                      │
│   api · stats             未支持（原样保留）                   │
│   env · metrics           未支持（原样保留）                   │
│   reverse                 已移除（会导致启动失败）              │
│                                                              │
│  未保存: inbounds[1]                                          │
├──────────────────────────────────────────────────────────────┤
│ F3 字段  Ctrl+V 校验  Ctrl+P 预览 JSON  Ctrl+S 保存  ? 帮助  Esc 返回 │
└──────────────────────────────────────────────────────────────┘
```

- 「未支持（原样保留）」与「已移除」必须分两种标记：前者是本工具暂不提供表单，后者是 Xray 会拒绝。
- 未核实字段数量在段名右侧以 `未核实 N` 提示（见 §4.4）。

### 4.3 条目列表（入站 / 出站）

```
┌─ inbounds ───────────────────────────────────────────────────┐
│    协议      监听            端口     标签              问题   │
│ ›  vless     0.0.0.0          443     vless-in          0    │
│    socks   * 127.0.0.1        1080     local-socks       ⚠ 1   │
│    (未支持)  —                 —       old-tunnel       —    │
│    (未知协议) —                 —       weird            ✗ 1   │
│                                                              │
├──────────────────────────────────────────────────────────────┤
│ Enter 编辑  n 添加  d 删除  J/K 排序  u 还原  Esc 返回        │
└──────────────────────────────────────────────────────────────┘
```

- `*` 表示该条目有未保存修改。
- **三种状态要分清**：
  - 已知协议：正常显示。
  - 26.12.22 存在但首版不支持（如 `wireguard`）：`(未支持)`，可进入只读查看，可删除、可排序。
  - 26.12.22 不存在的协议名：`(未知协议)` 并带 error，Xray 会拒绝该配置。
- 删除有 `tag` 的条目时，确认框列出引用它的路由规则（来自 `domain/refs.go`）。

### 4.4 协议表单

```
┌─ inbounds[0] · vless ────────────────────────────────────────┐
│  协议        [vless        ▾]                                │
│  监听        [0.0.0.0          ]  端口 [443      ]            │
│  标签        [vless-in          ]                            │
│                                                              │
│  ── settings ──────────────────────────────────────────────  │
│ › 解密方式    [none        ▾]                                │
│   回落        [                                        ]     │
│   用户        1 项  [Enter 编辑]                              │
│                                                              │
│  ── streamSettings ── TLS · tcp       [Enter 编辑]           │
│  ── sniffing ── 已启用                     [Enter 编辑]      │
│                                                              │
│  未核实字段 2 个 · 未支持字段 3 个 [Enter 查看]                 │
│  ⚠ users[0]: 缺少 id — 填写 UUID                             │
├──────────────────────────────────────────────────────────────┤
│ Enter 应用  Esc 返回（保留修改）  Ctrl+V 校验                 │
└──────────────────────────────────────────────────────────────┘
```

表单规则：

- 字段顺序按声明表顺序（即 Xray 源码中结构体的字段顺序），不自行重排。
- 字段留空表示「不写出该键」（`unset`）。
- **`null` 只读**：导入时是 `null` 的字段显示为 `null（保留）`，首版不提供写 `null` 的入口（OQ-11 已关闭：确认不提供）。清空该字段即回到 `unset`。
- 字段下方以灰字显示 Xray 的默认值，仅当该默认值 `Verified=true`。
- **`Verified=false` 的字段带 `未核实` 徽标**：可以编辑、可以往返，但不会有必填/取值校验，界面要让用户知道这一点。
- `F1` 是上下文相关的字段选值键：协议字段列出 `domain.ProtocolNames` 并区分「支持（有表单）」与「Xray 清单存在，未支持」；有 `FieldSpec.Enum` 的标量字段列出已声明取值，过滤 `RemovedEnum` 与 `ShapeRaw`。`↑↓/j/k` 移动、`Enter` 选中、`Esc` 返回且不丢草稿。选中协议后空白新条目载入默认 settings，已有 `Raw` 原样保留；清单数据来自声明表同一登记处，默认 settings 来自 `app.ProtocolDefault`。写回复用各表单 `*string` 绑定与原 `commit()`，并把新值同步回 `huh.Input` 的内部缓冲与已渲染视图，避免后续按键用旧缓冲覆盖或页面停留在旧值；选值屏收到文字输入时提示返回后编辑，不静默丢键。不改 Raw 的其他键。
- 字段标题带 `（必填）` / `（可选）` 标注；`Verified=false` 的字段保留 `（未核实）` 徽标。多行 Text 的 `Enter` 用于换行，`Tab` 切换字段；单行表单在最后一个可聚焦字段按 `Enter` 等同应用并返回，避免提交 `huh` 表单后出现空白视图。
- **值规则与输入即校验**：字段的值约束由 `domain.ValueRule` 表达（形态 + 枚举 + 范围 + 命名 Pattern），声明表是唯一来源。写入前调用 `domain.ValidateValue`，非法值当场被拒、**不写回**，并在表单底部给出「位置 + 原因 + 下一步」。可枚举的字段用 `F1` 选值；自由编辑的字段按形态校验（如 `port` 拒绝字母、`listen` 只接受 IP 字面量 / `localhost` / Unix socket 路径）。规则实现集中在 `domain`，编辑层与校验层共用，避免两处漂移。
- 已展开的列表字段（`users`、`clients`、`accounts`）在表单里以可聚焦的条目入口出现，显示条目数与 `Enter` / `Ctrl+G` 提示，不生成标量绑定；`Enter` 打开当前聚焦的列表，`Ctrl+G` 打开按声明表驱动的条目列表总入口，支持 `n` 新增、`d` 删除、`J`/`K` 排序、`Tab`/`Shift+Tab` 双向循环切换列表、`p` 显示/隐藏凭据、`Enter` 逐条编辑。列表改动直接写入工作副本，`Esc`/`Ctrl+S` 返回时协议表单重建以刷新条目数。入口字段不参与提交，避免把提示文字写进配置。
- 条目表单中 `Pattern: xray-uuid` 的字段（VLESS / VMess 的 `id`）按 `Ctrl+N` 调用本机 Xray 生成，写回当前聚焦输入缓冲并在 `Esc` 返回时提交；Xray 未配置或命令不可用时给出提示、不改动字段，仍可手工填写。
- 底部提示行常驻显示当前屏幕操作提示；有消息时消息另起一行追加，不替换操作提示。
- 未展开的列表字段不占主表单步骤；原值不丢，按 `F4` 查看/编辑完整 settings JSON。
- 未知字段不显示在主表单里，底部提示提供 `F2` 只读查看器；`F2` 与 `F4` 都不占表单步骤。
- 校验信息显示在表单底部，光标停在对应字段时显示该字段的问题与建议。
- 编辑时实时跑结构、字段、语义、引用四级校验（见 [validation.md](./validation.md) §2），原生校验只在 `Ctrl+V` 时跑。
- 切换协议时按 [domain-model.md](./domain-model.md) §6 的规则处理 `settings`，任何情况下不丢数据。

### 4.5 路由规则表单

- 匹配条件分为若干组，每组是一个可增删条目的列表（域名、IP、端口、网络、来源、入站标签、协议、用户等）。
- 标签类字段（`inboundTag`、`outboundTag`）是选择器：从现有标签中选，允许手输以支持尚未创建的标签。
- 规则的匹配顺序就是列表顺序，`J` / `K` 调整。
- `script` 字段是多行文本编辑，保存时不做语法检查；提示「脚本语法由 Xray 原生校验检查」。

### 4.6 校验面板

```
┌─ 校验结果 ──────────────────────── Xray: 可用 (26.12.22) ─────┐
│  ✗ 2   ⚠ 1   ✓ 通过 0                                          │
│                                                              │
│  ✗ outbounds[2].settings.vnext[0].address                    │
│    必填字段缺失 → 填写服务器地址              [Enter 前往]     │
│  ✗ $  (xray)                                                  │
│    Failed to start: main: failed to load config …            │
│  ⚠ inbounds[0].port                                           │
│    与 inbounds[1] 的端口区间重叠                              │
├──────────────────────────────────────────────────────────────┤
│ Enter 前往对应位置  r 重新校验  Esc 返回                       │
└──────────────────────────────────────────────────────────────┘
```

- 按 error → warning → info 排序，同级按路径排序。
- `Enter` 跳转到 `Issue.Path` 对应的表单并聚焦字段；路径无法定位时提示「无法自动定位」。
- 原生校验不可用时，面板顶部显示原因，而不是显示「通过」。
- 被版本降级的问题（`Downgraded=true`）标注「按 26.12.22 整理的规则，当前二进制为 x.y.z」。

### 4.7 JSON 预览

只读的全文视图，内容是当前工作副本的序列化结果，支持搜索。凭据字段在此视图中**原样显示**——它是用户自己的配置，预览的目的就是核对将要写出的内容。

#### 4.7.1 块预览（F5）

`F5` 预览**当前编辑块**的键值：条目列表按 `F5` 预览光标所在条目，协议表单按 `F5` 预览当前条目。结构体与数组**折叠为摘要**（`… 3 个键` / `… 2 项`），不嵌套展开内部键值——它回答的是「这一块有哪些键、各是什么形态」，不是全文。需要全文时用 `Ctrl+P`。

```
inbound[0] · 块预览  6 个键（结构体与数组已折叠）

› protocol                string    vless
  listen                  string    0.0.0.0
  port                    number    443
  settings                object    … 1 个键
  streamSettings          object    … 2 个键
  tag                     string    in
```

块预览是只读的，不修改会话；`Esc` 返回。

### 4.8 导入 / 导出

| 步骤 | 导入 | 导出 |
|---|---|---|
| 1 | 输入或选择文件路径 | 输入目标路径（默认补 `.json`） |
| 2 | 语法检查；失败显示行列 | 运行校验；有 error 时选择「仍然导出 / 返回修改」 |
| 3 | 显示摘要：入站数、出站数、规则数、**注释数**、未支持项 | 目标已存在 → 显示其修改时间并确认 |
| 4 | 确认导入 | 完成或失败信息 |

导入摘要必须显示注释数量与「注释会原样保留」的说明（见 [ADR-0005](../adr/0005-jsonc-ordered-value-tree.md)）；若实现降级为不保留注释，此处必须改为醒目提示。

### 4.9 字段导航与强类型列表

字段导航从 `domain.ConfigSpec` 出发，用 `FieldSpec` / `TypeSpec` 逐层展开当前工作副本；只展开 `Verified` 的强类型对象、列表与标量。`ShapeRaw` 字段显示为「原样 JSON · 用 F4 编辑」，不在本屏改写；未设置的对象仅在用户按 `n` 时创建，避免浏览改变三态。

- `FieldNav`：按路径展示字段摘要，`Enter` 进入对象、列表或标量表单；`F1` 打开来自声明表的枚举选值，`F3` 打开字段说明，`Ctrl+N` 调用生成器，`p` 显隐凭据。
- `FieldScalarForm`：只绑定一个字段，复用 `setScalarFromString` 写回；`Esc` 返回时提交，`F1` 与生成结果同步回当前输入缓冲，避免后续按键用旧缓冲覆盖。
- `FieldList`：强类型对象列表，`Enter` 编辑条目，`n` 新增，`d` 删除确认，`J`/`K` 排序，`p` 显隐凭据。新增条目先编辑临时对象，首次实际写回后才追加，取消不留空条目。列表标签优先取已声明的 `email` / `user` / `method` / `id` / `password` 标量，凭据字段默认掩码。
- `FieldInfo`：只读展示字段形状、必填、可选值、规则、版本边界与键名/约束出处；不重复未核实字段的语义猜测。
- 生成器：类型在 app 层暴露为 `app.GenerateKind`，TUI 只调用 `SettingsServiceView.Generate`；app 层转交 `xray.Runner.Generate`，执行 `xray uuid` 或 `xray x25519` 并解析已登记的 `[reference.md](../reference.md)` 输出格式。错误只给出设置路径或手工填写建议，不输出生成值，凭据不进日志。同一入口也用于条目表单的聚焦字段（见 §4.4）。见 [ADR-0014](../adr/0014-server-templates-and-field-navigation.md)。

### 4.10 传输设置

`Ctrl+T` 打开 `streamSettings` 编辑器。字段按用途分组展示，并默认只显示与当前 `network` / `security` 兼容的字段，避免二十个平铺字段难以辨认：

```
streamSettings · inbounds[0]  network=ws security=tls

› network          基础  ws  F1 选值
  security         基础  tls  F1 选值
  tlsSettings      安全  {"serverName":"example.com"}
  wsSettings       传输  {"path":"/ws"}
  sockopt          高级  未设置 · Enter 编辑 JSON
```

- `↑` / `↓` 或 `j` / `k` 移动，`Tab` / `Shift+Tab` 循环切换字段；`Enter` 编辑：标量字段打开单字段表单，`ShapeRaw` 字段打开结构化子对象编辑器（`finalmask` 的 tcp/udp/quicParams 与 mask 元素也可递归展开，mask.settings 等类型随 `type` 变化的参数保留 JSON 编辑）。
- 默认视图只保留兼容字段与 `sockopt`；底部显示被隐藏的数量。按 `a` 切换全量视图，不兼容字段前标注原因（如 `[仅 network=grpc 时生效]`），已填写的值不会因切换或改选项被删除。
- 兼容判定只依据 `reference/` 对齐版本源码：`method` 覆盖 `network`；`raw`/`tcp`、`xhttp`/`splithttp`、`kcp`/`mkcp`、`ws`/`websocket` 为别名；`security=reality` 时 `realitySettings` 保持可见，`network` 不受支持时在标题下给出警告（见 [transport_internet.go](../../reference/Xray-core-latest/infra/conf/transport_internet.go) L18-L48、L82-L152）。
- 标量字段支持 `F1` 选值；选中后立即刷新列表与表单视图，不依赖后续按键触发重绘。
- `tlsSettings`、`realitySettings`、各传输设置与 `sockopt` 等 Raw 子对象 `Enter` 后进入「键 / 类型 / 当前值」列表：`string` / `number` / `bool` 按单行输入编辑，已核实枚举（如 XHTTP `mode`、sockopt `domainStrategy`、证书 `usage`）用 `F1` 选值；`object` / `array` 逐层进入，对象/数组节点可新增成员或元素，`d` 删除当前成员，`h` / `Esc` 返回上级。`e` 或 `F4` 打开当前节点的完整 JSON 编辑器。只改写目标节点，其余键的顺序、注释与未知键保持不变；空子对象在首次写入时才创建。
- 字段元数据来自 `domain.RawObjectSpecs` / `RawNestedObjectSpec`：覆盖 TLS、REALITY、RAW/TCP、XHTTP/SplitHTTP、mKCP、gRPC、WS、HTTPUpgrade、Hysteria、MASQUE、XDrive、sockopt，以及 certificates、xmux、happyEyeballs、s3、masquerade、warp、customSockopt 等嵌套对象。已核实字段在光标行下显示说明，私钥/口令默认掩码；未登记键仍可编辑并明确标注「未登记」，不猜测语义。字段级范围约束继续由 `field.*` 规则和 Xray 原生校验负责，不在 TUI 复制一份易漂移的范围表。
- `address`（`Optional[jsonx.Value]`）与 `port`（`uint16`）使用专用标量表单，`method` 复用枚举表单。协议表单末尾的「传输设置 streamSettings」是可聚焦入口，`Enter` 与 `Ctrl+T` 均可进入。
- 传输设置屏底部列出当前兼容传输下各子对象**已核实的键名与数量**（如「TLS（19 键）：allowInsecure certificates …」），让用户在进入子对象前就知道该配置支持哪些键，不必逐个 `Enter` 进去才发现。键名来自声明表，未登记的键仍原样保留。
- JSON 编辑器按终端高度铺满可视区，随窗口缩放调整，底部显示总行数与即时「语法：可解析 / 错误」状态；内容超出可视区时提示 `PgUp` / `PgDn` 滚动。`Enter` 只换行，`Ctrl+S` 保存并校验语法，`Esc` 返回；`streamSettings` 为空时只在用户实际写入后创建，浏览不改变三态。

## 5. 状态与数据流

```
tui.App（根模型，持有屏幕栈）
  └─ AppSession（app 层注入）
       ├─ Working   *domain.Config            工作副本
       ├─ Snapshots map[ItemID]jsonx.Value    进入表单时的条目快照
       ├─ Dirty     bool                      是否有未保存修改
       └─ Services  config / validation / settings
```

- TUI 控件不保存领域对象副本，只持有会话与游标（`domain.Cursor`，见 [domain-model.md](./domain-model.md) §7）；显示值从会话读取。
- TUI 不直接调用 `storage`、`xray`、`serialization`。

## 6. 缩放与布局

- 布局用 Lip Gloss 描述（百分比宽度、`flex` 式分配），不写死列数与行数。
- 最小可用尺寸为 80×24；低于此尺寸时显示提示「终端过小」，不尝试挤压布局。
- 表格列宽按可用宽度分配，窄屏下隐藏次要列（如「问题」列并入主列标记）。
- 长文本（标签列表、脚本）换行显示，不截断内容。

## 7. 可访问性与稳健性

- 颜色不是唯一的信息载体：error / warning 同时用 `✗` / `⚠` 符号区分。
- 不依赖 256 色或真彩色；单色终端下信息完整。
- 偶数宽度字符（中文）的标签列对齐交给 Lip Gloss 的宽度计算，**不自行计算宽度**；M0.5 切片必须实测。

## 8. 测试

界面测试采用直接驱动根模型 `Update` / `View`（OQ-17 已关闭），不启动 Program、不 mock 屏幕；真实终端表现由手工清单补足：

| 测试 | 内容 |
|---|---|
| 导航 | 列表 → 总览 → 段 → 表单 → 返回，各步屏幕正确 |
| 草稿保留 | 填一半按 `Esc` 返回，再进入，内容仍在 |
| 还原条目 | 修改后按 `u`，内容回到进入表单时的状态 |
| 离开表态 | 有修改时切换配置出现三选一；三选一各分支行为正确 |
| 校验跳转 | 从校验面板 `Enter` 到达正确字段 |
| 缩放 | 80×24、120×40、200×60 三种尺寸下的结构断言：标题与关键内容可见、窄屏提示正确；不逐帧比对 ANSI 输出 |
| 按键一致性 | 遍历所有屏幕，断言全局按键绑定一致 |
| 字段导航 | 从总览逐层进入强类型对象、列表与标量；枚举/生成写回、三态保留、Raw 只读提示、列表增删改序与凭据掩码 |

不引入 golden 机制（OQ-17 已关闭）：真实终端的逐帧表现由 [test.md](../test.md) §7 手工清单补足，避免大量 ANSI 噪声与基准维护成本。此前「三种尺寸 golden 输出 + `-update`」的要求随本次修订取消。
