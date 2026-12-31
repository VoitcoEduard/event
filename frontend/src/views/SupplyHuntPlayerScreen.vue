<template>
  <div class="shp-screen">
    <div v-if="!connectionReady && joined" class="shp-reconnecting" role="status">
      Восстанавливаем соединение...
    </div>

    <!-- Supply Hunt Team Role Bar (Quiz Responder vs Verse Scanner) -->
    <div v-if="tmHasTeam" class="shp-team-bar" role="status">
      <div class="shp-team-bar-left">
        <span class="shp-team-chip">
          <span class="shp-team-dot" :style="{ backgroundColor: tmTeamColor || '#6366f1' }"></span>
          {{ tmTeamName }}
        </span>
        <span class="shp-role-pill" :class="tmIsResponder ? 'is-quiz' : 'is-scanner'">
          {{ tmIsResponder ? 'Отвечаете на викторину' : 'Сканер стихов' }}
        </span>
      </div>

      <div class="shp-team-bar-right">
        <template v-if="tmIsResponder">
          <button
            type="button"
            class="shp-role-switch-btn shp-role-switch-btn--ghost"
            :disabled="tmClaiming"
            @click="switchToScanner"
          >
            Перейти к сканеру
          </button>
        </template>
        <template v-else>
          <span class="shp-responder-hint">
            {{ tmResponderName ? `Викторина: ${tmResponderName}` : 'Викторина свободна' }}
          </span>
          <button
            type="button"
            class="shp-role-switch-btn shp-role-switch-btn--primary"
            :disabled="tmClaiming"
            @click="tmClaim"
          >
            Отвечать на викторину
          </button>
        </template>
      </div>
      <div v-if="tmActionError" class="shp-team-action-error" role="alert">
        {{ tmActionError }}
      </div>
    </div>

    <div v-else-if="teamSourceModuleId && tmRightsLoaded && !tmHasTeam" class="shp-no-team-hint" role="status">
      Устройство не привязано к команде — зайдите в модуль «Команды», чтобы открыть сканер стихов.
    </div>

    <!-- Role restriction strip: shown only while a specific-roles rule is in effect -->
    <header v-if="showRoleBar" class="shp-role-bar" :class="{ 'is-override': activeRole?.isOverride }">
      <span class="shp-role-kicker">К ТАЗИКУ БЕГУТ:</span>
      <strong class="shp-role-val">{{ activeRoleLabel }}</strong>
    </header>
    <header v-else class="shp-role-bar is-neutral">
      <strong class="shp-role-val">Вперёд за стихами!</strong>
    </header>

    <!-- SCANNER MODE: Non-responder team members scan verse slips directly into team DB -->
    <main v-if="isScannerMode" class="shp-scanner-wrap">
      <div class="shp-quiz-mini-bar">
        <span class="shp-quiz-mini-dot" :class="`st-${state}`"></span>
        <span class="shp-quiz-mini-text">{{ miniQuizStatus }}</span>
      </div>

      <div v-if="!tmResponderName" class="shp-no-responder-alert" role="status">
        <span>В команде пока никто не отвечает на викторину.</span>
        <button
          type="button"
          class="shp-btn shp-btn--sm shp-btn--primary"
          :disabled="tmClaiming"
          @click="tmClaim"
        >
          Отвечать на викторину
        </button>
      </div>

      <!-- Team Scoreboard Summary -->
      <section class="shp-score-strip" aria-label="Счёт команды по карточкам">
        <div class="shp-score-main">
          <span class="shp-eyebrow">Счёт команды</span>
          <strong class="shp-score-total">{{ teamSummary.score }} б.</strong>
        </div>
        <div class="shp-score-pills">
          <span class="shp-stat-pill good" :aria-label="`Верные стихи: ${teamSummary.validCount}`" title="Верные стихи">
            <AppIcon name="check" :size="14" aria-hidden="true" />
            <span>{{ teamSummary.validCount }}</span>
          </span>
          <span class="shp-stat-pill bad" :aria-label="`Искажённые стихи: ${teamSummary.distortedCount}`" title="Искажённые стихи">
            <AppIcon name="close" :size="14" aria-hidden="true" />
            <span>{{ teamSummary.distortedCount }}</span>
          </span>
          <span class="shp-stat-pill warn" :aria-label="`Цитаты: ${teamSummary.quoteCount}`" title="Цитаты">
            <AppIcon name="message" :size="14" aria-hidden="true" />
            <span>{{ teamSummary.quoteCount }}</span>
          </span>
        </div>
        <p class="shp-formula-hint">
          Верный: +{{ scoring.validPoints }} · Искажённый: {{ scoring.distortedPenalty ? `−${scoring.distortedPenalty}` : '0' }} · Цитата: {{ scoring.quotePenalty ? `−${scoring.quotePenalty}` : '0' }}
        </p>
      </section>

      <!-- 3-Char Card Scanner Input -->
      <section class="shp-card shp-scan-card">
        <label for="shp-code-input" class="shp-scan-label">
          Введите 3 символа с листочка со стихом
        </label>
        <div class="shp-code-row">
          <input
            id="shp-code-input"
            ref="scanInputRef"
            v-model="scanCode"
            type="text"
            maxlength="3"
            autocomplete="off"
            autocapitalize="characters"
            spellcheck="false"
            enterkeyhint="go"
            class="shp-code-input"
            placeholder="23K"
            @input="onScanCodeInput"
            @compositionstart="isComposingScan = true"
            @compositionend="onScanCompositionEnd"
            @keydown.enter.prevent="submitPlayerScan"
          />
          <button
            type="button"
            class="shp-btn shp-btn--primary shp-scan-submit"
            :disabled="scanCode.trim().length !== 3 || scanBusy"
            @click="submitPlayerScan"
          >
            {{ scanBusy ? '...' : 'Проверить' }}
          </button>
        </div>

        <!-- Instant Verdict Feedback -->
        <div
          v-if="scanFeedback"
          class="shp-verdict"
          :class="`verdict-${scanFeedback.kind}`"
          role="status"
          aria-live="polite"
        >
          <div class="shp-verdict-top">
            <span v-if="scanFeedback.code" class="shp-verdict-code">{{ scanFeedback.code }}</span>
            <strong class="shp-verdict-title">{{ scanFeedback.title }}</strong>
          </div>
          <div v-if="scanFeedback.reference" class="shp-verdict-ref">{{ scanFeedback.reference }}</div>
          <div v-if="scanFeedback.flawedWord || scanFeedback.originalWord" class="shp-verdict-swap">
            Подменено слово:
            <span class="swap-bad">{{ scanFeedback.flawedWord }}</span>
            →
            <span class="swap-good">{{ scanFeedback.originalWord }}</span>
          </div>
          <p v-if="scanFeedback.text" class="shp-verdict-text">{{ scanFeedback.text }}</p>
          <p v-if="scanFeedback.detail" class="shp-verdict-detail">{{ scanFeedback.detail }}</p>
        </div>
      </section>

      <!-- Team Scanned Cards List -->
      <section class="shp-card shp-history-card">
        <div class="shp-history-head">
          <h2 class="shp-history-title">Карточки команды ({{ teamScans.length }})</h2>
          <button type="button" class="shp-link-btn" :disabled="scansLoading" @click="fetchPlayerScans">
            {{ scansLoading ? '...' : 'Обновить' }}
          </button>
        </div>

        <p v-if="!teamScans.length" class="shp-muted">
          Пока нет проверенных карточек. Введите 3-символьный код с бумажки выше.
        </p>

        <ul v-else class="shp-scans-list">
          <li
            v-for="scan in reversedTeamScans"
            :key="scan.id"
            class="shp-scan-row"
            :class="`cat-${scan.category}`"
          >
            <div class="shp-scan-row-head">
              <span class="shp-scan-code">{{ scan.code }}</span>
              <span class="shp-scan-badge">{{ categoryLabel(scan.category) }}</span>
              <span v-if="scan.scannedBy" class="shp-scan-by">{{ scan.scannedBy }}</span>
            </div>
            <div v-if="scan.reference" class="shp-scan-ref">
              <strong>{{ scan.reference }}</strong>
              <span v-if="scan.flawedWord" class="shp-scan-swap">
                ({{ scan.flawedWord }} → {{ scan.originalWord }})
              </span>
            </div>
            <p v-if="scan.text" class="shp-scan-text">{{ scan.text }}</p>
          </li>
        </ul>
      </section>
    </main>

    <!-- QUIZ MODE: Quiz responder (or solo player without a team) -->
    <template v-else>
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
        <div class="shp-prompt-bar">
          <span class="shp-q-badge">{{ currentQuestionIndex + 1 }}</span>
          <h2 class="shp-q-text">{{ currentQuestion?.text || 'Приготовьтесь...' }}</h2>
          <span class="shp-timer" :class="{ hurry: timeRemaining <= 5 && !paused }">
            {{ paused ? 'Пауза' : `${timeRemaining}с` }}
          </span>
          <QuizPromptTimerRail
            :progress="countdown.progress.value"
            :seconds="timeRemaining"
            :is-hurry="countdown.isHurry.value"
            :is-critical="countdown.isCritical.value"
          />
        </div>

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
              <AppIcon :name="shapeIcons[idx] || 'circle'" :size="20" aria-hidden="true" />
            </span>
            <span class="shp-ans-text">{{ ans }}</span>
          </button>
        </div>

        <p v-if="answerNotice" class="shp-answer-notice" role="status">
          {{ answerNotice }}
        </p>
        <p v-else-if="hasSubmitted" class="shp-submitted-note">
          Ответ принят! Ждём окончания таймера...
        </p>
      </div>

      <!-- Results -->
      <div v-else-if="state === 'results'" class="shp-center">
        <div class="shp-result-card" :class="resultCardClass">
          <div class="shp-result-icon">
            <AppIcon :name="resultIconName" :size="36" aria-hidden="true" />
          </div>
          <h1 class="shp-result-title">
            {{ resultTitle }}
          </h1>
          <p v-if="isCorrect" class="shp-run-callout">
            <template v-if="isAllRoles">
              Заберите <strong>1 карточку</strong> из тазика!
            </template>
            <template v-else>
              Если ваша должность <strong>{{ activeRoleLabel }}</strong> — бегите к тазику за <strong>1 карточкой</strong>!
            </template>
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
            Отсортируйте собранные карточки за столом — уберите искажённые стихи и цитаты перед проверкой.
          </p>
          <button
            v-if="tmHasTeam && tmIsResponder"
            type="button"
            class="shp-btn shp-btn--primary"
            :disabled="tmClaiming"
            @click="switchToScanner"
          >
            Перейти к сканеру стихов
          </button>
          <button type="button" class="shp-btn" :class="{ 'shp-btn--primary': !(tmHasTeam && tmIsResponder) }" @click="goHome">
            К экрану события
          </button>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import QuizPromptTimerRail from '../components/QuizPromptTimerRail.vue'
