import { sanitizeAdminReturnTo } from '../router/index.js'

export {
  IMPORTABLE_TEMPLATE_TYPES,
  resolveTemplateModuleType,
  isImportableTemplate,
  getTemplateTypeIcon,
  getTemplateItemCount,
  formatTemplateCountLabel,
  normalizeWrongPictureRound,
  sanitizeTemplateQuestions
} from './templateHelpers.js'

export const LIBRARY_TABS = [
  { id: 'quizzes', moduleType: 'quiz', labelKey: 'library.tabs.quizzes', icon: 'quiz', kind: 'template' },
  { id: 'simple-quiz', moduleType: 'simple_quiz', labelKey: 'library.tabs.simple_quiz', icon: 'message', kind: 'template' },
  { id: 'forms', moduleType: 'form', labelKey: 'library.tabs.forms', icon: 'form', kind: 'template' },
  { id: 'wrong-pictures', moduleType: 'wrong_pictures', labelKey: 'library.tabs.wrong_pictures', icon: 'search', kind: 'template' },
  { id: 'screensavers', moduleType: 'screensaver', labelKey: 'library.tabs.screensavers', icon: 'image', kind: 'media' },
  { id: 'music', moduleType: 'music', labelKey: 'library.tabs.music', icon: 'music', kind: 'media' }
]

const TAB_ALIASES = {
  quizzes: 'quizzes',
  quiz: 'quizzes',
  'simple-quiz': 'simple-quiz',
  simple_quiz: 'simple-quiz',
  forms: 'forms',
  form: 'forms',
  'wrong-pictures': 'wrong-pictures',
  wrong_pictures: 'wrong-pictures',
  screensavers: 'screensavers',
  screensaver: 'screensavers',
  music: 'music'
}

export function resolveLibraryTab(rawTab, fallback = 'quizzes') {
  const value = Array.isArray(rawTab) ? rawTab[0] : rawTab
  const key = String(value || '').trim().toLowerCase()
  return TAB_ALIASES[key] || fallback
}

export function getLibraryTabConfig(rawTab) {
  const id = resolveLibraryTab(rawTab)
  return LIBRARY_TABS.find(tab => tab.id === id) || LIBRARY_TABS[0]
}

export function resolveSafeReturnTo(rawReturnTo, targetRouter) {
  const raw = Array.isArray(rawReturnTo) ? rawReturnTo[0] : rawReturnTo
  if (typeof raw !== 'string' || !targetRouter) return null
  const trimmed = raw.trim()
  if (
    !trimmed ||
    !trimmed.startsWith('/') ||
    trimmed.startsWith('//') ||
    trimmed.includes('\\') ||
    /[\u0000-\u001f\u007f]/.test(trimmed)
  ) {
    return null
  }

  const hasAuthMeta = targetRouter.getRoutes?.().some(
    record => Boolean(record.meta?.requiresAuth || record.meta?.minRole)
  )
  if (hasAuthMeta) {
    return sanitizeAdminReturnTo(trimmed, targetRouter)
  }

  try {
    const parsed = new URL(trimmed, 'http://localhost')
    if (parsed.origin !== 'http://localhost') return null
    if (parsed.pathname !== '/admin' && !parsed.pathname.startsWith('/admin/')) return null
    const candidate = `${parsed.pathname}${parsed.search}${parsed.hash}`
    const resolved = targetRouter.resolve(candidate)
    return resolved?.matched?.length ? resolved.fullPath : null
  } catch {
    return null
  }
}
