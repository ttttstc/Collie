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
    }
  }

  render(<App initialBootstrap={bootstrap} onSettingsChange={updateSettings} />)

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