import { useTeamModeRights } from '../composables/useTeamModeRights.js'
import { quizWS } from '../services/websocket'
import { useSmoothCountdown } from '../composables/useSmoothCountdown'
import { questionCache } from '../utils/questionCache'
import { signalQueue } from '../utils/signalQueue'
import { API_BASE_URL, getUserId, getUserName, newUUID, setUserName } from '../utils'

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
const pendingSubmissionId = ref('')
const answerNotice = ref('')
const isCorrect = ref(false)
const revealedCorrectIndex = ref(-1)
const paused = ref(false)
const timeRemaining = ref(15)

const teamSourceModuleId = ref('')
const teamRoleId = ref('')
const {
  hasTeam: tmHasTeam,
  teamId: tmTeamId,
  teamName: tmTeamName,
  teamColor: tmTeamColor,
  myName: tmMyName,
  isResponder: tmIsResponder,
  responderName: tmResponderName,
  claiming: tmClaiming,
  rightsLoaded: tmRightsLoaded,
  actionError: tmActionError,
  claim: tmClaim,
  release: tmRelease,
  refresh: tmRefresh,
  applyServerContext: tmApplyServerContext
} = useTeamModeRights(eventId, teamSourceModuleId, teamRoleId, moduleId)

const teamBlocked = computed(() => Boolean(teamSourceModuleId.value) && (!tmRightsLoaded.value || !tmHasTeam.value || !tmIsResponder.value))
const isScannerMode = computed(() => tmHasTeam.value && !tmIsResponder.value)

