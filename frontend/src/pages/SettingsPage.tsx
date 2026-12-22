import type { Theme } from '../types'
import { FolderIcon, MonitorIcon, MoonIcon, SunIcon } from '../components/icons'

interface SettingsPageProps {
  theme: Theme
  saving: boolean
  configDir: string
  onThemeChange: (theme: Theme) => void
  onReset: () => void
  onOpenConfigDir: () => void
}

const themeChoices: Array<{
  value: Theme
  label: string
  description: string
  Icon: typeof MonitorIcon
}> = [
  {
    value: 'system',
    label: 'System',
    description: 'Follow the operating system appearance.',
    Icon: MonitorIcon,
  },
  {
    value: 'light',
    label: 'Light',
    description: 'Bright surfaces, ideal for well-lit rooms.',
    Icon: SunIcon,
  },
  {
    value: 'dark',
    label: 'Dark',
    description: 'Low-glare surfaces for focused work.',
    Icon: MoonIcon,
  },
]

export default function SettingsPage({
  theme,
  saving,
  configDir,
  onThemeChange,
  onReset,
  onOpenConfigDir,
}: SettingsPageProps) {
  return (
    <section className="page">
      <header className="page__header">
        <div>
          <p className="eyebrow">Settings</p>
          <h1>Preferences</h1>
          <p className="page__subtitle">
            Preferences are stored as JSON in your user configuration folder and applied
            immediately. {saving ? 'Saving…' : 'Changes are saved automatically.'}
          </p>
        </div>
      </header>

      <section className="panel">
        <div className="panel__header">
          <div>
            <h2>Appearance</h2>
            <p>Choose how Clanker looks on this device.</p>
          </div>
        </div>

        <div className="theme-grid" role="radiogroup" aria-label="Theme">
          {themeChoices.map((choice) => {
            const active = theme === choice.value
            const Icon = choice.Icon
            return (
              <button
                key={choice.value}
                type="button"
                role="radio"
                aria-checked={active}
                disabled={saving}
                className={`theme-option${active ? ' is-active' : ''}`}
                onClick={() => onThemeChange(choice.value)}
              >
                <span className={`theme-preview theme-preview--${choice.value}`} aria-hidden="true">
                  <span className="theme-preview__side" />
                  <span className="theme-preview__main">
                    <span className="theme-preview__line theme-preview__line--short" />
                    <span className="theme-preview__line" />
                  </span>
                </span>
                <span className="theme-option__header">
                  <span className="theme-option__icon">
                    <Icon width={16} height={16} />
                  </span>
                  <span className="theme-option__label">{choice.label}</span>
                  {active && <span className="theme-option__check">Active</span>}
                </span>
                <span className="theme-option__description">{choice.description}</span>
              </button>
            )
          })}
        </div>
      </section>

      <section className="panel">
        <div className="panel__header">
          <div>
            <h2>Storage</h2>
            <p>Application settings and logs live in your user configuration directory.</p>
          </div>
          <button
            type="button"
            className="button"
            onClick={onOpenConfigDir}
            disabled={!configDir}
          >
            <FolderIcon width={15} height={15} />
            Open folder
          </button>
        </div>
        <dl className="info-list">
          <div className="info-row">
            <dt>Configuration directory</dt>
            <dd className="mono">{configDir || 'Unavailable'}</dd>
          </div>
        </dl>
      </section>

      <section className="panel panel--split">
        <div>
          <div className="panel__header">
            <div>
              <h2>Reset</h2>
              <p>Restore the default theme and clear the saved window geometry.</p>
            </div>
          </div>
          <button type="button" className="button button--danger" onClick={onReset} disabled={saving}>
            Reset settings
          </button>
        </div>
        <div className="shortcut-card">
          <h3>Keyboard shortcut</h3>
          <p>
            Open this page at any time from the native menu or with{' '}
            <span className="keys">
              <kbd>Ctrl</kbd>/<kbd>Cmd</kbd> + <kbd>,</kbd>
            </span>
            .
          </p>
        </div>
      </section>
    </section>
  )
}
