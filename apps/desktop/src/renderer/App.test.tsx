import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test, vi } from 'vitest'

import { App, type Bootstrap } from './App'

test('用户查看中文控制台并切换到英文', async () => {
  const user = userEvent.setup()
  const updateSettings = vi.fn()
  const bootstrap: Bootstrap = {
    settings: {
      language: 'zh-CN',
      stop_kernel_on_exit: false,
      default_advisor_runtime_id: 'codex-default'
    },
    kernel: {
      status: 'running',
      launch_count: 2
    },
    missions: [],
    runtime_profiles: [],
    plan_states: {},
    execution_states: {}
  }

  render(
    <App
      initialBootstrap={bootstrap}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onExecutionStateGet={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onTaskRunStart={vi.fn()}
      onSettingsChange={updateSettings}
    />
  )

  expect(screen.getByRole('heading', { name: '目标交付控制台' })).toBeInTheDocument()
  expect(screen.getByRole('navigation', { name: '主导航' })).toHaveTextContent('需要你处理')
  expect(screen.getByRole('navigation', { name: '主导航' })).toHaveTextContent('我的目标')
  expect(screen.getByText('内核已连接')).toBeInTheDocument()
  expect(screen.getByText('已恢复 2 次启动')).toBeInTheDocument()
  expect(screen.getByText('概览')).toBeInTheDocument()
  expect(screen.getByText('实时')).toBeInTheDocument()
  expect(screen.queryByText('MISSION')).not.toBeInTheDocument()
  expect(screen.queryByText('OVERVIEW')).not.toBeInTheDocument()
  expect(screen.queryByText('LIVE')).not.toBeInTheDocument()
  expect(
    screen.getByRole('checkbox', { name: '退出桌面端时停止内核' })
  ).not.toBeChecked()

  await user.click(screen.getByRole('button', { name: '切换为英文界面' }))

  expect(screen.getByRole('heading', { name: 'Mission Control' })).toBeInTheDocument()
  expect(screen.getByRole('navigation', { name: 'Primary navigation' })).toHaveTextContent('Needs attention')
  expect(updateSettings).toHaveBeenCalledWith({
    language: 'en',
    stop_kernel_on_exit: false,
    default_advisor_runtime_id: 'codex-default'
  })

  await user.click(screen.getByRole('checkbox', { name: 'Stop Kernel when desktop exits' }))

  expect(updateSettings).toHaveBeenLastCalledWith({
    language: 'en',
    stop_kernel_on_exit: true,
    default_advisor_runtime_id: 'codex-default'
  })
})

test('用户创建 Mission 草稿并在概览查看完整内容', async () => {
  const user = userEvent.setup()
  const created = {
    id: 'mission_1',
    title: '发布 Collie MVP',
    objective: '完成桌面端项目执行闭环',
    scope: '本地单用户桌面端',
    constraints: ['默认中文', '人工验收不可绕过'],
    completion_requirements: [
      { id: 'requirement_1', description: '重启后恢复目标' },
      { id: 'requirement_2', description: '最终验收通过' }
    ],
    status: 'draft' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const createMission = vi.fn().mockResolvedValue(created)

  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [],
        runtime_profiles: [],
        plan_states: {},
        execution_states: {}
      }}
      onMissionCreate={createMission}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onExecutionStateGet={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onTaskRunStart={vi.fn()}
      onSettingsChange={vi.fn()}
    />
  )

  await user.click(screen.getByRole('button', { name: '创建目标' }))
  await user.type(screen.getByLabelText('目标名称'), '发布 Collie MVP')
  await user.type(screen.getByLabelText('目标结果'), '完成桌面端项目执行闭环')
  await user.type(screen.getByLabelText('范围'), '本地单用户桌面端')
  await user.type(screen.getByLabelText('约束'), '默认中文{enter}人工验收不可绕过')
  await user.type(screen.getByLabelText('完成要求'), '重启后恢复目标{enter}最终验收通过')
  await user.click(screen.getByRole('button', { name: '保存草稿' }))

  expect(createMission).toHaveBeenCalledWith({
    title: '发布 Collie MVP',
    objective: '完成桌面端项目执行闭环',
    scope: '本地单用户桌面端',
    constraints: ['默认中文', '人工验收不可绕过'],
    completion_requirements: ['重启后恢复目标', '最终验收通过']
  })
  expect(
    screen.getByRole('heading', { name: '发布 Collie MVP' })
  ).toBeInTheDocument()
  expect(screen.getByText('完成桌面端项目执行闭环')).toBeInTheDocument()
  expect(screen.getByText('本地单用户桌面端')).toBeInTheDocument()
  expect(screen.getByText('重启后恢复目标')).toBeInTheDocument()
  expect(screen.getByText('最终验收通过')).toBeInTheDocument()
})

