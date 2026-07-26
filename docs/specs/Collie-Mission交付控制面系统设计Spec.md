# Collie Mission 交付控制面系统设计 Spec

## Problem Statement

现有单 Agent CLI、多 Agent Runtime、Issue Tracker 和 CI/CD 系统能够执行具体工作，却没有共同维护“一个复杂目标是否仍沿着正确路径推进并被证明完成”的权威状态。

用户需要在 Agent 会话、MultiCA Task、Issue、PR、流水线和人工确认之间手工拼接进展。一次 Run 成功、一个外部 Issue 关闭或 Agent 自述完成，都可能被误认为 Task 或 Mission 已经完成。执行中出现的新信息、失败和范围变化也缺少统一的影响分析、计划版本和确认记录。

Collie 需要成为这些执行者之上的 Mission 交付控制面。它必须稳定保存目标与验收承诺，允许计划发生受控变化，持续归一化异构执行状态，并依据结构化执行报告、证据和里程碑人工验收判断真实交付状态。

Collie 不能演变为第二个 MultiCA。它可以直接运行单 Agent CLI，也可以把 Task 交给 MultiCA，但不得重新建设不必要的多 Agent Runtime、消息总线或内部编排能力。

## Solution

Collie 提供本地优先的桌面 Mission 控制台和独立 Go Kernel。用户创建或导入 Mission，确认目标、完成要求、动态计划和验收方案后，系统把计划拆成 Stage 与 Task，并为每个 Task 绑定单 Agent CLI、MultiCA、人或确定性系统。

每次 Task 下发前，Collie 根据 Mission 目标、当前计划版本、Task、既定角色、约束、验证要求和前次交接内容生成任务提示词。直接 CLI 与 MultiCA 均通过统一 Runtime Adapter 语义接收任务、暴露进展快照并返回结构化执行报告。

Collie 的 Reconciler 将外部状态视为 Observation，而不是权威状态。Run 成功结束后，系统检查执行报告、验证结果和 Evidence，决定 Task 是等待验证、证据不足、需要返工、等待里程碑验收还是已经通过。只有所有强制完成要求得到有效证据支持、所有强制 Milestone Gate 通过且用户完成最终验收，Mission 才能完成。

执行中发现偏差时，参谋 Agent 依据当前 Mission 状态生成结构化 Change Proposal。已生效 Plan Version 不原地修改；提案经过影响分析和必要确认后发布新版本，并重新判断已有 Task 与 Evidence 是否仍然有效。

产品默认使用简体中文，支持英文。界面语言与 Mission 内容语言分离，切换界面语言不会自动改写已经确认的计划和审计记录。

## User Stories

