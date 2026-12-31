import { API_BASE_URL, getAuthHeaders, getUserId, newUUID } from '../utils'

export const teamsBase = (eventId, moduleId) => `${API_BASE_URL}/events/${encodeURIComponent(eventId)}/modules/${encodeURIComponent(moduleId)}/teams`
async function request(eventId, moduleId, path, body, admin = false) {
  const response = await fetch(`${teamsBase(eventId, moduleId)}/${path}`, {
    method: body === undefined ? 'GET' : 'POST',
    credentials: 'same-origin',
    headers: { ...(body === undefined ? {} : { 'Content-Type': 'application/json' }), ...(admin ? getAuthHeaders() : { 'X-Teams-Player': getUserId() }) },
    ...(body === undefined ? {} : { body: JSON.stringify(body) })
  })
  if (!response.ok) {
    const error = new Error((await response.text()).trim() || `HTTP ${response.status}`)
    error.status = response.status
    throw error
  }
  return response.json()
}
export const teamsActivity = {
  setVisibility: async (eventId, moduleId, isActive) => {
    const response = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(eventId)}/modules/${encodeURIComponent(moduleId)}/status`, {
      method: 'PUT',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
      body: JSON.stringify({ isActive })
    })
    if (!response.ok) throw new Error((await response.text()).trim() || `HTTP ${response.status}`)
  },
  state: (e, m, targetModuleId = '', options = {}) => {
    const params = []
    if (targetModuleId) params.push(`moduleId=${encodeURIComponent(targetModuleId)}`)
    if (options?.lite) params.push('lite=1')
    return request(e, m, params.length ? `state?${params.join('&')}` : 'state')
  },
  projector: async (e, m) => {
    const response = await fetch(`${teamsBase(e, m)}/projector`)
    if (!response.ok) throw new Error(await response.text())
    return response.json()
  },
  admin: (e, m) => request(e, m, 'admin', undefined, true),
  join: (e, m, name) => request(e, m, 'join', { name }),
  choose: (e, m, teamId) => request(e, m, 'choose', { teamId }),
  claimRole: (e, m, roleId) => request(e, m, 'role', { roleId, action: 'claim' }),
  releaseRole: (e, m, roleId) => request(e, m, 'role', { roleId, action: 'release' }),
  claimModuleResponder: (e, m, targetModuleId) => request(e, m, 'role', { targetModuleId, action: 'claim' }),
  releaseModuleResponder: (e, m, targetModuleId) => request(e, m, 'role', { targetModuleId, action: 'release' }),
  action: async (e, m, body) => {
    if (['award', 'undo'].includes(body.action) && !body.requestId) body.requestId = newUUID()
    try { return await request(e, m, 'actions', body, true) }
    catch (error) {
      if (error.status) throw error
      return request(e, m, 'actions', body, true)
    }
  }
}
