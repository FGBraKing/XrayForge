# 使用指南

> 面向日常使用：从创建或导入配置，到编辑、校验、预览、导出与管理。
> 安装、Xray 路径配置、升级与卸载见 [deployment.md](./deployment.md)；界面结构与按键的详细设计见 [design/tui.md](./design/tui.md)。
> 本工具只读写配置文件，不启动、不守护 Xray 进程，也不管理订阅或远程部署（边界见 [intent.md](./intent.md) §5）。

## 1. 启动与界面

```bash
xrayforge                 # 打开配置库
xrayforge ./config.jsonc  # 直接打开文件（Ctrl+S 后才存入配置库）
xrayforge --version       # 显示版本
```

界面由三部分组成：

- **顶部**：版本与面包屑，显示当前层级，例如「配置库 › 配置总览 › inbounds › 表单」。
- **中部**：当前屏幕内容。
- **底部**：当前屏幕可用的按键提示；有操作结果或错误时，提示会临时替换为消息。

按 `?` 打开帮助面板，按 `Ctrl+Q` 退出。终端小于 80×24 时会显示「终端过小」，调整终端尺寸即可。

配置库顶部显示 Xray 状态（`可用 (x.y.z)` / `未就绪`），列表显示配置名、修改时间、入站/出站数量与最近一次校验状态：

| 标记 | 含义 |
|---|---|
| `未校验` | 尚未运行过校验 |
| `✓ 0` | 最近一次校验无问题 |
| `⚠ n` | 有 n 个 warning |
| `✗ n` | 有 n 个 error |

## 2. 配置库

| 按键 | 操作 |
|---|---|
| `↑` / `↓` 或 `k` / `j` | 移动光标 |
| `Enter` | 打开当前配置 |
| `n` | 新建配置：先选空白配置或内置模板 |
| `i` | 导入 JSON / JSONC 文件 |
| `r` | 重命名当前配置（只改显示名，不改内容） |
| `c` | 复制当前配置并要求新名称 |
| `d` | 删除当前配置（需确认，移入回收站） |
| `t` | 打开回收站并恢复单份配置 |
| `T` | 清空回收站（需确认，不可在应用内恢复） |
| `,` | Xray 设置 |
| `?` | 帮助 |
| `Ctrl+Q` | 退出 |

### 2.1 新建

按 `n` 打开新建选择屏，`↑` / `↓` 或 `j` / `k` 选择，`Enter` 创建，`Esc` 返回配置库且不创建任何配置：

- **空白配置**：默认名「未命名配置」，内容只有空的 `inbounds` 与 `outbounds` 数组，不会自动写入 Xray 的默认值。
- **内置模板**：从上游 `https://github.com/XTLS/Xray-examples` 精选并脱敏的整份配置，共 28 份，其中 14 份客户端场景与 14 份对应的服务端场景，覆盖 SOCKS5、VMess、VLESS、Trojan、Shadowsocks 的典型用法，以及 REALITY、XTLS Vision、XHTTP、gRPC、mKCP 等趋势用法；服务端模板的 TLS 证书路径、REALITY 私钥、用户名密码等均为占位，实际运行前必须替换；配置名取模板名，之后可用 `r` 重命名。

模板里的 `example.com`、`CHANGE_ME`、全零 UUID、示例公钥与路径都是占位值，必须替换成自己的服务器信息； Trojan / VMess 的弃用警告来自 Xray 本身，不影响配置读取。模板生成后与手工配置完全等价：可逐段编辑、校验、保存和导出，返回条目列表后也可用 `u` 还原。来源与替换说明见 [ADR-0011](./adr/0011-builtin-config-templates.md) 与 [ADR-0012](./adr/0012-template-expansion-and-protocol-picker.md)。

### 2.2 导入

按 `i` 输入文件路径，回车后先显示导入摘要：

- 入站数、出站数、路由规则数；
- 注释段数量与未建模顶层段数量；
- 提示「注释、键顺序与原始字面量会原样保留」。

确认后配置被复制进受管配置库，**原文件不会被修改**。导入只接受 `.json` / `.jsonc`：