test('用户从目标列表编辑 Mission 草稿', async () => {
  const user = userEvent.setup()
  const original = {
    id: 'mission_1',
    title: '原目标',
    objective: '原目标结果',
    scope: '原范围',
    constraints: ['原约束'],
    completion_requirements: [{ id: 'requirement_1', description: '原完成要求' }],
    status: 'draft' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const updated = {
    ...original,
    title: '更新后的目标',
    objective: '更新后的目标结果',
    updated_at: '2026-07-27T01:00:00Z'
  }
  const updateMission = vi.fn().mockResolvedValue(updated)

  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 2 },
        missions: [original],
        runtime_profiles: [],
        plan_states: {},
        execution_states: {}
      }}
      onMissionCreate={vi.fn()}
      onMissionUpdate={updateMission}
      onPlanConfirm={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onExecutionStateGet={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onTaskRunStart={vi.fn()}
      onSettingsChange={vi.fn()}
    />
  )

  await user.click(screen.getByRole('button', { name: /原目标/ }))
  await user.click(screen.getByRole('button', { name: '编辑草稿' }))
  await user.clear(screen.getByLabelText('目标名称'))
  await user.type(screen.getByLabelText('目标名称'), '更新后的目标')
  await user.clear(screen.getByLabelText('目标结果'))
  await user.type(screen.getByLabelText('目标结果'), '更新后的目标结果')
  await user.click(screen.getByRole('button', { name: '保存草稿' }))

  expect(updateMission).toHaveBeenCalledWith('mission_1', {
    title: '更新后的目标',
    objective: '更新后的目标结果',
    scope: '原范围',
    constraints: ['原约束'],
    completion_requirements: ['原完成要求']
  })
  expect(
    screen.getByRole('heading', { name: '更新后的目标' })
  ).toBeInTheDocument()
})

test('用户选择参谋 Runtime 生成并审阅初始计划', async () => {
  const user = userEvent.setup()
  const mission = {
    id: 'mission_plan',
    title: '交付 Collie MVP',
    objective: '跑通完整项目链路',
    scope: '本地桌面端',
    constraints: ['不得绕过验收'],
    completion_requirements: [
      { id: 'requirement_final', description: '最终验收通过' }
    ],
    status: 'draft' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const draft = {
    id: 'plan_draft_1',
    mission_id: mission.id,
    advisor_runtime_id: 'claude-default',
    status: 'proposed' as const,
    proposal: {
      summary: '先实现，再验证',
      stages: [{
        id: 'stage-1',
        title: '实现阶段',
        objective: '完成桌面能力',
        tasks: [{
          id: 'task-1',
          title: '实现目标工作流',
          objective: '完成创建与恢复',
          role: 'implementation' as const,
          depends_on: []
        }]
      }],
      acceptance_plan: {
        checks: [{
          requirement_id: 'requirement_final',
          verification_method: '运行端到端测试',
          required_evidence: '测试报告'
        }],
        gates: [{
          id: 'gate-final',
          title: '最终验收',
          after_stage_id: 'stage-1',
          approver: '目标负责人',
          final: true
        }]
      }
    },
    created_at: '2026-07-27T00:10:00Z',
    updated_at: '2026-07-27T00:10:00Z'
  }
  const generatePlan = vi.fn().mockResolvedValue(draft)
  const updatePlan = vi.fn().mockResolvedValue(draft)
  const confirmPlan = vi.fn().mockResolvedValue({
    id: 'plan_1',
    mission_id: mission.id,
    version: 1,
    advisor_runtime_id: 'claude-default',
    status: 'published',
    proposal: draft.proposal,
    published_at: '2026-07-27T00:20:00Z'
  })

  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [mission],
        runtime_profiles: [
          {
            id: 'claude-default',
            display_name: 'Claude Code',
            protocol_family: 'claude',
            command_name: 'claude',
            path_override: '',
            fixed_args: [],
            enabled: true,
            available: true,
            diagnostic: ''
          },
          {
            id: 'codex-default',
            display_name: 'Codex CLI',
            protocol_family: 'codex',
            command_name: 'codex',
            path_override: '',
            fixed_args: [],
            enabled: true,
            available: true,
            diagnostic: ''
          }
        ],
        plan_states: {
          [mission.id]: { draft: null, current_version: null }
        },
        execution_states: {}
      }}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={confirmPlan}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onExecutionStateGet={vi.fn().mockResolvedValue({
        tasks: [],
        runs: [],
        interventions: []
      })}
      onPlanGenerate={generatePlan}
      onPlanUpdate={updatePlan}
      onTaskRunStart={vi.fn()}
      onSettingsChange={vi.fn()}
    />
  )

  await user.click(screen.getByRole('button', { name: /交付 Collie MVP/ }))
  await user.selectOptions(screen.getByLabelText('参谋运行时'), 'claude-default')
  await user.click(screen.getByRole('button', { name: '生成初始计划' }))

  expect(generatePlan).toHaveBeenCalledWith(mission.id, 'claude-default')
  expect(screen.getByText('先实现，再验证')).toBeInTheDocument()
  expect(screen.getByRole('textbox', { name: '阶段名称' })).toHaveValue('实现阶段')
  expect(screen.getByRole('textbox', { name: '任务名称' })).toHaveValue('实现目标工作流')
  expect(screen.getByRole('textbox', { name: '验证方法' })).toHaveValue('运行端到端测试')
  expect(screen.getByRole('textbox', { name: '最终验收点' })).toHaveValue('最终验收')
  expect(
    screen.getByRole('button', { name: '确认并发布版本 1' })
  ).toBeInTheDocument()

  await user.click(screen.getByRole('button', { name: '确认并发布版本 1' }))

  expect(updatePlan).toHaveBeenCalledWith(mission.id, draft.proposal)
  expect(confirmPlan).toHaveBeenCalledWith(mission.id)
  expect(screen.getByText('已发布计划版本 1')).toBeInTheDocument()
})

