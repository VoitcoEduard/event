<template>
  <div class="sh-host">
    <header class="sh-header">
      <div class="sh-header-left">
        <button type="button" class="sh-btn sh-btn--ghost" @click="goBack">
          <AppIcon name="arrowLeft" :size="16" />
          <span>Назад к событию</span>
        </button>
        <div class="sh-title-block">
          <span class="sh-eyebrow">Охота за припасами · Кастомный модуль</span>
          <h1 class="sh-title">{{ moduleName || 'Охота за припасами' }}</h1>
        </div>
      </div>

      <div class="sh-header-right">
        <div v-if="pin" class="sh-pin-pill">
          <span class="sh-pin-label">PIN</span>
          <strong class="sh-pin-val">{{ pin }}</strong>
        </div>

        <button
          type="button"
          class="sh-btn"
          :class="isOnProjector ? 'sh-btn--active' : 'sh-btn--secondary'"
          @click="showOnProjector"
        >
          <AppIcon name="eye" :size="16" />
          <span>{{ isOnProjector ? 'На проекторе' : 'Вывести на проектор' }}</span>
        </button>

        <div class="sh-mode-switch" role="group" aria-label="Режим проектора">
          <button
            type="button"
            class="sh-mode-btn"
            :class="{ active: projectorMode === 'quiz' }"
            @click="setProjectorMode('quiz')"
          >
            Проектор: Викторина
          </button>
          <button
            type="button"
            class="sh-mode-btn"
            :class="{ active: projectorMode === 'audit' }"
            @click="setProjectorMode('audit')"
          >
            Проектор: Итоги карточек
          </button>
        </div>
      </div>
    </header>

    <nav class="sh-tabs" role="tablist">
      <button
        type="button"
        role="tab"
        class="sh-tab"
        :class="{ active: activeTab === 'quiz' }"
        :aria-selected="activeTab === 'quiz'"
        @click="activeTab = 'quiz'"
      >
        <AppIcon name="quiz" :size="18" />
        <span>Викторина и роли</span>
        <span class="sh-tab-badge">{{ currentIndex + 1 }}/{{ totalQuestions || questionCount }}</span>
      </button>

      <button
        type="button"
        role="tab"
        class="sh-tab"
        :class="{ active: activeTab === 'audit' }"
        :aria-selected="activeTab === 'audit'"
        @click="focusAuditTab"
      >
        <AppIcon name="listCheck" :size="18" />
        <span>Проверка карточек (400)</span>
        <span class="sh-tab-badge">{{ scans.length }}</span>
      </button>
    </nav>

    <main v-show="activeTab === 'quiz'" class="sh-main sh-grid-quiz">
      <!-- Left: Quiz Stage & Controls -->
      <section class="sh-card sh-quiz-stage">
        <div class="sh-card-head">
          <div>
            <span class="sh-state-pill" :class="`state-${gameState}`">{{ stateLabel }}</span>
            <span v-if="paused" class="sh-paused-pill">ПАУЗА</span>
          </div>
          <div class="sh-players-stat">
            <AppIcon name="teams" :size="16" />
            <span>{{ players.length }} подключено</span>
            <span v-if="gameState === 'question-active'">· Ответили: {{ answeredCount }}/{{ players.length }}</span>
          </div>
        </div>

        <!-- Lobby -->
        <div v-if="gameState === 'lobby'" class="sh-lobby">
          <div class="sh-lobby-qr">
            <QRCodeVue :value="joinUrl" :size="168" level="M" />
            <div class="sh-lobby-pin">{{ pin }}</div>
          </div>
          <div class="sh-lobby-info">
            <h2>Готовы к «Охоте за припасами»</h2>
            <p class="sh-muted">
              Вопросов в модуле: <strong>{{ questionCount }}</strong> · Темп: <strong>15 сек</strong> · Автопереход включён.
            </p>
            <div class="sh-preset-row">
              <span class="sh-muted">Загрузить базу вопросов:</span>
              <button type="button" class="sh-btn sh-btn--sm" :disabled="busy" @click="loadPresetQuestions(60)">
                60 вопросов
              </button>
              <button type="button" class="sh-btn sh-btn--sm" :disabled="busy" @click="loadPresetQuestions(80)">
                Все 80 вопросов
              </button>
            </div>
            <div class="sh-actions-row">
              <button
                type="button"
                class="sh-btn sh-btn--primary sh-btn--lg"
                :disabled="questionCount === 0"
                @click="startQuiz"
              >
                <AppIcon name="play" :size="18" />
                <span>Запустить авто-викторину</span>
              </button>
            </div>
            <div v-if="players.length" class="sh-player-chips">
              <span v-for="p in players" :key="p.id" class="sh-chip">{{ p.nickname }}</span>
            </div>
          </div>
        </div>

        <!-- Active Question / Results -->
        <div v-else-if="gameState === 'question-active' || gameState === 'question-presenting' || gameState === 'results'" class="sh-live-question">
          <div class="sh-q-top">
            <span class="sh-q-num">Вопрос {{ currentIndex + 1 }} из {{ totalQuestions }}</span>
            <div class="sh-q-timer" :class="{ hurry: timeRemaining <= 5 && gameState === 'question-active' }">
              <AppIcon name="clock" :size="18" />
              <span>{{ paused ? `${Math.ceil(pausedRemainingMs / 1000)}с (пауза)` : `${timeRemaining}с` }}</span>
            </div>
          </div>

          <h2 class="sh-q-text">{{ currentQuestion?.text || 'Загрузка вопроса...' }}</h2>

          <div v-if="currentQuestion?.answers?.length" class="sh-options-grid">
            <div
              v-for="(ans, idx) in currentQuestion.answers"
              :key="idx"
              class="sh-option"
              :class="[`opt-${idx}`, { 'is-correct': currentQuestion.correctIndex === idx }]"
            >
              <span class="sh-opt-letter">{{ ['А', 'Б', 'В', 'Г'][idx] || idx + 1 }}</span>
              <span class="sh-opt-text">{{ ans }}</span>
              <span v-if="gameState === 'results'" class="sh-opt-count">{{ answerCounts[idx] || 0 }}</span>
            </div>
          </div>

          <p v-if="currentQuestion?.correctAnswerText" class="sh-ref-note">
            Ответ: {{ currentQuestion.correctAnswerText }}
          </p>

          <div class="sh-actions-row sh-actions-row--controls">
            <button
              v-if="autoAdvance && !paused && (gameState === 'question-active' || gameState === 'results')"
              type="button"
              class="sh-btn sh-btn--warning"
              @click="pauseQuiz"
            >
              <AppIcon name="pause" :size="16" />
              <span>Пауза</span>
            </button>
            <button
              v-if="paused"
              type="button"
              class="sh-btn sh-btn--primary"
              @click="resumeQuiz"
            >
              <AppIcon name="play" :size="16" />
              <span>Продолжить</span>
            </button>
            <button
              v-if="gameState === 'question-active'"
              type="button"
              class="sh-btn sh-btn--secondary"
              :disabled="paused"
              @click="showResults"
            >
              Показать ответ сейчас
            </button>
            <button
              v-if="currentIndex + 1 < totalQuestions"
              type="button"
              class="sh-btn sh-btn--secondary"
              :disabled="paused"
              @click="nextQuestion"
            >
              Следующий вопрос →
            </button>
            <button
              type="button"
              class="sh-btn sh-btn--danger"
              @click="endQuiz"
            >
              Завершить викторину
            </button>
          </div>
        </div>

        <!-- Finished -->
        <div v-else-if="gameState === 'finished'" class="sh-finished">
          <h2>Викторина завершена!</h2>
          <p class="sh-muted">Переходите во вкладку «Проверка карточек», чтобы пробить 3-символьные коды собранных бумажек по командам.</p>
          <div class="sh-actions-row">
            <button type="button" class="sh-btn sh-btn--primary sh-btn--lg" @click="focusAuditTab">
              <AppIcon name="listCheck" :size="18" />
              <span>Перейти к проверке карточек</span>
            </button>
            <button type="button" class="sh-btn sh-btn--secondary" @click="resetQuiz">
              Сбросить викторину
            </button>
          </div>
        </div>
      </section>

      <!-- Right: Role Restrictions Control -->
      <aside class="sh-card sh-roles-panel">
        <div class="sh-card-head">
          <h2>Ограничения по должностям</h2>
          <span v-if="activeRole?.isOverride" class="sh-badge-override">Ручной режим</span>
          <span v-else class="sh-badge-auto">По расписанию</span>
        </div>

        <div class="sh-active-role-box">
          <div class="sh-active-role-kicker">СЕЙЧАС БЕГУТ К ТАЗИКУ</div>
          <div class="sh-active-role-name">{{ activeRole?.label || 'Все должности' }}</div>
          <div v-if="activeRole?.nextLabel && !activeRole?.isOverride" class="sh-active-role-next">
            Далее (с вопроса {{ activeRole.nextAt }}): <strong>{{ activeRole.nextLabel }}</strong>
          </div>
        </div>

        <div class="sh-role-quick-actions">
          <button
            type="button"
            class="sh-btn sh-btn--sm"
            :class="{ 'sh-btn--primary': !activeRole?.isOverride }"
            @click="clearRoleOverride"
          >
            По расписанию
          </button>
          <button
            type="button"
            class="sh-btn sh-btn--sm"
            :class="{ 'sh-btn--primary': activeRole?.isOverride && activeRole?.label === 'Все должности' }"
            @click="setRoleOverride(['Все должности'], 'Все должности')"
          >
            Все должности
          </button>
        </div>

        <div class="sh-role-picker">
          <p class="sh-label">Быстрый ручной выбор ролей (выберите 1–3 и примените):</p>
          <div class="sh-role-chips">
            <button
              v-for="role in garrisonRoles"
              :key="role"
              type="button"
              class="sh-role-chip"
              :class="{ selected: manualRoles.includes(role) }"
              @click="toggleManualRole(role)"
            >
              {{ role }}
            </button>
          </div>
          <button
            type="button"
            class="sh-btn sh-btn--secondary sh-btn--full"
            :disabled="manualRoles.length === 0 || busy"
            @click="applyManualRoles"
          >
            Вывести на экран: {{ manualRoles.length ? manualRoles.join(' и ') : 'выберите роли' }}
          </button>
        </div>

        <details class="sh-schedule-details">
          <summary>Расписание по вопросам ({{ roleSchedule.length }} интервалов)</summary>
          <div class="sh-schedule-list">
            <div v-for="(rule, i) in roleSchedule" :key="rule.id || i" class="sh-schedule-row">
              <span class="sh-schedule-range">
                В. {{ rule.fromQuestion }}{{ rule.toQuestion ? `–${rule.toQuestion}` : '+' }}
              </span>
              <span class="sh-schedule-label">{{ rule.label || rule.roles.join(' и ') }}</span>
              <button
                type="button"
                class="sh-btn sh-btn--xs"
                @click="setRoleOverride(rule.roles, rule.label || rule.roles.join(' и '))"
              >
                Включить
              </button>
            </div>
          </div>
        </details>
      </aside>
    </main>

    <!-- Tab 2: Card Audit (400 Cards) -->
    <main v-show="activeTab === 'audit'" class="sh-main sh-grid-audit">
      <section class="sh-card sh-scanner-panel">
        <div class="sh-card-head">
          <div>
            <h2>Проверка карточек по коду</h2>
            <p class="sh-muted">
              База: {{ catalog?.totalCards || 400 }} карточек (200 верных · 100 искажённых · 100 цитат).
              Пробито всего: <strong>{{ scans.length }}</strong>.
            </p>
          </div>
          <button
            type="button"
            class="sh-btn sh-btn--secondary"
            :disabled="!selectedTeamScans.length || scanBusy"
            @click="undoLastForTeam"
          >
            Отменить последний
          </button>
        </div>

        <!-- Team Selector -->
        <div class="sh-team-selector">
          <div class="sh-team-pills">
            <button
              v-for="t in teams"
              :key="t.id"
              type="button"
              class="sh-team-pill"
              :class="{ active: selectedTeamId === t.id }"
              @click="selectTeam(t.id)"
            >
              <span class="sh-team-dot" :style="{ background: t.color || '#6366f1' }"></span>
              <span class="sh-team-name">{{ t.name }}</span>
              <span class="sh-team-mini">{{ teamSummaryMap[t.id]?.score ?? 0 }} б. ({{ teamSummaryMap[t.id]?.totalCards ?? 0 }})</span>
            </button>
          </div>

          <form class="sh-add-team-inline" @submit.prevent="addCustomTeam">
            <input
              v-model="newTeamName"
              type="text"
              class="sh-input sh-input--sm"
              placeholder="Добавить команду вручную..."
              maxlength="60"
            />
            <button type="submit" class="sh-btn sh-btn--sm" :disabled="!newTeamName.trim() || busy">
              + Команда
            </button>
          </form>
        </div>

        <!-- 3-Char Auto-Submit Input -->
        <div class="sh-code-entry" :class="{ disabled: !selectedTeamId }">
          <label for="sh-code-input" class="sh-code-label">
            <template v-if="selectedTeam">
              Команда: <strong>{{ selectedTeam.name }}</strong> — введите 3 символа кода (отправка автоматическая)
            </template>
            <template v-else>
              Сначала выберите или добавьте команду выше
            </template>
          </label>
          <div class="sh-code-input-wrap">
            <input
              id="sh-code-input"
              ref="codeInputRef"
              v-model="codeInput"
              type="text"
              maxlength="3"
              autocomplete="off"
              autocapitalize="characters"
              spellcheck="false"
              class="sh-code-input"
              placeholder="23K"
              :disabled="!selectedTeamId || scanBusy"
              @input="onCodeInput"
              @keydown.enter.prevent="submitCode"
            />
            <button
              type="button"
              class="sh-btn sh-btn--primary sh-btn--lg"
              :disabled="!selectedTeamId || codeInput.trim().length !== 3 || scanBusy"
              @click="submitCode"
            >
              Проверить
            </button>
          </div>
        </div>

        <!-- Instant Verdict Feedback -->
        <div v-if="lastFeedback" class="sh-verdict" :class="`verdict-${lastFeedback.kind}`" role="status" aria-live="polite">
          <div class="sh-verdict-top">
            <span class="sh-verdict-code">{{ lastFeedback.code }}</span>
            <strong class="sh-verdict-title">{{ lastFeedback.title }}</strong>
            <span v-if="lastFeedback.reference" class="sh-verdict-ref">{{ lastFeedback.reference }}</span>
          </div>
          <div v-if="lastFeedback.flawedWord || lastFeedback.originalWord" class="sh-verdict-swap">
            Подменено слово:
            <span class="swap-bad">{{ lastFeedback.flawedWord }}</span>
            →
            <span class="swap-good">{{ lastFeedback.originalWord }}</span>
          </div>
          <p v-if="lastFeedback.text" class="sh-verdict-text">{{ lastFeedback.text }}</p>
          <p v-if="lastFeedback.detail" class="sh-verdict-detail">{{ lastFeedback.detail }}</p>
        </div>

        <!-- Scanned Cards List for Selected Team -->
        <div class="sh-team-scans">
          <div class="sh-section-head">
            <h3>Карточки команды {{ selectedTeam?.name || '' }} ({{ selectedTeamScans.length }})</h3>
          </div>
          <div v-if="!selectedTeamScans.length" class="sh-empty">
            Пока нет проверенных карточек для этой команды.
          </div>
          <ul v-else class="sh-scans-list">
            <li v-for="scan in selectedTeamScans" :key="scan.id" class="sh-scan-row" :class="`cat-${scan.category}`">
              <span class="sh-scan-code">{{ scan.code }}</span>
              <span class="sh-scan-badge">{{ categoryLabel(scan.category) }}</span>
              <div class="sh-scan-body">
                <div class="sh-scan-ref">
                  <strong>{{ scan.reference }}</strong>
                  <span v-if="scan.flawedWord" class="sh-scan-swap">
                    ({{ scan.flawedWord }} → {{ scan.originalWord }})
                  </span>
                </div>
                <div class="sh-scan-text">{{ scan.text }}</div>
              </div>
              <button
                type="button"
                class="sh-icon-btn"
                title="Удалить карточку"
                @click="deleteScan(scan.id)"
              >
                <AppIcon name="trash" :size="16" />
              </button>
            </li>
          </ul>
        </div>
      </section>

      <!-- Right: Standings, Scoring & Publish -->
      <aside class="sh-card sh-summary-panel">
        <div class="sh-card-head">
          <h2>Сводка по командам</h2>
          <span v-if="scoresPublished" class="sh-badge-auto">Опубликовано</span>
        </div>

        <div v-if="!summaries.length" class="sh-empty">
          Добавьте команды или откройте модуль «Команды» в событии.
        </div>

        <table v-else class="sh-table">
          <thead>
            <tr>
              <th>#</th>
              <th>Команда</th>
              <th title="Настоящие стихи">✅</th>
              <th title="Искажённые стихи">❌</th>
              <th title="Цитаты">💬</th>
              <th>Баллы</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(row, idx) in summaries"
              :key="row.teamId"
              :class="{ selected: row.teamId === selectedTeamId }"
              @click="selectTeam(row.teamId)"
            >
              <td>{{ idx + 1 }}</td>
              <td>
                <span class="sh-team-dot" :style="{ background: row.teamColor || '#6366f1' }"></span>
                {{ row.teamName }}
              </td>
              <td class="num good">{{ row.validCount }}</td>
              <td class="num bad">{{ row.distortedCount }}</td>
              <td class="num warn">{{ row.quoteCount }}</td>
              <td class="num score">{{ row.score }}</td>
            </tr>
          </tbody>
        </table>

        <div class="sh-scoring-box">
          <h3>Формула подсчёта</h3>
          <div class="sh-scoring-grid">
            <label>
              <span>+ за верный стих</span>
              <input v-model.number="scoring.validPoints" type="number" min="0" max="100" class="sh-input" />
            </label>
            <label>
              <span>− за искажённый</span>
              <input v-model.number="scoring.distortedPenalty" type="number" min="0" max="100" class="sh-input" />
            </label>
            <label>
              <span>− за цитату</span>
              <input v-model.number="scoring.quotePenalty" type="number" min="0" max="100" class="sh-input" />
            </label>
          </div>
          <label class="sh-checkbox">
            <input v-model="scoring.allowNegative" type="checkbox" />
            <span>Разрешить отрицательный итог</span>
          </label>
          <button type="button" class="sh-btn sh-btn--secondary sh-btn--full" :disabled="busy" @click="saveScoring">
            Сохранить формулу
          </button>
        </div>

        <div class="sh-publish-actions">
          <button
            type="button"
            class="sh-btn sh-btn--primary sh-btn--full"
            :disabled="busy || !summaries.length"
            @click="publishScores"
          >
            <AppIcon name="trophy" :size="16" />
            <span>{{ scoresPublished ? 'Обновить баллы в событии' : 'Начислить баллы в событие' }}</span>
          </button>
          <button
            type="button"
            class="sh-btn sh-btn--secondary sh-btn--full"
            @click="showAuditOnProjector"
          >
            <AppIcon name="chart" :size="16" />
            <span>Показать итоги на проекторе</span>
          </button>
          <button
            type="button"
            class="sh-btn sh-btn--danger sh-btn--full"
            :disabled="busy || !scans.length"
            @click="resetAllScans"
          >
            Сбросить все сканы
          </button>
        </div>
      </aside>
    </main>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import QRCodeVue from 'qrcode.vue'
