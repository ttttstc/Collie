import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'

import {
  App,
  type Bootstrap,
  type EvidenceInput,
  type GateDecisionInput,
  type GitHubEvidenceInput,
  type ChangeProposal,
  type ChangeState,
  type ExecutionWorkpad,
  type RunRecoveryInput,
  type TaskRunInput,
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
  execution_resources: [],
  plan_states: {},
  execution_states: {},
  acceptance_states: {},
  change_states: {}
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
  const startTaskRun = async (taskID: string, input: TaskRunInput) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.startTaskRun(taskID, input)
  }
  const getExecutionState = async (missionID: string) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.getExecutionState(missionID)
  }
  const updateExecutionWorkpad = async (
    taskID: string,
    workpad: Pick<
      ExecutionWorkpad,
      'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
    >
  ) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.updateExecutionWorkpad(taskID, workpad)
  }
  const listExecutionResources = async () => {
    if (!window.collie) {
      return []
    }
    return window.collie.listExecutionResources()
  }
  const cancelRun = async (runID: string) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.cancelRun(runID)
  }
  const recoverRun = async (runID: string, input: RunRecoveryInput) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.recoverRun(runID, input)
  }
  const supplementRun = async (runID: string, content: string) => {
    if (!window.collie) {
      throw new Error('Kernel bridge unavailable')
    }
    return window.collie.supplementRun(runID, content)
  }
  const getAcceptanceState = async (missionID: string) => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    return window.collie.getAcceptanceState(missionID)
  }
  const addEvidence = async (missionID: string, input: EvidenceInput) => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    return window.collie.addEvidence(missionID, input)
  }
  const importGitHubEvidence = async (missionID: string, input: GitHubEvidenceInput) => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    return window.collie.importGitHubEvidence(missionID, input)
  }
  const decideGate = async (gateID: string, input: GateDecisionInput) => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    return window.collie.decideGate(gateID, input)
  }
  const generateChangeProposal = async (
    missionID: string,
    reason: string,
    runtimeID: string
  ): Promise<ChangeProposal> => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    return window.collie.generateChangeProposal(missionID, reason, runtimeID)
  }
  const getChangeState = async (missionID: string): Promise<ChangeState> => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    return window.collie.getChangeState(missionID)
  }
  const decideChangeProposal = async (
    proposalID: string,
    decision: 'approved' | 'rejected',
    actor: string
  ) => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    return window.collie.decideChangeProposal(proposalID, decision, actor)
  }
  const loadDemo = async (): Promise<Bootstrap> => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    await window.collie.loadDemoScenario()
    return window.collie.getBootstrap()
  }
  const runDemo = async (missionID: string): Promise<Bootstrap> => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    await window.collie.runDemoScenario(missionID)
    return window.collie.getBootstrap()
  }
  const resetDemo = async (): Promise<Bootstrap> => {
    if (!window.collie) throw new Error('Kernel bridge unavailable')
    await window.collie.resetDemoScenario()
    return window.collie.getBootstrap()
  }

  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <App
        initialBootstrap={bootstrap}
        onMissionCreate={createMission}
        onMissionUpdate={updateMission}
        onAcceptanceStateGet={getAcceptanceState}
        onEvidenceAdd={addEvidence}
        onGitHubEvidenceImport={importGitHubEvidence}
        onGateDecide={decideGate}
        onChangeProposalGenerate={generateChangeProposal}
        onChangeStateGet={getChangeState}
        onChangeProposalDecide={decideChangeProposal}
        onPlanConfirm={confirmPlan}
        onPlanGenerate={generatePlan}
        onPlanUpdate={updatePlan}
        onTaskRunStart={startTaskRun}
        onExecutionStateGet={getExecutionState}
        onExecutionWorkpadUpdate={updateExecutionWorkpad}
        onExecutionResourcesGet={listExecutionResources}
        onRunCancel={cancelRun}
        onRunRecover={recoverRun}
        onRunSupplement={supplementRun}
        onSettingsChange={updateSettings}
        onDemoLoad={loadDemo}
        onDemoRun={runDemo}
        onDemoReset={resetDemo}
      />
    </StrictMode>
  )
}

void start()
