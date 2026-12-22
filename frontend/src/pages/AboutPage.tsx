import { Browser } from '@wailsio/runtime'
import type { AppInfo } from '../../bindings/github.com/highimexy/clanker'
import { ExternalLinkIcon, FolderIcon } from '../components/icons'

interface AboutPageProps {
  appInfo: AppInfo
  onOpenConfigDir: () => void
}

export default function AboutPage({ appInfo, onOpenConfigDir }: AboutPageProps) {
  return (
    <section className="page">
      <header className="page__header">
        <div>
          <p className="eyebrow">About</p>
          <h1>{appInfo.name}</h1>
          <p className="page__subtitle">{appInfo.description}</p>
        </div>
      </header>

      <section className="about-card">
        <img className="about-card__logo" src="/mascot.png" alt="Clanker mascot" />
        <div className="about-card__text">
          <h2>
            {appInfo.name} <span className="badge">v{appInfo.version}</span>
          </h2>
          <p>
            Native desktop application powered by Wails {appInfo.wailsVersion}, Go and React.
          </p>
        </div>
        <div className="button-row">
          <button type="button" className="button" onClick={onOpenConfigDir}>
            <FolderIcon width={15} height={15} />
            Open config folder
          </button>
          <button
            type="button"
            className="button"
            onClick={() => void Browser.OpenURL('https://v3.wails.io/')}
          >
            Wails docs
            <ExternalLinkIcon width={14} height={14} />
          </button>
        </div>
      </section>

      <section className="panel">
        <div className="panel__header">
          <div>
            <h2>Environment</h2>
            <p>Runtime and filesystem details for diagnostics.</p>
          </div>
        </div>
        <dl className="info-list">
          <div className="info-row">
            <dt>Version</dt>
            <dd>{appInfo.version}</dd>
          </div>
          <div className="info-row">
            <dt>Wails</dt>
            <dd>{appInfo.wailsVersion}</dd>
          </div>
          <div className="info-row">
            <dt>Go</dt>
            <dd>{appInfo.goVersion}</dd>
          </div>
          <div className="info-row">
            <dt>Platform</dt>
            <dd>
              {appInfo.platform} / {appInfo.architecture}
            </dd>
          </div>
          <div className="info-row">
            <dt>Config directory</dt>
            <dd className="mono">{appInfo.configDir}</dd>
          </div>
          <div className="info-row">
            <dt>Log file</dt>
            <dd className="mono">{appInfo.logFile}</dd>
          </div>
        </dl>
      </section>
    </section>
  )
}
