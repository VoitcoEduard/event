<template>
  <div class="sh-proj">
    <!-- MODE 2: TEAM CARD AUDIT RESULTS -->
    <section v-if="projectorMode === 'audit'" class="sh-proj-audit">
      <header class="sh-proj-audit-head">
        <span class="sh-proj-kicker">ОХОТА ЗА ПРИПАСАМИ · ИТОГИ ПРОВЕРКИ</span>
        <h1>Результаты команд</h1>
        <p class="sh-proj-formula">
          Верный стих: <strong>+{{ scoring.validPoints }}</strong> ·
          Искажённый: <strong>−{{ scoring.distortedPenalty }}</strong> ·
          Цитата: <strong>−{{ scoring.quotePenalty }}</strong>
        </p>
      </header>

      <div v-if="!summaries.length" class="sh-proj-empty">
        Ожидание проверки карточек...
      </div>

      <div v-else class="sh-audit-board">
        <div
          v-for="(row, idx) in summaries"
          :key="row.teamId"
          class="sh-audit-row"
          :class="{ 'is-top': idx < 3 }"
        >
          <span class="sh-audit-rank">{{ idx + 1 }}</span>
          <span class="sh-audit-dot" :style="{ background: row.teamColor || '#6366f1' }"></span>
          <span class="sh-audit-name">{{ row.teamName }}</span>
          <span class="sh-audit-stat stat-good" title="Чистые стихи">✅ {{ row.validCount }}</span>
          <span class="sh-audit-stat stat-bad" title="Искажённые">❌ {{ row.distortedCount }}</span>
          <span class="sh-audit-stat stat-warn" title="Цитаты">💬 {{ row.quoteCount }}</span>
          <span class="sh-audit-score">{{ row.score }}</span>
        </div>
      </div>
    </section>

    <!-- MODE 1: LIVE AUTO-QUIZ WITH ROLE RESTRICTIONS -->
    <section v-else class="sh-proj-quiz">
      <!-- Prominent Top Role Banner -->
      <header class="sh-proj-role-banner" :class="{ 'is-override': activeRole?.isOverride }">
        <div class="sh-proj-role-main">
          <span class="sh-proj-role-kicker">СЕЙЧАС БЕГУТ К ТАЗИКУ</span>
          <strong class="sh-proj-role-title">{{ activeRole?.label || 'Все должности' }}</strong>
        </div>
        <div v-if="activeRole?.nextLabel && !activeRole?.isOverride" class="sh-proj-role-next">
          <span>Далее (с в. {{ activeRole.nextAt }}):</span>
          <strong>{{ activeRole.nextLabel }}</strong>
        </div>
      </header>

      <!-- Lobby -->
      <div v-if="gameState === 'lobby'" class="sh-proj-lobby">
        <div class="sh-proj-lobby-copy">
          <span class="sh-proj-kicker">ОХОТА ЗА ПРИПАСАМИ</span>
          <h1>Присоединяйтесь к викторине</h1>
          <div class="sh-proj-pin-box">
            <span>PIN</span>
            <strong>{{ pin }}</strong>
          </div>
          <div class="sh-proj-players-count">
            Подключилось: <strong>{{ players.length }}</strong>
          </div>
          <div class="sh-proj-chips">
            <span v-for="p in players" :key="p.id" class="sh-proj-chip">{{ p.nickname }}</span>
          </div>
        </div>
        <div class="sh-proj-qr-card">
          <QRCodeVue :value="joinUrl" :size="260" level="H" />
        </div>
      </div>

      <!-- Active Question / Results -->
      <div v-else-if="gameState === 'question-active' || gameState === 'question-presenting' || gameState === 'results'" class="sh-proj-stage">
        <QuizTimerEdgeBar
          :progress="countdown.progress.value"
          :duration-sec="countdown.durationSec.value || 15"
          :phase="gameState === 'results' ? 'reveal' : 'active'"
          :is-hurry="gameState === 'question-active' && countdown.isHurry.value"
          :is-critical="gameState === 'question-active' && countdown.isCritical.value"
        />

        <div class="sh-proj-meta-row">
          <div class="sh-proj-timer-wrap">
            <QuizTimerRing
              :progress="countdown.progress.value"
              :phase="gameState === 'results' ? 'reveal' : 'active'"
              :is-hurry="gameState === 'question-active' && countdown.isHurry.value"
              :is-critical="gameState === 'question-active' && countdown.isCritical.value"
              :size="84"
            >
              <span class="sh-proj-timer-num">{{ paused ? 'II' : timeRemaining }}</span>
            </QuizTimerRing>
            <div>
              <div class="sh-proj-q-count">Вопрос {{ currentIndex + 1 }} / {{ totalQuestions }}</div>
              <div v-if="paused" class="sh-proj-paused-tag">ПАУЗА</div>
              <div v-else-if="gameState === 'results'" class="sh-proj-reveal-tag">ВЕРНО → ЗАБЕРИТЕ 1 КАРТОЧКУ!</div>
            </div>
          </div>

          <div class="sh-proj-answered">
            Ответили: <strong>{{ answeredCount }}</strong> / {{ players.length }}
          </div>
        </div>

        <h2 class="sh-proj-question">{{ currentQuestion?.text || '' }}</h2>

        <div v-if="currentQuestion?.answers?.length" class="sh-proj-answers">
          <div
            v-for="(ans, idx) in currentQuestion.answers"
            :key="idx"
            class="sh-proj-ans"
            :class="[
              `color-${idx}`,
              {
                'is-correct': gameState === 'results' && revealedCorrectIndex === idx,
                'is-dimmed': gameState === 'results' && revealedCorrectIndex >= 0 && revealedCorrectIndex !== idx
              }
            ]"
          >
            <span class="sh-proj-ans-shape">
              <AppIcon :name="['triangle', 'diamond', 'circle', 'square'][idx] || 'circle'" :size="26" />
            </span>
            <span class="sh-proj-ans-text">{{ ans }}</span>
            <span v-if="gameState === 'results'" class="sh-proj-ans-votes">{{ answerCounts[idx] || 0 }}</span>
          </div>
        </div>
      </div>

      <!-- Finished -->
      <div v-else-if="gameState === 'finished'" class="sh-proj-finished">
        <AppIcon name="trophy" :size="72" />
        <h1>Викторина завершена!</h1>
        <p>Проверьте собранные карточки за столами и сдайте их на подсчёт.</p>
      </div>
    </section>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import QRCodeVue from 'qrcode.vue'
