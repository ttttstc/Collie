# Mission OS 现有能力复用与 Fork 方案

**版本：** v0.1
**状态：** 技术选型基线
**源码研读快照：** 2026 年 7 月 26 日
**研究对象：**

- `openai/symphony`
- `block/buzz`
- `multica-ai/multica`

------

# 1. 方案结论

## 1.1 总体技术路线

建议采用：

> **Mission OS 负责目标控制，Multica 负责主要运行时执行，Buzz 补充 ACP 接入，Symphony 提供软件交付执行模式和控制循环参考。**

整体分层：

```text
┌─────────────────────────────────────────────────────────────┐
│                      Mission OS 产品层                       │
│                                                             │
│  目标 │ 动态计划 │ 进展 │ 变更控制 │ 验收 │ 动态任务地图     │
└───────────────────────┬─────────────────────────────────────┘
                        │
              Mission Runtime Contract
                        │
┌───────────────────────▼─────────────────────────────────────┐
│                    Runtime Bridge 层                         │
│                                                             │
│  Multica Adapter │ Buzz ACP Adapter │ Symphony Adapter       │
│  Human Adapter   │ CI/CD Adapter    │ External Service       │
└──────────────┬───────────────┬───────────────────┬──────────┘
               │               │                   │
        Multica Runtime     Buzz ACP          Symphony
        Server + Daemon     Harness           Service
               │               │                   │
     Claude/Codex/...    ACP Runtime        Codex App Server
```

三个项目的定位分别为：

| 项目       | 在 Mission OS 中的定位                            | 复用方式                                 |
| ---------- | ------------------------------------------------- | ---------------------------------------- |
| Multica    | 主运行时平面、Agent 管理和主要 UI 参考            | 获得许可后 Fork；许可前独立部署集成      |
| Buzz       | ACP Runtime 接入、会话控制和进程生命周期补充      | 选择性复制 Apache 2.0 模块或独立 Sidecar |
| Symphony   | 软件交付专用执行器、调和循环和 Workspace 工程参考 | 原样部署接入，少量选择性复用             |
| Mission OS | 动态目标、计划变化、跨执行者状态和验收控制        | 自有核心代码                             |

------

## 1.2 最重要的架构决策

### 不把 Mission OS 直接做成 Multica 的 Issue 扩展

Multica 中的 Issue 和 Agent Task 可以作为 Mission 的执行载体，但不能直接替代：

- Mission；
- 动态计划；
- 计划版本；
- 变更影响；
- 完成要求；
- 验收结果；
- 人工决策。

正确关系应为：

```text
Mission
  ├── Stage
  │    ├── Work Item
  │    │    └── Multica Agent Task
  │    └── Work Item
  │         └── Symphony Issue Run
  ├── Plan Change
  ├── Decision
  └── Acceptance
```

Multica 管理“执行发生了什么”，Mission OS 管理“目标是否仍按正确路线走向完成”。

------

## 1.3 不建设第二套 Agent Runtime

Mission OS 不再开发：

- Claude Code 启动器；
- Codex App Server 客户端；
- ACP 协议客户端；
- Agent CLI 输出解析器；
- Agent Session 恢复；
- Agent 进程树清理；
- Runtime 心跳和注册；
- Agent Task Claim；
- Agent 流式消息标准化；
- Agent Workspace 创建和回收；
- Skill 和 MCP 注入底座。

上述能力优先从 Multica、Buzz 和 Symphony 中复用。

------

# 2. 许可证与 Fork 前置决策

这部分必须先于编码决策。

## 2.1 Symphony

Symphony 使用标准 Apache License 2.0，允许复制、修改、发布衍生版本，但需要保留许可证、修改声明和相关归属信息。

结论：

- 可以 Fork；
- 可以商业使用；
- 可以选择性复制代码；
- 不得使用 OpenAI 商标误导产品来源；
- 应保留第三方许可证及修改记录。

------

## 2.2 Buzz

Buzz 同样使用标准 Apache License 2.0，允许修改、再发布和商业使用，需满足许可证和归属要求；Apache 2.0 不授予 Block 商标使用权。

结论：

- `buzz-acp` 可以选择性 Fork；
- Agent 进程和会话管理代码可以复用；
- 可以改造成 Mission Runtime Adapter；
- 不复制 Buzz 品牌和商标资产；
- 不建议 Fork 整个 Buzz 产品。

------

## 2.3 Multica

Multica 不是标准 Apache 2.0，而是带附加条件的修改版许可证。

其许可证明确规定：将 Multica 源码作为面向第三方的托管服务、嵌入式产品组件或商业分发产品的一部分，需要获得商业许可；内部单一组织使用不要求商业许可。

Multica Web 前端还要求不得移除或修改其 Logo 和版权信息。

此外，Multica 桌面端自身的 `package.json` 标记为 `UNLICENSED`，因此直接复制 Electron 桌面端代码存在额外授权不确定性。

### 决策要求

在 Multica 商业许可未解决前：

- 可以用于公司内部原型和技术验证；
- 不应直接把 Multica 前端和服务端源码嵌入商业产品；
- 不应删除 Multica 品牌后直接发布；
- 不直接复制其 Electron 桌面端；
- 可以把自托管 Multica 作为独立外部系统，通过 API 接入 Mission OS；
- 可以参考其公开设计规范，使用自有代码重新实现相似视觉语言。

### 推荐路线

#### 路线 A：获得 Multica 商业许可

这是首选路线。

获得明确授权后：

