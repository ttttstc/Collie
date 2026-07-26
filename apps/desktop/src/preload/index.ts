import { contextBridge, ipcRenderer } from 'electron'

import type { MissionDraftInput, SettingsSnapshot } from '../shared/contracts'

contextBridge.exposeInMainWorld('collie', {
  getBootstrap: () => ipcRenderer.invoke('kernel:get-bootstrap'),
  updateSettings: (settings: SettingsSnapshot) =>
    ipcRenderer.invoke('kernel:update-settings', settings),
  createMission: (input: MissionDraftInput) =>
    ipcRenderer.invoke('kernel:create-mission', input),
  updateMission: (id: string, input: MissionDraftInput) =>
    ipcRenderer.invoke('kernel:update-mission', id, input)
})