1. 作为高级研发人员，我希望从自然语言或外部 Issue 创建 Mission，以便统一管理完整的软件交付目标。
2. 作为 Mission 负责人，我希望明确目标、范围、约束和完成要求，以便执行中始终保护最初的交付承诺。
3. 作为 Mission 负责人，我希望参谋 Agent 根据目标生成初始计划和验收方案，以便快速形成可执行路径。
4. 作为 Mission 负责人，我希望在启动前审阅和修改 Stage、Task、依赖、角色和验收节点，以便确认系统理解正确。
5. 作为 Mission 负责人，我希望计划只有在我确认后才生效，以免 Agent 根据未经确认的方案开始工作。
6. 作为用户，我希望 Mission、Task 和外部 Issue 被明确区分，以免外部 Issue 状态被误当成最终交付状态。
7. 作为用户，我希望一个 Mission 可以关联来源 Issue、PRD 或事故报告，以便保留目标来源。
8. 作为用户，我希望 Task 可以关联外部执行 Issue，但仍由 Collie 独立判断状态，以便保持控制面的权威性。
9. 作为计划制定者，我希望为每个 Task 绑定一个既定角色，以便系统根据职责封装合适的提示词。
10. 作为计划制定者，我希望角色与具体 Runtime 解耦，以便同一个角色可以由 Claude、Codex 或 MultiCA 承担。
11. 作为用户，我希望 Task 可以直接交给本地 Claude Code CLI，以便完成单 Agent 工作。
12. 作为用户，我希望 Task 可以直接交给本地 Codex CLI，以便按任务特点选择 Provider。
13. 作为用户，我希望 Task 可以交给 MultiCA Agent 或 Squad，以便复用已有多 Agent Runtime。
14. 作为用户，我希望 Task 可以交给人执行，以便把无法自动完成的事项纳入同一计划。
15. 作为用户，我希望系统在下发 Task 时只提供必要上下文，以免无关 Mission 历史污染 Agent 上下文。
16. 作为执行者，我希望收到明确的任务目标、范围、约束、输入、预期输出和验证要求，以便知道何时可以结束执行。
17. 作为执行者，我希望收到前次执行的交接摘要，以便重试、恢复或切换执行者后继续工作。
18. 作为用户，我希望查看统一的 Task 进展，而不用理解 Claude、Codex 和 MultiCA 的不同状态名称。
19. 作为用户，我希望看到当前活动、最近更新时间、阻塞原因和已产生的结果，以便快速判断 Mission 是否正常推进。
20. 作为用户，我希望执行者需要输入或批准时统一进入“需要你处理”，以便不必持续查看日志。
21. 作为用户，我希望关闭桌面窗口后 Kernel 仍能持续观察活动 Mission，以便长期任务不中断。
22. 作为用户，我希望 Kernel 重启后恢复 Mission、Run 和外部绑定状态，以便不会因应用重启丢失交付进度。
23. 作为用户，我希望直接 CLI 的 Session 与 Workspace 可以跨 Run 保留，以便支持恢复和连续执行。
24. 作为用户，我希望切换执行者时保留结构化 Workpad 和交接摘要，以便新执行者理解已完成与未完成工作。
25. 作为用户，我希望每个 Task 有一个持续存在的执行工作台，以便集中查看执行计划、验证进度、说明和困惑。
26. 作为用户，我希望执行工作台不能静默修改正式目标、计划和验收方案，以便执行细节不会污染交付承诺。
27. 作为用户，我希望 Run 结束后获得结构化执行报告，以便 Collie 能判断完成内容、剩余工作和验证结果。
28. 作为用户，我希望缺少结构化报告或证据时 Task 进入“证据不足”或“待验证”，以免 Agent 自述被当成完成事实。
29. 作为用户，我希望 PR、CI、测试报告和人工确认可以作为 Evidence 关联到完成要求，以便验收有明确依据。
30. 作为用户，我希望系统区分 Run 成功、Task 通过和 Mission 完成，以便每层状态表达真实含义。
31. 作为用户，我希望初始计划同时定义 Acceptance Plan，以便执行过程中诚实遵守既定验收方案。
32. 作为用户，我希望规划中显式标记 Milestone Gate，以便只在高价值节点进行人工验收。
33. 作为用户，我希望到达 Milestone Gate 后相关推进暂停，以便人工验收不会被系统绕过。
34. 作为验收人，我希望依据既定证据和验证方法作出通过、拒绝或附条件通过的决定，以便验收结论可追溯。
35. 作为 Mission 负责人，我希望最终 Milestone Gate 始终存在，以便 Mission 必须经过最终人工确认。
36. 作为用户，我希望外部执行失败、停滞、输入不足或证据缺失时被系统识别，以便及时采取控制动作。
37. 作为用户，我希望参谋 Agent 分析偏差并生成结构化 Change Proposal，以便理解为什么需要调整计划。
38. 作为用户，我希望 Change Proposal 说明受影响 Task、已有结果有效性和验收影响，以便做出知情决定。
39. 作为用户，我希望已生效计划不可原地修改，以便所有重大变化都有版本和审计记录。
40. 作为用户，我希望新 Plan Version 保留未变化 Task 的身份，并明确取消或替代关系，以便历史连续可读。
41. 作为用户，我希望计划变化后 Evidence 被重新判断为继续有效、待复验或失效，以免旧结果错误支撑新方案。
42. 作为用户，我希望首版参谋 Agent 只生成建议，由确定性规则和人工确认决定是否生效，以便智能能力不越权。
43. 作为用户，我希望未来可以为参谋 Agent 配置简单决策白名单，以便逐步提高自动化程度。
44. 作为用户，我希望默认使用完整中文界面，以免核心流程出现不必要的中英混杂。
45. 作为英文用户，我希望切换到英文界面和 Mission 内容语言，以便使用熟悉的语言工作。
46. 作为审计者，我希望关键状态、计划变化、人工决策和验收结论进入只追加事件账本，以便还原交付过程。
47. 作为用户，我希望 Mission 完成后生成目标结果、计划变化、执行者、Evidence 和遗留事项报告，以便复盘与交接。
48. 作为产品负责人，我希望首个端到端场景包含真实偏差和重规划，以便验证 Collie 的核心价值而非普通任务看板。
49. 作为 MultiCA 用户，我希望 Collie 首版延续熟悉的克制、高密度控制台体验，以便降低迁移和学习成本。
50. 作为 Collie 用户，我希望导航、列表、详情和状态信息全部围绕目标交付控制面重新组织，以免界面变成 MultiCA 的简单换皮。

