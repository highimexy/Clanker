import { useCallback, useEffect, useState } from 'react'
import { Events } from '@wailsio/runtime'
import { AppService, SettingsService } from '../bindings/github.com/highimexy/clanker'
import type { AppInfo } from '../bindings/github.com/highimexy/clanker'
import Sidebar from './components/Sidebar'
import StatusBar from './components/StatusBar'
import AboutPage from './pages/AboutPage'
import OverviewPage from './pages/OverviewPage'
import SettingsPage from './pages/SettingsPage'
import { errorMessage, isPage, isTheme, type Page, type Theme } from './types'

interface Notice {
  kind: 'success' | 'error'
  message: string
}

function App() {
  const [appInfo, setAppInfo] = useState<AppInfo | null>(null)
  const [theme, setTheme] = useState<Theme>('system')
  const [page, setPage] = useState<Page>('overview')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [notice, setNotice] = useState<Notice | null>(null)
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    let cancelled = false

    async function load() {
      try {
        const [info, settings] = await Promise.all([AppService.Info(), SettingsService.Get()])
        if (cancelled) {
          return
        }
        setAppInfo(info)
        setTheme(isTheme(settings.theme) ? settings.theme : 'system')
        setError(null)
      } catch (err) {
        if (!cancelled) {
          setError(errorMessage(err))
        }
      } finally {
        if (!cancelled) {
          setLoading(false)
        }
      }
    }

    void load()
    return () => {
      cancelled = true
    }
  }, [reloadKey])

  useEffect(() => {
    document.documentElement.dataset.theme = theme
  }, [theme])

  useEffect(() => {
    const off = Events.On('navigate', (event) => {
      if (isPage(event.data)) {
        setPage(event.data)
      }
    })
    return () => off()
  }, [])

  useEffect(() => {
    if (!notice) {
      return
    }
    const timeout = window.setTimeout(() => setNotice(null), notice.kind === 'error' ? 6000 : 3000)
    return () => window.clearTimeout(timeout)
  }, [notice])

  const handleThemeChange = useCallback(
    async (next: Theme) => {
      if (next === theme || saving) {
        return
      }
      const previous = theme
      setTheme(next)
      setSaving(true)
      try {
        const saved = await SettingsService.SetTheme(next)
        const savedTheme = isTheme(saved.theme) ? saved.theme : next
        setTheme(savedTheme)
        setNotice({ kind: 'success', message: `Theme set to ${savedTheme}.` })
      } catch (err) {
        setTheme(previous)
        setNotice({ kind: 'error', message: `Could not save theme: ${errorMessage(err)}` })
      } finally {
        setSaving(false)
      }
    },
    [theme, saving],
  )

  const handleReset = useCallback(async () => {
    if (saving) {
      return
    }
    setSaving(true)
    try {
      const settings = await SettingsService.Reset()
      setTheme(isTheme(settings.theme) ? settings.theme : 'system')
      setNotice({ kind: 'success', message: 'Settings reset to defaults.' })
    } catch (err) {
      setNotice({ kind: 'error', message: `Could not reset settings: ${errorMessage(err)}` })
    } finally {
      setSaving(false)
    }
  }, [saving])

  const handleOpenConfigDir = useCallback(async () => {
    try {
      await AppService.OpenConfigDir()
    } catch (err) {
      setNotice({ kind: 'error', message: `Could not open config folder: ${errorMessage(err)}` })
    }
  }, [])

  let content
  if (loading) {
    content = (
      <div className="center-state">
        <span className="spinner" aria-hidden="true" />
        <p>Loading {appInfo?.name ?? 'application'}…</p>
      </div>
    )
  } else if (error) {
    content = (
      <div className="center-state">
        <div className="error-card">
          <h2>Could not start the interface</h2>
          <p>{error}</p>
          <button
            type="button"
            className="button button--primary"
            onClick={() => {
              setLoading(true)
              setError(null)
              setReloadKey((key) => key + 1)
            }}
          >
            Try again
          </button>
        </div>
      </div>
    )
  } else if (appInfo) {
    content =
      page === 'settings' ? (
        <SettingsPage
          theme={theme}
          saving={saving}
          configDir={appInfo.configDir}
          onThemeChange={handleThemeChange}
          onReset={handleReset}
          onOpenConfigDir={handleOpenConfigDir}
        />
      ) : page === 'about' ? (
        <AboutPage appInfo={appInfo} onOpenConfigDir={handleOpenConfigDir} />
      ) : (
        <OverviewPage appInfo={appInfo} theme={theme} onNavigate={setPage} />
      )
  } else {
    content = null
  }

  return (
    <div className="app-shell">
      <Sidebar page={page} appInfo={appInfo} onNavigate={setPage} />
      <div className="app-main">
        <main className="app-content">{content}</main>
        <StatusBar appInfo={appInfo} theme={theme} />
      </div>
      {notice && (
        <div className={`toast toast--${notice.kind}`} role="status">
          <span>{notice.message}</span>
          <button
            type="button"
            className="toast__close"
            aria-label="Dismiss notification"
            onClick={() => setNotice(null)}
          >
            ×
          </button>
        </div>
      )}
    </div>
  )
}

export default App
