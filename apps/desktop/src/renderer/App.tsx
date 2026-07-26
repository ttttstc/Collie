import {
  Activity,
  Blocks,
  CheckCircle2,
  ChevronRight,
  CircleDot,
  FolderKanban,
  Inbox,
  Languages,
  ListTree,
  Settings,
  Target
} from 'lucide-react'
import { useState } from 'react'

import type { Bootstrap, Language, SettingsSnapshot } from '../shared/contracts'
import './styles.css'

export type { Bootstrap, Language, SettingsSnapshot } from '../shared/contracts'

interface AppProps {
  initialBootstrap: Bootstrap
  onSettingsChange: (settings: SettingsSnapshot) => void | Promise<void>
}

const messages = {
  'zh-CN': {
    navLabel: '主导航',
    productTagline: '目标交付控制面',
    location: '目标管理',
    overview: '概览',
    live: '实时',
    heading: '目标交付控制台',
    description: '保护目标、计划与验收承诺，持续推进真实交付。',
    switchLanguage: '切换为英文界面',
    connected: '内核已连接',
    restored: (count: number) => `已恢复 ${count} 次启动`,
    stopKernelOnExit: '退出桌面端时停止内核',
    nav: ['需要你处理', '我的目标', '所有目标', '执行资源', '设置与集成'],
    section: '今日交付状态',
    attention: '需要处理',
    active: '执行中目标',
    gates: '待验收节点',
    emptyTitle: '从第一个目标开始',
    emptyDescription: '创建目标后，Collie 会协助形成计划、安排执行并按证据推进验收。',
    create: '创建 Mission',
    recent: '最近活动',
    noActivity: '还没有 Mission 活动。'
  },
  en: {
    navLabel: 'Primary navigation',
    productTagline: 'Delivery control plane',
    location: 'Mission',
    overview: 'Overview',
    live: 'Live',
    heading: 'Mission Control',
    description: 'Protect goals, plans, and acceptance commitments while delivery moves forward.',
    switchLanguage: 'Switch to Chinese',
    connected: 'Kernel connected',
    restored: (count: number) => `Recovered across ${count} launches`,
    stopKernelOnExit: 'Stop Kernel when desktop exits',
    nav: ['Needs attention', 'My missions', 'All missions', 'Execution resources', 'Settings & integrations'],
    section: 'Delivery status today',
    attention: 'Needs attention',
    active: 'Active missions',
    gates: 'Acceptance gates',
    emptyTitle: 'Start with your first Mission',
    emptyDescription: 'Collie helps shape the plan, coordinate execution, and advance acceptance with evidence.',
    create: 'Create Mission',
    recent: 'Recent activity',
    noActivity: 'No Mission activity yet.'
  }
} as const

const navIcons = [Inbox, Target, ListTree, Blocks, Settings]

export function App({ initialBootstrap, onSettingsChange }: AppProps): React.JSX.Element {
  const [settings, setSettings] = useState(initialBootstrap.settings)
  const copy = messages[settings.language]

  const saveSettings = (next: SettingsSnapshot): void => {
    setSettings(next)
    void onSettingsChange(next)
  }

  const switchLanguage = (): void => {
    saveSettings({
      ...settings,
      language: settings.language === 'zh-CN' ? 'en' : 'zh-CN'
    })
  }

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark" aria-hidden="true">
            <CircleDot size={18} strokeWidth={2.2} />
          </div>
          <div>
            <strong>Collie</strong>
            <span>{copy.productTagline}</span>
          </div>
        </div>

        <nav aria-label={copy.navLabel} className="primary-nav">
          {copy.nav.map((label, index) => {
            const Icon = navIcons[index]
            return (
              <button className={index === 1 ? 'nav-item active' : 'nav-item'} key={label} type="button">
                <Icon aria-hidden="true" size={17} />
                <span>{label}</span>
                {index === 0 && <span className="count">0</span>}
              </button>
            )
          })}
        </nav>

        <div className="kernel-card">
          <div className="kernel-status">
            <span className="status-dot" aria-hidden="true" />
            <span>{copy.connected}</span>
          </div>
          <span>{copy.restored(initialBootstrap.kernel.launch_count)}</span>
          <label className="kernel-exit-setting">
            <input
              aria-label={copy.stopKernelOnExit}
              checked={settings.stop_kernel_on_exit}
              onChange={(event) =>
                saveSettings({
                  ...settings,
                  stop_kernel_on_exit: event.target.checked
                })
              }
              type="checkbox"
            />
            <span>{copy.stopKernelOnExit}</span>
          </label>
        </div>
      </aside>

      <main className="main-canvas">
        <header className="topbar">
          <div>
            <p className="eyebrow">COLLIE / {copy.location}</p>
            <h1>{copy.heading}</h1>
            <p>{copy.description}</p>
          </div>
          <button
            aria-label={copy.switchLanguage}
            className="icon-button"
            onClick={switchLanguage}
            title={copy.switchLanguage}
            type="button"
          >
            <Languages aria-hidden="true" size={18} />
          </button>
        </header>

        <section aria-labelledby="delivery-status-heading">
          <div className="section-heading">
            <div>
              <p className="eyebrow">{copy.overview}</p>
              <h2 id="delivery-status-heading">{copy.section}</h2>
            </div>
            <span className="live-label">
              <Activity aria-hidden="true" size={14} />
              {copy.live}
            </span>
          </div>

          <div className="metric-grid">
            <MetricCard label={copy.attention} value="0" />
            <MetricCard label={copy.active} value="0" />
            <MetricCard label={copy.gates} value="0" />
          </div>
        </section>

        <div className="content-grid">
          <section className="panel empty-panel">
            <div className="empty-icon" aria-hidden="true">
              <FolderKanban size={24} />
            </div>
            <h2>{copy.emptyTitle}</h2>
            <p>{copy.emptyDescription}</p>
            <button className="primary-button" type="button">
              <Target aria-hidden="true" size={16} />
              {copy.create}
              <ChevronRight aria-hidden="true" size={15} />
            </button>
          </section>

          <section className="panel activity-panel">
            <div className="panel-title">
              <h2>{copy.recent}</h2>
              <CheckCircle2 aria-hidden="true" size={17} />
            </div>
            <div className="activity-empty">{copy.noActivity}</div>
          </section>
        </div>
      </main>
    </div>
  )
}

function MetricCard({ label, value }: { label: string; value: string }): React.JSX.Element {
  return (
    <article className="metric-card">
      <span>{label}</span>
      <strong>{value}</strong>
    </article>
  )
}