import AppIcon from '../components/AppIcon.vue'
import { quizWS } from '../services/websocket'
import { API_BASE_URL, getAuthHeaders } from '../utils'
import { useToast } from '../composables/useToast'
import { useDialog } from '../composables/useDialog'
import { useSmoothCountdown } from '../composables/useSmoothCountdown'

const props = defineProps({
  eventName: { type: String, default: '' },
  moduleName: { type: String, default: '' },
  pin: { type: String, default: '' }
})

const route = useRoute()
const router = useRouter()
const { success, error, info } = useToast()
const { confirm } = useDialog()

const eventId = computed(() => String(route.params.eventId || ''))
const moduleId = computed(() => String(route.params.moduleId || ''))
const joinUrl = computed(() => `${window.location.origin}/?pin=${encodeURIComponent(props.pin || '')}`)

const activeTab = ref('quiz')
const busy = ref(false)
const scanBusy = ref(false)
const isOnProjector = ref(false)

// Quiz state
const gameState = ref('lobby')
const autoAdvance = ref(true)
const paused = ref(false)
const pausedRemainingMs = ref(0)
const players = ref([])
const questions = ref([])
const questionCount = ref(60)
const totalQuestions = ref(0)
const currentIndex = ref(0)
const answerCounts = ref({})
const answeredCount = ref(0)
const timeRemaining = ref(15)