- 语法错误会拒绝导入并给出行列位置；
- 支持 `//`、`/* */`、`#` 注释；
- 不支持尾逗号、单引号字符串，也不支持 YAML / TOML。

### 2.3 删除与回收站

`d` 删除的是受管副本，不会删除最初导入的外部文件。删除前需确认；删除后进入回收站：

- `t` 打开回收站，`Enter` 恢复当前条目，`Esc` 返回；
- 恢复使用原配置 ID；若该 ID 已被占用，不会覆盖现有配置；
- `T` 清空回收站，不可在应用内恢复。

回收站在启动时自动清理超出保留策略的条目（最近 50 份且不超过 90 天），规则见 [design/storage.md](./design/storage.md) §3.3。

## 3. 配置总览

打开配置后进入总览，显示各段状态与问题数：

| 段 | 操作 |
|---|---|
| `inbounds` | 进入入站列表 |
| `outbounds` | 进入出站列表 |
| `routing` | 编辑路由规则与 balancer |
| `dns` | 编辑 DNS 服务器与顶层字段 |
| `sniffing` | 编辑 sniffing 条目 |
| `log` / `policy` / `api` | 打开对应段表单 |
| `stats` | `Enter` 切换空对象开关；统计项在 policy 与 API services 中配置 |

界面会区分三种状态：

- **未支持（原样保留）**：本工具暂不提供结构化表单，内容不丢，保存后原样写回；
- **已移除**：Xray 已移除的段，存在会导致启动失败；
- **未核实 N**：该段有 N 个字段尚未核实约束，可以编辑与往返，但不会产生必填/取值校验。

其他未知顶层段会列在总览中并标注「原样保留」。按 `F3` 可从总览进入字段导航，逐层展开整份配置，用法见 §4.5。

## 4. 编辑入站与出站

### 4.1 条目列表

| 按键 | 操作 |
|---|---|
| `↑` / `↓` | 移动光标 |
| `Enter` | 编辑当前条目 |
| `n` | 新增条目 |
| `c` | 复制当前 outbound（仅出站列表） |
| `w` | 按使用场景引导生成条目（向导） |
| `d` | 删除条目（需确认） |
| `J` / `K` | 下移 / 上移条目 |
| `u` | 还原当前条目的未保存修改 |
| `p` | 显示 / 隐藏凭据 |
| `Esc` | 返回总览 |

向导场景从官方示例整理而来：入站含 SOCKS、HTTP、VLESS、VMess、Trojan、Shadowsocks、端口转发；出站含 freedom、VLESS、SOCKS、VMess、Trojan、Shadowsocks、blackhole。生成后直接进入表单替换占位值；Trojan / VMess 入站还需用 `Ctrl+T` 配置传输与证书。

有未保存修改的条目带 `*`。列表会区分已知协议、`（未支持）` 协议与 `（未知协议）`；未知协议会产生 error。

outbound 按 `c` 可复制完整条目（含 settings、streamSettings、sniffing 与未知字段），副本插入源条目之后；tag 自动使用 `<原 tag>-copy`，冲突时追加 `-2`、`-3`。若副本可能被已有 balancer 的前缀 selector 纳入，打开副本后会显示提示。

删除入站或出站时，确认框会列出引用该 tag 的 routing 规则；删除出站还会列出 `fallbackTag` 精确引用和前缀 `selector` 命中的 balancer。引用提示不阻止删除，删除后由引用校验报告悬空目标。

VLESS **出站是扁平单用户**：`address`、`port`、`id`、`encryption` 直接位于 `settings`，没有 `clients` 列表。多客户端在 VLESS **入站**的 `users` / `clients` 中管理：协议表单会直接列出各列表条目数，聚焦后按 `Enter` 进入对应列表，也可按 `Ctrl+G` 打开列表总入口；当 `clients` 非 `null`（包括空数组）且同时存在 `users` 时，表单会提示 `clients` 覆盖 `users`，两个数组仍原样保留。

### 4.2 协议表单

协议表单的字段由声明表生成：

