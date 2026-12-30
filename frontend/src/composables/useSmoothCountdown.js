import { computed, onUnmounted, ref } from 'vue'

/**
 * Clock-offset-aware smooth countdown driven by server deadline/serverNow when available.
 * Uses a 100ms interval so both browsers (paired with CSS linear transitions) and
 * Vitest fake timers advance deterministically, and iOS Safari screen-lock wakeups
 * snap directly back to the exact remaining time.
 */
export function useSmoothCountdown({ onExpire = null } = {}) {
  const durationSec = ref(0)
  const remainingMs = ref(0)
  const active = ref(false)
  let timerHandle = null
  let deadlineMs = 0
  let expiredNotified = false

  function stop() {
    if (timerHandle !== null) {
      clearInterval(timerHandle)
      timerHandle = null
    }
    active.value = false
  }

  function update() {
    const rem = Math.max(0, deadlineMs - Date.now())
    remainingMs.value = rem
    if (rem <= 0) {
      stop()
      if (!expiredNotified) {
        expiredNotified = true
        if (typeof onExpire === 'function') onExpire()
      }
    }
  }

  function start(timeLimitSec, serverDeadline = 0, serverNow = 0) {
    stop()
    const limit = Math.max(0, Number(timeLimitSec) || 0)
    durationSec.value = limit
    expiredNotified = false
    if (limit <= 0 && !serverDeadline) {
      remainingMs.value = 0
      return
    }
    const offset = serverNow ? Number(serverNow) - Date.now() : 0
    deadlineMs = serverDeadline
      ? Number(serverDeadline) - offset
      : Date.now() + limit * 1000
    if (durationSec.value <= 0 && deadlineMs > Date.now()) {
      durationSec.value = (deadlineMs - Date.now()) / 1000
    }
    active.value = true
    update()
    if (active.value) {
      timerHandle = setInterval(update, 100)
    }
  }

  const remainingSec = computed(() => Math.max(0, Math.ceil(remainingMs.value / 1000)))
  const progress = computed(() => {
    if (durationSec.value <= 0) return 0
    return Math.max(0, Math.min(1, remainingMs.value / (durationSec.value * 1000)))
  })
  const isHurry = computed(() => active.value && remainingMs.value > 0 && remainingMs.value <= 5000)
  const isCritical = computed(() => active.value && remainingMs.value > 0 && remainingMs.value <= 2500)

  onUnmounted(stop)

  return {
    durationSec,
    remainingMs,
    remainingSec,
    progress,
    isHurry,
    isCritical,
    active,
    start,
    stop
  }
}
