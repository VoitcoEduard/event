<template>
  <div class="quiz-player-screen">
    <div class="bg-layer"></div>
    <div class="language-switcher-container">
      <select :value="$i18n.locale" @change="changeLanguage" class="lang-select">
        <option value="en">English</option>
        <option value="ru">Русский</option>
        <option value="ro">Română</option>
      </select>
    </div>

    <div v-if="bootstrapping" class="state-container lobby-container">
      <div class="lobby-content"><div class="loader"></div></div>
    </div>

    <div v-else-if="leaving" class="state-container lobby-container">
      <div class="lobby-content"><div class="loader"></div></div>
    </div>

    <div v-else-if="!identity" class="state-container name-entry-container">
      <h1 class="logo">{{ $t('simple_quiz.player.logo') }}</h1>
      <div class="card">
        <input
          v-model="nickname"
          :placeholder="$t('simple_quiz.player.nickname_placeholder')"
          class="nickname-input"
          maxlength="40"
          @keyup.enter="() => join()"
        />
        <button class="join-btn" @click="() => join()" :disabled="!nickname.trim() || joining">
          {{ $t('simple_quiz.player.join_btn') }}
        </button>
        <p v-if="error" class="error-text">{{ error }}</p>
      </div>
    </div>

    <div v-else-if="status === 'lobby'" class="state-container lobby-container">
      <div class="lobby-content">
        <h2 class="waiting-text">{{ $t('simple_quiz.player.you_are_in') }}</h2>
        <div class="nickname-display">{{ identity.nickname }}</div>
        <TeamModeBanner :has-team="tmHasTeam" :team-name="tmTeamName" :team-color="tmTeamColor" :is-responder="tmIsResponder" :responder-name="tmResponderName" :claiming="tmClaiming" @claim="tmClaim" />
        <p class="status-msg">{{ $t('simple_quiz.player.see_name') }}</p>
        <div class="loader"></div>
      </div>
    </div>

    <div v-else-if="status === 'question_open'" class="state-container sq-question-container">
      <div class="sq-q-header">
        <div class="q-number">{{ currentIndex + 1 }} / {{ total }}</div>
        <div v-if="deadlineLeft !== null" class="q-timer" :class="{ low: deadlineLeft <= 10 }">{{ deadlineLeft }}s</div>
      </div>
      <h2 v-if="question?.text" class="sq-q-text">{{ question.text }}</h2>
      <div v-if="question?.hasAudio" class="sq-audio-badge">
        <AppIcon name="music" :size="18" aria-hidden="true" />
        <span>{{ $t('simple_quiz.player.listen_audio') }}</span>
      </div>
      <img v-if="questionImage" :src="questionImage" class="sq-q-image" alt="" />
      <div class="sq-points">{{ question?.points }} {{ $t('simple_quiz.player.points') }}</div>
      <TeamModeBanner :has-team="tmHasTeam" :team-name="tmTeamName" :team-color="tmTeamColor" :is-responder="tmIsResponder" :responder-name="tmResponderName" :claiming="tmClaiming" @claim="tmClaim" />

      <div v-if="submitted" class="sq-locked">
        <AppIcon class="sq-check" name="check" :size="42" />
        <p>{{ $t('simple_quiz.player.submitted') }}</p>
        <p class="sq-sub">{{ $t('simple_quiz.player.waiting_others') }}</p>
      </div>
      <div v-else-if="tmHasTeam && !tmIsResponder" class="sq-locked">
        <p>{{ tmResponderName ? $t('team_mode.waiting_responder', { name: tmResponderName }) : $t('team_mode.role_free') }}</p>
        <p class="sq-sub">{{ $t('team_mode.only_responder') }}</p>
      </div>
      <div v-else class="sq-answer-box">
        <textarea
          v-model="draft"
          :placeholder="$t('simple_quiz.player.type_answer')"
          maxlength="2000"
          rows="5"
          class="sq-textarea"
          @input="onDraftInput"
        ></textarea>
        <div class="sq-counter">{{ draft.length }}/2000</div>
        <button class="sq-submit" :disabled="!draft.trim() || submitting" @click="submit">
          {{ submitting ? '…' : $t('simple_quiz.player.submit') }}
        </button>
        <p v-if="error" class="error-text">{{ error }}</p>
      </div>
    </div>

    <div v-else-if="status === 'answers_locked' || status === 'between_questions'" class="state-container answered-container" :class="{ 'has-reveal': question?.revealed && question?.correctAnswer }">
      <div class="answered-content" :class="{ 'has-reveal': question?.revealed && question?.correctAnswer }">
        <div v-if="question?.revealed && question?.correctAnswer" class="sq-reveal">
          <h3 class="sq-reveal-label">{{ $t('simple_quiz.player.revealed_answer') }}</h3>
          <p class="sq-reveal-text" :style="{ fontSize: revealedAnswerFontSize }">{{ question.correctAnswer }}</p>
        </div>
        <div v-else class="spinner"></div>
        <div class="sq-answered-meta">
          <h2>{{ submitted ? $t('simple_quiz.player.submitted') : $t('simple_quiz.player.waiting_next') }}</h2>
          <p>{{ $t('simple_quiz.player.waiting_others') }}</p>
        </div>
      </div>
    </div>

    <div v-else-if="status === 'waiting_grading' || status === 'answering_finished'" class="state-container lobby-container">
      <div class="lobby-content">
        <h2 class="waiting-text">{{ $t('simple_quiz.player.waiting_grading') }}</h2>
        <div class="loader"></div>
      </div>
    </div>

    <div v-else-if="status === 'results_published' || status === 'completed'" class="state-container sq-results">
      <div class="sq-results-card">
        <h2>{{ $t('simple_quiz.player.published') }}</h2>
        <div v-if="headline" class="sq-me">
          <div>
            <div class="sq-me-name">
              <span v-if="headline.color" class="sq-team-dot" :style="{ background: headline.color }" aria-hidden="true"></span>
              {{ headline.name }}
            </div>
            <div v-if="headline.place" class="sq-place">{{ $t('simple_quiz.player.place', { rank: headline.place }) }}</div>
          </div>
          <div class="sq-me-score">{{ headline.score }} {{ $t('simple_quiz.player.points') }}</div>
        </div>
        <h3>{{ $t('simple_quiz.player.leaderboard') }}</h3>
        <div class="sq-table sq-leaderboard">
          <div v-for="(row, i) in leaderboardRows" :key="row.key" class="sq-row" :class="{ mine: row.mine }">
            <span class="sq-qnum">{{ i + 1 }}</span>
            <span v-if="row.color" class="sq-team-dot" :style="{ background: row.color }" aria-hidden="true"></span>
            <span class="sq-name">{{ row.name }}</span>
            <span class="sq-pts">{{ row.score }}</span>
          </div>
        </div>
        <button
          v-if="headline?.perQuestion?.length || revealedAnswers.length"
          type="button"
          class="sq-details-btn"
          :aria-expanded="showDetails"
          @click="showDetails = !showDetails"
        >
          {{ showDetails ? $t('simple_quiz.player.hide_details') : $t('simple_quiz.player.details') }}
        </button>
        <div v-if="showDetails" class="sq-details">
          <div class="sq-table">
            <div v-for="(row, qi) in headline?.perQuestion || []" :key="qi" class="sq-row">
              <span class="sq-qnum">Q{{ qi + 1 }}</span>
              <span class="sq-verdict" :class="row.verdict">{{ verdictLabel(row.verdict) }}</span>
              <span class="sq-pts">+{{ row.pointsEarned }}</span>
            </div>
          </div>
          <div v-if="revealedAnswers.length" class="sq-revealed-list">
            <div v-for="r in revealedAnswers" :key="r.index" class="sq-rev">
              <strong>Q{{ r.index + 1 }}:</strong> {{ r.text }}
            </div>
          </div>
        </div>
        <button type="button" class="sq-home-btn" @click="goHome">
          {{ $t('simple_quiz.player.home') }}
        </button>
      </div>
    </div>

    <div v-else-if="status === 'paused'" class="state-container lobby-container">
      <div class="lobby-content">
        <h2 class="waiting-text">{{ $t('simple_quiz.host.paused') }}</h2>
        <div class="loader"></div>
      </div>
    </div>

    <div v-else class="state-container lobby-container">
      <div class="lobby-content"><div class="loader"></div></div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { setLocale } from '../locale.js'
