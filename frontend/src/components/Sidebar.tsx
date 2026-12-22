import type { AppInfo } from '../../bindings/github.com/highimexy/clanker'
import type { Page } from '../types'
import { HomeIcon, InfoIcon, SettingsIcon } from './icons'

interface SidebarProps {
  page: Page
  appInfo: AppInfo | null
  onNavigate: (page: Page) => void
}

const items: Array<{ id: Page; label: string; icon: typeof HomeIcon }> = [
  { id: 'overview', label: 'Overview', icon: HomeIcon },
  { id: 'settings', label: 'Settings', icon: SettingsIcon },
  { id: 'about', label: 'About', icon: InfoIcon },
]

export default function Sidebar({ page, appInfo, onNavigate }: SidebarProps) {
  return (
    <aside className="sidebar">
      <div className="brand">
        <img className="brand__logo" src="/favicon.svg" alt="" />
        <div className="brand__text">
          <span className="brand__name">{appInfo?.name ?? 'Clanker'}</span>
          <span className="brand__meta">Desktop app</span>
        </div>
      </div>

      <nav className="nav" aria-label="Main navigation">
        {items.map((item) => {
          const Icon = item.icon
          const active = page === item.id
          return (
            <button
              key={item.id}
              type="button"
              className={`nav__item${active ? ' is-active' : ''}`}
              aria-current={active ? 'page' : undefined}
              onClick={() => onNavigate(item.id)}
            >
              <Icon className="nav__icon" />
              <span>{item.label}</span>
            </button>
          )
        })}
      </nav>

      <div className="sidebar__footer">
        <span>{appInfo ? `Version ${appInfo.version}` : 'Loading…'}</span>
        <span className="sidebar__shortcut">
          <kbd>Ctrl</kbd>
          <span>/</span>
          <kbd>Cmd</kbd>
          <span>+</span>
          <kbd>,</kbd>
          <span>Settings</span>
        </span>
      </div>
    </aside>
  )
}
