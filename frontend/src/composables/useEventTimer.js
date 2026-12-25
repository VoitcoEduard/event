import { ref, computed, onMounted, onUnmounted } from 'vue'
import { API_BASE_URL, getAuthHeaders } from '../utils/index.js'
import { computeTimerMetrics, formatTimerClock, formatTimerElapsed } from '../utils/eventTimer.js'

export { computeTimerMetrics, formatTimerClock, formatTimerElapsed }

const GRACE_CLOSE_MS = 500
const RESYNC_INTERVAL_MS = 5 * 60 * 1000
const TICK_MS = 250

const stores = new Map()

let sharedAudioCtx = null
const playedFinishKeys = new Set()

export function getOrCreateAudioContext() {
  if (typeof window === 'undefined') return null
  const Ctx = window.AudioContext || window.webkitAudioContext
  if (!Ctx) return null
  if (!sharedAudioCtx) {
    try {
      sharedAudioCtx = new Ctx()
    } catch {
      return null
    }
  }
  return sharedAudioCtx
}

export function isAudioContextSuspended() {
  const ctx = getOrCreateAudioContext()
  return Boolean(ctx && ctx.state === 'suspended')
}

export async function unlockTimerAudio() {
  const ctx = getOrCreateAudioContext()
  if (!ctx) return false
  if (ctx.state === 'suspended') {
    try {
      await ctx.resume()
    } catch {
      return false
    }
  }
  return ctx.state === 'running'
}

export function playTimerChime(volume = 0.75) {
  const ctx = getOrCreateAudioContext()
  if (!ctx || ctx.state !== 'running') return false
  const vol = Math.max(0, Math.min(1, Number.isFinite(volume) ? volume : 0.75))
  if (vol <= 0) return true
  try {
    const now = ctx.currentTime
    const notes = [523.25, 659.25, 783.99, 1046.5]
    notes.forEach((freq, i) => {
      const osc = ctx.createOscillator()
      const gain = ctx.createGain()
      osc.type = 'sine'
      osc.frequency.setValueAtTime(freq, now + i * 0.14)
      gain.gain.setValueAtTime(0.001, now + i * 0.14)
      gain.gain.exponentialRampToValueAtTime(0.18 * vol, now + i * 0.14 + 0.03)
      gain.gain.exponentialRampToValueAtTime(0.0001, now + i * 0.14 + 0.55)
      osc.connect(gain)
      gain.connect(ctx.destination)
      osc.start(now + i * 0.14)
      osc.stop(now + i * 0.14 + 0.58)
    })
    return true
  } catch {
    return false
  }
}

