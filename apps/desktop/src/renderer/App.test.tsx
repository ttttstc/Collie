import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test, vi } from 'vitest'

import { App, type Bootstrap } from './App'

test('用户查看中文控制台并切换到英文', async () => {
  const user = userEvent.setup()
  const updateSettings = vi.fn()
  const bootstrap: Bootstrap = {
    settings: {
      language: 'zh-CN',
      stop_kernel_on_exit: false
    },
    kernel: {
      status: 'running',
      launch_count: 2
    },
    missions: []
  }

  render(
    <App
      initialBootstrap={bootstrap}
      onMissionCreate={vi.fn()}
      onMissionUpdate={vi.fn()}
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
    stop_kernel_on_exit: false
  })

  await user.click(screen.getByRole('checkbox', { name: 'Stop Kernel when desktop exits' }))

  expect(updateSettings).toHaveBeenLastCalledWith({
    language: 'en',
    stop_kernel_on_exit: true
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
        settings: { language: 'zh-CN', stop_kernel_on_exit: false },
        kernel: { status: 'running', launch_count: 1 },
        missions: []
      }}
      onMissionCreate={createMission}
      onMissionUpdate={vi.fn()}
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
        settings: { language: 'zh-CN', stop_kernel_on_exit: false },
        kernel: { status: 'running', launch_count: 2 },
        missions: [original]
      }}
      onMissionCreate={vi.fn()}
      onMissionUpdate={updateMission}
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
