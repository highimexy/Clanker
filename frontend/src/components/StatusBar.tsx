import type { AppInfo } from '../../bindings/github.com/highimexy/clanker'
import { themeLabel, type Theme } from '../types'

interface StatusBarProps {
  appInfo: AppInfo | null
  theme: Theme
}

export default function StatusBar({ appInfo, theme }: StatusBarProps) {
  return (
    <footer className="statusbar">
      <span className="statusbar__item">
        <span className="status-dot" aria-hidden="true" />
        Ready
      </span>
      <span className="statusbar__spacer" />
      {appInfo && (
        <span className="statusbar__item">
          {appInfo.platform} / {appInfo.architecture}
        </span>
      )}
      <span className="statusbar__item">Theme: {themeLabel(theme)}</span>
    </footer>
  )
}
