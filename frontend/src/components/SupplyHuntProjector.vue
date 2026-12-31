<template>
  <div class="sh-proj">
    <!-- MODE 2: TEAM CARD AUDIT RESULTS -->
    <section v-if="projectorMode === 'audit'" class="sh-proj-audit">
      <header class="sh-proj-audit-head">
        <span class="sh-proj-kicker">Охота за припасами · Итоги проверки</span>
        <h1>Результаты команд</h1>
        <p class="sh-proj-formula">
          Верный стих: <strong class="stat-good">+{{ scoring.validPoints }}</strong> ·
          Искажённый: <strong class="stat-bad">{{ scoring.distortedPenalty ? `−${scoring.distortedPenalty}` : '0' }}</strong> ·
          Цитата: <strong class="stat-warn">{{ scoring.quotePenalty ? `−${scoring.quotePenalty}` : '0' }}</strong>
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
          :class="{ 'is-rank1': idx === 0 }"
          :style="{ '--team-color': row.teamColor || '#4c7cf0' }"
        >
          <span class="sh-audit-rank">{{ idx + 1 }}</span>
          <span class="sh-audit-dot" :style="{ background: row.teamColor || '#4c7cf0' }"></span>
          <span class="sh-audit-name">{{ row.teamName }}</span>
          <span class="sh-audit-chip stat-good" :aria-label="`Верных: ${row.validCount}`" title="Чистые стихи">
            <AppIcon name="check" :size="16" aria-hidden="true" />
            <span>{{ row.validCount }}</span>
          </span>
          <span class="sh-audit-chip stat-bad" :aria-label="`Искажённых: ${row.distortedCount}`" title="Искажённые">
            <AppIcon name="close" :size="16" aria-hidden="true" />
            <span>{{ row.distortedCount }}</span>
          </span>
          <span class="sh-audit-chip stat-warn" :aria-label="`Цитат: ${row.quoteCount}`" title="Цитаты">
            <AppIcon name="message" :size="16" aria-hidden="true" />
            <span>{{ row.quoteCount }}</span>
          </span>
          <span class="sh-audit-score">{{ row.score }}</span>
        </div>
      </div>
    </section>

    <!-- MODE 1: LIVE AUTO-QUIZ WITH ROLE RESTRICTIONS -->
    <section v-else class="sh-proj-quiz">
      <!-- Prominent Calm Semantic Role Strip -->
      <header v-if="gameState !== 'lobby' && hasRoleRestriction" class="sh-proj-role-banner" :class="{ 'is-override': activeRole?.isOverride }">
        <div class="sh-proj-role-main">
          <span class="sh-proj-role-kicker">Сейчас бегут к тазику</span>
          <strong class="sh-proj-role-title">{{ activeRole?.label }}</strong>
        </div>
        <div v-if="activeRole?.nextLabel && !activeRole?.isOverride" class="sh-proj-role-next">
          <span>Далее с в. {{ activeRole.nextAt }}:</span>
          <strong>{{ activeRole.nextLabel }}</strong>
        </div>
      </header>
      <header v-else-if="gameState !== 'lobby'" class="sh-proj-role-banner is-neutral">
        <strong class="sh-proj-role-title">Вперёд за стихами!</strong>
      </header>

      <!-- Lobby -->
      <div v-if="gameState === 'lobby'" class="sh-proj-lobby">
        <div class="sh-proj-lobby-copy">
          <span class="sh-proj-kicker">Охота за припасами</span>
          <h1>Присоединяйтесь к викторине</h1>
          <p class="sh-proj-lobby-sub">Отвечайте с телефона — за верный ответ забирайте карточку из тазика.</p>
          <div class="sh-proj-pin-box">
            <span>PIN</span>
            <strong>{{ pin }}</strong>
          </div>
          <div class="sh-proj-players-count">
            Подключилось: <strong>{{ players.length }}</strong>
          </div>
          <div v-if="players.length" class="sh-proj-chips">
            <span v-for="p in visiblePlayers" :key="p.id" class="sh-proj-chip">{{ p.nickname }}</span>
            <span v-if="hiddenPlayersCount > 0" class="sh-proj-chip sh-proj-chip--more">+{{ hiddenPlayersCount }}</span>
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
              <div v-if="paused" class="sh-proj-status-tag is-amber">Пауза</div>
              <div v-else-if="gameState === 'results'" class="sh-proj-status-tag is-mint">Верно → заберите 1 карточку!</div>
              <div v-else class="sh-proj-phase-sub">Приём ответов · автопереход</div>
            </div>
          </div>

          <div class="sh-proj-answered">
            Ответили: <strong>{{ answeredCount }} / {{ players.length }}</strong>
          </div>
        </div>

        <div class="sh-proj-q-card">
          <h2 class="sh-proj-question">{{ currentQuestion?.text || '' }}</h2>
        </div>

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
              <AppIcon :name="shapeIcons[idx] || 'circle'" :size="24" aria-hidden="true" />
            </span>
            <span class="sh-proj-ans-text">{{ ans }}</span>
            <span v-if="gameState === 'results'" class="sh-proj-ans-votes">{{ answerCounts[idx] || 0 }}</span>
          </div>
        </div>
      </div>

      <!-- Finished -->
      <div v-else-if="gameState === 'finished'" class="sh-proj-finished">
        <div class="sh-proj-finished-icon">
          <AppIcon name="trophy" :size="56" aria-hidden="true" />
        </div>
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
const scoring = ref({ validPoints: 20, distortedPenalty: 1, quotePenalty: 0 })

