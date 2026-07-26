import {
  Activity,
  ArrowLeft,
  Blocks,
  CheckCircle2,
  ChevronRight,
  CircleDot,
  FolderKanban,
  Inbox,
  Languages,
  ListTree,
  Pencil,
  Settings,
  Target
} from 'lucide-react'
import { useState, type FormEvent } from 'react'

import type {
  Bootstrap,
  Language,
  MissionDraft,
  MissionDraftInput,
  SettingsSnapshot
} from '../shared/contracts'
import './styles.css'

export type {
  Bootstrap,
  Language,
  MissionDraft,
  MissionDraftInput,
  SettingsSnapshot
} from '../shared/contracts'

interface AppProps {
  initialBootstrap: Bootstrap
  onMissionCreate: (input: MissionDraftInput) => Promise<MissionDraft>
  onMissionUpdate: (id: string, input: MissionDraftInput) => Promise<MissionDraft>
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
    create: '创建目标',
    recent: '最近活动',
    noActivity: '还没有目标活动。',
    draftStatus: '草稿',
    objective: '目标结果',
    scope: '范围',
    constraints: '约束',
    completionRequirements: '完成要求',
    title: '目标名称',
    createHeading: '创建目标草稿',
    editHeading: '编辑目标草稿',
    save: '保存草稿',
    cancel: '取消',
    edit: '编辑草稿',
    back: '返回目标列表',
    constraintsHint: '每行一条约束',
    requirementsHint: '每行一条完成要求',
    saveFailed: '保存失败，请检查本地内核状态。',
    missionCount: (count: number) => `${count} 个目标草稿`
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
    noActivity: 'No Mission activity yet.',
    draftStatus: 'Draft',
    objective: 'Objective',
    scope: 'Scope',
    constraints: 'Constraints',
    completionRequirements: 'Completion requirements',
    title: 'Mission title',
    createHeading: 'Create Mission draft',
    editHeading: 'Edit Mission draft',
    save: 'Save draft',
    cancel: 'Cancel',
    edit: 'Edit draft',
    back: 'Back to missions',
    constraintsHint: 'One constraint per line',
    requirementsHint: 'One completion requirement per line',
    saveFailed: 'Save failed. Check the local Kernel.',
    missionCount: (count: number) => `${count} Mission drafts`
  }
} as const

const navIcons = [Inbox, Target, ListTree, Blocks, Settings]
type View = 'missions' | 'form' | 'detail'
type Copy = (typeof messages)[Language]

export function App({
  initialBootstrap,
  onMissionCreate,
  onMissionUpdate,
  onSettingsChange
}: AppProps): React.JSX.Element {
  const [settings, setSettings] = useState(initialBootstrap.settings)
  const [missions, setMissions] = useState(initialBootstrap.missions)
  const [selectedMission, setSelectedMission] = useState<MissionDraft | null>(null)
  const [view, setView] = useState<View>('missions')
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

  const openMission = (mission: MissionDraft): void => {
    setSelectedMission(mission)
    setView('detail')
  }

  const saveMission = async (input: MissionDraftInput): Promise<void> => {
    const saved =
      selectedMission && view === 'form'
        ? await onMissionUpdate(selectedMission.id, input)
        : await onMissionCreate(input)
    setMissions((current) => {
      const exists = current.some((mission) => mission.id === saved.id)
      return exists
        ? current.map((mission) => (mission.id === saved.id ? saved : mission))
        : [saved, ...current]
    })
    setSelectedMission(saved)
    setView('detail')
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
              <button
                className={index === 1 ? 'nav-item active' : 'nav-item'}
                key={label}
                onClick={() => {
                  if (index === 1 || index === 2) {
                    setSelectedMission(null)
                    setView('missions')
                  }
                }}
                type="button"
              >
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

        {view === 'missions' && (
          <>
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
          {missions.length === 0 ? (
            <section className="panel empty-panel">
              <div className="empty-icon" aria-hidden="true">
                <FolderKanban size={24} />
              </div>
              <h2>{copy.emptyTitle}</h2>
              <p>{copy.emptyDescription}</p>
              <button
                className="primary-button"
                onClick={() => {
                  setSelectedMission(null)
                  setView('form')
                }}
                type="button"
              >
                <Target aria-hidden="true" size={16} />
                {copy.create}
                <ChevronRight aria-hidden="true" size={15} />
              </button>
            </section>
          ) : (
            <section className="panel mission-list-panel">
              <div className="panel-title">
                <div>
                  <h2>{copy.nav[1]}</h2>
                  <span>{copy.missionCount(missions.length)}</span>
                </div>
                <button
                  className="secondary-button"
                  onClick={() => {
                    setSelectedMission(null)
                    setView('form')
                  }}
                  type="button"
                >
                  {copy.create}
                </button>
              </div>
              <div className="mission-list">
                {missions.map((mission) => (
                  <button
                    className="mission-row"
                    key={mission.id}
                    onClick={() => openMission(mission)}
                    type="button"
                  >
                    <span>
                      <strong>{mission.title}</strong>
                      <small>{mission.objective}</small>
                    </span>
                    <span className="draft-badge">{copy.draftStatus}</span>
                    <ChevronRight aria-hidden="true" size={16} />
                  </button>
                ))}
              </div>
            </section>
          )}

          <section className="panel activity-panel">
            <div className="panel-title">
              <h2>{copy.recent}</h2>
              <CheckCircle2 aria-hidden="true" size={17} />
            </div>
            <div className="activity-empty">{copy.noActivity}</div>
          </section>
        </div>
          </>
        )}

        {view === 'form' && (
          <MissionForm
            copy={copy}
            mission={selectedMission}
            onCancel={() => setView(selectedMission ? 'detail' : 'missions')}
            onSave={saveMission}
          />
        )}

        {view === 'detail' && selectedMission && (
          <MissionOverview
            copy={copy}
            mission={selectedMission}
            onBack={() => {
              setSelectedMission(null)
              setView('missions')
            }}
            onEdit={() => setView('form')}
          />
        )}
      </main>
    </div>
  )
}

