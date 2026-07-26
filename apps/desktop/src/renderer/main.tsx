import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'

import {
  App,
  type Bootstrap,
  type MissionDraftInput,
  type PlanProposal,
  type SettingsSnapshot
} from './App'

const fallback: Bootstrap = {
  settings: {
    language: 'zh-CN',
    stop_kernel_on_exit: false,
    default_advisor_runtime_id: 'codex-default'
  },
  kernel: {
    status: 'starting',
    launch_count: 0
  },
  missions: [],
  runtime_profiles: [],
  plan_states: {}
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
  const generatePlan = async (missionID: string, runtimeID: string) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.generatePlan(missionID, runtimeID)
  }
  const updatePlan = async (missionID: string, proposal: PlanProposal) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.updatePlan(missionID, proposal)
  }
  const confirmPlan = async (missionID: string) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.confirmPlan(missionID)
  }

  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <App
        initialBootstrap={bootstrap}
        onMissionCreate={createMission}
        onMissionUpdate={updateMission}
        onPlanConfirm={confirmPlan}
        onPlanGenerate={generatePlan}
        onPlanUpdate={updatePlan}
        onSettingsChange={updateSettings}
      />
    </StrictMode>
  )
}

void start()