const roleSchedule = ref([])
const roleOverride = ref(null)
const scoring = reactive({
  validPoints: 20,
  distortedPenalty: 1,
  quotePenalty: 0,
  allowNegative: false
})

// Player card scanner state
const scanCode = ref('')
const scanInputRef = ref(null)
const scanBusy = ref(false)
const scansLoading = ref(false)
let scansDirty = false
let scansFetchSeq = 0
const scanFeedback = ref(null)
const teamScans = ref([])
const teamSummary = ref({
  totalCards: 0,
  validCount: 0,
  distortedCount: 0,
  quoteCount: 0,
  score: 0
})

const reversedTeamScans = computed(() => [...teamScans.value].reverse())

const countdown = useSmoothCountdown()
let timerSync = null

const shapeIcons = ['triangle', 'diamond', 'circle', 'square']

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

// A restriction only exists when a concrete-roles rule (override or
// schedule) is in effect; the fallback and an explicit "Все должности"
// rule mean everyone may run, so no role bar is shown.
const hasRoleRestriction = computed(() => {
  const r = activeRole.value
  if (!r || !r.label || r.label === 'Все должности') return false
  if ((r.roles || []).length === 1 && r.roles[0] === 'Все должности') return false
  return true
})
const showRoleBar = computed(() =>
  hasRoleRestriction.value &&
  (state.value === 'question-presenting' || state.value === 'question-active' || state.value === 'results')
)
const activeRoleLabel = computed(() => (hasRoleRestriction.value ? activeRole.value?.label || '' : ''))
const isAllRoles = computed(() => !hasRoleRestriction.value)

const resultCardClass = computed(() => {
  if (isCorrect.value) return 'is-correct'
  return hasSubmitted.value ? 'is-wrong' : 'is-timeout'
})
const resultIconName = computed(() => {
  if (isCorrect.value) return 'check'
  return hasSubmitted.value ? 'close' : 'clock'
})
const resultTitle = computed(() => {
  if (isCorrect.value) return 'ВЕРНО!'
  return hasSubmitted.value ? 'Неверно' : 'Время вышло'
})

const miniQuizStatus = computed(() => {
  if (state.value === 'lobby') return 'Викторина ещё не началась — можно проверять карточки'
  if (state.value === 'finished') return 'Викторина завершена — проверяйте оставшиеся карточки'
  if (paused.value) return `Викторина на паузе · Вопрос ${currentQuestionIndex.value + 1}`
  if (state.value === 'results') return `Викторина · Вопрос ${currentQuestionIndex.value + 1} · Показ ответа`
  return `Викторина · Вопрос ${currentQuestionIndex.value + 1} · ${timeRemaining.value}с`
})

const revealedCorrectText = computed(() => {
  const q = currentQuestion.value
  const idx = revealedCorrectIndex.value
  if (q && Array.isArray(q.answers) && idx >= 0 && idx < q.answers.length) {
    return q.answers[idx]
  }
  return ''
})

function categoryLabel(cat) {
  if (cat === 'true') return 'Верный'
  if (cat === 'distorted' || cat === 'distorted_hard') return 'Искажён'
  return 'Цитата'
}

function applyScoring(sc) {
  if (!sc || typeof sc !== 'object') return
  if (typeof sc.validPoints === 'number') scoring.validPoints = sc.validPoints
  if (typeof sc.distortedPenalty === 'number') scoring.distortedPenalty = sc.distortedPenalty
  if (typeof sc.quotePenalty === 'number') scoring.quotePenalty = sc.quotePenalty
  if (typeof sc.allowNegative === 'boolean') scoring.allowNegative = sc.allowNegative
}

function applySummaries(summaries) {
  if (!Array.isArray(summaries) || !tmTeamId.value) return
  const mine = summaries.find(row => row.teamId === tmTeamId.value)
  if (!mine) return
  const prevTotal = teamSummary.value.totalCards
  teamSummary.value = {
    totalCards: mine.totalCards ?? 0,
    validCount: mine.validCount ?? 0,
    distortedCount: mine.distortedCount ?? 0,
    quoteCount: mine.quoteCount ?? 0,
    score: mine.score ?? 0
  }
  if (isScannerMode.value && mine.totalCards !== teamScans.value.length && mine.totalCards !== prevTotal) {
    void fetchPlayerScans()
  }
}

