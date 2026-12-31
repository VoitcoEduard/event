<template>
  <div class="shp-screen">
    <div v-if="!connectionReady && joined" class="shp-reconnecting" role="status">
      Восстанавливаем соединение...
    </div>

    <TeamModeBanner :has-team="tmHasTeam" :team-name="tmTeamName" :team-color="tmTeamColor" :is-responder="tmIsResponder" :responder-name="tmResponderName" :claiming="tmClaiming" @claim="tmClaim" />

    <!-- Persistent Active Role Restriction Strip -->
    <header v-if="activeRoleLabel" class="shp-role-bar" :class="{ 'is-override': activeRole?.isOverride }">
      <span class="shp-role-kicker">К ТАЗИКУ БЕГУТ:</span>
      <strong class="shp-role-val">{{ activeRoleLabel }}</strong>
    </header>

    <div v-if="joinError" class="shp-center">
      <div class="shp-card">
        <p role="alert">{{ joinError }}</p>
        <button type="button" class="shp-btn" @click="goHome">Вернуться</button>
      </div>
    </div>

    <!-- Name entry -->
    <div v-else-if="state === 'lobby' && !joined" class="shp-center">
      <div class="shp-card">
        <span class="shp-eyebrow">Охота за припасами</span>
        <h1 class="shp-title">Вход в игру</h1>
        <input
          v-model="nickname"
          type="text"
          class="shp-input"
          placeholder="Название команды или имя"
          maxlength="80"
          @keyup.enter="joinLobby"
        />
        <button type="button" class="shp-btn shp-btn--primary" :disabled="!nickname.trim()" @click="joinLobby">
          Войти
        </button>
      </div>
    </div>

    <!-- Lobby waiting -->
    <div v-else-if="state === 'lobby' && joined" class="shp-center">
      <div class="shp-card shp-card--center">
        <span class="shp-eyebrow">Вы в игре</span>
        <h1 class="shp-nick">{{ nickname }}</h1>
        <p class="shp-muted">Смотрите на главный экран. Как только викторина начнётся, вопросы появятся здесь.</p>
        <div class="shp-pulse" aria-hidden="true"></div>
      </div>
    </div>

    <!-- Question Active -->
    <div v-else-if="state === 'question-active' || state === 'question-presenting'" class="shp-question-wrap">
      <div class="shp-q-head">
        <span class="shp-q-badge">Вопрос {{ currentQuestionIndex + 1 }}</span>
        <span class="shp-timer" :class="{ hurry: timeRemaining <= 5 && !paused }">
          {{ paused ? 'ПАУЗА' : `${timeRemaining}с` }}
        </span>
      </div>

      <QuizPromptTimerRail
        :progress="countdown.progress.value"
        :seconds="timeRemaining"
        :is-hurry="countdown.isHurry.value"
        :is-critical="countdown.isCritical.value"
      />

      <h2 class="shp-q-text">{{ currentQuestion?.text || 'Приготовьтесь...' }}</h2>

      <div v-if="paused" class="shp-paused-banner">
        Ведущий поставил викторину на паузу
      </div>

      <div v-if="currentQuestion?.answers?.length" class="shp-answers">
        <button
          v-for="(ans, idx) in currentQuestion.answers"
          :key="idx"
          type="button"
          class="shp-ans-btn"
          :class="[`color-${idx}`, { selected: selectedAnswer === idx, dimmed: hasSubmitted && selectedAnswer !== idx }]"
          :disabled="hasSubmitted || paused || state !== 'question-active' || teamBlocked"
          @click="selectAnswer(idx)"
        >
          <span class="shp-ans-shape">
            <AppIcon :name="['triangle', 'diamond', 'circle', 'square'][idx] || 'circle'" :size="20" />
          </span>
          <span class="shp-ans-text">{{ ans }}</span>
        </button>
      </div>

      <p v-if="hasSubmitted" class="shp-submitted-note">
        Ответ принят! Ждём окончания таймера...
      </p>
    </div>

    <!-- Results -->
    <div v-else-if="state === 'results'" class="shp-center">
      <div class="shp-result-card" :class="isCorrect ? 'is-correct' : 'is-wrong'">
        <div class="shp-result-icon">
          <AppIcon :name="isCorrect ? 'check' : 'close'" :size="48" />
        </div>
        <h1 class="shp-result-title">
          {{ isCorrect ? 'ВЕРНО!' : 'Неверно' }}
        </h1>
        <p v-if="isCorrect" class="shp-run-callout">
          Бегите к тазику и заберите <strong>1 карточку</strong>!
        </p>
        <p v-if="isCorrect && activeRoleLabel" class="shp-run-role">
          Право бежать: <strong>{{ activeRoleLabel }}</strong>
        </p>
        <p v-if="!isCorrect && revealedCorrectText" class="shp-correct-hint">
          Правильный ответ: <strong>{{ revealedCorrectText }}</strong>
        </p>
        <div v-if="paused" class="shp-paused-banner">Пауза</div>
      </div>
    </div>

    <!-- Finished -->
    <div v-else-if="state === 'finished'" class="shp-center">
      <div class="shp-card shp-card--center">
        <AppIcon name="trophy" :size="44" />
        <h1>Викторина завершена!</h1>
        <p class="shp-muted">
          Отсортируйте собранные карточки за столом — уберите искажённые стихи и цитаты перед сдачей ведущему.
        </p>
        <button type="button" class="shp-btn shp-btn--primary" @click="goHome">
          К экрану события
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import QuizPromptTimerRail from '../components/QuizPromptTimerRail.vue'
import TeamModeBanner from '../components/TeamModeBanner.vue'
import { useTeamModeRights } from '../composables/useTeamModeRights.js'
import { quizWS } from '../services/websocket'
import { useSmoothCountdown } from '../composables/useSmoothCountdown'
import { questionCache } from '../utils/questionCache'
import { signalQueue } from '../utils/signalQueue'
import { API_BASE_URL, getUserName, newUUID, setUserName } from '../utils'

