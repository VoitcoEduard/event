<template>
  <SoloBibleGameShell
    v-bind="shellBindings"
    accent="gold"
    root-class="bible-order-screen"
    test-id-prefix="bible"
    :title="$t('solo.bible_order.title')"
    :subtitle="$t('solo.bible_order.subtitle')"
    :meta-count-text="$t('solo.bible_order.books_count', { count: 66 })"
    :start-label="$t('solo.bible_order.start_round')"
    :hide-default-play-card="true"
    :hide-default-finished-header="true"
    @start="handleStart"
    @quit="handleQuit"
    @play-again="handleStart"
    @change-mode="handleQuit"
  >
    <template #icon>
      <AppIcon name="book" :size="26" aria-hidden="true" />
    </template>

    <template #setup>
      <div class="sg-setting-group">
        <span class="sg-setting-label">{{ $t('solo.bible_order.scope_label') }}</span>
        <div class="sg-pill-row">
          <button
            v-for="scope in scopeOptions"
            :key="scope.id"
            type="button"
            class="sg-pill-btn"
            :class="{ 'is-active': selectedScope === scope.id }"
            :aria-pressed="selectedScope === scope.id ? 'true' : 'false'"
            :data-testid="`bible-scope-${scope.id}`"
            @click="selectedScope = scope.id"
          >
            {{ $t(scope.labelKey) }}
          </button>
        </div>

        <p v-if="anchorPreviewText" class="bible-anchor-preview" data-testid="bible-anchor-preview">
          <span>{{ $t('solo.bible_order.starting_anchors_label') }}:</span>
          <strong>{{ anchorPreviewText }}</strong>
        </p>

        <p v-if="showSynodalNote" class="bible-rule-hint" data-testid="bible-synodal-note">
          {{ $t('solo.bible_order.synodal_order_note') }}
        </p>
      </div>

      <div class="sg-setting-group">
        <span class="sg-setting-label">{{ $t('solo.bible_order.mode_label') }}</span>
        <div class="sg-pill-row">
          <button
            type="button"
            class="sg-pill-btn"
            :class="{ 'is-active': !isTimed }"
            :aria-pressed="!isTimed ? 'true' : 'false'"
            data-testid="bible-mode-untimed"
            @click="isTimed = false"
          >
            {{ $t('solo.bible_order.mode_untimed_title') }}
          </button>
          <button
            type="button"
            class="sg-pill-btn"
            :class="{ 'is-active': isTimed }"
            :aria-pressed="isTimed ? 'true' : 'false'"
            data-testid="bible-mode-timed"
            @click="isTimed = true"
          >
            {{ $t('solo.bible_order.mode_timed_title') }}
          </button>
        </div>

        <div v-if="isTimed" class="sg-pill-row" data-testid="bible-timer-presets">
          <button
            v-for="sec in timerPresets"
            :key="sec"
            type="button"
            class="sg-pill-btn"
            :class="{ 'is-active': timerSeconds === sec }"
            :aria-pressed="timerSeconds === sec ? 'true' : 'false'"
            :data-testid="`bible-timer-${sec}`"
            @click="timerSeconds = sec"
          >
            {{ sec }}s
          </button>
        </div>
      </div>
    </template>

    <template #playing>
      <div class="bible-board-wrap">
        <div v-if="submitError" class="sg-error-banner" role="alert" data-testid="bible-submit-error">
          {{ submitError }}
        </div>
        <BibleOrderBoard
          :placed="placed"
          :current-book="currentBook"
          :locale="roundLocale"
          :placed-count="placedCount"
          :total-to-place="totalToPlace"
          :timed="isTimed"
          :time-remaining="timeRemaining"
          :timer-duration="timerSeconds"
          :status="feedbackStatus"
          :last-inserted-book-id="lastInsertedBookId"
          :wrong-slot-index="wrongSlotIndex"
          :correct-slot-index="correctSlotIndex"
          @select-slot="handlePlace"
          @quit="handleQuit"
        />
      </div>
    </template>

    <template #finished-stats>
      <section
        class="bible-result-card"
        :class="`is-${feedbackStatus}`"
        data-testid="bible-result-card"
      >
        <div class="bible-result-card__icon">
          <AppIcon :name="feedbackStatus === 'won' ? 'trophy' : 'book'" :size="28" />
        </div>
        <h2 class="sg-card__title" data-testid="bible-result-title">
          {{ resultTitle }}
        </h2>
        <div class="bible-result-badge" data-testid="bible-result-progress">
          {{ $t('solo.bible_order.placed_summary', { placed: placedCount, total: totalToPlace }) }}
        </div>

        <div
          v-if="feedbackStatus !== 'won' && currentBook"
          class="bible-neighbors-box"
          data-testid="bible-neighbors-box"
        >
          <span class="bible-neighbors-box__label">{{ $t('solo.bible_order.neighbors_label') }}</span>
          <div class="bible-neighbors-box__chain">
            <span v-if="canonicalNeighbors.prev" class="bible-neighbor-step">
              <span class="bible-neighbor-chip">
                {{ getBookName(canonicalNeighbors.prev, roundLocale) }}
              </span>
              <span aria-hidden="true">→</span>
            </span>
            <span class="bible-neighbor-step">
              <span class="bible-neighbor-chip is-target">
                {{ getBookName(currentBook, roundLocale) }}
                ({{ $t('solo.bible_order.canonical_position', { num: currentBook.canonicalNumber }) }})
              </span>
              <span v-if="canonicalNeighbors.next" aria-hidden="true">→</span>
            </span>
            <span v-if="canonicalNeighbors.next" class="bible-neighbor-chip">
              {{ getBookName(canonicalNeighbors.next, roundLocale) }}
            </span>
          </div>
        </div>
      </section>
    </template>

    <template #finished-extra>
      <div class="bible-board-wrap">
        <BibleOrderBoard
          :placed="placed"
          :current-book="currentBook"
          :locale="roundLocale"
          :placed-count="placedCount"
          :total-to-place="totalToPlace"
          :timed="false"
          :time-remaining="0"
          :timer-duration="timerSeconds"
          :status="feedbackStatus"
          :last-inserted-book-id="null"
          :wrong-slot-index="wrongSlotIndex"
          :correct-slot-index="correctSlotIndex"
          :reveal-numbers="true"
        />
      </div>
    </template>

    <template #finished-actions>
      <button
        type="button"
        class="sg-primary-btn"
        data-testid="bible-play-again-btn"
        @click="handleStart"
      >
        <AppIcon name="play" :size="17" />
        <span>{{ $t('solo.bible_order.play_again') }}</span>
      </button>
      <button
        type="button"
        class="sg-secondary-btn"
        data-testid="bible-change-settings-btn"
        @click="handleQuit"
      >
        <AppIcon name="sliders" :size="17" />
        <span>{{ $t('solo.bible_order.change_settings') }}</span>
      </button>
    </template>
  </SoloBibleGameShell>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from '../components/AppIcon.vue'
