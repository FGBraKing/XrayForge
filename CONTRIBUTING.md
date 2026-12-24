# 参与贡献

欢迎Issue、反馈与 Pull Request。动手前请先阅读 [AGENTS.md](AGENTS.md) 与
[docs/development/workflow.md](docs/development/workflow.md) 中的工作方式与硬性约束；
规则按 [docs/development/](docs/development/) 分层维护，本文只说明对外协作入口。

## 开发流程

1. 在 Issue 中说明问题或提议，避免范围外扩大；涉及架构、配置模型或新增依赖时先登记 ADR / OQ。
2. 从 `dev` 分支创建短生命周期分支（如 `feat/*`、`fix/*`），不直接向 `main` 提交。
3. 按 [docs/test.md](docs/test.md) 运行与改动匹配的检查；公共基础设施改动跑全量门禁。
4. 提交信息遵循 Conventional Commits：`<type>(<scope>): <subject>`；一个提交只做一件事，
   提交前自检 `git status` / `git diff`，不添加 AI 署名或 `Co-authored-by` 尾巴。
5. 发起 PR 时目标分支为 `dev`，说明改动范围、验证命令与真实输出。

## 提交前检查

```bash
go build ./...
go vet ./...
gofmt -l internal cmd                 # 必须无输出
golangci-lint fmt --diff
golangci-lint run
XRAYFORGE_TEST_XRAY=/path/to/xray go test -race ./... -count=1
```

`XRAYFORGE_TEST_XRAY` 用于启用真实 Xray 二进制校验测试；未设置时相关测试会跳过，
请在 PR 中注明是否实跑。完整口径见 [docs/test.md](docs/test.md) §6 与 §9。

## 凭据与隐私

- **不要提交真实 Xray 配置、`.bak` 导出文件或调试转储**：其中可能包含明文 `id`、
  `password`、`privateKey` 等凭据（见 [SECURITY.md](SECURITY.md)）。
- 测试与文档中的 UUID、密码、地址一律使用占位值或上游公开示例值。
- 漏洞报告按 [SECURITY.md](SECURITY.md) 的私密渠道提交，不公开建 Issue。

## 许可证与第三方素材

- 向本项目提交的贡献默认按 [LICENSE](LICENSE)（Apache-2.0）授权。
- 新增第三方依赖或示例素材前，先确认许可兼容性与署名义务；测试样本与内置模板中
  来自 `XTLS/Xray-examples` 的内容适用 **CC BY-SA 4.0**，具体范围与修改说明见
  [NOTICE](NOTICE)，改动这些文件时应保留署名与修改标注。
