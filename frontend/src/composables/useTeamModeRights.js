import { ref, watch, onUnmounted, unref } from 'vue'
import { teamsActivity } from '../services/teamsActivity'
import { DEFAULT_RESPONDER_ROLE_ID } from '../utils/teamsActivity'

const POLL_BASE_MS = 4000
const POLL_WS_SAFETY_MS = 30000
const POLL_JITTER_MS = 750
const POLL_MAX_BACKOFF_MS = 30000

// Rights of the current participant in a team-mode game module, resolved
// against the source Teams activity. Supports either an explicit Teams-level
// roleId or (when roleId is empty) a per-module responder bound to targetModuleId.
// sourceModuleId / roleId / targetModuleId may be refs that become known after
// the first game-state message arrives.
export function useTeamModeRights(eventId, sourceModuleId, roleId, targetModuleId = '') {
  const hasTeam = ref(false)
  const teamId = ref('')
  const teamName = ref('')
  const teamColor = ref('')
  const myName = ref('')
  const isResponder = ref(false)
  const responderName = ref('')
  const claiming = ref(false)
  const rightsLoaded = ref(false)
  const actionError = ref('')
  let timer = null
  let stopped = false
  let inFlight = false
  let inFlightPromise = null
  let consecutiveFailures = 0
  let seq = 0
  let serverPushActive = false

  function applyServerContext(ctx) {
    if (!ctx || typeof ctx !== 'object') return
    seq++
    serverPushActive = true
    consecutiveFailures = 0
    if (!ctx.enabled) {
      hasTeam.value = false
      teamId.value = ''
      teamName.value = ''
      teamColor.value = ''
      isResponder.value = false
      responderName.value = ''
      rightsLoaded.value = true
      clearTimer()
      return
    }
    if (ctx.rightsError) {
      // Keep fail-closed state on transient DB errors and trigger fallback poll.
      isResponder.value = false
      rightsLoaded.value = false
      serverPushActive = false
      scheduleNext()
      return
    }
    hasTeam.value = Boolean(ctx.inTeam && ctx.teamId)
    teamId.value = ctx.teamId || ''
    teamName.value = ctx.teamName || ''
    teamColor.value = ctx.teamColor || ''
    isResponder.value = Boolean(ctx.canAnswer)
    responderName.value = isResponder.value ? '' : (ctx.responderName || '')
    actionError.value = ''
    rightsLoaded.value = true
    scheduleNext()
  }

  function applyState(state) {
    const role = unref(roleId)
    const target = unref(targetModuleId)
    const myTeamId = state?.myTeamId || ''
    const team = (state?.teams || []).find((row) => row.id === myTeamId) || null
    hasTeam.value = Boolean(team)
    teamId.value = team?.id || ''
    teamName.value = team?.name || ''
    teamColor.value = team?.color || ''
    myName.value = state?.myName || ''
    if (role === DEFAULT_RESPONDER_ROLE_ID) {
      isResponder.value = Boolean(state?.isDefaultResponder)
      responderName.value = isResponder.value ? '' : (state?.defaultResponderName || '')
    } else if (role) {
      isResponder.value = state?.myRoleId === role
      const slot = (team?.roleSlots || []).find((row) => row.roleId === role)
      responderName.value = isResponder.value ? '' : (slot?.holderName || '')
    } else if (target) {
      isResponder.value = Boolean(state?.isModuleResponder)
      responderName.value = isResponder.value ? '' : (state?.moduleResponderName || '')
    } else {
      isResponder.value = false
      responderName.value = ''
    }
    rightsLoaded.value = true
  }

  function clearTimer() {
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
  }

  function nextPollDelay() {
    const baseDelay = serverPushActive ? POLL_WS_SAFETY_MS : POLL_BASE_MS
    const base = Math.min(POLL_MAX_BACKOFF_MS, baseDelay * (2 ** consecutiveFailures))
    const jitter = Math.round((Math.random() * 2 - 1) * Math.min(POLL_JITTER_MS, base * 0.2))
    return Math.max(1000, base + jitter)
  }

  function scheduleNext() {
    clearTimer()
    if (stopped || !unref(sourceModuleId)) return
    if (typeof document !== 'undefined' && document.visibilityState === 'hidden') return
    timer = setTimeout(() => {
      timer = null
      void refresh()
    }, nextPollDelay())
  }

  async function refresh() {
    const source = unref(sourceModuleId)
    if (stopped || !source) return
    if (inFlight && inFlightPromise) return inFlightPromise
    if (inFlight) return
    clearTimer()
    const role = unref(roleId)
    const target = !role ? unref(targetModuleId) : ''
    const mySeq = ++seq
    inFlight = true
    const req = (async () => {
      try {
        const state = target
          ? await teamsActivity.state(eventId, source, target, { lite: true })
          : await teamsActivity.state(eventId, source, '', { lite: true })
        if (stopped || mySeq !== seq) return
        consecutiveFailures = 0
        applyState(state)
      } catch {
        consecutiveFailures = Math.min(consecutiveFailures + 1, 4)
      } finally {
        inFlight = false
        if (inFlightPromise === req) inFlightPromise = null
        scheduleNext()
      }
    })()
    inFlightPromise = req
    return req
  }

  async function claim() {
    const source = unref(sourceModuleId)
    const role = unref(roleId)
    const target = unref(targetModuleId)
    if (claiming.value || !source || (!role && !target)) return false
    claiming.value = true
    actionError.value = ''
    const mySeq = ++seq
    try {
      const nextState = role
        ? await teamsActivity.claimRole(eventId, source, role)
        : await teamsActivity.claimModuleResponder(eventId, source, target)
      if (stopped || mySeq !== seq) return false
      consecutiveFailures = 0
      if (nextState && typeof nextState === 'object') {
        applyState(nextState)
      } else {
        await refresh()
      }
      return true
    } catch (err) {
      if (!stopped && mySeq === seq) {
        actionError.value = err?.message || 'Не удалось переключить роль'
      }
      return false
    } finally {
      claiming.value = false
      scheduleNext()
    }
  }

  async function release() {
    const source = unref(sourceModuleId)
    const role = unref(roleId)
    const target = unref(targetModuleId)
    if (claiming.value || !source || (!role && !target)) return false
    claiming.value = true
    actionError.value = ''
    const mySeq = ++seq
    try {
      const nextState = role
        ? await teamsActivity.releaseRole(eventId, source, role)
        : await teamsActivity.releaseModuleResponder(eventId, source, target)
      if (stopped || mySeq !== seq) return false
      consecutiveFailures = 0
      if (nextState && typeof nextState === 'object') {
        applyState(nextState)
      } else {
        await refresh()
      }
      return true
    } catch (err) {
      if (!stopped && mySeq === seq) {
        actionError.value = err?.message || 'Не удалось освободить роль'
      }
      return false
    } finally {
      claiming.value = false
      scheduleNext()
    }
  }

  function resetRights(source) {
    hasTeam.value = false
    teamId.value = ''
    teamName.value = ''
    teamColor.value = ''
    myName.value = ''
    isResponder.value = false
    responderName.value = ''
    actionError.value = ''
    rightsLoaded.value = !source
    consecutiveFailures = 0
    serverPushActive = false
  }

  function onVisibilityChange() {
    if (stopped || !unref(sourceModuleId)) return
    if (document.visibilityState === 'hidden') {
      clearTimer()
    } else {
      void refresh()
    }
  }

  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', onVisibilityChange)
  }

  watch(
    () => [unref(sourceModuleId), unref(roleId), unref(targetModuleId)],
    ([source]) => {
      seq++
      clearTimer()
      resetRights(source)
      if (source) void refresh()
    },
    { immediate: true },
  )

  onUnmounted(() => {
    stopped = true
    clearTimer()
    if (typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', onVisibilityChange)
    }
  })

  return { hasTeam, teamId, teamName, teamColor, myName, isResponder, responderName, claiming, rightsLoaded, actionError, claim, release, refresh, applyServerContext }
}