- Fork Multica Monorepo；
- 保留并扩展其 Runtime、Daemon、Agent、Skill、WebSocket 和 UI 组件；
- 在同一 Go + TypeScript 技术栈中加入 Mission Domain；
- 将维护成本降到最低。

#### 路线 B：暂未获得商业许可

采用解耦架构：

```text
Mission OS
    │ API / WebSocket
    ▼
独立部署的 Multica
    │
Multica Daemon / Agent Runtime
```

Mission OS 不复制 Multica 源码，只把它当作外部执行平台。

同时：

- Mission OS 界面使用自有 Design Token 和组件；
- 视觉语言参考 Multica，但不复制品牌、源文件或专有桌面代码；
- ACP 直接接入能力由 Apache 2.0 的 Buzz 补充。

------

# 3. 三个项目源码能力评估

# 3.1 Multica

## 3.1.1 为什么 Multica 最适合做主运行时平面

Multica 已经实现了一个完整的本地和远程 Agent Runtime 架构：

- Next.js 前端；
- Go 后端；
- PostgreSQL；
- 本地 Agent Daemon；
- REST 与 WebSocket；
- 多种 Agent CLI 接入；
- Runtime 注册与心跳；
- Agent Task 生命周期；
- Workspace 隔离；
- Skill 和 MCP；
- Agent、Squad 和 Runtime 管理。

Daemon 会检测本地 Agent CLI、向服务端注册 Runtime、拉取任务、创建独立 Workspace、执行 Agent，并持续上报心跳与结果。

这正是 Mission OS 不应重新建设的部分。

------

## 3.1.2 可直接复用的统一 Agent Backend

核心目录：

```text
server/pkg/agent/
```

其 `Backend` 接口已经统一了不同 Coding Agent：

```go
type Backend interface {
    Execute(
        ctx context.Context,
        prompt string,
        opts ExecOptions,
    ) (*Session, error)
}
```

`ExecOptions` 已支持：

- 工作目录；
- 模型；
- System Prompt；
- Thread；
- Max Turns；
- 硬超时；
- 语义停滞超时；
- Idle Watchdog；
- Handshake Timeout；
- Session Resume；
- MCP 配置；
- Thinking Level；
- Provider 自定义参数；
- Agent 特定配置。

它还统一输出：

- text；
- thinking；
- tool-use；
- tool-result；
- status；
- error；
- log；
- Session ID；
- Token Usage；
- 最终状态和错误。

目前工厂层已经覆盖 Claude、Codex、Copilot、OpenCode、OpenClaw、Hermes、Pi、Cursor、Kimi、Kiro、Qoder、Trae、Grok、Qwen 等多种实现。

### 复用结论

这是最高优先级复用模块。

Mission OS 不再自行编写各 Provider Adapter。

------

## 3.1.3 可直接复用的 Daemon

核心目录：

```text
server/internal/daemon/
```

已具备：

- Runtime 自动发现；
- 多 Workspace 注册；
- Task Claim；
- 批量 Claim；
- Agent 并发控制；
- Workspace 准备；
- Repo Cache；
- Git Worktree；
- Runtime Profile；
- Runtime 心跳；
- WebSocket 唤醒；
- HTTP 降级；
- 路径自愈；
- Session 恢复；
- 进程生命周期；
- Task 完成与失败回调；
- Workspace GC。

Multica 的 Daemon Client 已有能力协商机制，并支持通过 HTTP 和 WebSocket 获取任务。

Daemon 内部还为动态 Runtime Profile、运行时重新注册、二进制路径修复、WebSocket 重连和调和建立了清晰状态。

### 复用结论

获得许可后整体保留，不做重写。

Mission OS 只向它提交 Work Item，不进入它的内部执行过程。

------

## 3.1.4 可复用的 Agent Task 生命周期

Multica 的 Agent Task 状态已经覆盖：

```text
queued
dispatched
waiting_local_directory
running
completed
failed
cancelled
```

并支持：

- parent task；
- attempt；
- retry；
- trigger comment；
- comment 合并；
- handoff note；
- task attribution；
- delegation lineage；
- task evidence。

### Mission OS 映射

| Multica 对象     | Mission OS 对象             |
| ---------------- | --------------------------- |
| Agent Task       | Work Item Run               |
| Agent            | Executor                    |
| Squad            | Composite Executor          |
| Runtime Device   | Runtime Endpoint            |
| Runtime Profile  | Executor Capability Profile |
| Task Result      | Result                      |
| Task Failure     | Run Failure                 |
| Task Attribution | Execution Provenance        |
| Handoff Note     | Context/Handoff Instruction |

### 边界

Multica Task 完成只能表示：

> 一次执行已经结束。

不能直接表示：

> Work Item 已验收，或者 Mission 已完成。

------

## 3.1.5 可复用的 Runtime Profile

Multica 已将 Runtime Definition 和 Runtime Instance 分开：

- `RuntimeProfile`：协议类型、命令、固定参数和可见性；
- `RuntimeDevice`：某台机器上实际注册的运行实例。

这个设计可以直接成为 Mission OS 的执行资源注册底座。

Mission OS 只需在此之上补充：

- 能力标签；
- 任务适用范围；
- 风险等级；
- 是否支持暂停和恢复；
- 是否支持人工审批；
- 是否支持结构化结果；
- 是否适合某类 Mission。

------

## 3.1.6 可复用的 Skills 与 MCP

Multica 已经在任务入队和执行阶段支持：

- Runtime MCP Overlay；
- Agent MCP 配置；
- Skill Bundle；
- Runtime 本地 Skill；
- Runtime 特定配置；
- 用户连接能力叠加。

