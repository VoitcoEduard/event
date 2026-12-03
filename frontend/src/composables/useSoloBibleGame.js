import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  claimBuiltinScore,
  createBuiltinSession,
  finishBuiltinSession,
  getBuiltinMeta,
  requestBuiltinHint,
  submitBuiltinAnswer
} from '../services/soloBuiltin'
import { ensureSoloPlayer, getStoredSoloPlayer } from '../services/soloGames'
import { safeLocalSet } from '../utils/storage'
import { confirm } from './useDialog'

const TRANSLATION_BY_LOCALE = {
  en: 'KJV',
  ru: 'Синодальный',
  ro: 'Cornilescu'
}

export function useRoundProgress(currentRound, roundFeedback, { nullablePercent = false } = {}) {
  const progressText = computed(() => {
    if (!currentRound.value) return ''
    return `${currentRound.value.roundIndex + 1} / ${currentRound.value.totalRounds}`
  })

  const progressPercent = computed(() => {
    if (!currentRound.value?.totalRounds) return nullablePercent ? null : 0
    const completed = currentRound.value.roundIndex + (roundFeedback.value ? 1 : 0)
    return Math.min(100, Math.max(0, (completed / currentRound.value.totalRounds) * 100))
  })

  return { progressText, progressPercent }
}