- 字段留空表示不写出该键；
- 导入时为 `null` 的字段显示为只读，清空即回到未设置；
- `Verified=false` 的字段会带「未核实」标记；当前声明表已完成全量核实，正常情况下不会出现；
- 字段标题带 `（必填）` / `（可选）`，便于在多字段表单中快速判断哪些必须填写；
- 单行字段用 `Enter` 进入下一项；在最后一个字段按 `Enter` 等同应用并返回列表，不会出现空白页；多行 JSON / 脚本字段的 `Enter` 用于换行；
- 表单底部显示当前字段的校验问题与建议。

协议表单中的附加操作：

| 按键 | 操作 |
|---|---|
| `Enter` | 聚焦 `users` / `clients` / `accounts` 条目入口时打开对应列表并编辑 |
| `Ctrl+G` | 打开 `users` / `clients` / `accounts` 条目列表总入口 |
| `Ctrl+T` | 编辑 `streamSettings` |
| `Ctrl+K` | 旧形态出站迁移（仅出站） |
| `Ctrl+B` | 显示 / 隐藏凭据 |
| `F4` | 编辑完整 settings JSON（协议表单） |
| `F1` | 选择当前聚焦字段的可选值（协议 / 枚举字段） |
| `F2` | 查看未支持字段（只读，协议表单） |
| `e` | 编辑当前条目的完整 JSON（routing / DNS / balancer 等段列表） |
| `Esc` | 返回列表（修改保留） |

`F1` 作用于**当前聚焦字段**：光标在协议字段时列出协议，在 `logLevel`、`domainStrategy`、`queryStrategy`、`auth`、`flow`、`security`、`method`、`network` 等已声明可选值的字段时列出该字段允许值。`↑` / `↓` 或 `j` / `k` 移动、`Enter` 选中、`Esc` 返回且不丢草稿；选中后当前表单立即刷新显示新值，不需要再按其他键触发重绘。字段没有可选值时会提示，不修改配置。选值屏不接收文字输入，直接打字会提示返回后再编辑；选中枚举值后继续打字会在选中值之后追加，不会把值清空。

选中协议时仍按原规则处理：**只有空白新条目**才载入默认模板；已有配置只切换协议名，`Raw` 中的原值一律保留。未支持协议不套模板，仍可用 `F4` 编辑完整 settings。枚举值只来自已核实声明表，不展示已移除值，也不按「未知值会回退」补出并不存在的选项。

主表单只显示当前协议需要的字段；切协议后不属于新协议的键留在 `Raw`，不会出现在表单里。未展开字段用 `F4` 查看/编辑，未支持字段用 `F2` 只读查看，二者都不占表单步骤。

条目列表内支持 `n` 新增、`d` 删除、`J` / `K` 排序、`Tab` / `Shift+Tab` 循环切换列表、`p` 显隐凭据、`Enter` 编辑。表单字段在末项按 `Tab` 会循环回首项。底部操作提示常驻，提示消息另起一行显示。

按 `Ctrl+T` 打开传输设置（`streamSettings`）：字段按「基础 / 安全 / 传输 / 高级」分组并显示当前值，默认只显示与当前 `network` / `security` 兼容的字段；底部显示被隐藏的数量，按 `a` 可展开全部字段并查看不生效原因。`↑` / `↓` 或 `j` / `k` 移动，`Tab` / `Shift+Tab` 也可循环切换字段。标量字段按 `Enter` 编辑、`F1` 选值；`address`、`port` 使用专用表单；`finalmask` 的 tcp/udp/quicParams 与 mask 元素也可逐层展开，随类型变化的 `settings` 可继续用 JSON 编辑。

`tlsSettings`、`realitySettings`、`sockopt` 等对象字段按 `Enter` 进入「键 / 类型 / 当前值」列表：已核实字段会在光标行下显示说明，私钥和口令默认掩码；枚举值可按 `F1` 选择。对象和数组可逐层进入（例如 `certificates` → `[0]`），`n` 新增键或数组元素，`d` 删除当前项，`h` / `Esc` 返回上级，`e` 编辑当前节点的完整 JSON。未登记的新键不会丢失，会标记为「未登记」并继续原样保留。只改写选中的节点，其他键的顺序与注释不变。JSON 编辑器按终端高度铺满并即时显示语法状态，`PgUp` / `PgDn` 滚动，`Ctrl+S` 保存，`Esc` 返回。