## Implementation Decisions

### 产品与部署

- 正式产品名为 Collie；Mission OS 仅描述产品类别。
- 首版采用本地优先、单用户部署：Electron、React 和 TypeScript 构建桌面端，Go Kernel 负责权威状态与控制循环，SQLite 负责本地持久化。
- Electron 仅负责界面；Go Kernel 作为独立后台进程运行。默认随桌面端启动，关闭窗口后继续运行，并允许用户配置退出时停止。
- Kernel 通过本地接口和实时通道向桌面端提供状态。桌面端重连时以 Kernel 权威状态恢复界面。
- 产品默认简体中文并支持英文。所有用户可见枚举、状态、错误和提示使用国际化资源；内部代码标识符保持英文。

### 首版界面方向

- 首版可以参考 MultiCA 的整体控制台设计语言，包括克制的灰度层级、紧凑的信息密度、侧边导航、页面画布、浮层详情和颜色只表达状态的原则。
- Collie 不复制 MultiCA 的产品信息架构。所有一级导航、页面对象、卡片字段、状态、筛选器和操作必须替换为交付控制面语义。
- 一级工作入口围绕“需要你处理、我的目标、所有目标、执行资源、设置与集成”组织。
- Mission 详情围绕“概览、计划、任务地图、进展、验收、活动”组织。
- 首页优先展示目标摘要、当前阶段、正在执行、阻塞、待处理事项、验收完成度和最近重要变化。
- MultiCA 的 Agent、Squad、Runtime 和 Skill 只作为执行资源进入设置或选择器，不得重新成为 Collie 的主要工作对象。
- 界面组件、文案、图标和品牌资产使用 Collie 自有实现；允许复用经过授权且确有价值的基础交互或实现，但不得让上游对象模型渗入 Mission 页面。
- 动态任务地图是 Plan 与 Task 状态的只读投影和轻量交互面，不是 Runtime 编排画布或第二事实源。

### 数据所有权

- Collie 拥有 Mission、Completion Requirement、Acceptance Plan、Plan Version、Stage、Task、Execution Binding、Execution Workpad、Evidence Reference、Intervention、Change Proposal、验收状态和 Mission Event。
- 单 Agent CLI Adapter 拥有直接执行时的本地 Run、Session 与 Workspace 引用。
- MultiCA 拥有其 Agent、Squad、Runtime、Agent Task、Session、Workspace、Provider Event、日志和用量。
- GitHub 与 CI/CD 拥有 Commit、PR、Review、Pipeline 和测试结果。
- Collie 对外部对象只保存引用、摘要、必要快照、归一化状态和验证状态，不复制完整日志或代码仓库。

