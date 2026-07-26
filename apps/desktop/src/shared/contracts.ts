export type Language = 'zh-CN' | 'en'

export interface SettingsSnapshot {
  language: Language
  stop_kernel_on_exit: boolean
  default_advisor_runtime_id: string
  multica_base_url?: string
  multica_workspace_slug?: string
  multica_token_env?: string
  multica_mock_enabled?: boolean
}

export interface Bootstrap {
  settings: SettingsSnapshot
  kernel: {
    status: string
    launch_count: number
  }
  missions: MissionDraft[]
  runtime_profiles: RuntimeProfile[]
  execution_resources?: ExecutionResource[]
  plan_states: Record<string, PlanState>
  execution_states: Record<string, ExecutionState>
  acceptance_states?: Record<string, AcceptanceState>
  change_states?: Record<string, ChangeState>
  completion_reports?: Record<string, CompletionReport>
  demo_scenarios?: DemoScenario[]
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
  status: 'draft' | 'planned' | 'completed'
  data_origin?: 'formal' | 'mock_bootstrap'
  created_at: string
  updated_at: string
}

export interface RuntimeProfile {
  id: string
  display_name: string
  protocol_family: 'claude' | 'codex' | 'multica'
  command_name: string
  path_override: string
  fixed_args: string[]
  enabled: boolean
  available: boolean
  diagnostic: string
}

