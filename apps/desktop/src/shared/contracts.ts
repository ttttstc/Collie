export type Language = 'zh-CN' | 'en'

export interface SettingsSnapshot {
  language: Language
  stop_kernel_on_exit: boolean
}

export interface Bootstrap {
  settings: SettingsSnapshot
  kernel: {
    status: string
    launch_count: number
  }
  missions: MissionDraft[]
}

export interface CompletionRequirement {
  id: string
  description: string
}

export interface MissionDraft {
  id: string
  title: string
  objective: string
  scope: string
  constraints: string[]
  completion_requirements: CompletionRequirement[]
  status: 'draft'
  created_at: string
  updated_at: string
}

export interface MissionDraftInput {
  title: string
  objective: string
  scope: string
  constraints: string[]
  completion_requirements: string[]
}
