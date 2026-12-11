# 测试规范

> **测试规范的唯一出处。** 上位文档：[architecture.md](./architecture.md)。需求：spec.md §6。
> 工具：`go test`（标准库）+ `go-cmp`；界面测试直接驱动模型 `Update` / `View`（OQ-17 已关闭）。
> 布局：Go 惯用方式——测试与被测代码同目录（`*_test.go`），样本与 golden 放各自的 `testdata/`。

## 1. 分层

| 层 | 位置 | 依赖外部资源 | 运行成本 |
|---|---|---|---|
| 单元 | 各包 `*_test.go` | 无 | 快，每次改动必跑 |
| 集成 | `internal/storage`、`internal/xray`、`internal/serialization` | 临时目录、假 `xray` 脚本；真实二进制可选 | 中 |
| 界面 | `internal/tui` | 无（不需要真实终端） | 中 |
| 架构 | `internal/arch` | 无（需 `go list`） | 快 |

## 2. 各模块必须覆盖的行为

| 模块 | 必测内容 |
|---|---|
| `jsonx` | scanner 边界、字面量保真、注释挂载与写回、行列准确性（见 [design/serialization.md](./design/serialization.md) §8） |
| `domain` | `Optional[T]` 三态；`extra` 保留；声明表与结构体双向一致；通用值类型的多种原始形态 |
| `serialization` | 往返等价（[design/domain-model.md](./design/domain-model.md) §10 不变式 1–4）；键匹配与重复键；结构不符时原值不丢 |
| `validation` | 每个错误码的正反例；未核实字段不产生规则；路径准确；版本降级；脱敏 |
| `xray` | 版本解析；状态判定；成功 / 失败 / 超时；环境变量白名单；进程组清理 |
| `storage` | 原子写失败不留半成品；权限；回收站与清理策略；元数据与设置损坏的恢复；`*.meta.json` 不被列出 |
| `app` | 每个用例的成功路径与每种失败路径；`UserError` 的三要素完整 |
| `tui` | 见 [design/tui.md](./design/tui.md) §8 |

## 3. 往返样本库

`internal/serialization/testdata/configs/` 的来源与要求：

| 来源 | 作用 |
|---|---|
| `reference/Xray-examples` 中全部 **98 个 `.jsonc`** 的副本 | 真实世界配置的往返（含注释）；其中 96 个参与往返，2 个上游无效语法样本用于错误测试 |
| `reference/Xray-core/infra/conf/*_test.go` 中的配置片段 | 覆盖源码自己测试的边界情况 |
| 手工构造 | 三态、未知字段、未支持协议、未知协议、已移除段（`transport` / `reverse`）、仅大小写不同的键、深层嵌套、空数组 |

样本用 `go:embed` 打包进测试二进制，测试不依赖 `reference/` 目录存在。

往返测试对样本库全量参数化执行：`decode → encode → decode`，断言值树深度相等（[design/serialization.md](./design/serialization.md) §6）。

复制示例时只取配置文件，不改内容；样本中的凭据是示例自带的公开值。

> 注意：官方示例库**没有 `.json` 文件**，全部是 `.jsonc`（见 [reference.md](./reference.md) §2）。样本收集必须按 `*.jsonc` 匹配。

## 4. 依赖 Xray 二进制的测试

- 用环境变量 `XRAYFORGE_TEST_XRAY` 指定二进制；未设置则 `t.Skip`，跳过原因写明。
- 跳过不算通过。完成报告中必须写明「原生校验集成测试：已跳过（未设置二进制）」。
- 假 `xray` 脚本（`internal/xray/testdata/fakebin/`）覆盖不依赖真实二进制的所有分支。

## 5. 架构约束测试

`internal/arch/arch_test.go` 用 `go list -json ./internal/...` 取每个包的 `Imports`，断言：

| 规则 | 断言 |
|---|---|
| `domain` 独立 | 不 import `serialization`、`validation`、`xray`、`storage`、`app`、`tui` |
| 方向 | `serialization`、`validation` 不 import `app`、`tui`；`validation` 不 import `serialization`、`xray` |
| 叶子包 | `xray`、`storage`、`logging` 不 import 任何内部包 |
| 表现层隔离 | `tui` 不 import `storage`、`xray`、`serialization` |
| 无循环依赖 | **由 Go 编译器保证**（Go 禁止 import 循环），无需测试 |
| 无模块级可变状态 | 用 `go/ast` 扫描包级 `var`：类型为 map / slice / chan / func 的直接失败；白名单为 `*domain.TypeSpec`、`error`、`*regexp.Regexp` |

补充：

- 声明表构造后不可变：字段私有、无 setter，由编译器保证；测试断言 `MustRegister` 在不一致时 panic。
- 会话与界面状态涉及并发（原生校验在 goroutine 中运行），`app`、`tui` 的测试加 `-race`。

## 6. 何时跑什么

| 改动 | 最小检查 |
|---|---|
| 单个领域模型 | `go test ./internal/domain/... ./internal/serialization/...` |
| 校验规则 | `go test ./internal/validation/...` |
| TUI | `go test ./internal/tui/...` |
| 公共基础设施（`jsonx`、`serialization/codec.go`、`storage/atomic.go`） | `go test ./...` |

提交前：

```bash
go build ./...
go vet ./...
gofmt -l internal cmd                 # 必须无输出
golangci-lint fmt --diff              # formatter 漂移（v2 的 run 不检查 formatter）
golangci-lint run                     # 以当次实测输出为准，不得凭记忆写「0 issues」
go test -race ./...
```

`golangci-lint` 属开发依赖（OQ-1 已批准），配置在 `.golangci.yml`。本机是否可用以当次执行输出为准；不可用时注明「未执行」，不得记为通过。

### 6.1 发版检查单

按顺序执行，每步以当次实测输出为准，不得凭记忆写结论：