### Mission、Task 与 Issue

- Mission 表示最终交付承诺；Task 是 Mission 内可独立分配、跟踪和验证的最小工作单元。
- 外部 Issue 不是 Collie 的层级对象。它可以作为 Mission 的来源引用，也可以作为 Task 的外部执行载体。
- 一个 Task 只属于一个 Mission。同一时刻通常只有一个主要 Execution Binding，并保留历史绑定。
- 真正需要并行执行的工作拆成多个 Task，而不是让一个 Task 同时拥有多个主要执行者。
- 外部 Issue 关闭、Agent Task 完成或 Run 成功均不能直接将 Task 标记为通过。

### 计划与验收

- 已生效 Plan Version 不可原地修改。变化先形成 Change Proposal，批准后发布新版本。
- 未变化 Task 保持身份；新增 Task 获得新身份；取消和替代 Task 保留历史并记录替代关系。
- 初始计划必须同时产生 Acceptance Plan，将完成要求映射到 Evidence、验证方式、Milestone Gate 和验收人。
- 仅显式 Milestone Gate 需要人工验收，最终 Gate 强制存在。
- 改变或降低验收方案属于重大变化，必须人工确认。
- 计划变化必须重新评估已有 Evidence 的有效性。

### 参谋 Agent

- 参谋 Agent 是角色，不是独立 Provider。首版支持通过 Claude Code CLI 或 Codex CLI运行。
- 默认参谋 CLI 在设置中选择，Mission 创建时允许覆盖。Mission 执行期间保持所选 CLI 以维护上下文连续性。
- 首版参谋 Agent 只生成结构化目标摘要、计划、偏差分析、Change Proposal 和验收缺口分析。
- Mission Core 校验参谋输出并执行状态变化。参谋 Agent 无权直接修改已生效计划、降低验收方案或宣布 Mission 完成。
- 数据模型预留简单决策白名单，但首版不开放自主计划变更。

### Runtime 接入与源码复用

- Collie 同时支持直接单 Agent CLI 与外部 MultiCA，两者均为普通 Task 可选执行者。
- 直接 CLI 首期优先支持 Claude Code 与 Codex。
- Collie 不全仓 Fork MultiCA，也不继承其 Issue、产品 UI 或完整 Runtime 产品主线。
- 在商业授权允许的前提下，选择性复用 MultiCA 的单 Agent Backend、CLI 协议解析、Session 恢复、Workspace 和进程生命周期实现。复用范围需通过独立源码依赖分析确定。
- MultiCA 作为外部 Runtime，通过 Adapter 接入 Agent、Squad 和执行状态。
- 首版 MultiCA Adapter 固定兼容提交 `b0bae3f95ebe131079ae3f34e9cf39a62f69712e`：通过 Agent/Squad 列表发现执行资源，通过 `quick-create` 创建 Agent Task，通过 `task:*` WebSocket 事件观察实时进展，并以工作区 Agent Task 快照补偿断线和终态确认。
- Collie 保存 MultiCA Agent Task 与其承载 Issue 的外部引用；补充输入使用承载 Issue 的 Comment 接口，取消使用 Agent Task 取消接口。MultiCA Issue、消息流和内部 Runtime 状态不进入 Collie 主导航。
- MultiCA 服务地址、工作区标识和令牌环境变量名由桌面设置管理；令牌值只在运行时从环境读取，不写入 SQLite。测试或演示可显式启用隔离的演示连接，正式连接配置缺失时返回不可用，不静默回退。
- 本地单 Agent CLI 通过 Collie Runtime Registry 选择性接入。Registry 借鉴 MultiCA Runtime Profile 的配置分层，但由 Collie 本地控制面独立拥有，不依赖 MultiCA Server。
- Runtime Profile 将协议与实际命令解耦：`protocol_family` 决定使用 Claude 或 Codex 协议 Adapter，`command_name` 或本机 `path_override` 决定启动哪个 CLI，`fixed_args` 表示该 Runtime 的固定启动参数。
- Agent、角色与 Task 的执行绑定保存 `runtime_id`、模型、推理强度、角色提示词和 Agent 级参数，不把这些配置混入 Runtime Profile。一个协议可以注册多个官方 CLI 或兼容包装 CLI。
- 首版本地 CLI 的账号和凭据继续由 Claude Code、Codex CLI 的原生机制管理。Collie 不复制其账号系统，不在普通配置中保存明文密钥，只传递明确允许的环境引用。
- 首期还提供 Human Adapter 和 GitHub/CI Evidence Connector；Symphony Adapter 作为下一增量。
- Symphony 的 Workpad、Reconciliation、Last-known-good 配置和软件交付执行模式作为设计参考，不把 Elixir 服务作为 Collie 主内核。