import { quizWS } from '../services/websocket'
import { simpleQuizApi, loadDraft, saveDraft, clearDraft, newAnswerId } from '../services/simpleQuiz'
import { getImageUrl } from '../services/media'
import AppIcon from '../components/AppIcon.vue'
import TeamModeBanner from '../components/TeamModeBanner.vue'
import { useTeamModeRights } from '../composables/useTeamModeRights.js'
import { getUserId, getUserName, setUserName, getParticipantSecret } from '../utils'

const { locale, t } = useI18n()
const route = useRoute()
let router = null
try {
  router = typeof useRouter === 'function' ? useRouter() : null
} catch {
  router = null
}
const eventId = route.params.eventId
const moduleId = route.params.moduleId

const changeLanguage = (event) => {
  setLocale(event?.target?.value || locale.value)
}

const clampNickname = (value) => Array.from(String(value || '').trim()).slice(0, 40).join('').trim()

const nickname = ref(clampNickname(getUserName()))
const bootstrapping = ref(true)
const joining = ref(false)
const submitting = ref(false)
const error = ref('')
const identity = ref(null)
const status = ref('lobby')
const currentIndex = ref(0)
const total = ref(0)
const question = ref(null)
const deadlineUnix = ref(0)
const deadlineLeft = ref(null)
const submitted = ref(false)
const draft = ref('')
const me = ref(null)
const teamSourceModuleId = ref('')
const teamRoleId = ref('')
const { hasTeam: tmHasTeam, teamId: tmTeamId, teamName: tmTeamName, teamColor: tmTeamColor, myName: tmMyName, isResponder: tmIsResponder, responderName: tmResponderName, claiming: tmClaiming, claim: tmClaim, refresh: tmRefresh } = useTeamModeRights(eventId, teamSourceModuleId, teamRoleId, moduleId)
const leaderboard = ref([])
const teamResults = ref([])
const revealedAnswers = ref([])
const showDetails = ref(false)
const leaving = ref(false)

