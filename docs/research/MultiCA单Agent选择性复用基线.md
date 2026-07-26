# MultiCA 单 Agent 选择性复用基线

## 结论

Collie 不 fork MultiCA 全仓，也不复刻 MultiCA Runtime。第一版依赖其公开 `server/pkg/agent` 包，复用 Claude Code 与 Codex CLI 的协议接入、流式 Session 和子进程治理；借鉴其 Runtime Profile 配置分层，由 Collie 实现独立的本地 Runtime Registry。Collie 自己负责 Mission、Task、Issue、工作目录和交付状态。

## 固定基线

| 项目 | 固定值 |
|---|---|
| 上游 | `https://github.com/multica-ai/multica` |
| 提交 | `b0bae3f95ebe131079ae3f34e9cf39a62f69712e` |
| Go | `1.26.1` |
| 许可证与授权 | 见仓库根目录 `THIRD_PARTY_NOTICES.md` |

依赖必须使用该提交对应的 Go pseudo-version，不跟随分支或浮动标签。升级需要单独任务重新运行本证明。

## 源码依赖边界

### 保留并直接复用

- `server/pkg/agent.Backend`：统一提交入口。
- `server/pkg/agent.Session`：消息流与唯一最终结果。
- Claude backend：`stream-json` 协议、恢复会话、取消和进程清理。
- Codex backend：`app-server` JSON-RPC、恢复 thread、取消和进程清理。
- `Message`、`Result`、`TokenUsage`：上游执行期协议对象。

### 在 Collie 适配

- Collie Runtime Registry：保存 `protocol_family`、`command_name`、本机 `path_override`、`fixed_args`、显示名和启用状态。
- Runtime 解析：优先使用有效的本机绝对路径，否则从 `PATH` 解析命令。
- `internal/runtime/localcli.Host`：只允许首版的 `claude`、`codex`。
- Collie `Request`：提示词、工作目录、模型、恢复会话和超时。
- Collie `Event`：把上游消息投影成控制面可观察进展。
- Collie `Report`：把最终结果归一为状态、摘要、错误、会话 ID、耗时和进展数。
- 工作目录生命周期由 Collie 创建；适配层只校验并把绝对路径传给 Backend。

### 明确排除

- `server/internal/daemon` 及其任务领取、重试编排和状态机。
- MultiCA Issue、数据库、服务层、WebSocket、前后端 UI。
- MultiCA 的多 Agent runtime、服务端 runtime registry、数据库表和工作区同步机制。Collie 只借鉴 Runtime Profile 分层，不直接依赖其实现。
- Claude/Codex 之外 provider 的产品支持承诺。它们即使随 Go 包编译，也不暴露在 Collie 适配入口。

## Runtime Registry 契约

`Profile` 是 Runtime 级配置：

| 字段 | 含义 |
|---|---|
| `ID` | Collie 内稳定身份 |
| `DisplayName` | 用户可见名称 |
| `ProtocolFamily` | 首版只接受 `claude` 或 `codex` |
| `CommandName` | 无路径覆盖时从本机 `PATH` 解析的命令 |
| `PathOverride` | 可选的本机绝对路径，优先于命令名 |
| `FixedArgs` | 所有使用该 Runtime 的执行共同继承的参数 |
| `Enabled` | 是否允许选择和启动 |

模型、推理强度、System Prompt 和 `CustomArgs` 是单次执行配置，不属于 Profile。`Registry.Open` 解析 Profile 并创建 Host；Host 把 `FixedArgs` 作为 MultiCA `ExecOptions.ExtraArgs`，把执行级参数作为 `CustomArgs`，保持两层配置不混淆。

Registry 当前是内存模块，不决定 SQLite 表、桌面设置页或 Mission 绑定方式；这些由后续票据在同一接口上实现。

## 从 MultiCA 借鉴的状态管理原则

- 控制面是权威状态的唯一写入者；Runtime 只返回 Observation、消息流和最终结果。
- 状态迁移必须带前置状态条件并原子提交，拒绝晚到结果覆盖新状态。
- 终态上报必须幂等并允许传输层重试。
- 超时、取消、离线、等待资源和状态未知必须显式表达，不从沉默推断完成。
- 重试产生新的 Run；旧 Run 的失败、会话、输出和时间信息保持不可变。
- Session 恢复是执行连续性信息，不是 Task 完成证据。

不复用 MultiCA 的 Issue 状态集合、`agent_task_queue` 数据表、daemon 领取循环、服务端重试策略和产品级状态机。Collie 后续用自己的 Mission、Task、Run 三层状态表达交付语义。

## 信息流

```mermaid
flowchart LR
    A["Collie Task 与角色提示词"] --> B["localcli.Request"]
    B --> C["MultiCA agent.Backend"]
    C --> D["Claude CLI 或 Codex CLI"]
    D --> C
    C --> E["Session.Messages"]
    E --> F["Collie Event / 进展"]
    C --> G["Session.Result"]
    G --> H["Collie Report / 状态判定输入"]
```

适配层不自行判断 Mission 是否验收通过。它只提供可信的执行事实；里程碑验收仍按规划进入人工验收。

## 可执行证明

`internal/runtime/localcli/host_test.go` 使用测试进程自身创建隔离 fake CLI，不调用机器上真实的 `claude` 或 `codex`：

1. Claude：提交提示词、接收流式文本、得到结构化完成报告。
2. Codex：通过 `thread/resume` 恢复既有会话并得到完成报告。
3. 取消：取消 context 后 Backend 终止测试子进程并返回取消类状态。
4. Workspace：不存在的工作目录在启动 CLI 前被拒绝。
5. Registry：验证 Runtime 选择、命令解析、本机路径覆盖，以及 `FixedArgs` 与执行级 `CustomArgs` 分层。

运行：

```powershell
.\.tools\go\bin\go.exe test ./internal/runtime/localcli
```

## 后续接入约束

- Task 提示词封装、角色模板和报告判定协议由后续任务实现，不下沉到上游 Backend。
- Runtime 级 `fixed_args` 与 Agent/角色级模型、提示词和 `custom_args` 必须分开；同一协议允许注册多个 Runtime Profile。
- 默认测试只能使用测试创建的 fake executable；真实 Agent smoke test 必须显式开启。
- 不允许从 MultiCA `internal` 包复制产品状态机来“补齐”本适配层。
- 上游提交或许可证变化时，本基线失效，必须重新审计依赖、协议和测试。