其 TaskService 已为每次 Task 构建 Runtime MCP Overlay，并保持该能力是可选的、失败软降级的接缝。

### 复用原则

Mission OS 不定义第二套 Skill 格式。

建议：

- Runtime Skill 保持使用 Multica 格式；
- Mission 模板只引用 Skill；
- Mission OS 管理“这个步骤需要什么能力”；
- Multica 管理“如何把 Skill 和 MCP 注入 Runtime”。

------

## 3.1.7 可复用的实时状态系统

Multica 前端已经实现 WebSocket 实时同步，并对：

- Issue；
- Agent Task；
- Running；
- Completed；
- Failed；
- Cancelled；
- Chat；
- Inbox；
- Runtime；
- Agent Activity；

进行 React Query 缓存更新和失效控制。

### 复用结论

可以复用 WebSocket 基础设施和前端缓存更新模式。

Mission OS 新增：

```text
mission:created
mission:updated
plan:changed
work_item:state_changed
decision:required
acceptance:updated
evidence:attached
```

不要另建一套实时消息基础设施。

------

# 3.2 Buzz

## 3.2.1 Buzz 的适用价值

Buzz 的主体是一个基于 Nostr 事件的协作平台。

所有消息、Workflow、Canvas、Git 事件和 Agent 行为都成为签名事件，并由 Relay 统一存储、校验、分发、搜索和审计。

完整 Buzz 包含：

- Relay；
- Channel；
- DM；
- 搜索；
- Git 托管；
- Workflow；
- Canvas；
- Media；
- 审计；
- Nostr 身份；
- ACP Harness。

### 结论

不建议把 Buzz 整体作为 Mission OS 底座。

原因是：

- Nostr 事件和密钥身份不是 Mission OS 的必要前提；
- Channel、DM、Git Hosting 和 Media 会显著扩大产品范围；
- Rust + Tauri 会引入第三套主要技术栈；
- 与 Multica 的 Runtime、WebSocket 和 Agent 管理大量重叠。

------

## 3.2.2 重点复用 `buzz-acp`

核心目录：

```text
crates/buzz-acp/
```

`buzz-acp` 已实现：

- ACP Agent 子进程启动；
- JSON-RPC 2.0；
- 协议版本协商；
- Session 创建；
- MCP 配置；
- Prompt；
- Cancel；
- Idle Timeout；
- Hard Timeout；
- Write Timeout；
- Permission Request；
- Agent Error；
- Usage；
- Observer；
- 中途 Steer。

Agent Pool 进一步实现：

- 多 Agent Process Pool；
- Agent Claim 和归还；
- 并发 Prompt；
- Panic Recovery；
- Per-channel Session；
- Session Rotation；
- Cancel；
- Interrupt；
- Steer；
- Switch Model。

Buzz 还具备 Claude Code、Codex、Goose 等 ACP Runtime 的自动发现、安装提示、认证检查、Skill 目录和运行时配置。

### 复用方式

建议将 `buzz-acp` Fork 成独立模块：

```text
mission-acp-adapter/
```

保留：

- ACP Client；
- Session；
- Permission；
- Timeout；
- Cancel；
- Interrupt；
- Steer；
- Model Discovery；
- Usage；
- Process Cleanup。

删除或隔离：

- Nostr Relay；
- Channel；
- Buzz Canvas Context；
- Buzz Persona；
- Buzz Memory；
- Buzz Event Kind；
- Relay-specific Prompt Queue。

### 何时启用 Buzz ACP

以下场景优先使用：

- 需要直接接入 ACP Runtime；
- Multica 尚未覆盖的 ACP Provider；
- 需要运行中 Steer；
- 需要 Model Switch；
- 需要轻量桌面本地 Runtime；
- Multica 商业许可尚未确定。

------

## 3.2.3 可复用的进程管理

Buzz Desktop 已处理：

- Agent Process 标记；
- 不同桌面实例隔离；
- PID 所有权确认；
- 进程组终止；
- SIGTERM 到 SIGKILL 升级；
- Windows Process Tree 清理；
- App 重启后的孤儿进程回收。

### 复用结论

若 Mission OS 需要在桌面端直接启动 ACP Agent，可复用这部分。

若所有 Agent 都通过 Multica Daemon 启动，则不必复制。

------

## 3.2.4 可选择借鉴的事件与审计设计

Buzz 的事件处理管道包括：

- 身份验证；
- 签名校验；
- Membership；
- 幂等写入；
- Pub/Sub；
- Fan-out；
- 搜索索引；
- 审计；
- Workflow Trigger。

这个模型对 Mission OS 的启示是：

> Mission 的目标变化、计划变化、决策和验收也应该形成只追加的事件记录。

但不需要引入完整 Nostr。

Mission OS 可以使用普通数据库事件表：

```text
MissionEvent
- event_id
- mission_id
- event_type
- actor
- payload
- created_at
- previous_hash
- current_hash
```

Buzz 的 Hash-chain 审计模式可以作为后续增强，但不作为 MVP 前置条件。

------

# 3.3 Symphony

## 3.3.1 Symphony 的能力定位

Symphony 是一个长期运行的软件交付自动化服务：

- 读取 Issue Tracker；
- 创建独立 Workspace；
- 启动 Coding Agent；
- 追踪状态；
- 执行重试；
- 识别阻塞；
- 在 Issue 状态变化时停止执行。

其组件包括：

- Workflow Loader；
- Config；
- Tracker Adapter；
- Orchestrator；
- Workspace Manager；
- Agent Runner；
- Status Surface；
- Logging。

