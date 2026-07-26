import { contextBridge, ipcRenderer } from 'electron'

import type { SettingsSnapshot } from '../shared/contracts'

contextBridge.exposeInMainWorld('collie', {
  getBootstrap: () => ipcRenderer.invoke('kernel:get-bootstrap'),
  updateSettings: (settings: SettingsSnapshot) =>
    ipcRenderer.invoke('kernel:update-settings', settings)
})