export interface ExecutionResource {
  id: string
  type: 'multica_agent' | 'multica_squad'
  display_name: string
  available: boolean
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

export interface TaskRecord {
  id: string
  mission_id: string
  plan_id: string
  plan_version: number
  logical_id?: string
  stage_id: string
  title: string
  objective: string
  role: PlanRole
  depends_on: string[]
  status: string
  revision: number
}

export interface ExecutionReport {
  schema_version: string
  outcome: 'completed' | 'partial' | 'blocked'
  summary: string
  completed_work: string[]
  remaining_work: string[]
  artifacts: Array<{ name: string; uri: string }>
  verification_results: Array<{
    name: string
    status: 'passed' | 'failed' | 'not_run'
    details: string
  }>
  evidence: Array<{ kind: string; uri: string; summary: string }>
  issues: string[]
  deviations: string[]
  unresolved_questions: string[]
  next_steps: string[]
  handoff_summary: string
}

export interface RunRecord {
  id: string
  mission_id: string
  task_id: string
  binding_id: string
  executor_type?: 'local_cli' | 'multica_agent' | 'multica_squad'
  executor_id?: string
  external_task_id?: string
  external_issue_id?: string
  attempt: number
  status: string
  progress_summary: string
  current_activity: string
  last_activity_at: string
  session_id: string
  report: ExecutionReport | null
  error: string
  started_at: string
  finished_at?: string
}

export interface ExecutionState {
  tasks: TaskRecord[]
  runs: RunRecord[]
  interventions: InterventionRecord[]
  workpads?: ExecutionWorkpad[]
  bindings?: ExecutionBindingRecord[]
}

export interface ExecutionWorkpad {
  task_id: string
  steps: string[]
  verification_progress: string[]
  notes: string[]
  confusions: string[]
  handoff_summary: string
  source_run_id: string
  source_binding_id: string
  revision: number
  updated_at: string
}

export interface ExecutionBindingRecord {
  id: string
  mission_id: string
  task_id: string
  run_id: string
  attempt: number
  executor_type: 'local_cli' | 'multica_agent' | 'multica_squad'
  executor_id: string
  runtime_id: string
  workspace: string
  model: string
  thinking_level: string
  external_task_id: string
  external_issue_id: string
  created_at: string
}

export interface InterventionRecord {
  id: string
  mission_id: string
  task_id: string
  run_id: string
  kind: string
  status: 'open' | 'resolved'
  detail: string
  created_at: string
  resolved_at?: string
}

export interface TaskRunInput {
  executor_type?: 'local_cli' | 'multica_agent' | 'multica_squad'
  executor_id?: string
  runtime_id?: string
  model?: string
  thinking_level?: string
}

export interface RunRecoveryInput {
  mode: 'resume' | 'new'
  user_input: string
}

export interface EvidenceReference {
  id: string
  mission_id: string
  task_id: string
  run_id: string
  requirement_id: string
  source_type: string
  external_uri: string
  external_ref: string
  summary: string
  validation_status: 'verified' | 'pending' | 'failed' | 'invalid'
  reassessment_status?: 'valid' | 'reverify' | 'invalid'
  snapshot: unknown
  collected_at: string
}

export interface RequirementAcceptance {
  requirement: CompletionRequirement
  verification_method: string
  required_evidence: string
  evidence: EvidenceReference[]
  satisfied: boolean
  gap: string
}

export interface MilestoneGateRecord {
  id: string
  mission_id: string
  plan_id: string
  plan_version: number
  title: string
  after_stage_id: string
  approver: string
  final: boolean
  status: 'pending' | 'awaiting_approval' | 'passed' | 'rejected'
  updated_at: string
}

export interface GateDecision {
  id: string
  gate_id: string
  decision: 'approved' | 'rejected' | 'conditional'
  note: string
  actor: string
  mock: boolean
  decided_at: string
}

export interface AcceptanceState {
  requirements: RequirementAcceptance[]
  gates: MilestoneGateRecord[]
  decisions: GateDecision[]
}

export interface EvidenceInput {
  task_id: string
  run_id?: string
  requirement_id: string
  source_type: string
  external_uri: string
  external_ref?: string
  summary: string
  validation_status: EvidenceReference['validation_status']
}

export interface GitHubEvidenceInput {
  task_id: string
  run_id?: string
  requirement_id: string
  pull_request_url: string
}

export interface GateDecisionInput {
  decision: GateDecision['decision']
  note: string
  actor: string
  mock: boolean
}

export interface TaskChange {
  existing_task_id: string
  proposed_task_id: string
  action: 'unchanged' | 'cancel' | 'replace' | 'add'
  reason: string
  rework: string
}

export interface EvidenceChange {
  evidence_id: string
  status: 'valid' | 'reverify' | 'invalid'
  reason: string
}

export interface ChangeProposalDocument {
  summary: string
  level: 'local' | 'major' | 'full'
  proposed_plan: PlanProposal
  task_changes: TaskChange[]
  evidence_changes: EvidenceChange[]
  requirement_impact: string
  suggested_action: string
}

export interface ChangeProposal {
  id: string
  mission_id: string
  base_plan_id: string
  base_plan_version: number
  advisor_runtime_id: string
  reason: string
  document: ChangeProposalDocument
  approval_status: 'proposed' | 'approved' | 'rejected'
  approved_by: string
  created_at: string
  decided_at: string
}

export interface TaskChangeRelation {
  id: string
  change_proposal_id: string
  old_task_id: string
  new_task_id: string
  relation_type: 'cancel' | 'replace'
  reason: string
}

export interface ChangeState {
  proposals: ChangeProposal[]
  relations: TaskChangeRelation[]
}

export interface CompletionExecutor {
  type: 'local_cli' | 'multica_agent' | 'multica_squad'
  executor_id: string
  run_id: string
  outcome: string
}

export interface CompletionReport {
  mission_id: string
  objective_result: string
  plan_changes: string[]
  executors: CompletionExecutor[]
  evidence: EvidenceReference[]
  remaining_items: string[]
  approval_mode: 'human' | 'mock'
  generated_at: string
}

export interface DemoScenario {
  id: string
  mission_id: string
  source: string
  status: 'awaiting_change_approval' | 'completed'
  injections: string[]
  loaded_at: string
  report?: CompletionReport
}

export interface MissionDraftInput {
  title: string
  objective: string
  scope: string
  constraints: string[]
  completion_requirements: string[]
}
