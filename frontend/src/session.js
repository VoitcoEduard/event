import { reactive } from 'vue'
import { safeLocalRemove } from './utils/storage.js'

export const session = reactive({
  loaded: false,
  user: null,
  csrfToken: '',
  expiresAt: null,
  mode: null,
  pendingAccessRequests: 0
})
let requestVersion = 0
let pendingLoad = null

// Global role hierarchy: owner > admin > host. Unknown roles rank 0 and
// never satisfy a requirement; unknown requirements are never satisfied.
export const ROLE_RANK = { host: 1, admin: 2, owner: 3 }

export function hasMinRole(userOrRole, minRole) {
  const required = ROLE_RANK[minRole]
  if (!required) return false
  const role = typeof userOrRole === 'string' ? userOrRole : userOrRole?.role
  return (ROLE_RANK[role] ?? 0) >= required
}

export const isHostOrAbove = (user) => hasMinRole(user, 'host')
export const isAdminOrAbove = (user) => hasMinRole(user, 'admin')
export const isOwner = (user) => hasMinRole(user, 'owner')

export function loadSession(force = false) {
  safeLocalRemove('adminToken')
  if (session.loaded && !force) return Promise.resolve(session.user)
  if (pendingLoad && !force) return pendingLoad
  const version = ++requestVersion
  const load = (async () => {
    const response = await fetch('/auth/me', { credentials: 'same-origin', cache: 'no-store' })
    if (response.status === 401) {
      if (version === requestVersion) {
        session.loaded = true
        session.user = null
        session.csrfToken = ''
        session.expiresAt = null
        session.pendingAccessRequests = 0
      }
      return session.user
    }
    if (!response.ok) throw new Error('Session unavailable')
    const data = await response.json()
    if (!data?.user || typeof data.user !== 'object') throw new Error('Session unavailable')
    if (version === requestVersion) {
      session.loaded = true
      session.user = data.user
      session.csrfToken = data.csrfToken
      session.expiresAt = data.expiresAt
      session.pendingAccessRequests = Number.isInteger(data.pendingAccessRequests) ? data.pendingAccessRequests : 0
    }
    return session.user
  })()
  pendingLoad = load
  void load.finally(() => { if (pendingLoad === load) pendingLoad = null }).catch(() => {})
  return load
}

export async function loadAuthMode() {
  if (session.mode) return session.mode
  const response = await fetch('/auth/config', { cache: 'no-store' })
  if (!response.ok) throw new Error('Authentication configuration unavailable')
  const data = await response.json()
  if (data?.mode !== 'dev' && data?.mode !== 'google') {
    throw new Error('Authentication configuration unavailable')
  }
  session.mode = data.mode
  return session.mode
}

export async function signOut() {
  const response = await fetch('/auth/logout', {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'X-CSRF-Token': session.csrfToken }
  })
  if (!response.ok && response.status !== 401) throw new Error('Logout failed')
  ++requestVersion
  session.loaded = true
  session.user = null
  session.csrfToken = ''
  session.expiresAt = null
  session.pendingAccessRequests = 0
}

export async function listAdminUsers(page = 0) {
  const response = await fetch(`/auth/users?page=${page}`, { credentials: 'same-origin', cache: 'no-store' })
  if (!response.ok) throw new Error('Users unavailable')
  return response.json()
}

export async function updateAdminUser(id, payload) {
  const response = await fetch(`/auth/users/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrfToken },
    body: JSON.stringify(payload)
  })
  if (!response.ok) throw new Error('User update failed')
}

export async function setAdminStatus(id, status) {
  return updateAdminUser(id, { status })
}

export async function getMyAccessRequest() {
  const response = await fetch('/auth/access-request', { credentials: 'same-origin', cache: 'no-store' })
  if (!response.ok) throw new Error('Access request unavailable')
  const data = await response.json()
  return data?.request ?? null
}

export async function submitAccessRequest({ organization = '', message = '' }) {
  const response = await fetch('/auth/access-request', {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrfToken },
    body: JSON.stringify({ organization, message })
  })
  if (!response.ok) {
    const err = new Error('Access request submission failed')
    err.status = response.status
    throw err
  }
  const data = await response.json()
  return data?.request ?? null
}

export async function withdrawAccessRequest() {
  const response = await fetch('/auth/access-request', {
    method: 'DELETE',
    credentials: 'same-origin',
    headers: { 'X-CSRF-Token': session.csrfToken }
  })
  if (!response.ok && response.status !== 404) throw new Error('Withdraw failed')
}

export async function listAccessRequests(status = 'all') {
  const query = status ? `?status=${encodeURIComponent(status)}` : ''
  const response = await fetch(`/auth/access-requests${query}`, { credentials: 'same-origin', cache: 'no-store' })
  if (!response.ok) throw new Error('Access requests unavailable')
  const data = await response.json()
  if (Number.isInteger(data?.pendingCount)) {
    session.pendingAccessRequests = data.pendingCount
  }
  return data
}

export async function decideAccessRequest(id, { decision, reviewNote = '' }) {
  const response = await fetch(`/auth/access-requests/${encodeURIComponent(id)}/decision`, {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrfToken },
    body: JSON.stringify({ decision, reviewNote })
  })
  if (!response.ok) {
    const err = new Error('Decision failed')
    err.status = response.status
    throw err
  }
  const data = await response.json()
  return data?.request ?? null
}