import BibleOrderBoard from '../components/BibleOrderBoard.vue'
import SoloBibleGameShell from '../components/SoloBibleGameShell.vue'
import { useSoloBibleGame } from '../composables/useSoloBibleGame'

const TIMER_PRESETS = [10, 15, 20]
const DEFAULT_TIMER_SECONDS = 15

function getBookName(book, loc = 'en') {
  if (!book) return ''
  const key = ['en', 'ro', 'ru'].includes(loc) ? loc : 'en'
  return book.names?.[key] || book.names?.en || book.id || ''
}

const CORRECT_FEEDBACK_MS = 500

const { t, locale } = useI18n()

const scopeOptions = [
  { id: 'all', labelKey: 'solo.bible_order.scope_all' },
  { id: 'ot', labelKey: 'solo.bible_order.scope_ot' },
  { id: 'nt', labelKey: 'solo.bible_order.scope_nt' }
]
const timerPresets = TIMER_PRESETS

const selectedScope = ref('all')
const isTimed = ref(false)
const timerSeconds = ref(DEFAULT_TIMER_SECONDS)

const roundLocale = ref(locale.value)
const placed = ref([])
const currentBook = ref(null)
const stepIndex = ref(0)
const totalToPlace = ref(0)
const placedCount = ref(0)
const feedbackStatus = ref('playing')
const lastInsertedBookId = ref(null)
const wrongSlotIndex = ref(null)
const correctSlotIndex = ref(null)
const canonicalNeighbors = ref({ prev: null, next: null })