1. 改 `internal/app/version.txt`（`Version` 由 `go:embed` 读入，是程序的单一来源；CHANGELOG 顶部版本只作人读记录）；`TestVersionMatchesChangelog` 在仓库内守护两者一致。
2. 同步 CHANGELOG 与 [roadmap.md](./roadmap.md) §2 的版本与发布状态：把**随本次发布**的用户可见变化写入版本节；**未随发布点 tag 发布**的内容保留在「未发布」小节，并注明「已合入 main、未包含在 tag 中」，待下一版本发布；写明已合回 / 已打 tag / 推送状态（未获授权前写「待授权，未推送」，不得写「已发布」），并把发布状态写成带复核日期的快照，不写成无日期的现在时断言。
3. 门禁全绿：`go build ./...`、`go vet ./...`、`gofmt -l internal cmd` 无输出、`golangci-lint fmt --diff` 无差异、`golangci-lint run`、真实 Xray 下 `go test -race ./...`。
4. 发布前视觉验收：用 `tmux` 120×40 伪终端启动构建产物，按 [§7](#7-手工验证清单) 的走查记录模板逐项记录结果。关键屏的文本结构由 `TestConfigListScreenSnapshot` / `TestOverviewScreenSnapshot` / `TestHelpPanelSnapshot` 在门禁中守护；人工验收仍覆盖自动化不覆盖的真实字体渲染与彩色对比度，不得用快照结果冒充人工走查。
5. `git merge --no-ff dev` 合回 `main`（主线上留合并提交）。
6. 打 tag 并核对 tag 指向**发布提交**（发布时与 `main` HEAD 相同，`git tag --points-at main` 含该版本）。
7. 推送 `main` 与 tag：**需业主明确授权**，未授权则停在此步，文档保持「待授权」。
8. 推送后复核：`xrayforge --version` 输出对应版本；tag 仍指向发布提交；`git ls-remote --heads --tags origin` 中 `origin/main` **包含**该发布提交（`git merge-base --is-ancestor <发布提交> origin/main` 成立）、远端 tag 指向该提交。不要求三者指向同一提交——发布后 main 继续前进属正常。
9. 完成后删除本轮 `docs/plans/` 下的临时计划文件。

> 检查单自身也要被检验：发版时按本检查单从第 1 步完整实跑，并把每步实际输出贴进发布记录。第一次自检暴露的口径问题（把快照写成断言、清空「未发布」小节）见 [reviews/2026-12-07-post-0.1.1-review.md](./reviews/2026-12-07-post-0.1.1-review.md) §4。

**0.2.0 执行记录（2026-12-10）**

1. 版本文件为 `0.2.0`，`TestVersionMatchesChangelog` 通过。
2. 发布前 CHANGELOG / roadmap 明确记录候选位于 `dev`、尚未合入 / 打 tag / push；推送后的状态改记到 [roadmap.md](./roadmap.md) §2 与 CHANGELOG 的 0.2.0 节，未发布小节保留为空。
3. `go build ./...`、`go vet ./...` 通过；`gofmt -l internal cmd` 无输出；`golangci-lint fmt --diff` 无差异；`golangci-lint run` 为 `0 issues`；`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 的 11 个包全部 `ok`。覆盖率实测见 §9.2。
4. 发布前视觉与终端验收见 §7.12、§7.13、§7.14；关键屏快照包含在上述全量测试中。
5. `git merge --no-ff dev` 在 `main` 生成合并提交 `8269e12`，两个父提交为 `b8a6a7f`（原 `main`）与 `770abae`（`dev`）。
6. annotated tag `v0.2.0` 的对象为 `9105a0e`，指向 `8269e12`；`git tag --points-at 8269e12` 输出 `v0.2.0`。
7. 获业主明确授权后依次执行 `git push origin main`、`git push origin dev`、`git push origin v0.2.0`，均以退出码 0 完成：`main` 从 `b8a6a7f` 快进到 `8269e12`，远端新建 `dev` 与 `v0.2.0`。
8. 首次推送后复核：临时构建执行 `xrayforge --version` 输出 `xrayforge 0.2.0`；`git ls-remote --heads --tags origin` 显示 `refs/heads/main` = `8269e12`、`refs/heads/dev` = `770abae`、`refs/tags/v0.2.0^{}` = `8269e12`；`git merge-base --is-ancestor 8269e12 origin/main` 成立。该组值是首次推送后的快照，后续文档提交不改变 tag 指向。
9. 本轮临时实施计划 Markdown 已在发布前删除；仓库在 `docs/plans/` 下仅跟踪固定说明文件 `README.md`。按业主要求，本次未触发或等待远端 CI。

**0.2.1 执行记录（2026-12-11）**

1. `internal/app/version.txt` 为 `0.2.1`；`go test ./internal/app -run TestVersion` 与临时构建 `xrayforge --version` 均通过（输出 `xrayforge 0.2.1`）。
2. 发布前 CHANGELOG / roadmap 明确记录候选位于 `dev`、尚未合入 / 打 tag / push；推送后的状态改记到 [roadmap.md](./roadmap.md) §2 与 CHANGELOG 的 0.2.1 节，且本轮 `dev` 上用户可见变化全部随 tag 发布，「未发布」小节无遗留内容。
3. `go build ./...`、`go vet ./...` 通过；`gofmt -l internal cmd` 无输出；`golangci-lint fmt --diff` 无差异；`golangci-lint run` 为 `0 issues`；`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1` 的 11 个包全部 `ok`：cmd/xrayforge 2.021s、app 3.531s、arch 1.978s、domain 1.362s、jsonx 1.418s、logging 1.334s、serialization 1.507s、storage 1.688s、tui 5.022s、validation 1.631s、xray 2.990s。文档链接守护 `TestNoFormalDocLinksIntoPlans` / `TestRelativeDocLinksResolve` 通过（正式文档 54 份、链接 595 条）。
4. 发布前视觉与终端验收见本轮批次记录 §7.15～§7.18；关键屏快照包含在上述全量测试中。
5. `git merge --no-ff dev` 在 `main` 生成合并提交 `df8f66b`，两个父提交为 `d954231`（原 `main`）与 `f9d7859`（`dev`）。
6. annotated tag `v0.2.1` 的对象为 `d7ec71d`，指向 `df8f66b`；`git tag --points-at main` 输出 `v0.2.1`。
7. 获业主明确授权后依次执行 `git push origin main`、`git push origin dev`、`git push origin v0.2.1`，均以退出码 0 完成：`main` 从 `d954231` 快进到 `df8f66b`，`dev` 从 `b36941a` 快进到 `f9d7859`，远端新建 `v0.2.1`。
8. 首次推送后复核：临时构建执行 `xrayforge --version` 输出 `xrayforge 0.2.1`；`git ls-remote --heads --tags origin` 显示 `refs/heads/main` = `df8f66b`、`refs/heads/dev` = `f9d7859`、`refs/tags/v0.2.1^{}` = `df8f66b`；`git merge-base --is-ancestor df8f66b origin/main` 成立。该组值是首次推送后的快照，后续发布记录合回不改变 tag 指向。
9. 本轮无临时实施计划 Markdown 需删除（`docs/plans/` 下仅跟踪固定说明 `README.md`）。按业主要求，本次未触发或等待远端 CI。

## 7. 手工验证清单

自动化测试不能覆盖的部分，每个里程碑结束时人工走查并在完成报告中记录结果：

- [ ] 真实终端中键盘导航符合按键模型
- [ ] 终端缩放过程中与缩放后布局正确
- [ ] 单色配色方案下信息完整
- [ ] 中文标签对齐正确（Lip Gloss 宽度计算）
- [ ] 有未保存修改时退出，三选一行为正确
- [ ] 用真实 Xray 二进制跑一次原生校验，临时目录已清理、无残留进程
- [ ] 导入一个带注释的官方示例，导出后注释仍在原位

### 7.1 2026-12-07 M6 冒烟记录

使用伪终端实际启动 `go build` 产物验证：

- 空配置库启动：标题、配置库与 Xray 状态可见，`q` 正常退出（退出码 0）。
- 通过启动参数导入 socks/freedom 配置：总览显示 inbounds/outbounds；`Ctrl+V` 后出现校验结果页。
- 自动化模型测试另覆盖 80×24 / 120×40 / 200×60、窄屏提示、配置库增删/设置/导出、出站编辑、排序还原与问题跳转。

尚未完成真实终端的单色配色、中文视觉对齐与缩放逐帧走查；M6 收尾时仍需按上表逐项确认。

### 7.2 2026-12-07 M7 冒烟记录

- 使用 120×40 伪终端和隔离 `HOME`，以 `XRAYFORGE_XRAY_BINARY=/opt/homebrew/bin/xray` 启动；启动状态显示 `Xray: 可用 (26.11.9)`。
- 实际进入并渲染：routing 规则结构化表单（含 outboundTag/domain）、balancer 列表与编辑表单（strategy/fallbackTag）、DNS server 表单、设置页；Esc 返回与设置页打开正常。
- 走查中发现并修复：输入框内 `,` / `?` 被全局快捷键截获、简单字符串 DNS server 仅打开即被转对象、已有 policy.system 在打开表单时被临时摘除、脚本字段重复生成、空 policy 分组导致 huh panic、未修改协议表单或空 stream 字段产生脏标记。
- 自动化补充了上述回归及 80×24 / 120×40 / 200×60 渲染测试。单色配色、中文视觉对齐与缩放**逐帧**走查当时仍未完成，OQ-21⑤；后于 M7 收尾补做，结果见 §7.3。
- 真实二进制：`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/xray ./internal/validation` 通过；`go build ./...`、`go vet ./...`、`go test -race ./...` 通过。原文所称 `golangci-lint run`（0 issues）本机无法复核（未安装），已按 2026-12-07 复核结论更正，见 §9。

### 7.3 2026-12-07 M7 收尾真实终端走查记录

使用 `tmux` 伪终端实际启动 `go build` 产物（隔离 `HOME`），逐项走查 §7 清单：

| 项 | 结果 | 证据 |
|---|---|---|
| 键盘导航 | 通过 | `n` 新建后进入总览、Esc 返回配置库；`t` 进入回收站、Enter 弹恢复确认、Esc 返回；`?` 打开帮助面板（确认含向导与回收站按键）。 |
| 终端缩放 | 通过 | 120×40 → 80×24 → 120×40 逐帧捕获，标题、列表、底部提示均完整，窄屏未截断关键信息。 |
| 单色配色 | 通过 | `TERM=dumb` 启动，配置库标题、Xray 状态、条目与提示全部可见，信息不依赖颜色。 |
| 中文标签对齐 | 通过 | 120×40 与 80×24 下「配置库」「回收站」「按键帮助」等中文标签与相邻信息对齐，无错位。 |
| 未保存退出三选一 | 自动化覆盖 | 模型测试覆盖脏状态退出与三选一；伪终端中新建后直接 Esc 返回未稳定复现脏状态，不作为逐帧走查证据。 |
| 真实 Xray 校验 | 通过 | `XRAYFORGE_XRAY_BINARY=/opt/homebrew/bin/xray` 启动，Ctrl+V 进入校验结果页并输出 Xray 判定；校验后检查 `/tmp` 无 `xrayforge` 临时文件、`pgrep -fl 'xray run -test'` 无残留进程。 |
| 注释导入导出 | 部分通过 | 以 `Shadowsocks-TCP/client.jsonc` 启动导入成功进入总览；JSON 预览首屏未直接显示注释（需滚动），保留性由 `serialization` 的 98 样本往返与 `app` 的 `TestSaveAndLoadPreservesComments` 覆盖。 |

未达成逐帧走查的两项按实记录，不把自动化结果冒充为人工走查（OQ-21 结论已据此登记）。

### 7.4 2026-12-07 0.1.1 收尾表单焦点复看记录

针对本轮「凭据显隐不重置焦点」与「字段切换」改动，用 `tmux` 120×40 伪终端启动 `go build` 产物（隔离 `HOME`，带一个含 id/level/email 的 VLESS 入站），逐帧捕获条目表单：

| 项 | 结果 | 证据 |
|---|---|---|
| 初始焦点 | 通过 | 打开 `users[0]` 表单后高亮在 `id`，值为掩码 `************************************`。 |
| Tab 切换字段 | 通过 | Tab 一次高亮从 `id` → `level`；再 Tab → `email`；两次 `ESC[Z`（Shift+Tab）依次退到 `level`，焦点标记与字段一一对应。 |
| Ctrl+B 凭据显隐 | 通过 | 焦点停在 `level` 时按 Ctrl+B，`id` 由掩码变为明文 `b27-test-uuid-...`，`level` 仍高亮；再次 Ctrl+B 恢复掩码，焦点仍在 `level`。 |
| 中文标签对齐 | 通过 | 120×40 与 80×24 下「监听地址」「端口 / 端口区间」「协议」等标签与值对齐；80×24 表头按预期折叠为 `XrayForge 0.1.1 … › 表单`，底部提示含 `Ctrl+B 凭据显隐`。 |
| 退出与清理 | 通过 | Esc 逐层返回后 Ctrl+Q 退出，tmux 会话自动销毁；`pgrep -fl xrayforge-b27` 无残留进程。 |

说明：`tmux send-keys S-Tab` 实际发送的是前进 Tab（焦点到 `flow`），Shift+Tab 用 `Escape [Z` 才正确复现；这不是产品缺陷。此前焦点行为只由自动化守护，本轮补上真实终端证据。

### 7.5 2026-12-08 OQ-22 迁移真实终端走查记录

用 `tmux` 120×40 伪终端启动 `go build` 产物（隔离 `HOME`，以含 `vnext` 的 VMess 出站配置作为启动参数），逐帧走查迁移入口：

| 项 | 结果 | 证据 |
|---|---|---|
| 进入与热键 | 通过 | 总览 `j` → Enter 进入 outbounds 列表，Enter 打开 `outbounds[0] · vmess (proxy)` 表单；`Ctrl+K` 打开面包屑为 `… › JSON 编辑` 的迁移预览页，标题为「旧 → 扁平迁移 · settings」。 |
| 预览内容 | 通过 | 预览首屏显示 `"address": "example.com"`、`"port": 443` 等扁平键，无 `vnext`；底部提示「未映射字段已原样保留（当前版本不识别）：alterId」。 |
| 应用迁移 | 通过 | 预览页 `Ctrl+S` 回到表单，`address` 值为 `example.com`、`port` 为 `443`；未知字段仍以「未支持字段 1 个」只读列出。 |
| 快照还原 | 通过 | Esc 回到 outbounds 列表按 `u`，提示「已还原本条目」，恢复进入表单时的旧形态条目。 |
| 退出与清理 | 通过 | `Ctrl+Q` 退出后销毁 tmux 会话，`pgrep -fl xrayforge` 无残留进程。 |

热键选择教训：最初绑定 `Ctrl+M`，真实终端中 `Ctrl+M` 就是回车（ASCII CR），被 huh 表单当成 Enter，无法进入迁移预览；自动化用 `tea.KeyPressMsg{Code:'m', Mod:tea.ModCtrl}` 构造时却能通过，属于模型测试无法替代真实终端的证据。已改为 `Ctrl+K`（不与列表的 `K` 排序冲突），并在键位表/帮助/footer 同步。

### 7.6 2026-12-08 验收评审 §6 未核实项复验记录

对应 [reviews/2026-12-08-m0-m7-acceptance.md](./reviews/2026-12-08-m0-m7-acceptance.md) §6「真实终端走查只能追溯文字、视觉表现未重新走查」。本轮为纯验证，未改产品代码；目的是让 §7.1 七项与 §7.4 两项在变更后可重放。

环境：`go build -o /tmp/xrayforge-walk ./cmd/xrayforge`；`HOME=/tmp/xf-walk-home`（隔离数据目录）；`XRAYFORGE_XRAY_BINARY=/opt/homebrew/bin/xray`；`tmux` 会话 120×40 启动，按需 `resize-window` 到 80×24 / 200×60。

| 项 | 结果 | 证据 |
|---|---|---|
| 键盘导航 | 部分通过 | 配置库 → 总览 → `inbounds` 列表 → `inbounds[0] · vless` 表单，逐层 `Esc` 返回正确；`t` 进回收站、`Enter` 弹「确认恢复」、`Esc` 返回正确。但 120×40 下 `?` 帮助面板在「条目列表」分组处截断，`t`/`T`/`w` 等后段按键不可见且无法滚动，见 OQ-31 |
| 终端缩放 | 通过 | 120×40 → 80×24 → 200×60 → 120×40 逐帧捕获；标题、条目与底部提示均完整；80×24 面包屑按预期折叠为 `XrayForge 0.1.1 … › 表单`，窄屏未截断关键信息 |
| 单色配色 | 通过 | `TERM=dumb` 启动，标题、`Xray: 可用 (26.11.9)`、条目与 `›`/`↑↓`/`✗` 标记、底部提示全部以文本可读，信息不依赖颜色 |
| 中文标签对齐 | 通过 | 120×40 与 80×24 下，入站表单「监听地址」「端口 / 端口区间」「协议」「标签」，条目表单「id/level/email」均与相邻值对齐，无错位 |
| 未保存退出三选一 | 通过 | 条目表单改脏后 `Ctrl+Q` 出现「保存并继续 / 放弃修改 / 取消」三选一，`←/→` 可切换：取消留在原屏，保存并继续与放弃修改均正常退出会话 |
| 真实 Xray 校验 | 通过 | 以 `VLESS-TCP/config_client.jsonc` 启动，`Ctrl+V` 输出 Xray 判定 `Failed to start: main: failed to load config files: [.../xrayforge-check-…]` 并附本地 `settings.id` 必填错误；校验后 `ls -d "$TMPDIR"xrayforge-check-*` 无匹配、`pgrep -fl 'xray run -test'` 无输出。注：`/tmp` 下若干 `xrayforge-b10`/`b27`/`audit` 等文件为 12-07 人工走查遗留，非本次产生，也未新增 `xrayforge-check-*` |
| 注释导入导出 | 通过（替代样本） | 实查 `Shadowsocks-TCP/client.jsonc` **不含注释**（计划指定的样本与其目的不符）；改用同库官方示例 `VLESS-TCP-REALITY (without being stolen)/config_client.jsonc`（含首行注释与 `id` 行尾注释）复制到 `/tmp/walk-comment.jsonc`，导入后 `Ctrl+E` 导出并确认覆盖：`diff` 仅显示缩进规范化与行尾空格差异，两处注释均保留在原位，旧文件存为 `.bak` |

视觉复验（§7.4 两项，在 `users[0]` 条目表单中重放）：

| 项 | 结果 | 证据 |
|---|---|---|
| 凭据显隐焦点 | 通过 | 初始焦点 `id`、值为掩码；`Ctrl+B` 后 `id` 变明文 `b27bfa2f-…`，焦点仍在 `id`；焦点移到 `level` 后再按 `Ctrl+B`，仅 `id` 在明文/掩码间切换，`level` 保持高亮 |
| 字段切换 | 通过 | `Tab` 依次 `id` → `level` → `email`；`Escape [Z`（Shift+Tab）由 `email` 退回 `level`，高亮与字段一一对应 |

§7.5 迁移记录核对：`git log ae7b503..HEAD -- internal/tui/protocol_form.go internal/tui/keys.go internal/tui/items.go internal/app/legacy_migrate.go` 无输出（走查后无相关代码变更）；`Ctrl+K`、预览标题「旧 → 扁平迁移 · settings」、列表 `u` →「已还原本条目」均与 §7.5 一致。以含 `vnext` 的 VMess 出站冒烟：`j` → `Enter` → `Enter` → `Ctrl+K`，预览显示 `address`/`port` 与「未映射字段已原样保留…alterId」，与 §7.5 一致，故不重走整轮。

本轮发现两个缺陷，已在 [oq.md](./oq.md) 登记，不在本复验计划内修复：

- **OQ-30**：磁盘已有配置时不带启动参数启动，首屏仍显示「暂无配置」与「配置库未连接」；`n` 新建一次后 `Esc` 返回才列出全部条目。从回收站恢复后返回配置库同样不刷新。
- **OQ-31**：120×40 下帮助面板截断且不可滚动（200×60 下完整）。

已知限制：伪终端走查覆盖文本层与布局，**不覆盖真实字体渲染差异**；`TERM=dumb` 只验证「信息不依赖颜色」，不验证彩色下的对比度。

门禁（当次实跑）：`go build ./...`、`go vet ./...`、`gofmt -l internal cmd`（无输出）通过；`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...` 9 个包全部 ok（`xray` 3.103s、`tui` 2.904s、`arch` 2.513s）。

### 7.7 2026-12-09 OQ-30 / OQ-31 修复复验记录

对应 [oq.md](./oq.md) 中 OQ-30、OQ-31 的关闭。修复为：注入配置服务后刷新栈内配置列表；确认框动作后统一刷新所有列表屏幕；帮助面板按可用高度裁剪并支持滚动。

环境：`go build -o /tmp/xrayforge-tui ./cmd/xrayforge`；`tmux` 120×40 伪终端；隔离 `HOME`（空配置库）；`XRAYFORGE_XRAY_BINARY=/opt/homebrew/bin/xray`。

| 项 | 结果 | 证据 |
|---|---|---|
| 启动首屏刷新 | 通过 | 空配置库不带启动参数启动，首屏显示「配置库」与「（暂无配置；按 n 新建…）」，**不再出现**「配置库未连接；可通过启动参数导入」。注入后列表已按 `ListSummaries` 重载，对应自动化 `TestConfigListRefreshesAfterServiceInjection` |
| 回收站恢复后列表刷新 | 通过（自动化） | `TestTrashRestoreRefreshesConfigList` 覆盖：从回收站恢复并返回配置库后，恢复条目出现在下层列表中 |
| 帮助高度裁剪 | 通过 | 120×40 下 `?` 打开帮助，正文按可用高度裁剪，底部提示始终可见；自动化 `TestHelpPanelScrollsWithinHeight` 断言渲染行数不超过 `app.listLimit()` |
| 帮助滚动 | 通过 | 连续 `j` 滚到底后，帮助可见「打开回收站」「清空回收站」「引导生成条目」，即 `t`/`T`/`w` 等后段按键可到达；`k` 可滚回顶部，缩放后偏移夹紧，footer 提示为「j/k 滚动 PgUp/PgDn 翻页 Esc 返回」 |

本轮为缺陷修复，未改变无损契约、声明表结构与存储格式；四条新回归测试与既有 `TestHelpPanelMatchesKeys`、`TestTrashScreenListsAndRestores` 均通过。

### 7.8 2026-12-09 旧形态迁移独立验收复审记录

对应 [reviews/2026-12-09-legacy-migration-acceptance.md](./reviews/2026-12-09-legacy-migration-acceptance.md)。环境：当前 HEAD `60e67e8` 构建，tmux 120×40，隔离 `HOME`，`XRAYFORGE_XRAY_BINARY=/opt/homebrew/bin/xray`；真实二进制为 Xray 26.11.9。

| 场景 | 结果 | 证据 |
|---|---|---|
| VMess 预览、应用与原生校验 | 通过 | `Ctrl+K` 显示「旧 → 扁平迁移 · settings」与 `address`/`port`，`alterId` 告警保留；`Ctrl+S` 回到表单，`Ctrl+V` 显示「✗ 0 ⚠ 0」「未发现问题」 |
| 应用后提示 | 不符合 ADR | 底部实际显示「已应用 JSON 修改」，没有「返回列表后按 u 可还原」；模型探针得到同一消息，登记 OQ-34 |
| `u` 还原 | 通过 | 返回 outbounds 列表按 `u`，显示「已还原本条目」；模型探针确认 settings 恢复 `"vnext"` |
| SOCKS 官方旧样本 | **失败（OQ-32）** | 打开 `Socks5-TLS/config_client.jsonc` 的 `outbounds[0]`，`Ctrl+K` 后预览只有 `"address": ""`、`"port": 1234`；原 `servers[0].users[0].user/pass` 消失，且没有未映射字段告警。未应用即退出 |
| 退出与清理 | 通过 | 两轮均放弃未保存修改并退出，对应 tmux 会话结束，`pgrep` 无本次二进制进程，未新增 `xrayforge-check-*` |

同一轮 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/app ./internal/xray -run 'Migrat|Legacy' -count=1` 全部 PASS。另以一次性探针直接消费迁移预览并调用真实 Xray：五种基础协议及 VMess/VLESS `multiplex` 构造均通过；SOCKS `users` 构造虽然 `run -test` 为 OK，但预览已删除认证块，不能视为迁移正确。探针执行后已删除，永久回归缺口登记 DEBT-08。

### 7.9 2026-12-09 旧形态迁移缺陷修复终端走查

对应 OQ-32～34 与 DEBT-08。环境：当前 HEAD 构建产物（`go build -o /tmp/xrayforge-walk/bin/xrayforge ./cmd/xrayforge`），tmux 120×40，隔离 `HOME`，`XRAYFORGE_XRAY_BINARY=/opt/homebrew/bin/xray`（Xray 26.11.9），以含 `servers[0].users[0]` 的 SOCKS 旧形态配置为启动参数。

| 场景 | 结果 | 证据 |
|---|---|---|
| SOCKS 嵌套认证预览 | 通过 | `Ctrl+K` 进入「旧 → 扁平迁移 · settings」，预览含 `"user": "alice"`、`"pass": "s3cret"`、`"level": 2`，不再是只有 `address/port` |
| 应用迁移与提示 | 通过 | `Ctrl+S` 回到表单，`address`/`port`/`level`/`user` 已填充、`pass` 掩码显示；底部显示「已迁移为扁平 settings；返回列表后按 u 可还原」，不再被「已应用 JSON 修改」覆盖 |
| 应用后原生校验 | 通过 | `Ctrl+V` 显示「校验结果：✗ 0 ⚠ 0」「未发现问题」 |
| `u` 还原 | 通过 | 返回 outbounds 列表按 `u` 显示「已还原本条目」；再次按 `e` 打开 settings 可见 `servers`/`users` 已恢复 |
| 同名冲突不泄密 | 通过 | 服务器级与用户级 `level` 同时存在时中止，底部只显示「旧形态中 level 与 level 都映射到 level，迁移中止」，未出现配置中的口令 |
| 多用户不泄密 | 通过 | 两个用户时显示「servers[0].users 必须是恰好一个元素的数组」，未出现任何口令 |
| 退出与清理 | 通过 | 选择「放弃修改」后 tmux 会话正常结束，`pgrep` 无本次二进制进程，临时配置与构建产物已删除，未新增 `xrayforge-check-*` |

本轮只验证迁移输出与新版本原生配置校验，**不声称进行了真实 SOCKS 代理连接或认证握手**。对应自动化证据：`TestMigrateSOCKSStandardNestedUsers`、`TestMigrateSOCKSUnsafeUsersShapes`、`TestMigrateUnknownUsersNotSilentlyDropped`、`TestMigrateMultiplexField`、`TestMigratedOutputPassesNativeValidation`、`TestCtrlKShowsMigrationPreviewAndCancelKeepsOriginal`、`TestCtrlKAppliesMigrationAfterConfirm`、`TestMigrationUndoRestoresLegacyShapeFromOutboundsList`。

```bash
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/app ./internal/tui -run 'Migrat|CtrlK|Native' -count=1
```

### 7.10 走查记录模板

后续每次里程碑或发布前视觉验收按本模板在 §7 追加记录（沿用 §7.3 / §7.6 的表格口径）：

环境：`go build -o /tmp/xrayforge-walk/bin/xrayforge ./cmd/xrayforge`；`tmux` 120×40 伪终端；隔离 `HOME`；`XRAYFORGE_XRAY_BINARY=/opt/homebrew/bin/xray`。

| 项 | 结果 | 证据 |
|---|---|---|
| 配置库首屏 | 通过 / 不通过 / 自动化覆盖 | 空态提示、条目与底部提示的实测文字 |
| 总览与面包屑 | 通过 / 不通过 / 自动化覆盖 | 分区、计数与面包屑的实测文字 |
| 帮助面板滚动 | 通过 / 不通过 / 自动化覆盖 | 120×40 下裁剪与滚动到底后可见的按键 |
| 真实字体渲染与彩色对比度 | 通过 / 不通过 | 逐帧描述或截图；自动化不覆盖，不得用快照结果代替 |

结构快照只守护文本结构；真实终端验收仍须人工记录字体渲染与彩色对比度。

### 7.11 2026-12-09 无损导出（空白行 + 缩进）终端验收

对应 [ADR-0009](./adr/0009-lossless-blank-lines-and-indent.md) 与 DEBT-01。环境：`go build -o /tmp/xf-b4/xrayforge ./cmd/xrayforge`；tmux 120×40；隔离 `HOME`；以 4 空格缩进、含分组空行与行前注释的 `/tmp/xf-b4/sample.jsonc` 作为启动参数导入。

| 场景 | 结果 | 证据 |
|---|---|---|
| 导入与首屏 | 通过 | 总览显示 `inbounds 1 项`、`outbounds 1 项`、`log 已配置` |
| 内容修改 | 通过 | 进入 `inbounds[0] · socks` 表单，把 `tag` 由 `socks-in` 改为 `socks-in-2` 并 `Ctrl+S` |
| 导出 diff | 通过 | `Ctrl+E` 覆盖导出后 `diff -u sample.jsonc.bak sample.jsonc` **只有一行**：`-"tag": "socks-in"` / `+"tag": "socks-in-2"`；4 空格缩进、分组空行、行前注释全部原位保留，无格式噪声 |
| 退出与清理 | 通过 | `Ctrl+Q` 退出，tmux 会话销毁，`pgrep -fl /tmp/xf-b4/xrayforge` 无残留；旧文件按既有策略保留为 `.bak` |

自动化对应：`TestRoundTripPreservesBlankLinesAndIndent`（4 空格 + 注释前后空行 + 数组元素空行逐字节往返）、`TestEmbeddedExamplesCodecRoundTrip`（98 个官方 `.jsonc` 样本）、`TestEqualDetectsBlankLineLoss` / `TestEqualDetectsArrayBlankLineLoss`（空行纳入 `Equal`，`IndentWidth` 不纳入）。六条不变式的逐条证据见 [domain-model.md](./design/domain-model.md) §10。

操作注意：入站表单自身的 `e` 快捷键会打开 settings JSON，输入含该字母的文本时会被截获；本次改用 `F4` 并统一放行文本输入中的可打印字符，问题已修复并由 `TestProtocolFormTextInputAcceptsCharacterKeys` / `TestF4OpensSettingsJSONWhileInputFocused` 守护。

### 7.12 2026-12-10 表单输入与 F4 真实终端复验

对应发布候选 A1。环境：`go build -o /tmp/xf-a1/xrayforge ./cmd/xrayforge`；tmux 120×40；隔离 `HOME=/tmp/xf-a1-home`；合成 SOCKS 入站配置（无真实凭据）。

| 场景 | 结果 | 证据 |
|---|---|---|
| 文本输入含 `e` | 通过 | 进入 `inbounds[0]` 的 tag 输入框，将内容改为 `edge-entry`，逐字输入后停留在原表单，未打开 JSON 屏 |
| F4 打开 settings JSON | 通过 | 在 tag 输入框聚焦时按 `F4`，进入「JSON 编辑」并显示 `{"auth":"noauth"}`；Esc 返回后输入值仍保留 |
| 退出与进程清理 | 通过 | `Ctrl+Q` 弹出三选一，选择「放弃修改」后 tmux 会话退出；`pgrep -fl /tmp/xf-a1/xrayforge` 无残留 |

自动化对应：`TestProtocolFormTextInputAcceptsCharacterKeys`、`TestF4OpensSettingsJSONWhileInputFocused`、`TestItemListShortcutsStillWorkOutsideTextInputs`、`TestRoutingListEOpensJSONOutsideTextInputs`。

### 7.13 2026-12-10 发布候选迁移与主流程验收

对应发布候选 A3。二进制 `/tmp/xf-rc/xrayforge`（A2 后、版本冻结前构建，显示 `0.1.1`）；真实 Xray 26.11.9；所有配置均为合成 SOCKS/freedom 数据，无真实凭据。

**旧目录迁移演练**

分别构造旧 macOS（`~/Library/Application Support/XrayForge`）与 Linux（`~/.local/share/xrayforge`）目录，包含一份配置及元数据、一份回收站条目和指向 `/opt/homebrew/bin/xray` 的 `settings.json`，再把 `configs/`、`trash/`、`settings.json` 复制到隔离 `HOME` 的 `~/.xrayforge/`。

| 系统 | 结果 |
|---|---|
| macOS 旧目录 | 配置库显示名称、修改时间、`↑1 ↓1 ⚠ 2`；回收站条目可见；设置页正确显示 Xray 路径，状态 `可用 (26.11.9)` |
| Linux 旧目录 | 配置库显示同一合成配置与校验计数；启动、退出正常 |

演练后两个临时 HOME 已删除。该演练验证的是“手动复制后可读”，不表示实现了自动迁移。

**主流程走查（tmux 120×40，除单独注明外）**

| 场景 | 结果 | 证据 |
|---|---|---|
| 启动参数打开与保存 | 通过 | 带注释合成配置直接进入总览；此时配置库仍为空，`Ctrl+S` 后生成受管 ID，返回配置库可见。启动参数只建临时会话，不自动入库 |
| 原生校验 | 通过 | `Ctrl+V` 显示 `✗ 0 ⚠ 0`，无 error/warning；真实 Xray 集成测试另由 `-race` 全量覆盖 |
| JSON 预览与注释 | 通过 | 预览共 35 行，首行保留 `// 合成候选验收配置` |
| 帮助面板 | 通过 | `?` 显示全局、协议表单、条目表单、policy 等分组 |
| 导出 | 通过 | 导出到 `/tmp/xf-rc-export.jsonc`，权限 `0600`，注释仍在，Xray 可继续读取 |
| 缩放 | 通过 | 80×24 下总览与 footer 可见，恢复 120×40 后布局正常 |
| 删除与回收站恢复 | 通过 | 保存后的配置按 `d` 确认进入回收站，`t` 可见，Enter + `y` 恢复后配置库重新出现 |
| 单色与中文显示 | 通过（伪终端范围） | `TERM=dumb`、80×24 下配置名、数量与状态完整；中文未观察到错位。真实字体渲染与色彩对比度不在伪终端断言范围内 |
| 退出与进程清理 | 通过 | 无修改时 `Ctrl+Q` 直接退出，tmux 会话结束，`pgrep -fl /tmp/xf-rc/xrayforge` 无残留 |

全量自动化：`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1`，11 个包全部 `ok`（含 `cmd/xrayforge`）。临时配置、导出文件与隔离 HOME 在验收后清理。

### 7.14 2026-12-10 高频编辑真实终端走查

对应 0.2.0 高频编辑批次 B。环境：`go build -o /tmp/xf-b/xrayforge ./cmd/xrayforge`；tmux 120×40；隔离 `HOME=/tmp/xf-b-home`；合成 freedom / SOCKS / DNS 配置，无真实节点或凭据。

| 场景 | 结果 | 证据 |
|---|---|---|
| outbound 复制 | 通过 | 在 outbound 列表对 `direct` 按 `c`，源条目之后插入 `direct-copy` 并打开表单；Esc 返回后顺序为 `direct`、`direct-copy`、`proxy-a` |
| 路由目标选择 | 通过 | routing 列表按 `t` 打开目标选择器，选择 `proxy-a` 后进入规则表单，`outboundTag` 显示 `proxy-a`，原 `ruleTag=dns-flow` 保留 |
| DNS 摘要与关联规则 | 通过 | DNS 列表显示 `tag=dns-a domains=1 关联规则=1`；按 `R` 显示 `rules[0] dns-flow → direct`，未把 `dns-a-extra` 等近似标签算入 |
| 从 DNS 新建引用规则 | 通过 | 关联页按 `n` 追加 `routing.rules[1]` 并打开「规则目标」，可选手输 outbound/balancer、清除目标及现有 outbound；未臆造匹配条件 |
| 退出 | 通过 | 有修改时 `Ctrl+Q` 三选一，选择放弃后会话退出 |

自动化对应：`TestDuplicateOutboundFromListOpensCloneAndWarnsBalancer`、`TestDeleteOutboundConfirmationListsReferences`、`TestRoutingTargetPickerSetsOutboundAndClearsBalancer`、`TestDuplicateRoutingRuleInsertsAfterSource`、`TestDNSListShowsTagDomainsAndReferenceCount`、`TestDNSRelatedRulesListsExactInboundTagReferences`、`TestNewRuleFromDNSInfoPrefillsInboundTagAndAppends`。真实 Xray 链路 `TestDNSFlowConfigPassesNativeValidation` 以 26.11.9 验证两个 VLESS outbound + roundRobin balancer + DNS tag 路由配置可接受（测试节点使用私网地址，避免公网明文 VLESS 的独立限制）。

### 7.15 2026-12-11 编辑交互缺陷修复终端复验

对应「编辑交互缺陷修复批次」。环境：`go build -o /tmp/xrayforge-tui-check ./cmd/xrayforge`；tmux 120×40；隔离 `HOME=/tmp/xf-smoke-home`；合成一份 VLESS 入站（含 1 个 `users` 条目）配置，无真实节点或凭据。

| 场景 | 结果 | 证据 |
|---|---|---|
| `F1` 选值后立即刷新 | 通过 | 传输设置光标停在 `network`，`F1` 选择 `tcp` 后回到列表，无需再按键即显示 `network=tcp` 与行内 `tcp F1 选值` |
| 传输设置结构 | 通过 | 屏幕按「基础 / 安全 / 传输 / 高级」分组展示 16 个字段与当前值；`Tab` / `Shift+Tab` 可循环切换 |
| 传输单字段 `Enter` | 通过 | 在 `network` 按 `Enter` 进入单字段表单，再按 `Enter` 直接应用并返回列表，无空白页 |
| 条目列表末字段 `Enter` | 通过 | VLESS `users[0]` 表单聚焦最后一个字段 `encryption` 输入 `none` 后按 `Enter`，返回 `settings.users` 列表并保留条目，无空白页 |
| JSON 编辑器 `Enter` | 通过 | 打开 `streamSettings.tlsSettings`，按 `Enter` 只插入换行，编辑器视图保持可见 |
| 必填 / 可选提示 | 通过 | 用户条目表单显示 `id（必填）`、`level（可选）`、`email（可选）` 等标题 |

自动化对应：`TestValuePickerRefreshesRenderedForm`、`TestEntryFormEnterOnLastFieldAppliesAndReturns`、`TestJSONEditEnterKeepsViewAndAddsNewline`、`TestStreamScreenShowsGroupedFieldsAndTabSwitches`、`TestFieldTitleMarksRequiredAndOptional`。

### 7.16 2026-12-11 传输兼容过滤、JSON 编辑器与子对象结构化终端复验

对应 [reviews/2026-12-11-ui-compatibility-review.md](./reviews/2026-12-11-ui-compatibility-review.md) 的 B1～B3。环境：`go build -o /tmp/xf-b1/xrayforge ./cmd/xrayforge`；tmux 120×40；隔离 `HOME=/tmp/xf-b1/home`；合成一份 VLESS 入站，`streamSettings` 为 `network=ws`、`security=tls`，含 `tlsSettings` 与一个不生效的 `grpcSettings`，无真实节点或凭据。

| 场景 | 结果 | 证据 |
|---|---|---|
| 传输设置兼容过滤 | 通过 | `Ctrl+T` 后标题为 `network=ws security=tls`，列表只有 `network`、`security`、`tlsSettings`、`wsSettings`、`sockopt`，底部显示「已隐藏 11 个不兼容字段」 |
| `a` 展开全部字段 | 通过 | 按 `a` 后显示全部 16 个字段；`realitySettings` 标注 `[仅 security=reality 时生效]`，`grpcSettings` 标注 `[仅 network=grpc 时生效]`，底部显示「已显示全部字段（11 个不兼容）」；再按 `a` 恢复过滤 |
| REALITY 网络限制提示 | 通过（自动化） | `security=reality` 且 `network=ws` 时标题下显示「security=reality 不支持 network=ws（仅 raw/tcp/xhttp/splithttp/grpc）」，且 `realitySettings` 仍可见；自动化 `TestStreamScreenWarnsRealityOnUnsupportedNetwork` |
| 子对象字段级编辑 | 通过 | `tlsSettings` 按 `Enter` 后显示「streamSettings.tlsSettings  2 个键」与 `serverName string example.com`、`allowInsecure bool false`，不再直接展示整块 JSON |
| 单键修改 | 通过 | 在 `serverName` 按 `Enter` 进入单值表单，改为 `other.example` 后按 `Enter` 返回列表并显示新值；未知键仍保留 |
| 总览兼容计数 | 通过 | 返回总览后 `inbounds` 行显示 `⚠ 1` |
| 校验兼容 warning | 通过 | `Ctrl+V` 显示「✗ 0 ⚠ 1」，问题行指出 `$.inbounds[0].streamSettings.grpcSettings` 在当前 `network=ws`、`security=tls` 下不生效，并提示原值不会自动删除 |
| JSON 编辑器铺满与行数 | 通过 | 打开完整 JSON 后编辑区占满 120×40 屏幕，底部显示总行数；内容超出可视区时提示 `PgUp/PgDn` 滚动 |
| 缩放后行数 | 通过（自动化） | `WindowSizeMsg` 44 行高后编辑区行数从 21 调整为 35；自动化 `TestJSONEditorLayoutFillsWindow` |
| 退出 | 通过 | `Esc` 返回后关闭 tmux 会话，无遗留进程 |

自动化对应：`TestStreamFieldCompatibilityMatrix`（24 组 network / security / 字段组合与别名）、`TestStreamProtocolAliases`（raw/tcp、xhttp/splithttp、kcp/mkcp、ws/websocket）、`TestStreamScreenFiltersIncompatibleFields`（默认过滤、`a` 展开与原因、再次按 `a` 恢复）、`TestStreamEffectiveNetworkFollowsMethod`（`method` 覆盖 `network`）、`TestStreamScreenWarnsRealityOnUnsupportedNetwork`、`TestStreamCompatibilityRulesBothExamples`、`TestStreamCompatibilityFollowsMethodOverride`、`TestStreamRealityNetworkRuleBothExamples`、`TestRawObjectEntriesPreserveOrderAndUnknownKeys`、`TestRawObjectEntryWritesKeepOtherKeys`、`TestRawObjectEntryValidation`、`TestRawObjectEntriesRejectNonObject`、`TestStreamRawFieldOpensStructuredEditor`、`TestRawObjectEditKeepsUnknownKeys`、`TestRawObjectFullJSONFallback`、`TestJSONEditorLayoutFillsWindow`、`TestJSONEditorLinesBounds`；既有 `TestStreamScreenShowsGroupedFieldsAndTabSwitches`、`TestJSONEditEnterKeepsViewAndAddsNewline`、`TestProtocolAndStreamNoopDoNotDirty` 继续通过。

```bash
go build ./... && go vet ./... && golangci-lint run ./...
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1
```

当次实测：`go build ./...`、`go vet ./...` 通过，`golangci-lint run` 输出 `0 issues.`；`-race` 全量 11 个包全部 `ok`。


### 7.17 2026-12-11 B4～B7 嵌套字段与入口终端复验

对应 [reviews/2026-12-11-ui-compatibility-review.md](./reviews/2026-12-11-ui-compatibility-review.md) B4～B7。环境：`go build -o /tmp/xf-b47/xrayforge ./cmd/xrayforge`；tmux 120×40；隔离 `HOME=/tmp/xf-b47/home`；合成 VLESS + WS + TLS，`tlsSettings` 含 `serverName`、`alpn` 与 `certificates[0]`，无真实证书或凭据。

| 场景 | 结果 | 证据 |
|---|---|---|
| 协议表单传输入口 | 通过 | 在协议表单多次 `Tab` 可聚焦「传输设置 streamSettings」，显示 `network=ws security=tls · Enter 打开`；自动化 `TestProtocolFormStreamEntryOpensStreamScreen` |
| TLS 顶层结构化 | 通过 | `tlsSettings` 显示「3 项 · 字段已核实」以及 `serverName string example.com`、`alpn array`、`certificates array` |
| 证书数组递归 | 通过 | `certificates` 进入数组，再 Enter 进入 `[0]`，标题为 `streamSettings.tlsSettings.certificates.[0]`，显示 `certificateFile` / `keyFile`；`h` 可逐级返回 |
| 地址 / 端口 / method | 通过（自动化） | `address`、`port` 使用专用表单并写回 `Optional` / `uint16`，`method` 保持枚举；`TestStreamAddressAndPortStructuredEditing` 覆盖写入与越界端口拒绝 |
| JSON 即时语法状态 | 通过 | 在节点按 `e` 后底部显示「语法：JSON/JSONC 可解析」与行数；`TestJSONEditorSyntaxStatus` 覆盖非法内容 |
| 真实 Xray 校验 | 通过 | `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test ./internal/app -run TestStructuredStreamObjectPassesNativeValidation -v`：PASS；结构化写入 TLS `serverName`/`alpn`、WS `path`、sockopt `domainStrategy` 后 26.11.9 无 `xray.config_rejected` |
| 退出与清理 | 通过 | 放弃未保存修改退出，tmux 会话结束，临时目录删除 |

自动化对应：`TestRawFieldSpecsCoverEveryStreamObject`、`TestRawNestedCertificateArrayEditing`、`TestRawStringArrayEditsElementAsText`、`TestRawFinalMaskAndQuicParamsEditing`、`TestRawSecretAndUnknownFieldDisplay`、`TestStreamAddressAndPortStructuredEditing`、`TestProtocolFormStreamEntryOpensStreamScreen`、`TestJSONEditorSyntaxStatus`、`TestStructuredStreamObjectPassesNativeValidation`。

```bash
gofmt -l internal cmd
go build ./...
go vet ./...
golangci-lint run ./...
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./... -count=1
```

当次实测：`gofmt -l internal cmd` 无输出；`go build`、`go vet` 通过；`golangci-lint run` 输出 `0 issues.`；`-race` 全量 11 个包全部 `ok`。

### 7.18 2026-12-11 值规则、互斥提示与 F5 块预览终端复验

对应本轮 6 项修复诉求。环境：`go build -o /tmp/xrf ./cmd/xrayforge`；tmux 120×40；隔离 `HOME=/tmp/xf2/home`；`XRAYFORGE_XRAY_BINARY=/opt/homebrew/bin/xray`。

| 场景 | 结果 | 证据 |
|---|---|---|
| 模板屏指针窗口化 | 通过 | 连续按 `j` / `↓` 时选中项始终在可视区，底部显示「第 N/M 项」；`TestTemplatePickerKeepsSelectionInViewport` |
| F5 块预览 | 通过 | 编辑 inbounds 时按 `F5` 显示该块 6 键，结构体值折叠为「… 1 个键」/「… 2 个键」，不嵌套；`TestBlockPreviewFoldsNestedValues` |
| 端口非法值拒绝 | 通过 | 端口填 `44a` 被拒，提示「port: 字符串形式的端口必须是 0..65535 的整数：44a；填写数字、逗号分隔的端口或端口区间」，配置文件未被污染 |
| 监听地址非法值拒绝 | 通过 | 监听地址填 `0.0.0.0abc` 被拒，提示含「监听地址 … 不是合法形态」及下一步，配置文件未被污染 |
| decryption 枚举与生成 | 通过 | `F1` 选值屏含「none」与「用 Xray 生成」；生成后写入 `mlkem768x25519plus.native.600s.…`，原生 `xray run -test` 报 Configuration OK |
| 互斥提示 | 通过 | `realitySettings` 新增 `serverName` 被拒，提示「serverName 与已存在的 serverNames 互斥；请先删除或修改 serverNames」，已有值未被静默删除 |
| 传输屏键位总览 | 通过 | 传输屏底部列出各兼容子对象已核实的键名与数量（如「TLS（19 键）：allowInsecure certificates …」） |

自动化对应：`internal/domain/value_rules_test.go`、`internal/domain/exclusive_test.go`、`internal/tui/value_validation_test.go`、`internal/tui/block_preview_test.go`、`internal/tui/exclusive_test.go`。

当次实测：`go build ./...` 通过；`go test ./...` 全绿；`go test -race ./...` 全绿；覆盖率 domain 62.4%、tui 64.4%、validation 87.8%（门槛 domain ≥55%、tui ≥50%、其余 ≥70%）。

## 8. 文档一致性检查

文档层面的漂移已由 `internal/arch/doc_test.go` 工具化，随 `go test ./internal/arch/...` 执行；这是 DEBT-06 的偿还证据，本地门禁即当前唯一门禁：

| 测试 | 守护内容 |
|---|---|
| `TestNoFormalDocLinksIntoPlans` | 正式文档（排除 `docs/plans/`）不得链接到临时计划 |
| `TestRelativeDocLinksResolve` | 相对链接剥离锚点后目标必须存在；越出仓库根同样判违规 |
| `TestDocLinkGuardCatchesViolations` | 守护自检：内联样例验证两类违规会被判失败 |

检查器跳过围栏代码块与行内代码，链接目标剥离标题、锚点与 URL 转义；相对链接按所在文件目录解析。`http(s)://`、`mailto:` 等外部链接与纯锚点不检查。

手工复核附录（工具化前的原命令，保留作交叉验证）：

```bash
# 1. 正式文档不得链接到 docs/plans/ 下的临时计划（只检查 Markdown 链接）
grep -rnE '\]\([^)]*plans/' docs --include="*.md" | grep -v "^docs/plans/"

# 2. 相对链接目标必须存在（逐条核对输出）
grep -rhoE '\]\(\.[^)]+\)' docs --include="*.md" | sed -E 's/^\]\(//; s/\)$//' | sort -u
```

规则本身见 [development/doc-rules.md](./development/doc-rules.md)。

## 9. 验收基线与覆盖率门槛

2026-12-07 复核后固化。里程碑报告必须给出下列命令的真实输出，不能只写「通过」。状态规则见 [development/workflow.md](./development/workflow.md) §10、当前状态见 [roadmap.md](./roadmap.md) §2。

### 9.1 全量门禁

```bash
go build ./...
go vet ./...
gofmt -l internal cmd
golangci-lint fmt --diff
golangci-lint run
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
```

`gofmt -l` 必须无输出；`golangci-lint` 是否可用以当次实测为准，不可用时注明「未执行」，不得据此声称「0 issues」。

### 9.2 覆盖率门槛与跨包覆盖率

```bash
go test -cover ./...
go test -coverpkg=./internal/... -coverprofile=/tmp/xf-cover.out ./internal/... \
  && go tool cover -func=/tmp/xf-cover.out
```

> 本节是覆盖率数字与门槛的唯一登记处，其他文档只引用不重述。

提交前下限（单包视角 `go test -cover ./...`）：`app` / `tui` ≥ 50%、`domain` ≥ 55%，其余包 ≥ 70%（分档依据见 OQ-24）。2026-12-07 0.1.1 复核实测：`app` 77.6%、`domain` 58.6%、`jsonx` 72.8%、`serialization` 77.9%、`storage` 74.9%、`tui` 58.6%、`validation` 80.6%、`xray` 83.0%，各包均达标；2026-12-08 OQ-22 迁移复核实测：`app` 79.2%、`domain` 58.6%、`jsonx` 72.8%、`serialization` 77.9%、`storage` 74.9%、`tui` 59.7%、`validation` 80.6%、`xray` 83.0%，仍全部达标。2026-12-10 数据目录与日志批次实测：`app` 79.5%、`domain` 63.1%、`jsonx` 78.1%、`logging` 73.0%、`serialization` 78.2%、`storage` 77.3%、`tui` 60.9%、`validation` 87.0%、`xray` 83.0%，各包均达标；同一批次 `XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...` 全部通过。2026-12-10 发布候选 A1/A2 后实测：`cmd/xrayforge` 71.7%、`tui` 61.9%，其余包不因本次改动下降，仍全部达标。2026-12-10 高频编辑与 CLI 完成后实测：`cmd/xrayforge` 80.4%、`app` 78.5%、`domain` 63.1%、`jsonx` 78.1%、`logging` 73.0%、`serialization` 78.2%、`storage` 77.3%、`tui` 63.5%、`validation` 87.1%、`xray` 83.0%，全部达标；该结果对应合并前的 `dev` 候选 `770abae`。跨包 `jsonx/value.go` 的 `isValue` 为纯接口标记方法（无语句可测）；跨包覆盖率用于定位「单包测试看似够、实则被上层覆盖」的盲区。

### 9.3 官方样本库完整性

`internal/serialization/testdata/configs/` 必须与 `reference/Xray-examples` 下全部 98 个 `.jsonc` 逐字节一致。副本文件名由原相对路径映射而来：`/` → `__`，全角 `／` → `_`（如 `Trojan-gRPC-Caddy2／Nginx/server.jsonc` → `Trojan-gRPC-Caddy2_Nginx__server.jsonc`）。在仓库根目录核对：

```bash
find reference/Xray-examples -name '*.jsonc' | while read -r f; do
  rel=${f#reference/Xray-examples/}
  copy="internal/serialization/testdata/configs/${rel//\//__}"
  copy="${copy//／/_}"
  [ -f "$copy" ] || { echo "MISSING: $rel"; continue; }
  cmp -s "$f" "$copy" || echo "DIFF: $rel"
done
```

无 `MISSING` / `DIFF` 输出即为通过（2026-12-07 实跑：98 个全部一致）。数量对账：`find reference/Xray-examples -name '*.jsonc' | wc -l` 与 `ls internal/serialization/testdata/configs/*.jsonc | wc -l` 均应为 98。

### 9.4 性能基准

spec N-10 要求「解析 + 编码 < 50 ms」。基准用例按常见规模构造：40 条入站、40 条出站、150 条 routing 规则（均低于 N-10 的上限）。验证命令：

```bash
go test -bench=. -benchmem ./internal/jsonx ./internal/serialization
```

2026-12-07 实测（Apple M3，go1.27.4）：`BenchmarkCommonConfigParseEncode` 281.2 µs/op（58.99 MB/s、6505 allocs/op），`BenchmarkCommonConfigDecodeEncode` 890.3 µs/op（18.63 MB/s、13158 allocs/op），均低于 50 ms，N-10 达成。后者包含领域模型 decode + encode，是更保守的口径。