协议表单末尾另有「传输设置 streamSettings」入口，聚焦后按 `Enter` 与 `Ctrl+T` 等价。当前选择与已有配置冲突时，总览会在对应段显示 `⚠`，`Ctrl+V` 的校验结果会列出原因，例如「`streamSettings.grpcSettings` 在当前 `network=ws`、`security=tls` 下不生效」；`security=reality` 搭配不支持的 `network` 会给出 error。原值不会自动删除。

### 4.3 旧形态出站迁移

对 VMess / VLESS / Shadowsocks / Trojan / Socks 的单服务器出站，`Ctrl+K` 可以把旧形态 `settings.vnext` / `settings.servers` 迁移为扁平 `settings`：

1. 先显示迁移后的 JSON 预览；
2. 确认后应用；
3. 迁移后在出站列表中按 `u` 还原到迁移前条目。

多服务器、目标键冲突等不安全情况会中止；未知子键会保留并告警。规则见 [ADR-0008](./adr/0008-legacy-outbound-migration.md)。

### 4.4 未支持与未知内容

- 未支持协议、未支持段、未知字段都会原样保留；
- 未知字段不出现在主表单中，底部提示提供 `F2` 只读查看器；
- 已展开的列表字段在协议表单中直接显示条目数，`Enter` 进入对应列表，`Ctrl+G` 打开总入口；未展开的列表字段不占表单步骤，可按 `F4` 查看/编辑完整 settings JSON。

### 4.5 字段导航

在配置总览按 `F3` 打开字段导航，按声明表从顶层逐层展开配置，不依赖当前处于哪个协议表单。

| 屏幕 | 按键 | 操作 |
|---|---|---|
| 字段导航 | `↑` / `↓` 或 `j` / `k` | 移动字段 |
| 字段导航 | `Enter` | 展开对象、打开列表或编辑标量 |
| 字段导航 | `n` | 新建尚未设置的对象 |
| 字段导航 | `F1` | 对有可选值的标量打开选值屏 |
| 字段导航 / 标量表单 | `F3` | 查看字段说明、已核实约束与出处 |
| 字段导航 / 标量表单 | `Ctrl+N` | 用本机 Xray 生成 UUID / X25519 私钥或公钥并写入字段 |
| 字段导航 / 列表 | `p` | 显示 / 隐藏凭据 |
| 强类型列表 | `Enter` / `n` / `d` / `J` / `K` | 编辑 / 新增 / 删除（需确认）/ 下移 / 上移条目 |
| 任意子屏 | `Esc` | 返回上级；标量表单返回时写回字段 |

字段导航只展开已核实的强类型结构。遇到未展开的 Raw 字段会显示「原样 JSON · 用 F4 编辑」，内容原样保留，仍到对应表单按 `F4` 查看/编辑完整 JSON。未设置的对象不会因浏览而创建；强类型列表的新条目先临时编辑，首次实际写回后才追加。生成值来自 `xray uuid` / `xray x25519`，未配置可用二进制时只提示设置路径或手工填写，不猜测生成值，也不把凭据写进日志。

## 5. 路由、DNS、Policy 与 Sniffing

| 屏幕 | 常用按键 |
|---|---|
| routing | `Enter` 编辑规则，`t` 选择目标，`c` 复制规则，`e` 完整 JSON，`n` 新增，`d` 删除，`J` / `K` 调整顺序，`b` 管理 balancer，`f` 段设置 |
| dns | `Enter` 编辑服务器，`R` 查看关联路由规则，`e` 完整 JSON，`n` 新增，`d` 删除，`f` 顶层字段 |
| policy | 段表单内按 `Ctrl+L` 编辑 levels |
| sniffing | `Enter` 编辑条目，`n` 新增，`d` 删除 |

路由规则的列表顺序就是匹配顺序，导出时保持一致。按 `t` 可从现有 outbound / balancer 中选择目标，也可手输尚未创建的 tag 或清除目标；选择后会保持 `outboundTag` 与 `balancerTag` 互斥，不影响其他匹配条件。按 `c` 可复制整条规则到源规则之后，再用 `J` / `K` 调整顺序。

