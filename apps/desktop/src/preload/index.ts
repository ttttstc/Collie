import { contextBridge, ipcRenderer } from 'electron'

import type {
  ExecutionWorkpad,
  MissionDraftInput,
  PlanProposal,
  RunRecoveryInput,
  SettingsSnapshot,
  TaskRunInput
} from '../shared/contracts'

contextBridge.exposeInMainWorld('collie', {
  getBootstrap: () => ipcRenderer.invoke('kernel:get-bootstrap'),
  updateSettings: (settings: SettingsSnapshot) =>
    ipcRenderer.invoke('kernel:update-settings', settings),
  createMission: (input: MissionDraftInput) =>
    ipcRenderer.invoke('kernel:create-mission', input),
  updateMission: (id: string, input: MissionDraftInput) =>
    ipcRenderer.invoke('kernel:update-mission', id, input),
  generatePlan: (missionID: string, runtimeID: string) =>
    ipcRenderer.invoke('kernel:generate-plan', missionID, runtimeID),
  updatePlan: (missionID: string, proposal: PlanProposal) =>
    ipcRenderer.invoke('kernel:update-plan', missionID, proposal),
  confirmPlan: (missionID: string) =>
    ipcRenderer.invoke('kernel:confirm-plan', missionID),
  startTaskRun: (taskID: string, input: TaskRunInput) =>
    ipcRenderer.invoke('kernel:start-task-run', taskID, input),
  getExecutionState: (missionID: string) =>
    ipcRenderer.invoke('kernel:get-execution-state', missionID),
  updateExecutionWorkpad: (
    taskID: string,
    workpad: Pick<
      ExecutionWorkpad,
      'steps' | 'verification_progress' | 'notes' | 'confusions' | 'handoff_summary'
    >
  ) => ipcRenderer.invoke('kernel:update-execution-workpad', taskID, workpad),
  listExecutionResources: () => ipcRenderer.invoke('kernel:list-execution-resources'),
  cancelRun: (runID: string) => ipcRenderer.invoke('kernel:cancel-run', runID),
  supplementRun: (runID: string, content: string) =>
    ipcRenderer.invoke('kernel:supplement-run', runID, content),
  recoverRun: (runID: string, input: RunRecoveryInput) =>
    ipcRenderer.invoke('kernel:recover-run', runID, input)
})