let feedbackTimeoutId = null

function clearFeedbackTimer() {
  if (feedbackTimeoutId !== null) {
    clearTimeout(feedbackTimeoutId)
    feedbackTimeoutId = null
  }
}

async function handleTimeout() {
  if (phase.value !== 'playing' || !currentBook.value || feedbackStatus.value !== 'playing' || submitting.value) return
  const res = await submitAnswer({
    stepIndex: stepIndex.value,
    slotIndex: -1,
    timedOut: true
  })
  if (!res) return
  feedbackStatus.value = res.status || 'timeout'
  wrongSlotIndex.value = res.wrongSlotIndex ?? null
  correctSlotIndex.value = res.correctSlotIndex ?? null
  canonicalNeighbors.value = res.canonicalNeighbors || { prev: null, next: null }
  phase.value = 'finished'
}

const {
  phase,
  activeLocale,
  meta,
  submitting,
  submitError,
  timeRemaining,
  shellBindings,
  loadMeta,
  startSession,
  submitAnswer,
  startCountdown,
  stopCountdown,
  quitToSetup
} = useSoloBibleGame('bible-books-order', {
  defaultTimerSeconds: DEFAULT_TIMER_SECONDS,
  onTimeout: handleTimeout
})

const showSynodalNote = computed(() => (
  activeLocale.value === 'ru' && selectedScope.value !== 'ot'
))

const anchorPreviewText = computed(() => {
  const pair = meta.value?.scopeAnchors?.[selectedScope.value]
  if (!Array.isArray(pair) || pair.length < 2) return ''
  return `${getBookName(pair[0], activeLocale.value)} … ${getBookName(pair[1], activeLocale.value)}`
})

const resultTitle = computed(() => {
  if (feedbackStatus.value === 'won') return t('solo.bible_order.victory_title')
  if (feedbackStatus.value === 'timeout') return t('solo.bible_order.feedback_timeout')
  return t('solo.bible_order.round_over_title')
})

async function handleStart() {
  clearFeedbackTimer()
  const res = await startSession({
    scope: selectedScope.value,
    timed: isTimed.value,
    timerSeconds: timerSeconds.value
  })
  if (!res) return
  roundLocale.value = activeLocale.value
  placed.value = res.placed || []
  currentBook.value = res.currentBook || null
  stepIndex.value = res.stepIndex ?? 0
  totalToPlace.value = res.totalToPlace ?? 0
  placedCount.value = res.placedCount ?? 0
  feedbackStatus.value = 'playing'
  lastInsertedBookId.value = null
  wrongSlotIndex.value = null
  correctSlotIndex.value = null
  canonicalNeighbors.value = { prev: null, next: null }
  if (isTimed.value) {
    startCountdown(timerSeconds.value)
  }
}