const questionImage = computed(() => question.value?.imageId ? getImageUrl(question.value.imageId) : null)

// In team mode the team is the actor: headline and leaderboard speak for
// the team row, not for whichever phone submitted its answers.
const myTeamRow = computed(() => {
  if (!tmTeamId.value || !teamResults.value.length) return null
  return teamResults.value.find(row => row.teamId === tmTeamId.value) || null
})

const leaderboardRows = computed(() => {
  if (teamResults.value.length) {
    return teamResults.value.map(row => ({
      key: `team:${row.teamId}`,
      name: row.nickname || row.teamId,
      color: row.color || '',
      score: row.totalScore,
      mine: Boolean(myTeamRow.value && row.teamId === myTeamRow.value.teamId),
    }))
  }
  return leaderboard.value.map(p => ({
    key: `player:${p.playerId}`,
    name: p.nickname,
    color: '',
    score: p.totalScore,
    mine: p.playerId === identity.value?.playerId,
  }))
})

const headline = computed(() => {
  if (myTeamRow.value) {
    const place = teamResults.value.findIndex(row => row.teamId === myTeamRow.value.teamId) + 1
    return {
      name: myTeamRow.value.nickname || myTeamRow.value.teamId,
      color: myTeamRow.value.color || '',
      score: myTeamRow.value.totalScore,
      place: place > 0 ? place : null,
      perQuestion: myTeamRow.value.perQuestion || [],
    }
  }
  if (!me.value) return null
  const place = leaderboard.value.findIndex(p => p.playerId === identity.value?.playerId) + 1
  return {
    name: me.value.nickname,
    color: '',
    score: me.value.totalScore,
    place: place > 0 ? place : null,
    perQuestion: me.value.perQuestion || [],
  }
})

const revealedAnswerFontSize = computed(() => {
  const len = (question.value?.correctAnswer || '').length
  if (len > 140) return 'clamp(1.5rem, 3.6vw, 3.2rem)'
  if (len > 90) return 'clamp(1.8rem, 4.4vw, 4rem)'
  if (len > 55) return 'clamp(2.1rem, 5.2vw, 4.8rem)'
  if (len > 30) return 'clamp(2.4rem, 6vw, 5.6rem)'
  return 'clamp(2.8rem, 7vw, 6.4rem)'
})

