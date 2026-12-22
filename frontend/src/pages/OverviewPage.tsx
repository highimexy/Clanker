import type { AppInfo } from '../../bindings/github.com/highimexy/clanker'
import { themeLabel, type Page, type Theme } from '../types'
import { CheckIcon, SparkIcon } from '../components/icons'

interface OverviewPageProps {
  appInfo: AppInfo
  theme: Theme
  onNavigate: (page: Page) => void
}

const foundations = [
  'Native application menu with keyboard shortcuts',
  'Persistent preferences stored in the user config directory',
  'Window size, position and maximised state restored on launch',
  'Single-instance lock that focuses the running window',
  'File logging with startup rotation',
  'Typed Go ↔ TypeScript bindings generated from services',
]

export default function OverviewPage({ appInfo, theme, onNavigate }: OverviewPageProps) {
  return (
    <section className="page">
      <header className="page__header">
        <div>
          <p className="eyebrow">Overview</p>
          <h1>Welcome to {appInfo.name}</h1>
          <p className="page__subtitle">
            A native desktop shell built with Wails, Go and React. The groundwork is in place so you
            can focus on the features that make this app yours.
          </p>
        </div>
        <span className="badge">v{appInfo.version}</span>
      </header>

      <div className="hero-card">
        <div className="hero-card__content">
          <span className="hero-card__icon">
            <SparkIcon width={20} height={20} />
          </span>
          <h2>Ready for your next feature</h2>
          <p>
            Services, settings, native menus, lifecycle handling and window persistence are wired up
            and ready to extend.
          </p>
          <div className="button-row">
            <button
              type="button"
              className="button button--on-dark"
              onClick={() => onNavigate('settings')}
            >
              Open settings
            </button>
            <button
              type="button"
              className="button button--ghost-on-dark"
              onClick={() => onNavigate('about')}
            >
              About this app
            </button>
          </div>
        </div>
        <div className="hero-card__art" aria-hidden="true">
          <img src="/mascot.png" alt="" />
        </div>
      </div>

      <div className="card-grid">
        <article className="card">
          <span className="card__label">Application</span>
          <span className="card__value">v{appInfo.version}</span>
          <span className="card__hint">Wails {appInfo.wailsVersion}</span>
        </article>
        <article className="card">
          <span className="card__label">Platform</span>
          <span className="card__value">
            {appInfo.platform} / {appInfo.architecture}
          </span>
          <span className="card__hint">{appInfo.goVersion}</span>
        </article>
        <article className="card">
          <span className="card__label">Appearance</span>
          <span className="card__value">{themeLabel(theme)} theme</span>
          <span className="card__hint">Saved automatically</span>
        </article>
      </div>

      <section className="panel">
        <div className="panel__header">
          <div>
            <h2>Desktop foundation</h2>
            <p>Included in this starter so you do not have to rebuild the basics.</p>
          </div>
        </div>
        <ul className="checklist">
          {foundations.map((item) => (
            <li key={item}>
              <span className="checklist__icon">
                <CheckIcon width={14} height={14} />
              </span>
              {item}
            </li>
          ))}
        </ul>
      </section>
    </section>
  )
}