------

## 3.3.2 不选择 Symphony 作为主要 Runtime

原因：

1. 当前参考实现是 Elixir/OTP；
2. 执行端主要绑定 Codex App Server；
3. Multica 已提供更广泛的 Provider Backend；
4. Multica 与我们的 Go + TypeScript 方案更一致；
5. 同时维护 Go、TypeScript、Rust、Elixir 会增加长期成本。

因此不建议把 Symphony Elixir Fork 为 Mission OS 主服务。

------

## 3.3.3 直接把 Symphony 当作外部 Executor

对于标准软件开发任务，可以原样部署 Symphony，而不是复制它。

接入关系：

```text
Mission Work Item
    ↓
创建或更新 GitHub / Linear Issue
    ↓
Symphony 自动读取 Issue
    ↓
Codex 执行
    ↓
PR / CI / Review / Human Review
    ↓
Mission OS 收集结果
```

这种模式几乎不需要修改 Symphony。

Mission OS 只实现：

```text
SymphonyExecutorAdapter
- submit()
- observe()
- cancel()
- collect()
```

它适合：

- 单 Issue 编码任务；
- Codex；
- 代码仓库内标准交付；
- PR + CI + Review 的确定性流程。

------

## 3.3.4 可借鉴的 Reconciliation Loop

Symphony 的 Orchestrator 负责：

- Poll；
- Dispatch；
- Claim；
- Retry；
- Running Reconciliation；
- Blocked Reconciliation；
- Stall Detection；
- Terminal Cleanup。

它明确区分：

- Agent Run 成功退出；
- Issue 是否已经完成；
- Issue 是否仍处于 Active 状态。

正常 Turn 完成后，如果 Issue 仍处于 Active 状态，系统会在同一 Workspace 和 Session 上继续运行。

### Mission OS 应复用的思想

Mission Reconciler 同样不以一次 Run 结果决定 Mission 状态：

```text
Run Completed
    ↓
重新读取 Work Item
    ↓
检查结果和完成要求
    ↓
决定完成、补充执行、重试或人工介入
```

------

## 3.3.5 可借鉴的 Workspace 安全

Symphony 强制：

- Agent 只能在 Issue Workspace 内运行；
- Workspace 必须位于配置 Root 下；
- Workspace Key 必须清洗；
- Agent CWD 必须与 Workspace 一致；
- Terminal Issue 清理 Workspace。

Multica 已有更完整的 Workspace 和 Worktree 基础设施，因此建议：

- 行为规则参考 Symphony；
- 实际实现使用 Multica Daemon；
- 增加 Symphony 的路径安全测试作为 Multica Fork 的回归测试。

------

## 3.3.6 可借鉴的 Last-known-good 配置

Symphony 会动态读取 `WORKFLOW.md`，新配置只有在加载、类型解析和校验成功后才替换当前配置；失败时继续使用最后一个有效版本。

Mission OS 应将这一机制用于：

- Mission Template；
- Harness Policy；
- Runtime Policy；
- Plan Generator 配置；
- Acceptance Policy；
- Adapter 配置。

原则：

> 无效新版本不能破坏正在运行的 Mission。

------

## 3.3.7 可借鉴的 Workpad

Symphony 使用一份持续更新的 Workpad 表达：

- Plan；
- Acceptance Criteria；
- Validation；
- Notes；
- Confusions。

Agent 会在执行过程中动态调整计划、补充新事项、更新验收和记录结果。

### Mission OS 的复用方式

不直接复制文本 Workpad 作为数据库。

应建立双层模型：

```text
内部：
结构化 Plan / Work Item / Requirement / Result

用户侧：
自动生成的可读工作说明和阶段进展
```

也就是：

> 保留 Symphony 的易读交互，补充 Mission OS 的结构化控制。

------

# 4. 完整能力复用矩阵

| 能力                   | Multica          | Buzz                | Symphony       | 最终决策                    |
| ---------------------- | ---------------- | ------------------- | -------------- | --------------------------- |
| 多 Provider Agent 接入 | 完整             | ACP 为主            | Codex 为主     | 复用 Multica                |
| Claude Code            | 已支持           | ACP Adapter         | 不覆盖         | Multica 主，Buzz 备         |
| Codex                  | App Server       | ACP                 | App Server     | Multica 主                  |
| ACP Runtime            | 部分 Provider    | 完整                | 不覆盖         | Buzz 补充                   |
| Runtime 自动发现       | 完整             | Goose/Claude/Codex  | 无             | 复用 Multica                |
| Runtime Profile        | 完整             | Runtime Catalog     | 配置文件       | 复用 Multica                |
| Agent Registry         | 完整             | Managed Agent       | 无             | 复用 Multica                |
| 多 Agent / Squad       | 完整             | Agent Pool          | 无             | 复用 Multica                |
| Task Claim             | 完整             | Queue               | Issue Poll     | 复用 Multica                |
| Workspace              | 完整             | Agent Workspace     | 完整           | Multica 实现，Symphony 测试 |
| Repo / Worktree        | 完整             | Git 能力            | Hook           | 复用 Multica                |
| Session Resume         | 完整             | ACP Session         | Codex Session  | 复用 Multica                |
| Cancel                 | 完整             | 完整                | 完整           | 统一映射                    |
| Interrupt / Steer      | Provider 相关    | 较完整              | 有限           | Buzz 补充                   |
| Model Switch           | Provider 相关    | ACP 能力            | 不支持         | Buzz 补充                   |
| Retry                  | 完整             | Queue Recovery      | 完整           | Multica 主，参考 Symphony   |
| Stall Detection        | 完整             | Idle/Hard Timeout   | 完整           | 统一策略                    |
| Heartbeat              | 完整             | Presence/Process    | Poll           | 复用 Multica                |
| Skills                 | 完整             | Persona/Skill       | Repo Skills    | 复用 Multica                |
| MCP                    | 完整             | 完整                | Codex Tools    | 复用 Multica                |
| 实时 WebSocket         | 完整             | Relay               | Dashboard      | 复用 Multica                |
| Agent Activity         | 完整             | Event Log           | Logs           | 复用 Multica                |
| 审计                   | Task Attribution | 签名事件/Hash Chain | Structured Log | Mission OS 自建轻量 Ledger  |
| 阶段与任务 UI          | Issue Board      | Channel             | Dashboard      | 复用 Multica 风格           |
| 动态 Canvas            | 不完整           | Channel Canvas      | 无             | Mission OS 新建             |
| 目标模型               | 无               | 无                  | Issue          | Mission OS 新建             |
| 动态计划版本           | 无               | 无                  | 文本 Workpad   | Mission OS 新建             |
| 变更影响分析           | 无               | 无                  | 无             | Mission OS 新建             |
| 验收闭环               | Task Result      | Event/Approval      | Prompt Workpad | Mission OS 新建             |

