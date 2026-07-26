import type {
  Bootstrap,
  ExecutionState,
  MissionDraft,
  MissionDraftInput,
  PlanDraft,
  PlanProposal,
  PlanVersion,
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
    }
  }
}

export {}
