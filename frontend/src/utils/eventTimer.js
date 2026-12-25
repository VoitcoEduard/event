export function formatTimerClock(ms) {
  const totalSec = Math.max(0, Math.ceil(ms / 1000))
  const h = Math.floor(totalSec / 3600)
  const m = Math.floor((totalSec % 3600) / 60)
  const s = totalSec % 60
  const pad = (n) => String(n).padStart(2, '0')
  return h > 0 ? `${pad(h)}:${pad(m)}:${pad(s)}` : `${pad(m)}:${pad(s)}`
}

export function formatTimerElapsed(ms) {
  const totalSec = Math.max(0, Math.floor(ms / 1000))
  const h = Math.floor(totalSec / 3600)
  const m = Math.floor((totalSec % 3600) / 60)
  const s = totalSec % 60
  const pad = (n) => String(n).padStart(2, '0')
  return h > 0 ? `${pad(h)}:${pad(m)}:${pad(s)}` : `${pad(m)}:${pad(s)}`
}

/**
 * Pure deterministic timer state calculator shared by display, panel, and tests.
 */
export function computeTimerMetrics(timer, nowMs) {
  if (!timer) {
    return {
      effectiveStatus: 'idle',
      displayText: '00:00',
      isLong: false,
      progress: 0,
      remainingMs: 0,
      elapsedMs: 0,
      isLow: false,
      isFinished: false,
      isPaused: false,
      isLocked: false
    }
  }

  const mode = timer.mode || 'countdown'
  const rawStatus = timer.status || 'idle'
  const initialMs = Math.max(1000, Number(timer.initialDurationMs || (timer.durationSec || 0) * 1000 || 1000))
  const endsAtMs = timer.endsAt ? Date.parse(timer.endsAt) : null
  const startedAtMs = timer.startedAt ? Date.parse(timer.startedAt) : null
  const pausedMs = Math.max(0, Number(timer.pausedMs || 0))
  const thresholdMs = Math.max(1, Number(timer.pulseThresholdSec || 15)) * 1000

  let effectiveStatus = rawStatus
  if (rawStatus === 'running' && mode !== 'stopwatch' && endsAtMs !== null && Number.isFinite(endsAtMs) && nowMs >= endsAtMs) {
    effectiveStatus = 'finished'
  }

  let remainingMs = 0
  let elapsedMs = 0
  let displayText = '00:00'
  let progress = null

  if (mode === 'stopwatch') {
    if (effectiveStatus === 'running' && startedAtMs !== null && Number.isFinite(startedAtMs)) {
      elapsedMs = Math.max(0, nowMs - startedAtMs)
    } else if (effectiveStatus === 'paused') {
      elapsedMs = pausedMs
    } else {
      elapsedMs = 0
    }
    displayText = formatTimerElapsed(elapsedMs)
    progress = null
  } else {
    if (effectiveStatus === 'running' && endsAtMs !== null && Number.isFinite(endsAtMs)) {
      remainingMs = Math.max(0, endsAtMs - nowMs)
    } else if (effectiveStatus === 'paused' || effectiveStatus === 'idle') {
      remainingMs = pausedMs > 0 ? pausedMs : initialMs
    } else {
      remainingMs = 0
    }
    displayText = formatTimerClock(remainingMs)
    progress = Math.max(0, Math.min(1, remainingMs / initialMs))
  }

  const isFinished = effectiveStatus === 'finished'
  const isPaused = effectiveStatus === 'paused'
  const isLow = mode !== 'stopwatch' && effectiveStatus === 'running' && remainingMs > 0 && remainingMs <= thresholdMs
  const isLocked = effectiveStatus === 'running' || effectiveStatus === 'paused'

  return {
    effectiveStatus,
    displayText,
    isLong: displayText.length >= 8,
    progress,
    remainingMs,
    elapsedMs,
    isLow,
    isFinished,
    isPaused,
    isLocked
  }
}