test('用户配置默认参谋 Runtime', async () => {
  const user = userEvent.setup()
  const updateSettings = vi.fn()
  const profiles = [
    {
      id: 'claude-default',
      display_name: 'Claude Code',
      protocol_family: 'claude' as const,
      command_name: 'claude',
      path_override: '',
      fixed_args: [],
      enabled: true,
      available: true,
      diagnostic: ''
    },
    {
      id: 'codex-default',
      display_name: 'Codex CLI',
      protocol_family: 'codex' as const,
      command_name: 'codex',
      path_override: '',
      fixed_args: [],
      enabled: true,
      available: true,
      diagnostic: ''
    }
  ]

  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [],
        runtime_profiles: profiles,
        plan_states: {},
        execution_states: {}
      }}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onExecutionStateGet={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onTaskRunStart={vi.fn()}
      onSettingsChange={updateSettings}
    />
  )

  await user.click(screen.getByRole('button', { name: '设置与集成' }))
  await user.selectOptions(
    screen.getByRole('combobox', { name: '默认参谋运行时' }),
    'claude-default'
  )

  expect(updateSettings).toHaveBeenCalledWith({
    language: 'zh-CN',
    stop_kernel_on_exit: false,
    default_advisor_runtime_id: 'claude-default'
  })
})

test('用户用单 Agent CLI 执行 Task 并停在待验证状态', async () => {
  const user = userEvent.setup()
  const mission = {
    id: 'mission_execute',
    title: '交付桌面闭环',
    objective: '执行一个真实任务',
    scope: '本地工作区',
    constraints: ['不得绕过验收'],
    completion_requirements: [
      { id: 'requirement_final', description: '提供测试证据' }
    ],
    status: 'planned' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const proposal = {
    summary: '执行后验证',
    stages: [{
      id: 'stage-1',
      title: '实现',
      objective: '完成能力',
      tasks: [{
        id: 'task-1',
        title: '实现执行链路',
        objective: '完成直接 CLI 执行',
        role: 'implementation' as const,
        depends_on: []
      }]
    }],
    acceptance_plan: {
      checks: [{
        requirement_id: 'requirement_final',
        verification_method: '运行测试',
        required_evidence: '测试报告'
      }],
      gates: [{
        id: 'gate-final',
        title: '最终验收',
        after_stage_id: 'stage-1',
        approver: '目标负责人',
        final: true
      }]
    }
  }
  const readyTask = {
    id: 'task-1',
    mission_id: mission.id,
    plan_id: 'plan-1',
    plan_version: 1,
    stage_id: 'stage-1',
    title: '实现执行链路',
    objective: '完成直接 CLI 执行',
    role: 'implementation' as const,
    depends_on: [],
    status: 'ready',
    revision: 1
  }
  const updateWorkpad = vi.fn().mockImplementation(
    async (taskID: string, workpad: Record<string, unknown>) => ({
      task_id: taskID,
      ...workpad,
      source_run_id: '',
      source_binding_id: '',
      revision: 2,
      updated_at: '2026-07-27T00:00:30Z'
    })
  )
  const startTaskRun = vi.fn().mockResolvedValue({
    id: 'run-1',
    mission_id: mission.id,
    task_id: readyTask.id,
    binding_id: 'binding-1',
    attempt: 1,
    status: 'submitted',
    progress_summary: '已提交到执行器',
    current_activity: '',
    last_activity_at: '2026-07-27T00:01:00Z',
    session_id: '',
    report: null,
    error: '',
    started_at: '2026-07-27T00:01:00Z'
  })
  const getExecutionState = vi.fn().mockResolvedValue({
    tasks: [{ ...readyTask, status: 'verifying' }],
    runs: [{
      ...(await startTaskRun()),
      status: 'succeeded',
      progress_summary: '实现与测试已完成',
      current_activity: '整理交接信息',
      session_id: 'session-1',
      report: {
        schema_version: '1.0',
        outcome: 'completed',
        summary: '执行链路已完成并通过目标测试',
        completed_work: ['实现执行链路'],
        remaining_work: [],
        artifacts: [],
        verification_results: [],
        evidence: [],
        issues: [],
        deviations: [],
        unresolved_questions: [],
        next_steps: ['等待控制面验证'],
        handoff_summary: '请验证测试结果'
      }
    }],
    interventions: []
  })
  startTaskRun.mockClear()

  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [mission],
        runtime_profiles: [{
          id: 'codex-default',
          display_name: 'Codex CLI',
          protocol_family: 'codex',
          command_name: 'codex',
          path_override: '',
          fixed_args: [],
          enabled: true,
          available: true,
          diagnostic: ''
        }],
        plan_states: {
          [mission.id]: {
            draft: null,
            current_version: {
              id: 'plan-1',
              mission_id: mission.id,
              version: 1,
              advisor_runtime_id: 'codex-default',
              status: 'published',
              proposal,
              published_at: '2026-07-27T00:00:00Z'
            }
          }
        },
        execution_states: {
          [mission.id]: {
            tasks: [readyTask],
            runs: [],
            interventions: [],
            workpads: [{
              task_id: readyTask.id,
              steps: ['完成数据层'],
              verification_progress: [],
              notes: [],
              confusions: [],
              handoff_summary: '',
              source_run_id: '',
              source_binding_id: '',
              revision: 1,
              updated_at: '2026-07-27T00:00:00Z'
            }],
            bindings: []
          }
        }
      }}
      onExecutionStateGet={getExecutionState}
      onExecutionWorkpadUpdate={updateWorkpad}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onSettingsChange={vi.fn()}
      onTaskRunStart={startTaskRun}
    />
  )

  await user.click(screen.getByRole('button', { name: /交付桌面闭环/ }))
  await user.click(screen.getByText('执行工作台'))
  await user.type(screen.getByRole('textbox', { name: '说明' }), '保持最小实现')
  await user.click(screen.getByRole('button', { name: '保存工作台' }))
  expect(updateWorkpad).toHaveBeenCalledWith(
    readyTask.id,
    expect.objectContaining({
      steps: ['完成数据层'],
      notes: ['保持最小实现']
    })
  )
  await user.click(screen.getByRole('button', { name: '开始执行' }))

  expect(startTaskRun).toHaveBeenCalledWith('task-1', {
    runtime_id: 'codex-default'
  })
  expect((await screen.findAllByText('待验证')).length).toBeGreaterThan(0)
  expect(screen.getByText('执行链路已完成并通过目标测试')).toBeInTheDocument()
  expect(screen.queryAllByText('已通过')).toHaveLength(0)
})

