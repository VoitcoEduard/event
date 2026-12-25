import { soloRequest } from './soloGames'

function builtinRequest(path, { method = 'GET', sessionToken = '', includePlayer = false, body } = {}) {
  const headers = sessionToken ? { 'X-Solo-Session-Token': sessionToken } : {}
  return soloRequest(path, {
    method,
    headers,
    body,
    includePlayer,
    resetOn401: includePlayer && !sessionToken
  })
}

/**
 * Fetch language metadata, pool counts, modes, and AI judge status for a built-in solo game.
 * @param {string} slug
 * @param {{ lang?: string, topic?: string }} [params]
 */
export function getBuiltinMeta(slug, { lang = 'en', topic = '' } = {}) {
  const qs = new URLSearchParams({ lang: lang || 'en' })
  if (topic) qs.set('topic', topic)
  return builtinRequest(`/solo/builtin/${encodeURIComponent(slug)}/meta?${qs.toString()}`)
}

/**
 * Start a new server-verified session for a built-in solo game.
 * @param {string} slug
 * @param {object} [payload]
 */
export function createBuiltinSession(slug, payload = {}) {
  return builtinRequest(`/solo/builtin/${encodeURIComponent(slug)}/sessions`, {
    method: 'POST',
    body: payload
  })
}

/**
 * Request a hint for the active round if supported by the game.
 */
export function requestBuiltinHint(slug, sessionId, sessionToken, payload = {}) {
  return builtinRequest(
    `/solo/builtin/${encodeURIComponent(slug)}/sessions/${encodeURIComponent(sessionId)}/hint`,
    {
      method: 'POST',
      sessionToken,
      body: payload
    }
  )
}

/**
 * Submit an answer for the active round/step. Automatically records the run on completion if player credentials exist.
 */
export function submitBuiltinAnswer(slug, sessionId, sessionToken, payload = {}) {
  return builtinRequest(
    `/solo/builtin/${encodeURIComponent(slug)}/sessions/${encodeURIComponent(sessionId)}/answer`,
    {
      method: 'POST',
      sessionToken,
      includePlayer: true,
      body: payload
    }
  )
}

/**
 * End an active built-in session early (e.g. quitting an endless run) and return summary/claim info.
 */
export function finishBuiltinSession(slug, sessionId, sessionToken) {
  return builtinRequest(
    `/solo/builtin/${encodeURIComponent(slug)}/sessions/${encodeURIComponent(sessionId)}/finish`,
    {
      method: 'POST',
      sessionToken,
      includePlayer: true
    }
  )
}

/**
 * Claim a finished guest session's server-verified score after setting a nickname.
 */
export function claimBuiltinScore(slug, sessionId, sessionToken) {
  return builtinRequest(
    `/solo/builtin/${encodeURIComponent(slug)}/sessions/${encodeURIComponent(sessionId)}/claim`,
    {
      method: 'POST',
      sessionToken,
      includePlayer: true
    }
  )
}
