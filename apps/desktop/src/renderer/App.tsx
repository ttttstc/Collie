import {
  Activity,
  ArrowLeft,
  Blocks,
  CheckCircle2,
  ChevronRight,
  CircleDot,
  FolderKanban,
  Inbox,
  Languages,
  ListTree,
  Pencil,
  Settings,
  Target
} from 'lucide-react'
import { useState, type FormEvent } from 'react'

import type {
  Bootstrap,
  AcceptanceState,
  ChangeProposal,
  ChangeState,
  CompletionReport,
  DemoScenario,
  EvidenceInput,
  GateDecisionInput,
  GitHubEvidenceInput,
  ExecutionResource,
  ExecutionState,
  ExecutionWorkpad,
  Language,
  MissionDraft,
  MissionDraftInput,
  PlanDraft,
  PlanProposal,
  PlanRole,
  PlanState,
  PlanVersion,
  RunRecoveryInput,
  RuntimeProfile,
  RunRecord,
  SettingsSnapshot,
  TaskRunInput
} from '../shared/contracts'
import './styles.css'

export type {
  AcceptanceState,
  Bootstrap,
  ChangeProposal,
  ChangeState,
  EvidenceInput,
  GateDecisionInput,
  GitHubEvidenceInput,
  ExecutionWorkpad,
  Language,
  MissionDraft,
  MissionDraftInput,
  PlanDraft,
  PlanProposal,
  PlanState,
  PlanVersion,
  RunRecoveryInput,
  RuntimeProfile,
  RunRecord,
  SettingsSnapshot,
  TaskRunInput
} from '../shared/contracts'

interface AppProps {
  initialBootstrap: Bootstrap
  onMissionCreate: (input: MissionDraftInput) => Promise<MissionDraft>
  onMissionUpdate: (id: string, input: MissionDraftInput) => Promise<MissionDraft>
  onPlanGenerate: (missionID: string, runtimeID: string) => Promise<PlanDraft>
  onPlanUpdate: (missionID: string, proposal: PlanProposal) => Promise<PlanDraft>
  onPlanConfirm: (missionID: string) => Promise<PlanVersion>
  onTaskRunStart: (taskID: string, input: TaskRunInput) => Promise<RunRecord>
  onExecutionStateGet: (missionID: string) => Promise<ExecutionState>
  onAcceptanceStateGet?: (missionID: string) => Promise<AcceptanceState>
  onEvidenceAdd?: (missionID: string, input: EvidenceInput) => Promise<unknown>
  onGitHubEvidenceImport?: (
    missionID: string,
    input: GitHubEvidenceInput
  ) => Promise<unknown>
  onGateDecide?: (gateID: string, input: GateDecisionInput) => Promise<unknown>
  onChangeProposalGenerate?: (
    missionID: string,
    reason: string,
    runtimeID: string
  ) => Promise<ChangeProposal>
  onChangeStateGet?: (missionID: string) => Promise<ChangeState>
  onChangeProposalDecide?: (
    proposalID: string,
    decision: 'approved' | 'rejected',
    actor: string
  ) => Promise<PlanVersion | { status: 'rejected' }>
  onExecutionWorkpadUpdate?: (
    taskID: string,
    workpad: Pick<
      ExecutionWorkpad,
      'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
    >
  ) => Promise<ExecutionWorkpad>
  onExecutionResourcesGet?: () => Promise<ExecutionResource[]>
  onRunCancel: (runID: string) => Promise<void>
  onRunRecover: (runID: string, input: RunRecoveryInput) => Promise<RunRecord>
  onRunSupplement?: (runID: string, content: string) => Promise<void>
  onSettingsChange: (settings: SettingsSnapshot) => void | Promise<void>
  onDemoLoad?: () => Promise<Bootstrap>
  onDemoRun?: (missionID: string) => Promise<Bootstrap>
  onDemoReset?: () => Promise<Bootstrap>
}