test('用户选择 MultiCA 小队执行 Task 且完成后停在待验证状态', async () => {
  const user = userEvent.setup()
  const mission = {
    id: 'mission-multica',
    title: '通过 MultiCA 交付',
    objective: '验证外部执行',
    scope: '一个任务',
    constraints: [],
    completion_requirements: [{ id: 'requirement-1', description: '报告可验证' }],
    status: 'planned' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const task = {
    id: 'task-multica',
    mission_id: mission.id,
    plan_id: 'plan-1',
    plan_version: 1,
    stage_id: 'stage-1',
    title: '实现外部适配',
    objective: '通过小队执行',
    role: 'implementation' as const,
    depends_on: [],
    status: 'ready',
    revision: 1
  }
  const proposal = {
    summary: '外部执行',
    stages: [{
      id: 'stage-1',
      title: '实现',
      objective: '完成适配',
      tasks: [{
        id: task.id,
        title: task.title,
        objective: task.objective,
        role: task.role,
        depends_on: []
      }]
    }],
    acceptance_plan: {
      checks: [{
        requirement_id: 'requirement-1',
        verification_method: '检查报告',
        required_evidence: '执行报告'
      }],
      gates: [{
        id: 'gate-final',
        title: '最终验收',
        after_stage_id: 'stage-1',
        approver: '负责人',
        final: true
      }]
    }
  }
  const startTaskRun = vi.fn().mockResolvedValue({
    id: 'run-multica',
    mission_id: mission.id,
    task_id: task.id,
    binding_id: 'binding-multica',
    executor_type: 'multica_squad',
    executor_id: 'squad-1',
    attempt: 1,
    status: 'submitted',
    progress_summary: '已提交到 MultiCA',
    current_activity: '',
    last_activity_at: '2026-07-27T00:01:00Z',
    session_id: '',
    report: null,
    error: '',
    started_at: '2026-07-27T00:01:00Z'
  })
  const getExecutionState = vi.fn().mockResolvedValue({
    tasks: [{ ...task, status: 'verifying' }],
    runs: [{
      ...(await startTaskRun()),
      status: 'succeeded',
      external_task_id: 'external-task-1',
      external_issue_id: 'external-issue-1',
      report: {
        schema_version: '1.0',
        outcome: 'completed',
        summary: '小队执行完成',
        completed_work: ['实现外部适配'],
        remaining_work: [],
        artifacts: [],
        verification_results: [],
        evidence: [],
        issues: [],
        deviations: [],
        unresolved_questions: [],
        next_steps: ['进入控制面验证'],
        handoff_summary: '等待验证'
      }
    }],
    interventions: []
  })
  startTaskRun.mockClear()

  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [mission],
        runtime_profiles: [],
        execution_resources: [{
          id: 'squad-1',
          type: 'multica_squad',
          display_name: '交付小队',
          available: true
        }],
        plan_states: {
          [mission.id]: {
            draft: null,
            current_version: {
              id: 'plan-1',
              mission_id: mission.id,
              version: 1,
              advisor_runtime_id: 'codex-default',
              status: 'published',
              proposal,
              published_at: '2026-07-27T00:00:00Z'
            }
          }
        },
        execution_states: {
          [mission.id]: { tasks: [task], runs: [], interventions: [] }
        }
      }}
      onExecutionStateGet={getExecutionState}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onSettingsChange={vi.fn()}
      onTaskRunStart={startTaskRun}
    />
  )

  await user.click(screen.getByRole('button', { name: /通过 MultiCA 交付/ }))
  await user.click(screen.getByRole('button', { name: '开始执行' }))

  expect(startTaskRun).toHaveBeenCalledWith(task.id, {
    executor_type: 'multica_squad',
    executor_id: 'squad-1'
  })
  expect((await screen.findAllByText('待验证')).length).toBeGreaterThan(0)
  expect(screen.queryAllByText('已通过')).toHaveLength(0)
})

test('用户可在设置中启用显式演示连接并刷新执行资源', async () => {
  const user = userEvent.setup()
  const updateSettings = vi.fn().mockResolvedValue(undefined)
  const listResources = vi.fn().mockResolvedValue([{
    id: 'mock-agent',
    type: 'multica_agent',
    display_name: '演示智能体',
    available: true
  }])
  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default',
          multica_mock_enabled: false
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [],
        runtime_profiles: [],
        execution_resources: [],
        plan_states: {},
        execution_states: {}
      }}
      onExecutionResourcesGet={listResources}
      onExecutionStateGet={vi.fn()}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onSettingsChange={updateSettings}
      onTaskRunStart={vi.fn()}
    />
  )

  await user.click(screen.getByRole('button', { name: '设置与集成' }))
  await user.click(screen.getByRole('checkbox', { name: '启用演示连接' }))

  expect(updateSettings).toHaveBeenCalledWith(expect.objectContaining({
    multica_mock_enabled: true
  }))
  await waitFor(() => expect(listResources).toHaveBeenCalled())
  expect(screen.getByText(/清晰标记、可重置/)).toBeInTheDocument()
})

