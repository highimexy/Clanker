export type Page = 'overview' | 'settings' | 'about'

export type Theme = 'system' | 'light' | 'dark'

export const THEME_OPTIONS: Theme[] = ['system', 'light', 'dark']

export function isTheme(value: unknown): value is Theme {
  return value === 'system' || value === 'light' || value === 'dark'
}

export function isPage(value: unknown): value is Page {
  return value === 'overview' || value === 'settings' || value === 'about'
}

export function themeLabel(theme: Theme): string {
  switch (theme) {
    case 'light':
      return 'Light'
    case 'dark':
      return 'Dark'
    default:
      return 'System'
  }
}

export function errorMessage(error: unknown): string {
  if (error instanceof Error && error.message) {
    return error.message
  }
  if (typeof error === 'string' && error) {
    return error
  }
  return 'An unexpected error occurred.'
}