DNS 列表显示每个 server 的 tag、`domains` 数量和引用它的 routing 规则数。按 `R` 查看精确包含该 tag 的 `inboundTag` 规则，Enter 跳转编辑；在关联页按 `n` 会追加一条只预填该 `inboundTag` 的规则并打开目标选择器。DNS server 未设置 tag 时需先补 tag。`dns.servers[].domains` 决定域名由哪个 DNS server 解析，不会自动生成流量路由；routing 规则仍决定流量去向。

标签类字段可从现有标签中选择，也允许手输；脚本字段（`routing.script`、`dns.script`）只提供多行文本编辑，语法由 Xray 原生校验检查。

## 6. 校验

编辑过程中的本地校验会实时反映在总览的问题数和表单底部的字段提示中。按 `Ctrl+V` 运行全量校验，包含六个层级：

1. 结构；
2. 字段；
3. 语义；
4. 引用；
5. 版本；
6. Xray 原生校验（`xray run -test`）。

校验结果面板按 error → warning → info 排序：

| 按键 | 操作 |
|---|---|
| `↑` / `↓` | 移动问题光标 |
| `Enter` | 跳转到对应字段或屏幕 |
| `r` | 重新校验 |
| `Esc` | 返回 |

原生校验不可用时，面板会显示原因，而不是显示「通过」。Xray 二进制版本与 26.12.22 不一致时，字段与语义类 error 会降级为 warning；规则见 [version-compatibility.md](./version-compatibility.md)。

## 7. 预览、保存与导出

### 7.1 预览

按 `Ctrl+P` 查看当前配置序列化后的 JSON：

- `/` 搜索；
- `PgUp` / `PgDn` 滚动；
- 预览中凭据按原样显示，因为这里的目的就是核对将要写出的内容。

### 7.2 保存

按 `Ctrl+S` 把工作副本写回配置库。写入使用临时文件加原子替换；失败时原文件保持不变。正在编辑 JSON 或设置页时，`Ctrl+S` 分别保存当前 JSON / 设置，而不是整个配置。

### 7.3 导出

按 `Ctrl+E` 导出为 Xray 可直接使用的 JSON 文件：

- 默认目标为导入来源路径；没有来源时默认 `xray-config.json`；
- 路径没有扩展名时自动补 `.json`；
- 导出前运行本地校验；存在 error 时默认阻止，需要再次确认才会「仍然导出」；
- 目标已存在且内容相同：提示「内容相同」，不写入；
- 目标已存在且内容不同：要求确认；确认后旧文件备份为 `<目标>.bak`（只保留一份）。

导出的文件不掺入本工具的元数据。覆盖规则详见 [design/storage.md](./design/storage.md) §3.1。

## 8. 未保存修改与退出

- `Esc` 从表单返回列表时，修改保留；条目带 `*`，可再次进入继续编辑；
- 在条目列表按 `u` 还原该条目；
- 有未保存修改时退出或切换配置，会提示三选一：**保存并继续 / 放弃修改 / 取消**；
- 三选一用 `←` / `→` 选择，`Enter` 确认，`Esc` 取消。

## 9. Xray 设置

在配置库按 `,` 打开设置，可配置 Xray 可执行文件、资产目录与证书目录。按 `Ctrl+S` 保存并立即探测；`PATH` 中检测到的 `xray` 只作为建议值，仍需确认。

环境变量 `XRAYFORGE_XRAY_BINARY`、`XRAYFORGE_XRAY_ASSET_DIR`、`XRAYFORGE_XRAY_CERT_DIR` 非空时优先于设置文件，详见 [deployment.md](./deployment.md) §4。

## 10. 常用按键速查

