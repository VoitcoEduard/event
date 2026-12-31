import { session, signOut } from '../session'

export const API_BASE_URL = import.meta.env.VITE_API_URL ?? ''

export const normalizeTemplates = (payload) => {
  if (Array.isArray(payload)) return payload
  if (payload == null) return []
  if (Array.isArray(payload?.templates)) return payload.templates
  if (Array.isArray(payload?.data)) return payload.data
  throw new TypeError('Unexpected /templates response: expected an array')
}

const isTabScopedSession = () => {
  try {
    if (typeof sessionStorage !== 'undefined' && sessionStorage.getItem('tabSession') === '1') {
      return true
    }
    if (typeof window !== 'undefined' && window.location?.search) {
      const params = new URLSearchParams(window.location.search)
      if (params.get('tabSession') === '1') {
        try { if (typeof sessionStorage !== 'undefined') sessionStorage.setItem('tabSession', '1') } catch { }
        return true
      }
    }
  } catch { }
  return false
}

const readStorageKey = (key) => {
  const tabOnly = isTabScopedSession()
  if (tabOnly) {
    try {
      if (typeof sessionStorage !== 'undefined') {
        const val = sessionStorage.getItem(key)
        if (val) return val
      }
    } catch { }
    return ''
  }
  try {
    if (typeof localStorage !== 'undefined') {
      const val = localStorage.getItem(key)
      if (val) return val
    }
  } catch { }
  try {
    if (typeof sessionStorage !== 'undefined') {
      const legacy = sessionStorage.getItem(key)
      if (legacy) {
        try { if (typeof localStorage !== 'undefined') localStorage.setItem(key, legacy) } catch { }
        return legacy
      }
    }
  } catch { }
  return ''
}

const writeStorageKey = (key, value) => {
  const tabOnly = isTabScopedSession()
  if (!tabOnly) {
    try { if (typeof localStorage !== 'undefined') localStorage.setItem(key, value) } catch { }
  }
  try { if (typeof sessionStorage !== 'undefined') sessionStorage.setItem(key, value) } catch { }
}

let temporaryUserId = ''

export const setUserId = (id) => {
  temporaryUserId = id
  writeStorageKey('userId', id)
}

export const getUserId = () => {
  const stored = readStorageKey('userId')
  if (stored) return stored
  if (!temporaryUserId) setUserId(newUUID())
  return temporaryUserId
}

export const newUUID = () => {
  if (typeof crypto !== 'undefined' && crypto.randomUUID) return crypto.randomUUID()
  const bytes = new Uint8Array(16)
  crypto.getRandomValues(bytes)
  bytes[6] = (bytes[6] & 0x0f) | 0x40
  bytes[8] = (bytes[8] & 0x3f) | 0x80
  const hex = Array.from(bytes, b => b.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}

const temporaryParticipantSecrets = new Map()

export const setParticipantSecret = (eventId, secret) => {
  temporaryParticipantSecrets.set(eventId, secret)
  writeStorageKey(`participantSecret:${eventId}`, secret)
}

export const getParticipantSecret = (eventId) => {
  return readStorageKey(`participantSecret:${eventId}`) || temporaryParticipantSecrets.get(eventId) || ''
}

let temporaryUserName = ''

export const getUserName = () => {
  return readStorageKey('userName') || temporaryUserName
}

export const setUserName = (name) => {
  temporaryUserName = name
  writeStorageKey('userName', name)
}

export const applyRestoredIdentity = ({ eventId, userId, joinSecret, displayName }) => {
  const previousUserId = readStorageKey('userId') || temporaryUserId
  if (userId) setUserId(userId)
  if (eventId && joinSecret) setParticipantSecret(eventId, joinSecret)
  if (displayName !== undefined && displayName !== null && String(displayName).trim() !== '') {
    setUserName(String(displayName).trim())
  }
  if (eventId && userId && previousUserId && previousUserId !== userId && !isTabScopedSession()) {
    try {
      if (typeof localStorage !== 'undefined') {
        const prefix = `sq-identity:${eventId}:`
        const toRemove = []
        for (let i = 0; i < localStorage.length; i++) {
          const k = localStorage.key(i)
          if (k && k.startsWith(prefix)) toRemove.push(k)
        }
        toRemove.forEach((k) => localStorage.removeItem(k))
      }
    } catch { }
  }
}

export const getAuthHeaders = () => {
	return session.csrfToken ? { 'X-CSRF-Token': session.csrfToken } : {}
}

export const logout = async (router) => {
	await signOut()
	if (router) router.push('/login')
}