import AppIcon from './AppIcon.vue'
import QuizTimerEdgeBar from './QuizTimerEdgeBar.vue'
import QuizTimerRing from './QuizTimerRing.vue'
import { quizWS } from '../services/websocket'
import { useSmoothCountdown } from '../composables/useSmoothCountdown'
import { API_BASE_URL } from '../utils'

const props = defineProps({
  eventId: { type: String, required: true },
  moduleId: { type: String, required: true },
  pin: { type: String, default: '' },
  joinUrl: { type: String, default: '' }
})

const gameState = ref('lobby')
const players = ref([])
const questions = ref([])
const currentIndex = ref(0)
const totalQuestions = ref(0)
const answerCounts = ref({})
const answeredCount = ref(0)
const revealedCorrectIndex = ref(-1)
const paused = ref(false)
const timeRemaining = ref(15)

const projectorMode = ref('quiz')
const roleSchedule = ref([])
const roleOverride = ref(null)
const summaries = ref([])
const scoring = ref({ validPoints: 5, distortedPenalty: 2, quotePenalty: 2 })

const countdown = useSmoothCountdown()
let tickHandle = null

const currentQuestion = computed(() => questions.value[currentIndex.value] || null)

const activeRole = computed(() => {
  if (roleOverride.value?.active && (roleOverride.value.roles?.length || roleOverride.value.label)) {
    const roles = roleOverride.value.roles || []
    return { roles, label: roleOverride.value.label || roles.join(' и '), isOverride: true }
  }
  const qNum = currentIndex.value + 1
  const list = roleSchedule.value || []
  for (let i = 0; i < list.length; i++) {
    const r = list[i]
    if (qNum >= r.fromQuestion && (!r.toQuestion || qNum <= r.toQuestion)) {
      const next = list[i + 1]
      return {
        roles: r.roles || [],
        label: r.label || (r.roles || []).join(' и '),
        isOverride: false,
        nextLabel: next ? (next.label || (next.roles || []).join(' и ')) : '',
        nextAt: next?.fromQuestion || 0
      }
    }
  }
  return { roles: ['Все должности'], label: 'Все должности', isOverride: false }
})

