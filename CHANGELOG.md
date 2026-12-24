# 变更记录

本文件记录**用户可见的变化**：功能、行为、兼容性，以及文档体系结构的变更。
格式遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循 [SemVer](https://semver.org/lang/zh-CN/)。
规则见 [docs/development/doc-rules.md](./docs/development/doc-rules.md) §5。

首个源码版本 `0.1.0`（2026-12-07 定版）。

## [0.3.0] - 2026-12-24

> 2026-12-24 发布记录：发布点 annotated tag `v0.3.0` 指向 `dev` → `main` 的 `--no-ff` 合并提交，`main`、`dev` 与 tag 已推送；对齐 Xray-core 26.12.22。

### 变更

- 对齐版本由 Xray-core `26.11.9` 升级为 `26.12.22`（`v26.12.22`，commit `cb0b20ee851d7fd68a903756b0c6ae3cd6486349`），声明表出处、版本提示与文档基线同步更新。使用 26.11.9 及更早二进制时，字段与语义类 error 按既定策略降级为 warning。
- 26.12.22 起 VLESS `settings.multiplex` 的键名改为 `maxInnerConns` / `xudpMaxInnerConns`，新增 `maxReuseTimes` / `xudpMaxReuseTimes`；旧 `vnext` / `servers` 出站形态已被上游彻底拒绝，须经 `Ctrl+K` 迁移为扁平设置（见 [docs/reference.md](docs/reference.md) §1.1）。
- 开源合规：新增 `LICENSE`（Apache-2.0）、`NOTICE`（上游 `XTLS/Xray-examples` CC BY-SA 4.0 署名与修改说明）、`CONTRIBUTING.md`、`SECURITY.md`，`README.md` 补充快速开始与许可章节；3 份 REALITY 客户端模板中的非占位公钥替换为占位值。

### 修复

- 修复 `TestMoveToTrashMovesBothAndPurgeGroups` 在真实日期偏离固定时钟后误报的问题（回收站过期清理测试改为相对固定时钟计算时间）。

## [0.2.1] - 2026-12-11

> 2026-12-11 发布记录：发布点 annotated tag `v0.2.1` 指向 `df8f66b`（`dev` → `main` 的 `--no-ff` 合并提交），`main`、`dev` 与 tag 已推送。复核快照与后续主线说明见 [roadmap.md](./docs/roadmap.md) §2。

### 新增

- 传输设置的子对象支持逐层结构化编辑：TLS、REALITY、各传输协议与 sockopt 的已核实字段显示说明，枚举可用 `F1` 选择，私钥/口令默认掩码；`certificates`、`xmux`、`happyEyeballs`、`s3`、`masquerade`、`warp` 等对象和数组可继续进入，支持新增键/元素、删除与返回上级。未登记键继续保留并明确标注，复杂值可随时用完整 JSON 编辑。
- 协议表单新增可聚焦的「传输设置 streamSettings」入口；`address` 与 `port` 可直接在传输设置中编辑，JSON 编辑器底部即时显示语法是否可解析。
- 配置库 `n` 打开模板选择：可选空白配置或 28 份内置整份配置模板，其中 14 份客户端与 14 份对应的服务端场景，覆盖 SOCKS5、VMess、VLESS、Trojan、Shadowsocks 典型场景及 REALITY、XTLS Vision、XHTTP、gRPC、mKCP 趋势场景；模板取自上游 `https://github.com/XTLS/Xray-examples` 并脱敏，生成后可照常编辑、校验与导出。服务端模板的证书、REALITY 私钥与密码为占位值，运行前需替换。
- 入站 / 出站 `w` 场景向导新增 VMess / Trojan / Shadowsocks 六个场景，产物与手工编辑等价。
- 入站 / 出站协议表单的 `F1` 改为可选协议清单：方向键选择、`Enter` 选中，空白新条目载入该协议默认 settings；已有配置只切换协议名并保留原 settings。
- `F1` 进一步泛化为当前聚焦字段的可选值选择器：协议与 `logLevel`、`domainStrategy`、`queryStrategy`、`auth`、`flow`、`security`、`method`、`network` 等声明过 Enum 的标量字段都可用；取值只来自已核实声明表。
- 配置总览新增 `F3` 字段导航：按声明表逐层展开强类型对象、列表与标量；标量可用 `F1` 选值、`F3` 查看规则与出处、`Ctrl+N` 调用本机 Xray 生成 UUID / X25519 值；强类型列表支持新增、编辑、删除、排序与凭据显隐。未展开的 Raw 字段仍走 `F4`，未知字段与三态语义不变。见 [ADR-0014](./docs/adr/0014-server-templates-and-field-navigation.md)。
- 新增 `F5` 块预览：在条目列表或协议表单中按 `F5`，预览当前编辑块的键值清单；结构体值折叠为「… N 个键」、数组折叠为「… N 项」，不嵌套展开。
- 值规则与输入即校验：可枚举的值提供选项输入，自由编辑的值按声明表规则即时校验——端口必须是 0..65535 的整数、监听地址须符合 Xray `Address` 语义（IP 字面量 / `localhost` / Unix socket 路径）、UUID 与十六进制、base64、时长等各有形态要求。非法值当场被拒并说明原因与下一步，不写入配置文件。
- `decryption` / `encryption` 提供枚举与 Xray 生成入口：值可选用 `F1` 选择，也可「用 Xray 生成」由本机 `xray vlessenc` 产出成对密钥。
- 传输设置（`Ctrl+T`）底部新增键位总览：列出各兼容子对象已核实的键名与数量，便于预先知道该子对象支持哪些键值。
- 互斥关系提示：`serverName` / `serverNames`、`shortId` / `shortIds`、`warp` 与 `user` / `pass` 等上游硬报错的互斥键，在输入时提示冲突并拒绝新增，不自动清空已有值。
- VLESS / VMess 的 `users` / `clients` 条目表单支持 `Ctrl+N` 调用本机 Xray 生成 id（`xray uuid`）：生成值写入当前聚焦字段，在 `Esc` 返回时提交。Xray 未配置或命令不可用时只给出设置提示、不改动原值，仍可手工填写。

### 变更

- 传输设置的 Raw 子对象（`tlsSettings`、`realitySettings`、各传输设置、`sockopt`）改为字段级编辑：按「键 / 类型 / 当前值」展示，标量键直接编辑，对象/数组键进入该键 JSON，`n` 新增、`d` 删除、`e` 打开完整 JSON 兜底。只改写目标键，未知键、键顺序与注释原样保留。见 [ADR-0015](./docs/adr/0015-raw-object-structured-editing.md)。
- 校验新增传输兼容性提示：`streamSettings` 中与当前 `network` / `security` 不匹配的设置在 `Ctrl+V` 结果中给出 warning，`security=reality` 搭配不支持的 `network` 给出 error；总览对应段显示 `⚠` 计数。原有配置值不会自动删除。
- 传输设置（`Ctrl+T`）默认只显示与当前 `network` / `security` 兼容的字段，底部显示被隐藏数量；按 `a` 可展开全部字段并查看不生效原因。`method` 覆盖 `network`、传输别名与 `security=reality` 的网络限制都会反映在过滤与提示中；已有值不会因切换选项被删除。
- `F4` 与对象字段的 JSON 编辑器改为按终端高度铺满，窗口缩放后同步调整，底部显示总行数；内容超出可视区时可用 `PgUp` / `PgDn` 滚动。
- 修复 `F1` 选值后表单页面不刷新的问题：选中新值后当前表单立即显示新值，不再需要额外按键触发重绘。
- 修复表单最后一个字段按 `Enter` 后出现空白页的问题：单行表单在末字段按 `Enter` 现在等同「应用并返回」，多行 JSON / 脚本字段的 `Enter` 改为换行。
- 传输设置（`Ctrl+T`）改为分组列表：按「基础 / 安全 / 传输 / 高级」展示字段与当前值，新增 `Tab` / `Shift+Tab` 切换字段；对象字段的 JSON 编辑器内 `Enter` 只换行，避免提交后空白。
- 表单字段标题新增 `（必填）` / `（可选）` 提示，辅助在多字段与复杂字段表单中判断填写要求。
- 协议表单直接列出可编辑的 `users` / `clients` / `accounts` 条目入口：聚焦后按 `Enter` 进入对应列表，`Ctrl+G` 仍可打开列表总入口；此前只能靠 `Ctrl+G` 后 `Tab` 切换到目标列表。
- 修复 `F1` 选值后继续输入会把选中值覆盖的问题；选值屏直接打字现在会提示按 `Esc` 返回后再编辑。
- 协议表单按当前协议显隐字段：未展开列表与未知字段不再占主表单步骤，改用 `F4` / `F2` 入口查看；`F1` 清单仍区分「支持（有表单）」与「Xray 清单存在，未支持」。
- `F1` 的语义从「协议选择」改为「当前字段选值」；字段没有可选值时会提示，不修改配置。模板仍为内嵌，未引入外置模板目录。

- 编辑表单末字段按 `Tab` 现在循环回第一字段；条目列表的多列表切换支持 `Tab` / `Shift+Tab` 双向循环（此前 `Tab` 只在测试键值下生效）。
- 底部提示消息（如 `Ctrl+G` 无条目列表时的提示）不再替换操作提示，改为在操作提示下一行同时显示。

### 修复

- 修复模板选择屏指针越界：连续按 `j` / `↓` 时选中项会滚出可视区（列表未按终端高度窗口化）。现在列表按窗口高度分页显示，指针始终可见，底部显示「第 N/M 项」。

## [0.2.0] - 2026-12-10

> 2026-12-10 发布记录：发布点 tag `v0.2.0` 指向 `8269e12`（`dev` → `main` 的 `--no-ff` 合并提交），`main`、`dev` 与 tag 已推送；首次推送后复核与后续主线说明见 [roadmap.md](./docs/roadmap.md) §2 的日期化快照。

### 新增

- 新增 `xrayforge validate <file>` 非交互校验：支持 `--native`、`--json`、`--fail-on-warning` 与 Xray 路径参数；退出码区分配置错误、用法/读取错误和原生校验未完成，不写入配置库、不修改源文件。
- routing 规则支持 `t` 快速选择 outbound / balancer 目标、`c` 整规则复制；DNS 列表展示 tag、domains 数量与关联规则数，`R` 可查看/跳转关联规则，并可预填 `inboundTag` 新建分流规则。
- 出站列表支持 `c` 复制完整节点并自动避开 tag 冲突；删除入站/出站前展示相关 routing 规则与 balancer 引用，删除后仍由既有引用校验报告悬空目标。
- VLESS 表单明确区分出站单用户与入站多客户端；`clients` 非 null（含空数组）覆盖 `users` 时显示提示。
- 入口新增 panic 恢复：崩溃堆栈脱敏后写入诊断日志，终端只提示日志位置，避免直接退出且无排查证据。
- 新增诊断日志与轮转：日志写入 `~/.xrayforge/logs/xrayforge.log`，按「当前文件 + 2 个归档」保留共 3 个文件，单文件上限 1 MB，总占用上限约 3 MB；级别由 `XRAYFORGE_LOG_LEVEL` 控制，默认 `info`。规则见 [architecture.md](./docs/architecture.md) §7.4。
- 新增 `version.unsupported_field` warning：检测到可解析的 Xray 版本且配置显式写出超出字段 `since`/`until` 边界的字段时给出字段级提示（当前仅三处可确证边界：VLESS/VMess 出站 `multiplex`、freedom `firewall` 自 26.11.9 起支持）。版本未知、字段缺省或显式 `null` 不触发；warning 不阻止导出，既有降级规则不变。见 [version-compatibility.md](./docs/version-compatibility.md) §4。
- 标签引用改为本地引用图：入站/出站/API/DNS/DNS 客户端/reverse 的标签声明统一索引并带精确路径，路由引用检查不再依赖临时收集逻辑；新增 `reference.dangling_dns_tag` info 提示（DNS 客户端标签未被路由引用时不影响解析，仅走默认出站）。源码核实发现「内置 `api`」与 legacy `reverse.bridges/portals` 在本版本无依据；2026-12-09 严格对齐后已移除两者，见下方行为变化。
- 校验错误码补反例：9 个原本只有「会触发」断言的错误码（`field.enum_fallback`、`semantic.duplicate_tag` / `target_conflict`、`reference.unknown_*`、`version.binary_mismatch`、`structure.duplicate_key(_ci)` 等）现有「不应触发」的对照断言，合法配置不再对 `reference.unknown_outbound_tag` 开例外；新增目录守护测试确保每个已实现错误码都有正反例。对校验行为本身无变化。
- 字段声明表的源码出处改为构建期守护：`Source` 必须指向含 `json` tag 的键定义行（缺行号、行号漂移、指向非键定义都会让测试失败），约束逻辑另填 `ConstraintSource`，协议分派槽位显式标 `FieldKindDispatch`。本次修正 9 条粗引用、7 处行号偏移与 14 处语义混用；对配置行为无影响，但每条字段出处现在可直接复核。
- 出站协议表单新增 `Ctrl+K`「旧 → 扁平迁移」：对 VMess/VLESS/Shadowsocks/Trojan/Socks 的单服务器 `settings.vnext` / `settings.servers` 先预览迁移后的扁平 JSON，确认后应用，可用 `u` 还原到迁移前条目；数组非单元素、目标键已存在时安全中止，已遍历的未知子键原样保留并告警，VLESS 缺 `encryption` 时按源码要求补 `"none"`。旧形态在源码快照的出站结构中无对应 JSON 键，本机 26.11.9 二进制仍兼容数字端口旧形态，详见 [ADR-0008](./docs/adr/0008-legacy-outbound-migration.md) 与 [reference.md](./docs/reference.md) §2。真实终端走查见 [test.md](./docs/test.md) §7.9。SOCKS 嵌套认证展开、`multiplex` 纳入与迁移提示修复见下方补丁修复。
- 结构错误诊断细分：期望对象的字段收到标量或数组时新增 `structure.not_object`（此前统一报 `structure.type_mismatch`）；解码期把期望/实际形状记入 `RawField`，校验层据此分流。期望数组等其它形状不符仍报 `structure.type_mismatch`，错误文案与原值保留行为不变。见 [design/validation.md](./docs/design/validation.md) §3。
- 导出格式改为无损保留空白行与源文件缩进宽度：4 空格缩进、分组空行与注释前后空行现在原样写回，无源文件时默认 2 空格；只改内容时导出的 `diff` 不再出现格式噪声。空白行纳入值树相等判定，缩进宽度仅作输出格式属性。见 [ADR-0009](./docs/adr/0009-lossless-blank-lines-and-indent.md) 与 [test.md](./docs/test.md) §7.11。
- 文档体系新增用户文档：[部署与运行](./docs/deployment.md) 与 [使用指南](./docs/usage.md)，覆盖构建安装、Xray 配置、数据目录、升级卸载，以及配置库、编辑、校验、预览导出与快捷键；文档导航与单一登记表同步登记。

### 变更

- 默认数据目录统一为 `~/.xrayforge`（原 macOS 为 `~/Library/Application Support/XrayForge`，Linux 为 `$XDG_DATA_HOME/xrayforge` 或 `~/.local/share/xrayforge`）。旧位置的数据不会自动迁移，需要手动移动到 `~/.xrayforge`。
- VLESS `reverse` / `fallbacks` / `testseed` 的子结构事实已核实并纳入声明表（[ADR-0010](./docs/adr/0010-full-field-spec-verification.md)，DEBT-04 B1），配置值与无损行为不变。总览因此不再显示这些字段的「未核实」计数；表单中已核实但无专用控件的数组字段，提示改为说明缺少编辑控件而非「子结构未核实」。

### 补丁修复

- 修复协议表单输入含 `e` 等字符时被屏幕快捷键截获的问题：文本框聚焦时可打印字符统一交给表单，完整 settings JSON 改用 `F4` 打开；routing / DNS 等段列表的 `e` 保持不变。
- 修复旧形态迁移的认证丢失与提示（OQ-32～34）：SOCKS 标准 `settings.servers[0].users[0]` 的 `user/pass/level` 现按官方样本展开为扁平字段；多用户、空数组、非对象、服务器与用户同名冲突或顶层已有同名键时安全中止，错误只列路径与键名、不输出值；未识别的 `users` 不再静默跳过，而是保留并告警。VMess/VLESS 的 `multiplex` 纳入展开集合，旧节点携带时值与注释保留。迁移应用后的提示恢复为「已迁移为扁平 settings；返回列表后按 u 可还原」，不再被通用 JSON 保存提示覆盖。五种协议的迁移输出均直接由真实 Xray 26.11.9 校验接受，回归与终端记录见 [test.md](./docs/test.md) §7.9。

- 校验行为变化（OQ-29，严格对齐源码）：不再把未声明的 `"api"` 当作内置标签，也不再解析 `reverse.bridges/portals` 的标签。引用这两类标签的配置会新增 `reference.unknown_inbound_tag` / `reference.unknown_outbound_tag`；官方样本守护因此更新为 88/96 零 error + 8 个显式例外（`VLESS-gRPC-REALITY__config_client.jsonc` 的 `"api"`、6 个 ReverseProxy 模板引用已移除 `reverse` 段的标签、既有 `proxy` 模板缺陷）。错误码语义不变，详见 [reference.md](./docs/reference.md) §3.6 与 [design/validation.md](./docs/design/validation.md) §4.4。
- 修复配置库列表刷新（OQ-30）：注入配置服务后立即重载列表，启动首屏不再停留在「配置库未连接」；删除或从回收站恢复后统一刷新栈内所有列表屏幕，恢复的条目会出现在配置库中。
- 修复帮助面板在窄终端被截断（OQ-31）：120×40 下正文按可用高度裁剪，支持 `j`/`k`/`PgUp`/`PgDn` 滚动，缩放后自动夹紧偏移；靠后的 `t`/`T`/`w` 等按键现在可以滚到。复验见 [test.md](./docs/test.md) §7.7。
- 条目表单凭据显隐（`Ctrl+B`）改为原地切换掩码，不再重置焦点；明文切换后仍停留在原字段。字段切换（Tab / Shift+Tab）补回归测试守护。此修复（`e562e5a`）已合入 `main`（`cce1128`）并推送，但发布点 tag `v0.1.1`（`61d2f67`）早于它，未包含在 0.1.1 中，将随下一版本发布（2026-12-07 复核）。详见 [docs/reviews/2026-12-07-0.1.1-closure-review.md](./docs/reviews/2026-12-07-0.1.1-closure-review.md)。

## [0.1.1] - 2026-12-07

### 补丁修复

- 修复回收站目录中出现异常短文件名时打开回收站触发的 panic（D-01）。
- 条目表单凭据显隐改用 `Ctrl+B`；单字符 `p` 不再被拦截，可正常输入到字段（D-02）。
- 条目列表新增改为先编辑临时对象、确认后才挂载；放弃新增不再留下空用户（D-03）。
- 回收站恢复在第二步移动失败时回滚已移动的文件；读取失败返回准确提示，不再误报「回收站条目不存在」（D-04）。
- 向导生成失败时回滚已追加的条目，不再残留半成品配置（D-05）。
- 提交前门禁补上 `gofmt -l internal cmd` 与 `golangci-lint fmt --diff`；清理未使用字段与格式漂移（D-06）。
- 版本号同步为 `0.1.1`，新增 `TestVersionMatchesChangelog` 防止 `--version` 与 CHANGELOG 漂移（R2-01）。
- 正式文档清除临时批次编号，统一改用里程碑或功能名表述（R2-03）。
- 发布动作（2026-12-07 复核快照）：已打 tag `v0.1.1`（指向 `61d2f67`）并推送；已合回 `main`（`--no-ff`，合并提交 `cce1128`）并推送。当时记录的复核结果为 `origin/main` = `cce1128`、远端 tag 含 `v0.1.1` = `61d2f67`，与 `--version` 输出 `xrayforge 0.1.1` 一致；发布后主线继续前进，2026-12-07 再次复核 `origin/main` = `b8a6a7f`，`61d2f67` 与 `cce1128` 均为其祖先。tag 固定在发布点，不随主线移动；详见 [docs/reviews/2026-12-07-post-0.1.1-review.md](./docs/reviews/2026-12-07-post-0.1.1-review.md)。
- 验证：`go build ./...`、`go vet ./...`、`gofmt -l internal cmd` 无输出、`golangci-lint fmt --diff`、`golangci-lint run` 0 issues、`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...` 全绿；界面新建用户后导出的配置经真实 Xray 26.11.9 `run -test` 通过。评审记录见 `docs/reviews/2026-12-07-0.1.0-review.md`。

## [0.1.0] - 2026-12-07

### 收口裁决

- OQ-21 关闭：协议向导与回收站单份恢复已完成；`vnext`/`servers` 旧形态的结构化编辑转 OQ-22 跟踪；V-5 字段级 `since`/`until` 按业主裁决保持现状（与 `version-compatibility.md` §4 一致，不提 ADR）；字段级精确聚焦受 huh v2 API 限制不做；Reverse 表单为 P2 不做。
- 全部里程碑 M0 ~ M7 完成；七项真实终端走查记录见 `test.md` §7.3。

### 收尾与 P1 余项

- 新增配置向导：入站/出站列表按 `w` 按使用场景引导生成条目，产物与手工编辑等价且可直接继续编辑；覆盖 SOCKS/HTTP/VLESS/dokodemo-door 与 freedom/VLESS/SOCKS/blackhole。
- 回收站支持单份恢复：按 `t` 打开回收站、Enter 确认恢复；原配置 ID 不变，若 ID 已被占用则拒绝覆盖；非法 key 被严格拒绝，避免路径穿越。
- 真实终端七项走查记录见 `test.md` §7.3：导航、缩放、单色（`TERM=dumb`）、中文对齐、真实 Xray 校验（无临时文件/残留进程）逐帧通过；三选一退出与注释保留按实标注为自动化覆盖。
- 按键事实来源 `keys.go` 补登 `t`/`T`/`w`，帮助面板与底部提示同步。
- 退出条件中两项未做且需业主裁决：`vnext`/`servers` 旧形态结构化编辑（需展开域模型，建议独立批次）、V-5 字段级版本规则（与已批准的版本兼容策略冲突）。详见 OQ-21。
- 验证：`go build ./...`、`go vet ./...`、真实 Xray 26.11.9 下 `go test -race ./...` 全绿；98 个官方样本逐字节一致。覆盖率与门槛的唯一登记处为 `test.md` §9.2；当时 `domain` 低于统一门槛的问题由 OQ-24 跟踪。`golangci-lint` 当时未执行，该判断已由 0.1.1 复核更正（本机可用，见 0.1.1 条目）。

### 校验与存储退出条件补齐

- M3 退出条件补齐：`field.type_mismatch`、`structure.type_mismatch`、`structure.inbound_port_required` 三个错误码补上正反例测试；错误码目录 `design/validation.md` §3 增加实现状态说明，三个「未实现 / 不会触发」项标注后续出处。
- M5 退出条件补齐：`WriteAtomic` 补失败注入测试（rename 失败与父路径创建失败），断言原文件不变且无临时文件残留（spec CM-9）；`internal/app` 覆盖率大幅提升（当前数字以 `test.md` §9.2 单一登记为准）。
- 修复：`streamSettings` 读取非 Raw 字段时 `StreamRaw` 触发 `reflect.Value.IsNil` panic；现在按 `ShapeRaw` 过滤，与 `SetStreamRaw` 对称。
- 验证：`go build ./...`、`go vet ./...`、真实 Xray 26.11.9 下 `go test -race ./...` 全绿；98 个官方样本逐字节一致；跨包覆盖率 72.1%。

### 界面契约补齐与测试加固

- 头部新增面包屑（配置库 / 总览 / 段 / 条目 / 表单），帮助面板与校验面板底部提示从 `keys.go` 同一来源生成；`design/tui.md` §2 按键表同步实现。
- 总览按声明表显示「未核实 N」；表单仅对 `Verified=true` 的字段显示已核实默认值；未知字段改为底部计数 + 只读查看器，不提供写回入口。
- JSON 预览支持 `/` 搜索与方向键 / PgUp / PgDn 滚动；校验面板 `r` 重新校验生效；问题跳转覆盖 log / policy / api / stats / sniffing / streamSettings。
- 补齐 `design/tui.md` §8 七类界面测试（含按键一致性与缩放结构断言）；`internal/tui` 覆盖率提升（当前数字以 `test.md` §9.2 单一登记为准）。

### P0 协议表单补齐

- 协议表单新增 `Ctrl+G` 条目列表：VLESS / VMess / Trojan / Shadowsocks 的 `users` / `clients` 与 SOCKS / HTTP 的 `accounts` 可用界面增删、`J/K` 排序、逐条编辑；凭据字段默认掩码，`p` 可切换回显。
- VLESS / VMess 用户结构按 Xray 26.11.9 源码展开为强类型声明表；未知键、注释、无效原始值与官方样本往返保持无损。未展开的 `fallbacks` / `testseed` / `reverse` 子结构仍原样保留，可在 `e` 的完整 JSON 中编辑。
- 修复：全新入站切换协议后没有 settings 字段可编辑；现在以空对象建立新协议的强类型视图。
- 真实 Xray 26.11.9 原生校验通过：仅用界面从空配置创建 vless 入站（1 用户）与 freedom 出站。

### 状态纠偏与验收基线固化

- 里程碑状态改为三态化并逐条附证据：M3 / M5 标为「部分完成」，M6 / M7 回退为「进行中」；「主体完成」不再是合法状态（见 roadmap §2、development/workflow.md §10）。
- 修正三处文档事实偏差：OQ-7 的 bubbles 版本改为 `v2.0.0`；`golangci-lint` 如实标注为本机未安装（该判断已由 0.1.1 复核更正）；tui.md §8 取消 golden 要求并引用 OQ-17 的决策。
- 错误码目录与实现对齐：登记 `field.type_mismatch`，标注 `structure.not_object` 未实现。
- test.md §9 固化全量门禁、覆盖率门槛、跨包覆盖率、98 个官方样本逐字节比对脚本与 N-10 基准命令；样本脚本实跑 98/98 一致。

### M7 发布前补丁

- 长列表与问题列表按终端高度滚动，JSON 预览限制首屏行数；窗口尺寸转发给 huh 表单，长表单可限高滚动。
- 总览与协议列表按终端显示宽度对齐，中文标签不再因字节宽度计算错位。
- 配置库新增 `T` 清空回收站（二次确认，永久删除）；应用内恢复单个回收配置仍未提供，见 OQ-21⑥。
- 首个源码版本定为 `0.1.0`，支持 `xrayforge --version`；尚未打 tag 或合并 main。

### M7 收尾与 P1 补齐

- 路由规则新增结构化表单，覆盖 `RawFieldRule` 的域名/IP/端口/来源/入站标签/协议/进程/系统/attrs/webhook 等全部键；仍可用 `e` 编辑完整 JSON，未暴露的未知键保持原样。
- 新增 balancer 列表与编辑（tag、selector、策略与 fallbackTag）、DNS server 全字段表单、policy `levels` 逐级别编辑与 `system` 统计开关、入站 sniffing 表单；`stats` 支持空对象启停，未知内容不被删除。
- Log/API/DNS/routing/policy 段支持标量、Raw JSON 与多行 `script` 编辑；stream 支持 network/security 及全部已核实传输/TLS/REALITY Raw 子结构；协议表单可用 `e` 查看并整体替换 settings，复杂 users/clients/vnext 等可直接编辑完整 JSON。
- 配置复制要求输入新名称；列表区分「未校验」与最近错误/警告；总览按段显示本地问题数，未建模段继续标记原样保留/已移除。
- 设置页在未配置二进制时提供 PATH 候选并显示具体探测状态；从列表打开配置会接入原生校验器，校验计数只记录已保存版本。
- 修复：JSON 编辑器/设置页的 Ctrl+S 不再被全局保存截获；逗号、问号等字符不再从输入框触发全局快捷键；切换配置取消后不会残留待打开会话；仅打开表单或空 stream 字段不再意外产生空段/脏标记；协议切换前保留监听、端口与标签。
- 测试覆盖路由/DNS/balancer/policy/sniffing/stream、无修改不置脏、非法 JSON、切换三选一与输入框按键；真实 Xray 26.11.9 集成与伪终端导航/表单渲染通过。剩余 P1 与终端走查债务见 OQ-21。

### M6 TUI 核心 · 导入摘要与协议切换

- 导入前显示入站/出站/规则/注释数量与「注释原样保留」说明，确认后才写入配置库。
- 协议切换先提交旧字段，再保留旧 settings Raw；新协议可解析时建立对应强类型视图，失败则继续透传，不丢数据。
- 路由排序、DNS/段摘要与 JSON 详情通过 app 会话视图提供，TUI 不再直接操作 JSON 值树。
- 补充协议切换、问题跳转与导入摘要测试；伪终端完成空库启动和导入后校验冒烟，记录见 test.md §7.1。

### M6 TUI 核心 · 配置管理与条目编辑

- 启动进入配置库：打开、新建、路径导入、重命名、复制、删除确认；Xray 状态在列表与总览可见。
- 总览展示入站/出站/routing/DNS/log/policy/api 与未建模段状态；新增出站列表与通用声明表单。
- 入站/出站支持添加、删除确认、`J/K` 排序与 `u` 还原；出站快照改为按指针保存，排序后仍可还原（OQ-18③）。
- 入站端口接受 `8000-8010` 等 PortList 字符串（OQ-18④）；路由规则可按顺序查看并用 `J/K` 调整。
- 新增设置页（Xray 路径/资产/证书目录、保存后探测）与导出流程（自动补 `.json`、error 二次确认、覆盖确认）。
- 校验问题可跳转到出站、routing、DNS；窄终端显示 80×24 最低尺寸提示。

### M5 存储与配置管理

- 配置库新增元数据：12 位 ID、显示名、创建/修改时间、来源路径、最近校验计数；元数据损坏时以 ID 重建，配置内容仍可打开。
- 支持创建、导入、保存、复制、重命名、列表与移入回收站；列表排除 `*.meta.json`，同名配置互不影响，ID 校验阻止路径穿越。
- 回收站同时保存配置与 meta，启动时按「份」保留最近 50 份且不超过 90 天，支持清空。
- 新增 `settings.json` 原子读写与损坏备份回退；启动时应用 Xray 路径/资产/证书目录，SettingsService 可重新探测版本。
- 导出支持「内容相同不写」「不同需确认」，确认覆盖前保留唯一一份 `.bak`；非 JSON/JSONC 导入会被拒绝且不落盘。

### M4 Xray 集成

- `xray.Runner` 只报告进程事实；`validation` 统一将 geo 资产/证书/权限类输出改判为 `xray.env_missing` warning，避免分类逻辑散落。
- 原生校验输出支持提取 `inbounds[n]`、`outbounds[n]`、`routing...` 路径，无法定位时回退 `$`；完整输出继续脱敏。
- 假二进制覆盖成功、配置拒绝、环境缺失、未知退出、无法识别结果、超时进程组清理与非 Xray 探测；真实 Xray 集成新增 routing 拒绝和 `certificateFile` 缺失回归。
- 启动时探测 `XRAYFORGE_XRAY_BINARY` 并记录版本；资产/证书目录可由环境变量传入。设置页与 `settings.json` 持久化随 M5。

### M3 校验前四级

- 声明表新增 `EnumFold/EnumFallback/RemovedEnum` 与 `Condition.UnlessPresent`；required/enum/range/pattern/condition 由声明驱动，只对 `Verified=true` 字段生效。
- 覆盖主要出站 address/port/id/password/method、VLESS 入站 decryption/flow 与用户 id、shadowsocks 单用户条件、REALITY 依赖、整数位宽溢出、PortList/NetworkList/Address/DNS clientIp。
- routing 规则目标缺失/冲突、script 互斥、balancer tag/selector/strategy/fallback、未知 balancer/outbound 引用；selector 按 Xray 的标签前缀匹配，内部 handler 与 DNS 客户端标签纳入引用索引。
- 端口区间重叠按监听地址给出 warning；未知 logLevel/queryStrategy/domainStrategy/VMess security/socks auth 改为「将回退默认值」warning，不再误报 error。
- 对照真实 Xray 修正：`inbound.settings` 可省略；UUID 不是严格 RFC 4122；PortList 数字与字符串边界不同；路由无匹配回退默认出站，但显式错误 outTag 不回退。

### M2 领域模型与序列化

- 98 个官方 `.jsonc` 样本复制为 `go:embed` 测试资产，测试不再依赖本机 `reference/`；96 个可解析样本经两次 decode/encode 保持值树等价，2 个上游尾逗号样本继续明确断言为语法错误。
- 新增手工边界样本：未知协议、已移除段、空数组/对象、深层嵌套、字符串转义，以及 `log/routing/dns/policy: null` 等显式空值；修复已知对象指针为 `null` 时写回丢键的问题。
- 新增 `PortList`、`StringList`、`NetworkList`、`Duration`、`Address` 只读解析视图（保留 Raw）及反例测试；新增共享 `domain.Cursor`，统一校验与表单的 JSON 路径。
- 六条模型不变式均有对应测试：往返等价、未设置键不写出、数组/对象顺序、extra/Invalid 原样保留、domain 依赖边界、声明表与结构体双向一致。

### M1 其余规范

- 补齐 vmess / shadowsocks 入站与出站顶层声明，P0 协议无需降级；新增对应正例。
- 建立 log/api/policy/dns/routing 顶层声明表；定位 policy levels、DNS servers、routing rules/balancers 的结构与必填条件。
- 确认 `expectedIPs` 优先于 `expectIPs`、routing 规则必须有目标、balancer tag/selector 必填、数字字段只接受整数。
- 凭据脱敏扩展到任意透传 settings、TLS/REALITY 与 `privateKey/shortId/mldsa65Seed/psk` 等键。
- 记录上游示例与 26.11.9 的差异：Shadowsocks `servers[]`、VMess `vnext` 旧形态无法通过当前 Build，正例改为按源码手工构造。

### M1 核心链路规范

- 按 26.11.9 源码核实并登记 socks/mixed、http、vless、trojan、dokodemo/tunnel 入站与 socks/http/vless/trojan/freedom/direct/blackhole/block 出站的顶层 settings 字段、Source、必填/枚举/敏感标记。
- 核实并展开 `streamSettings` 顶层键、`sniffing`、出站 `mux/proxySettings/targetStrategy`；别名协议与 loader 全量协议清单落地。
- 核实 PortList/Address/StringList/NetworkList/Duration 形态与 log/DNS/routing/transport 枚举的实际回退语义；重复非空 tag 与入站端口条件确认为 error 规则。
- 新增 15 个协议正例样本及往返测试；修正官方样本路径曾导致跳过的问题：96 个有效官方样本通过，2 个上游尾逗号无效样本明确排除并登记。
- 声明表访问返回深拷贝，注册表与协议清单不使用可变包级 map/slice；编解码补充 bool/整数、数组闭合前注释与零值处理。

### M0.5 垂直切片

- `jsonx`：JSONC scanner 与有序值树，支持 `//`、`/* */`、`#`，保留键顺序/原始拼写/注释/数字与字符串字面量；有效官方样本往返通过（样本口径见 reference.md §2）。
- `domain` / `serialization`：`Optional[T]` 三态、不可变声明表、反射编解码、协议 settings 透传分派、未知/无效/重复键完整保留；有效官方样本经领域模型往返通过。
- `validation`：结构、必填、重复标签与 routing 标签引用等前四级最小规则，版本降级与凭据脱敏；`xray`：探测、版本解析、`run -test`、环境白名单、进程组超时与临时目录清理。
- `storage` / `app`：0700/0600 目录与文件权限、原子写入、配置保存/加载、会话脏标记、条目快照还原、校验编排与 `UserError`。
- `tui`：屏幕栈、总览/入站列表/声明表表单/问题列表/JSON 预览/帮助/退出三选一；问题可跳转到入站表单；界面测试采用直接驱动 `Update` / `View`。
- 实测：真实 Xray 26.11.9 原生校验通过；证书缺失会被识别为环境问题（OQ-9）；伪终端完成启动、导航与退出冒烟。切片债务见 OQ-18。

### 工程基线

- 初始化 Go module（`XrayForge`，Go 1.27.4），精确锁定 Bubble Tea v2 / Bubbles v2 / Lip Gloss v2 / huh v2 / go-cmp 版本。
- 建立 `internal/{jsonx,domain,serialization,validation,xray,storage,app,tui}` 分层骨架与 `cmd/xrayforge` 入口。
- 新增架构测试：包级依赖矩阵、禁止模块级可变状态，并用内联违规样本自检检测能力。
- 新增 `.golangci.yml`（govet、staticcheck、errcheck、ineffassign、unused、gofmt、goimports）与 Go 产物忽略规则。
- 空 TUI 可显示占位界面，Ctrl+Q 退出。

### 文档体系

- 建立文档基线：`intent`、`spec`、`architecture`、`reference`、`version-compatibility`、`roadmap`、`oq`、`test`、`development/*`、`adr/*`、`design/*`。
- 收敛 `AGENTS.md` 为指针索引，正文移入 `docs/development/`。
- 里程碑从 `development-plan.md` 迁至 `docs/roadmap.md`；测试规范从 `design/testing.md` 迁至 `docs/test.md`；两者原文件删除。
- 新增 `docs/plans/` 作为临时实施计划目录（不纳入文档体系，不得被正式文档引用）。
- 新增仓库根 `README.md`、`docs/README.md`（文档导航）与 `docs/plans/README.md`（临时目录定位与禁令，替代 `.gitkeep`）。

### 决策

- 技术栈定为 Go + Bubble Tea v2 / huh v2（[ADR-0001](./docs/adr/0001-go-bubbletea-stack.md)），原 Python + Textual 方案废弃。
- 自写 JSONC scanner 与有序值树，保留注释、键顺序、键拼写与原始字面量（[ADR-0005](./docs/adr/0005-jsonc-ordered-value-tree.md)）。
- 字段声明表是键名与约束的唯一事实来源，结构体不参与编解码（[ADR-0006](./docs/adr/0006-field-spec-single-source.md)）。
- 开发期可用 `tools/specgen` 生成字段清单草稿，不进发行二进制（[ADR-0007](./docs/adr/0007-specgen-dev-tool.md)）。
- 首版只对齐 Xray-core 26.11.9（[ADR-0003](./docs/adr/0003-single-version-alignment.md)）；原生校验通过子进程调用（[ADR-0004](./docs/adr/0004-native-validation-via-subprocess.md)）。

### 事实修正（对照 `reference/Xray-core` 26.11.9）

- 顶层 `reverse` 段已移除（非 `null` 即导致启动失败），原文档记为「存在」。
- Xray 接受 `//`、`/* */`、`#` 注释；官方示例库 98 个配置文件全部是 `.jsonc`，无 `.json`。
- 键匹配不区分大小写（示例 `loglevel` 对应源码 `logLevel`），需保留原始拼写。
- `xray run -test` 会读取 geo 资产、不监听端口；`XRAY_LOCATION_CONF` 指向的目录会被并入配置，调用时必须排除。