test('用户在统一干预中心补充输入并恢复原会话', async () => {
  const user = userEvent.setup()
  const mission = {
    id: 'mission-intervention',
    title: '恢复受阻任务',
    objective: '完成执行恢复',
    scope: '本地任务',
    constraints: [],
    completion_requirements: [{ id: 'requirement-1', description: '恢复成功' }],
    status: 'planned' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const task = {
    id: 'plan-1__task-1',
    mission_id: mission.id,
    plan_id: 'plan-1',
    plan_version: 1,
    stage_id: 'stage-1',
    title: '修复构建',
    objective: '解决构建失败',
    role: 'implementation' as const,
    depends_on: [],
    status: 'needs_attention',
    revision: 1
  }
  const failedRun = {
    id: 'run-1',
    mission_id: mission.id,
    task_id: task.id,
    binding_id: 'binding-1',
    attempt: 1,
    status: 'failed',
    progress_summary: '构建失败',
    current_activity: '',
    last_activity_at: '2026-07-27T00:01:00Z',
    session_id: 'session-1',
    report: null,
    error: '缺少目标平台',
    started_at: '2026-07-27T00:00:00Z'
  }
  const intervention = {
    id: 'intervention-1',
    mission_id: mission.id,
    task_id: task.id,
    run_id: failedRun.id,
    kind: 'run_failed',
    status: 'open' as const,
    detail: '缺少目标平台',
    created_at: '2026-07-27T00:01:00Z'
  }
  const recoverRun = vi.fn().mockResolvedValue({
    ...failedRun,
    id: 'run-2',
    attempt: 2,
    status: 'submitted'
  })
  const getExecutionState = vi.fn().mockResolvedValue({
    tasks: [{ ...task, status: 'verifying' }],
    runs: [
      failedRun,
      {
        ...failedRun,
        id: 'run-2',
        attempt: 2,
        status: 'succeeded',
        error: '',
        progress_summary: '恢复完成'
      }
    ],
    interventions: [{ ...intervention, status: 'resolved' }]
  })

  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [mission],
        runtime_profiles: [],
        plan_states: {},
        execution_states: {
          [mission.id]: {
            tasks: [task],
            runs: [failedRun],
            interventions: [intervention]
          }
        }
      }}
      onExecutionStateGet={getExecutionState}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={recoverRun}
      onSettingsChange={vi.fn()}
      onTaskRunStart={vi.fn()}
    />
  )

  await user.click(screen.getByRole('button', { name: /需要你处理/ }))
  expect(screen.getByText('执行失败')).toBeInTheDocument()
  await user.type(
    screen.getByRole('textbox', { name: '修复构建 · 补充输入' }),
    '目标平台是 Windows'
  )
  await user.click(screen.getByRole('button', { name: '恢复原会话' }))

  expect(recoverRun).toHaveBeenCalledWith('run-1', {
    mode: 'resume',
    user_input: '目标平台是 Windows'
  })
  expect(await screen.findByText('当前没有待处理事项。')).toBeInTheDocument()
})

test('用户补充证据后通过显式模拟里程碑审批', async () => {
  const user = userEvent.setup()
  const mission = {
    id: 'mission-acceptance',
    title: '验收 MVP',
    objective: '完成证据闭环',
    scope: '桌面端',
    constraints: [],
    completion_requirements: [{ id: 'requirement-1', description: '目标测试通过' }],
    status: 'planned' as const,
    data_origin: 'mock_bootstrap' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const task = {
    id: 'plan-1__task-1',
    mission_id: mission.id,
    plan_id: 'plan-1',
    plan_version: 1,
    stage_id: 'stage-1',
    title: '完成实现',
    objective: '交付能力',
    role: 'implementation' as const,
    depends_on: [],
    status: 'verifying',
    revision: 1
  }
  const gate = {
    id: 'plan-1__gate-1',
    mission_id: mission.id,
    plan_id: 'plan-1',
    plan_version: 1,
    title: '最终验收',
    after_stage_id: 'stage-1',
    approver: '目标负责人',
    final: true,
    status: 'awaiting_approval' as const,
    updated_at: '2026-07-27T00:00:00Z'
  }
  const evidence = {
    id: 'evidence-1',
    mission_id: mission.id,
    task_id: task.id,
    run_id: '',
    requirement_id: 'requirement-1',
    source_type: 'test_result',
    external_uri: 'demo://tests/target',
    external_ref: '',
    summary: '注入演示测试证据',
    validation_status: 'verified' as const,
    snapshot: {},
    collected_at: '2026-07-27T00:00:00Z'
  }
  const satisfiedState = {
    requirements: [{
      requirement: mission.completion_requirements[0],
      verification_method: '运行目标测试',
      required_evidence: '测试结果',
      evidence: [evidence],
      satisfied: true,
      gap: ''
    }],
    gates: [gate],
    decisions: []
  }
  const getAcceptanceState = vi.fn()
    .mockResolvedValueOnce(satisfiedState)
    .mockResolvedValueOnce({
      ...satisfiedState,
      gates: [{ ...gate, status: 'passed' }],
      decisions: [{
        id: 'decision-1',
        gate_id: gate.id,
        decision: 'approved',
        note: '',
        actor: '演示审批器',
        mock: true,
        decided_at: '2026-07-27T00:01:00Z'
      }]
    })
  const addEvidence = vi.fn().mockResolvedValue(evidence)
  const decideGate = vi.fn().mockResolvedValue(undefined)
  const executionState = { tasks: [task], runs: [], interventions: [] }

  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [mission],
        runtime_profiles: [],
        plan_states: {
          [mission.id]: {
            draft: null,
            current_version: {
              id: 'plan-1',
              mission_id: mission.id,
              version: 1,
              advisor_runtime_id: 'codex-default',
              status: 'published',
              proposal: {
                summary: '交付',
                stages: [{
                  id: 'stage-1',
                  title: '交付阶段',
                  objective: '完成实现与验证',
                  tasks: [{
                    id: 'task-1',
                    title: '完成实现',
                    objective: '交付能力',
                    role: 'implementation',
                    depends_on: []
                  }]
                }],
                acceptance_plan: {
                  checks: [{
                    requirement_id: 'requirement-1',
                    verification_method: '运行目标测试',
                    required_evidence: '测试结果'
                  }],
                  gates: [{
                    id: 'gate-1',
                    title: '最终验收',
                    after_stage_id: 'stage-1',
                    approver: '目标负责人',
                    final: true
                  }]
                }
              },
              published_at: '2026-07-27T00:00:00Z'
            }
          }
        },
        execution_states: { [mission.id]: executionState },
        acceptance_states: {
          [mission.id]: {
            requirements: [{
              requirement: mission.completion_requirements[0],
              verification_method: '运行目标测试',
              required_evidence: '测试结果',
              evidence: [],
              satisfied: false,
              gap: '尚无已验证证据'
            }],
            gates: [{ ...gate, status: 'pending' }],
            decisions: []
          }
        }
      }}
      onAcceptanceStateGet={getAcceptanceState}
      onEvidenceAdd={addEvidence}
      onExecutionStateGet={vi.fn().mockResolvedValue(executionState)}
      onGateDecide={decideGate}
      onGitHubEvidenceImport={vi.fn()}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onSettingsChange={vi.fn()}
      onTaskRunStart={vi.fn()}
    />
  )

  await user.click(screen.getByRole('button', { name: /验收 MVP/ }))
  expect(screen.getByRole('heading', { name: '阶段视图' })).toBeInTheDocument()
  expect(screen.getAllByText('交付阶段').length).toBeGreaterThan(0)
  await user.click(screen.getByRole('button', { name: '任务地图' }))
  expect(screen.getByText('验证节点')).toBeInTheDocument()
  expect(screen.getAllByText('最终验收').length).toBeGreaterThan(1)
  expect(screen.getAllByText('证据缺口').length).toBeGreaterThan(0)
  await user.click(screen.getByRole('button', { name: '注入演示测试证据' }))
  expect(addEvidence).toHaveBeenCalledWith(mission.id, expect.objectContaining({
    task_id: task.id,
    requirement_id: 'requirement-1',
    validation_status: 'verified'
  }))
  expect((await screen.findAllByText(/等待人工审批/)).length).toBeGreaterThan(0)
  await user.click(screen.getByRole('button', { name: '聚焦待确认' }))
  expect(screen.getAllByText('最终验收').length).toBeGreaterThan(0)
  await user.click(screen.getByRole('button', { name: '批准' }))
  expect(decideGate).toHaveBeenCalledWith(gate.id, {
    decision: 'approved',
    note: '',
    actor: '演示审批器',
    mock: true
  })
  expect(await screen.findByText(/已通过 · 目标负责人/)).toBeInTheDocument()
})