function createEventTimerStore(eventId) {
  const screenState = ref(null)
  const presets = ref([])
  const clockOffsetMs = ref(0)
  const nowMs = ref(Date.now())
  const isLoading = ref(false)
  const errorMessage = ref('')
  const audioBlocked = ref(false)
  const isExpanded = ref(false)
  const draft = ref({
    mode: 'countdown',
    style: 'minimal',
    durationSec: 300,
    targetTime: '19:30',
    kicker: '',
    title: '',
    subtitle: '',
    finishText: '',
    pulseEnabled: true,
    pulseThresholdSec: 15,
    soundEnabled: true,
    soundVolume: 0.75
  })

  let lastAppliedVersion = -1
  let lastSeenStatusByKey = new Map()
  let eventSource = null
  let tickTimer = null
  let resyncTimer = null
  let reconnectTimer = null
  let closeTimer = null
  let refCount = 0
  let reconnectDelay = 1000
  let isAdminMode = false
  let destroyed = false

  const activeTimer = computed(() => {
    const ss = screenState.value
    if (!ss || ss.currentView !== 'timer' || !ss.activeTimer) return null
    return ss.activeTimer
  })

  const adjustedNowMs = computed(() => nowMs.value + clockOffsetMs.value)

  const metrics = computed(() => computeTimerMetrics(activeTimer.value, adjustedNowMs.value))

  function updateAudioBlockedFlag() {
    const t = activeTimer.value
    audioBlocked.value = Boolean(t && t.soundEnabled && t.mode !== 'stopwatch' && isAudioContextSuspended())
  }

  function applyIncomingState(payload, rttMidMs = null) {
    if (!payload || typeof payload !== 'object') return false
    const incomingVersion = typeof payload.version === 'number' ? payload.version : 0
    if (lastAppliedVersion >= 0 && incomingVersion > 0 && incomingVersion <= lastAppliedVersion) {
      return false
    }

    if (payload.serverNow) {
      const serverMs = Date.parse(payload.serverNow)
      if (Number.isFinite(serverMs)) {
        if (rttMidMs !== null) {
          clockOffsetMs.value = serverMs - rttMidMs
        } else {
          const drift = serverMs - Date.now()
          if (Math.abs(drift) > 1500) {
            clockOffsetMs.value = drift
          }
        }
      }
    }

    const prevTimer = screenState.value?.activeTimer || null
    screenState.value = payload
    if (incomingVersion > lastAppliedVersion) {
      lastAppliedVersion = incomingVersion
    }

    const nextTimer = payload.currentView === 'timer' ? payload.activeTimer : null
    if (nextTimer) {
      const key = `${nextTimer.id}:${nextTimer.endsAt || ''}`
      const nextMetrics = computeTimerMetrics(nextTimer, Date.now() + clockOffsetMs.value)
      if (!lastSeenStatusByKey.has(key)) {
        // Record initial state on load so reloading an already-finished timer never replays chime.
        lastSeenStatusByKey.set(key, nextMetrics.effectiveStatus)
      }
      // Keep admin draft synced with active timer when first loaded
      if (!prevTimer || prevTimer.id !== nextTimer.id) {
        draft.value = {
          mode: nextTimer.mode || 'countdown',
          style: nextTimer.style || 'minimal',
          durationSec: nextTimer.durationSec || 300,
          targetTime: nextTimer.targetTime || '19:30',
          kicker: nextTimer.kicker || '',
          title: nextTimer.title || '',
          subtitle: nextTimer.subtitle || '',
          finishText: nextTimer.finishText || '',
          pulseEnabled: Boolean(nextTimer.pulseEnabled),
          pulseThresholdSec: Number(nextTimer.pulseThresholdSec || 15),
          soundEnabled: Boolean(nextTimer.soundEnabled),
          soundVolume: Number.isFinite(nextTimer.soundVolume) ? nextTimer.soundVolume : 0.75
        }
      }
    }
    updateAudioBlockedFlag()
    return true
  }

  function checkFinishTransition() {
    const t = activeTimer.value
    if (!t || t.mode === 'stopwatch' || !t.endsAt) return
    const key = `${t.id}:${t.endsAt}`
    const prev = lastSeenStatusByKey.get(key)
    const cur = computeTimerMetrics(t, Date.now() + clockOffsetMs.value).effectiveStatus
    lastSeenStatusByKey.set(key, cur)
    if (prev === 'running' && cur === 'finished' && t.soundEnabled && !playedFinishKeys.has(key)) {
      playedFinishKeys.add(key)
      const played = playTimerChime(t.soundVolume)
      if (!played) {
        updateAudioBlockedFlag()
      }
    }
  }

  async function fetchScreenState() {
    const t0 = Date.now()
    try {
      const res = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(eventId)}/screen-state`)
      const t1 = Date.now()
      if (!res.ok) return
      const data = await res.json()
      applyIncomingState(data, (t0 + t1) / 2)
    } catch {
      // Transient network error; SSE/resync will retry.
    }
  }

  async function fetchPresets() {
    if (!isAdminMode) return
    try {
      const res = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(eventId)}/timers`, {
        headers: { ...getAuthHeaders() }
      })
      if (!res.ok) return
      const data = await res.json()
      if (Array.isArray(data)) {
        presets.value = data
      }
    } catch {
      // Ignore transient error
    }
  }

  async function savePresets(nextPresets) {
    errorMessage.value = ''
    try {
      const res = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(eventId)}/timers`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
        body: JSON.stringify(nextPresets)
      })
      if (!res.ok) {
        const txt = await res.text()
        errorMessage.value = txt || 'Failed to save presets'
        return false
      }
      const saved = await res.json()
      presets.value = Array.isArray(saved) ? saved : nextPresets
      return true
    } catch {
      errorMessage.value = 'Network error'
      return false
    }
  }

  async function sendAction(action, payload = {}) {
    errorMessage.value = ''
    isLoading.value = true
    const t0 = Date.now()
    try {
      const body = { action, payload }
      if (screenState.value && typeof screenState.value.version === 'number') {
        body.expectedVersion = screenState.value.version
      }
      const res = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(eventId)}/timer/action`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
        body: JSON.stringify(body)
      })
      const t1 = Date.now()
      if (res.status === 409) {
        const latest = await res.json()
        applyIncomingState(latest, (t0 + t1) / 2)
        errorMessage.value = 'Timer state updated elsewhere, refreshed.'
        return false
      }
      if (!res.ok) {
        const txt = await res.text()
        errorMessage.value = txt || 'Timer action failed'
        return false
      }
      const data = await res.json()
      applyIncomingState(data, (t0 + t1) / 2)
      return true
    } catch {
      errorMessage.value = 'Network error'
      return false
    } finally {
      isLoading.value = false
    }
  }

  function openSSE() {
    if (destroyed || typeof EventSource === 'undefined' || eventSource) return
    const url = `${API_BASE_URL}/events/${encodeURIComponent(eventId)}/screen-stream`
    const es = new EventSource(url)
    eventSource = es

    es.onopen = () => {
      reconnectDelay = 1000
    }
    es.onmessage = (evt) => {
      try {
        const data = JSON.parse(evt.data)
        applyIncomingState(data, null)
      } catch {
        // Ignore malformed frame
      }
    }
    es.onerror = () => {
      es.close()
      if (eventSource === es) eventSource = null
      if (destroyed || refCount <= 0) return
      clearTimeout(reconnectTimer)
      reconnectTimer = setTimeout(() => {
        fetchScreenState()
        openSSE()
      }, reconnectDelay)
      reconnectDelay = Math.min(reconnectDelay * 2, 15000)
    }
  }

  function handleVisibility() {
    if (document.visibilityState === 'visible') {
      nowMs.value = Date.now()
      fetchScreenState()
      checkFinishTransition()
    }
  }

  function start(enableAdmin) {
    if (enableAdmin) isAdminMode = true
    if (closeTimer) {
      clearTimeout(closeTimer)
      closeTimer = null
    }
    refCount += 1
    if (refCount === 1) {
      destroyed = false
      fetchScreenState()
      if (isAdminMode) fetchPresets()
      openSSE()
      tickTimer = setInterval(() => {
        nowMs.value = Date.now()
        checkFinishTransition()
      }, TICK_MS)
      resyncTimer = setInterval(fetchScreenState, RESYNC_INTERVAL_MS)
      if (typeof document !== 'undefined') {
        document.addEventListener('visibilitychange', handleVisibility)
      }
    } else if (enableAdmin && presets.value.length === 0) {
      fetchPresets()
    }
  }

  function stop() {
    refCount = Math.max(0, refCount - 1)
    if (refCount === 0) {
      closeTimer = setTimeout(() => {
        if (refCount > 0) return
        destroyed = true
        if (eventSource) {
          eventSource.close()
          eventSource = null
        }
        clearInterval(tickTimer)
        clearInterval(resyncTimer)
        clearTimeout(reconnectTimer)
        tickTimer = null
        resyncTimer = null
        reconnectTimer = null
        if (typeof document !== 'undefined') {
          document.removeEventListener('visibilitychange', handleVisibility)
        }
        stores.delete(eventId)
      }, GRACE_CLOSE_MS)
    }
  }

  async function unlockAudio() {
    const ok = await unlockTimerAudio()
    updateAudioBlockedFlag()
    return ok
  }

  return {
    screenState,
    activeTimer,
    presets,
    draft,
    metrics,
    adjustedNowMs,
    isLoading,
    errorMessage,
    audioBlocked,
    isExpanded,
    applyIncomingState,
    fetchScreenState,
    fetchPresets,
    savePresets,
    sendAction,
    unlockAudio,
    start,
    stop
  }
}

export function useEventTimer(eventIdRef, { admin = false } = {}) {
  const getId = () => (typeof eventIdRef === 'function' ? eventIdRef() : (eventIdRef?.value ?? eventIdRef))
  const id = String(getId() || '')
  let store = stores.get(id)
  if (!store) {
    store = createEventTimerStore(id)
    stores.set(id, store)
  }

  onMounted(() => {
    if (id) store.start(admin)
  })
  onUnmounted(() => {
    if (id) store.stop()
  })

  return store
}