const route = useRoute()
const router = useRouter()

const eventId = String(route.params.eventId || '')
const moduleId = String(route.params.moduleId || '')

const nickname = ref(getUserName() || '')
const joined = ref(false)
const joinError = ref('')
const connectionReady = ref(false)

const state = ref('lobby')
const currentRunId = ref('')
const currentQuestionIndex = ref(0)
const currentQuestion = ref(null)
const selectedAnswer = ref(null)
const hasSubmitted = ref(false)
const isCorrect = ref(false)
const revealedCorrectIndex = ref(-1)
const paused = ref(false)
const timeRemaining = ref(15)

const teamSourceModuleId = ref('')
const teamRoleId = ref('')
const { hasTeam: tmHasTeam, teamName: tmTeamName, teamColor: tmTeamColor, isResponder: tmIsResponder, responderName: tmResponderName, claiming: tmClaiming, claim: tmClaim } = useTeamModeRights(eventId, teamSourceModuleId, teamRoleId)
const teamBlocked = computed(() => tmHasTeam.value && !tmIsResponder.value)

const roleSchedule = ref([])
const roleOverride = ref(null)

const countdown = useSmoothCountdown()
let timerSync = null

const activeRole = computed(() => {
  if (roleOverride.value?.active && (roleOverride.value.roles?.length || roleOverride.value.label)) {
    const roles = roleOverride.value.roles || []
    return { roles, label: roleOverride.value.label || roles.join(' и '), isOverride: true }
  }
  const qNum = currentQuestionIndex.value + 1
  for (const r of roleSchedule.value || []) {
    if (qNum >= r.fromQuestion && (!r.toQuestion || qNum <= r.toQuestion)) {
      return { roles: r.roles || [], label: r.label || (r.roles || []).join(' и '), isOverride: false }
    }
  }
  return null
})

const activeRoleLabel = computed(() => activeRole.value?.label || '')