------

# 5. 推荐代码架构

## 5.1 获得 Multica 商业许可后的推荐仓库结构

建议以 Multica Monorepo 为基础 Fork：

```text
mission-os/
├── apps/
│   ├── web/                       # 基于 Multica Web Shell
│   ├── desktop/                   # 重新确认授权后复用
│   └── docs/
│
├── packages/
│   ├── core/                      # 复用 Multica Core
│   │   ├── agents/
│   │   ├── runtimes/
│   │   ├── realtime/
│   │   ├── missions/              # 新增
│   │   ├── plans/                 # 新增
│   │   ├── evidence/              # 新增
│   │   └── interventions/         # 新增
│   │
│   ├── ui/                        # 复用 Multica UI
│   └── views/
│       ├── layout/                # 复用
│       ├── agents/                # 复用
│       ├── runtimes/              # 复用
│       ├── skills/                # 复用
│       ├── missions/              # 新增
│       ├── mission-map/           # 新增
│       └── acceptance/            # 新增
│
├── server/
│   ├── pkg/
│   │   ├── agent/                 # 原样复用
│   │   ├── protocol/
│   │   └── missionruntime/        # 新增统一协议
│   │
│   └── internal/
│       ├── daemon/                # 原样复用
│       ├── service/               # 扩展
│       ├── mission/               # 新增
│       ├── plan/                  # 新增
│       ├── evidence/              # 新增
│       ├── intervention/          # 新增
│       ├── reconciler/            # 新增
│       └── runtimebridge/         # 新增
│
└── third_party/
    ├── buzz-acp/                   # Apache 2.0 Fork
    └── symphony-spec/              # 规范和测试参考
```

------

## 5.2 暂未获得 Multica 商业许可时的结构

```text
mission-os/
├── mission-control-server/
├── mission-desktop/
├── runtime-gateway/
│   ├── multica-adapter/
│   ├── buzz-acp-adapter/
│   ├── symphony-adapter/
│   ├── human-adapter/
│   └── cicd-adapter/
└── third_party/
    └── buzz-acp/
```

外部部署：

```text
multica/
├── backend
├── web
├── postgres
└── daemon
```

Mission OS 与 Multica 通过 API 和 WebSocket 通信，不产生源码衍生关系。

------

# 6. Mission Runtime Contract

无论底层使用 Multica、Buzz 或 Symphony，Mission Kernel 只依赖统一契约。

## 6.1 基础接口

```typescript
interface MissionRuntimeAdapter {
  discover(): Promise<RuntimeCapabilities[]>;

  submit(
    request: RuntimeTaskRequest
  ): Promise<RuntimeTaskHandle>;

  observe(
    handle: RuntimeTaskHandle
  ): AsyncIterable<RuntimeEvent>;

  provideInput(
    handle: RuntimeTaskHandle,
    input: RuntimeInput
  ): Promise<void>;

  approve(
    handle: RuntimeTaskHandle,
    decision: RuntimeApproval
  ): Promise<void>;

  cancel(
    handle: RuntimeTaskHandle
  ): Promise<void>;

  collect(
    handle: RuntimeTaskHandle
  ): Promise<RuntimeResult>;
}
```

------

## 6.2 可选能力

```text
pause
resume
interrupt
steer
checkpoint
fork
switchModel
listSubAgents
getUsage
```

通过 Capability Negotiation 判断，不要求所有 Runtime 都支持。

------

## 6.3 统一事件

```text
TASK_QUEUED
TASK_STARTED
PROGRESS_UPDATED
MESSAGE_EMITTED
TOOL_STARTED
TOOL_FINISHED
ARTIFACT_CREATED
INPUT_REQUIRED
APPROVAL_REQUIRED
BLOCKED
TASK_COMPLETED
TASK_FAILED
TASK_CANCELLED
```

------

## 6.4 Multica 映射

| Mission Contract | Multica                             |
| ---------------- | ----------------------------------- |
| discover         | RuntimeDevice + RuntimeProfile      |
| submit           | 创建 Agent Task                     |
| observe          | WebSocket Task Events               |
| provideInput     | Comment / Chat / Task Update        |
| cancel           | Cancel Task                         |
| collect          | AgentTask Result                    |
| getUsage         | Task Usage                          |
| capability       | Runtime Profile + Provider Metadata |