const storageKey = computed(() => `sq-identity:${eventId}:${moduleId}`)

let pendingAnswer = null
let pollTimer = null
let deadlineTimer = null
let refreshSeq = 0
let submitSeq = 0
let submittedQuestionIndex = -1
let hasLoadedState = false
let autoJoinAttempted = false

const participantPayload = () => {
  const participantSecret = getParticipantSecret(eventId)
  return participantSecret ? { participantId: getUserId(), participantSecret } : {}
}

const clearIdentity = () => {
  identity.value = null
  pendingAnswer = null
  hasLoadedState = false
  submitted.value = false
  draft.value = ''
  me.value = null
  leaderboard.value = []
  teamResults.value = []
  revealedAnswers.value = []
  try { localStorage.removeItem(storageKey.value) } catch {  }
  quizWS.disconnect()
}

const isQuickGameContext = computed(() => {
  if (route.query?.quick === '1') return true
  try {
    const stored = JSON.parse(sessionStorage.getItem('currentEvent') || 'null')
    return stored?.id === eventId && stored?.kind === 'quick_game'
  } catch {
    return false
  }
})

const goHome = () => {
  quizWS.disconnect()
  const home = isQuickGameContext.value ? '/' : { path: '/event', query: { id: eventId } }
  if (router) {
    void router.push(home)
  } else if (typeof window !== 'undefined') {
    window.location.href = home === '/' ? '/' : `/event?id=${encodeURIComponent(eventId)}`
  }
}

// The session ended (host stopped the game): leave gracefully to the
// player home instead of dropping back onto the nickname entry form.
const leaveToHome = () => {
  if (leaving.value) return
  leaving.value = true
  clearIdentity()
  goHome()
}

const verdictLabel = (v) => {
  if (v === 'right') return t('simple_quiz.player.right')
  if (v === 'wrong') return t('simple_quiz.player.wrong')
  return t('simple_quiz.player.missing')
}

const tickDeadline = () => {
  if (!deadlineUnix.value) {
    deadlineLeft.value = null
    return
  }
  const left = Math.max(0, deadlineUnix.value - Math.floor(Date.now() / 1000))
  deadlineLeft.value = left
}

const onDraftInput = () => {
  saveDraft(eventId, moduleId, currentIndex.value, draft.value)
}

const join = async ({ allowEmptyNickname = false, silentOnEmpty = false } = {}) => {
  const nick = clampNickname(nickname.value)
  if ((!nick && !allowEmptyNickname) || joining.value) return false
  joining.value = true
  error.value = ''
  try {
    const res = await simpleQuizApi.join(eventId, moduleId, nick, '', participantPayload())
    if (stopped) return false
    hasLoadedState = false
    identity.value = { playerId: res.playerId, secret: res.secret, nickname: res.nickname }
    nickname.value = res.nickname
    if (res.nickname) setUserName(res.nickname)
    try { localStorage.setItem(storageKey.value, JSON.stringify(identity.value)) } catch {  }
    await refresh()
    if (stopped || !identity.value) return false
    quizWS.connect(moduleId, res.nickname, false, false, eventId, { type: 'simple:player_join', payload: { moduleId, playerId: res.playerId, secret: res.secret } })
    return true
  } catch (e) {
    if (!(silentOnEmpty && e.status === 400)) {
      error.value = e.message
    }
    return false
  } finally {
    joining.value = false
  }
}

const tryReconnect = async () => {
  let saved = null
  try { saved = JSON.parse(localStorage.getItem(storageKey.value) || 'null') } catch { saved = null }
  if (!saved?.playerId || !saved?.secret) return 'none'
  try {
    const res = await simpleQuizApi.join(eventId, moduleId, saved.nickname, saved.secret, participantPayload())
    if (stopped) return 'none'
    identity.value = { playerId: res.playerId, secret: res.secret, nickname: res.nickname }
    nickname.value = res.nickname
    if (res.nickname) setUserName(res.nickname)
    try { localStorage.setItem(storageKey.value, JSON.stringify(identity.value)) } catch {  }
    return 'ok'
  } catch (e) {
    if (e.status === 403 || e.status === 404) {
      try { localStorage.removeItem(storageKey.value) } catch {  }
      if (e.status === 404) {
        error.value = e.message
        return 'error'
      }
      return 'cleared'
    }
    error.value = e.message
    return 'error'
  }
}

