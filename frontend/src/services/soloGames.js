import { API_BASE_URL, getAuthHeaders } from '../utils'
import { safeLocalGet, safeLocalRemove, safeLocalSet } from '../utils/storage'

const SOLO_PLAYER_STORAGE_KEY = 'soloPlayerCredentials'
let memoryPlayer = null

function normalizeStoredPlayer(raw) {
  if (!raw || typeof raw !== 'object') return null
  const id = typeof raw.id === 'string' ? raw.id.trim() : ''
  const playerToken = typeof raw.playerToken === 'string' ? raw.playerToken.trim() : ''
  const displayName = typeof raw.displayName === 'string' ? raw.displayName.trim() : ''
  if (!id || !playerToken) return null
  return { id, displayName, playerToken }
}

export function getStoredSoloPlayer() {
  const raw = safeLocalGet(SOLO_PLAYER_STORAGE_KEY, null)
  if (raw) {
    try {
      const parsed = normalizeStoredPlayer(JSON.parse(raw))
      if (parsed) {
        memoryPlayer = parsed
        return parsed
      }
    } catch {
      // Ignore malformed storage data and fall back to memoryPlayer
    }
  }
  return memoryPlayer ? { ...memoryPlayer } : null
}

function saveStoredSoloPlayer(player) {
  const normalized = normalizeStoredPlayer(player)
  if (!normalized) return null
  memoryPlayer = normalized
  safeLocalSet(SOLO_PLAYER_STORAGE_KEY, JSON.stringify(normalized))
  return { ...normalized }
}

export function clearSoloPlayer() {
  memoryPlayer = null
  safeLocalRemove(SOLO_PLAYER_STORAGE_KEY)
}

function getPlayerHeaders() {
  const player = getStoredSoloPlayer()
  if (!player) return {}
  return {
    'X-Solo-Player-ID': player.id,
    'X-Solo-Player-Token': player.playerToken
  }
}

async function parseErrorInfo(response) {
  const text = await response.text()
  if (!text) {
    return {
      message: `Request failed (${response.status})`,
      code: response.status === 503 ? 'service_busy' : ''
    }
  }
  try {
    const parsed = JSON.parse(text)
    const code = typeof parsed?.error === 'string' && parsed.error.trim()
      ? parsed.error.trim()
      : (response.status === 503 ? 'service_busy' : '')
    if (typeof parsed?.message === 'string' && parsed.message.trim()) {
      return { message: parsed.message, code }
    }
    if (code) {
      return { message: code, code }
    }
  } catch {
    // Response is plain text
  }
  return {
    message: text,
    code: response.status === 503 ? 'service_busy' : ''
  }
}

export async function soloRequest(path, { method = 'GET', headers = {}, body, credentials, includePlayer = false, resetOn401 = false } = {}) {
  const requestHeaders = { ...headers }
  let sentPlayerCreds = false

  if (includePlayer) {
    const playerHeaders = getPlayerHeaders()
    if (playerHeaders['X-Solo-Player-ID'] && playerHeaders['X-Solo-Player-Token']) {
      Object.assign(requestHeaders, playerHeaders)
      sentPlayerCreds = true
    }
  }

  const options = {
    method,
    headers: requestHeaders
  }
  if (credentials) options.credentials = credentials
  if (body !== undefined) {
    options.headers['Content-Type'] = 'application/json'
    options.body = JSON.stringify(body)
  }

  const response = await fetch(`${API_BASE_URL}${path}`, options)

  if (response.status === 401 && resetOn401 && sentPlayerCreds) {
    clearSoloPlayer()
  }

  if (!response.ok) {
    const { message, code } = await parseErrorInfo(response)
    const err = new Error(message)
    err.status = response.status
    if (code) err.code = code
    throw err
  }

  if (response.status === 204) return null
  const text = await response.text()
  return text ? JSON.parse(text) : null
}

export async function getSoloPlayer() {
  const stored = getStoredSoloPlayer()
  if (!stored) return null
  try {
    const data = await soloRequest('/solo/players/me', {
      includePlayer: true,
      resetOn401: true
    })
    if (data && data.id) {
      saveStoredSoloPlayer({
        id: data.id,
        displayName: data.displayName || stored.displayName,
        playerToken: stored.playerToken
      })
    }
    return data
  } catch (err) {
    if (err.status === 401) return null
    throw err
  }
}

export async function createSoloPlayer(displayName) {
  const data = await soloRequest('/solo/players', {
    method: 'POST',
    body: { displayName: String(displayName ?? '').trim() }
  })
  saveStoredSoloPlayer(data)
  return data
}