const countdown = useSmoothCountdown()

// Supply Hunt state
const projectorMode = ref('quiz')
const teams = ref([])
const customTeams = ref([])
const scans = ref([])
const summaries = ref([])
const roleSchedule = ref([])
const roleOverride = ref(null)
const garrisonRoles = ref([
  'Плотник', 'Певчий', 'Страж', 'Повар', 'Гонец',
  'Земледелец', 'Врачеватель', 'Писчий', 'Пастырь', 'Кормчий'
])
const manualRoles = ref([])
const catalog = ref(null)
const scoresPublished = ref(false)
const scoring = reactive({
  validPoints: 5,
  distortedPenalty: 2,
  quotePenalty: 2,
  allowNegative: false
})

// Audit UI state
const selectedTeamId = ref('')
const newTeamName = ref('')
const codeInput = ref('')
const codeInputRef = ref(null)
const lastFeedback = ref(null)

let timerWatchHandle = null

const currentQuestion = computed(() => questions.value[currentIndex.value] || null)

const activeRole = computed(() => {
  if (roleOverride.value?.active && (roleOverride.value.roles?.length || roleOverride.value.label)) {
    const roles = roleOverride.value.roles || []
    return {
      roles,
      label: roleOverride.value.label || roles.join(' и '),
      isOverride: true
    }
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

const stateLabel = computed(() => ({
  lobby: 'Лобби',
  'question-presenting': 'Подготовка',
  'question-active': 'Идёт вопрос',
  results: 'Показ ответа',
  finished: 'Завершено'
}[gameState.value] || gameState.value))

const selectedTeam = computed(() => teams.value.find(t => t.id === selectedTeamId.value) || null)

const teamSummaryMap = computed(() => {
  const m = {}
  for (const row of summaries.value) m[row.teamId] = row
  return m
})

const selectedTeamScans = computed(() => (
  [...scans.value]
    .filter(s => s.teamId === selectedTeamId.value)
    .reverse()
))

function categoryLabel(cat) {
  if (cat === 'true') return 'Верный'
  if (cat === 'distorted') return 'Искажён'
  return 'Цитата'
}

function goBack() {
  router.push(`/admin/events/${eventId.value}`)
}

async function fetchAdminData() {
  try {
    const headers = getAuthHeaders()
    const [adminRes, modRes, screenRes] = await Promise.all([
      fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/admin`, { headers }),
      fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}`, { headers }),
      fetch(`${API_BASE_URL}/events/${eventId.value}/screen-state`, { headers })
    ])
    if (adminRes.ok) {
      const data = await adminRes.json()
      applyAdminPayload(data)
    }
    if (modRes.ok) {
      const mod = await modRes.json()
      if (Array.isArray(mod?.data?.questions)) {
        questions.value = mod.data.questions
        questionCount.value = mod.data.questions.length
      }
      if (typeof mod?.data?.autoAdvance === 'boolean') {
        autoAdvance.value = mod.data.autoAdvance
      }
    }
    if (screenRes.ok) {
      const st = await screenRes.json()
      isOnProjector.value = st?.currentView === 'module' && st?.activeModuleId === moduleId.value
    }
  } catch (e) {
    error('Не удалось загрузить данные модуля')
  }
}

function applyAdminPayload(data) {
  if (!data) return
  if (data.projectorMode) projectorMode.value = data.projectorMode
  if (Array.isArray(data.teams)) {
    teams.value = data.teams
    if (!selectedTeamId.value && teams.value.length > 0) {
      selectedTeamId.value = teams.value[0].id
    }
  }
  if (Array.isArray(data.customTeams)) customTeams.value = data.customTeams
  if (Array.isArray(data.scans)) scans.value = data.scans
  if (Array.isArray(data.summaries)) summaries.value = data.summaries
  if (Array.isArray(data.roleSchedule)) roleSchedule.value = data.roleSchedule
  roleOverride.value = data.roleOverride || null
  if (Array.isArray(data.garrisonRoles) && data.garrisonRoles.length) {
    garrisonRoles.value = data.garrisonRoles
  }
  if (data.catalog) catalog.value = data.catalog
  if (typeof data.questionCount === 'number') questionCount.value = data.questionCount
  scoresPublished.value = Boolean(data.scoresPublished)
  if (data.scoring) {
    scoring.validPoints = data.scoring.validPoints ?? 5
    scoring.distortedPenalty = data.scoring.distortedPenalty ?? 2
    scoring.quotePenalty = data.scoring.quotePenalty ?? 2
    scoring.allowNegative = Boolean(data.scoring.allowNegative)
  }
}

async function showOnProjector() {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/screen-state`, {
      method: 'PUT',
      headers: { ...getAuthHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify({ currentView: 'module', activeModuleId: moduleId.value })
    })
    if (!res.ok) throw new Error('Failed')
    isOnProjector.value = true
    success('Модуль выведен на проектор')
  } catch {
    error('Не удалось переключить проектор')
  }
}

async function patchSettings(body, toastMsg = '') {
  busy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/settings`, {
      method: 'PUT',
      headers: { ...getAuthHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    if (!res.ok) throw new Error(await res.text())
    const data = await res.json()
    applyAdminPayload(data)
    if (toastMsg) success(toastMsg)
    return true
  } catch (e) {
    error(e?.message || 'Ошибка сохранения настроек')
    return false
  } finally {
    busy.value = false
  }
}

async function setProjectorMode(mode) {
  await patchSettings({ projectorMode: mode })
}

async function showAuditOnProjector() {
  await patchSettings({ projectorMode: 'audit' })
  await showOnProjector()
}

async function loadPresetQuestions(count) {
  const ok = await patchSettings({ loadPresetQuestions: count }, `Загружено ${count} вопросов`)
  if (ok) {
    await fetchAdminData()
  }
}

function toggleManualRole(role) {
  const idx = manualRoles.value.indexOf(role)
  if (idx >= 0) {
    manualRoles.value.splice(idx, 1)
  } else {
    manualRoles.value.push(role)
  }
}

async function setRoleOverride(roles, label = '') {
  await patchSettings({
    roleOverride: { active: true, roles, label: label || roles.join(' и ') }
  }, `Активные роли: ${label || roles.join(' и ')}`)
}

async function applyManualRoles() {
  if (!manualRoles.value.length) return
  await setRoleOverride([...manualRoles.value])
}

async function clearRoleOverride() {
  await patchSettings({ clearOverride: true }, 'Включён режим ролей по расписанию')
}

async function saveScoring() {
  await patchSettings({ scoring: { ...scoring } }, 'Формула подсчёта сохранена')
}

async function addCustomTeam() {
  const name = newTeamName.value.trim()
  if (!name) return
  const palette = ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#ec4899', '#14b8a6', '#f97316']
  const next = [
    ...customTeams.value,
    { name, color: palette[teams.value.length % palette.length] }
  ]
  const ok = await patchSettings({ customTeams: next }, `Команда «${name}» добавлена`)
  if (ok) {
    newTeamName.value = ''
    const added = teams.value.find(t => t.name === name)
    if (added) selectedTeamId.value = added.id
  }
}

function selectTeam(teamId) {
  selectedTeamId.value = teamId
  nextTick(() => codeInputRef.value?.focus())
}

function focusAuditTab() {
  activeTab.value = 'audit'
  nextTick(() => codeInputRef.value?.focus())
}

function onCodeInput() {
  const cleaned = codeInput.value.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 3)
  codeInput.value = cleaned
  if (cleaned.length === 3 && selectedTeamId.value && !scanBusy.value) {
    submitCode()
  }
}

async function submitCode() {
  const code = codeInput.value.trim().toUpperCase()
  if (code.length !== 3 || !selectedTeamId.value || scanBusy.value) return
  scanBusy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/scan`, {
      method: 'POST',
      headers: { ...getAuthHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify({ teamId: selectedTeamId.value, code })
    })
    const payload = await res.json().catch(() => ({}))
    if (res.status === 404) {
      lastFeedback.value = {
        kind: 'error',
        code,
        title: 'Код не найден в базе 400 карточек',
        detail: 'Проверьте правильность ввода 3 символов.'
      }
      return
    }
    if (res.status === 409) {
      lastFeedback.value = {
        kind: 'duplicate',
        code,
        title: 'Эта карточка уже была пробита!',
        detail: payload.teamName ? `Уже записана за командой: ${payload.teamName}` : 'Дубликат кода.'
      }
      return
    }
    if (!res.ok) {
      throw new Error(payload?.error || 'Ошибка проверки кода')
    }
    if (Array.isArray(payload.scans)) scans.value = payload.scans
    if (Array.isArray(payload.summaries)) summaries.value = payload.summaries
    const s = payload.scan
    lastFeedback.value = {
      kind: s.category === 'true' ? 'valid' : (s.category === 'distorted' ? 'distorted' : 'quote'),
      code: s.code,
      title: s.category === 'true' ? 'Настоящий библейский стих' : (s.category === 'distorted' ? 'Искажённый стих (фейк!)' : 'Цитата известного человека'),
      reference: s.reference,
      text: s.text,
      flawedWord: s.flawedWord,
      originalWord: s.originalWord
    }
  } catch (e) {
    error(e?.message || 'Ошибка при проверке кода')
  } finally {
    codeInput.value = ''
    scanBusy.value = false
    nextTick(() => codeInputRef.value?.focus())
  }
}

async function undoLastForTeam() {
  if (!selectedTeamId.value || scanBusy.value) return
  scanBusy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/undo`, {
      method: 'POST',
      headers: { ...getAuthHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify({ teamId: selectedTeamId.value })
    })
    if (!res.ok) throw new Error('Нет записей для отмены')
    const data = await res.json()
    scans.value = data.scans || []
    summaries.value = data.summaries || []
    info(`Отменена карточка ${data.removed?.code || ''}`)
  } catch (e) {
    error(e?.message || 'Ошибка отмены')
  } finally {
    scanBusy.value = false
    nextTick(() => codeInputRef.value?.focus())
  }
}

async function deleteScan(scanId) {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/scan/${scanId}`, {
      method: 'DELETE',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Ошибка удаления')
    const data = await res.json()
    scans.value = data.scans || []
    summaries.value = data.summaries || []
  } catch {
    error('Не удалось удалить запись')
  }
}

async function publishScores() {
  busy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/publish-scores`, {
      method: 'POST',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Ошибка публикации')
    const data = await res.json()
    if (Array.isArray(data.summaries)) summaries.value = data.summaries
    scoresPublished.value = true
    success('Баллы начислены в таблицу очков события')
  } catch {
    error('Не удалось начислить баллы')
  } finally {
    busy.value = false
  }
}

async function resetAllScans() {
  const ok = await confirm('Удалить все пробитые карточки по всем командам?')
  if (!ok) return
  busy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/reset-scans`, {
      method: 'POST',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Ошибка сброса')
    const data = await res.json()
    scans.value = data.scans || []
    summaries.value = data.summaries || []
    scoresPublished.value = false
    lastFeedback.value = null
    info('Все сканы очищены')
  } catch {
    error('Не удалось сбросить сканы')
  } finally {
    busy.value = false
  }
}

// Quiz WS commands
function startQuiz() {
  quizWS.send('host:start_quiz', { moduleId: moduleId.value })
}

function showResults() {
  quizWS.send('host:show_results', { moduleId: moduleId.value })
}

function nextQuestion() {
  quizWS.send('host:next_question', { moduleId: moduleId.value })
}

function endQuiz() {
  quizWS.send('host:end_quiz', { moduleId: moduleId.value })
}

async function resetQuiz() {
  const ok = await confirm('Сбросить текущую сессию викторины в лобби?')
  if (!ok) return
  quizWS.send('host:reset_quiz', { moduleId: moduleId.value })
}

async function pauseQuiz() {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/pause`, {
      method: 'POST',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Не удалось поставить паузу')
  } catch {
    error('Не удалось поставить викторину на паузу')
  }
}

async function resumeQuiz() {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/resume`, {
      method: 'POST',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Не удалось продолжить')
  } catch {
    error('Не удалось продолжить викторину')
  }
}

function setupWS() {
  quizWS.clearHandlers()
  quizWS.on('cmd:error', (p) => {
    if (p?.message) error(p.message)
  })
  quizWS.on('cmd:state', (p) => {
    if (!p) return
    gameState.value = p.state || gameState.value
    if (typeof p.currentIndex === 'number') currentIndex.value = p.currentIndex
    if (typeof p.totalQuestions === 'number') totalQuestions.value = p.totalQuestions
    if (typeof p.autoAdvance === 'boolean') autoAdvance.value = p.autoAdvance
    paused.value = Boolean(p.paused)
    if (typeof p.pausedRemainingMs === 'number') pausedRemainingMs.value = p.pausedRemainingMs

    if (paused.value) {
      countdown.stop()
      timeRemaining.value = Math.ceil(pausedRemainingMs.value / 1000)
    } else if (p.state === 'question-active' || (p.state === 'results' && autoAdvance.value)) {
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
    if (typeof s.pausedRemainingMs === 'number') pausedRemainingMs.value = s.pausedRemainingMs
    if (Array.isArray(s.playerSignals)) {
      answeredCount.value = s.playerSignals.filter(sig => sig.questionIndex === currentIndex.value).length
    }
  })
  quizWS.on('sync:minimal', (p) => {
    if (typeof p?.answeredCount === 'number') answeredCount.value = p.answeredCount
  })
  quizWS.on('supply_hunt:state', (p) => {
    if (p?.moduleId && p.moduleId !== moduleId.value) return
    if (p?.projectorMode) projectorMode.value = p.projectorMode
    if (Array.isArray(p?.summaries)) summaries.value = p.summaries
    if (Array.isArray(p?.roleSchedule)) roleSchedule.value = p.roleSchedule
    roleOverride.value = p?.roleOverride || null
  })
  quizWS.connect(moduleId.value, '', true, false, eventId.value)
}

onMounted(async () => {
  await fetchAdminData()
  setupWS()
  timerWatchHandle = setInterval(() => {
    if (!paused.value && countdown.active.value) {
      timeRemaining.value = countdown.remainingSec.value
    }
  }, 150)
})

onUnmounted(() => {
  if (timerWatchHandle) clearInterval(timerWatchHandle)
  countdown.stop()
  quizWS.disconnect()
  quizWS.clearHandlers()
})
</script>

<style scoped>
.sh-host {
  min-height: 100vh;
  background: var(--bg-app, #0f172a);
  color: var(--text-primary, #f8fafc);
  padding: 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.sh-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  background: var(--bg-surface, #1e293b);
  border: 1px solid var(--border-subtle, rgba(148, 163, 184, 0.2));
  border-radius: 16px;
  padding: 0.9rem 1.2rem;
}

.sh-header-left, .sh-header-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.75rem;
}

.sh-eyebrow {
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--text-muted, #94a3b8);
}

.sh-title {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 800;
}

.sh-pin-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.4rem 0.75rem;
  border-radius: 999px;
  background: rgba(99, 102, 241, 0.16);
  border: 1px solid rgba(99, 102, 241, 0.35);
}

.sh-pin-label {
  font-size: 0.75rem;
  opacity: 0.8;
}

.sh-pin-val {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 1rem;
  letter-spacing: 0.08em;
}

.sh-mode-switch {
  display: inline-flex;
  background: var(--bg-elevated, rgba(15, 23, 42, 0.55));
  padding: 3px;
  border-radius: 10px;
  border: 1px solid var(--border-subtle, rgba(148, 163, 184, 0.2));
}

.sh-mode-btn {
  border: none;
  background: transparent;
  color: var(--text-secondary, #cbd5e1);
  padding: 0.4rem 0.75rem;
  border-radius: 8px;
  font-size: 0.82rem;
  font-weight: 600;
  cursor: pointer;
}

.sh-mode-btn.active {
  background: #4f46e5;
  color: #fff;
}

.sh-tabs {
  display: flex;
  gap: 0.6rem;
}

.sh-tab {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.7rem 1.15rem;
  border-radius: 12px;
  border: 1px solid var(--border-subtle, rgba(148, 163, 184, 0.25));
  background: var(--bg-surface, #1e293b);
  color: var(--text-secondary, #cbd5e1);
  font-weight: 700;
  cursor: pointer;
}

.sh-tab.active {
  background: #4f46e5;
  border-color: #6366f1;
  color: #fff;
}

.sh-tab-badge {
  padding: 0.1rem 0.5rem;
  border-radius: 999px;
  background: rgba(0, 0, 0, 0.24);
  font-size: 0.78rem;
}

.sh-grid-quiz {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) minmax(300px, 1fr);
  gap: 1rem;
  align-items: start;
}

.sh-grid-audit {
  display: grid;
  grid-template-columns: minmax(0, 1.5fr) minmax(320px, 1fr);
  gap: 1rem;
  align-items: start;
}

@media (max-width: 980px) {
  .sh-grid-quiz, .sh-grid-audit {
    grid-template-columns: 1fr;
  }
}

.sh-card {
  background: var(--bg-surface, #1e293b);
  border: 1px solid var(--border-subtle, rgba(148, 163, 184, 0.2));
  border-radius: 16px;
  padding: 1.2rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.sh-card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.sh-card-head h2 {
  margin: 0;
  font-size: 1.1rem;
}

.sh-muted {
  color: var(--text-muted, #94a3b8);
  margin: 0;
  font-size: 0.9rem;
}

.sh-state-pill, .sh-paused-pill, .sh-badge-override, .sh-badge-auto {
  display: inline-flex;
  align-items: center;
  padding: 0.25rem 0.65rem;
  border-radius: 999px;
  font-size: 0.78rem;
  font-weight: 700;
}

.sh-state-pill {
  background: rgba(99, 102, 241, 0.2);
  color: #a5b4fc;
}

.sh-paused-pill {
  margin-left: 0.5rem;
  background: rgba(245, 158, 11, 0.22);
  color: #fbbf24;
}

.sh-badge-override {
  background: rgba(245, 158, 11, 0.2);
  color: #fbbf24;
}

.sh-badge-auto {
  background: rgba(16, 185, 129, 0.2);
  color: #34d399;
}

.sh-lobby {
  display: flex;
  gap: 1.5rem;
  flex-wrap: wrap;
  align-items: flex-start;
}

.sh-lobby-qr {
  background: #fff;
  color: #0f172a;
  padding: 0.8rem;
  border-radius: 14px;
  text-align: center;
}

.sh-lobby-pin {
  margin-top: 0.5rem;
  font-weight: 900;
  font-size: 1.4rem;
  letter-spacing: 0.12em;
}

.sh-lobby-info {
  flex: 1;
  min-width: 240px;
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.sh-preset-row, .sh-actions-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.6rem;
}

.sh-player-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}

.sh-chip {
  padding: 0.25rem 0.6rem;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.16);
  font-size: 0.82rem;
}

.sh-q-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.sh-q-num {
  font-weight: 700;
  color: var(--text-muted, #94a3b8);
}

.sh-q-timer {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  font-weight: 800;
  font-size: 1.1rem;
  padding: 0.3rem 0.75rem;
  border-radius: 999px;
  background: rgba(99, 102, 241, 0.18);
}

.sh-q-timer.hurry {
  background: rgba(239, 68, 68, 0.25);
  color: #fca5a5;
}

.sh-q-text {
  margin: 0.5rem 0;
  font-size: 1.35rem;
  line-height: 1.35;
}

.sh-options-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.65rem;
}

.sh-option {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.75rem 0.9rem;
  border-radius: 12px;
  background: rgba(15, 23, 42, 0.55);
  border: 2px solid transparent;
}

.sh-option.is-correct {
  border-color: #10b981;
  background: rgba(16, 185, 129, 0.16);
}

.sh-opt-letter {
  width: 28px;
  height: 28px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  font-weight: 800;
  background: rgba(255, 255, 255, 0.12);
}

.sh-opt-text {
  flex: 1;
  font-weight: 600;
}

.sh-opt-count {
  font-weight: 800;
  padding: 0.15rem 0.5rem;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.12);
}

.sh-ref-note {
  margin: 0;
  font-size: 0.88rem;
  color: #34d399;
}

.sh-active-role-box {
  background: linear-gradient(135deg, rgba(245, 158, 11, 0.2), rgba(234, 88, 12, 0.15));
  border: 1px solid rgba(251, 191, 36, 0.4);
  border-radius: 14px;
  padding: 1rem;
  text-align: center;
}

.sh-active-role-kicker {
  font-size: 0.75rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  color: #fbbf24;
}

.sh-active-role-name {
  margin-top: 0.35rem;
  font-size: 1.55rem;
  font-weight: 900;
}

.sh-active-role-next {
  margin-top: 0.4rem;
  font-size: 0.85rem;
  color: var(--text-secondary, #cbd5e1);
}

.sh-role-quick-actions {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.sh-role-picker {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
}

.sh-label {
  margin: 0;
  font-size: 0.82rem;
  color: var(--text-muted, #94a3b8);
}

.sh-role-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}

.sh-role-chip {
  border: 1px solid var(--border-subtle, rgba(148, 163, 184, 0.3));
  background: transparent;
  color: var(--text-primary, #f8fafc);
  border-radius: 999px;
  padding: 0.35rem 0.7rem;
  font-size: 0.84rem;
  font-weight: 600;
  cursor: pointer;
}

.sh-role-chip.selected {
  background: #f59e0b;
  border-color: #f59e0b;
  color: #0f172a;
}

.sh-schedule-details {
  border-top: 1px solid var(--border-subtle, rgba(148, 163, 184, 0.18));
  padding-top: 0.75rem;
}

.sh-schedule-details summary {
  cursor: pointer;
  font-weight: 600;
  font-size: 0.9rem;
}

.sh-schedule-list {
  margin-top: 0.65rem;
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

.sh-schedule-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  font-size: 0.84rem;
  padding: 0.35rem 0.5rem;
  border-radius: 8px;
  background: rgba(15, 23, 42, 0.35);
}

.sh-schedule-range {
  font-weight: 700;
  color: #94a3b8;
  min-width: 64px;
}

.sh-schedule-label {
  flex: 1;
}

/* Audit tab */
.sh-team-selector {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

.sh-team-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
}

.sh-team-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  padding: 0.45rem 0.8rem;
  border-radius: 10px;
  border: 1px solid var(--border-subtle, rgba(148, 163, 184, 0.3));
  background: rgba(15, 23, 42, 0.45);
  color: var(--text-primary, #f8fafc);
  font-weight: 600;
  cursor: pointer;
}

.sh-team-pill.active {
  border-color: #6366f1;
  background: rgba(99, 102, 241, 0.28);
}

.sh-team-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  display: inline-block;
}

.sh-team-mini {
  font-size: 0.78rem;
  color: var(--text-muted, #94a3b8);
}

.sh-add-team-inline {
  display: flex;
  gap: 0.5rem;
}

.sh-code-entry {
  background: rgba(15, 23, 42, 0.5);
  border: 1px solid var(--border-subtle, rgba(148, 163, 184, 0.22));
  border-radius: 14px;
  padding: 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

.sh-code-entry.disabled {
  opacity: 0.55;
}

.sh-code-label {
  font-size: 0.9rem;
}

.sh-code-input-wrap {
  display: flex;
  gap: 0.75rem;
  align-items: center;
}

.sh-code-input {
  width: 150px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 2rem;
  font-weight: 900;
  letter-spacing: 0.25em;
  text-transform: uppercase;
  text-align: center;
  padding: 0.6rem 0.75rem;
  border-radius: 12px;
  border: 2px solid #6366f1;
  background: #0f172a;
  color: #fff;
}

.sh-verdict {
  border-radius: 14px;
  padding: 1rem;
  border: 2px solid transparent;
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
}

.verdict-valid {
  background: rgba(16, 185, 129, 0.16);
  border-color: #10b981;
}

.verdict-distorted {
  background: rgba(239, 68, 68, 0.16);
  border-color: #ef4444;
}

.verdict-quote {
  background: rgba(245, 158, 11, 0.16);
  border-color: #f59e0b;
}

.verdict-duplicate, .verdict-error {
  background: rgba(239, 68, 68, 0.22);
  border-color: #f87171;
}

.sh-verdict-top {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  flex-wrap: wrap;
}

.sh-verdict-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-weight: 900;
  padding: 0.15rem 0.55rem;
  border-radius: 8px;
  background: rgba(0, 0, 0, 0.3);
}

.sh-verdict-ref {
  margin-left: auto;
  font-weight: 700;
  opacity: 0.9;
}

.sh-verdict-swap {
  font-size: 0.95rem;
  font-weight: 700;
}

.swap-bad {
  background: rgba(239, 68, 68, 0.35);
  padding: 0.1rem 0.4rem;
  border-radius: 6px;
  text-decoration: line-through;
}

.swap-good {
  background: rgba(16, 185, 129, 0.35);
  padding: 0.1rem 0.4rem;
  border-radius: 6px;
}

.sh-verdict-text, .sh-verdict-detail {
  margin: 0;
  font-size: 0.92rem;
  line-height: 1.4;
}

.sh-scans-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  max-height: 360px;
  overflow-y: auto;
}

.sh-scan-row {
  display: flex;
  align-items: flex-start;
  gap: 0.65rem;
  padding: 0.65rem 0.75rem;
  border-radius: 10px;
  background: rgba(15, 23, 42, 0.45);
  border-left: 4px solid #64748b;
}

.sh-scan-row.cat-true { border-left-color: #10b981; }
.sh-scan-row.cat-distorted { border-left-color: #ef4444; }
.sh-scan-row.cat-quote { border-left-color: #f59e0b; }

.sh-scan-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-weight: 900;
  min-width: 42px;
}

.sh-scan-badge {
  font-size: 0.74rem;
  font-weight: 700;
  padding: 0.15rem 0.45rem;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.1);
  white-space: nowrap;
}

.sh-scan-body {
  flex: 1;
  min-width: 0;
}

.sh-scan-ref {
  font-size: 0.85rem;
}

.sh-scan-swap {
  margin-left: 0.4rem;
  color: #fca5a5;
  font-weight: 700;
}

.sh-scan-text {
  font-size: 0.82rem;
  color: var(--text-muted, #94a3b8);
  margin-top: 0.2rem;
}

.sh-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.9rem;
}

.sh-table th, .sh-table td {
  padding: 0.5rem 0.4rem;
  border-bottom: 1px solid rgba(148, 163, 184, 0.15);
  text-align: left;
}

.sh-table tr {
  cursor: pointer;
}

.sh-table tr.selected {
  background: rgba(99, 102, 241, 0.18);
}

.sh-table .num {
  text-align: center;
  font-weight: 700;
}

.sh-table .good { color: #34d399; }
.sh-table .bad { color: #f87171; }
.sh-table .warn { color: #fbbf24; }
.sh-table .score { font-size: 1.05rem; color: #fff; }

.sh-scoring-box {
  border-top: 1px solid rgba(148, 163, 184, 0.18);
  padding-top: 0.85rem;
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

.sh-scoring-box h3 {
  margin: 0;
  font-size: 0.95rem;
}

.sh-scoring-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.5rem;
}

.sh-scoring-grid label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  font-size: 0.78rem;
  color: var(--text-muted, #94a3b8);
}

.sh-checkbox {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.86rem;
}

.sh-publish-actions {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.sh-input {
  width: 100%;
  padding: 0.45rem 0.6rem;
  border-radius: 8px;
  border: 1px solid rgba(148, 163, 184, 0.3);
  background: #0f172a;
  color: #fff;
}

.sh-input--sm {
  max-width: 240px;
}

.sh-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.4rem;
  padding: 0.55rem 0.95rem;
  border-radius: 10px;
  border: 1px solid transparent;
  font-weight: 700;
  font-size: 0.88rem;
  cursor: pointer;
  background: rgba(148, 163, 184, 0.18);
  color: #fff;
}

.sh-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.sh-btn--primary { background: #4f46e5; border-color: #6366f1; }
.sh-btn--active { background: #059669; border-color: #10b981; }
.sh-btn--secondary { background: rgba(148, 163, 184, 0.2); border-color: rgba(148, 163, 184, 0.3); }
.sh-btn--warning { background: #d97706; border-color: #f59e0b; }
.sh-btn--danger { background: rgba(239, 68, 68, 0.22); border-color: rgba(239, 68, 68, 0.45); color: #fecaca; }
.sh-btn--ghost { background: transparent; border-color: rgba(148, 163, 184, 0.28); }
.sh-btn--lg { padding: 0.75rem 1.25rem; font-size: 1rem; }
.sh-btn--sm { padding: 0.4rem 0.7rem; font-size: 0.82rem; }
.sh-btn--xs { padding: 0.25rem 0.5rem; font-size: 0.76rem; }
.sh-btn--full { width: 100%; }

.sh-icon-btn {
  background: transparent;
  border: none;
  color: #94a3b8;
  cursor: pointer;
  padding: 0.25rem;
}
.sh-icon-btn:hover { color: #f87171; }

.sh-empty {
  color: var(--text-muted, #94a3b8);
  font-size: 0.9rem;
  padding: 0.75rem 0;
}
</style>