const fetchQuizMeta = async () => {
  try {
    const s = await simpleQuizApi.state(eventId, moduleId, { view: 'player' })
    if (stopped || !s) return null
    if (typeof s.teamSourceModuleId === 'string') teamSourceModuleId.value = s.teamSourceModuleId
    if (typeof s.teamRoleId === 'string') teamRoleId.value = s.teamRoleId
    return s
  } catch {
    return null
  }
}

const refresh = async () => {
  if (!identity.value || stopped) return
  const reqSeq = ++refreshSeq
  const submitSeqAtStart = submitSeq
  const activePlayer = identity.value
  try {
    const s = await simpleQuizApi.state(eventId, moduleId, { view: 'player', playerId: activePlayer.playerId, secret: activePlayer.secret })
    if (stopped || reqSeq !== refreshSeq || identity.value?.playerId !== activePlayer.playerId) return
    if (!s || s.status === 'inactive') {
      leaveToHome()
      return
    }
    const prevIndex = hasLoadedState ? currentIndex.value : -1
    const nextIndex = s.currentIndex || 0
    hasLoadedState = true
    status.value = s.status || 'lobby'
    currentIndex.value = nextIndex
    total.value = s.total || 0
    question.value = s.question || null
    deadlineUnix.value = s.deadlineUnix || 0
    teamSourceModuleId.value = s.teamSourceModuleId || ''
    teamRoleId.value = s.teamRoleId || ''
    if (prevIndex !== nextIndex) {
      pendingAnswer = null
      draft.value = ''
    }
    const justSubmittedCurrent = submitSeq !== submitSeqAtStart && nextIndex === submittedQuestionIndex
    submitted.value = justSubmittedCurrent || !!s.submitted
    tickDeadline()
    if (!submitted.value && status.value === 'question_open') {
      const d = loadDraft(eventId, moduleId, nextIndex)
      if (d && !draft.value) draft.value = d
    }
    if (s.status === 'results_published' || s.status === 'completed') {
      await refreshResults(reqSeq, activePlayer)
    }
  } catch (e) {
    if (stopped || reqSeq !== refreshSeq) return
    if (e.status === 403 || e.status === 404) {
      clearIdentity()
      return
    }
    error.value = e.message
  }
}

const refreshResults = async (reqSeq, activePlayer) => {
  try {
    const r = await simpleQuizApi.results(eventId, moduleId, { view: 'player', playerId: activePlayer.playerId, secret: activePlayer.secret })
    if (stopped || reqSeq !== refreshSeq || identity.value?.playerId !== activePlayer.playerId) return
    leaderboard.value = r.published?.players || []
    teamResults.value = Array.isArray(r.teams) ? r.teams : []
    me.value = r.me || leaderboard.value.find(p => p.playerId === activePlayer.playerId) || null
    const mine = r.myAnswers || []
    void mine
    revealedAnswers.value = r.revealedAnswers || []
  } catch (e) {
    if (!stopped && reqSeq === refreshSeq) error.value = e.message
  }
}