test('Mission 首页从权威快照展示阶段与实时计数', () => {
  const mission = {
    id: 'mission-dashboard',
    title: '推进桌面 MVP',
    objective: '完成真实交付',
    scope: '桌面端',
    constraints: [],
    completion_requirements: [{ id: 'requirement-1', description: '验收通过' }],
    status: 'planned' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const task = {
    id: 'plan-dashboard__task-1',
    mission_id: mission.id,
    plan_id: 'plan-dashboard',
    plan_version: 1,
    stage_id: 'stage-delivery',
    title: '执行交付',
    objective: '完成实现',
    role: 'implementation' as const,
    depends_on: [],
    status: 'running',
    revision: 1
  }
  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [mission],
        runtime_profiles: [],
        plan_states: {
          [mission.id]: {
            draft: null,
            current_version: {
              id: 'plan-dashboard',
              mission_id: mission.id,
              version: 1,
              advisor_runtime_id: 'codex-default',
              status: 'published',
              proposal: {
                summary: '交付',
                stages: [{
                  id: 'stage-delivery',
                  title: '实现阶段',
                  objective: '完成实现',
                  tasks: [{
                    id: 'task-1',
                    title: '执行交付',
                    objective: '完成实现',
                    role: 'implementation',
                    depends_on: []
                  }]
                }],
                acceptance_plan: { checks: [], gates: [] }
              },
              published_at: '2026-07-27T00:00:00Z'
            }
          }
        },
        execution_states: {
          [mission.id]: { tasks: [task], runs: [], interventions: [] }
        },
        acceptance_states: {
          [mission.id]: {
            requirements: [{
              requirement: mission.completion_requirements[0],
              verification_method: '人工验收',
              required_evidence: '验收记录',
              evidence: [],
              satisfied: true,
              gap: ''
            }],
            gates: [{
              id: 'gate-dashboard',
              mission_id: mission.id,
              plan_id: 'plan-dashboard',
              plan_version: 1,
              title: '最终验收',
              after_stage_id: 'stage-delivery',
              approver: '负责人',
              final: true,
              status: 'awaiting_approval',
              updated_at: '2026-07-27T00:00:00Z'
            }],
            decisions: []
          }
        }
      }}
      onExecutionStateGet={vi.fn()}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onSettingsChange={vi.fn()}
      onTaskRunStart={vi.fn()}
    />
  )

  expect(screen.getByText('执行中目标').parentElement).toHaveTextContent('1')
  expect(screen.getByText('待验收节点').parentElement).toHaveTextContent('1')
  const missionRow = screen.getByRole('button', { name: /推进桌面 MVP/ })
  expect(missionRow).toHaveTextContent('实现阶段')
  expect(missionRow).toHaveTextContent('执行中任务 1')
  expect(missionRow).toHaveTextContent('验收进度1/1')
})