function MissionForm({
  copy,
  mission,
  onCancel,
  onSave
}: {
  copy: Copy
  mission: MissionDraft | null
  onCancel: () => void
  onSave: (input: MissionDraftInput) => Promise<void>
}): React.JSX.Element {
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const submit = async (event: FormEvent<HTMLFormElement>): Promise<void> => {
    event.preventDefault()
    setSaving(true)
    setError('')
    const form = new FormData(event.currentTarget)
    const lines = (name: string): string[] =>
      String(form.get(name) ?? '')
        .split(/\r?\n/)
        .map((line) => line.trim())
        .filter(Boolean)
    try {
      await onSave({
        title: String(form.get('title') ?? '').trim(),
        objective: String(form.get('objective') ?? '').trim(),
        scope: String(form.get('scope') ?? '').trim(),
        constraints: lines('constraints'),
        completion_requirements: lines('completion_requirements')
      })
    } catch {
      setError(copy.saveFailed)
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="panel mission-form-panel">
      <div className="detail-toolbar">
        <button className="text-button" onClick={onCancel} type="button">
          <ArrowLeft aria-hidden="true" size={15} />
          {copy.cancel}
        </button>
      </div>
      <h2>{mission ? copy.editHeading : copy.createHeading}</h2>
      <form className="mission-form" onSubmit={(event) => void submit(event)}>
        <label>
          <span>{copy.title}</span>
          <input defaultValue={mission?.title} name="title" required />
        </label>
        <label>
          <span>{copy.objective}</span>
          <textarea defaultValue={mission?.objective} name="objective" required rows={3} />
        </label>
        <label>
          <span>{copy.scope}</span>
          <textarea defaultValue={mission?.scope} name="scope" required rows={3} />
        </label>
        <label>
          <span>{copy.constraints}</span>
          <textarea
            defaultValue={mission?.constraints.join('\n')}
            name="constraints"
            placeholder={copy.constraintsHint}
            rows={4}
          />
        </label>
        <label>
          <span>{copy.completionRequirements}</span>
          <textarea
            defaultValue={mission?.completion_requirements
              .map((requirement) => requirement.description)
              .join('\n')}
            name="completion_requirements"
            placeholder={copy.requirementsHint}
            required
            rows={5}
          />
        </label>
        {error && <p className="form-error" role="alert">{error}</p>}
        <div className="form-actions">
          <button className="secondary-button" onClick={onCancel} type="button">
            {copy.cancel}
          </button>
          <button className="primary-button" disabled={saving} type="submit">
            {copy.save}
          </button>
        </div>
      </form>
    </section>
  )
}

function MissionOverview({
  copy,
  mission,
  onBack,
  onEdit
}: {
  copy: Copy
  mission: MissionDraft
  onBack: () => void
  onEdit: () => void
}): React.JSX.Element {
  return (
    <section className="mission-detail">
      <div className="detail-toolbar">
        <button className="text-button" onClick={onBack} type="button">
          <ArrowLeft aria-hidden="true" size={15} />
          {copy.back}
        </button>
        <button className="secondary-button" onClick={onEdit} type="button">
          <Pencil aria-hidden="true" size={14} />
          {copy.edit}
        </button>
      </div>
      <div className="panel mission-overview">
        <span className="draft-badge">{copy.draftStatus}</span>
        <h2>{mission.title}</h2>
        <dl>
          <div>
            <dt>{copy.objective}</dt>
            <dd>{mission.objective}</dd>
          </div>
          <div>
            <dt>{copy.scope}</dt>
            <dd>{mission.scope}</dd>
          </div>
          <div>
            <dt>{copy.constraints}</dt>
            <dd>
              <ul>{mission.constraints.map((item) => <li key={item}>{item}</li>)}</ul>
            </dd>
          </div>
          <div>
            <dt>{copy.completionRequirements}</dt>
            <dd>
              <ul>
                {mission.completion_requirements.map((item) => (
                  <li key={item.id}>{item.description}</li>
                ))}
              </ul>
            </dd>
          </div>
        </dl>
      </div>
    </section>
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