const submit = async () => {
  if (tmHasTeam.value && !tmIsResponder.value) {
    error.value = t('team_mode.only_responder')
    void tmRefresh()
    return
  }
  const text = draft.value.trim()
  if (!text || submitting.value || submitted.value || !identity.value) return
  submitting.value = true
  error.value = ''
  const signature = `${currentIndex.value}:${text}`
  if (!pendingAnswer || pendingAnswer.signature !== signature) pendingAnswer = { signature, id: newAnswerId() }
  const answerId = pendingAnswer.id
  const questionIndex = currentIndex.value
  try {
    await simpleQuizApi.submitAnswer(eventId, moduleId, {
      playerId: identity.value.playerId,
      secret: identity.value.secret,
      questionIndex,
      text,
      answerId
    })
    submitSeq++
    submittedQuestionIndex = questionIndex
    if (pendingAnswer?.id === answerId) pendingAnswer = null
    if (loadDraft(eventId, moduleId, questionIndex).trim() === text) clearDraft(eventId, moduleId, questionIndex)
    if (currentIndex.value === questionIndex) {
      if (draft.value.trim() === text) draft.value = ''
      submitted.value = true
    }
  } catch (e) {
    if (tmHasTeam.value && !tmIsResponder.value) {
      error.value = t('team_mode.only_responder')
      void tmRefresh()
    } else if (/ответственны|responder/i.test(e.message || '')) {
      error.value = t('team_mode.only_responder')
      void tmRefresh()
    } else if (e.status === 403 || e.status === 404) {
      clearIdentity()
      return
    } else {
      error.value = e.message
    }
  } finally {
    submitting.value = false
  }
}

watch(tmMyName, (name) => {
  const trimmed = clampNickname(name)
  if (trimmed && !identity.value && !joining.value && !autoJoinAttempted && !bootstrapping.value) {
    if (!nickname.value.trim()) {
      nickname.value = trimmed
    }
    autoJoinAttempted = true
    void join()
  }
})

let stopped = false
onMounted(async () => {
  try {
    const reconnectResult = await tryReconnect()
    if (stopped) return
    if (reconnectResult === 'ok') {
      autoJoinAttempted = true
      await refresh()
      if (stopped || !identity.value) return
      quizWS.connect(moduleId, identity.value.nickname, false, false, eventId, { type: 'simple:player_join', payload: { moduleId, playerId: identity.value.playerId, secret: identity.value.secret } })
    } else if (reconnectResult !== 'error') {
      let joined = false
      const knownNick = clampNickname(nickname.value)
      if (knownNick) {
        nickname.value = knownNick
        autoJoinAttempted = true
        joined = await join()
      } else if (getParticipantSecret(eventId)) {
        joined = await join({ allowEmptyNickname: true, silentOnEmpty: true })
        if (joined) autoJoinAttempted = true
      }
      if (stopped) return
      if (!joined && !identity.value && !error.value) {
        const meta = await fetchQuizMeta()
        if (stopped) return
        if (meta?.teamSourceModuleId) {
          await nextTick()
          await tmRefresh()
          if (stopped) return
          const teamNick = clampNickname(tmMyName.value)
          if (teamNick && !identity.value) {
            nickname.value = teamNick
            autoJoinAttempted = true
            await join()
          }
        }
      }
    }
  } finally {
    if (!stopped) bootstrapping.value = false
  }
  if (stopped) return
  quizWS.on('simple:state', refresh)
  quizWS.on('participant:relinked', async (payload) => {
    if (stopped) return
    identity.value = null
    if (teamSourceModuleId.value) await tmRefresh()
    if (stopped) return
    // First try participant reconnect with empty nickname so the hub matches
    // the migrated/existing SimpleQuiz player even if nicknames differed.
    nickname.value = ''
    const reconnected = await join({ allowEmptyNickname: true, silentOnEmpty: true })
    if (!stopped && !reconnected && !identity.value && payload?.displayName) {
      nickname.value = clampNickname(payload.displayName)
      await join()
    }
  })
  pollTimer = setInterval(refresh, 4000)
  deadlineTimer = setInterval(tickDeadline, 1000)
})

onUnmounted(() => {
  stopped = true
  if (pollTimer) clearInterval(pollTimer)
  if (deadlineTimer) clearInterval(deadlineTimer)
  quizWS.disconnect()
  quizWS.clearHandlers()
})
</script>

