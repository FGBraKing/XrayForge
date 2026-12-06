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

### 3.1 分支模型

| 分支 | 角色 | 规则 |
|---|---|---|
| `main` | 可发布主线 | 只接受来自 `dev` 的里程碑 / 关键节点合并，日常不直接提交 |
| `dev` | 日常开发集成分支 | 所有日常开发在此进行，保持可构建、测试通过 |
| `feat/*`、`fix/*` | 短生命周期工作分支 | 从 `dev` 拉出，完成后合回 `dev`，不直接合入 `main` |

### 3.2 开发与合并流程

1. 日常开发在 `dev` 上进行；单个任务可拉 `feat/*` 或 `fix/*`，完成并验证后合回 `dev`。
2. `dev` 上每个提交前先验证（见 [workflow.md](./workflow.md) §3），保证 `dev` 随时可构建。
3. 合回 `main` 的时机：里程碑验收通过（见 [roadmap.md](../roadmap.md)），或业主指定的关键节点（如对外发布前）。
4. 合回 `main` 前先跑全量测试；合入 `main` 需业主确认。
5. 合并使用 `git merge --no-ff`，保留分支历史，便于追溯里程碑边界。
6. 不擅自切换、重命名或删除 `main` / `dev`；不擅自改写分支历史。

## 4. 历史可追溯

- 不自动 `amend` / `rebase` / `force push`，不改写已发布的提交。
- 不修改 git 全局配置。
- 禁止 `git push --force`（尤其对主线）、`git reset --hard`、`git clean -fd`。

## 5. 对外动作需授权

- `push` 属于对外发布，须业主明确指示后执行，不自动推送。
- 提交（commit）可以在完成并验证后主动进行。
