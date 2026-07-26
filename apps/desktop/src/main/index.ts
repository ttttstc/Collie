import { app, BrowserWindow, ipcMain } from 'electron'
import { join } from 'node:path'

import { KernelClient, KernelSupervisor } from './kernel'
import type {
  ExecutionWorkpad,
  EvidenceInput,
  GateDecisionInput,
  GitHubEvidenceInput,
  MissionDraftInput,
  PlanProposal,
  RunRecoveryInput,
  SettingsSnapshot,
  TaskRunInput
} from '../shared/contracts'

const kernelURL = process.env.COLLIE_KERNEL_URL ?? 'http://127.0.0.1:17400'
const client = new KernelClient(kernelURL)
let supervisor: KernelSupervisor
let mainWindow: BrowserWindow | null = null
let quitRequested = false
let quitReady = false

function kernelExecutable(): string {
  if (process.env.COLLIE_KERNEL_PATH) {
    return process.env.COLLIE_KERNEL_PATH
  }
  return join(app.getAppPath(), 'resources', process.platform === 'win32' ? 'collie-kernel.exe' : 'collie-kernel')
}

function databasePath(): string {
  return process.env.COLLIE_DATA_PATH ?? join(app.getPath('userData'), 'collie.db')
}

function createWindow(): void {
  mainWindow = new BrowserWindow({
    width: 1280,
    height: 820,
    minWidth: 760,
    minHeight: 560,
    backgroundColor: '#f5f5f4',
    title: 'Collie',
    webPreferences: {
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
      preload: join(__dirname, '../preload/index.cjs')
    }
  })
  mainWindow.on('closed', () => {
    mainWindow = null
  })

  if (process.env.ELECTRON_RENDERER_URL) {
    void mainWindow.loadURL(process.env.ELECTRON_RENDERER_URL)
  } else {
    void mainWindow.loadFile(join(__dirname, '../renderer/index.html'))
  }
}

app.whenReady().then(async () => {
  supervisor = new KernelSupervisor({
    client,
    executable: kernelExecutable(),
    dataPath: databasePath()
  })
  await supervisor.ensureRunning()

  ipcMain.handle('kernel:get-bootstrap', () => client.getBootstrap())
  ipcMain.handle('kernel:update-settings', (_event, settings: SettingsSnapshot) =>
    client.updateSettings(settings)
  )
  ipcMain.handle('kernel:create-mission', (_event, input: MissionDraftInput) =>
    client.createMission(input)
  )
  ipcMain.handle(
    'kernel:update-mission',
    (_event, id: string, input: MissionDraftInput) => client.updateMission(id, input)
  )
  ipcMain.handle('kernel:cancel-run', (_event, runID: string) =>
    client.cancelRun(runID)
  )
  ipcMain.handle('kernel:supplement-run', (_event, runID: string, content: string) =>
    client.supplementRun(runID, content)
  )
  ipcMain.handle(
    'kernel:recover-run',
    (_event, runID: string, input: RunRecoveryInput) =>
      client.recoverRun(runID, input)
  )
  ipcMain.handle(
    'kernel:generate-plan',
    (_event, missionID: string, runtimeID: string) =>
      client.generatePlan(missionID, runtimeID)
  )
  ipcMain.handle(
    'kernel:update-plan',
    (_event, missionID: string, proposal: PlanProposal) =>
      client.updatePlan(missionID, proposal)
  )
  ipcMain.handle('kernel:confirm-plan', (_event, missionID: string) =>
    client.confirmPlan(missionID)
  )
  ipcMain.handle(
    'kernel:start-task-run',
    (_event, taskID: string, input: TaskRunInput) => client.startTaskRun(taskID, input)
  )
  ipcMain.handle(
    'kernel:get-execution-state',
    (_event, missionID: string) => client.getExecutionState(missionID)
  )
  ipcMain.handle(
    'kernel:update-execution-workpad',
    (
      _event,
      taskID: string,
      workpad: Pick<
        ExecutionWorkpad,
        'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
      >
    ) => client.updateExecutionWorkpad(taskID, workpad)
  )
  ipcMain.handle('kernel:list-execution-resources', () =>
    client.listExecutionResources()
  )
  ipcMain.handle('kernel:get-acceptance-state', (_event, missionID: string) =>
    client.getAcceptanceState(missionID)
  )
  ipcMain.handle(
    'kernel:add-evidence',
    (_event, missionID: string, input: EvidenceInput) =>
      client.addEvidence(missionID, input)
  )
  ipcMain.handle(
    'kernel:import-github-evidence',
    (_event, missionID: string, input: GitHubEvidenceInput) =>
      client.importGitHubEvidence(missionID, input)
  )
  ipcMain.handle(
    'kernel:decide-gate',
    (_event, gateID: string, input: GateDecisionInput) =>
      client.decideGate(gateID, input)
  )
  ipcMain.handle(
    'kernel:generate-change-proposal',
    (_event, missionID: string, reason: string, runtimeID: string) =>
      client.generateChangeProposal(missionID, reason, runtimeID)
  )
  ipcMain.handle('kernel:get-change-state', (_event, missionID: string) =>
    client.getChangeState(missionID)
  )
  ipcMain.handle(
    'kernel:decide-change-proposal',
    (
      _event,
      proposalID: string,
      decision: 'approved' | 'rejected',
      actor: string
    ) => client.decideChangeProposal(proposalID, decision, actor)
  )
  ipcMain.handle('kernel:load-demo-scenario', () => client.loadDemoScenario())
  ipcMain.handle('kernel:run-demo-scenario', (_event, missionID: string) =>
    client.runDemoScenario(missionID)
  )
  ipcMain.handle('kernel:reset-demo-scenario', () => client.resetDemoScenario())

  createWindow()
  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) {
      createWindow()
    }
  })
})

app.on('window-all-closed', () => {
  app.quit()
})

app.on('before-quit', (event) => {
  if (quitReady) {
    return
  }
  event.preventDefault()
  if (quitRequested) {
    return
  }
  quitRequested = true
  void client
    .stopIfConfigured()
    .catch(() => undefined)
    .finally(() => {
      quitReady = true
      app.quit()
    })
})