<style scoped>
.quiz-player-screen { width: 100vw; height: 100vh; height: 100dvh; background: var(--app-bg); color: var(--app-ink); display: flex; flex-direction: column; overflow: hidden; position: relative; font-family: var(--app-font); }
.bg-layer { position: absolute; inset: 0; background: var(--app-hero-bg); z-index: 0; }
.language-switcher-container { position: absolute; top: 12px; right: 14px; z-index: 100; }
.lang-select { background: var(--app-card); color: var(--app-ink); border: 1px solid var(--app-border-strong); padding: 6px 12px; border-radius: 999px; font-size: 12.5px; font-weight: 700; }
.state-container { z-index: 1; flex: 1; display: flex; flex-direction: column; align-items: center; width: 100%; overflow-y: auto; padding: 56px 16px 24px; }
.name-entry-container, .lobby-container { justify-content: center; text-align: center; }
.logo { font-size: clamp(2rem, 6vw, 3rem); font-weight: 800; letter-spacing: -0.04em; margin-bottom: 24px; color: var(--app-ink); }
.card { background: var(--app-card); border: 1px solid var(--app-border-strong); padding: 20px; border-radius: var(--app-radius-md); width: 100%; max-width: 400px; display: flex; flex-direction: column; gap: 12px; box-shadow: var(--app-shadow-lift); }
.nickname-input { padding: 14px; border: 1.5px solid var(--app-border-strong); border-radius: var(--app-radius-sm); background: var(--app-surface); font-size: 1.1rem; text-align: center; font-weight: 700; color: var(--app-ink); }
.join-btn { background-color: var(--app-accent); color: #ffffff; padding: 14px; border: none; border-radius: 999px; font-size: 1rem; font-weight: 700; cursor: pointer; box-shadow: var(--app-shadow-btn); }
.join-btn:disabled { opacity: 0.5; }
.error-text { color: var(--app-rose-ink); background: var(--app-rose-bg); padding: 8px 12px; border-radius: 8px; font-size: 13px; font-weight: 600; }
.lobby-content { display: flex; flex-direction: column; align-items: center; gap: 12px; }
.nickname-display { font-size: 2.2rem; font-weight: 800; letter-spacing: -0.03em; color: var(--app-ink); }
.loader, .spinner { width: 44px; height: 44px; border: 4px solid var(--app-border-strong); border-top: 4px solid var(--app-accent); border-radius: 50%; animation: spin 1s linear infinite; margin: 16px auto; }
@keyframes spin { to { transform: rotate(360deg); } }
.sq-question-container { align-items: stretch; max-width: 640px; margin: 0 auto; gap: 12px; }
.sq-q-header { display: flex; justify-content: space-between; align-items: center; }
.q-number { background: var(--app-accent-soft); color: var(--app-accent-deep); border: 1px solid var(--app-accent-border); border-radius: 999px; padding: 5px 14px; font-weight: 800; }
.q-timer { background: var(--app-card); color: var(--app-ink); border: 1px solid var(--app-border-strong); border-radius: 999px; padding: 5px 14px; font-weight: 800; }
.q-timer.low { background: var(--app-rose-bg); color: var(--app-rose-ink); border-color: var(--app-rose-ink); }
.sq-q-text { font-size: 1.45rem; font-weight: 800; letter-spacing: -0.02em; text-align: center; color: var(--app-ink); }
.sq-audio-badge { display: inline-flex; align-items: center; justify-content: center; gap: 8px; align-self: center; padding: 8px 16px; border-radius: 999px; background: var(--app-accent-soft); color: var(--app-accent-deep); border: 1px solid var(--app-accent-border); font-weight: 700; font-size: 0.95rem; }
.sq-q-image { max-width: 100%; max-height: 240px; object-fit: contain; border-radius: 10px; margin: 0 auto; }
.sq-points { text-align: center; color: var(--app-muted); font-weight: 700; }
.sq-answer-box { display: flex; flex-direction: column; gap: 8px; }
.sq-textarea { width: 100%; border-radius: var(--app-radius-sm); padding: 14px; font-size: 1.05rem; border: 1.5px solid var(--app-border-strong); background: var(--app-card); color: var(--app-ink); resize: vertical; min-height: 120px; }
.sq-textarea::placeholder { color: var(--app-placeholder); }
.sq-counter { text-align: right; font-size: 12px; color: var(--app-muted); }
.sq-submit { background: var(--app-accent); color: #ffffff; font-weight: 800; font-size: 1.05rem; padding: 14px; border-radius: 999px; border: none; cursor: pointer; box-shadow: var(--app-shadow-btn); }
.sq-submit:disabled { opacity: 0.5; }
.sq-locked { text-align: center; background: var(--app-card); border: 1px solid var(--app-border); border-radius: var(--app-radius-md); padding: 24px; box-shadow: var(--app-shadow-soft); }
.sq-check { font-size: 3rem; color: var(--app-mint-ink); }
.answered-container { justify-content: center; text-align: center; }
.answered-container.has-reveal { padding: 56px clamp(16px, 3vw, 48px) 28px; }
.answered-content { display: flex; flex-direction: column; align-items: center; width: 100%; }
.answered-content.has-reveal { max-width: 1440px; flex: 1; justify-content: center; gap: clamp(16px, 3vh, 32px); }
.sq-reveal { background: var(--app-card); border: 1px solid var(--app-border); padding: 16px; border-radius: var(--app-radius-md); margin-bottom: 12px; width: 100%; box-sizing: border-box; }
.answered-content.has-reveal .sq-reveal { flex: 1; min-height: min(56vh, 520px); display: flex; flex-direction: column; align-items: center; justify-content: center; gap: clamp(14px, 2.5vh, 28px); padding: clamp(28px, 6vh, 72px) clamp(24px, 5vw, 68px); border-radius: clamp(20px, 2.5vw, 36px); border: 2px solid var(--app-border-strong); box-shadow: var(--app-shadow-lift); margin-bottom: 0; }
.sq-reveal-label { margin: 0; font-size: clamp(1rem, 2.2vw, 1.9rem); font-weight: 700; letter-spacing: 0.04em; text-transform: uppercase; color: var(--app-muted); }
.sq-reveal-text { margin: 0; font-size: 1.2rem; font-weight: 800; line-height: 1.15; letter-spacing: -0.02em; color: var(--app-ink); text-wrap: balance; overflow-wrap: break-word; max-width: 100%; }
.sq-answered-meta { display: flex; flex-direction: column; gap: 4px; color: var(--app-muted); }
.sq-answered-meta h2 { margin: 0; font-size: clamp(1.1rem, 2vw, 1.6rem); font-weight: 700; color: var(--app-ink); }
.sq-answered-meta p { margin: 0; font-size: clamp(0.95rem, 1.4vw, 1.2rem); }
.sq-results { align-items: stretch; }
.sq-results-card { background: var(--app-card); border: 1px solid var(--app-border); border-radius: var(--app-radius-md); padding: 20px; max-width: 640px; width: 100%; margin: 0 auto; box-shadow: var(--app-shadow-soft); }
.sq-me { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; font-size: 1.15rem; font-weight: 800; margin: 12px 0; }
.sq-me-name { display: flex; align-items: center; gap: 8px; }
.sq-place { font-size: 0.9rem; font-weight: 700; color: var(--app-muted); margin-top: 2px; }
.sq-team-dot { width: 12px; height: 12px; border-radius: 999px; flex: none; border: 1px solid var(--app-border-strong); }
.sq-details-btn { width: 100%; background: var(--app-surface); color: var(--app-ink); border: 1px solid var(--app-border-strong); padding: 10px 14px; border-radius: 999px; font-size: 0.95rem; font-weight: 700; cursor: pointer; margin: 4px 0 12px; }
.sq-home-btn { width: 100%; background: var(--app-accent); color: #ffffff; font-weight: 800; font-size: 1rem; padding: 12px; border-radius: 999px; border: none; cursor: pointer; box-shadow: var(--app-shadow-btn); margin-top: 8px; }
.sq-table { display: flex; flex-direction: column; gap: 6px; margin: 12px 0; }
.sq-row { display: flex; gap: 10px; align-items: center; background: var(--app-surface); border: 1px solid var(--app-border); padding: 10px 12px; border-radius: 8px; }
.sq-row.mine { border-color: var(--app-accent); background: var(--app-accent-soft); }
.sq-qnum { font-weight: 800; min-width: 36px; }
.sq-verdict.right { color: var(--app-mint-ink); font-weight: 800; }
.sq-verdict.wrong { color: var(--app-rose-ink); font-weight: 800; }
.sq-verdict.missing { color: var(--app-muted); }
.sq-pts { margin-left: auto; font-weight: 800; }
.sq-name { flex: 1; text-align: left; }
.sq-revealed-list { margin-top: 12px; display: flex; flex-direction: column; gap: 6px; font-size: 14px; }
</style>
