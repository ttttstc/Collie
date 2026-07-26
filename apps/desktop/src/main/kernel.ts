import { spawn } from 'node:child_process'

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
  ExecutionResource,
  ExecutionState,
  ExecutionWorkpad,
  MissionDraft,
  MissionDraftInput,
  PlanDraft,
  PlanProposal,
  PlanVersion,
  RunRecord,
  RunRecoveryInput,
  SettingsSnapshot,
  TaskRunInput
} from '../shared/contracts'

type Fetch = typeof globalThis.fetch
export type SpawnProcess = typeof spawn

interface KernelSupervisorOptions {
  client: KernelClient
  executable: string
  dataPath: string
  spawnProcess?: SpawnProcess
  wait?: (milliseconds: number) => Promise<void>
  attempts?: number
}

export class KernelClient {
  constructor(
    readonly baseURL: string,
    private readonly fetch: Fetch = globalThis.fetch
  ) {}

  async health(): Promise<void> {
    await this.request('/health')
  }

  async getBootstrap(): Promise<Bootstrap> {
    return this.request<Bootstrap>('/api/bootstrap')
  }

  async updateSettings(settings: SettingsSnapshot): Promise<SettingsSnapshot> {
    return this.request<SettingsSnapshot>('/api/settings', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(settings)
    })
  }

  async createMission(input: MissionDraftInput): Promise<MissionDraft> {
    return this.request<MissionDraft>('/api/missions', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input)
    })
  }

  async updateMission(id: string, input: MissionDraftInput): Promise<MissionDraft> {
    return this.request<MissionDraft>(`/api/missions/${encodeURIComponent(id)}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input)
    })
  }

  async generatePlan(missionID: string, runtimeID: string): Promise<PlanDraft> {
    return this.request<PlanDraft>(
      `/api/missions/${encodeURIComponent(missionID)}/plan-draft/generate`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ runtime_id: runtimeID })
      }
    )
  }

  async updatePlan(missionID: string, proposal: PlanProposal): Promise<PlanDraft> {
    return this.request<PlanDraft>(
      `/api/missions/${encodeURIComponent(missionID)}/plan-draft`,
      {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(proposal)
      }
    )
  }

  async confirmPlan(missionID: string): Promise<PlanVersion> {
    return this.request<PlanVersion>(
      `/api/missions/${encodeURIComponent(missionID)}/plan-draft/confirm`,
      { method: 'POST' }
    )
  }

  async startTaskRun(taskID: string, input: TaskRunInput): Promise<RunRecord> {
    return this.request<RunRecord>(`/api/tasks/${encodeURIComponent(taskID)}/runs`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input)
    })
  }

  async listExecutionResources(): Promise<ExecutionResource[]> {
    return this.request<ExecutionResource[]>('/api/execution-resources')
  }

  async getExecutionState(missionID: string): Promise<ExecutionState> {
    return this.request<ExecutionState>(
      `/api/missions/${encodeURIComponent(missionID)}/execution-state`
    )
  }

  async getAcceptanceState(missionID: string): Promise<AcceptanceState> {
    return this.request<AcceptanceState>(
      `/api/missions/${encodeURIComponent(missionID)}/acceptance-state`
    )
  }

  async addEvidence(missionID: string, input: EvidenceInput): Promise<EvidenceReference> {
    return this.request<EvidenceReference>(
      `/api/missions/${encodeURIComponent(missionID)}/evidence`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(input)
      }
    )
  }

  async importGitHubEvidence(
    missionID: string,
    input: GitHubEvidenceInput
  ): Promise<EvidenceReference[]> {
    return this.request<EvidenceReference[]>(
      `/api/missions/${encodeURIComponent(missionID)}/github-evidence`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(input)
      }
    )
  }

  async decideGate(gateID: string, input: GateDecisionInput): Promise<GateDecision> {
    return this.request<GateDecision>(
      `/api/gates/${encodeURIComponent(gateID)}/decisions`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(input)
      }
    )
  }

  async generateChangeProposal(
    missionID: string,
    reason: string,
    runtimeID: string
  ): Promise<ChangeProposal> {
    return this.request<ChangeProposal>(
      `/api/missions/${encodeURIComponent(missionID)}/change-proposals/generate`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ reason, runtime_id: runtimeID })
      }
    )
  }

  async getChangeState(missionID: string): Promise<ChangeState> {
    return this.request<ChangeState>(
      `/api/missions/${encodeURIComponent(missionID)}/change-state`
    )
  }

  async decideChangeProposal(
    proposalID: string,
    decision: 'approved' | 'rejected',
    actor: string
  ): Promise<PlanVersion | { status: 'rejected' }> {
    return this.request<PlanVersion | { status: 'rejected' }>(
      `/api/change-proposals/${encodeURIComponent(proposalID)}/decisions`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ decision, actor })
      }
    )
  }

  async loadDemoScenario(): Promise<DemoScenario> {
    return this.request<DemoScenario>('/api/demo/bootstrap', { method: 'POST' })
  }

  async runDemoScenario(missionID: string): Promise<DemoScenario> {
    return this.request<DemoScenario>(
      `/api/demo/${encodeURIComponent(missionID)}/run`,
      { method: 'POST' }
    )
  }

  async resetDemoScenario(): Promise<void> {
    await this.request('/api/demo/bootstrap', { method: 'DELETE' })
  }

  async updateExecutionWorkpad(
    taskID: string,
    workpad: Pick<
      ExecutionWorkpad,
      'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
    >
  ): Promise<ExecutionWorkpad> {
    return this.request<ExecutionWorkpad>(
      `/api/tasks/${encodeURIComponent(taskID)}/workpad`,
      {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(workpad)
      }
    )
  }

  async cancelRun(runID: string): Promise<void> {
    await this.request(`/api/runs/${encodeURIComponent(runID)}/cancel`, {
      method: 'POST'
    })
  }

  async recoverRun(runID: string, input: RunRecoveryInput): Promise<RunRecord> {
    return this.request<RunRecord>(`/api/runs/${encodeURIComponent(runID)}/recover`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input)
    })
  }

  async supplementRun(runID: string, content: string): Promise<void> {
    await this.request(`/api/runs/${encodeURIComponent(runID)}/input`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ content })
    })
  }

  async stopIfConfigured(): Promise<void> {
    const bootstrap = await this.getBootstrap()
    if (!bootstrap.settings.stop_kernel_on_exit) {
      return
    }
    await this.request('/api/shutdown', { method: 'POST' })
  }

  private async request<T = unknown>(path: string, init?: RequestInit): Promise<T> {
    const response = await this.fetch(`${this.baseURL}${path}`, init)
    if (!response.ok) {
      throw new Error(`Kernel request ${path} failed with ${response.status}`)
    }
    if (response.status === 204 || response.headers.get('Content-Length') === '0') {
      return undefined as T
    }
    return response.json() as Promise<T>
  }
}

export class KernelSupervisor {
  private readonly spawnProcess: SpawnProcess
  private readonly wait: (milliseconds: number) => Promise<void>
  private readonly attempts: number

  constructor(private readonly options: KernelSupervisorOptions) {
    this.spawnProcess = options.spawnProcess ?? spawn
    this.wait =
      options.wait ??
      ((milliseconds) => new Promise((resolve) => setTimeout(resolve, milliseconds)))
    this.attempts = options.attempts ?? 40
  }

  async ensureRunning(): Promise<void> {
    try {
      await this.options.client.health()
      return
    } catch {
      // Start the configured local Kernel and wait for its health seam.
    }

    const address = new URL(this.options.client.baseURL).host
    const child = this.spawnProcess(
      this.options.executable,
      ['--listen', address, '--data', this.options.dataPath],
      {
        detached: true,
        stdio: 'ignore',
        windowsHide: true
      }
    )
    let startError: unknown
    child.once('error', (error) => {
      startError = error
    })
    child.unref()

    let lastError: unknown
    for (let attempt = 0; attempt < this.attempts; attempt++) {
      try {
        await this.options.client.health()
        return
      } catch (error) {
        lastError = error
        await this.wait(100)
      }
    }
    if (startError) {
      throw new Error('Collie Kernel failed to start', { cause: startError })
    }
    throw new Error('Collie Kernel did not become ready', { cause: lastError })
  }
}
