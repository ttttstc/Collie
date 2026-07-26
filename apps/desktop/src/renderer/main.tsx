import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'

import {
  App,
  type Bootstrap,
  type MissionDraftInput,
  type SettingsSnapshot
} from './App'

const fallback: Bootstrap = {
  settings: {
    language: 'zh-CN',
    stop_kernel_on_exit: false
  },
  kernel: {
    status: 'starting',
    launch_count: 0
  },
  missions: []
}

async function start(): Promise<void> {
  const bootstrap = window.collie ? await window.collie.getBootstrap() : fallback
  const updateSettings = async (settings: SettingsSnapshot): Promise<void> => {
    if (window.collie) {
      await window.collie.updateSettings(settings)
    }
  }
  const createMission = async (input: MissionDraftInput) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.createMission(input)
  }
  const updateMission = async (id: string, input: MissionDraftInput) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.updateMission(id, input)
  }

  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <App
        initialBootstrap={bootstrap}
        onMissionCreate={createMission}
        onMissionUpdate={updateMission}
        onSettingsChange={updateSettings}
      />
    </StrictMode>
  )
}

void start()