| 场景 | 按键 |
|---|---|
| 全局 | `Ctrl+S` 保存，`Ctrl+V` 校验，`Ctrl+P` 预览，`Ctrl+E` 导出，`?` 帮助，`Ctrl+Q` 退出，`Esc` 返回 |
| 配置库 | `Enter` 打开，`n` 新建（空白 / 模板），`i` 导入，`r` 重命名，`c` 复制，`d` 删除，`t` 回收站，`T` 清空回收站，`,` 设置 |
| 总览 | `Enter` 进入段，`F3` 字段导航 |
| 列表 | `↑` / `↓` 或 `j` / `k` 移动，`Enter` 编辑，`n` 新增，`d` 删除，`J` / `K` 排序，`u` 还原，`w` 向导，`p` 凭据显隐 |
| 表单 | `Tab` / `Shift+Tab` 切换字段（末项 `Tab` 循环回首项），`Ctrl+G` 条目列表，`Ctrl+T` 传输设置，`Ctrl+K` 旧形态迁移，`Ctrl+B` 凭据显隐，`F1` 当前字段可选值，`F2` 未支持字段，`F4` 完整 JSON |
| 字段 | `Enter` 逐层展开 / 编辑，`n` 新建对象或条目，`F1` 选值，`F3` 字段说明，`Ctrl+N` 生成 UUID / X25519，`p` 凭据显隐 |
| 预览 / 校验 | `/` 搜索，`PgUp` / `PgDn` 滚动，`r` 重新校验 |

完整按键定义见 [design/tui.md](./design/tui.md) §2，或按 `?` 在应用内查看。

## 11. 非交互校验与 CI

`validate` 子命令用于脚本、CI 或更新前检查，不启动 TUI：

```bash
xrayforge validate ./config.jsonc
xrayforge validate --json ./config.jsonc
xrayforge validate --fail-on-warning ./config.jsonc
xrayforge validate --native --xray /opt/homebrew/bin/xray ./config.jsonc
```

默认只跑本地校验；若配置了可用的 Xray 路径，会额外探测版本并启用版本类规则，但**不会**执行 `run -test`。`--native` 才追加 Xray 原生校验。可用 `--asset-dir`、`--cert-dir` 指定资产与证书目录。未安装 Xray 时不要加 `--native`，否则会得到退出码 3（原生校验未完成），而不是“配置合法”。

| 退出码 | 含义 |
|---|---|
| `0` | 无 error；`--fail-on-warning` 下也无 warning（info 不影响） |
| `1` | 存在语法/配置 error，或 `--fail-on-warning` 时有 warning |
| `2` | 用法错误、文件不可读或内部执行错误 |
| `3` | 请求了原生校验，但 Xray 不可用、超时或结果未知，未能完成判定 |

文本模式逐条输出级别、错误码、路径、原因与建议；`--json` 输出单个对象：

```json
{
  "file": "/path/to/config.jsonc",
  "valid": false,
  "summary": {"error": 1, "warning": 0, "info": 0},
  "issues": [
    {
      "severity": "error",
      "code": "structure.syntax",
      "path": "/path/to/config.jsonc:2:10",
      "message": "第 2 行第 10 列：…",
      "suggestion": "修正 JSON/JSONC 语法…",
      "source": "structural",
      "downgraded": false
    }
  ]
}
```

`valid` 只表示没有 error，warning 不会把它改为 `false`。`validate` 不把文件导入配置库、不修改源文件，也不创建 `~/.xrayforge` 或诊断日志；`--native` 读取损坏设置时只警告，不会像 TUI 那样自动改名备份。

GitHub Actions 示例：

```yaml
- name: Validate Xray config
  run: xrayforge validate --fail-on-warning ./server.jsonc
```

若 CI 已安装同版本 Xray，可改为 `xrayforge validate --native --fail-on-warning ./server.jsonc`，并通过 `--xray` 或 `XRAYFORGE_XRAY_BINARY` 指定路径。

## 12. 边界与限制

- 只做配置构建与管理：不代理流量、不启动/守护 Xray、不管理订阅、不远程部署、不提供 Web/GUI。
- 只支持 JSON / JSONC；YAML / TOML 不在首版范围。
- 未支持协议与段只读保留；未知字段原样往返。
- 脚本字段只做文本编辑，不做语法检查。
- 不随包提供 Xray-core；未配置二进制时，本地校验仍可用，原生校验不可用。
- 已知限制与技术债务登记在 [debt.md](./debt.md)，开放问题登记在 [oq.md](./oq.md)。