const countdown = useSmoothCountdown()
let tickHandle = null

const shapeIcons = ['triangle', 'diamond', 'circle', 'square']
const MAX_VISIBLE_LOBBY_CHIPS = 24
const visiblePlayers = computed(() => players.value.slice(0, MAX_VISIBLE_LOBBY_CHIPS))
const hiddenPlayersCount = computed(() => Math.max(0, players.value.length - MAX_VISIBLE_LOBBY_CHIPS))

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
  return null
})

// No concrete-roles rule in effect (fallback or an explicit
// "Все должности" rule) means no restriction to announce.
const hasRoleRestriction = computed(() => {
  const r = activeRole.value
  if (!r || !r.label || r.label === 'Все должности') return false
  if ((r.roles || []).length === 1 && r.roles[0] === 'Все должности') return false
  return true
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
/* Default: Matte Charcoal dark (matches ProjectorView & TeamsProjector) */
.sh-proj {
  --sh-bg:
    radial-gradient(60% 55% at 14% 0%, rgba(76, 124, 240, 0.16) 0%, rgba(76, 124, 240, 0) 70%),
    radial-gradient(55% 60% at 86% 6%, rgba(139, 92, 246, 0.13) 0%, rgba(139, 92, 246, 0) 72%),
    linear-gradient(180deg, #252830 0%, #22242a 55%, #202124 100%);
  --sh-card: #2b2e34;
  --sh-surface: #33363c;
  --sh-ink: #f1f3f5;
  --sh-muted: #c4c9d4;
  --sh-dim: #9aa0ab;
  --sh-border: #454b57;
  --sh-accent-soft: #26334c;
  --sh-accent-border: #435c8d;
  --sh-accent-ink: #9db9fb;
  --sh-amber-bg: #3a3122;
  --sh-amber-ink: #f0c980;
  --sh-violet-bg: #312b3d;
  --sh-violet-ink: #cab8eb;
  --sh-mint-bg: #233229;
  --sh-mint-ink: #92cfa8;
  --sh-rose-bg: #3b2629;
  --sh-rose-ink: #eea3ab;
  --sh-brick-bg: #3a2a26;
  --sh-brick-ink: #e5a293;
  --sh-ans0-card: #302826;
  --sh-ans0-border: rgba(229, 162, 147, 0.3);
  --sh-ans1-card: #252f42;
  --sh-ans1-border: rgba(157, 185, 251, 0.3);
  --sh-ans2-card: #332d22;
  --sh-ans2-border: rgba(240, 201, 128, 0.28);
  --sh-ans3-card: #243028;
  --sh-ans3-border: rgba(146, 207, 168, 0.3);
  --sh-shadow: 0 2px 10px rgba(0, 0, 0, 0.28);

  min-height: 100vh;
  min-height: 100dvh;
  width: 100%;
  display: flex;
  flex-direction: column;
  font-family: var(--app-font);
  background: var(--sh-bg);
  color: var(--sh-ink);
}

/* Daylight Cobalt light theme */
:global([data-projector-theme="light"]) .sh-proj {
  --sh-bg:
    radial-gradient(60% 55% at 12% 0%, #bfe3ff 0%, rgba(191, 227, 255, 0) 70%),
    radial-gradient(55% 60% at 88% 4%, #dcd3ff 0%, rgba(220, 211, 255, 0) 72%),
    linear-gradient(180deg, #e4eeff 0%, #f4f6fb 100%);
  --sh-card: #ffffff;
  --sh-surface: #eef2f9;
  --sh-ink: #14213d;
  --sh-muted: #465472;
  --sh-dim: #60708f;
  --sh-border: rgba(20, 33, 61, 0.14);
  --sh-accent-soft: #e3ecff;
  --sh-accent-border: rgba(37, 99, 235, 0.36);
  --sh-accent-ink: #1d4ed8;
  --sh-amber-bg: #fef3c7;
  --sh-amber-ink: #92400e;
  --sh-violet-bg: #ede9fe;
  --sh-violet-ink: #6d28d9;
  --sh-mint-bg: #dcfce7;
  --sh-mint-ink: #15803d;
  --sh-rose-bg: #fee2e2;
  --sh-rose-ink: #b91c1c;
  --sh-brick-bg: #f6e1dd;
  --sh-brick-ink: #9e3b33;
  --sh-ans0-card: #fbf1ee;
  --sh-ans0-border: rgba(158, 59, 51, 0.28);
  --sh-ans1-card: #eef4ff;
  --sh-ans1-border: rgba(37, 99, 235, 0.3);
  --sh-ans2-card: #fef7e6;
  --sh-ans2-border: rgba(180, 83, 9, 0.28);
  --sh-ans3-card: #ecfdf3;
  --sh-ans3-border: rgba(21, 128, 61, 0.28);
  --sh-shadow: 0 2px 4px rgba(20, 33, 61, 0.05), 0 18px 36px -18px rgba(37, 52, 120, 0.2);
}

/* Light-theme overrides for QuizTimerEdgeBar & QuizTimerRing (stage default is white-on-dark) */
:global([data-projector-theme="light"]) .sh-proj :deep(.quiz-edge-timer__track) {
  background: rgba(20, 33, 61, 0.12);
}

:global([data-projector-theme="light"]) .sh-proj :deep(.quiz-edge-timer__tick) {
  background: rgba(255, 255, 255, 0.85);
}

:global([data-projector-theme="light"]) .sh-proj :deep(.quiz-edge-timer__tick-label) {
  color: rgba(70, 84, 114, 0.82);
}

:global([data-projector-theme="light"]) .sh-proj :deep(.quiz-timer-ring__bg) {
  stroke: rgba(20, 33, 61, 0.16);
}

.sh-proj-quiz {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.sh-proj-role-banner {
  background: var(--sh-amber-bg);
  border-bottom: 1px solid color-mix(in srgb, var(--sh-amber-ink) 32%, transparent);
  color: var(--sh-amber-ink);
  padding: 1rem 2.4rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1.5rem;
  flex-wrap: wrap;
}

.sh-proj-role-banner.is-neutral {
  background: var(--sh-mint-bg, var(--sh-amber-bg));
  border-bottom-color: color-mix(in srgb, var(--sh-mint-ink, var(--sh-amber-ink)) 32%, transparent);
  color: var(--sh-mint-ink, var(--sh-amber-ink));
  justify-content: center;
  text-align: center;
}

.sh-proj-role-banner.is-override {
  background: var(--sh-violet-bg);
  border-bottom-color: color-mix(in srgb, var(--sh-violet-ink) 32%, transparent);
  color: var(--sh-violet-ink);
}

.sh-proj-role-main {
  display: flex;
  align-items: baseline;
  gap: 1rem;
  flex-wrap: wrap;
}

.sh-proj-role-kicker {
  font-size: clamp(0.85rem, 1.1vw, 1rem);
  font-weight: 800;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.sh-proj-role-title {
  font-size: clamp(1.7rem, 3.2vw, 2.8rem);
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--sh-ink);
}

.sh-proj-role-next {
  font-size: clamp(0.95rem, 1.3vw, 1.15rem);
  background: var(--sh-card);
  border: 1px solid var(--sh-border);
  color: var(--sh-muted);
  padding: 0.45rem 0.95rem;
  border-radius: 999px;
  display: flex;
  gap: 0.45rem;
}

.sh-proj-role-next strong {
  color: var(--sh-ink);
}

.sh-proj-lobby {
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 1.25fr) auto;
  align-items: center;
  gap: 3rem;
  padding: 3rem 4rem;
  max-width: 1360px;
  width: 100%;
  margin: 0 auto;
}

@media (max-width: 900px) {
  .sh-proj-lobby {
    grid-template-columns: 1fr;
    text-align: center;
    padding: 2rem;
  }
}

.sh-proj-kicker {
  display: inline-flex;
  align-items: center;
  padding: 0.4rem 0.85rem;
  border-radius: 999px;
  background: var(--sh-accent-soft);
  border: 1px solid var(--sh-accent-border);
  color: var(--sh-accent-ink);
  font-size: 0.88rem;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}

.sh-proj-lobby h1 {
  font-size: clamp(2.2rem, 4.2vw, 3.8rem);
  font-weight: 800;
  letter-spacing: -0.03em;
  line-height: 1.05;
  margin: 0.9rem 0 0.75rem;
}

.sh-proj-lobby-sub {
  margin: 0 0 1.4rem;
  font-size: clamp(1.05rem, 1.5vw, 1.35rem);
  color: var(--sh-muted);
  font-weight: 600;
}

.sh-proj-pin-box {
  display: inline-flex;
  align-items: baseline;
  gap: 1rem;
  padding: 0.8rem 1.6rem;
  border-radius: 16px;
  background: var(--sh-card);
  border: 1px solid var(--sh-border);
  box-shadow: var(--sh-shadow);
  margin-bottom: 1.25rem;
}

.sh-proj-pin-box span {
  font-size: 1rem;
  font-weight: 800;
  color: var(--sh-dim);
  letter-spacing: 0.1em;
}

.sh-proj-pin-box strong {
  font-size: clamp(2rem, 3.6vw, 3rem);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  letter-spacing: 0.14em;
  color: var(--sh-ink);
}

.sh-proj-players-count {
  font-size: 1.25rem;
  color: var(--sh-muted);
  margin-bottom: 0.85rem;
}

.sh-proj-players-count strong {
  color: var(--sh-ink);
}

.sh-proj-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.sh-proj-chip {
  padding: 0.4rem 0.85rem;
  border-radius: 999px;
  background: var(--sh-card);
  border: 1px solid var(--sh-border);
  font-weight: 700;
}

.sh-proj-chip--more {
  background: var(--sh-accent-soft);
  border-color: var(--sh-accent-border);
  color: var(--sh-accent-ink);
}

.sh-proj-qr-card {
  background: #ffffff;
  border: 1px solid var(--sh-border);
  padding: 1.4rem;
  border-radius: 22px;
  box-shadow: var(--sh-shadow);
  line-height: 0;
  margin: 0 auto;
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
  gap: 1rem;
  flex-wrap: wrap;
}

.sh-proj-timer-wrap {
  display: flex;
  align-items: center;
  gap: 1.1rem;
}

.sh-proj-timer-num {
  font-size: 1.85rem;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.sh-proj-q-count {
  font-size: 1.3rem;
  font-weight: 800;
  color: var(--sh-ink);
}

.sh-proj-phase-sub {
  font-size: 1rem;
  font-weight: 700;
  color: var(--sh-accent-ink);
}

.sh-proj-status-tag {
  margin-top: 0.25rem;
  display: inline-block;
  padding: 0.25rem 0.85rem;
  border-radius: 999px;
  font-weight: 800;
  font-size: 1rem;
}

.sh-proj-status-tag.is-amber {
  background: var(--sh-amber-bg);
  color: var(--sh-amber-ink);
}

.sh-proj-status-tag.is-mint {
  background: var(--sh-mint-bg);
  color: var(--sh-mint-ink);
}

.sh-proj-answered {
  padding: 0.5rem 1rem;
  border-radius: 999px;
  background: var(--sh-accent-soft);
  border: 1px solid var(--sh-accent-border);
  color: var(--sh-accent-ink);
  font-size: 1.15rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.sh-proj-q-card {
  background: var(--sh-card);
  border: 1px solid var(--sh-border);
  border-radius: 20px;
  padding: 1.6rem 2.2rem;
  box-shadow: var(--sh-shadow);
}

.sh-proj-question {
  margin: 0;
  font-size: clamp(1.8rem, 3.1vw, 2.9rem);
  font-weight: 800;
  line-height: 1.24;
  letter-spacing: -0.02em;
  text-align: center;
  color: var(--sh-ink);
}

.sh-proj-answers {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1.1rem;
  margin-top: auto;
}

@media (max-width: 720px) {
  .sh-proj-answers {
    grid-template-columns: 1fr;
  }
}

.sh-proj-ans {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1.35rem 1.5rem;
  border-radius: 16px;
  border: 2px solid var(--sh-border);
  background: var(--sh-card);
  color: var(--sh-ink);
  font-size: clamp(1.2rem, 1.8vw, 1.65rem);
  font-weight: 800;
  box-shadow: var(--sh-shadow);
  transition: opacity 0.25s ease, transform 0.25s ease, border-color 0.2s ease;
}

.sh-proj-ans.color-0 { background: var(--sh-ans0-card); border-color: var(--sh-ans0-border); }
.sh-proj-ans.color-1 { background: var(--sh-ans1-card); border-color: var(--sh-ans1-border); }
.sh-proj-ans.color-2 { background: var(--sh-ans2-card); border-color: var(--sh-ans2-border); }
.sh-proj-ans.color-3 { background: var(--sh-ans3-card); border-color: var(--sh-ans3-border); }

.sh-proj-ans.is-correct {
  border-color: var(--sh-mint-ink);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--sh-mint-ink) 32%, transparent);
  transform: scale(1.015);
}

.sh-proj-ans.is-dimmed {
  opacity: 0.36;
}

.sh-proj-ans-shape {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: grid;
  place-items: center;
  flex: 0 0 auto;
}

.sh-proj-ans.color-0 .sh-proj-ans-shape { background: var(--sh-brick-bg); color: var(--sh-brick-ink); }
.sh-proj-ans.color-1 .sh-proj-ans-shape { background: var(--sh-accent-soft); color: var(--sh-accent-ink); }
.sh-proj-ans.color-2 .sh-proj-ans-shape { background: var(--sh-amber-bg); color: var(--sh-amber-ink); }
.sh-proj-ans.color-3 .sh-proj-ans-shape { background: var(--sh-mint-bg); color: var(--sh-mint-ink); }

.sh-proj-ans-text {
  flex: 1;
}

.sh-proj-ans-votes {
  padding: 0.25rem 0.75rem;
  border-radius: 999px;
  background: var(--sh-card);
  border: 1px solid var(--sh-border);
  color: var(--sh-ink);
  font-variant-numeric: tabular-nums;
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

.sh-proj-finished-icon {
  width: 96px;
  height: 96px;
  border-radius: 999px;
  display: grid;
  place-items: center;
  background: var(--sh-mint-bg);
  color: var(--sh-mint-ink);
}

.sh-proj-finished h1 {
  font-size: clamp(2.2rem, 4vw, 3.4rem);
  font-weight: 800;
  margin: 0;
}

.sh-proj-finished p {
  font-size: clamp(1.1rem, 1.8vw, 1.45rem);
  color: var(--sh-muted);
  margin: 0;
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
  margin: 0.65rem 0 0.45rem;
  font-size: clamp(2.2rem, 4vw, 3.4rem);
  font-weight: 800;
  letter-spacing: -0.025em;
}

.sh-proj-formula {
  margin: 0;
  font-size: 1.2rem;
  font-weight: 600;
  color: var(--sh-muted);
}

.sh-audit-board {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.sh-audit-row {
  display: grid;
  grid-template-columns: 52px 18px minmax(140px, 1fr) 92px 92px 92px 110px;
  align-items: center;
  gap: 0.85rem;
  padding: 1rem 1.4rem;
  border-radius: 14px;
  background: var(--sh-card);
  border: 1px solid var(--sh-border);
  border-left: 8px solid var(--team-color, #4c7cf0);
  box-shadow: var(--sh-shadow);
  font-size: 1.35rem;
  font-weight: 800;
}

@media (max-width: 760px) {
  .sh-proj-audit {
    padding: 1.5rem 1rem;
  }

  .sh-audit-row {
    grid-template-columns: 34px 12px minmax(0, 1fr) auto;
    gap: 0.55rem;
    padding: 0.85rem 1rem;
    font-size: 1.1rem;
  }

  .sh-audit-chip {
    display: none;
  }
}

.sh-audit-row.is-rank1 {
  background: var(--sh-accent-soft);
  border-color: var(--sh-accent-border);
  border-left-color: var(--team-color, #4c7cf0);
}

.sh-audit-rank {
  font-size: 1.5rem;
  color: var(--sh-dim);
  text-align: center;
  font-variant-numeric: tabular-nums;
}

.sh-audit-row.is-rank1 .sh-audit-rank {
  color: var(--sh-accent-ink);
}

.sh-audit-dot {
  width: 14px;
  height: 14px;
  border-radius: 999px;
}

.sh-audit-chip {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.35rem;
  padding: 0.35rem 0.7rem;
  border-radius: 999px;
  font-size: 1.15rem;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.sh-audit-chip.stat-good { background: var(--sh-mint-bg); color: var(--sh-mint-ink); }
.sh-audit-chip.stat-bad { background: var(--sh-rose-bg); color: var(--sh-rose-ink); }
.sh-audit-chip.stat-warn { background: var(--sh-amber-bg); color: var(--sh-amber-ink); }

.stat-good { color: var(--sh-mint-ink); }
.stat-bad { color: var(--sh-rose-ink); }
.stat-warn { color: var(--sh-amber-ink); }

.sh-audit-score {
  text-align: right;
  font-size: 1.9rem;
  font-weight: 800;
  color: var(--sh-ink);
  font-variant-numeric: tabular-nums;
}

.sh-proj-empty {
  text-align: center;
  font-size: 1.45rem;
  color: var(--sh-muted);
  margin-top: 3rem;
}
</style>
