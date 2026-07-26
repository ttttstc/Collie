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
}
