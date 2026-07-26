# Issue Tracker：GitHub

本仓库的 Issue、Spec 和 Wayfinder 地图均发布到 GitHub Issues，使用 `gh` CLI 操作。

## 基本操作

- 创建：`gh issue create --title "..." --body-file "..."`
- 读取：`gh issue view <number> --comments`
- 查询：`gh issue list --state open --json number,title,body,labels,comments`
- 评论：`gh issue comment <number> --body "..."`
- 添加或移除标签：`gh issue edit <number> --add-label "..."` / `--remove-label "..."`
- 关闭：`gh issue close <number> --comment "..."`

在仓库目录内运行时，由 `git remote -v` 自动确定目标仓库。

## PR 分诊

外部 PR 不作为需求或分诊入口。需求、Spec 和任务统一使用 GitHub Issues。

## 技能发布规则

- 技能要求“发布到 Issue Tracker”时，创建 GitHub Issue。
- 技能要求“读取相关 Ticket”时，使用 `gh issue view <number> --comments`。

## Wayfinder 操作

- 地图：使用 `wayfinder:map` 标签的单个 Issue。
- 子任务：优先使用 GitHub Sub-issues；不可用时，在地图任务列表和子 Issue 正文中建立双向引用。
- 类型标签：`wayfinder:research`、`wayfinder:prototype`、`wayfinder:grilling`、`wayfinder:task`。
- 阻塞：优先使用 GitHub 原生 Issue Dependencies；不可用时，在正文顶部记录 `Blocked by`。
- 前沿：地图中所有未关闭、无未关闭阻塞项、且无人认领的子 Issue。
- 认领：开始处理前先把 Issue 分配给当前执行者。
- 解决：发布结论评论、关闭子 Issue，并在地图的“已作出的决策”中追加一条上下文链接。
