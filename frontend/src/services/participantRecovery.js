import { API_BASE_URL, getAuthHeaders } from '../utils'

async function parseResponse(response) {
  if (!response.ok) {
    const message = (await response.text()).trim() || `HTTP ${response.status}`
    const error = new Error(message)
    error.status = response.status
    throw error
  }
  return response.json()
}

export const formatRecoveryCode = (code) => {
  const cleaned = String(code || '').toUpperCase().replace(/[^A-Z0-9]/g, '')
  if (cleaned.length === 6) return `${cleaned.slice(0, 3)}-${cleaned.slice(3)}`
  return cleaned
}

export const createParticipantRecovery = async (eventId, participantId) => {
  const response = await fetch(
    `${API_BASE_URL}/events/${encodeURIComponent(eventId)}/participants/${encodeURIComponent(participantId)}/recovery`,
    {
      method: 'POST',
      credentials: 'same-origin',
      headers: { ...getAuthHeaders() },
    },
  )
  return parseResponse(response)
}

export const relinkParticipant = async (eventId, fromParticipantId, toParticipantId) => {
  const response = await fetch(
    `${API_BASE_URL}/events/${encodeURIComponent(eventId)}/participants/relink`,
    {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
      body: JSON.stringify({ fromParticipantId, toParticipantId }),
    },
  )
  return parseResponse(response)
}

export const claimParticipantRelink = async (eventId, fromUserId, fromSecret, relinkId = '') => {
  const response = await fetch(
    `${API_BASE_URL}/events/${encodeURIComponent(eventId)}/participants/relink/claim`,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ fromUserId, fromSecret, relinkId }),
    },
  )
  return parseResponse(response)
}

export const redeemParticipantRecovery = async ({ token = '', code = '', eventId = '' }) => {
  const response = await fetch(`${API_BASE_URL}/events/recovery/redeem`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ token, code, eventId }),
  })
  return parseResponse(response)
}
