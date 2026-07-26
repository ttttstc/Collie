import type {
  Bootstrap,
  MissionDraft,
  MissionDraftInput,
  SettingsSnapshot
} from '../shared/contracts'

declare global {
  interface Window {
    collie?: {
      getBootstrap(): Promise<Bootstrap>
      updateSettings(settings: SettingsSnapshot): Promise<SettingsSnapshot>
      createMission(input: MissionDraftInput): Promise<MissionDraft>
      updateMission(id: string, input: MissionDraftInput): Promise<MissionDraft>
    }
  }
}

export {}
