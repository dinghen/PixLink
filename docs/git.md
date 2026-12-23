# 分阶段 Git 清单

学习者完成实现后发 **验收 G1.3**。AI 负责测试、复核差异和刷新提交命令。学习者检查文件归属、决定是否执行。查看卡片和 `--git` 只读取 Git，不会暂存、提交、切分支或推送。

## 一张卡，一次可解释的行为变化

统一用 `type(scope): 中文描述本次行为`。新功能用 `feat`，不改变行为的整理用 `refactor`，构建和依赖用 `build`，验收材料用 `test`，说明用 `docs`。修复已提交的缺陷时可用 `fix`。每张卡已提供完整标题，无需自行拼写。

下例仅适用于 G1.3 已验收、只修改了 router.go 的情况。写完用 `python study.py G1.3 --git` 查看候选命令。若标有“示例”，等实际产生改动再执行。逐行执行，检查报错或范围不符时停止。

```sh
git add -- "pkg/router/router.go"
git diff --cached --check -- "pkg/router/router.go"
git diff --cached --stat -- "pkg/router/router.go"
git commit --only -m "feat(router): 区分根页与静态兜底" -- "pkg/router/router.go"
git status -sb
```

- 路径按本卡范围内的实际改动筛选，包含未跟踪源码和已删除源码。测试、配置、构建输出和特殊文件名可能被过滤。`--git` 另对候选文件运行工作区和暂存区的差异检查。Git 无法判断同一文件里的不同任务。AI 验收时要对照完整工作区核实遗漏和无关改动。
- `--only` 只提交指定路径的**完整工作区版本**，保留其他文件的暂存状态。暂存后若又编辑过，先重新核对。若同一文件还涉及其他工作、冲突或部分暂存，不要照抄整文件命令。先看 `git diff` 和 `git diff --cached`，按实际需要用 GoLand 选择改动块提交。
- `git diff` 不显示未跟踪文件正文。核对新文件，排除真实配置、凭据、日志和构建产物。没有文件变化的观察卡和回归卡跳过提交，不建空提交。

## 学习包与实现分别保存

探活测试已在 `091f8ac` 随 G1.1 提交。这次迁移需把旧路径的删除和新路径的加入放在同一笔资料提交中。以下命令只供首次保存当前学习包使用。先确认目录只有学习材料，不包含其他改动。若仅在本地学习，可暂缓此笔。

```sh
git status --short -uall -- AGENTS.md README.md study.py 开始学习.cmd docs testdata pkg/router/router_test.go
git add -- AGENTS.md README.md study.py 开始学习.cmd docs testdata pkg/router/router_test.go
git diff --cached --check -- AGENTS.md README.md study.py 开始学习.cmd docs testdata pkg/router/router_test.go
git diff --cached --stat -- AGENTS.md README.md study.py 开始学习.cmd docs testdata pkg/router/router_test.go
git commit --only -m "test(study): 统一分卡验收与提交指引" -- AGENTS.md README.md study.py 开始学习.cmd docs testdata pkg/router/router_test.go
git status -sb
```

提交后可用 `git log -1 --oneline` 查看结果。脚本只根据匹配的提交主题建议续学位置。验收证据与进度另行记录。同级原项目是独立仓库，练习仓库的提交不会包含其 `docs/replication`。
