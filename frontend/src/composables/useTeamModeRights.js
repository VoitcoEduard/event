import { ref, watch, onUnmounted, unref } from 'vue'
import { teamsActivity } from '../services/teamsActivity'

const POLL_MS = 4000

// Rights of the current participant in a team-mode game module, resolved
// against the source Teams activity (teams + answering role live there).
// sourceModuleId / roleId may be refs that become known after the first
// game-state message arrives.
export function useTeamModeRights(eventId, sourceModuleId, roleId) {
  const hasTeam = ref(false)
  const teamName = ref('')
  const teamColor = ref('')
  const isResponder = ref(false)
  const responderName = ref('')
  const claiming = ref(false)
  let timer = null
  let stopped = false
  let seq = 0

  async function refresh() {
    const source = unref(sourceModuleId)
    if (stopped || !source) return
    const mySeq = ++seq
    try {
      const state = await teamsActivity.state(eventId, source)
      if (stopped || mySeq !== seq) return
      const role = unref(roleId)
      const myTeamId = state?.myTeamId || ''
      const team = (state?.teams || []).find((row) => row.id === myTeamId) || null
      hasTeam.value = Boolean(team)
      teamName.value = team?.name || ''
      teamColor.value = team?.color || ''
      isResponder.value = Boolean(role) && state?.myRoleId === role
      const slot = (team?.roleSlots || []).find((row) => row.roleId === role)
      responderName.value = isResponder.value ? '' : (slot?.holderName || '')
    } catch {
      // Rights are advisory in the UI; the server enforces them. Retry on
      // the next poll instead of surfacing transient fetch errors.
    }
  }

  async function claim() {
    const source = unref(sourceModuleId)
    const role = unref(roleId)
    if (claiming.value || !source || !role) return
    claiming.value = true
    try {
      await teamsActivity.claimRole(eventId, source, role)
      await refresh()
    } catch {
      // Claim is best-effort from the banner; a later poll reconciles.
    } finally {
      claiming.value = false
    }
  }

  function resetRights() {
    hasTeam.value = false
    teamName.value = ''
    teamColor.value = ''
    isResponder.value = false
    responderName.value = ''
  }

  watch(
    () => [unref(sourceModuleId), unref(roleId)],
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

  return { hasTeam, teamName, teamColor, isResponder, responderName, claiming, claim, refresh }
}