async function fetchInitialState() {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${props.eventId}/modules/${props.moduleId}/supply-hunt/state`)
    if (!res.ok) return
    const data = await res.json()
    applySupplyHuntPayload(data)
  } catch {
    // Non-fatal
  }
}

function applySupplyHuntPayload(data) {
  if (!data) return
  if (data.projectorMode) projectorMode.value = data.projectorMode
  if (Array.isArray(data.roleSchedule)) roleSchedule.value = data.roleSchedule
  roleOverride.value = data.roleOverride || null
  if (Array.isArray(data.summaries)) summaries.value = data.summaries
  if (data.scoring) scoring.value = data.scoring
}

function setupWS() {
  quizWS.clearHandlers()
  quizWS.on('data:batch', (batch) => {
    if (!batch?.questions) return
    const start = batch.startIndex || 0
    const copy = [...questions.value]
    batch.questions.forEach((q, i) => {
      copy[start + i] = q
    })
    questions.value = copy
  })
  quizWS.on('data:reveal', (p) => {
    if (typeof p?.correctIndex === 'number') {
      revealedCorrectIndex.value = p.correctIndex
    }
  })
  quizWS.on('cmd:state', (p) => {
    if (!p) return
    const nextIdx = typeof p.currentIndex === 'number' ? p.currentIndex : currentIndex.value
    if (nextIdx !== currentIndex.value) {
      revealedCorrectIndex.value = -1
      answeredCount.value = 0
    }
    currentIndex.value = nextIdx
    if (typeof p.totalQuestions === 'number') totalQuestions.value = p.totalQuestions
    gameState.value = p.state || gameState.value
    paused.value = Boolean(p.paused)
    if (!questions.value[nextIdx] && (gameState.value === 'question-active' || gameState.value === 'question-presenting' || gameState.value === 'results')) {
      quizWS.send('player:batch_request', { currentBatchIndex: Math.floor(nextIdx / 50) })
    }

    if (paused.value) {
      countdown.stop()
      if (typeof p.pausedRemainingMs === 'number') {
        timeRemaining.value = Math.ceil(p.pausedRemainingMs / 1000)
      }
    } else if (p.state === 'question-active' || (p.state === 'results' && p.autoAdvance)) {
      const limit = p.timeLimit || (p.state === 'results' ? 3 : 15)
      countdown.start(limit, p.deadline || 0, p.serverNow || 0)
      timeRemaining.value = countdown.remainingSec.value
    } else {
      countdown.stop()
    }
  })
  quizWS.on('state:update', (s) => {
    if (!s) return
    if (s.players) players.value = Object.values(s.players)
    if (s.answerCounts) answerCounts.value = s.answerCounts
    if (typeof s.currentIndex === 'number') currentIndex.value = s.currentIndex
    if (typeof s.paused === 'boolean') paused.value = s.paused
    if (Array.isArray(s.playerSignals)) {
      answeredCount.value = s.playerSignals.filter(sig => sig.questionIndex === currentIndex.value).length
    }
  })
  quizWS.on('sync:minimal', (p) => {
    if (typeof p?.answeredCount === 'number') answeredCount.value = p.answeredCount
  })
  quizWS.on('supply_hunt:state', (p) => {
    if (p?.moduleId && p.moduleId !== props.moduleId) return
    applySupplyHuntPayload(p)
  })
  quizWS.connect(props.moduleId, '', false, true, props.eventId)
}

onMounted(async () => {
  await fetchInitialState()
  setupWS()
  tickHandle = setInterval(() => {
    if (!paused.value && countdown.active.value) {
      timeRemaining.value = countdown.remainingSec.value
    }
  }, 150)
})

onUnmounted(() => {
  if (tickHandle) clearInterval(tickHandle)
  countdown.stop()
  quizWS.disconnect()
  quizWS.clearHandlers()
})
</script>

<style scoped>
.sh-proj {
  min-height: 100vh;
  width: 100%;
  display: flex;
  flex-direction: column;
  background: radial-gradient(circle at top, #1e293b 0%, #0f172a 70%);
  color: #f8fafc;
}

.sh-proj-quiz {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.sh-proj-role-banner {
  background: linear-gradient(90deg, #b45309 0%, #ea580c 100%);
  padding: 1rem 2.2rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1.5rem;
  flex-wrap: wrap;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.35);
}

.sh-proj-role-banner.is-override {
  background: linear-gradient(90deg, #7c3aed 0%, #db2777 100%);
}

.sh-proj-role-main {
  display: flex;
  align-items: baseline;
  gap: 1rem;
  flex-wrap: wrap;
}

.sh-proj-role-kicker {
  font-size: 1rem;
  font-weight: 800;
  letter-spacing: 0.12em;
  opacity: 0.9;
}

.sh-proj-role-title {
  font-size: clamp(1.8rem, 3.4vw, 3rem);
  font-weight: 900;
  letter-spacing: -0.01em;
}

.sh-proj-role-next {
  font-size: 1.15rem;
  background: rgba(0, 0, 0, 0.25);
  padding: 0.45rem 0.95rem;
  border-radius: 12px;
  display: flex;
  gap: 0.45rem;
}

.sh-proj-lobby {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 3rem;
  padding: 3rem 4rem;
  max-width: 1360px;
  width: 100%;
  margin: 0 auto;
}

.sh-proj-kicker {
  font-size: 1rem;
  font-weight: 800;
  letter-spacing: 0.14em;
  color: #fbbf24;
}

.sh-proj-lobby h1 {
  font-size: clamp(2.2rem, 4vw, 3.6rem);
  margin: 0.5rem 0 1.25rem;
}

.sh-proj-pin-box {
  display: inline-flex;
  align-items: baseline;
  gap: 1rem;
  padding: 0.8rem 1.6rem;
  border-radius: 18px;
  background: rgba(99, 102, 241, 0.22);
  border: 2px solid rgba(129, 140, 248, 0.5);
  margin-bottom: 1.25rem;
}

.sh-proj-pin-box strong {
  font-size: 2.8rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  letter-spacing: 0.14em;
}

.sh-proj-players-count {
  font-size: 1.3rem;
  margin-bottom: 0.75rem;
}

.sh-proj-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.sh-proj-chip {
  padding: 0.4rem 0.85rem;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.12);
  font-weight: 700;
}

.sh-proj-qr-card {
  background: #fff;
  padding: 1.25rem;
  border-radius: 24px;
}

.sh-proj-stage {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 1.75rem 3rem 2.5rem;
  max-width: 1400px;
  width: 100%;
  margin: 0 auto;
  gap: 1.5rem;
}

.sh-proj-meta-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.sh-proj-timer-wrap {
  display: flex;
  align-items: center;
  gap: 1.1rem;
}

.sh-proj-timer-num {
  font-size: 1.85rem;
  font-weight: 900;
}

.sh-proj-q-count {
  font-size: 1.3rem;
  font-weight: 800;
  color: #cbd5e1;
}

.sh-proj-paused-tag {
  margin-top: 0.25rem;
  display: inline-block;
  padding: 0.25rem 0.75rem;
  border-radius: 999px;
  background: #f59e0b;
  color: #0f172a;
  font-weight: 900;
}

.sh-proj-reveal-tag {
  margin-top: 0.25rem;
  display: inline-block;
  padding: 0.25rem 0.85rem;
  border-radius: 999px;
  background: #10b981;
  color: #052e16;
  font-weight: 900;
  font-size: 1.05rem;
}

.sh-proj-answered {
  font-size: 1.3rem;
  color: #cbd5e1;
}

.sh-proj-question {
  margin: 0;
  font-size: clamp(1.9rem, 3.2vw, 3rem);
  line-height: 1.25;
  text-align: center;
  padding: 0.5rem 1rem;
}

.sh-proj-answers {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1.1rem;
  margin-top: auto;
}

.sh-proj-ans {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1.35rem 1.5rem;
  border-radius: 18px;
  font-size: clamp(1.2rem, 1.9vw, 1.7rem);
  font-weight: 800;
  color: #fff;
  transition: opacity 0.25s ease, transform 0.25s ease;
}

.sh-proj-ans.color-0 { background: #dc2626; }
.sh-proj-ans.color-1 { background: #2563eb; }
.sh-proj-ans.color-2 { background: #ca8a04; }
.sh-proj-ans.color-3 { background: #16a34a; }

.sh-proj-ans.is-correct {
  box-shadow: 0 0 0 5px #fff, 0 0 36px rgba(16, 185, 129, 0.75);
  transform: scale(1.02);
}

.sh-proj-ans.is-dimmed {
  opacity: 0.32;
}

.sh-proj-ans-shape {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  background: rgba(0, 0, 0, 0.22);
  display: grid;
  place-items: center;
  flex: 0 0 auto;
}

.sh-proj-ans-text {
  flex: 1;
}

.sh-proj-ans-votes {
  padding: 0.25rem 0.75rem;
  border-radius: 999px;
  background: rgba(0, 0, 0, 0.3);
}

.sh-proj-finished {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 1rem;
  padding: 2rem;
}

.sh-proj-finished h1 {
  font-size: 3rem;
  margin: 0;
}

.sh-proj-finished p {
  font-size: 1.4rem;
  color: #cbd5e1;
}

/* Audit projector mode */
.sh-proj-audit {
  flex: 1;
  padding: 2.5rem 3.5rem;
  max-width: 1280px;
  width: 100%;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 1.75rem;
}

.sh-proj-audit-head {
  text-align: center;
}

.sh-proj-audit-head h1 {
  margin: 0.4rem 0;
  font-size: clamp(2.2rem, 4vw, 3.4rem);
}

.sh-proj-formula {
  margin: 0;
  font-size: 1.2rem;
  color: #cbd5e1;
}

.sh-audit-board {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.sh-audit-row {
  display: grid;
  grid-template-columns: 56px 20px 1fr 120px 120px 120px 130px;
  align-items: center;
  gap: 0.85rem;
  padding: 1rem 1.4rem;
  border-radius: 16px;
  background: rgba(30, 41, 59, 0.85);
  border: 1px solid rgba(148, 163, 184, 0.2);
  font-size: 1.35rem;
  font-weight: 800;
}

.sh-audit-row.is-top {
  background: linear-gradient(90deg, rgba(79, 70, 229, 0.35), rgba(30, 41, 59, 0.9));
  border-color: rgba(129, 140, 248, 0.5);
}

.sh-audit-rank {
  font-size: 1.6rem;
  color: #fbbf24;
  text-align: center;
}

.sh-audit-dot {
  width: 16px;
  height: 16px;
  border-radius: 50%;
}

.sh-audit-stat {
  text-align: center;
  font-size: 1.2rem;
}

.stat-good { color: #34d399; }
.stat-bad { color: #f87171; }
.stat-warn { color: #fbbf24; }

.sh-audit-score {
  text-align: right;
  font-size: 1.9rem;
  color: #fff;
}

.sh-proj-empty {
  text-align: center;
  font-size: 1.5rem;
  color: #94a3b8;
  margin-top: 3rem;
}
</style>
