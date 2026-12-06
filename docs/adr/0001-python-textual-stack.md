# ADR-0001：技术栈选用 Python + Textual

- 状态：已接受（待业主批准依赖）
- 日期：2026-12-07

## 背景

原始需求的第一项任务就是技术栈与 TUI 框架比选。约束：TUI-only、无损 JSON 往返、以 Xray-core 源码为规范来源、M1 需要逐字段高频迭代。

## 决策

语言用 Python（≥ 3.12，`uv` 管理），TUI 框架用 Textual，JSON 用标准库，数据目录用 `platformdirs`，测试用 `pytest`。

## 备选方案

| 方案 | 不采用的原因 |
|---|---|
| Rust + Ratatui | 布局、表单控件、焦点管理基本手写；无损 JSON 样板代码多；规范迭代成本高 |
| Go + Bubble Tea | 与上游 `infra/conf` 强耦合；上游解析丢未知字段；`encoding/json` 不区分缺失与 `null` |
| Node + Ink | 终端表单类生态弱；类型与运行时校验需两套工具 |

## 后果

- 正面：开发效率高，缩放与布局由框架处理，Python 标准库 `json` 天然满足三态与保序。
- 负面：需要 Python 运行环境，首启比单二进制慢，分发方式需后置决策（architecture.md A-2）。
- 新增依赖 `textual`、`platformdirs`、`pytest`（及开发依赖 `ruff`、`mypy`）需业主确认。