const messages = {
  'zh-CN': {
    navLabel: '主导航',
    productTagline: '目标交付控制面',
    location: '目标管理',
    overview: '概览',
    live: '实时',
    heading: '目标交付控制台',
    description: '保护目标、计划与验收承诺，持续推进真实交付。',
    switchLanguage: '切换为英文界面',
    connected: '内核已连接',
    restored: (count: number) => `已恢复 ${count} 次启动`,
    stopKernelOnExit: '退出桌面端时停止内核',
    nav: ['需要你处理', '我的目标', '所有目标', '执行资源', '设置与集成'],
    section: '今日交付状态',
    attention: '需要处理',
    active: '执行中目标',
    gates: '待验收节点',
    emptyTitle: '从第一个目标开始',
    emptyDescription: '创建目标后，Collie 会协助形成计划、安排执行并按证据推进验收。',
    create: '创建目标',
    recent: '最近活动',
    noActivity: '还没有目标活动。',
    draftStatus: '草稿',
    objective: '目标结果',
    scope: '范围',
    constraints: '约束',
    completionRequirements: '完成要求',
    title: '目标名称',
    createHeading: '创建目标草稿',
    editHeading: '编辑目标草稿',
    save: '保存草稿',
    cancel: '取消',
    edit: '编辑草稿',
    back: '返回目标列表',
    constraintsHint: '每行一条约束',
    requirementsHint: '每行一条完成要求',
    saveFailed: '保存失败，请检查本地内核状态。',
    missionCount: (count: number) => `${count} 个目标草稿`,
    advisorRuntime: '参谋运行时',
    useDefaultAdvisor: '默认参谋',
    generatePlan: '生成初始计划',
    generatingPlan: '参谋正在生成计划…',
    plan: '初始计划',
    acceptancePlan: '验收方案',
    role: '角色',
    dependencies: '依赖任务',
    verificationMethod: '验证方法',
    requiredEvidence: '所需证据',
    approver: '验收人',
    finalGate: '最终验收点',
    savePlan: '保存计划草案',
    confirmPlan: '确认并发布版本 1',
    publishedPlan: (version: number) => `已发布计划版本 ${version}`,
    planFailed: '计划操作失败，请检查参谋运行时或计划内容。',
    settingsHeading: '设置与集成',
    defaultAdvisor: '默认参谋运行时',
    runtimeAvailable: '可用',
    runtimeUnavailable: '不可用',
    plannedStatus: '已规划',
    stageTitle: '阶段名称',
    stageObjective: '阶段目标',
    taskTitle: '任务名称',
    taskObjective: '任务目标',
    taskExecution: '任务执行',
    executionRuntime: '执行资源',
    directCLI: '单智能体命令行',
    multiCAAgent: 'MultiCA 智能体',
    multiCASquad: 'MultiCA 小队',
    executeTask: '开始执行',
    executingTask: '正在执行…',
    executionFailed: '任务启动失败，请检查执行运行时。',
    progress: '执行进展',
    currentActivity: '当前活动',
    executionReport: '执行报告',
    workpad: '执行工作台',
    workpadSteps: '执行步骤',
    workpadVerification: '验证进度',
    workpadNotes: '说明',
    workpadConfusions: '困惑与未知项',
    workpadHandoff: '交接摘要',
    workpadHint: '每行一项',
    saveWorkpad: '保存工作台',
    workpadSaved: '工作台已保存',
    workpadFailed: '工作台保存失败。',
    handoffSource: '最近交接来源',
    bindingHistory: '执行绑定历史',
    retryWithResource: '切换执行资源并重试',
    interventionHeading: '需要你处理',
    noInterventions: '当前没有待处理事项。',
    userInput: '补充输入',
    userInputHint: '补充执行所需信息',
    sendInput: '发送补充输入',
    resumeSession: '恢复原会话',
    startNewRun: '启动新运行',
    cancelRun: '取消执行',
    interventionFailed: '干预操作失败，请重试。',
    multiCAConnection: 'MultiCA 连接',
    multiCABaseURL: '服务地址',
    multiCAWorkspace: '工作区标识',
    multiCATokenEnv: '令牌环境变量',
    multiCADemo: '启用演示连接',
    multiCADemoHint: '演示连接会生成清晰标记、可重置的本地数据。',
    acceptanceHeading: '证据与里程碑验收',
    evidenceSatisfied: '证据充分',
    evidenceGap: '证据缺口',
    addTestEvidence: '注入演示测试证据',
    githubPR: 'GitHub PR 地址',
    importEvidence: '导入 PR、审查与流水线证据',
    gatePending: '等待任务与证据',
    gateAwaiting: '等待人工审批',
    gatePassed: '已通过',
    gateRejected: '已拒绝',
    approve: '批准',
    conditionalApprove: '有条件批准',
    reject: '拒绝',
    approvalNote: '审批说明',
    demoApproval: '演示审批（明确标记为模拟）',
    acceptanceFailed: '验收操作失败，请检查证据或门禁状态。',
    currentStage: '当前阶段',
    activeTasks: '执行中任务',
    blockedTasks: '阻塞任务',
    pendingActions: '待处理节点',
    acceptanceProgress: '验收进度',
    stageView: '阶段视图',
    taskMap: '任务地图',
    showAll: '全部节点',
    focusAttention: '聚焦阻塞',
    focusGates: '聚焦待确认',
    verificationNode: '验证节点',
    noMatchingNodes: '当前没有符合条件的节点。',
    evidenceStatuses: {
      verified: '已验证',
      pending: '待验证',
      failed: '验证失败',
      invalid: '无效'
    },
    changeHeading: '计划变更',
    deviationReason: '执行偏差',
    deviationHint: '说明为什么当前计划需要调整',
    generateChange: '生成变更提案',
    generatingChange: '参谋正在分析偏差…',
    changeLevel: '变更级别',
    requirementImpact: '验收影响',
    suggestedAction: '建议动作',
    affectedTasks: '受影响任务',
    evidenceReassessment: '证据重判',
    unchanged: '保持不变',
    cancelTask: '取消',
    replaceTask: '替代',
    addTask: '新增',
    keepValid: '继续有效',
    reverify: '待复验',
    invalidate: '失效',
    approveChange: '确认并发布新版本',
    rejectChange: '拒绝提案',
    changeConfirmation: '计划或验收方案只会在你确认后生效。',
    changeFailed: '计划变更操作失败，请检查参谋输出或当前版本。',
    changeStatuses: {
      proposed: '待确认',
      approved: '已批准',
      rejected: '已拒绝'
    },
    demoHeading: 'MVP 全链路演示',
    demoDescription: '显式注入可重置 Mock 数据，与正式数据完全隔离。',
    loadDemo: '加载演示数据',
    runDemo: '自动跑通剩余流程',
    resetDemo: '一键重置演示',
    demoSource: '数据来源',
    demoLoaded: '已停在计划变更确认前',
    demoCompleted: '演示流程已完成',
    completionReport: '完成报告',
    objectiveResult: '目标结果',
    planChanges: '计划变化',
    executors: '执行者',
    evidenceLabel: '证据',
    remainingItems: '遗留事项',
    noRemainingItems: '无',
    mockApprovalMode: '模拟批准',
    humanApprovalMode: '真人批准',
    completedStatus: '已完成',
    injectionLabels: {
      runtime_profile: '运行时配置',
      cli_availability: '命令行可用性',
      multica_connection: 'MultiCA 连接',
      mission_input: '目标输入',
      evidence: '证据',
      user_input: '人工输入',
      approval: '审批结果'
    },
    runOutcomes: {
      succeeded: '成功',
      failed: '失败',
      blocked: '阻塞',
      cancelled: '已取消'
    },
    interventionKinds: {
      input_required: '执行需要输入',
      run_blocked: '执行被阻塞',
      run_failed: '执行失败',
      run_stalled: '执行停滞',
      run_incomplete: '执行未完整完成',
      report_missing: '缺少结构化报告',
      status_unknown: '执行状态未知'
    },
    taskStatuses: {
      ready: '可执行',
      waiting_dependency: '等待依赖',
      running: '执行中',
      verifying: '待验证',
      evidence_insufficient: '证据不足',
      failed: '执行失败',
      cancelled: '已取消',
      unknown: '状态未知',
      blocked: '已阻塞',
      waiting_input: '等待输入',
      needs_attention: '需要处理',
      passed: '已通过'
    },
    roles: {
      research: '调研',
      design: '方案',
      implementation: '实现',
      verification: '验证',
      review: '审查'
    }
  },
  en: {
    navLabel: 'Primary navigation',
    productTagline: 'Delivery control plane',
    location: 'Mission',
    overview: 'Overview',
    live: 'Live',
    heading: 'Mission Control',
    description: 'Protect goals, plans, and acceptance commitments while delivery moves forward.',
    switchLanguage: 'Switch to Chinese',
    connected: 'Kernel connected',
    restored: (count: number) => `Recovered across ${count} launches`,
    stopKernelOnExit: 'Stop Kernel when desktop exits',
    nav: ['Needs attention', 'My missions', 'All missions', 'Execution resources', 'Settings & integrations'],
    section: 'Delivery status today',
    attention: 'Needs attention',
    active: 'Active missions',
    gates: 'Acceptance gates',
    emptyTitle: 'Start with your first Mission',
    emptyDescription: 'Collie helps shape the plan, coordinate execution, and advance acceptance with evidence.',
    create: 'Create Mission',
    recent: 'Recent activity',
    noActivity: 'No Mission activity yet.',
    draftStatus: 'Draft',
    objective: 'Objective',
    scope: 'Scope',
    constraints: 'Constraints',
    completionRequirements: 'Completion requirements',
    title: 'Mission title',
    createHeading: 'Create Mission draft',
    editHeading: 'Edit Mission draft',
    save: 'Save draft',
    cancel: 'Cancel',
    edit: 'Edit draft',
    back: 'Back to missions',
    constraintsHint: 'One constraint per line',
    requirementsHint: 'One completion requirement per line',
    saveFailed: 'Save failed. Check the local Kernel.',
    missionCount: (count: number) => `${count} Mission drafts`,
    advisorRuntime: 'Advisor runtime',
    useDefaultAdvisor: 'Default advisor',
    generatePlan: 'Generate initial plan',
    generatingPlan: 'Advisor is generating the plan…',
    plan: 'Initial plan',
    acceptancePlan: 'Acceptance plan',
    role: 'Role',
    dependencies: 'Task dependencies',
    verificationMethod: 'Verification method',
    requiredEvidence: 'Required evidence',
    approver: 'Approver',
    finalGate: 'Final gate',
    savePlan: 'Save plan draft',
    confirmPlan: 'Confirm and publish Version 1',
    publishedPlan: (version: number) => `Published Plan Version ${version}`,
    planFailed: 'Plan operation failed. Check the Advisor runtime or plan content.',
    settingsHeading: 'Settings & integrations',
    defaultAdvisor: 'Default Advisor runtime',
    runtimeAvailable: 'Available',
    runtimeUnavailable: 'Unavailable',
    plannedStatus: 'Planned',
    stageTitle: 'Stage name',
    stageObjective: 'Stage objective',
    taskTitle: 'Task name',
    taskObjective: 'Task objective',
    taskExecution: 'Task execution',
    executionRuntime: 'Execution resource',
    directCLI: 'Single-agent CLI',
    multiCAAgent: 'MultiCA Agent',
    multiCASquad: 'MultiCA Squad',
    executeTask: 'Start execution',
    executingTask: 'Executing…',
    executionFailed: 'Could not start the Task. Check the execution runtime.',
    progress: 'Progress',
    currentActivity: 'Current activity',
    executionReport: 'Execution report',
    workpad: 'Execution Workpad',
    workpadSteps: 'Execution steps',
    workpadVerification: 'Verification progress',
    workpadNotes: 'Notes',
    workpadConfusions: 'Confusions and unknowns',
    workpadHandoff: 'Handoff summary',
    workpadHint: 'One item per line',
    saveWorkpad: 'Save Workpad',
    workpadSaved: 'Workpad saved',
    workpadFailed: 'Could not save the Workpad.',
    handoffSource: 'Latest handoff source',
    bindingHistory: 'Execution binding history',
    retryWithResource: 'Switch resource and retry',
    interventionHeading: 'Needs attention',
    noInterventions: 'No pending interventions.',
    userInput: 'Additional input',
    userInputHint: 'Add information required by the executor',
    sendInput: 'Send additional input',
    resumeSession: 'Resume session',
    startNewRun: 'Start new run',
    cancelRun: 'Cancel execution',
    interventionFailed: 'Intervention failed. Try again.',
    multiCAConnection: 'MultiCA connection',
    multiCABaseURL: 'Service URL',
    multiCAWorkspace: 'Workspace slug',
    multiCATokenEnv: 'Token environment variable',
    multiCADemo: 'Enable demo connector',
    multiCADemoHint: 'The demo connector creates clearly marked, resettable local data.',
    acceptanceHeading: 'Evidence and milestone acceptance',
    evidenceSatisfied: 'Evidence satisfied',
    evidenceGap: 'Evidence gap',
    addTestEvidence: 'Inject demo test evidence',
    githubPR: 'GitHub PR URL',
    importEvidence: 'Import PR, review, and pipeline evidence',
    gatePending: 'Waiting for tasks and evidence',
    gateAwaiting: 'Awaiting human approval',
    gatePassed: 'Passed',
    gateRejected: 'Rejected',
    approve: 'Approve',
    conditionalApprove: 'Conditional approval',
    reject: 'Reject',
    approvalNote: 'Decision note',
    demoApproval: 'Demo approval (explicitly marked as mock)',
    acceptanceFailed: 'Acceptance action failed. Check evidence or gate state.',
    currentStage: 'Current stage',
    activeTasks: 'Running tasks',
    blockedTasks: 'Blocked tasks',
    pendingActions: 'Pending nodes',
    acceptanceProgress: 'Acceptance progress',
    stageView: 'Stage view',
    taskMap: 'Task map',
    showAll: 'All nodes',
    focusAttention: 'Focus blockers',
    focusGates: 'Focus confirmations',
    verificationNode: 'Verification node',
    noMatchingNodes: 'No matching nodes.',
    evidenceStatuses: {
      verified: 'Verified',
      pending: 'Pending',
      failed: 'Failed',
      invalid: 'Invalid'
    },
    changeHeading: 'Plan changes',
    deviationReason: 'Execution deviation',
    deviationHint: 'Explain why the current plan needs adjustment',
    generateChange: 'Generate change proposal',
    generatingChange: 'Advisor is analysing the deviation…',
    changeLevel: 'Change level',
    requirementImpact: 'Acceptance impact',
    suggestedAction: 'Suggested action',
    affectedTasks: 'Affected tasks',
    evidenceReassessment: 'Evidence reassessment',
    unchanged: 'Unchanged',
    cancelTask: 'Cancel',
    replaceTask: 'Replace',
    addTask: 'Add',
    keepValid: 'Remain valid',
    reverify: 'Reverify',
    invalidate: 'Invalid',
    approveChange: 'Confirm and publish new version',
    rejectChange: 'Reject proposal',
    changeConfirmation: 'Plan or acceptance changes apply only after your confirmation.',
    changeFailed: 'Plan change failed. Check Advisor output or the current version.',
    changeStatuses: {
      proposed: 'Pending confirmation',
      approved: 'Approved',
      rejected: 'Rejected'
    },
    demoHeading: 'MVP end-to-end demo',
    demoDescription: 'Explicit, resettable mock data isolated from formal data.',
    loadDemo: 'Load demo data',
    runDemo: 'Run remaining flow',
    resetDemo: 'Reset demo',
    demoSource: 'Data source',
    demoLoaded: 'Paused before plan-change confirmation',
    demoCompleted: 'Demo flow completed',
    completionReport: 'Completion report',
    objectiveResult: 'Objective result',
    planChanges: 'Plan changes',
    executors: 'Executors',
    evidenceLabel: 'Evidence',
    remainingItems: 'Remaining items',
    noRemainingItems: 'None',
    mockApprovalMode: 'Mock approval',
    humanApprovalMode: 'Human approval',
    completedStatus: 'Completed',
    injectionLabels: {
      runtime_profile: 'Runtime profile',
      cli_availability: 'CLI availability',
      multica_connection: 'MultiCA connection',
      mission_input: 'Mission input',
      evidence: 'Evidence',
      user_input: 'Human input',
      approval: 'Approval result'
    },
    runOutcomes: {
      succeeded: 'Succeeded',
      failed: 'Failed',
      blocked: 'Blocked',
      cancelled: 'Cancelled'
    },
    interventionKinds: {
      input_required: 'Input required',
      run_blocked: 'Execution blocked',
      run_failed: 'Execution failed',
      run_stalled: 'Execution stalled',
      run_incomplete: 'Execution incomplete',
      report_missing: 'Structured report missing',
      status_unknown: 'Execution status unknown'
    },
    taskStatuses: {
      ready: 'Ready',
      waiting_dependency: 'Waiting for dependency',
      running: 'Running',
      verifying: 'Awaiting verification',
      evidence_insufficient: 'Evidence insufficient',
      failed: 'Execution failed',
      cancelled: 'Cancelled',
      unknown: 'Status unknown',
      blocked: 'Blocked',
      waiting_input: 'Waiting for input',
      needs_attention: 'Needs attention',
      passed: 'Passed'
    },
    roles: {
      research: 'Research',
      design: 'Design',
      implementation: 'Implementation',
      verification: 'Verification',
      review: 'Review'
    }
  }
} as const

const navIcons = [Inbox, Target, ListTree, Blocks, Settings]
type View = 'missions' | 'form' | 'detail' | 'interventions' | 'settings'
type Copy = (typeof messages)[Language]