------

## 6.5 Buzz 映射

| Mission Contract | Buzz ACP                     |
| ---------------- | ---------------------------- |
| discover         | Runtime Catalog              |
| submit           | session_new + session_prompt |
| observe          | ACP session/update           |
| provideInput     | steer 或重新 Prompt          |
| approve          | session/request_permission   |
| cancel           | session/cancel               |
| collect          | StopReason + transcript      |
| switchModel      | ACP Runtime Model Control    |

------

## 6.6 Symphony 映射

| Mission Contract | Symphony                     |
| ---------------- | ---------------------------- |
| submit           | 创建/更新 Tracker Issue      |
| observe          | Tracker State + Symphony API |
| provideInput     | Issue Comment / State Change |
| approve          | Human Review → Merging       |
| cancel           | Issue 移出 Active State      |
| collect          | PR、CI、Workpad、Issue 状态  |

------

# 7. 数据所有权

必须避免 Mission OS 和 Runtime 双向复制全部数据。

## 7.1 Mission OS 拥有

- Mission；
- 目标；
- 约束；
- 当前计划；
- Plan Version；
- Plan Change；
- Work Item；
- 依赖关系；
- 完成要求；
- Decision；
- Evidence Reference；
- 验收状态；
- Mission Event。

## 7.2 Multica 拥有

- Agent；
- Squad；
- Runtime；
- Runtime Profile；
- Agent Task；
- Session；
- Provider Event；
- Token Usage；
- Runtime Log；
- Skill；
- MCP Runtime Configuration。

## 7.3 Symphony 拥有

- Issue Execution；
- Workspace；
- Codex Session；
- Retry；
- Workpad；
- Tracker 状态。

## 7.4 Git 和 CI/CD 拥有

- Commit；
- Branch；
- PR；
- Test Result；
- Pipeline；
- Release；
- Deployment。

Mission OS 只保存引用、摘要、验证状态和关联关系，不复制完整日志和代码仓库。

------

# 8. Multica 风格界面复用方案

## 8.1 视觉方向

Multica 设计系统的核心原则是：

- 克制；
- 通过灰度表达层级；
- 颜色只表达状态；
- 一致性优先；
- 使用 Design Token 而非页面硬编码。

其界面采用：

```text
App Shell
  └── Sidebar
       └── Page Canvas
            └── Surface
                 └── Floating Surface
```

浅色主题中，App Shell、Page Canvas 和 Surface 逐级变亮，形成类似 Linear 的轻量层级。

------

## 8.2 首期直接复刻的内容

### 整体框架

```text
┌──────────────┬─────────────────────────────────────┐
│ 左侧导航      │ 顶部上下文 / 操作栏                  │
│              ├─────────────────────────────────────┤
│ 需要你处理    │                                     │
│ 我的目标      │             Page Canvas             │
│ 所有目标      │                                     │
│              │                                     │
│ 执行资源      │                                     │
│ - Agents      │                                     │
│ - Squads      │                                     │
│ - Runtimes    │                                     │
│ - Skills      │                                     │
│              │                                     │
│ 设置          │                                     │
└──────────────┴─────────────────────────────────────┘
```

Multica 当前也是通过 Sidebar Provider、App Sidebar 和 Sidebar Inset 组合应用框架。

------

## 8.3 导航映射

| Multica   | Mission OS        |
| --------- | ----------------- |
| Inbox     | 需要你处理        |
| My Issues | 我的目标          |
| Issues    | 所有目标 / 工作项 |
| Projects  | 目标空间          |
| Agents    | Agents            |
| Squads    | Agent Teams       |
| Runtimes  | Runtimes          |
| Skills    | Skills            |
| Usage     | 执行统计          |
| Settings  | 设置              |

Multica 已经将个人、Workspace 和配置导航分组，可直接沿用这种结构。

------

## 8.4 目标详情布局

```text
顶部：
目标名称 ｜ 当前状态 ｜ 当前阶段 ｜ 负责人 ｜ 操作

二级导航：
概览 ｜ 计划 ｜ 任务地图 ｜ 进展 ｜ 验收 ｜ 活动

主体：
阶段视图 / Canvas / 验收视图

右侧面板：
当前节点详情 / 需要你处理 / 执行者详情
```

------

## 8.5 阶段视图

先复用 Multica Board 的交互模式：

- 按阶段分列；
- 支持拖拽；
- 卡片展示状态和执行者；
- 支持按状态、执行者和属性切换分组；
- 使用右侧详情面板。

Multica Board 已支持按状态、人员、Agent、Squad 和自定义属性分组，并使用 `dnd-kit` 处理拖拽。

Mission OS 初始阶段列建议：

```text
待规划
已确认
执行中
等待处理
待验收
已完成
```

但 Mission 内部仍按实际 Stage 分组，不把状态列和业务阶段混为一体。

------

## 8.6 动态任务地图

Multica 当前没有完整 Mission Graph，因此该能力需要新建。

建议技术方案：

- React Flow 或同类 Canvas；
- 节点视觉沿用 Multica Surface Token；
- 使用 Multica 状态图标、Badge、Avatar、Popover 和右侧 Sheet；
- 图的输入来自结构化 Plan；
- 图只做可视化和轻量交互；
- 不做 Runtime 内部编排。

节点类型只在内部区分：

```text
Stage
Task
Confirmation
Verification
```

用户统一看到：

- 阶段；
- 任务；
- 需要确认；
- 检查。

