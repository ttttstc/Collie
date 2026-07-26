import type {
  Bootstrap,
  MissionDraft,
  MissionDraftInput,
  PlanDraft,
  PlanProposal,
  PlanVersion,
  SettingsSnapshot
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
    }
  }
}

export {}