export function App({
  initialBootstrap,
  onMissionCreate,
  onMissionUpdate,
  onAcceptanceStateGet,
  onEvidenceAdd,
  onGitHubEvidenceImport,
  onGateDecide,
  onChangeProposalGenerate,
  onChangeStateGet,
  onChangeProposalDecide,
  onExecutionStateGet,
  onExecutionWorkpadUpdate,
  onExecutionResourcesGet,
  onPlanConfirm,
  onPlanGenerate,
  onPlanUpdate,
  onRunCancel,
  onRunRecover,
  onRunSupplement,
  onTaskRunStart,
  onSettingsChange,
  onDemoLoad,
  onDemoRun,
  onDemoReset
}: AppProps): React.JSX.Element {
  const [settings, setSettings] = useState(initialBootstrap.settings)
  const [missions, setMissions] = useState(initialBootstrap.missions)
  const [planStates, setPlanStates] = useState(initialBootstrap.plan_states)
  const [executionStates, setExecutionStates] = useState(
    initialBootstrap.execution_states
  )
  const [acceptanceStates, setAcceptanceStates] = useState(
    initialBootstrap.acceptance_states ?? {}
  )
  const [changeStates, setChangeStates] = useState(
    initialBootstrap.change_states ?? {}
  )
  const [executionResources, setExecutionResources] = useState(
    initialBootstrap.execution_resources ?? []
  )
  const [completionReports, setCompletionReports] = useState(
    initialBootstrap.completion_reports ?? {}
  )
  const [demoScenarios, setDemoScenarios] = useState(
    initialBootstrap.demo_scenarios ?? []
  )
  const [selectedMission, setSelectedMission] = useState<MissionDraft | null>(null)
  const [view, setView] = useState<View>('missions')
  const copy = messages[settings.language]
  const openInterventionCount = Object.values(executionStates).reduce(
    (count, state) =>
      count + state.interventions.filter((item) => item.status === 'open').length,
    0
  )
  const activeMissionCount = Object.values(executionStates).filter((state) =>
    state.tasks.some((task) => ['running', 'submitted', 'waiting_input'].includes(task.status))
  ).length
  const awaitingGateCount = Object.values(acceptanceStates).reduce(
    (count, state) =>
      count + state.gates.filter((gate) => gate.status === 'awaiting_approval').length,
    0
  )

  const saveSettings = (next: SettingsSnapshot): void => {
    setSettings(next)
    void Promise.resolve(onSettingsChange(next)).then(async () => {
      if (onExecutionResourcesGet) {
        setExecutionResources(await onExecutionResourcesGet())
      }
    })
  }

  const applyBootstrap = (bootstrap: Bootstrap): void => {
    setSettings(bootstrap.settings)
    setMissions(bootstrap.missions)
    setPlanStates(bootstrap.plan_states)
    setExecutionStates(bootstrap.execution_states)
    setAcceptanceStates(bootstrap.acceptance_states ?? {})
    setChangeStates(bootstrap.change_states ?? {})
    setCompletionReports(bootstrap.completion_reports ?? {})
    setDemoScenarios(bootstrap.demo_scenarios ?? [])
    setExecutionResources(bootstrap.execution_resources ?? [])
    const selectedID = selectedMission?.id
    setSelectedMission(
      selectedID
        ? bootstrap.missions.find((mission) => mission.id === selectedID) ?? null
        : null
    )
  }

  const switchLanguage = (): void => {
    saveSettings({
      ...settings,
      language: settings.language === 'zh-CN' ? 'en' : 'zh-CN'
    })
  }

  const openMission = (mission: MissionDraft): void => {
    setSelectedMission(mission)
    setView('detail')
  }

  const saveMission = async (input: MissionDraftInput): Promise<void> => {
    const saved =
      selectedMission && view === 'form'
        ? await onMissionUpdate(selectedMission.id, input)
        : await onMissionCreate(input)
    setMissions((current) => {
      const exists = current.some((mission) => mission.id === saved.id)
      return exists
        ? current.map((mission) => (mission.id === saved.id ? saved : mission))
        : [saved, ...current]
    })
    setSelectedMission(saved)
    setPlanStates((current) => ({
      ...current,
      [saved.id]: current[saved.id] ?? { draft: null, current_version: null }
    }))
    setView('detail')
  }

  const generatePlan = async (
    missionID: string,
    runtimeID: string
  ): Promise<PlanDraft> => {
    const draft = await onPlanGenerate(missionID, runtimeID)
    setPlanStates((current) => ({
      ...current,
      [missionID]: {
        draft,
        current_version: current[missionID]?.current_version ?? null
      }
    }))
    setMissions((current) =>
      current.map((mission) =>
        mission.id === missionID
          ? { ...mission, advisor_runtime_id: runtimeID }
          : mission
      )
    )
    setSelectedMission((current) =>
      current?.id === missionID
        ? { ...current, advisor_runtime_id: runtimeID }
        : current
    )
    return draft
  }

  const updatePlan = async (
    missionID: string,
    proposal: PlanProposal
  ): Promise<PlanDraft> => {
    const draft = await onPlanUpdate(missionID, proposal)
    setPlanStates((current) => ({
      ...current,
      [missionID]: {
        draft,
        current_version: current[missionID]?.current_version ?? null
      }
    }))
    return draft
  }

  const confirmPlan = async (missionID: string): Promise<PlanVersion> => {
    const version = await onPlanConfirm(missionID)
    const executionState = await onExecutionStateGet(missionID)
    const acceptanceState = onAcceptanceStateGet
      ? await onAcceptanceStateGet(missionID)
      : undefined
    setPlanStates((current) => ({
      ...current,
      [missionID]: {
        draft: current[missionID]?.draft ?? null,
        current_version: version
      }
    }))
    setMissions((current) =>
      current.map((mission) =>
        mission.id === missionID ? { ...mission, status: 'planned' } : mission
      )
    )
    setSelectedMission((current) =>
      current?.id === missionID ? { ...current, status: 'planned' } : current
    )
    setExecutionStates((current) => ({ ...current, [missionID]: executionState }))
    if (acceptanceState) {
      setAcceptanceStates((current) => ({ ...current, [missionID]: acceptanceState }))
    }
    return version
  }

  const startTaskRun = async (
    missionID: string,
    taskID: string,
    input: TaskRunInput
  ): Promise<void> => {
    await onTaskRunStart(taskID, input)
    await waitForRun(missionID, taskID)
  }

  const waitForRun = async (missionID: string, taskID: string): Promise<void> => {
    for (let attempt = 0; attempt < 7_200; attempt += 1) {
      const executionState = await onExecutionStateGet(missionID)
      setExecutionStates((current) => ({ ...current, [missionID]: executionState }))
      const run = [...executionState.runs]
        .reverse()
        .find((item) => item.task_id === taskID)
      if (
        run &&
        ['succeeded', 'failed', 'cancelled', 'blocked', 'unknown', 'waiting_input']
          .includes(run.status)
      ) {
        if (onAcceptanceStateGet) {
          const acceptanceState = await onAcceptanceStateGet(missionID)
          setAcceptanceStates((current) => ({
            ...current,
            [missionID]: acceptanceState
          }))
        }
        return
      }
      await new Promise((resolve) => setTimeout(resolve, 1_000))
    }
  }

  const recoverRun = async (
    missionID: string,
    taskID: string,
    runID: string,
    input: RunRecoveryInput
  ): Promise<void> => {
    await onRunRecover(runID, input)
    await waitForRun(missionID, taskID)
  }

  const cancelRun = async (missionID: string, runID: string): Promise<void> => {
    await onRunCancel(runID)
    const state = await onExecutionStateGet(missionID)
    setExecutionStates((current) => ({ ...current, [missionID]: state }))
  }

  const updateWorkpad = async (
    missionID: string,
    taskID: string,
    workpad: Pick<
      ExecutionWorkpad,
      'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
    >
  ): Promise<ExecutionWorkpad> => {
    if (!onExecutionWorkpadUpdate) {
      throw new Error('Workpad bridge unavailable')
    }
    const updated = await onExecutionWorkpadUpdate(taskID, workpad)
    setExecutionStates((current) => {
      const state = current[missionID]
      if (!state) return current
      const workpads = state.workpads ?? []
      return {
        ...current,
        [missionID]: {
          ...state,
          workpads: workpads.some((item) => item.task_id === taskID)
            ? workpads.map((item) => item.task_id === taskID ? updated : item)
            : [...workpads, updated]
        }
      }
    })
    return updated
  }

  const refreshAcceptance = async (missionID: string): Promise<void> => {
    if (!onAcceptanceStateGet) return
    const [acceptanceState, executionState] = await Promise.all([
      onAcceptanceStateGet(missionID),
      onExecutionStateGet(missionID)
    ])
    setAcceptanceStates((current) => ({ ...current, [missionID]: acceptanceState }))
    setExecutionStates((current) => ({ ...current, [missionID]: executionState }))
  }

  const addEvidence = async (
    missionID: string,
    input: EvidenceInput
  ): Promise<void> => {
    if (!onEvidenceAdd) throw new Error('Evidence bridge unavailable')
    await onEvidenceAdd(missionID, input)
    await refreshAcceptance(missionID)
  }

  const importGitHubEvidence = async (
    missionID: string,
    input: GitHubEvidenceInput
  ): Promise<void> => {
    if (!onGitHubEvidenceImport) throw new Error('GitHub evidence bridge unavailable')
    await onGitHubEvidenceImport(missionID, input)
    await refreshAcceptance(missionID)
  }

  const decideGate = async (
    missionID: string,
    gateID: string,
    input: GateDecisionInput
  ): Promise<void> => {
    if (!onGateDecide) throw new Error('Gate bridge unavailable')
    await onGateDecide(gateID, input)
    await refreshAcceptance(missionID)
  }

  const generateChangeProposal = async (
    missionID: string,
    reason: string,
    runtimeID: string
  ): Promise<void> => {
    if (!onChangeProposalGenerate) {
      throw new Error('Change proposal bridge unavailable')
    }
    await onChangeProposalGenerate(missionID, reason, runtimeID)
    if (onChangeStateGet) {
      const state = await onChangeStateGet(missionID)
      setChangeStates((current) => ({ ...current, [missionID]: state }))
    }
  }

  const decideChangeProposal = async (
    missionID: string,
    proposalID: string,
    decision: 'approved' | 'rejected'
  ): Promise<void> => {
    if (!onChangeProposalDecide) {
      throw new Error('Change proposal bridge unavailable')
    }
    const result = await onChangeProposalDecide(
      proposalID, decision, '目标负责人'
    )
    if ('version' in result) {
      setPlanStates((current) => ({
        ...current,
        [missionID]: {
          draft: current[missionID]?.draft ?? null,
          current_version: result
        }
      }))
    }
    const [executionState, acceptanceState, changeState] = await Promise.all([
      onExecutionStateGet(missionID),
      onAcceptanceStateGet?.(missionID),
      onChangeStateGet?.(missionID)
    ])
    setExecutionStates((current) => ({ ...current, [missionID]: executionState }))
    if (acceptanceState) {
      setAcceptanceStates((current) => ({ ...current, [missionID]: acceptanceState }))
    }
    if (changeState) {
      setChangeStates((current) => ({ ...current, [missionID]: changeState }))
    }
  }

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark" aria-hidden="true">
            <CircleDot size={18} strokeWidth={2.2} />
          </div>
          <div>
            <strong>Collie</strong>
            <span>{copy.productTagline}</span>
          </div>
        </div>

        <nav aria-label={copy.navLabel} className="primary-nav">
          {copy.nav.map((label, index) => {
            const Icon = navIcons[index]
            return (
              <button
                className={
                  (index === 0 && view === 'interventions') ||
                  (index === 1 &&
                    view !== 'settings' &&
                    view !== 'interventions') ||
                  (index === 4 && view === 'settings')
                    ? 'nav-item active'
                    : 'nav-item'
                }
                key={label}
                onClick={() => {
                  if (index === 0) {
                    setSelectedMission(null)
                    setView('interventions')
                  } else if (index === 1 || index === 2) {
                    setSelectedMission(null)
                    setView('missions')
                  } else if (index === 4) {
                    setSelectedMission(null)
                    setView('settings')
                  }
                }}
                type="button"
              >
                <Icon aria-hidden="true" size={17} />
                <span>{label}</span>
                {index === 0 && (
                  <span className="count">{openInterventionCount}</span>
                )}
              </button>
            )
          })}
        </nav>

        <div className="kernel-card">
          <div className="kernel-status">
            <span className="status-dot" aria-hidden="true" />
            <span>{copy.connected}</span>
          </div>
          <span>{copy.restored(initialBootstrap.kernel.launch_count)}</span>
          <label className="kernel-exit-setting">
            <input
              aria-label={copy.stopKernelOnExit}
              checked={settings.stop_kernel_on_exit}
              onChange={(event) =>
                saveSettings({
                  ...settings,
                  stop_kernel_on_exit: event.target.checked
                })
              }
              type="checkbox"
            />
            <span>{copy.stopKernelOnExit}</span>
          </label>
        </div>
      </aside>

      <main className="main-canvas">
        <header className="topbar">
          <div>
            <p className="eyebrow">COLLIE / {copy.location}</p>
            <h1>{copy.heading}</h1>
            <p>{copy.description}</p>
          </div>
          <button
            aria-label={copy.switchLanguage}
            className="icon-button"
            onClick={switchLanguage}
            title={copy.switchLanguage}
            type="button"
          >
            <Languages aria-hidden="true" size={18} />
          </button>
        </header>

        {view === 'missions' && (
          <>
        <section aria-labelledby="delivery-status-heading">
          <div className="section-heading">
            <div>
              <p className="eyebrow">{copy.overview}</p>
              <h2 id="delivery-status-heading">{copy.section}</h2>
            </div>
            <span className="live-label">
              <Activity aria-hidden="true" size={14} />
              {copy.live}
            </span>
          </div>

          <div className="metric-grid">
            <MetricCard label={copy.attention} value={String(openInterventionCount)} />
            <MetricCard label={copy.active} value={String(activeMissionCount)} />
            <MetricCard label={copy.gates} value={String(awaitingGateCount)} />
          </div>
        </section>

        <div className="content-grid">
          <DemoPanel
            copy={copy}
            onLoad={onDemoLoad ? async () => applyBootstrap(await onDemoLoad()) : undefined}
            onReset={onDemoReset ? async () => applyBootstrap(await onDemoReset()) : undefined}
            onRun={onDemoRun ? async (missionID) => applyBootstrap(
              await onDemoRun(missionID)
            ) : undefined}
            scenario={demoScenarios[0]}
          />
          {missions.length === 0 ? (
            <section className="panel empty-panel">
              <div className="empty-icon" aria-hidden="true">
                <FolderKanban size={24} />
              </div>
              <h2>{copy.emptyTitle}</h2>
              <p>{copy.emptyDescription}</p>
              <button
                className="primary-button"
                onClick={() => {
                  setSelectedMission(null)
                  setView('form')
                }}
                type="button"
              >
                <Target aria-hidden="true" size={16} />
                {copy.create}
                <ChevronRight aria-hidden="true" size={15} />
              </button>
            </section>
          ) : (
            <section className="panel mission-list-panel">
              <div className="panel-title">
                <div>
                  <h2>{copy.nav[1]}</h2>
                  <span>{copy.missionCount(missions.length)}</span>
                </div>
                <button
                  className="secondary-button"
                  onClick={() => {
                    setSelectedMission(null)
                    setView('form')
                  }}
                  type="button"
                >
                  {copy.create}
                </button>
              </div>
              <div className="mission-list">
                {missions.map((mission) => (
                  <MissionListRow
                    acceptanceState={acceptanceStates[mission.id]}
                    copy={copy}
                    executionState={executionStates[mission.id]}
                    key={mission.id}
                    mission={mission}
                    onOpen={() => openMission(mission)}
                    planState={planStates[mission.id]}
                  />
                ))}
              </div>
            </section>
          )}

          <section className="panel activity-panel">
            <div className="panel-title">
              <h2>{copy.recent}</h2>
              <CheckCircle2 aria-hidden="true" size={17} />
            </div>
            <div className="activity-empty">{copy.noActivity}</div>
          </section>
        </div>
          </>
        )}

        {view === 'form' && (
          <MissionForm
            copy={copy}
            mission={selectedMission}
            onCancel={() => setView(selectedMission ? 'detail' : 'missions')}
            onSave={saveMission}
          />
        )}

        {view === 'interventions' && (
          <InterventionCenter
            copy={copy}
            executionStates={executionStates}
            missions={missions}
            onCancel={cancelRun}
            onRecover={recoverRun}
            onSupplement={onRunSupplement}
          />
        )}

        {view === 'detail' && selectedMission && (
          <MissionOverview
            copy={copy}
            defaultAdvisorRuntimeID={settings.default_advisor_runtime_id}
            mission={selectedMission}
            onGeneratePlan={generatePlan}
            onConfirmPlan={confirmPlan}
            onUpdatePlan={updatePlan}
            onBack={() => {
              setSelectedMission(null)
              setView('missions')
            }}
            onEdit={() => setView('form')}
            planState={
              planStates[selectedMission.id] ?? {
                draft: null,
                current_version: null
              }
            }
            runtimeProfiles={initialBootstrap.runtime_profiles}
            executionResources={executionResources}
            executionState={
              executionStates[selectedMission.id] ?? {
                tasks: [],
                runs: [],
                interventions: []
              }
            }
            acceptanceState={
              acceptanceStates[selectedMission.id] ?? {
                requirements: [],
                gates: [],
                decisions: []
              }
            }
            onEvidenceAdd={addEvidence}
            onGitHubEvidenceImport={importGitHubEvidence}
            onGateDecide={decideGate}
            changeState={
              changeStates[selectedMission.id] ?? {
                proposals: [],
                relations: []
              }
            }
            onChangeProposalGenerate={generateChangeProposal}
            onChangeProposalDecide={decideChangeProposal}
            onStartTaskRun={startTaskRun}
            onWorkpadUpdate={updateWorkpad}
            onRunCancel={cancelRun}
            onRunSupplement={onRunSupplement}
            completionReport={completionReports[selectedMission.id]}
          />
        )}

        {view === 'settings' && (
          <SettingsPanel
            copy={copy}
            runtimeProfiles={initialBootstrap.runtime_profiles}
            settings={settings}
            onChange={saveSettings}
          />
        )}
      </main>
    </div>
  )
}

