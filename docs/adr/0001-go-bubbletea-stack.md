# ADR-0001：技术栈选用 Go + Bubble Tea

- 状态：已接受（依赖清单见 [architecture.md](../architecture.md) §1.1，OQ-1 已批准）
- 日期：2026-12-07
- 取代：Python + Textual 方案（同日拟定、同日废弃）

## 背景

原始需求的第一项任务就是技术栈与 TUI 框架比选。约束：TUI-only、配置无损往返、以 Xray-core 源码为规范来源、需要逐字段高频迭代的规范整理工作。

首版方案曾选 Python + Textual，并否决 Go。否决理由是「可 import `xray-core/infra/conf` 在进程内复用上游解析」带来的三个问题：与上游强耦合、上游解析丢未知字段、`encoding/json` 不区分缺失与 `null`。

**这三条针对的是「进程内复用上游解析」这条路线，而该路线已被 [ADR-0004](./0004-native-validation-via-subprocess.md) 独立否决。** 换言之，Go 语言本身此前并未被真正评估过；被否决的是一个方案，不是这门语言。

## 决策

| 项 | 选择 |
|---|---|
| 语言 | Go，`go.mod` 声明 `go 1.27`（本机 go1.27.4）；不启用 CGO，产出单一静态二进制 |
| TUI | Bubble Tea v2 + Bubbles v2 + Lip Gloss v2；表单用 huh v2 |
| JSON | 自写 scanner + 有序值树（[ADR-0005](./0005-jsonc-ordered-value-tree.md)），**不用** `encoding/json` 直接解码到结构体 |
| 数据目录 | 标准库解析（`os.UserHomeDir`），统一为 `~/.xrayforge`，不引第三方 |
| 测试 | `go test` + `go-cmp`；界面测试直接驱动 `App.Update` / `App.View`（OQ-17，2026-12-07 定） |
| 依赖版本 | 精确锁定。Charm 生态 2026 年刚完成 v2 迁移，import path 改为 `charm.land/...` |

## 备选方案

| 方案 | 不采用的原因 |
|---|---|
| Python + Textual | 需要 Python 运行时，首启慢，分发方式成为悬而未决的问题；数字字面量保真与 JSONC 读取都要自写钩子；本项目最大的资产是上百个字段的声明表，动态语言缺少编译期保障 |
| Rust + Ratatui | 布局、表单控件、焦点管理全部手写；规范整理阶段迭代成本高；无损 JSON 样板代码多 |
| Go + 进程内复用 `infra/conf` | 已被 ADR-0004 否决：运行时与上游耦合、解析丢未知字段 |

## 后果

- 正面：
  - 单一静态二进制：本地使用不需要语言运行时；将来若要分发也不需要额外的打包决策（当前默认不分发，见 OQ-3）。
  - `json.Number` 原生保留数字字面量，往返不会把 `1e2` 改写成 Xray 拒绝的 `100.0`。
  - 静态类型约束大规模字段声明，声明表与结构体的一致性可由测试双向校验。
  - `go:embed` 打包往返样本；`context` 处理原生校验超时比进程超时更干净。
- 负面：
  - TUI 能力要自己补：屏幕栈、返回保留草稿、模态确认、问题列表与表单联动，Textual 都是自带的。
  - Charm 生态刚迁到 v2，API 与大量既有资料不一致（含 `View()` 返回类型变化），必须锁版本并严格按 v2 文档实现。
  - 字段声明机制需重新设计（[ADR-0006](./0006-field-spec-single-source.md)）。
  - 中文宽字符对齐需实测，不能假定。
- 依赖清单见 [architecture.md](../architecture.md) §1.1（OQ-1 已批准）。

## 修订

- 2026-12-10：应用数据目录统一为 `~/.xrayforge`（原按 macOS / Linux 分别解析），见 [storage.md](../design/storage.md) §1。

## 与其他 ADR 的关系

- [ADR-0004](./0004-native-validation-via-subprocess.md) 不变：运行时仍把 Xray 二进制当黑盒。
- [ADR-0007](./0007-specgen-dev-tool.md) 允许**开发期**工具 import 上游结构体，产物不进发行二进制。
