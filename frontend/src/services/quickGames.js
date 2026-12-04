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
    const detail = (await response.text()).trim()
    throw new Error(detail || `HTTP ${response.status}`)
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
    const detail = (await response.text()).trim()
    throw new Error(detail || `HTTP ${response.status}`)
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
    const detail = (await response.text()).trim()
    throw new Error(detail || `HTTP ${response.status}`)
  }
  return response.json()
}
