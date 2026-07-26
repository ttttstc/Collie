import { expect, test, vi } from 'vitest'

import { KernelClient, KernelSupervisor, type SpawnProcess } from './kernel'

test('Kernel 不可用时启动独立进程并等待就绪', async () => {
  const unref = vi.fn()
  const once = vi.fn()
  const spawnProcess = vi.fn(() => ({ once, unref })) as unknown as SpawnProcess
  const fetch = vi
    .fn()
    .mockRejectedValueOnce(new Error('not running'))
    .mockResolvedValueOnce(
      new Response(JSON.stringify({ status: 'running', version: 'dev' }), {
        status: 200
      })
    )
  const supervisor = new KernelSupervisor({
    client: new KernelClient('http://127.0.0.1:17400', fetch),
    executable: 'C:\\Collie\\collie-kernel.exe',
    dataPath: 'C:\\Collie\\collie.db',
    spawnProcess,
    wait: async () => undefined,
    attempts: 2
  })

  await supervisor.ensureRunning()

  expect(spawnProcess).toHaveBeenCalledWith(
    'C:\\Collie\\collie-kernel.exe',
    ['--listen', '127.0.0.1:17400', '--data', 'C:\\Collie\\collie.db'],
    expect.objectContaining({
      detached: true,
      stdio: 'ignore',
      windowsHide: true
    })
  )
  expect(unref).toHaveBeenCalled()
})

test('Kernel 进程启动失败时返回明确错误', async () => {
  const spawnProcess = vi.fn(() => ({
    once: (_event: string, listener: (error: Error) => void) =>
      listener(new Error('executable missing')),
    unref: vi.fn()
  })) as unknown as SpawnProcess
  const client = new KernelClient(
    'http://127.0.0.1:17400',
    vi.fn().mockRejectedValue(new Error('not running'))
  )
  const supervisor = new KernelSupervisor({
    client,
    executable: 'missing.exe',
    dataPath: 'collie.db',
    spawnProcess,
    wait: async () => undefined,
    attempts: 1
  })

  await expect(supervisor.ensureRunning()).rejects.toThrow('Collie Kernel failed to start')
})

test('仅在用户配置后随桌面端停止 Kernel', async () => {
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          settings: {
            language: 'zh-CN',
            stop_kernel_on_exit: false,
            default_advisor_runtime_id: 'codex-default'
          },
          kernel: { status: 'running', launch_count: 1 }
        }),
        { status: 200 }
      )
    )
    .mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          settings: {
            language: 'zh-CN',
            stop_kernel_on_exit: true,
            default_advisor_runtime_id: 'codex-default'
          },
          kernel: { status: 'running', launch_count: 1 }
        }),
        { status: 200 }
      )
    )
    .mockResolvedValueOnce(
      new Response(JSON.stringify({ status: 'stopping' }), { status: 202 })
    )
  const client = new KernelClient('http://127.0.0.1:17400', fetch)

  await client.stopIfConfigured()
  await client.stopIfConfigured()

  expect(fetch).toHaveBeenCalledTimes(3)
  expect(fetch).toHaveBeenLastCalledWith(
    'http://127.0.0.1:17400/api/shutdown',
    expect.objectContaining({ method: 'POST' })
  )
})

test('桌面客户端启动 Task 并读取统一执行状态', async () => {
  const run = {
    id: 'run-1',
    mission_id: 'mission-1',
    task_id: 'plan-1__task-1',
    binding_id: 'binding-1',
    attempt: 1,
    status: 'submitted',
    progress_summary: '已提交到执行器',
    current_activity: '',
    last_activity_at: '2026-07-27T00:00:00Z',
    session_id: '',
    report: null,
    error: '',
    started_at: '2026-07-27T00:00:00Z'
  }
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(
      new Response(JSON.stringify(run), {
        status: 202,
        headers: { 'Content-Type': 'application/json' }
      })
    )
    .mockResolvedValueOnce(
      new Response(JSON.stringify({ tasks: [], runs: [run] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' }
      })
    )
  const client = new KernelClient('http://127.0.0.1:17400', fetch)

  await client.startTaskRun('plan-1__task-1', { runtime_id: 'codex-default' })
  await client.getExecutionState('mission-1')

  expect(fetch).toHaveBeenNthCalledWith(
    1,
    'http://127.0.0.1:17400/api/tasks/plan-1__task-1/runs',
    expect.objectContaining({
      method: 'POST',
      body: JSON.stringify({ runtime_id: 'codex-default' })
    })
  )
  expect(fetch).toHaveBeenNthCalledWith(
    2,
    'http://127.0.0.1:17400/api/missions/mission-1/execution-state',
    undefined
  )
})

test('桌面客户端发送取消和恢复控制动作', async () => {
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(
      new Response(JSON.stringify({ status: 'cancelled' }), { status: 202 })
    )
    .mockResolvedValueOnce(
      new Response(JSON.stringify({ id: 'run-2', status: 'submitted' }), {
        status: 202,
        headers: { 'Content-Type': 'application/json' }
      })
    )
  const client = new KernelClient('http://127.0.0.1:17400', fetch)

  await client.cancelRun('run-1')
  await client.recoverRun('run-1', {
    mode: 'resume',
    user_input: '目标平台是 Windows'
  })

  expect(fetch).toHaveBeenNthCalledWith(
    1,
    'http://127.0.0.1:17400/api/runs/run-1/cancel',
    { method: 'POST' }
  )
  expect(fetch).toHaveBeenNthCalledWith(
    2,
    'http://127.0.0.1:17400/api/runs/run-1/recover',
    expect.objectContaining({
      method: 'POST',
      body: JSON.stringify({
        mode: 'resume',
        user_input: '目标平台是 Windows'
      })
    })
  )
})
