# 提交与分支规范

## 1. 提交信息

Conventional Commits：`<type>(<scope>): <subject>`。

`type` 只取官方规范全集，不生造新 type：

`feat | fix | docs | style | refactor | perf | test | build | ci | chore | revert`

- subject 聚焦 **why**，而非 what。
- 不添加 AI 署名或 `Co-authored-by` 尾巴。

## 2. 原子提交

- 一个 commit 只做一件事。
- 提交前先 `git status` / `git diff` 审阅。
- 不提交密钥、凭据或无关文件。
- **特别注意**：Xray 配置含明文凭据（`id`、`password`、`privateKey`）。不要把真实配置、导出的 `.bak`、或调试用的临时配置提交进仓库。

## 3. 分支

- 主线（`main`）保持可发布。
- 功能开发用短生命周期分支，命名体现目的（`feat/*`、`fix/*`）。
- 跟随项目既有分支策略，不擅自切换或重命名分支。

## 4. 历史可追溯

- 不自动 `amend` / `rebase` / `force push`，不改写已发布的提交。
- 不修改 git 全局配置。
- 禁止 `git push --force`（尤其对主线）、`git reset --hard`、`git clean -fd`。

## 5. 对外动作需授权

- `push` 属于对外发布，须业主明确指示后执行，不自动推送。
- 提交（commit）可以在完成并验证后主动进行。