const revealedCorrectText = computed(() => {
  const q = currentQuestion.value
  const idx = revealedCorrectIndex.value
  if (q && Array.isArray(q.answers) && idx >= 0 && idx < q.answers.length) {
    return q.answers[idx]
  }
  return ''
})

async function fetchSupplyHuntMeta() {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId}/modules/${moduleId}/supply-hunt/state`)
    if (!res.ok) return
    const data = await res.json()
    if (typeof data.teamSourceModuleId === 'string') teamSourceModuleId.value = data.teamSourceModuleId
    if (typeof data.teamRoleId === 'string') teamRoleId.value = data.teamRoleId
    if (Array.isArray(data.roleSchedule)) roleSchedule.value = data.roleSchedule
    roleOverride.value = data.roleOverride || null
  } catch {
    // Non-fatal
  }
}

function loadQuestionForIndex(idx) {
  const q = questionCache.get(idx)
  if (q) {
    currentQuestion.value = q
    const nextBatch = Math.floor((idx + 2) / 50)
    if (nextBatch > Math.floor(idx / 50) && !questionCache.get(nextBatch * 50)) {
      quizWS.send('player:batch_request', { currentBatchIndex: nextBatch })
    }
    return
  }
  const batchIdx = Math.floor(idx / 50)
  quizWS.send('player:batch_request', { currentBatchIndex: batchIdx })
}

function selectAnswer(idx) {
  if (teamBlocked.value) return
  if (hasSubmitted.value || paused.value || state.value !== 'question-active') return
  selectedAnswer.value = idx
  hasSubmitted.value = true
  signalQueue.enqueue({
    submissionId: newUUID(),
    runId: currentRunId.value,
    questionIndex: currentQuestionIndex.value,
    answerIndex: Number(idx)
  })
}

function joinLobby() {
  const trimmed = nickname.value.trim()
  if (!trimmed) return
  setUserName(trimmed)
  joined.value = true
  quizWS.connect(moduleId, trimmed, false, false, eventId)
}

function goHome() {
  quizWS.disconnect()
  router.push({ path: '/event', query: { id: eventId } })
}

function setupWS() {
  quizWS.clearHandlers()
  quizWS.on('open', () => {
    connectionReady.value = true
    if (joined.value) {
      quizWS.send('player:reconnect', {
        moduleId,
        currentIndex: currentQuestionIndex.value,
        hasQuestions: Boolean(currentQuestion.value)
      })
    }
  })
  quizWS.on('disconnect', () => {
    connectionReady.value = false
  })
  quizWS.on('cmd:error', (p) => {
    if (p?.code === 'join_closed' || p?.code === 'invalid_identity') {
      joinError.value = p.message || 'Не удалось подключиться к игре'
    }
  })
  quizWS.on('data:batch', (batch) => {
    if (batch?.questions) {
      questionCache.storeBatch(batch)
      loadQuestionForIndex(currentQuestionIndex.value)
    }
  })
  quizWS.on('data:reveal', (p) => {
    if (!p || p.questionIndex !== currentQuestionIndex.value) return
    if (typeof p.correctIndex === 'number') {
      revealedCorrectIndex.value = p.correctIndex
      isCorrect.value = hasSubmitted.value && selectedAnswer.value === p.correctIndex
    }
  })
  quizWS.on('answer:ack', (p) => {
    if (p?.accepted && p?.scoreEarned > 0) {
      isCorrect.value = true
    }
    if (!p?.accepted && p?.reason === 'not_responder') {
      hasSubmitted.value = false
    }
  })
  quizWS.on('sync:catchup', (p) => {
    if (p?.batch) questionCache.storeBatch(p.batch)
    const idx = typeof p?.currentQuestionIndex === 'number' ? p.currentQuestionIndex : p?.currentIndex
    if (typeof idx === 'number') {
      currentQuestionIndex.value = idx
      loadQuestionForIndex(idx)
    }
    if (p?.runId) currentRunId.value = p.runId
    const nextState = p?.currentState || p?.state
    if (nextState) state.value = nextState
    if (typeof p?.paused === 'boolean') {
      paused.value = p.paused
      if (p.paused && typeof p.pausedRemainingMs === 'number') {
        countdown.stop()
        timeRemaining.value = Math.ceil(p.pausedRemainingMs / 1000)
      }
    }
    if (Array.isArray(p?.batchesNeeded)) {
      for (const batchIdx of p.batchesNeeded) {
        if (!questionCache.get(batchIdx * 50)) {
          quizWS.send('player:batch_request', { currentBatchIndex: batchIdx })
        }
      }
    }
  })
  quizWS.on('cmd:state', (p) => {
    if (!p) return
    const prevState = state.value
    const nextIdx = typeof p.currentIndex === 'number' ? p.currentIndex : currentQuestionIndex.value
    const idxChanged = nextIdx !== currentQuestionIndex.value
    if (p.runId) currentRunId.value = p.runId
    currentQuestionIndex.value = nextIdx
    state.value = p.state || state.value
    paused.value = Boolean(p.paused)

    if (p.state === 'lobby' || idxChanged || (prevState !== 'question-active' && p.state === 'question-active')) {
      selectedAnswer.value = null
      hasSubmitted.value = false
      isCorrect.value = false
      revealedCorrectIndex.value = -1
    }
    loadQuestionForIndex(nextIdx)

    if (paused.value) {
      countdown.stop()
      if (typeof p.pausedRemainingMs === 'number') {
        timeRemaining.value = Math.ceil(p.pausedRemainingMs / 1000)
      }
    } else if (p.state === 'question-active') {
      countdown.start(p.timeLimit || 15, p.deadline || 0, p.serverNow || 0)
      timeRemaining.value = countdown.remainingSec.value
    } else {
      countdown.stop()
    }
  })
  quizWS.on('supply_hunt:state', (p) => {
    if (p?.moduleId && p.moduleId !== moduleId) return
    if (Array.isArray(p?.roleSchedule)) roleSchedule.value = p.roleSchedule
    roleOverride.value = p?.roleOverride || null
  })
}

onMounted(async () => {
  questionCache.clear()
  setupWS()
  await fetchSupplyHuntMeta()
  if (nickname.value.trim()) {
    joinLobby()
  }
  timerSync = setInterval(() => {
    if (!paused.value && countdown.active.value) {
      timeRemaining.value = countdown.remainingSec.value
    }
  }, 150)
})

onUnmounted(() => {
  if (timerSync) clearInterval(timerSync)
  countdown.stop()
  quizWS.disconnect()
  quizWS.clearHandlers()
})
</script>

<style scoped>
.shp-screen {
  min-height: 100dvh;
  background: #0f172a;
  color: #f8fafc;
  display: flex;
  flex-direction: column;
}

.shp-reconnecting {
  background: #d97706;
  color: #fff;
  text-align: center;
  padding: 0.4rem;
  font-weight: 700;
  font-size: 0.85rem;
}

.shp-role-bar {
  background: linear-gradient(90deg, #b45309, #d97706);
  color: #fff;
  padding: 0.65rem 1rem;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  flex-wrap: wrap;
  text-align: center;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.25);
}

.shp-role-bar.is-override {
  background: linear-gradient(90deg, #7c3aed, #db2777);
}

.shp-role-kicker {
  font-size: 0.78rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  opacity: 0.9;
}

.shp-role-val {
  font-size: 1.05rem;
  font-weight: 900;
}

.shp-center {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1.25rem;
}

.shp-card {
  width: 100%;
  max-width: 420px;
  background: #1e293b;
  border: 1px solid rgba(148, 163, 184, 0.22);
  border-radius: 20px;
  padding: 1.5rem;
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
}

.shp-card--center {
  text-align: center;
  align-items: center;
}

.shp-eyebrow {
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: #94a3b8;
  font-weight: 700;
}

.shp-title, .shp-nick {
  margin: 0;
  font-size: 1.6rem;
  font-weight: 900;
}

.shp-muted {
  margin: 0;
  color: #94a3b8;
  line-height: 1.45;
}

.shp-input {
  width: 100%;
  padding: 0.85rem 1rem;
  border-radius: 12px;
  border: 1px solid rgba(148, 163, 184, 0.35);
  background: #0f172a;
  color: #fff;
  font-size: 1rem;
}

.shp-btn {
  padding: 0.85rem 1.25rem;
  border-radius: 12px;
  border: none;
  font-weight: 800;
  font-size: 1rem;
  cursor: pointer;
  background: #334155;
  color: #fff;
}

.shp-btn--primary {
  background: #4f46e5;
}

.shp-btn:disabled {
  opacity: 0.5;
}

.shp-pulse {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #10b981;
  box-shadow: 0 0 0 8px rgba(16, 185, 129, 0.2);
}

.shp-question-wrap {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
  padding: 1rem;
  max-width: 680px;
  width: 100%;
  margin: 0 auto;
}

.shp-q-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.shp-q-badge {
  font-weight: 800;
  color: #94a3b8;
}

.shp-timer {
  padding: 0.3rem 0.75rem;
  border-radius: 999px;
  background: rgba(99, 102, 241, 0.25);
  font-weight: 900;
  font-size: 1.05rem;
}

.shp-timer.hurry {
  background: #dc2626;
}

.shp-q-text {
  margin: 0.25rem 0;
  font-size: 1.22rem;
  line-height: 1.35;
}

.shp-paused-banner {
  background: rgba(245, 158, 11, 0.22);
  border: 1px solid #f59e0b;
  color: #fde68a;
  padding: 0.6rem 0.85rem;
  border-radius: 10px;
  text-align: center;
  font-weight: 700;
}

.shp-answers {
  display: grid;
  grid-template-columns: 1fr;
  gap: 0.7rem;
  margin-top: 0.25rem;
}

.shp-ans-btn {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  padding: 1rem 1.05rem;
  border-radius: 14px;
  border: 3px solid transparent;
  color: #fff;
  font-size: 1.02rem;
  font-weight: 700;
  text-align: left;
  cursor: pointer;
  transition: transform 0.1s ease, opacity 0.15s ease;
}

.shp-ans-btn:active:not(:disabled) {
  transform: scale(0.98);
}

.shp-ans-btn.color-0 { background: #dc2626; }
.shp-ans-btn.color-1 { background: #2563eb; }
.shp-ans-btn.color-2 { background: #ca8a04; }
.shp-ans-btn.color-3 { background: #16a34a; }

.shp-ans-btn.selected {
  border-color: #fff;
  box-shadow: 0 0 0 3px rgba(255, 255, 255, 0.35);
}

.shp-ans-btn.dimmed {
  opacity: 0.38;
}

.shp-ans-shape {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  background: rgba(0, 0, 0, 0.22);
  display: grid;
  place-items: center;
  flex: 0 0 auto;
}

.shp-submitted-note {
  text-align: center;
  color: #cbd5e1;
  font-weight: 700;
  margin: 0.25rem 0 0;
}

.shp-result-card {
  width: 100%;
  max-width: 440px;
  border-radius: 24px;
  padding: 2rem 1.5rem;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.85rem;
}

.shp-result-card.is-correct {
  background: linear-gradient(160deg, #059669, #047857);
  box-shadow: 0 18px 45px rgba(5, 150, 105, 0.4);
}

.shp-result-card.is-wrong {
  background: linear-gradient(160deg, #334155, #1e293b);
  border: 2px solid rgba(248, 113, 113, 0.5);
}

.shp-result-title {
  margin: 0;
  font-size: 2.1rem;
  font-weight: 900;
}

.shp-run-callout {
  margin: 0;
  font-size: 1.2rem;
  line-height: 1.35;
}

.shp-run-role {
  margin: 0;
  padding: 0.55rem 0.9rem;
  border-radius: 12px;
  background: rgba(0, 0, 0, 0.24);
  font-size: 1.05rem;
}

.shp-correct-hint {
  margin: 0;
  color: #cbd5e1;
}
</style>