export function useSoloBibleGame(slug, { defaultTimerSeconds = 30, onTimeout = null, getMetaParams = null } = {}) {
  const { locale, t } = useI18n()

  const phase = ref('setup') // 'setup' | 'playing' | 'finished'
  const meta = ref(null)
  const metaLoading = ref(false)
  const metaError = ref('')

  const starting = ref(false)
  const startError = ref('')

  const sessionId = ref('')
  const sessionToken = ref('')
  const sessionTranslation = ref('')
  const submitting = ref(false)
  const submitError = ref('')
  const sessionExpired = ref(false)

  const player = ref(getStoredSoloPlayer())
  const leaderboardResult = ref(null)
  const claiming = ref(false)
  const claimError = ref('')

  const timeRemaining = ref(defaultTimerSeconds)
  const timerDuration = ref(defaultTimerSeconds)
  let timerIntervalId = null
  let lastTickAt = 0

  const activeLocale = computed(() => {
    const raw = String(locale.value || 'en').toLowerCase()
    if (raw.startsWith('ru')) return 'ru'
    if (raw.startsWith('ro')) return 'ro'
    return 'en'
  })

  const activeTranslation = computed(() => (
    meta.value?.translation || TRANSLATION_BY_LOCALE[activeLocale.value] || 'KJV'
  ))

  const timerPercent = computed(() => {
    if (!timerDuration.value) return 0
    return Math.max(0, Math.min(100, (timeRemaining.value / timerDuration.value) * 100))
  })

  function changeLanguage(lang) {
    if (lang) {
      locale.value = lang
    }
    safeLocalSet('userLanguage', locale.value)
  }

  function stopCountdown() {
    if (timerIntervalId !== null) {
      clearInterval(timerIntervalId)
      timerIntervalId = null
    }
  }

  function startCountdown(seconds = timerDuration.value) {
    stopCountdown()
    timerDuration.value = seconds
    timeRemaining.value = seconds
    lastTickAt = Date.now()
    timerIntervalId = setInterval(() => {
      const now = Date.now()
      const elapsedSec = (now - lastTickAt) / 1000
      lastTickAt = now
      const next = Math.max(0, timeRemaining.value - elapsedSec)
      timeRemaining.value = next
      if (next <= 0) {
        stopCountdown()
        if (typeof onTimeout === 'function') {
          onTimeout()
        }
      }
    }, 100)
  }

  async function loadMeta() {
    metaLoading.value = true
    metaError.value = ''
    try {
      const extra = typeof getMetaParams === 'function' ? getMetaParams() : {}
      meta.value = await getBuiltinMeta(slug, { lang: activeLocale.value, ...extra })
    } catch (err) {
      metaError.value = err?.message || t('solo.play.load_failed')
    } finally {
      metaLoading.value = false
    }
  }

  async function startSession(payload = {}) {
    if (starting.value) return null
    stopCountdown()
    starting.value = true
    startError.value = ''
    submitError.value = ''
    sessionExpired.value = false
    leaderboardResult.value = null
    claimError.value = ''
    player.value = getStoredSoloPlayer()
    try {
      const data = await createBuiltinSession(slug, { lang: activeLocale.value, ...payload })
      sessionId.value = data.sessionId
      sessionToken.value = data.sessionToken
      sessionTranslation.value = data.translation || activeTranslation.value
      phase.value = 'playing'
      return data
    } catch (err) {
      startError.value = err?.message || t('solo.play.load_failed')
      return null
    } finally {
      starting.value = false
    }
  }

  async function requestHint(payload = {}) {
    if (!sessionId.value || !sessionToken.value) return null
    return requestBuiltinHint(slug, sessionId.value, sessionToken.value, payload)
  }

  async function submitAnswer(payload = {}) {
    if (!sessionId.value || !sessionToken.value || submitting.value) return null
    stopCountdown()
    submitting.value = true
    submitError.value = ''
    try {
      const res = await submitBuiltinAnswer(slug, sessionId.value, sessionToken.value, payload)
      if (res?.leaderboardResult) {
        leaderboardResult.value = res.leaderboardResult
      }
      return res
    } catch (err) {
      if (err?.status === 404 || err?.status === 401) {
        sessionExpired.value = true
        submitError.value = t('solo.play.session_expired', 'Your session expired. Please start a new game.')
      } else {
        submitError.value = err?.message || t('solo.play.load_failed')
      }
      return null
    } finally {
      submitting.value = false
    }
  }

  async function finishEarly() {
    stopCountdown()
    if (!sessionId.value || !sessionToken.value) return null
    try {
      const res = await finishBuiltinSession(slug, sessionId.value, sessionToken.value)
      if (res?.leaderboardResult) {
        leaderboardResult.value = res.leaderboardResult
      }
      return res
    } catch {
      return null
    }
  }

  async function claimScore(playerOrNickname) {
    if (!sessionId.value || !sessionToken.value || claiming.value) return null
    claiming.value = true
    claimError.value = ''
    try {
      if (typeof playerOrNickname === 'string') {
        const trimmed = playerOrNickname.trim()
        if (!trimmed) return null
        const saved = await ensureSoloPlayer(trimmed)
        player.value = getStoredSoloPlayer() || saved
      } else if (playerOrNickname && typeof playerOrNickname === 'object') {
        player.value = getStoredSoloPlayer() || playerOrNickname
      } else {
        player.value = getStoredSoloPlayer()
      }
      if (!player.value?.id) return null
      const res = await claimBuiltinScore(slug, sessionId.value, sessionToken.value)
      leaderboardResult.value = res
      return res
    } catch (err) {
      claimError.value = err?.message || t('solo.play.load_failed')
      return null
    } finally {
      claiming.value = false
    }
  }

  function clearSession() {
    sessionId.value = ''
    sessionToken.value = ''
    sessionTranslation.value = ''
    sessionExpired.value = false
    submitError.value = ''
    startError.value = ''
    claimError.value = ''
    leaderboardResult.value = null
  }

  async function quitToSetup({ force = false } = {}) {
    const hasUnclaimedRun = phase.value === 'finished' && Boolean(sessionId.value) && !leaderboardResult.value
    if (hasUnclaimedRun && !force) {
      const confirmed = await confirm({
        title: t('solo.play.unclaimed_quit_title', 'Leave Without Saving?'),
        message: t(
          'solo.play.unclaimed_quit_message',
          'Your finished score has not been saved to the leaderboard yet. If you leave now, it cannot be claimed later.'
        ),
        confirmLabel: t('solo.play.unclaimed_quit_btn', 'Leave Without Saving'),
        cancelLabel: t('solo.play.unclaimed_keep_btn', 'Keep Score'),
        destructive: true
      })
      if (!confirmed) return false
    }
    stopCountdown()
    clearSession()
    phase.value = 'setup'
    return true
  }

  watch(activeLocale, () => {
    if (phase.value === 'setup') {
      loadMeta()
    }
  })

  onBeforeUnmount(() => {
    stopCountdown()
  })

  const shellBindings = computed(() => ({
    phase: phase.value,
    activeLocale: activeLocale.value,
    activeTranslation: activeTranslation.value,
    metaLoading: metaLoading.value,
    metaError: metaError.value,
    starting: starting.value,
    startError: startError.value,
    submitError: submitError.value,
    leaderboardResult: leaderboardResult.value,
    player: player.value,
    claiming: claiming.value,
    claimError: claimError.value,
    sessionId: sessionId.value,
    onChangeLang: changeLanguage,
    onRetryMeta: loadMeta,
    onQuit: quitToSetup,
    onChangeMode: quitToSetup,
    onClaimScore: claimScore
  }))

  return {
    phase,
    activeLocale,
    activeTranslation,
    meta,
    metaLoading,
    metaError,
    starting,
    startError,
    sessionId,
    sessionToken,
    sessionTranslation,
    submitting,
    submitError,
    sessionExpired,
    player,
    leaderboardResult,
    claiming,
    claimError,
    timeRemaining,
    timerDuration,
    timerPercent,
    shellBindings,
    changeLanguage,
    loadMeta,
    startSession,
    requestHint,
    submitAnswer,
    finishEarly,
    claimScore,
    startCountdown,
    stopCountdown,
    quitToSetup
  }
}
