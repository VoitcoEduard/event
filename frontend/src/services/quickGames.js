import { API_BASE_URL, getAuthHeaders } from '../utils'

export async function listActiveQuickGames() {
  const response = await fetch(`${API_BASE_URL}/quick-games/active`, {
    credentials: 'same-origin',
    cache: 'no-store'
  })
  if (!response.ok) {
    throw new Error(`HTTP ${response.status}`)
  }
  const data = await response.json()
  return Array.isArray(data) ? data : []
}

export async function launchQuickGame(templateId) {
  const response = await fetch(
    `${API_BASE_URL}/quick-games/${encodeURIComponent(templateId)}/launch`,
    {
      method: 'POST',
      credentials: 'same-origin',
      headers: {
        'Content-Type': 'application/json',
        ...getAuthHeaders()
      },
      body: '{}'
    }
  )
  if (!response.ok) {
    const raw = (await response.text()).trim()
    let parsed = null
    if (raw) {
      try {
        parsed = JSON.parse(raw)
      } catch {
        // Plain text error body
      }
    }
    const detail = parsed?.message || parsed?.error || raw
    const err = new Error(detail || `HTTP ${response.status}`)
    err.status = response.status
    if (parsed?.error) {
      err.code = parsed.error
    } else if (response.status === 503) {
      err.code = 'service_busy'
    }
    throw err
  }
  return response.json()
}

export async function endQuickGame(eventId) {
  const response = await fetch(
    `${API_BASE_URL}/quick-games/${encodeURIComponent(eventId)}/end`,
    {
      method: 'POST',
      credentials: 'same-origin',
      headers: {
        'Content-Type': 'application/json',
        ...getAuthHeaders()
      },
      body: '{}'
    }
  )
  if (!response.ok) {
    const raw = (await response.text()).trim()
    let parsed = null
    if (raw) {
      try {
        parsed = JSON.parse(raw)
      } catch {
        // Plain text error body
      }
    }
    const detail = parsed?.message || parsed?.error || raw
    const err = new Error(detail || `HTTP ${response.status}`)
    err.status = response.status
    if (parsed?.error) {
      err.code = parsed.error
    } else if (response.status === 503) {
      err.code = 'service_busy'
    }
    throw err
  }
  return response.json()
}

export async function duplicateTemplate(templateId, name = '') {
  const response = await fetch(
    `${API_BASE_URL}/templates/${encodeURIComponent(templateId)}/duplicate`,
    {
      method: 'POST',
      credentials: 'same-origin',
      headers: {
        'Content-Type': 'application/json',
        ...getAuthHeaders()
      },
      body: JSON.stringify(name ? { name } : {})
    }
  )
  if (!response.ok) {
    const raw = (await response.text()).trim()
    let parsed = null
    if (raw) {
      try {
        parsed = JSON.parse(raw)
      } catch {
        // Plain text error body
      }
    }
    const detail = parsed?.message || parsed?.error || raw
    const err = new Error(detail || `HTTP ${response.status}`)
    err.status = response.status
    if (parsed?.error) {
      err.code = parsed.error
    } else if (response.status === 503) {
      err.code = 'service_busy'
    }
    throw err
  }
  return response.json()
}