### Runtime Adapter

- Mission Kernel 通过统一 Runtime Adapter 接口访问直接 CLI 和 MultiCA。
- 统一语义收敛为四个行为：提交 Task、观察进展快照、发送控制动作、收集执行报告。
- Adapter 隐藏 CLI 流式输出、MultiCA WebSocket、轮询、Session 恢复和 Provider 状态差异。
- 首版控制动作仅包含补充输入、批准或拒绝请求、取消和必要的恢复控制。
- 每次执行必须携带 Task 身份、Task 修订号、Plan Version、Run 身份和报告 Schema 版本，防止旧结果覆盖新计划状态。

### 提示词封装

- Task 在下发前由 Prompt Packager 生成角色提示词和任务提示词。
- 角色提示词定义职责、禁止事项、判断纪律和输出要求；角色与 Claude、Codex 或 MultiCA 解耦。
- 任务提示词由 Mission 目标、当前计划、Task、Role Profile、Acceptance Plan、Execution Workpad 和前次 Handoff 组合。
- 仅注入当前 Task 所需上下文，不默认注入完整 Mission 历史。
- 首版提供少量预定义 Role Profile，至少覆盖调研、方案、实现、验证和审查。
- Prompt 必须要求执行者返回约定版本的结构化 Execution Report。

### 进展与执行报告

- 运行中统一暴露 Run Snapshot，至少包含状态、进展摘要、当前活动、最近活动时间、输入需求、阻塞原因、已产生结果和外部引用。
- 首版统一运行状态为已提交、执行中、等待输入、阻塞、成功结束、失败、已取消和状态未知。
- Run、Task 与 Mission 使用彼此独立的状态机。Run 成功结束只表示执行者正常结束，Task 必须经过报告解析、Evidence 验证和既定 Gate；Task 通过也不能绕过 Mission 的最终人工验收。
- Run 结束时 Adapter 收集 Execution Report。报告至少包含结果、摘要、已完成工作、剩余工作、Artifact、验证结果、Evidence、发现的问题、计划偏差、未解决问题、下一步建议和 Handoff 摘要。
- 如果 Runtime 成功退出但结构化报告缺失或无法解析，Run 可以成功结束，但 Task 必须进入证据不足或待验证。
- 自然语言日志和 Agent 自述只用于展示，不直接驱动 Task 或 Mission 状态。

### Execution Workpad

- 每个 Task 拥有一个跨 Run 持久化的 Execution Workpad。
- Workpad 保存执行步骤、验证进展、Notes、Confusions 和 Handoff Summary。
- Workpad 以 `task_id` 作为唯一身份，保存修订号、最近更新时间、最近来源 Run 与 Execution Binding；Execution Report 结束时原子合并已完成工作、验证结果、问题、未知项和 Handoff Summary。
- Mission 目标、正式计划、完成要求和 Acceptance Plan 仍由对应权威模型拥有，Workpad 不得替代或静默修改它们。
- 切换执行者时，将 Workpad 和 Handoff Summary 封装进下一次 Task Execution Request。
- 需要返工的 Task 可选择新的直接 CLI、MultiCA Agent 或 Squad 创建新 Attempt；旧 Run、旧绑定和交接来源保留，不覆盖历史。

