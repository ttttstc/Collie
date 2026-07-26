import type { Bootstrap, SettingsSnapshot } from '../shared/contracts'

declare global {
  interface Window {
    collie?: {
      getBootstrap(): Promise<Bootstrap>
      updateSettings(settings: SettingsSnapshot): Promise<SettingsSnapshot>
    }
  }
}

export {}