async function handlePlace(slotIndex) {
  if (phase.value !== 'playing' || feedbackStatus.value !== 'playing') return
  const res = await submitAnswer({
    stepIndex: stepIndex.value,
    slotIndex
  })
  if (!res) return

  placed.value = res.placed || placed.value
  placedCount.value = res.placedCount ?? placedCount.value

  if (res.status === 'correct' && !res.finished) {
    feedbackStatus.value = 'correct'
    lastInsertedBookId.value = res.insertedBookId || null
    clearFeedbackTimer()
    feedbackTimeoutId = setTimeout(() => {
      feedbackTimeoutId = null
      feedbackStatus.value = 'playing'
      lastInsertedBookId.value = null
      currentBook.value = res.nextBook || null
      stepIndex.value = (res.stepIndex ?? stepIndex.value) + 1
      if (isTimed.value) {
        startCountdown(timerSeconds.value)
      }
    }, CORRECT_FEEDBACK_MS)
    return
  }

  stopCountdown()
  feedbackStatus.value = res.status || 'wrong'
  wrongSlotIndex.value = res.wrongSlotIndex ?? null
  correctSlotIndex.value = res.correctSlotIndex ?? null
  canonicalNeighbors.value = res.canonicalNeighbors || { prev: null, next: null }
  phase.value = 'finished'
}

function handleQuit() {
  clearFeedbackTimer()
  quitToSetup()
}

onMounted(() => {
  loadMeta()
})

onBeforeUnmount(() => {
  clearFeedbackTimer()
})
</script>

<style scoped>
.bible-anchor-preview {
  margin: 0;
  font-size: 0.9rem;
  color: var(--solo-ink-muted);
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.bible-rule-hint {
  margin: 0;
  padding: 10px 12px;
  border-radius: 12px;
  background: var(--solo-surface-muted);
  border: 1px solid var(--solo-border);
  color: var(--solo-ink-muted);
  font-size: 0.86rem;
}

:global(.sg-screen.bible-order-screen:has(.bible-board.is-playing)) {
  height: 100dvh;
  max-height: 100dvh;
  overflow: hidden;
  padding-bottom: max(16px, env(safe-area-inset-bottom));
}

:global(.sg-screen.bible-order-screen:has(.bible-board.is-playing) > .sg-topbar) {
  flex-shrink: 0;
}

@media (max-width: 640px) {
  :global(.sg-screen.bible-order-screen:has(.bible-board.is-playing)) {
    padding: 12px 12px max(12px, env(safe-area-inset-bottom));
    gap: 10px;
  }
}

@media (max-height: 520px) {
  :global(.sg-screen.bible-order-screen:has(.bible-board.is-playing)) {
    height: auto;
    max-height: none;
    overflow: visible;
  }
}

.bible-board-wrap {
  width: min(100%, 740px);
  margin: 0 auto;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.bible-result-card {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.bible-result-card__icon {
  width: 58px;
  height: 58px;
  border-radius: 16px;
  display: grid;
  place-items: center;
  color: var(--solo-accent-strong);
  background: var(--solo-accent-soft);
  border: 1px solid var(--solo-accent-line);
}

.bible-result-card.is-won .bible-result-card__icon {
  color: var(--app-mint-ink);
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 35%, transparent);
}

.bible-result-badge {
  padding: 6px 14px;
  border-radius: 999px;
  background: var(--solo-surface-muted);
  border: 1px solid var(--solo-border);
  color: var(--solo-ink-muted);
  font-weight: 700;
  font-size: 0.9rem;
}

.bible-neighbors-box {
  width: 100%;
  padding: 14px 16px;
  border-radius: 14px;
  background: var(--solo-surface-muted);
  border: 1px solid var(--solo-border);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.bible-neighbors-box__label {
  font-size: 0.8rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--solo-ink-soft);
}

.bible-neighbors-box__chain {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.bible-neighbor-step {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.bible-neighbor-chip {
  padding: 5px 10px;
  border-radius: 8px;
  background: var(--solo-surface);
  border: 1px solid var(--solo-border);
  font-weight: 700;
  font-size: 0.88rem;
}

.bible-neighbor-chip.is-target {
  background: var(--solo-accent-soft);
  border-color: var(--solo-accent-line);
  color: var(--solo-accent-strong);
}
</style>