function InterventionCenter({
  copy,
  executionStates,
  missions,
  onCancel,
  onRecover,
  onSupplement
}: {
  copy: Copy
  executionStates: Record<string, ExecutionState>
  missions: MissionDraft[]
  onCancel: (missionID: string, runID: string) => Promise<void>
  onRecover: (
    missionID: string,
    taskID: string,
    runID: string,
    input: RunRecoveryInput
  ) => Promise<void>
  onSupplement?: (runID: string, content: string) => Promise<void>
}): React.JSX.Element {
  const openItems = Object.values(executionStates).flatMap((state) =>
    state.interventions
      .filter((item) => item.status === 'open')
      .map((item) => ({ item, state }))
  )
  return (
    <section className="panel intervention-center">
      <div className="panel-title">
        <h2>{copy.interventionHeading}</h2>
        <span className="count">{openItems.length}</span>
      </div>
      {openItems.length === 0 ? (
        <div className="activity-empty">{copy.noInterventions}</div>
      ) : (
        <div className="intervention-list">
          {openItems.map(({ item, state }) => (
            <InterventionCard
              copy={copy}
              intervention={item}
              key={item.id}
              mission={missions.find((mission) => mission.id === item.mission_id)}
              onCancel={onCancel}
              onRecover={onRecover}
              onSupplement={onSupplement}
              run={state.runs.find((run) => run.id === item.run_id)}
              task={state.tasks.find((task) => task.id === item.task_id)}
            />
          ))}
        </div>
      )}
    </section>
  )
}

function InterventionCard({
  copy,
  intervention,
  mission,
  onCancel,
  onRecover,
  onSupplement,
  run,
  task
}: {
  copy: Copy
  intervention: ExecutionState['interventions'][number]
  mission?: MissionDraft
  onCancel: (missionID: string, runID: string) => Promise<void>
  onRecover: (
    missionID: string,
    taskID: string,
    runID: string,
    input: RunRecoveryInput
  ) => Promise<void>
  onSupplement?: (runID: string, content: string) => Promise<void>
  run?: RunRecord
  task?: ExecutionState['tasks'][number]
}): React.JSX.Element {
  const [userInput, setUserInput] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const kind =
    copy.interventionKinds[
      intervention.kind as keyof typeof copy.interventionKinds
    ] ?? copy.interventionHeading
  const act = async (action: () => Promise<void>): Promise<void> => {
    setBusy(true)
    setError('')
    try {
      await action()
    } catch {
      setError(copy.interventionFailed)
    } finally {
      setBusy(false)
    }
  }
  return (
    <article className="intervention-card">
      <div className="task-card-heading">
        <div>
          <strong>{kind}</strong>
          <span>{mission?.title} · {task?.title}</span>
        </div>
        <span className="task-status task-status-needs_attention">
          {copy.taskStatuses.needs_attention}
        </span>
      </div>
      <p>{intervention.detail}</p>
      {run?.error && run.error !== intervention.detail && (
        <p className="intervention-error-detail">{run.error}</p>
      )}
      <label>
        <span>{copy.userInput}</span>
        <textarea
          aria-label={`${task?.title ?? copy.interventionHeading} · ${copy.userInput}`}
          onChange={(event) => setUserInput(event.target.value)}
          placeholder={copy.userInputHint}
          rows={2}
          value={userInput}
        />
      </label>
      {error && <p className="form-error" role="alert">{error}</p>}
      <div className="intervention-actions">
        {(run?.executor_type === 'multica_agent' ||
          run?.executor_type === 'multica_squad') &&
          onSupplement && (
          <button
            className="secondary-button"
            disabled={busy || !userInput.trim()}
            onClick={() =>
              void act(() => onSupplement(intervention.run_id, userInput.trim()))
            }
            type="button"
          >
            {copy.sendInput}
          </button>
        )}
        <button
          className="secondary-button"
          disabled={
            busy ||
            !run?.session_id ||
            run.executor_type === 'multica_agent' ||
            run.executor_type === 'multica_squad'
          }
          onClick={() =>
            void act(() =>
              onRecover(intervention.mission_id, intervention.task_id, intervention.run_id, {
                mode: 'resume',
                user_input: userInput
              })
            )
          }
          type="button"
        >
          {copy.resumeSession}
        </button>
        <button
          className="secondary-button"
          disabled={busy}
          onClick={() =>
            void act(() =>
              onRecover(intervention.mission_id, intervention.task_id, intervention.run_id, {
                mode: 'new',
                user_input: userInput
              })
            )
          }
          type="button"
        >
          {copy.startNewRun}
        </button>
        {run &&
          ['submitted', 'running', 'waiting_input', 'blocked', 'unknown']
            .includes(run.status) && (
            <button
              className="text-button danger-button"
              disabled={busy}
              onClick={() =>
                void act(() => onCancel(intervention.mission_id, intervention.run_id))
              }
              type="button"
            >
              {copy.cancelRun}
            </button>
          )}
      </div>
    </article>
  )
}