export async function updateSoloPlayerName(displayName) {
  const stored = getStoredSoloPlayer()
  const data = await soloRequest('/solo/players/me', {
    method: 'PATCH',
    body: { displayName: String(displayName ?? '').trim() },
    includePlayer: true,
    resetOn401: true
  })
  if (stored && data) {
    saveStoredSoloPlayer({
      id: data.id || stored.id,
      displayName: data.displayName,
      playerToken: stored.playerToken
    })
  }
  return data
}

export async function ensureSoloPlayer(displayName) {
  const stored = getStoredSoloPlayer()
  if (stored) {
    const trimmed = typeof displayName === 'string' ? displayName.trim() : ''
    if (trimmed && trimmed !== stored.displayName) {
      const updated = await updateSoloPlayerName(trimmed)
      return { ...stored, displayName: updated.displayName }
    }
    return stored
  }
  return createSoloPlayer(displayName)
}

export function listSoloGames() {
  return soloRequest('/solo/games')
}

export function getSoloGame(slugOrID) {
  return soloRequest(`/solo/games/${encodeURIComponent(slugOrID)}`)
}

export function getSoloLeaderboard(slugOrID, { board = '', limit = 25, offset = 0 } = {}) {
  const qs = new URLSearchParams({
    limit: String(limit),
    offset: String(offset)
  })
  if (board && board !== 'standard') qs.set('board', board)
  return soloRequest(`/solo/games/${encodeURIComponent(slugOrID)}/leaderboard?${qs.toString()}`, {
    includePlayer: true,
    resetOn401: true
  })
}

export function startSoloRun(slugOrID) {
  return soloRequest(`/solo/games/${encodeURIComponent(slugOrID)}/runs`, {
    method: 'POST',
    includePlayer: true,
    resetOn401: true
  })
}

export function getSoloRun(runId, runToken) {
  return soloRequest(`/solo/runs/${encodeURIComponent(runId)}`, {
    headers: runToken ? { 'X-Solo-Run-Token': runToken } : {},
    includePlayer: true
  })
}

export function submitSoloAnswer(runId, runToken, payload) {
  return soloRequest(`/solo/runs/${encodeURIComponent(runId)}/answer`, {
    method: 'POST',
    headers: runToken ? { 'X-Solo-Run-Token': runToken } : {},
    body: payload,
    includePlayer: true
  })
}

export function advanceSoloRun(runId, runToken) {
  return soloRequest(`/solo/runs/${encodeURIComponent(runId)}/next`, {
    method: 'POST',
    headers: runToken ? { 'X-Solo-Run-Token': runToken } : {},
    includePlayer: true
  })
}

export function finishSoloRun(runId, runToken) {
  return soloRequest(`/solo/runs/${encodeURIComponent(runId)}/finish`, {
    method: 'POST',
    headers: runToken ? { 'X-Solo-Run-Token': runToken } : {},
    includePlayer: true
  })
}

export function adminListSoloGames() {
  return soloRequest('/solo/admin/games', {
    credentials: 'same-origin',
    headers: { ...getAuthHeaders() }
  })
}

export function adminUpdateSoloGame(gameId, payload) {
  return soloRequest(`/solo/admin/games/${encodeURIComponent(gameId)}`, {
    method: 'PUT',
    credentials: 'same-origin',
    headers: { ...getAuthHeaders() },
    body: payload
  })
}

export function adminGetSoloLeaderboard(gameId, { board = '', limit = 50, offset = 0 } = {}) {
  const params = new URLSearchParams()
  if (board) params.set('board', board)
  if (limit !== undefined && limit !== null) params.set('limit', String(limit))
  if (offset) params.set('offset', String(offset))
  const qs = params.toString()
  return soloRequest(`/solo/admin/games/${encodeURIComponent(gameId)}/leaderboard${qs ? `?${qs}` : ''}`, {
    credentials: 'same-origin',
    headers: { ...getAuthHeaders() }
  })
}

export function adminResetSoloLeaderboard(gameId, board = '') {
  const normalized = String(board || '').trim()
  const qs = normalized ? `?board=${encodeURIComponent(normalized)}` : ''
  return soloRequest(`/solo/admin/games/${encodeURIComponent(gameId)}/leaderboard${qs}`, {
    method: 'DELETE',
    credentials: 'same-origin',
    headers: { ...getAuthHeaders() }
  })
}

export function adminDeleteSoloLeaderboardEntry(gameId, playerId, board = '') {
  const normalized = String(board || '').trim()
  const qs = normalized ? `?board=${encodeURIComponent(normalized)}` : ''
  return soloRequest(
    `/solo/admin/games/${encodeURIComponent(gameId)}/leaderboard/${encodeURIComponent(playerId)}${qs}`,
    {
      method: 'DELETE',
      credentials: 'same-origin',
      headers: { ...getAuthHeaders() }
    }
  )
}
