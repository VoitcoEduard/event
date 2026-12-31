import { ref, watch, onUnmounted, unref } from 'vue'
import { teamsActivity } from '../services/teamsActivity'

const POLL_MS = 4000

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
  let timer = null
  let stopped = false
  let seq = 0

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
    if (role) {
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
  }

  async function refresh() {
    const source = unref(sourceModuleId)
    if (stopped || !source) return
    const role = unref(roleId)
    const target = !role ? unref(targetModuleId) : ''
    const mySeq = ++seq
    try {
      const state = target
        ? await teamsActivity.state(eventId, source, target)
        : await teamsActivity.state(eventId, source)
      if (stopped || mySeq !== seq) return
      applyState(state)
    } catch {
      // Rights are advisory in the UI; the server enforces them. Retry on
      // the next poll instead of surfacing transient fetch errors.
    }
  }

  async function claim() {
    const source = unref(sourceModuleId)
    const role = unref(roleId)
    const target = unref(targetModuleId)
    if (claiming.value || !source || (!role && !target)) return
    claiming.value = true
    try {
      const nextState = role
        ? await teamsActivity.claimRole(eventId, source, role)
        : await teamsActivity.claimModuleResponder(eventId, source, target)
      if (!stopped && nextState && typeof nextState === 'object') {
        applyState(nextState)
      } else {
        await refresh()
      }
    } catch {
      // Claim is best-effort from the banner; a later poll reconciles.
    } finally {
      claiming.value = false
    }
  }

  async function release() {
    const source = unref(sourceModuleId)
    const role = unref(roleId)
    const target = unref(targetModuleId)
    if (claiming.value || !source || (!role && !target)) return
    claiming.value = true
    try {
      const nextState = role
        ? await teamsActivity.releaseRole(eventId, source, role)
        : await teamsActivity.releaseModuleResponder(eventId, source, target)
      if (!stopped && nextState && typeof nextState === 'object') {
        applyState(nextState)
      } else {
        await refresh()
      }
    } catch {
      // Release is best-effort; a later poll reconciles.
    } finally {
      claiming.value = false
    }
  }

  function resetRights() {
    hasTeam.value = false
    teamId.value = ''
    teamName.value = ''
    teamColor.value = ''
    myName.value = ''
    isResponder.value = false
    responderName.value = ''
  }

  watch(
    () => [unref(sourceModuleId), unref(roleId), unref(targetModuleId)],
    ([source]) => {
      seq++
      resetRights()
      if (source) void refresh()
    },
    { immediate: true },
  )

  timer = setInterval(refresh, POLL_MS)
  onUnmounted(() => {
    stopped = true
    if (timer) clearInterval(timer)
  })

  return { hasTeam, teamId, teamName, teamColor, myName, isResponder, responderName, claiming, claim, release, refresh }
}