function MissionForm({
  copy,
  mission,
  onCancel,
  onSave
}: {
  copy: Copy
  mission: MissionDraft | null
  onCancel: () => void
  onSave: (input: MissionDraftInput) => Promise<void>
}): React.JSX.Element {
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const submit = async (event: FormEvent<HTMLFormElement>): Promise<void> => {
    event.preventDefault()
    setSaving(true)
    setError('')
    const form = new FormData(event.currentTarget)
    const lines = (name: string): string[] =>
      String(form.get(name) ?? '')
        .split(/\r?\n/)
        .map((line) => line.trim())
        .filter(Boolean)
    try {
      await onSave({
        title: String(form.get('title') ?? '').trim(),
        objective: String(form.get('objective') ?? '').trim(),
        scope: String(form.get('scope') ?? '').trim(),
        constraints: lines('constraints'),
        completion_requirements: lines('completion_requirements')
      })
    } catch {
      setError(copy.saveFailed)
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="panel mission-form-panel">
      <div className="detail-toolbar">
        <button className="text-button" onClick={onCancel} type="button">
          <ArrowLeft aria-hidden="true" size={15} />
          {copy.cancel}
        </button>
      </div>
      <h2>{mission ? copy.editHeading : copy.createHeading}</h2>
      <form className="mission-form" onSubmit={(event) => void submit(event)}>
        <label>
          <span>{copy.title}</span>
          <input defaultValue={mission?.title} name="title" required />
        </label>
        <label>
          <span>{copy.objective}</span>
          <textarea defaultValue={mission?.objective} name="objective" required rows={3} />
        </label>
        <label>
          <span>{copy.scope}</span>
          <textarea defaultValue={mission?.scope} name="scope" required rows={3} />
        </label>
        <label>
          <span>{copy.constraints}</span>
          <textarea
            defaultValue={mission?.constraints.join('\n')}
            name="constraints"
            placeholder={copy.constraintsHint}
            rows={4}
          />
        </label>
        <label>
          <span>{copy.completionRequirements}</span>
          <textarea
            defaultValue={mission?.completion_requirements
              .map((requirement) => requirement.description)
              .join('\n')}
            name="completion_requirements"
            placeholder={copy.requirementsHint}
            required
            rows={5}
          />
        </label>
        {error && <p className="form-error" role="alert">{error}</p>}
        <div className="form-actions">
          <button className="secondary-button" onClick={onCancel} type="button">
            {copy.cancel}
          </button>
          <button className="primary-button" disabled={saving} type="submit">
            {copy.save}
          </button>
        </div>
      </form>
    </section>
  )
}

function MissionOverview({
  acceptanceState,
  changeState,
  completionReport,
  copy,
  defaultAdvisorRuntimeID,
  executionResources,
  executionState,
  mission,
  onBack,
  onConfirmPlan,
  onEdit,
  onGeneratePlan,
  onEvidenceAdd,
  onGitHubEvidenceImport,
  onGateDecide,
  onChangeProposalGenerate,
  onChangeProposalDecide,
  onStartTaskRun,
  onRunCancel,
  onRunSupplement,
  onWorkpadUpdate,
  onUpdatePlan,
  planState,
  runtimeProfiles
}: {
  acceptanceState: AcceptanceState
  changeState: ChangeState
  completionReport?: CompletionReport
  copy: Copy
  defaultAdvisorRuntimeID: string
  executionResources: ExecutionResource[]
  executionState: ExecutionState
  mission: MissionDraft
  onBack: () => void
  onConfirmPlan: (missionID: string) => Promise<PlanVersion>
  onEdit: () => void
  onGeneratePlan: (missionID: string, runtimeID: string) => Promise<PlanDraft>
  onEvidenceAdd: (missionID: string, input: EvidenceInput) => Promise<void>
  onGitHubEvidenceImport: (
    missionID: string,
    input: GitHubEvidenceInput
  ) => Promise<void>
  onGateDecide: (
    missionID: string,
    gateID: string,
    input: GateDecisionInput
  ) => Promise<void>
  onChangeProposalGenerate: (
    missionID: string,
    reason: string,
    runtimeID: string
  ) => Promise<void>
  onChangeProposalDecide: (
    missionID: string,
    proposalID: string,
    decision: 'approved' | 'rejected'
  ) => Promise<void>
  onStartTaskRun: (
    missionID: string,
    taskID: string,
    input: TaskRunInput
  ) => Promise<void>
  onRunCancel: (missionID: string, runID: string) => Promise<void>
  onRunSupplement?: (runID: string, content: string) => Promise<void>
  onWorkpadUpdate: (
    missionID: string,
    taskID: string,
    workpad: Pick<
      ExecutionWorkpad,
      'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
    >
  ) => Promise<ExecutionWorkpad>
  onUpdatePlan: (missionID: string, proposal: PlanProposal) => Promise<PlanDraft>
  planState: PlanState
  runtimeProfiles: RuntimeProfile[]
}): React.JSX.Element {
  return (
    <section className="mission-detail">
      <div className="detail-toolbar">
        <button className="text-button" onClick={onBack} type="button">
          <ArrowLeft aria-hidden="true" size={15} />
          {copy.back}
        </button>
        {mission.status === 'draft' && (
          <button className="secondary-button" onClick={onEdit} type="button">
            <Pencil aria-hidden="true" size={14} />
            {copy.edit}
          </button>
        )}
      </div>
      <div className="panel mission-overview">
        <span className="draft-badge">
          {mission.status === 'completed'
            ? copy.completedStatus
            : mission.status === 'planned'
              ? copy.plannedStatus
              : copy.draftStatus}
        </span>
        <h2>{mission.title}</h2>
        <dl>
          <div>
            <dt>{copy.objective}</dt>
            <dd>{mission.objective}</dd>
          </div>
          <div>
            <dt>{copy.scope}</dt>
            <dd>{mission.scope}</dd>
          </div>
          <div>
            <dt>{copy.constraints}</dt>
            <dd>
              <ul>{mission.constraints.map((item) => <li key={item}>{item}</li>)}</ul>
            </dd>
          </div>
          <div>
            <dt>{copy.completionRequirements}</dt>
            <dd>
              <ul>
                {mission.completion_requirements.map((item) => (
                  <li key={item.id}>{item.description}</li>
                ))}
              </ul>
            </dd>
          </div>
        </dl>
      </div>
      <AdvisorPlanPanel
        copy={copy}
        defaultRuntimeID={defaultAdvisorRuntimeID}
        mission={mission}
        onConfirm={onConfirmPlan}
        onGenerate={onGeneratePlan}
        onUpdate={onUpdatePlan}
        planState={planState}
        runtimeProfiles={runtimeProfiles}
      />
      {planState.current_version && (
        <>
          <ChangeProposalPanel
            changeState={changeState}
            copy={copy}
            defaultRuntimeID={defaultAdvisorRuntimeID}
            missionID={mission.id}
            onDecide={onChangeProposalDecide}
            onGenerate={onChangeProposalGenerate}
            runtimeProfiles={runtimeProfiles}
          />
          <MissionProgressPanel
            acceptanceState={acceptanceState}
            copy={copy}
            executionState={executionState}
            plan={planState.current_version}
          />
          <TaskExecutionPanel
            copy={copy}
            executionResources={executionResources}
            executionState={executionState}
            missionID={mission.id}
            onStart={onStartTaskRun}
            onCancel={onRunCancel}
            onSupplement={onRunSupplement}
            onWorkpadUpdate={onWorkpadUpdate}
            runtimeProfiles={runtimeProfiles}
          />
          <AcceptancePanel
            acceptanceState={acceptanceState}
            copy={copy}
            executionState={executionState}
            missionID={mission.id}
            onEvidenceAdd={onEvidenceAdd}
            onGateDecide={onGateDecide}
            onGitHubEvidenceImport={onGitHubEvidenceImport}
            mockEnabled={mission.data_origin === 'mock_bootstrap'}
          />
          {completionReport && (
            <CompletionReportPanel copy={copy} report={completionReport} />
          )}
        </>
      )}
    </section>
  )
}

type ProgressFocus = 'all' | 'attention' | 'gates'

function ChangeProposalPanel({
  changeState,
  copy,
  defaultRuntimeID,
  missionID,
  onDecide,
  onGenerate,
  runtimeProfiles
}: {
  changeState: ChangeState
  copy: Copy
  defaultRuntimeID: string
  missionID: string
  onDecide: (
    missionID: string,
    proposalID: string,
    decision: 'approved' | 'rejected'
  ) => Promise<void>
  onGenerate: (
    missionID: string,
    reason: string,
    runtimeID: string
  ) => Promise<void>
  runtimeProfiles: RuntimeProfile[]
}): React.JSX.Element {
  const advisors = runtimeProfiles.filter(
    (profile) =>
      profile.protocol_family !== 'multica' && profile.enabled && profile.available
  )
  const [reason, setReason] = useState('')
  const [runtimeID, setRuntimeID] = useState(
    advisors.some((item) => item.id === defaultRuntimeID)
      ? defaultRuntimeID
      : advisors[0]?.id ?? defaultRuntimeID
  )
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')
  const actionLabels = {
    unchanged: copy.unchanged,
    cancel: copy.cancelTask,
    replace: copy.replaceTask,
    add: copy.addTask
  }
  const evidenceLabels = {
    valid: copy.keepValid,
    reverify: copy.reverify,
    invalid: copy.invalidate
  }

  const generate = async (event: FormEvent): Promise<void> => {
    event.preventDefault()
    setBusy('generate')
    setError('')
    try {
      await onGenerate(missionID, reason.trim(), runtimeID)
      setReason('')
    } catch {
      setError(copy.changeFailed)
    } finally {
      setBusy('')
    }
  }

  const decide = async (
    proposalID: string,
    decision: 'approved' | 'rejected'
  ): Promise<void> => {
    setBusy(proposalID)
    setError('')
    try {
      await onDecide(missionID, proposalID, decision)
    } catch {
      setError(copy.changeFailed)
    } finally {
      setBusy('')
    }
  }

  return (
    <section className="panel change-panel">
      <div className="panel-title">
        <div>
          <h2>{copy.changeHeading}</h2>
          <span>{copy.changeConfirmation}</span>
        </div>
      </div>
      <form className="change-launch" onSubmit={(event) => void generate(event)}>
        <label>
          <span>{copy.deviationReason}</span>
          <input
            aria-label={copy.deviationReason}
            onChange={(event) => setReason(event.target.value)}
            placeholder={copy.deviationHint}
            required
            value={reason}
          />
        </label>
        <select
          aria-label={copy.advisorRuntime}
          onChange={(event) => setRuntimeID(event.target.value)}
          value={runtimeID}
        >
          {advisors.map((runtime) => (
            <option key={runtime.id} value={runtime.id}>{runtime.display_name}</option>
          ))}
        </select>
        <button
          className="secondary-button"
          disabled={!reason.trim() || busy !== ''}
          type="submit"
        >
          {busy === 'generate' ? copy.generatingChange : copy.generateChange}
        </button>
      </form>

      <div className="change-proposal-list">
        {[...changeState.proposals].reverse().map((proposal) => (
          <article className="change-proposal-card" key={proposal.id}>
            <header>
              <div>
                <strong>{proposal.document.summary}</strong>
                <small>{proposal.reason}</small>
              </div>
              <span className={`change-status status-${proposal.approval_status}`}>
                {copy.changeStatuses[proposal.approval_status]}
              </span>
            </header>
            <dl className="change-impact-grid">
              <div>
                <dt>{copy.changeLevel}</dt>
                <dd>{changeLevelText(copy, proposal.document.level)}</dd>
              </div>
              <div>
                <dt>{copy.requirementImpact}</dt>
                <dd>{proposal.document.requirement_impact}</dd>
              </div>
              <div>
                <dt>{copy.suggestedAction}</dt>
                <dd>{proposal.document.suggested_action}</dd>
              </div>
            </dl>
            <div className="change-details-grid">
              <div>
                <h3>{copy.affectedTasks}</h3>
                {proposal.document.task_changes.map((change, index) => (
                  <div className="change-line" key={`${change.action}-${index}`}>
                    <span>{actionLabels[change.action]}</span>
                    <strong>{change.proposed_task_id || change.existing_task_id}</strong>
                    <small>{change.reason}{change.rework ? ` · ${change.rework}` : ''}</small>
                  </div>
                ))}
              </div>
              <div>
                <h3>{copy.evidenceReassessment}</h3>
                {proposal.document.evidence_changes.map((change) => (
                  <div className="change-line" key={change.evidence_id}>
                    <span>{evidenceLabels[change.status]}</span>
                    <strong>{change.evidence_id}</strong>
                    <small>{change.reason}</small>
                  </div>
                ))}
              </div>
            </div>
            {proposal.approval_status === 'proposed' && (
              <div className="change-actions">
                <button
                  className="secondary-button"
                  disabled={busy !== ''}
                  onClick={() => void decide(proposal.id, 'rejected')}
                  type="button"
                >
                  {copy.rejectChange}
                </button>
                <button
                  className="primary-button"
                  disabled={busy !== ''}
                  onClick={() => void decide(proposal.id, 'approved')}
                  type="button"
                >
                  {copy.approveChange}
                </button>
              </div>
            )}
          </article>
        ))}
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
    </section>
  )
}

function changeLevelText(copy: Copy, level: string): string {
  if (copy === messages['zh-CN']) {
    if (level === 'local') return '局部'
    if (level === 'major') return '重大'
    return '完整重规划'
  }
  if (level === 'local') return 'Local'
  if (level === 'major') return 'Major'
  return 'Full replan'
}

function MissionProgressPanel({
  acceptanceState,
  copy,
  executionState,
  plan
}: {
  acceptanceState: AcceptanceState
  copy: Copy
  executionState: ExecutionState
  plan: PlanVersion
}): React.JSX.Element {
  const [mode, setMode] = useState<'stages' | 'map'>('stages')
  const [focus, setFocus] = useState<ProgressFocus>('all')
  const attentionStatuses = [
    'blocked',
    'failed',
    'needs_attention',
    'evidence_insufficient',
    'unknown',
    'waiting_input'
  ]
  const visibleStages = plan.proposal.stages.filter((stage) => {
    if (focus === 'all') return true
    if (focus === 'attention') {
      return executionState.tasks.some(
        (task) =>
          task.stage_id === stage.id && attentionStatuses.includes(task.status)
      )
    }
    return acceptanceState.gates.some(
      (gate) =>
        gate.after_stage_id === stage.id && gate.status === 'awaiting_approval'
    )
  })
  const statusText = (status: string): string =>
    copy.taskStatuses[status as keyof typeof copy.taskStatuses] ??
    copy.taskStatuses.unknown

  return (
    <section className="panel mission-progress-panel">
      <div className="panel-title progress-panel-title">
        <div>
          <h2>{mode === 'stages' ? copy.stageView : copy.taskMap}</h2>
          <span>{plan.proposal.summary}</span>
        </div>
        <div className="segmented-control" aria-label={copy.taskMap}>
          <button
            className={mode === 'stages' ? 'active' : ''}
            onClick={() => setMode('stages')}
            type="button"
          >
            {copy.stageView}
          </button>
          <button
            className={mode === 'map' ? 'active' : ''}
            onClick={() => setMode('map')}
            type="button"
          >
            {copy.taskMap}
          </button>
        </div>
      </div>
      <div className="focus-controls">
        {([
          ['all', copy.showAll],
          ['attention', copy.focusAttention],
          ['gates', copy.focusGates]
        ] as const).map(([value, label]) => (
          <button
            className={focus === value ? 'active' : ''}
            key={value}
            onClick={() => setFocus(value)}
            type="button"
          >
            {label}
          </button>
        ))}
      </div>

      {visibleStages.length === 0 && (
        <p className="progress-empty">{copy.noMatchingNodes}</p>
      )}
      <div className={mode === 'map' ? 'task-map' : 'stage-view'}>
        {visibleStages.map((stage, stageIndex) => {
          const stageTasks = executionState.tasks.filter(
            (task) => task.stage_id === stage.id
          )
          const visibleTasks = focus === 'attention'
            ? stageTasks.filter((task) => attentionStatuses.includes(task.status))
            : focus === 'gates'
              ? []
              : stageTasks
          const stageGates = focus === 'attention'
            ? []
            : acceptanceState.gates.filter(
                (gate) =>
                  gate.after_stage_id === stage.id &&
                  (focus !== 'gates' || gate.status === 'awaiting_approval')
              )
          const showVerification =
            stageGates.length > 0 || stageIndex === plan.proposal.stages.length - 1

          if (mode === 'stages') {
            return (
              <article className="stage-card" key={stage.id}>
                <header>
                  <span>{stageIndex + 1}</span>
                  <div>
                    <strong>{stage.title}</strong>
                    <small>{stage.objective}</small>
                  </div>
                </header>
                <div className="stage-task-list">
                  {visibleTasks.map((task) => (
                    <div className="stage-task-row" key={task.id}>
                      <span>{task.title}</span>
                      <small>{statusText(task.status)}</small>
                    </div>
                  ))}
                  {stageGates.map((gate) => (
                    <div className="stage-task-row gate-row" key={gate.id}>
                      <span>{gate.title}</span>
                      <small>{gateStatusText(copy, gate.status)}</small>
                    </div>
                  ))}
                </div>
              </article>
            )
          }

          return (
            <article className="map-stage" key={stage.id}>
              <div className="map-stage-node">
                <small>{copy.currentStage} {stageIndex + 1}</small>
                <strong>{stage.title}</strong>
              </div>
              <div className="map-flow" aria-label={stage.title}>
                {visibleTasks.map((task) => (
                  <div className={`map-node status-${task.status}`} key={task.id}>
                    <small>{copy.taskExecution}</small>
                    <strong>{task.title}</strong>
                    <span>{statusText(task.status)}</span>
                  </div>
                ))}
                {showVerification && focus !== 'attention' &&
                  acceptanceState.requirements.map((requirement) => (
                    <div
                      className={`map-node verification-node ${requirement.satisfied ? 'satisfied' : ''}`}
                      key={`${stage.id}-${requirement.requirement.id}`}
                    >
                      <small>{copy.verificationNode}</small>
                      <strong>{requirement.requirement.description}</strong>
                      <span>
                        {requirement.satisfied
                          ? copy.evidenceSatisfied
                          : copy.evidenceGap}
                      </span>
                    </div>
                  ))}
                {stageGates.map((gate) => (
                  <div className={`map-node gate-node status-${gate.status}`} key={gate.id}>
                    <small>{gate.final ? copy.finalGate : copy.approver}</small>
                    <strong>{gate.title}</strong>
                    <span>{gateStatusText(copy, gate.status)}</span>
                  </div>
                ))}
              </div>
            </article>
          )
        })}
      </div>
    </section>
  )
}

function gateStatusText(
  copy: Copy,
  status: string
): string {
  if (status === 'awaiting_approval') return copy.gateAwaiting
  if (status === 'passed') return copy.gatePassed
  if (status === 'rejected') return copy.gateRejected
  return copy.gatePending
}

function AcceptancePanel({
  acceptanceState,
  copy,
  executionState,
  missionID,
  mockEnabled,
  onEvidenceAdd,
  onGateDecide,
  onGitHubEvidenceImport
}: {
  acceptanceState: AcceptanceState
  copy: Copy
  executionState: ExecutionState
  missionID: string
  mockEnabled: boolean
  onEvidenceAdd: (missionID: string, input: EvidenceInput) => Promise<void>
  onGateDecide: (
    missionID: string,
    gateID: string,
    input: GateDecisionInput
  ) => Promise<void>
  onGitHubEvidenceImport: (
    missionID: string,
    input: GitHubEvidenceInput
  ) => Promise<void>
}): React.JSX.Element {
  const defaultTask =
    executionState.tasks.find((task) => task.status === 'verifying') ??
    executionState.tasks[0]
  const [taskID, setTaskID] = useState(defaultTask?.id ?? '')
  const [pullURLs, setPullURLs] = useState<Record<string, string>>({})
  const [notes, setNotes] = useState<Record<string, string>>({})
  const [mockDecision, setMockDecision] = useState(mockEnabled)
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')

  const runAction = async (key: string, action: () => Promise<void>): Promise<void> => {
    setBusy(key)
    setError('')
    try {
      await action()
    } catch {
      setError(copy.acceptanceFailed)
    } finally {
      setBusy('')
    }
  }

  return (
    <section className="panel acceptance-panel">
      <div className="panel-title">
        <div>
          <h2>{copy.acceptanceHeading}</h2>
          <span>{acceptanceState.requirements.filter((item) => item.satisfied).length}/{acceptanceState.requirements.length}</span>
        </div>
        <select
          aria-label={copy.taskExecution}
          onChange={(event) => setTaskID(event.target.value)}
          value={taskID}
        >
          {executionState.tasks.map((task) => (
            <option key={task.id} value={task.id}>{task.title}</option>
          ))}
        </select>
      </div>

      <div className="acceptance-grid">
        {acceptanceState.requirements.map((item) => (
          <article className="acceptance-card" key={item.requirement.id}>
            <div className="acceptance-card-heading">
              <strong>{item.requirement.description}</strong>
              <span className={item.satisfied ? 'evidence-ok' : 'evidence-gap'}>
                {item.satisfied ? copy.evidenceSatisfied : copy.evidenceGap}
              </span>
            </div>
            <p>{item.verification_method}</p>
            <small>{item.required_evidence}</small>
            {!item.satisfied && <p className="gap-copy">{item.gap}</p>}
            <ul className="evidence-list">
              {item.evidence.map((evidence) => (
                <li key={evidence.id}>
                  <a href={evidence.external_uri}>{evidence.summary}</a>
                  <span>
                    {evidence.reassessment_status === 'reverify'
                      ? copy.reverify
                      : evidence.reassessment_status === 'invalid'
                        ? copy.invalidate
                        : copy.evidenceStatuses[evidence.validation_status]}
                  </span>
                </li>
              ))}
            </ul>
            <div className="evidence-actions">
              <button
                className="secondary-button"
                disabled={!mockEnabled || !taskID || busy !== ''}
                onClick={() => void runAction(`test-${item.requirement.id}`, () =>
                  onEvidenceAdd(missionID, {
                    task_id: taskID,
                    requirement_id: item.requirement.id,
                    source_type: 'test_result',
                    external_uri: `demo://tests/${taskID}`,
                    summary: copy.addTestEvidence,
                    validation_status: 'verified'
                  })
                )}
                type="button"
              >
                {copy.addTestEvidence}
              </button>
              <input
                aria-label={copy.githubPR}
                onChange={(event) => setPullURLs((current) => ({
                  ...current,
                  [item.requirement.id]: event.target.value
                }))}
                placeholder={copy.githubPR}
                value={pullURLs[item.requirement.id] ?? ''}
              />
              <button
                className="secondary-button"
                disabled={!taskID || !pullURLs[item.requirement.id] || busy !== ''}
                onClick={() => void runAction(`github-${item.requirement.id}`, () =>
                  onGitHubEvidenceImport(missionID, {
                    task_id: taskID,
                    requirement_id: item.requirement.id,
                    pull_request_url: pullURLs[item.requirement.id]
                  })
                )}
                type="button"
              >
                {copy.importEvidence}
              </button>
            </div>
          </article>
        ))}
      </div>

      <label className="checkbox-row demo-approval">
        <input
          checked={mockDecision}
          disabled={!mockEnabled}
          onChange={(event) => setMockDecision(event.target.checked)}
          type="checkbox"
        />
        <span>{copy.demoApproval}</span>
      </label>
      <div className="gate-list">
        {acceptanceState.gates.map((gate) => {
          const statusLabel = gate.status === 'awaiting_approval'
            ? copy.gateAwaiting
            : gate.status === 'passed'
              ? copy.gatePassed
              : gate.status === 'rejected'
                ? copy.gateRejected
                : copy.gatePending
          return (
            <article className="gate-card" key={gate.id}>
              <div>
                <strong>{gate.title}</strong>
                <span>{statusLabel} · {gate.approver}</span>
              </div>
              <input
                aria-label={copy.approvalNote}
                onChange={(event) => setNotes((current) => ({
                  ...current,
                  [gate.id]: event.target.value
                }))}
                placeholder={copy.approvalNote}
                value={notes[gate.id] ?? ''}
              />
              <div className="gate-actions">
                {(['approved', 'conditional', 'rejected'] as const).map((decision) => (
                  <button
                    className={decision === 'approved' ? 'primary-button' : 'secondary-button'}
                    disabled={
                      gate.status !== 'awaiting_approval' ||
                      busy !== '' ||
                      (decision === 'conditional' && !notes[gate.id])
                    }
                    key={decision}
                    onClick={() => void runAction(`${gate.id}-${decision}`, () =>
                      onGateDecide(missionID, gate.id, {
                        decision,
                        note: notes[gate.id] ?? '',
                        actor: mockDecision ? '演示审批器' : gate.approver,
                        mock: mockDecision
                      })
                    )}
                    type="button"
                  >
                    {decision === 'approved'
                      ? copy.approve
                      : decision === 'conditional'
                        ? copy.conditionalApprove
                        : copy.reject}
                  </button>
                ))}
              </div>
            </article>
          )
        })}
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
    </section>
  )
}

function TaskExecutionPanel({
  copy,
  executionResources,
  executionState,
  missionID,
  onCancel,
  onStart,
  onSupplement,
  onWorkpadUpdate,
  runtimeProfiles
}: {
  copy: Copy
  executionResources: ExecutionResource[]
  executionState: ExecutionState
  missionID: string
  onCancel: (missionID: string, runID: string) => Promise<void>
  onStart: (missionID: string, taskID: string, input: TaskRunInput) => Promise<void>
  onSupplement?: (runID: string, content: string) => Promise<void>
  onWorkpadUpdate: (
    missionID: string,
    taskID: string,
    workpad: Pick<
      ExecutionWorkpad,
      'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
    >
  ) => Promise<ExecutionWorkpad>
  runtimeProfiles: RuntimeProfile[]
}): React.JSX.Element {
  const availableRuntimes = runtimeProfiles.filter(
    (profile) =>
      profile.protocol_family !== 'multica' && profile.enabled && profile.available
  )
  const availableResources = executionResources.filter((resource) => resource.available)
  const defaultSelection = availableRuntimes[0]
    ? `local_cli:${availableRuntimes[0].id}`
    : availableResources[0]
      ? `${availableResources[0].type}:${availableResources[0].id}`
      : ''
  const [selections, setSelections] = useState<Record<string, string>>({})
  const [supplementInputs, setSupplementInputs] = useState<Record<string, string>>({})
  const [runningTaskID, setRunningTaskID] = useState('')
  const [error, setError] = useState('')

  const execute = async (taskID: string): Promise<void> => {
    const selection = selections[taskID] ?? defaultSelection
    if (!selection) {
      setError(copy.executionFailed)
      return
    }
    const separator = selection.indexOf(':')
    const executorType = selection.slice(0, separator) as TaskRunInput['executor_type']
    const executorID = selection.slice(separator + 1)
    const input: TaskRunInput =
      executorType === 'local_cli'
        ? { runtime_id: executorID }
        : { executor_type: executorType, executor_id: executorID }
    setRunningTaskID(taskID)
    setError('')
    try {
      await onStart(missionID, taskID, input)
    } catch {
      setError(copy.executionFailed)
    } finally {
      setRunningTaskID('')
    }
  }

  return (
    <section className="panel execution-panel">
      <div className="panel-title">
        <h2>{copy.taskExecution}</h2>
        <Activity aria-hidden="true" size={18} />
      </div>
      <div className="task-list">
        {executionState.tasks.map((task) => {
          const run = [...executionState.runs]
            .reverse()
            .find((item) => item.task_id === task.id)
          const status =
            copy.taskStatuses[task.status as keyof typeof copy.taskStatuses] ??
            task.status
          const canStart = [
            'ready',
            'needs_attention',
            'evidence_insufficient',
            'failed',
            'cancelled'
          ].includes(task.status)
          const workpad = executionState.workpads?.find(
            (item) => item.task_id === task.id
          ) ?? {
            task_id: task.id,
            steps: [],
            verification_progress: [],
            notes: [],
            confusions: [],
            handoff_summary: '',
            source_run_id: '',
            source_binding_id: '',
            revision: 1,
            updated_at: ''
          }
          const bindings = executionState.bindings?.filter(
            (item) => item.task_id === task.id
          ) ?? []
          return (
            <article className="task-card" key={task.id}>
              <div className="task-card-heading">
                <div>
                  <strong>{task.title}</strong>
                  <span>{copy.roles[task.role]}</span>
                </div>
                <span className={`task-status task-status-${task.status}`}>{status}</span>
              </div>
              <p>{task.objective}</p>
              {run && (
                <dl className="run-summary">
                  {run.progress_summary && (
                    <div>
                      <dt>{copy.progress}</dt>
                      <dd>{run.progress_summary}</dd>
                    </div>
                  )}
                  {run.current_activity && (
                    <div>
                      <dt>{copy.currentActivity}</dt>
                      <dd>{run.current_activity}</dd>
                    </div>
                  )}
                  {run.report && (
                    <div>
                      <dt>{copy.executionReport}</dt>
                      <dd>{run.report.summary}</dd>
                    </div>
                  )}
                </dl>
              )}
              <WorkpadEditor
                bindings={bindings}
                copy={copy}
                key={`${task.id}:${workpad.revision}`}
                missionID={missionID}
                onSave={onWorkpadUpdate}
                taskID={task.id}
                workpad={workpad}
              />
              {canStart && (
                <div className="task-actions">
                  <label>
                    <span>{copy.executionRuntime}</span>
                    <select
                      aria-label={`${task.title} · ${copy.executionRuntime}`}
                      onChange={(event) =>
                        setSelections((current) => ({
                          ...current,
                          [task.id]: event.target.value
                        }))
                      }
                      value={selections[task.id] ?? defaultSelection}
                    >
                      <optgroup label={copy.directCLI}>
                        {availableRuntimes.map((profile) => (
                          <option key={profile.id} value={`local_cli:${profile.id}`}>
                            {profile.display_name}
                          </option>
                        ))}
                      </optgroup>
                      <optgroup label="MultiCA">
                        {availableResources.map((resource) => (
                          <option
                            key={`${resource.type}:${resource.id}`}
                            value={`${resource.type}:${resource.id}`}
                          >
                            {
                              resource.type === 'multica_agent'
                                ? copy.multiCAAgent
                                : copy.multiCASquad
                            } · {resource.display_name}
                          </option>
                        ))}
                      </optgroup>
                    </select>
                  </label>
                  <button
                    className="primary-button"
                    disabled={runningTaskID === task.id}
                    onClick={() => void execute(task.id)}
                    type="button"
                  >
                    {
                      runningTaskID === task.id
                        ? copy.executingTask
                        : task.status === 'ready'
                          ? copy.executeTask
                          : copy.retryWithResource
                    }
                  </button>
                </div>
              )}
              {run &&
                (run.executor_type === 'multica_agent' ||
                  run.executor_type === 'multica_squad') &&
                ['submitted', 'running', 'waiting_input', 'blocked', 'unknown']
                  .includes(run.status) && (
                  <div className="task-actions multica-actions">
                    {onSupplement && (
                      <label>
                        <span>{copy.userInput}</span>
                        <textarea
                          aria-label={`${task.title} · ${copy.userInput}`}
                          onChange={(event) =>
                            setSupplementInputs((current) => ({
                              ...current,
                              [run.id]: event.target.value
                            }))
                          }
                          placeholder={copy.userInputHint}
                          rows={2}
                          value={supplementInputs[run.id] ?? ''}
                        />
                        <button
                          className="secondary-button"
                          disabled={!supplementInputs[run.id]?.trim()}
                          onClick={() =>
                            void onSupplement(run.id, supplementInputs[run.id].trim())
                          }
                          type="button"
                        >
                          {copy.sendInput}
                        </button>
                      </label>
                    )}
                    <button
                      className="text-button danger-button"
                      onClick={() => void onCancel(missionID, run.id)}
                      type="button"
                    >
                      {copy.cancelRun}
                    </button>
                  </div>
                )}
            </article>
          )
        })}
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
    </section>
  )
}

function WorkpadEditor({
  bindings,
  copy,
  missionID,
  onSave,
  taskID,
  workpad
}: {
  bindings: NonNullable<ExecutionState['bindings']>
  copy: Copy
  missionID: string
  onSave: (
    missionID: string,
    taskID: string,
    workpad: Pick<
      ExecutionWorkpad,
      'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
    >
  ) => Promise<ExecutionWorkpad>
  taskID: string
  workpad: ExecutionWorkpad
}): React.JSX.Element {
  const [steps, setSteps] = useState(workpad.steps.join('\n'))
  const [verification, setVerification] = useState(
    workpad.verification_progress.join('\n')
  )
  const [notes, setNotes] = useState(workpad.notes.join('\n'))
  const [confusions, setConfusions] = useState(workpad.confusions.join('\n'))
  const [handoff, setHandoff] = useState(workpad.handoff_summary)
  const [saving, setSaving] = useState(false)
  const [message, setMessage] = useState('')
  const lines = (value: string): string[] =>
    value.split(/\r?\n/).map((item) => item.trim()).filter(Boolean)
  const save = async (): Promise<void> => {
    setSaving(true)
    setMessage('')
    try {
      await onSave(missionID, taskID, {
        steps: lines(steps),
        verification_progress: lines(verification),
        notes: lines(notes),
        confusions: lines(confusions),
        handoff_summary: handoff.trim()
      })
      setMessage(copy.workpadSaved)
    } catch {
      setMessage(copy.workpadFailed)
    } finally {
      setSaving(false)
    }
  }
  const executorLabel = (
    binding: NonNullable<ExecutionState['bindings']>[number]
  ): string => {
    if (binding.executor_type === 'local_cli') return copy.directCLI
    return binding.executor_type === 'multica_agent'
      ? copy.multiCAAgent
      : copy.multiCASquad
  }
  return (
    <details className="workpad">
      <summary>{copy.workpad}</summary>
      <div className="workpad-grid">
        <label>
          <span>{copy.workpadSteps}</span>
          <textarea
            onChange={(event) => setSteps(event.target.value)}
            placeholder={copy.workpadHint}
            rows={3}
            value={steps}
          />
        </label>
        <label>
          <span>{copy.workpadVerification}</span>
          <textarea
            onChange={(event) => setVerification(event.target.value)}
            placeholder={copy.workpadHint}
            rows={3}
            value={verification}
          />
        </label>
        <label>
          <span>{copy.workpadNotes}</span>
          <textarea
            onChange={(event) => setNotes(event.target.value)}
            placeholder={copy.workpadHint}
            rows={3}
            value={notes}
          />
        </label>
        <label>
          <span>{copy.workpadConfusions}</span>
          <textarea
            onChange={(event) => setConfusions(event.target.value)}
            placeholder={copy.workpadHint}
            rows={3}
            value={confusions}
          />
        </label>
        <label className="workpad-handoff">
          <span>{copy.workpadHandoff}</span>
          <textarea
            onChange={(event) => setHandoff(event.target.value)}
            rows={3}
            value={handoff}
          />
        </label>
      </div>
      {workpad.source_run_id && (
        <p className="workpad-source">
          {copy.handoffSource}：{workpad.source_run_id}
        </p>
      )}
      {bindings.length > 0 && (
        <div className="binding-history">
          <strong>{copy.bindingHistory}</strong>
          <ul>
            {bindings.map((binding) => (
              <li key={binding.id}>
                {binding.attempt} · {executorLabel(binding)} · {
                  binding.executor_id || binding.runtime_id
                }
              </li>
            ))}
          </ul>
        </div>
      )}
      <div className="workpad-actions">
        <button
          className="secondary-button"
          disabled={saving}
          onClick={() => void save()}
          type="button"
        >
          {copy.saveWorkpad}
        </button>
        {message && <span>{message}</span>}
      </div>
    </details>
  )
}

function AdvisorPlanPanel({
  copy,
  defaultRuntimeID,
  mission,
  onConfirm,
  onGenerate,
  onUpdate,
  planState,
  runtimeProfiles
}: {
  copy: Copy
  defaultRuntimeID: string
  mission: MissionDraft
  onConfirm: (missionID: string) => Promise<PlanVersion>
  onGenerate: (missionID: string, runtimeID: string) => Promise<PlanDraft>
  onUpdate: (missionID: string, proposal: PlanProposal) => Promise<PlanDraft>
  planState: PlanState
  runtimeProfiles: RuntimeProfile[]
}): React.JSX.Element {
  const [runtimeID, setRuntimeID] = useState(
    mission.advisor_runtime_id ??
      planState.draft?.advisor_runtime_id ??
      defaultRuntimeID
  )
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const defaultRuntimeName =
    runtimeProfiles.find((profile) => profile.id === defaultRuntimeID)?.display_name ??
    defaultRuntimeID
  const selectedRuntime = runtimeProfiles.find((profile) => profile.id === runtimeID)

  const generate = async (): Promise<void> => {
    setBusy(true)
    setError('')
    try {
      await onGenerate(mission.id, runtimeID)
    } catch {
      setError(copy.planFailed)
    } finally {
      setBusy(false)
    }
  }

  if (planState.current_version) {
    const version = planState.current_version
    return (
      <section className="panel advisor-panel">
        <div className="panel-title">
          <div>
            <span className="draft-badge">{copy.publishedPlan(version.version)}</span>
            <h2>{copy.plan}</h2>
          </div>
          <CheckCircle2 aria-hidden="true" size={18} />
        </div>
        <p className="plan-summary">{version.proposal.summary}</p>
        <div className="published-stages">
          {version.proposal.stages.map((stage) => (
            <div key={stage.id}>
              <strong>{stage.title}</strong>
              <span>{stage.tasks.map((task) => task.title).join(' · ')}</span>
            </div>
          ))}
        </div>
      </section>
    )
  }

  return (
    <section className="panel advisor-panel">
      <div className="panel-title">
        <div>
          <h2>{copy.plan}</h2>
          <span>{copy.useDefaultAdvisor}: {defaultRuntimeName}</span>
        </div>
      </div>
      {!planState.draft && (
        <div className="advisor-launch">
          <label>
            <span>{copy.advisorRuntime}</span>
            <select
              aria-label={copy.advisorRuntime}
              onChange={(event) => setRuntimeID(event.target.value)}
              value={runtimeID}
            >
              {runtimeProfiles
                .filter((profile) => profile.protocol_family !== 'multica')
                .map((profile) => (
                <option
                  disabled={!profile.enabled || !profile.available}
                  key={profile.id}
                  value={profile.id}
                >
                  {profile.display_name} · {
                    profile.available ? copy.runtimeAvailable : copy.runtimeUnavailable
                  }
                </option>
                ))}
            </select>
          </label>
          <button
            className="primary-button"
            disabled={
              busy ||
              !selectedRuntime ||
              !selectedRuntime.enabled ||
              !selectedRuntime.available
            }
            onClick={() => void generate()}
            type="button"
          >
            {busy ? copy.generatingPlan : copy.generatePlan}
          </button>
        </div>
      )}
      {error && <p className="form-error" role="alert">{error}</p>}
      {planState.draft && (
        <PlanEditor
          copy={copy}
          key={planState.draft.updated_at}
          missionID={mission.id}
          onConfirm={onConfirm}
          onUpdate={onUpdate}
          proposal={planState.draft.proposal}
        />
      )}
    </section>
  )
}

function PlanEditor({
  copy,
  missionID,
  onConfirm,
  onUpdate,
  proposal: initialProposal
}: {
  copy: Copy
  missionID: string
  onConfirm: (missionID: string) => Promise<PlanVersion>
  onUpdate: (missionID: string, proposal: PlanProposal) => Promise<PlanDraft>
  proposal: PlanProposal
}): React.JSX.Element {
  const [proposal, setProposal] = useState(initialProposal)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const save = async (): Promise<void> => {
    setBusy(true)
    setError('')
    try {
      await onUpdate(missionID, proposal)
    } catch {
      setError(copy.planFailed)
      throw new Error(copy.planFailed)
    } finally {
      setBusy(false)
    }
  }

  const confirm = async (): Promise<void> => {
    setBusy(true)
    setError('')
    try {
      await onUpdate(missionID, proposal)
      await onConfirm(missionID)
    } catch {
      setError(copy.planFailed)
    } finally {
      setBusy(false)
    }
  }

  const updateStage = (
    stageIndex: number,
    patch: Partial<PlanProposal['stages'][number]>
  ): void => {
    setProposal((current) => ({
      ...current,
      stages: current.stages.map((stage, index) =>
        index === stageIndex ? { ...stage, ...patch } : stage
      )
    }))
  }

  const updateTask = (
    stageIndex: number,
    taskIndex: number,
    patch: Partial<PlanProposal['stages'][number]['tasks'][number]>
  ): void => {
    setProposal((current) => ({
      ...current,
      stages: current.stages.map((stage, index) =>
        index === stageIndex
          ? {
              ...stage,
              tasks: stage.tasks.map((task, currentTaskIndex) =>
                currentTaskIndex === taskIndex ? { ...task, ...patch } : task
              )
            }
          : stage
      )
    }))
  }

  return (
    <div className="plan-editor">
      <label>
        <span>{copy.plan}</span>
        <textarea
          onChange={(event) =>
            setProposal((current) => ({ ...current, summary: event.target.value }))
          }
          rows={2}
          value={proposal.summary}
        />
      </label>
      {proposal.stages.map((stage, stageIndex) => (
        <fieldset className="plan-stage" key={stage.id}>
          <legend>{stage.id}</legend>
          <label>
            <span>{copy.stageTitle}</span>
            <input
              onChange={(event) => updateStage(stageIndex, { title: event.target.value })}
              value={stage.title}
            />
          </label>
          <label>
            <span>{copy.stageObjective}</span>
            <textarea
              onChange={(event) =>
                updateStage(stageIndex, { objective: event.target.value })
              }
              rows={2}
              value={stage.objective}
            />
          </label>
          {stage.tasks.map((task, taskIndex) => (
            <div className="plan-task" key={task.id}>
              <code>{task.id}</code>
              <label>
                <span>{copy.taskTitle}</span>
                <input
                  onChange={(event) =>
                    updateTask(stageIndex, taskIndex, { title: event.target.value })
                  }
                  value={task.title}
                />
              </label>
              <label>
                <span>{copy.taskObjective}</span>
                <textarea
                  onChange={(event) =>
                    updateTask(stageIndex, taskIndex, { objective: event.target.value })
                  }
                  rows={2}
                  value={task.objective}
                />
              </label>
              <div className="plan-inline-fields">
                <label>
                  <span>{copy.role}</span>
                  <select
                    onChange={(event) =>
                      updateTask(stageIndex, taskIndex, {
                        role: event.target.value as PlanRole
                      })
                    }
                    value={task.role}
                  >
                    {(
                      ['research', 'design', 'implementation', 'verification', 'review'] as PlanRole[]
                    ).map((role) => (
                      <option key={role} value={role}>{copy.roles[role]}</option>
                    ))}
                  </select>
                </label>
                <label>
                  <span>{copy.dependencies}</span>
                  <input
                    onChange={(event) =>
                      updateTask(stageIndex, taskIndex, {
                        depends_on: event.target.value
                          .split(',')
                          .map((value) => value.trim())
                          .filter(Boolean)
                      })
                    }
                    value={task.depends_on.join(', ')}
                  />
                </label>
              </div>
            </div>
          ))}
        </fieldset>
      ))}
      <div className="acceptance-editor">
        <h3>{copy.acceptancePlan}</h3>
        {proposal.acceptance_plan.checks.map((check, index) => (
          <div className="acceptance-row" key={check.requirement_id}>
            <code>{check.requirement_id}</code>
            <label>
              <span>{copy.verificationMethod}</span>
              <input
                onChange={(event) =>
                  setProposal((current) => ({
                    ...current,
                    acceptance_plan: {
                      ...current.acceptance_plan,
                      checks: current.acceptance_plan.checks.map((item, itemIndex) =>
                        itemIndex === index
                          ? { ...item, verification_method: event.target.value }
                          : item
                      )
                    }
                  }))
                }
                value={check.verification_method}
              />
            </label>
            <label>
              <span>{copy.requiredEvidence}</span>
              <input
                onChange={(event) =>
                  setProposal((current) => ({
                    ...current,
                    acceptance_plan: {
                      ...current.acceptance_plan,
                      checks: current.acceptance_plan.checks.map((item, itemIndex) =>
                        itemIndex === index
                          ? { ...item, required_evidence: event.target.value }
                          : item
                      )
                    }
                  }))
                }
                value={check.required_evidence}
              />
            </label>
          </div>
        ))}
        {proposal.acceptance_plan.gates.map((gate, index) => (
          <div className="gate-row" key={gate.id}>
            <label>
              <span>{gate.final ? copy.finalGate : copy.gates}</span>
              <input
                onChange={(event) =>
                  setProposal((current) => ({
                    ...current,
                    acceptance_plan: {
                      ...current.acceptance_plan,
                      gates: current.acceptance_plan.gates.map((item, itemIndex) =>
                        itemIndex === index ? { ...item, title: event.target.value } : item
                      )
                    }
                  }))
                }
                value={gate.title}
              />
            </label>
            <label>
              <span>{copy.stageTitle}</span>
              <select
                onChange={(event) =>
                  setProposal((current) => ({
                    ...current,
                    acceptance_plan: {
                      ...current.acceptance_plan,
                      gates: current.acceptance_plan.gates.map((item, itemIndex) =>
                        itemIndex === index
                          ? { ...item, after_stage_id: event.target.value }
                          : item
                      )
                    }
                  }))
                }
                value={gate.after_stage_id}
              >
                {proposal.stages.map((stage) => (
                  <option key={stage.id} value={stage.id}>{stage.title}</option>
                ))}
              </select>
            </label>
            <label>
              <span>{copy.approver}</span>
              <input
                onChange={(event) =>
                  setProposal((current) => ({
                    ...current,
                    acceptance_plan: {
                      ...current.acceptance_plan,
                      gates: current.acceptance_plan.gates.map((item, itemIndex) =>
                        itemIndex === index
                          ? { ...item, approver: event.target.value }
                          : item
                      )
                    }
                  }))
                }
                value={gate.approver}
              />
            </label>
          </div>
        ))}
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
      <div className="form-actions">
        <button
          className="secondary-button"
          disabled={busy}
          onClick={() => void save().catch(() => undefined)}
          type="button"
        >
          {copy.savePlan}
        </button>
        <button
          className="primary-button"
          disabled={busy}
          onClick={() => void confirm()}
          type="button"
        >
          {copy.confirmPlan}
        </button>
      </div>
    </div>
  )
}

function SettingsPanel({
  copy,
  onChange,
  runtimeProfiles,
  settings
}: {
  copy: Copy
  onChange: (settings: SettingsSnapshot) => void
  runtimeProfiles: RuntimeProfile[]
  settings: SettingsSnapshot
}): React.JSX.Element {
  return (
    <section className="panel settings-panel">
      <h2>{copy.settingsHeading}</h2>
      <label>
        <span>{copy.defaultAdvisor}</span>
        <select
          aria-label={copy.defaultAdvisor}
          onChange={(event) =>
            onChange({ ...settings, default_advisor_runtime_id: event.target.value })
          }
          value={settings.default_advisor_runtime_id}
        >
          {runtimeProfiles
            .filter((profile) => profile.protocol_family !== 'multica')
            .map((profile) => (
            <option
              disabled={!profile.enabled || !profile.available}
              key={profile.id}
              value={profile.id}
            >
              {profile.display_name} · {
                profile.available ? copy.runtimeAvailable : copy.runtimeUnavailable
              }
            </option>
            ))}
        </select>
      </label>
      <fieldset className="settings-group">
        <legend>{copy.multiCAConnection}</legend>
        <label>
          <span>{copy.multiCABaseURL}</span>
          <input
            defaultValue={settings.multica_base_url ?? ''}
            disabled={settings.multica_mock_enabled}
            onBlur={(event) =>
              onChange({ ...settings, multica_base_url: event.target.value.trim() })
            }
          />
        </label>
        <label>
          <span>{copy.multiCAWorkspace}</span>
          <input
            defaultValue={settings.multica_workspace_slug ?? ''}
            disabled={settings.multica_mock_enabled}
            onBlur={(event) =>
              onChange({
                ...settings,
                multica_workspace_slug: event.target.value.trim()
              })
            }
          />
        </label>
        <label>
          <span>{copy.multiCATokenEnv}</span>
          <input
            defaultValue={settings.multica_token_env ?? 'MULTICA_TOKEN'}
            disabled={settings.multica_mock_enabled}
            onBlur={(event) =>
              onChange({ ...settings, multica_token_env: event.target.value.trim() })
            }
          />
        </label>
        <label className="checkbox-row">
          <input
            checked={settings.multica_mock_enabled ?? false}
            onChange={(event) =>
              onChange({ ...settings, multica_mock_enabled: event.target.checked })
            }
            type="checkbox"
          />
          <span>{copy.multiCADemo}</span>
        </label>
        <p className="settings-hint">{copy.multiCADemoHint}</p>
      </fieldset>
    </section>
  )
}

function DemoPanel({
  copy,
  onLoad,
  onReset,
  onRun,
  scenario
}: {
  copy: Copy
  onLoad?: () => Promise<void>
  onReset?: () => Promise<void>
  onRun?: (missionID: string) => Promise<void>
  scenario?: DemoScenario
}): React.JSX.Element {
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')
  const action = async (name: string, run?: () => Promise<void>): Promise<void> => {
    if (!run) return
    setBusy(name)
    setError('')
    try {
      await run()
    } catch {
      setError(copy.executionFailed)
    } finally {
      setBusy('')
    }
  }
  return (
    <section className="panel demo-panel">
      <div className="panel-title">
        <div>
          <h2>{copy.demoHeading}</h2>
          <span>{copy.demoDescription}</span>
        </div>
        {scenario && (
          <span className="draft-badge">
            {scenario.status === 'completed' ? copy.demoCompleted : copy.demoLoaded}
          </span>
        )}
      </div>
      {scenario && (
        <>
          <p><strong>{copy.demoSource}：</strong>{scenario.source}</p>
          <div className="demo-injections">
            {scenario.injections.map((item) => (
              <span key={item}>
                {copy.injectionLabels[item as keyof typeof copy.injectionLabels] ?? item}
              </span>
            ))}
          </div>
        </>
      )}
      <div className="form-actions">
        <button
          className="secondary-button"
          disabled={busy !== ''}
          onClick={() => void action('load', onLoad)}
          type="button"
        >
          {copy.loadDemo}
        </button>
        {scenario && scenario.status !== 'completed' && (
          <button
            className="primary-button"
            disabled={busy !== ''}
            onClick={() => void action('run', () => onRun?.(scenario.mission_id) ??
              Promise.resolve())}
            type="button"
          >
            {copy.runDemo}
          </button>
        )}
        {scenario && (
          <button
            className="secondary-button"
            disabled={busy !== ''}
            onClick={() => void action('reset', onReset)}
            type="button"
          >
            {copy.resetDemo}
          </button>
        )}
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
    </section>
  )
}

function CompletionReportPanel({
  copy,
  report
}: {
  copy: Copy
  report: CompletionReport
}): React.JSX.Element {
  return (
    <section className="panel completion-report">
      <div className="panel-title">
        <div>
          <h2>{copy.completionReport}</h2>
          <span>
            {report.approval_mode === 'mock'
              ? copy.mockApprovalMode
              : copy.humanApprovalMode}
          </span>
        </div>
        <CheckCircle2 aria-hidden="true" size={18} />
      </div>
      <dl>
        <div>
          <dt>{copy.objectiveResult}</dt>
          <dd>{report.objective_result}</dd>
        </div>
        <div>
          <dt>{copy.planChanges}</dt>
          <dd>{report.plan_changes.join('；') || copy.noRemainingItems}</dd>
        </div>
        <div>
          <dt>{copy.executors}</dt>
          <dd>
            {report.executors.map((item) =>
              `${
                item.type === 'local_cli'
                  ? copy.directCLI
                  : item.type === 'multica_agent'
                    ? copy.multiCAAgent
                    : copy.multiCASquad
              } · ${item.executor_id} · ${
                copy.runOutcomes[item.outcome as keyof typeof copy.runOutcomes] ??
                item.outcome
              }`
            ).join('；')}
          </dd>
        </div>
        <div>
          <dt>{copy.evidenceLabel}</dt>
          <dd>{report.evidence.map((item) => item.summary).join('；')}</dd>
        </div>
        <div>
          <dt>{copy.remainingItems}</dt>
          <dd>{report.remaining_items.join('；') || copy.noRemainingItems}</dd>
        </div>
      </dl>
    </section>
  )
}

function MissionListRow({
  acceptanceState,
  copy,
  executionState,
  mission,
  onOpen,
  planState
}: {
  acceptanceState?: AcceptanceState
  copy: Copy
  executionState?: ExecutionState
  mission: MissionDraft
  onOpen: () => void
  planState?: PlanState
}): React.JSX.Element {
  const tasks = executionState?.tasks ?? []
  const stages = planState?.current_version?.proposal.stages ?? []
  const currentStage =
    stages.find((stage) =>
      tasks.some((task) => task.stage_id === stage.id && task.status !== 'passed')
    ) ?? stages.at(-1)
  const running = tasks.filter((task) =>
    ['running', 'submitted', 'waiting_input'].includes(task.status)
  ).length
  const blocked = tasks.filter((task) =>
    ['blocked', 'failed', 'needs_attention', 'evidence_insufficient', 'unknown']
      .includes(task.status)
  ).length
  const requirements = acceptanceState?.requirements ?? []
  const accepted = requirements.filter((item) => item.satisfied).length

  return (
    <button className="mission-row mission-progress-row" onClick={onOpen} type="button">
      <span className="mission-row-summary">
        <strong>{mission.title}</strong>
        <small>{mission.objective}</small>
      </span>
      <span className="mission-row-progress">
        <small>{copy.currentStage}</small>
        <strong>{currentStage?.title ?? '—'}</strong>
        <span>{copy.activeTasks} {running} · {copy.blockedTasks} {blocked}</span>
      </span>
      <span className="mission-row-progress">
        <small>{copy.acceptanceProgress}</small>
        <strong>{accepted}/{requirements.length}</strong>
      </span>
      <span className="draft-badge">
        {mission.status === 'completed'
          ? copy.completedStatus
          : mission.status === 'planned'
            ? copy.plannedStatus
            : copy.draftStatus}
      </span>
      <ChevronRight aria-hidden="true" size={16} />
    </button>
  )
}

function MetricCard({ label, value }: { label: string; value: string }): React.JSX.Element {
  return (
    <article className="metric-card">
      <span>{label}</span>
      <strong>{value}</strong>
    </article>
  )
}
