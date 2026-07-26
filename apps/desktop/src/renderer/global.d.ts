import type {
  Bootstrap,
  ExecutionState,
  ExecutionResource,
  MissionDraft,
  MissionDraftInput,
  PlanDraft,
  PlanProposal,
  PlanVersion,
  RunRecoveryInput,
  RunRecord,
  SettingsSnapshot,
  TaskRunInput
} from '../shared/contracts'

declare global {
  interface Window {
    collie?: {
      getBootstrap(): Promise<Bootstrap>
      updateSettings(settings: SettingsSnapshot): Promise<SettingsSnapshot>
      createMission(input: MissionDraftInput): Promise<MissionDraft>
      updateMission(id: string, input: MissionDraftInput): Promise<MissionDraft>
      generatePlan(missionID: string, runtimeID: string): Promise<PlanDraft>
      updatePlan(missionID: string, proposal: PlanProposal): Promise<PlanDraft>
      confirmPlan(missionID: string): Promise<PlanVersion>
      startTaskRun(taskID: string, input: TaskRunInput): Promise<RunRecord>
      getExecutionState(missionID: string): Promise<ExecutionState>
      listExecutionResources(): Promise<ExecutionResource[]>
      cancelRun(runID: string): Promise<void>
      supplementRun(runID: string, content: string): Promise<void>
      recoverRun(runID: string, input: RunRecoveryInput): Promise<RunRecord>
    }
  }
}

export {}