test('用户审阅 Change Proposal 后人工发布计划版本 2', async () => {
  const user = userEvent.setup()
  const mission = {
    id: 'mission-change',
    title: '调整交付计划',
    objective: '处理执行偏差',
    scope: '桌面端',
    constraints: [],
    completion_requirements: [{ id: 'requirement-change', description: '回归通过' }],
    status: 'planned' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const planProposal = {
    summary: '保留实现并重新验证',
    stages: [{
      id: 'stage-change',
      title: '修正阶段',
      objective: '处理偏差',
      tasks: [{
        id: 'task-change',
        title: '修正实现',
        objective: '修复偏差',
        role: 'implementation' as const,
        depends_on: []
      }]
    }],
    acceptance_plan: {
      checks: [{
        requirement_id: 'requirement-change',
        verification_method: '运行回归测试',
        required_evidence: '测试报告'
      }],
      gates: [{
        id: 'gate-change',
        title: '最终验收',
        after_stage_id: 'stage-change',
        approver: '负责人',
        final: true
      }]
    }
  }
  const version1 = {
    id: 'plan-change-v1',
    mission_id: mission.id,
    version: 1,
    advisor_runtime_id: 'codex-default',
    status: 'published' as const,
    proposal: planProposal,
    published_at: '2026-07-27T00:00:00Z'
  }
  const version2 = {
    ...version1,
    id: 'plan-change-v2',
    version: 2,
    published_at: '2026-07-27T00:02:00Z'
  }
  const task = {
    id: 'plan-change-v1__task-change',
    mission_id: mission.id,
    plan_id: version1.id,
    plan_version: 1,
    stage_id: 'stage-change',
    title: '修正实现',
    objective: '修复偏差',
    role: 'implementation' as const,
    depends_on: [],
    status: 'verifying',
    revision: 1
  }
  const proposal = {
    id: 'change-1',
    mission_id: mission.id,
    base_plan_id: version1.id,
    base_plan_version: 1,
    advisor_runtime_id: 'codex-default',
    reason: '回归测试发现兼容性偏差',
    document: {
      summary: '保留实现并重新验证',
      level: 'local' as const,
      proposed_plan: planProposal,
      task_changes: [{
        existing_task_id: task.id,
        proposed_task_id: 'task-change',
        action: 'unchanged' as const,
        reason: '实现目标不变',
        rework: '补充回归测试'
      }],
      evidence_changes: [{
        evidence_id: 'evidence-change',
        status: 'reverify' as const,
        reason: '新版本需要复验'
      }],
      requirement_impact: '完成要求不变，旧证据待复验',
      suggested_action: '确认后发布版本 2'
    },
    approval_status: 'proposed' as const,
    approved_by: '',
    created_at: '2026-07-27T00:01:00Z',
    decided_at: ''
  }
  const generate = vi.fn().mockResolvedValue(proposal)
  const decide = vi.fn().mockResolvedValue(version2)
  const getChangeState = vi.fn()
    .mockResolvedValueOnce({ proposals: [proposal], relations: [] })
    .mockResolvedValueOnce({
      proposals: [{
        ...proposal,
        approval_status: 'approved',
        approved_by: '目标负责人',
        decided_at: '2026-07-27T00:02:00Z'
      }],
      relations: []
    })
  const executionState = { tasks: [task], runs: [], interventions: [] }

  render(
    <App
      initialBootstrap={{
        settings: {
          language: 'zh-CN',
          stop_kernel_on_exit: false,
          default_advisor_runtime_id: 'codex-default'
        },
        kernel: { status: 'running', launch_count: 1 },
        missions: [mission],
        runtime_profiles: [{
          id: 'codex-default',
          display_name: 'Codex 命令行',
          protocol_family: 'codex',
          command_name: 'codex',
          path_override: '',
          fixed_args: [],
          enabled: true,
          available: true,
          diagnostic: ''
        }],
        plan_states: { [mission.id]: { draft: null, current_version: version1 } },
        execution_states: { [mission.id]: executionState },
        acceptance_states: {
          [mission.id]: { requirements: [], gates: [], decisions: [] }
        },
        change_states: { [mission.id]: { proposals: [], relations: [] } }
      }}
      onAcceptanceStateGet={vi.fn().mockResolvedValue({
        requirements: [], gates: [], decisions: []
      })}
      onChangeProposalDecide={decide}
      onChangeProposalGenerate={generate}
      onChangeStateGet={getChangeState}
      onExecutionStateGet={vi.fn().mockResolvedValue({
        ...executionState,
        tasks: [{ ...task, plan_id: version2.id, plan_version: 2, revision: 2 }]
      })}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onSettingsChange={vi.fn()}
      onTaskRunStart={vi.fn()}
    />
  )

  await user.click(screen.getByRole('button', { name: /调整交付计划/ }))
  await user.type(screen.getByLabelText('执行偏差'), '回归测试发现兼容性偏差')
  await user.click(screen.getByRole('button', { name: '生成变更提案' }))
  expect(generate).toHaveBeenCalledWith(
    mission.id, '回归测试发现兼容性偏差', 'codex-default'
  )
  expect(await screen.findByText(/旧证据待复验/)).toBeInTheDocument()
  expect(screen.getByText('待复验')).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '确认并发布新版本' }))
  expect(decide).toHaveBeenCalledWith('change-1', 'approved', '目标负责人')
  expect(await screen.findByText('已批准')).toBeInTheDocument()
  expect(screen.getByText('已发布计划版本 2')).toBeInTheDocument()
})

