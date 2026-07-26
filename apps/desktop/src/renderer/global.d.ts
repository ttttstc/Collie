import type {
  Bootstrap,
  AcceptanceState,
  ChangeProposal,
  ChangeState,
  DemoScenario,
  EvidenceInput,
  EvidenceReference,
  GateDecision,
  GateDecisionInput,
  GitHubEvidenceInput,
  ExecutionState,
  ExecutionResource,
  ExecutionWorkpad,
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
      updateExecutionWorkpad(
        taskID: string,
        workpad: Pick<
          ExecutionWorkpad,
          'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
        >
      ): Promise<ExecutionWorkpad>
      listExecutionResources(): Promise<ExecutionResource[]>
      cancelRun(runID: string): Promise<void>
      supplementRun(runID: string, content: string): Promise<void>
      recoverRun(runID: string, input: RunRecoveryInput): Promise<RunRecord>
      getAcceptanceState(missionID: string): Promise<AcceptanceState>
      addEvidence(missionID: string, input: EvidenceInput): Promise<EvidenceReference>
      importGitHubEvidence(
        missionID: string,
        input: GitHubEvidenceInput
      ): Promise<EvidenceReference[]>
      decideGate(gateID: string, input: GateDecisionInput): Promise<GateDecision>
      generateChangeProposal(
        missionID: string,
        reason: string,
        runtimeID: string
      ): Promise<ChangeProposal>
      getChangeState(missionID: string): Promise<ChangeState>
      decideChangeProposal(
        proposalID: string,
        decision: 'approved' | 'rejected',
        actor: string
      ): Promise<PlanVersion | { status: 'rejected' }>
      loadDemoScenario(): Promise<DemoScenario>
      runDemoScenario(missionID: string): Promise<DemoScenario>
      resetDemoScenario(): Promise<void>
    }
  }
}

export {}