------

## 8.7 Design Token

在获得许可后，可以直接使用 Multica Token 体系：

- `app-shell`
- `page-canvas`
- `surface`
- `surface-raised`
- `surface-hover`
- `surface-selected`
- `brand`
- `success`
- `warning`
- `destructive`

Multica 已为 Light 和 Dark 模式定义完整 OKLCH Token。

在未获得许可前，应使用自有命名和值重新实现同类层级，不复制源文件。

------

## 8.8 字体和信息密度

建议沿用其设计纪律：

- Inter 为主要字体；
- Geist Mono 用于 ID、时间和运行数据；
- 主要使用 16px、14px 和 12px；
- 字重主要使用 400 和 500；
- 不使用大标题和重度加粗；
- 使用 4px 间距网格。

这与 Mission OS 的工程控制台定位匹配。

------

# 9. 必须新建的核心能力

尽管大量运行时能力可以复用，以下模块没有任何一个现有项目完整提供。

## 9.1 Mission Aggregate

负责：

- 目标；
- 范围；
- 约束；
- 生命周期；
- Mission Owner；
- 当前 Plan；
- 当前验收状态。

------

## 9.2 Dynamic Plan

负责：

- Stage；
- Work Item；
- 依赖；
- 并行；
- 当前版本；
- 历史版本；
- Plan Diff；
- Change Proposal；
- 影响分析；
- 重新确认。

------

## 9.3 Mission Reconciler

负责比较：

```text
Desired Mission State
-
Observed Executor State
=
Next Control Action
```

控制动作包括：

- 启动；
- 等待；
- 重试；
- 替换 Executor；
- 请求输入；
- 建议调整；
- 重新验证；
- 进入验收。

------

## 9.4 Intervention Queue

负责：

- 计划确认；
- 计划变化；
- 方案选择；
- 权限；
- 高风险操作；
- 阻塞；
- 最终验收。

------

## 9.5 Evidence Ledger

负责：

```text
完成要求
  → 所需结果类型
  → 实际结果引用
  → 验证
  → 确认
```

同时处理计划变化后：

- 结果继续有效；
- 结果需要重新验证；
- 结果失效；
- 结果被替换。

------

## 9.6 Mission Map Projection

Graph 不直接成为事实源。

事实源仍是 Plan 和 Work Item。

Canvas 是：

```text
Plan State
    ↓ projection
Mission Map
```

这保证阶段视图和 Graph 不会产生两套状态。

------

# 10. 推荐集成顺序

## 阶段一：许可证与源码基线

完成：

1. 确认 Mission OS 商业形态；
2. 与 Multica 明确商业授权；
3. 固定三个上游仓库的 Commit；
4. 建立第三方许可证清单；
5. 禁止直接使用上游 Logo 和商标；
6. 确定采用 Fork 路线还是独立集成路线。

------

## 阶段二：运行时复用验证

优先跑通：

```text
Mission Work Item
  ↓
Runtime Bridge
  ↓
Multica Agent Task
  ↓
Claude Code / Codex
  ↓
Progress Event
  ↓
Result
```

验收要求：

- Runtime 自动发现；
- Submit；
- Streaming；
- Cancel；
- Failure；
- Timeout；
- Resume；
- Result；
- Token Usage；
- Workspace 隔离。

------

## 阶段三：Mission Kernel

实现：

- Mission；
- Plan；
- Work Item；
- Plan Change；
- Decision；
- Acceptance；
- Evidence；
- Mission Reconciler。

不改 Multica Runtime 内核。

------

## 阶段四：Multica 风格产品界面

顺序：

1. App Shell；
2. Sidebar；
3. 目标列表；
4. 目标概览；
5. 阶段视图；
6. 需要你处理；
7. 验收页；
8. 动态任务地图；
9. Agent、Squad、Runtime、Skill 复用页面。

------

## 阶段五：Buzz ACP 补充

仅在以下条件出现时加入：

- 某 Runtime 无法通过 Multica 接入；
- 需要 ACP Steer；
- 需要模型切换；
- 需要桌面端直接本地运行；
- Multica 授权未解决。

避免同一个 Provider 同时由 Multica 和 Buzz ACP 双重管理。

------

## 阶段六：Symphony 软件交付 Executor

将 Symphony 作为一种高级执行器：

```text
Executor Type:
Software Delivery Agent Service

Capabilities:
Issue → Workspace → Code → PR → CI → Human Review
```

Mission OS 不介入它内部的 Turn 和 Workspace 细节。

------

# 11. Fork 与上游同步策略

## 11.1 不直接在上游模块中堆积业务修改

推荐分支：

```text
upstream/main
vendor/multica
product/main
```

新增代码优先放在：

```text
mission/
runtimebridge/
evidence/
intervention/
```

修改上游代码时：

- 一个 Patch 只解决一个接入点；
- 每个 Patch 保留原因；
- 不直接重写 Daemon；
- 不改变 Agent Backend 的 Provider 行为；
- 不让 Mission Domain 侵入 Provider Adapter。

------

## 11.2 上游版本固定

每次发布固定：

- Multica Commit；
- Buzz Commit；
- Symphony Commit；
- Runtime CLI 最低版本；
- Contract Version。

不直接跟随 `main` 自动升级。

------

## 11.3 Conformance Test

为每个 Adapter 建立统一测试：

```text
discover
submit
progress
artifact
input required
cancel
failure
timeout
resume
collect
```

Runtime 通过测试后才能加入生产支持列表。

------

## 11.4 上游差异控制