### Reconciler 与状态

- Reconciler 比较当前计划、完成要求、Acceptance Plan、Run Snapshot、Execution Report 和 Evidence，决定下一控制动作。
- 状态迁移借鉴 MultiCA 的控制面模式：Kernel 是权威状态的唯一写入者，Runtime 只上报 Observation 与 Result；持久化迁移必须校验允许的前置状态并原子提交；终态上报需要幂等和可重试；超时、取消、离线、等待资源与状态未知必须显式表达。
- 一次重试创建新的 Run，保留旧 Run 的终态与证据，不把失败 Run 原地改写成成功。外部晚到、重复或属于旧 Task 修订号的事件只能成为审计 Observation，不能覆盖当前计划状态。
- 首版可自动执行已确认计划内的确定性动作：提交就绪 Task、观察状态、按策略重试、收集报告、识别停滞与缺口、到达 Gate 时暂停。
- 首版不自动切换执行者、改变依赖、增删 Task、修改验收方案或越过人工 Gate。
- Run 成功后 Task 进入验证中；验证与 Evidence 满足后进入等待里程碑验收或已通过。
- Mission 只有在所有强制完成要求满足、所有强制 Gate 通过并完成最终人工验收后才能完成。

### 持久化与审计

- 使用关系型当前状态加只追加 Mission Event Ledger，不采用完整 Event Sourcing。
- 当前状态表用于查询和恢复；事件账本用于审计、计划变化时间线、故障诊断和完成报告。
- Adapter 原始日志保留在外部 Runtime，Collie 只保存必要引用和摘要。

### 首个架构验收场景

- MVP 的可用边界是用户能够完全通过桌面端完成一条 Mission 项目执行链路，而不是只启动桌面壳或只展示静态页面。
- 创建 Mission 并确认目标、计划和 Acceptance Plan。
- 在桌面端配置或选择 Claude/Codex Runtime Profile，并诊断 CLI 是否可用；同一配置模型允许绑定兼容包装 CLI。
- 把至少一个 Task 交给直接 CLI，把至少一个 Task 交给 MultiCA，并关联 GitHub/CI Evidence。
- 执行中发生失败或 Evidence 缺失。
- Reconciler 识别偏差，参谋 Agent 产生 Change Proposal。
- 用户批准后发布新 Plan Version，并重新判断已有 Evidence。
- Mission 到达 Milestone Gate，完成人工验收并最终生成完成报告。
- 关闭并重新打开桌面端后，Mission、当前计划、Task、Run、Workpad、Evidence 和待处理人工事项从 Kernel 权威状态恢复。

## Testing Decisions