async function fetchSupplyHuntMeta() {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(eventId)}/modules/${encodeURIComponent(moduleId)}/supply-hunt/state`)
    if (!res.ok) return
    const data = await res.json()
    if (typeof data.teamSourceModuleId === 'string') teamSourceModuleId.value = data.teamSourceModuleId
    if (typeof data.teamRoleId === 'string') teamRoleId.value = data.teamRoleId
    if (Array.isArray(data.roleSchedule)) roleSchedule.value = data.roleSchedule
    roleOverride.value = data.roleOverride || null
    applyScoring(data.scoring)
    applySummaries(data.summaries)
  } catch {
    // Non-fatal
  }
}

async function fetchPlayerScans() {
  if (!tmHasTeam.value) return
  if (scansLoading.value) {
    scansDirty = true
    return
  }
  scansLoading.value = true
  scansDirty = false
  const mySeq = ++scansFetchSeq
  try {
    const res = await fetch(
      `${API_BASE_URL}/events/${encodeURIComponent(eventId)}/modules/${encodeURIComponent(moduleId)}/supply-hunt/player-scans`,
      { headers: { 'X-Teams-Player': getUserId() } }
    )
    if (!res.ok || mySeq !== scansFetchSeq) return
    const data = await res.json()
    if (mySeq !== scansFetchSeq) return
    if (Array.isArray(data.scans)) teamScans.value = data.scans
    if (data.summary) {
      teamSummary.value = {
        totalCards: data.summary.totalCards ?? 0,
        validCount: data.summary.validCount ?? 0,
        distortedCount: data.summary.distortedCount ?? 0,
        quoteCount: data.summary.quoteCount ?? 0,
        score: data.summary.score ?? 0
      }
    }
  } catch {
    // Retry on next update
  } finally {
    scansLoading.value = false
    if (scansDirty && tmHasTeam.value) {
      scansDirty = false
      void fetchPlayerScans()
    }
  }
}

let isComposingScan = false

function normalizeScanCode(e) {
  const raw = e?.target?.value ?? scanCode.value
  const cleaned = raw.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 3)
  // Only write the model back when normalization actually changes the
  // value: rewriting it on every keystroke resets the DOM value mid-input,
  // which drops the IME session/caret (and the mobile keyboard) in
  // iOS Safari and Firefox.
  if (cleaned === raw) return cleaned
  scanCode.value = cleaned
  const pos = e?.target?.selectionStart
  if (typeof pos === 'number') {
    const caret = Math.min(
      cleaned.length,
      raw.slice(0, pos).toUpperCase().replace(/[^A-Z0-9]/g, '').length
    )
    nextTick(() => {
      const el = scanInputRef.value
      if (el && document.activeElement === el) {
        try { el.setSelectionRange(caret, caret) } catch { /* noop */ }
      }
    })
  }
  return cleaned
}

function onScanCodeInput(e) {
  if (isComposingScan) return
  const cleaned = normalizeScanCode(e)
  if (cleaned.length === 3 && !scanBusy.value) {
    void submitPlayerScan()
  }
}

function onScanCompositionEnd(e) {
  isComposingScan = false
  onScanCodeInput(e)
}

async function submitPlayerScan() {
  const code = scanCode.value.trim().toUpperCase()
  if (code.length !== 3 || scanBusy.value) return
  scanBusy.value = true
  let shouldClearInput = false
  try {
    const res = await fetch(
      `${API_BASE_URL}/events/${encodeURIComponent(eventId)}/modules/${encodeURIComponent(moduleId)}/supply-hunt/player-scan`,
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-Teams-Player': getUserId()
        },
        body: JSON.stringify({ code })
      }
    )
    const payload = await res.json().catch(() => ({}))
    if (res.status === 404) {
      shouldClearInput = true
      scanFeedback.value = {
        kind: 'error',
        code,
        title: 'Код не найден в базе 400 карточек',
        detail: 'Проверьте правильность 3 символов на листочке.'
      }
      return
    }
    if (res.status === 409) {
      shouldClearInput = true
      scanFeedback.value = {
        kind: 'duplicate',
        code,
        title: 'Эта карточка уже была пробита!',
        detail: payload.isOwnTeam
          ? 'Ваша команда уже добавила этот код.'
          : 'Эта карточка уже записана за другой командой.'
      }
      return
    }
    if (!res.ok) {
      scanFeedback.value = {
        kind: 'error',
        code,
        title: payload.message || 'Не удалось проверить код'
      }
      return
    }
    shouldClearInput = true
    scansFetchSeq++
    if (Array.isArray(payload.scans)) teamScans.value = payload.scans
    if (payload.summary) {
      teamSummary.value = {
        totalCards: payload.summary.totalCards ?? 0,
        validCount: payload.summary.validCount ?? 0,
        distortedCount: payload.summary.distortedCount ?? 0,
        quoteCount: payload.summary.quoteCount ?? 0,
        score: payload.summary.score ?? 0
      }
    }
    const s = payload.scan
    const isDistorted = s.category === 'distorted' || s.category === 'distorted_hard'
    scanFeedback.value = {
      kind: s.category === 'true' ? 'valid' : (isDistorted ? 'distorted' : 'quote'),
      code: s.code,
      title: s.category === 'true'
        ? `Настоящий библейский стих (+${scoring.validPoints} б.)`
        : (isDistorted
          ? `Искажённый стих (${scoring.distortedPenalty ? `−${scoring.distortedPenalty}` : '0'} б.)`
          : `Цитата известного человека (${scoring.quotePenalty ? `−${scoring.quotePenalty}` : '0'} б.)`),
      reference: s.reference,
      text: s.text,
      flawedWord: s.flawedWord,
      originalWord: s.originalWord
    }
  } catch {
    scanFeedback.value = {
      kind: 'error',
      code,
      title: 'Ошибка сети — попробуйте ещё раз'
    }
  } finally {
    // Clear only the code that was just submitted; the input stays enabled
    // during the request so the mobile keyboard is never dismissed.
    if (shouldClearInput && scanCode.value.trim().toUpperCase() === code) scanCode.value = ''
    scanBusy.value = false
    nextTick(() => {
      const el = scanInputRef.value
      if (el && document.activeElement !== el) el.focus()
    })
  }
}

async function switchToScanner() {
  await tmRelease()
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
  const submissionId = newUUID()
  pendingSubmissionId.value = submissionId
  answerNotice.value = ''
  selectedAnswer.value = idx
  hasSubmitted.value = true
  signalQueue.enqueue({
    submissionId,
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

watch([isScannerMode, tmTeamId], ([scanner, teamId]) => {
  if (scanner && teamId) {
    void fetchPlayerScans()
    nextTick(() => scanInputRef.value?.focus())
  }
})

watch(tmMyName, (name) => {
  if (name && !nickname.value.trim() && !joined.value) {
    nickname.value = name
    joinLobby()
  }
})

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
      questionCache.addBatch(batch)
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
    if (!p) return
    if (typeof p.questionIndex === 'number' && p.questionIndex !== currentQuestionIndex.value) return
    if (pendingSubmissionId.value && p.submissionId && p.submissionId !== pendingSubmissionId.value) return
    pendingSubmissionId.value = ''
    if (p.accepted) {
      if (p.awarded > 0 || p.scoreEarned > 0) {
        isCorrect.value = true
      }
      return
    }
    hasSubmitted.value = false
    selectedAnswer.value = null
    if (p.reason === 'team_already_answered') {
      answerNotice.value = 'Ваша команда уже ответила на этот вопрос.'
    } else if (p.reason === 'not_responder') {
      answerNotice.value = 'Отвечать может только ответственный за викторину.'
    } else if (p.reason === 'no_team') {
      answerNotice.value = 'Устройство не привязано к команде — зайдите в модуль «Команды».'
    } else if (p.reason === 'team_rights_unavailable') {
      answerNotice.value = 'Не удалось проверить роль команды — попробуйте ещё раз.'
    }
  })
  quizWS.on('sync:catchup', (p) => {
    if (p?.batch) questionCache.addBatch(p.batch)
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
      pendingSubmissionId.value = ''
      answerNotice.value = ''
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
  quizWS.on('teams:changed', () => {
    if (teamSourceModuleId.value) void tmRefresh()
  })
  quizWS.on('participant:relinked', (payload) => {
    if (payload?.displayName) nickname.value = payload.displayName
    if (teamSourceModuleId.value) void tmRefresh()
  })
  quizWS.on('state:update', (s) => {
    if (!s) return
    if (typeof s.teamSourceModuleId === 'string') teamSourceModuleId.value = s.teamSourceModuleId
    if (typeof s.teamRoleId === 'string') teamRoleId.value = s.teamRoleId
    if (s.teamContext && typeof s.teamContext === 'object') {
      tmApplyServerContext(s.teamContext)
    }
  })
  quizWS.on('supply_hunt:state', (p) => {
    if (p?.moduleId && p.moduleId !== moduleId) return
    if (typeof p?.teamSourceModuleId === 'string') teamSourceModuleId.value = p.teamSourceModuleId
    if (typeof p?.teamRoleId === 'string') teamRoleId.value = p.teamRoleId
    if (Array.isArray(p?.roleSchedule)) roleSchedule.value = p.roleSchedule
    roleOverride.value = p?.roleOverride || null
    applyScoring(p?.scoring)
    applySummaries(p?.summaries)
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
  min-height: 100vh;
  min-height: 100dvh;
  background: var(--app-bg);
  color: var(--app-ink);
  font-family: var(--app-font);
  display: flex;
  flex-direction: column;
  padding-top: env(safe-area-inset-top, 0px);
  padding-bottom: env(safe-area-inset-bottom, 0px);
}

.shp-screen :is(button, input):focus-visible {
  outline: 3px solid var(--app-accent);
  outline-offset: 2px;
}

.shp-reconnecting {
  background: var(--app-amber-bg);
  border-bottom: 1px solid color-mix(in srgb, var(--app-amber-ink) 32%, transparent);
  color: var(--app-amber-ink);
  text-align: center;
  padding: 0.45rem 0.75rem;
  font-weight: 800;
  font-size: 0.85rem;
}

/* Supply Hunt Team Role Header */
.shp-team-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 0.5rem 0.75rem;
  padding: 0.6rem max(14px, env(safe-area-inset-right, 0px)) 0.6rem max(14px, env(safe-area-inset-left, 0px));
  background: var(--app-card);
  border-bottom: 1px solid var(--app-border);
}

.shp-team-bar-left,
.shp-team-bar-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.shp-team-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  font-weight: 800;
  font-size: 0.95rem;
  color: var(--app-ink);
}

.shp-team-dot {
  width: 11px;
  height: 11px;
  border-radius: 50%;
  flex: none;
}

.shp-role-pill {
  font-size: 0.74rem;
  font-weight: 800;
  padding: 0.22rem 0.62rem;
  border-radius: 999px;
}

.shp-role-pill.is-quiz {
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
}

.shp-role-pill.is-scanner {
  background: var(--app-mint-bg);
  color: var(--app-mint-ink);
}

.shp-responder-hint {
  font-size: 0.82rem;
  color: var(--app-muted);
  font-weight: 600;
}

.shp-role-switch-btn {
  border: 1px solid var(--app-border-strong);
  border-radius: var(--app-radius-pill);
  padding: 0.42rem 0.88rem;
  font-size: 0.82rem;
  font-weight: 700;
  cursor: pointer;
  min-height: 38px;
}

.shp-role-switch-btn--primary {
  background: var(--app-accent-solid);
  border-color: var(--app-accent-solid);
  color: #ffffff;
}

.shp-role-switch-btn--ghost {
  background: var(--app-surface);
  color: var(--app-ink);
}

.shp-role-switch-btn:disabled {
  opacity: 0.5;
}

.shp-role-bar {
  background: var(--app-amber-bg);
  border-bottom: 1px solid color-mix(in srgb, var(--app-amber-ink) 28%, transparent);
  color: var(--app-amber-ink);
  padding: 0.6rem 1rem;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.45rem;
  flex-wrap: wrap;
  text-align: center;
}

.shp-role-bar.is-override {
  background: var(--app-violet-bg);
  border-bottom-color: color-mix(in srgb, var(--app-violet-ink) 28%, transparent);
  color: var(--app-violet-ink);
}

.shp-role-bar.is-neutral {
  background: var(--app-mint-bg);
  border-bottom-color: color-mix(in srgb, var(--app-mint-ink) 28%, transparent);
  color: var(--app-mint-ink);
}

.shp-role-kicker {
  font-size: 0.76rem;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.shp-role-val {
  font-size: 0.98rem;
  font-weight: 800;
  color: var(--app-ink);
}

/* Scanner Mode Workspace */
.shp-scanner-wrap {
  flex: 1;
  width: 100%;
  max-width: 560px;
  margin: 0 auto;
  padding: 14px max(16px, env(safe-area-inset-right, 0px)) 20px max(16px, env(safe-area-inset-left, 0px));
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.shp-quiz-mini-bar {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  padding: 0.55rem 0.85rem;
  border-radius: var(--app-radius-md);
  background: var(--app-card);
  border: 1px solid var(--app-border);
  font-size: 0.86rem;
  font-weight: 700;
  color: var(--app-muted);
  box-shadow: var(--app-shadow-soft);
}

.shp-quiz-mini-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--app-dim);
  flex: none;
}

.shp-quiz-mini-dot.st-question-active,
.shp-quiz-mini-dot.st-results {
  background: var(--app-mint-ink);
  box-shadow: 0 0 0 4px var(--app-mint-bg);
}

.shp-no-responder-alert {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 0.6rem;
  padding: 0.75rem 0.9rem;
  border-radius: var(--app-radius-lg);
  background: var(--app-amber-bg);
  border: 1px solid color-mix(in srgb, var(--app-amber-ink) 35%, transparent);
  color: var(--app-amber-ink);
  font-size: 0.88rem;
  font-weight: 700;
}

.shp-score-strip {
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: 16px;
  padding: 0.95rem 1.1rem;
  box-shadow: var(--app-shadow-soft);
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}

.shp-score-main {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
}

.shp-score-total {
  font-size: 1.55rem;
  font-weight: 800;
  color: var(--app-ink);
  font-variant-numeric: tabular-nums;
}

.shp-score-pills {
  display: flex;
  gap: 0.45rem;
  flex-wrap: wrap;
}

.shp-stat-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0.25rem 0.65rem;
  border-radius: 999px;
  font-weight: 800;
  font-size: 0.86rem;
  font-variant-numeric: tabular-nums;
  background: var(--app-surface);
}

.shp-stat-pill.good { background: var(--app-mint-bg); color: var(--app-mint-ink); }
.shp-stat-pill.bad { background: var(--app-rose-bg); color: var(--app-rose-ink); }
.shp-stat-pill.warn { background: var(--app-amber-bg); color: var(--app-amber-ink); }

.shp-formula-hint {
  margin: 0;
  font-size: 0.8rem;
  color: var(--app-muted);
}

.shp-scan-card,
.shp-history-card {
  max-width: none;
}

.shp-scan-label {
  font-size: 0.92rem;
  font-weight: 700;
  color: var(--app-ink);
}

.shp-code-row {
  display: flex;
  gap: 0.65rem;
  align-items: stretch;
}

.shp-code-input {
  flex: 1 1 auto;
  min-width: 0;
  padding: 0.75rem 0.9rem;
  border-radius: var(--app-radius-md);
  border: 1.5px solid var(--app-accent-border);
  background: var(--app-surface);
  color: var(--app-ink);
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 1.65rem;
  font-weight: 800;
  letter-spacing: 0.22em;
  text-transform: uppercase;
  text-align: center;
}

.shp-code-input:focus {
  border-color: var(--app-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 20%, transparent);
}

.shp-scan-submit {
  flex: 0 0 auto;
  padding-inline: 1.15rem;
}

.shp-verdict {
  border-radius: 12px;
  padding: 0.85rem 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  border: 1.5px solid transparent;
}

.shp-verdict.verdict-valid {
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 38%, transparent);
}

.shp-verdict.verdict-distorted,
.shp-verdict.verdict-error {
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 38%, transparent);
}

.shp-verdict.verdict-quote,
.shp-verdict.verdict-duplicate {
  background: var(--app-amber-bg);
  border-color: color-mix(in srgb, var(--app-amber-ink) 38%, transparent);
}

.shp-verdict-top {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: wrap;
}

.shp-verdict-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-weight: 800;
  font-size: 0.9rem;
  padding: 0.15rem 0.5rem;
  border-radius: 6px;
  background: var(--app-card);
  color: var(--app-ink);
}

.shp-verdict-title {
  font-size: 0.96rem;
}

.verdict-valid .shp-verdict-title { color: var(--app-mint-ink); }
.verdict-distorted .shp-verdict-title,
.verdict-error .shp-verdict-title { color: var(--app-rose-ink); }
.verdict-quote .shp-verdict-title,
.verdict-duplicate .shp-verdict-title { color: var(--app-amber-ink); }

.shp-verdict-ref {
  font-size: 0.85rem;
  font-weight: 700;
  color: var(--app-muted);
}

.shp-verdict-swap {
  font-size: 0.88rem;
  font-weight: 700;
}

.swap-bad {
  color: var(--app-rose-ink);
  text-decoration: line-through;
  font-weight: 800;
}

.swap-good {
  color: var(--app-mint-ink);
  font-weight: 800;
}

.shp-verdict-text,
.shp-verdict-detail {
  margin: 0;
  font-size: 0.88rem;
  line-height: 1.4;
  color: var(--app-ink);
}

.shp-history-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.shp-history-title {
  margin: 0;
  font-size: 1rem;
  font-weight: 800;
}

.shp-link-btn {
  border: none;
  background: transparent;
  color: var(--app-accent-deep);
  font-weight: 700;
  font-size: 0.86rem;
  cursor: pointer;
  padding: 0.35rem 0.5rem;
  min-height: 36px;
}

.shp-scans-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}

.shp-scan-row {
  padding: 0.65rem 0.8rem;
  border-radius: 10px;
  background: var(--app-surface);
  border-left: 3.5px solid var(--app-border-strong);
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.shp-scan-row.cat-true { border-left-color: var(--app-mint-ink); }
.shp-scan-row.cat-distorted,
.shp-scan-row.cat-distorted_hard { border-left-color: var(--app-rose-ink); }
.shp-scan-row.cat-quote { border-left-color: var(--app-amber-ink); }

.shp-scan-row-head {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  flex-wrap: wrap;
}

.shp-scan-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-weight: 800;
  font-size: 0.9rem;
}

.shp-scan-badge {
  font-size: 0.72rem;
  font-weight: 800;
  padding: 0.14rem 0.5rem;
  border-radius: 999px;
  background: var(--app-card);
  color: var(--app-muted);
}

.shp-scan-row.cat-true .shp-scan-badge { background: var(--app-mint-bg); color: var(--app-mint-ink); }
.shp-scan-row.cat-distorted .shp-scan-badge,
.shp-scan-row.cat-distorted_hard .shp-scan-badge { background: var(--app-rose-bg); color: var(--app-rose-ink); }
.shp-scan-row.cat-quote .shp-scan-badge { background: var(--app-amber-bg); color: var(--app-amber-ink); }

.shp-scan-by {
  margin-left: auto;
  font-size: 0.75rem;
  color: var(--app-muted);
  font-weight: 600;
}

.shp-scan-ref {
  font-size: 0.85rem;
}

.shp-scan-swap {
  color: var(--app-rose-ink);
  margin-left: 0.35rem;
  font-weight: 700;
}

.shp-scan-text {
  margin: 0;
  font-size: 0.82rem;
  color: var(--app-muted);
  line-height: 1.35;
}

/* Shared & Quiz Mode Styles */
.shp-center {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: max(16px, env(safe-area-inset-top, 0px)) max(16px, env(safe-area-inset-right, 0px)) 24px max(16px, env(safe-area-inset-left, 0px));
}

.shp-card {
  width: 100%;
  max-width: 420px;
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: 16px;
  padding: 1.35rem;
  box-shadow: var(--app-shadow-soft);
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.shp-card--center {
  text-align: center;
  align-items: center;
}

.shp-eyebrow {
  font-size: 0.76rem;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--app-accent-deep);
  font-weight: 800;
}

.shp-title,
.shp-nick {
  margin: 0;
  font-size: 1.6rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--app-ink);
}

.shp-muted {
  margin: 0;
  color: var(--app-muted);
  line-height: 1.45;
  font-size: 0.94rem;
}

.shp-input {
  width: 100%;
  padding: 0.85rem 1rem;
  border-radius: var(--app-radius-sm);
  border: 1px solid var(--app-border-strong);
  background: var(--app-surface);
  color: var(--app-ink);
  font-size: 1rem;
}

.shp-btn {
  min-height: 46px;
  padding: 0.8rem 1.25rem;
  border-radius: var(--app-radius-pill);
  border: 1px solid var(--app-border-strong);
  font-weight: 700;
  font-size: 0.98rem;
  cursor: pointer;
  background: var(--app-card);
  color: var(--app-ink);
}

.shp-btn--sm {
  min-height: 40px;
  padding: 0.45rem 0.9rem;
  font-size: 0.85rem;
}

.shp-btn--primary {
  background: var(--app-accent-solid);
  border-color: var(--app-accent-solid);
  color: #ffffff;
  box-shadow: var(--app-shadow-btn);
}

.shp-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.shp-pulse {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--app-mint-ink);
  box-shadow: 0 0 0 7px var(--app-mint-bg);
}

.shp-question-wrap {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
  padding: max(14px, env(safe-area-inset-top, 0px)) max(16px, env(safe-area-inset-right, 0px)) 20px max(16px, env(safe-area-inset-left, 0px));
  max-width: 760px;
  width: 100%;
  margin: 0 auto;
}

.shp-prompt-bar {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 13px 68px 17px 14px;
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-lg);
  box-shadow: var(--app-shadow-soft);
}

.shp-q-badge {
  flex: 0 0 auto;
  min-width: 34px;
  height: 34px;
  padding: 0 6px;
  border-radius: 10px;
  background: var(--app-accent-soft);
  border: 1px solid var(--app-accent-border);
  color: var(--app-accent-deep);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 0.92rem;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  position: relative;
  z-index: 1;
}

.shp-q-text {
  margin: 0;
  flex: 1;
  font-size: clamp(1.02rem, 2.5vw, 1.25rem);
  font-weight: 800;
  letter-spacing: -0.015em;
  line-height: 1.35;
  color: var(--app-ink);
  position: relative;
  z-index: 1;
}

.shp-timer {
  position: absolute;
  top: 12px;
  right: 12px;
  padding: 0.25rem 0.65rem;
  border-radius: 999px;
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  color: var(--app-ink);
  font-weight: 800;
  font-size: 0.85rem;
  font-variant-numeric: tabular-nums;
  z-index: 1;
}

.shp-timer.hurry {
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 38%, transparent);
  color: var(--app-rose-ink);
}

.shp-paused-banner {
  background: var(--app-amber-bg);
  border: 1px solid color-mix(in srgb, var(--app-amber-ink) 35%, transparent);
  color: var(--app-amber-ink);
  padding: 0.6rem 0.9rem;
  border-radius: var(--app-radius-md);
  text-align: center;
  font-weight: 700;
  font-size: 0.92rem;
}

.shp-answers {
  display: grid;
  grid-template-columns: 1fr;
  gap: 10px;
}

.shp-ans-btn {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 68px;
  padding: 13px 16px;
  border-radius: var(--app-radius-lg);
  border: 1.5px solid var(--app-border);
  background: var(--app-card);
  color: var(--app-ink);
  font-size: 1rem;
  font-weight: 700;
  text-align: left;
  cursor: pointer;
  box-shadow: var(--app-shadow-soft);
  transition: border-color 0.14s var(--app-ease), background-color 0.14s var(--app-ease), transform 0.12s var(--app-ease), opacity 0.15s ease;
}

.shp-ans-btn:hover:not(:disabled) {
  border-color: var(--app-accent-border);
  background: var(--app-surface);
}

.shp-ans-btn:active:not(:disabled) {
  transform: scale(0.985);
}

.shp-ans-btn.selected {
  background: var(--app-accent-soft);
  border: 2px solid var(--app-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 18%, transparent);
}

.shp-ans-btn.dimmed {
  opacity: 0.5;
}

.shp-ans-btn:disabled {
  cursor: default;
}

.shp-ans-shape {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  background: var(--app-surface);
  color: var(--app-muted);
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  transition: background-color 0.14s ease, color 0.14s ease;
}

.shp-ans-btn.color-0 .shp-ans-shape { background: var(--app-brick-bg); color: var(--app-brick-ink); }
.shp-ans-btn.color-1 .shp-ans-shape { background: var(--app-accent-soft); color: var(--app-accent-deep); }
.shp-ans-btn.color-2 .shp-ans-shape { background: var(--app-amber-bg); color: var(--app-amber-ink); }
.shp-ans-btn.color-3 .shp-ans-shape { background: var(--app-mint-bg); color: var(--app-mint-ink); }

.shp-ans-btn.selected .shp-ans-shape {
  background: var(--app-accent-solid);
  color: #ffffff;
}

.shp-ans-text {
  flex: 1;
  line-height: 1.3;
}

.shp-submitted-note {
  text-align: center;
  color: var(--app-muted);
  font-weight: 700;
  font-size: 0.92rem;
  margin: 0.25rem 0 0;
}

.shp-result-card {
  width: 100%;
  max-width: 440px;
  border-radius: 20px;
  padding: 2rem 1.5rem;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.85rem;
  box-shadow: var(--app-shadow-lift);
}

.shp-result-card.is-correct {
  background: var(--app-mint-bg);
  border: 1.5px solid color-mix(in srgb, var(--app-mint-ink) 38%, transparent);
}

.shp-result-card.is-wrong {
  background: var(--app-card);
  border: 1.5px solid color-mix(in srgb, var(--app-rose-ink) 38%, transparent);
}

.shp-result-card.is-timeout {
  background: var(--app-card);
  border: 1.5px solid color-mix(in srgb, var(--app-amber-ink) 38%, transparent);
}

.shp-result-icon {
  width: 64px;
  height: 64px;
  border-radius: 999px;
  display: grid;
  place-items: center;
}

.shp-result-card.is-correct .shp-result-icon {
  background: var(--app-mint-ink);
  color: #ffffff;
}

.shp-result-card.is-wrong .shp-result-icon {
  background: var(--app-rose-bg);
  color: var(--app-rose-ink);
}

.shp-result-card.is-timeout .shp-result-icon {
  background: var(--app-amber-bg);
  color: var(--app-amber-ink);
}

.shp-result-title {
  margin: 0;
  font-size: 2rem;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.shp-result-card.is-correct .shp-result-title {
  color: var(--app-mint-ink);
}

.shp-result-card.is-wrong .shp-result-title,
.shp-result-card.is-timeout .shp-result-title {
  color: var(--app-ink);
}

.shp-run-callout {
  margin: 0;
  font-size: 1.15rem;
  line-height: 1.35;
  color: var(--app-ink);
  font-weight: 700;
}

.shp-run-role {
  margin: 0;
  padding: 0.5rem 0.95rem;
  border-radius: 10px;
  background: var(--app-card);
  border: 1px solid var(--app-border);
  color: var(--app-muted);
  font-size: 0.95rem;
  font-weight: 700;
}

.shp-run-role strong {
  color: var(--app-ink);
}

.shp-correct-hint {
  margin: 0;
  color: var(--app-muted);
  font-size: 0.98rem;
}

.shp-correct-hint strong {
  color: var(--app-ink);
}

.shp-team-action-error {
  flex-basis: 100%;
  font-size: 0.82rem;
  font-weight: 700;
  color: var(--app-rose-ink, #f87171);
}

.shp-no-team-hint {
  padding: 0.55rem 0.9rem;
  text-align: center;
  font-size: 0.84rem;
  font-weight: 600;
  background: var(--app-surface, #1e293b);
  border-bottom: 1px solid var(--app-border, rgba(148, 163, 184, 0.2));
  color: var(--app-muted, #94a3b8);
}

.shp-answer-notice {
  margin: 0.35rem 0 0;
  padding: 0.6rem 0.85rem;
  border-radius: 10px;
  text-align: center;
  font-size: 0.9rem;
  font-weight: 700;
  background: rgba(245, 158, 11, 0.16);
  border: 1px solid rgba(245, 158, 11, 0.5);
  color: var(--app-ink);
}
</style>