每次同步前生成：

- 文件改动清单；
- Adapter 行为变化；
- 数据库 Migration 变化；
- 协议变化；
- UI Token 变化；
- License 变化；
- Breaking Change 风险。

尤其需要持续检查 Multica 许可证，因为其许可证保留未来调整条款。

------

# 12. 风险与控制措施

## 12.1 Multica 授权风险

**风险：** 无法合法作为商业产品组件发布。

**措施：**

- 第一阶段独立部署；
- 不复制品牌前端；
- 尽早签署商业授权；
- 保持 Runtime Bridge，确保未来可替换。

------

## 12.2 与 Multica 过度耦合

**风险：** Mission 变成 Multica Issue 的附属能力。

**措施：**

- Mission 拥有独立数据模型；
- Agent Task 只通过 Runtime Bridge 引用；
- Mission 数据库不使用 Multica Task 状态作为唯一事实；
- Adapter 返回标准事件，不暴露 Multica 内部类型。

------

## 12.3 重复 Runtime 能力

**风险：** Multica 和 Buzz 同时启动相同 Agent。

**措施：**

- 一个 Runtime Instance 只能由一个 Adapter 所有；
- Provider 注册时声明 Owner；
- 默认 Multica 优先；
- Buzz 只接入 Multica 未覆盖能力。

------

## 12.4 上游变化过快

**风险：** Fork 难以持续同步。

**措施：**

- 固定 Commit；
- 采用小 Patch；
- 建立 Contract Test；
- 不修改 Provider Backend；
- 用 Anti-Corruption Layer 隔离。

------

## 12.5 UI 复刻导致品牌或版权问题

**风险：** 直接复制 Multica UI 或 Logo。

**措施：**

- 获得授权前只复刻布局原则和交互风格；
- 自建组件和 Token；
- 使用 Mission OS 自有 Logo、图标和文案；
- 不复制截图、插画和品牌素材；
- Multica Desktop 源码在授权明确前不使用。

------

# 13. 最终复用清单

## P0：优先直接复用

### Multica

- `server/pkg/agent`
- `server/internal/daemon`
- Runtime 注册和 Profile
- Agent Registry
- Squad
- Task Claim
- Workspace 和 Repo Cache
- Session Resume
- Streaming Event
- Retry、Timeout、Watchdog
- Skill Bundle
- MCP Overlay
- Usage
- WebSocket Realtime
- Agent Task Attribution
- UI Shell 和基础组件——以商业授权为前提

### Buzz

- `crates/buzz-acp`
- ACP Session
- Permission Request
- Cancel
- Interrupt
- Steer
- Model Discovery
- Process Cleanup

### Symphony

- 原样部署的软件交付 Executor
- Reconciliation 行为
- Workspace 安全规则
- Workpad 交互
- Last-known-good 配置
- Retry 和 Stall 测试思路

------

## P1：选择性复用

- Buzz 事件审计思想；
- Buzz JSON in / JSON out CLI 设计；其 CLI 已统一 stdout JSON、stderr JSON 和退出码，适合作为 Agent Tool 接口参考。
- Multica Board、Sidebar、Right Sheet；
- Multica Agent Activity；
- Multica Runtime Settings；
- Symphony Tracker Adapter；
- Symphony WORKFLOW 配置模型。

------

## 明确不复用

- Buzz 完整 Nostr Relay；
- Buzz Channel、DM、Media 和 Git Hosting；
- Buzz 的全部协作产品模型；
- Symphony 完整 Elixir 服务作为主内核；
- Symphony Codex 专用 Runtime 作为唯一 Runtime；
- Multica Issue 作为 Mission；
- Multica Project 作为动态计划；
- Multica Autopilot 作为 Mission Reconciler；
- Runtime 内部 Graph 作为 Mission Map；
- 上游品牌资产。

------

# 14. 最终推荐方案

## 推荐主方案

> **获得 Multica 商业许可后，以 Multica 的 Go Backend、Daemon、Agent Backend、Runtime、Skill、WebSocket 和 UI Shell 为基础 Fork；Mission OS 新增独立的 Mission Kernel、动态计划、变更控制、验收和任务地图。Buzz ACP 作为补充 Runtime Adapter，Symphony 作为软件交付专用 Executor 和控制循环参考。**

其结果是：

```text
复用成熟能力：
Agent 接入、执行、Session、Workspace、Runtime、Skill、MCP、实时状态

只新建真正构成护城河的能力：
目标、动态计划、计划变化、跨执行者协调、验收和证据
```

## 授权未解决时的备用方案

> Mission OS 独立开发产品层和 Mission Kernel；Multica 作为独立自托管 Runtime 服务接入；Buzz ACP 提供 Apache 2.0 的本地 Runtime 能力；界面使用自有代码复刻 Multica 的视觉和交互风格。

这个架构不会因为 Multica 授权结果而推翻产品设计。

------

# 15. 本方案的最终原则

1. 不重新实现已被验证的 Agent Provider Adapter；
2. 不重新实现本地 Agent Daemon；
3. 不重新实现 ACP 协议；
4. 不重新实现 Workspace 和进程生命周期；
5. 不把三个开源项目拼成一个不可维护的大 Fork；
6. 每个上游项目只承担它最成熟的职责；
7. Mission OS 核心永远不依赖某个具体 Runtime；
8. Mission、计划和验收数据由 Mission OS 独立拥有；
9. 界面复刻 Multica 风格，但产品信息架构围绕目标、计划、进展和验收；
10. 所有新开发资源集中在真正形成产品护城河的部分。