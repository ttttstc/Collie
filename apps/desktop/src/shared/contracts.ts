export type Language = 'zh-CN' | 'en'

export interface SettingsSnapshot {
  language: Language
  stop_kernel_on_exit: boolean
  default_advisor_runtime_id: string
}

export interface Bootstrap {
  settings: SettingsSnapshot
  kernel: {
    status: string
    launch_count: number
  }
  missions: MissionDraft[]
  runtime_profiles: RuntimeProfile[]
  plan_states: Record<string, PlanState>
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
  advisor_runtime_id?: string
  status: 'draft' | 'planned'
  created_at: string
  updated_at: string
}

export interface RuntimeProfile {
  id: string
  display_name: string
  protocol_family: 'claude' | 'codex'
  command_name: string
  path_override: string
  fixed_args: string[]
  enabled: boolean
  available: boolean
  diagnostic: string
}

export type PlanRole =
  | 'research'
  | 'design'
  | 'implementation'
  | 'verification'
  | 'review'

export interface PlanTask {
  id: string
  title: string
  objective: string
  role: PlanRole
  depends_on: string[]
}

export interface PlanStage {
  id: string
  title: string
  objective: string
  tasks: PlanTask[]
}

export interface AcceptanceCheck {
  requirement_id: string
  verification_method: string
  required_evidence: string
}

export interface MilestoneGate {
  id: string
  title: string
  after_stage_id: string
  approver: string
  final: boolean
}

export interface PlanProposal {
  summary: string
  stages: PlanStage[]
  acceptance_plan: {
    checks: AcceptanceCheck[]
    gates: MilestoneGate[]
  }
}

export interface PlanDraft {
  id: string
  mission_id: string
  advisor_runtime_id: string
  status: 'proposed' | 'confirmed'
  proposal: PlanProposal
  created_at: string
  updated_at: string
}

export interface PlanVersion {
  id: string
  mission_id: string
  version: number
  advisor_runtime_id: string
  status: 'published'
  proposal: PlanProposal
  published_at: string
}

export interface PlanState {
  draft: PlanDraft | null
  current_version: PlanVersion | null
}

export interface MissionDraftInput {
  title: string
  objective: string
  scope: string
  constraints: string[]
  completion_requirements: string[]
}
