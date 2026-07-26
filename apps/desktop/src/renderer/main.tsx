import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'

import { App, type Bootstrap, type SettingsSnapshot } from './App'

const fallback: Bootstrap = {
  settings: {
    language: 'zh-CN',
    stop_kernel_on_exit: false
  },
  kernel: {
    status: 'starting',
    launch_count: 0
  }
}

async function start(): Promise<void> {
  const bootstrap = window.collie ? await window.collie.getBootstrap() : fallback
  const updateSettings = async (settings: SettingsSnapshot): Promise<void> => {
    if (window.collie) {
      await window.collie.updateSettings(settings)
    }
  }

  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <App initialBootstrap={bootstrap} onSettingsChange={updateSettings} />
    </StrictMode>
  )
}

void start()