test('用户加载隔离演示数据并自动跑通到完成报告', async () => {
  const user = userEvent.setup()
  const mission = {
    id: 'mission-demo',
    title: 'Collie 桌面端 MVP 演示',
    objective: '跑通完整交付链路',
    scope: '可重置演示',
    constraints: ['不得进入正式数据'],
    completion_requirements: [
      { id: 'requirement-demo', description: '完整链路通过' }
    ],
    status: 'planned' as const,
    data_origin: 'mock_bootstrap' as const,
    created_at: '2026-07-27T00:00:00Z',
    updated_at: '2026-07-27T00:00:00Z'
  }
  const proposal = {
    summary: '双执行器交付',
    stages: [{
      id: 'delivery',
      title: '交付与验证',
      objective: '完成交付',
      tasks: [{
        id: 'direct-cli',
        title: '直接 CLI 实现',
        objective: '完成实现',
        role: 'implementation' as const,
        depends_on: []
      }]
    }],
    acceptance_plan: {
      checks: [{
        requirement_id: 'requirement-demo',
        verification_method: '运行测试',
        required_evidence: '测试结果'
      }],
      gates: [{
        id: 'final',
        title: '最终人工验收',
        after_stage_id: 'delivery',
        approver: '目标负责人',
        final: true
      }]
    }
  }
  const task = {
    id: 'plan-demo__direct-cli',
    mission_id: mission.id,
    plan_id: 'plan-demo',
    plan_version: 1,
    stage_id: 'delivery',
    title: '直接 CLI 实现',
    objective: '完成实现',
    role: 'implementation' as const,
    depends_on: [],
    status: 'needs_attention',
    revision: 1
  }
  const scenario = {
    id: 'demo-1',
    mission_id: mission.id,
    source: 'collie-mvp-e2e-v1',
    status: 'awaiting_change_approval' as const,
    injections: [
      'runtime_profile', 'cli_availability', 'multica_connection',
      'mission_input', 'evidence', 'user_input', 'approval'
    ],
    loaded_at: '2026-07-27T00:00:00Z'
  }
  const planState = {
    draft: null,
    current_version: {
      id: 'plan-demo',
      mission_id: mission.id,
      version: 1,
      advisor_runtime_id: 'codex-default',
      status: 'published' as const,
      proposal,
      published_at: '2026-07-27T00:00:00Z'
    }
  }
  const loaded = {
    settings: {
      language: 'zh-CN' as const,
      stop_kernel_on_exit: false,
      default_advisor_runtime_id: 'codex-default'
    },
    kernel: { status: 'running', launch_count: 1 },
    missions: [mission],
    runtime_profiles: [],
    execution_resources: [],
    plan_states: { [mission.id]: planState },
    execution_states: {
      [mission.id]: {
        tasks: [task],
        runs: [],
        interventions: [{
          id: 'intervention-demo',
          mission_id: mission.id,
          task_id: task.id,
          run_id: 'run-demo',
          kind: 'run_failed',
          status: 'open' as const,
          detail: '流水线证据缺失',
          created_at: '2026-07-27T00:00:00Z'
        }]
      }
    },
    acceptance_states: {
      [mission.id]: { requirements: [], gates: [], decisions: [] }
    },
    change_states: {
      [mission.id]: { proposals: [], relations: [] }
    },
    completion_reports: {},
    demo_scenarios: [scenario]
  }
  const report = {
    mission_id: mission.id,
    objective_result: '所有完成要求、有效证据与最终验收均已满足',
    plan_changes: ['增加 MultiCA 复验'],
    executors: [{
      type: 'local_cli' as const,
      executor_id: 'codex-default',
      run_id: 'run-demo',
      outcome: 'succeeded'
    }],
    evidence: [],
    remaining_items: [],
    approval_mode: 'mock' as const,
    generated_at: '2026-07-27T00:02:00Z'
  }
  const completed = {
    ...loaded,
    missions: [{ ...mission, status: 'completed' as const }],
    execution_states: {
      [mission.id]: {
        tasks: [{ ...task, status: 'passed' }],
        runs: [],
        interventions: []
      }
    },
    completion_reports: { [mission.id]: report },
    demo_scenarios: [{ ...scenario, status: 'completed' as const, report }]
  }
  const loadDemo = vi.fn().mockResolvedValue(loaded)
  const runDemo = vi.fn().mockResolvedValue(completed)

  render(
    <App
      initialBootstrap={{
        ...loaded,
        missions: [],
        plan_states: {},
        execution_states: {},
        acceptance_states: {},
        change_states: {},
        demo_scenarios: []
      }}
      onDemoLoad={loadDemo}
      onDemoRun={runDemo}
      onExecutionStateGet={vi.fn()}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
      onPlanConfirm={vi.fn()}
      onPlanGenerate={vi.fn()}
      onPlanUpdate={vi.fn()}
      onRunCancel={vi.fn()}
      onRunRecover={vi.fn()}
      onSettingsChange={vi.fn()}
      onTaskRunStart={vi.fn()}
    />
  )

  await user.click(screen.getByRole('button', { name: '加载演示数据' }))
  expect(await screen.findByText('已停在计划变更确认前')).toBeInTheDocument()
  expect(screen.getByText('collie-mvp-e2e-v1')).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '自动跑通剩余流程' }))
  expect(runDemo).toHaveBeenCalledWith(mission.id)
  expect(await screen.findByText('演示流程已完成')).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: /Collie 桌面端 MVP 演示/ }))
  expect(screen.getByRole('heading', { name: '完成报告' })).toBeInTheDocument()
  expect(screen.getByText('模拟批准')).toBeInTheDocument()
  expect(screen.getByText(/所有完成要求、有效证据/)).toBeInTheDocument()
})