- 测试只观察模块接口和用户可见结果，不断言 Adapter 内部 CLI 参数拼装、WebSocket 缓存或数据库实现细节。
- 最高测试面是完整 Mission 生命周期：从计划确认、Task 执行、偏差、计划变更、Evidence 重判到最终验收。
- Runtime Adapter 建立统一行为契约测试。同一组测试分别运行在直接 CLI 假 Adapter、MultiCA 假 Adapter和后续真实集成环境上。
- Runtime Adapter 契约至少覆盖提交、进展快照、等待输入、阻塞、取消、成功、失败、结构化报告缺失和状态未知。
- Prompt Packager 使用快照式或结构化断言测试角色职责、Mission 目标、Task 范围、约束、验证要求、语言和报告格式是否完整，同时确认无关上下文不会被注入。
- Reconciler 使用状态转换表测试，不模拟 Agent 推理。输入 Observation、Execution Report 和 Evidence，断言产生的 Task 状态、Intervention 或 Change Proposal。
- Plan Version 测试覆盖未变化 Task 身份保留、Task 取消、Task 替代、旧 Run 晚到结果和 Evidence 有效性重判。
- Acceptance Plan 测试覆盖显式 Milestone Gate、拒绝验收、附条件通过、验收方案变更和强制最终 Gate。
- 无人值守 MVP 端到端测试允许启用显式 `MockApprovalAdapter`，把需要人工介入的 Gate 记录为“模拟批准”并继续流程。该 Adapter 只能用于测试或演示模式，不得成为正式运行默认值，也不得在真人审批不可用时静默启用。
- MVP 测试或演示模式允许通过统一的 Mock Bootstrap 注入原本需要人工配置的数据，包括 Runtime Profile、CLI 可用性、MultiCA 连接、Mission 初始输入、外部 Evidence、人工补充输入和审批结果。注入数据必须有明确来源标记、可重复加载、可一键重置，并与正式数据隔离；正式模式不得因配置缺失而静默回退到 Mock。
- Execution Workpad 测试覆盖跨 Run 持久化、切换执行者交接以及不能修改正式验收方案。
- 持久化恢复测试应终止并重启 Kernel，确认 Mission、活动 Run、外部绑定、最后观察状态和待处理 Intervention 均能恢复。
- 直接 CLI 集成测试使用测试创建的假 CLI，不执行开发机器上真实安装的 Claude 或 Codex。
- MultiCA 集成测试优先使用其现有任务接口和事件夹具，并增加断线、重复事件和最终状态轮询补偿场景。
- GitHub/CI Connector 测试使用固定响应夹具验证 PR、Review、Pipeline 和测试结果到 Evidence 的映射。
- 界面测试验证用户能从目标摘要进入计划、进展、干预和验收，不以 MultiCA 的 Issue 或 Agent Task 作为主导航对象。
- 视觉回归与交互测试应确认 MultiCA 风格参考没有造成领域语义复用：同类布局可以相似，但导航、字段、状态和操作必须来自 Collie 领域模型。
- 端到端验收使用一个真实但受控的软件交付仓库，执行已定义的偏差与重规划主场景。

## Out of Scope

- 自研模型推理循环或 Tool Calling 内核。
- 自研多 Agent 消息总线、Squad 内部编排或 Runtime 内部 Graph。
- 全仓 Fork MultiCA 或把 Collie 实现为 MultiCA Issue 扩展。
- 替代 MultiCA、Symphony、GitHub Actions、Jenkins、Temporal 或 Airflow。
- 把外部 Runtime 的完整日志、代码仓库和内部会话复制到 Collie。
- 首版自动切换执行者或允许参谋 Agent 自主执行重大计划变更。
- 首版通用 LLM Eval 平台。
- 首版自由拖拽式工作流编排器。
- 首版跨团队、多租户、云端控制平面和跨设备同步。
- 首版复杂资源排期、工时、绩效和甘特图。
- 首版完整 Symphony Adapter、Buzz ACP Adapter 和通用 Runtime 市场。
- 自动翻译已经确认的计划、验收和审计记录。
- 在本 Spec 中确定 MultiCA 选择性复用的具体文件与依赖清单；该工作需要单独源码研究。

## Further Notes

- MultiCA 商业授权已经获得，允许在明确范围内 Fork 和复用源码；仍应固定上游 Commit、保留许可证与归属、维护差异清单并建立上游同步策略。
- 当前 MultiCA 复用目标是单 Agent CLI 接入及其必要运行支持，不是复用完整产品主线。
- 状态命名、Prompt 模板和用户文案默认使用中文；英文通过同一语义键提供。
- 首版应优先证明 Collie 能在真实偏差下保持目标、计划、Evidence 和验收的一致性，而不是追求 Runtime 数量。
- 本 Spec 完成系统设计主干。后续任务拆分应首先开展 MultiCA 源码复用边界研究、领域数据模型、Runtime Adapter 契约、Prompt Packager、Reconciler、Acceptance Plan、Execution Workpad 和端到端验证场景。
