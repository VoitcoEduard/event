<template>
  <SoloBibleGameShell
    v-bind="shellBindings"
    accent="ink"
    root-class="cv-screen"
    test-id-prefix="cv"
    :title="$t('solo.continue_verse.title')"
    :subtitle="$t('solo.continue_verse.subtitle')"
    :meta-count-text="metaCountText"
    :judge-mode="meta?.aiJudgeEnabled ? 'ai' : 'local'"
    :judge-label="meta?.aiJudgeEnabled ? $t('solo.continue_verse.ai_judge_active') : $t('solo.continue_verse.ai_judge_local')"
    :start-disabled="metaLoading || totalPoolCount === 0"
    :start-label="$t('solo.continue_verse.start_btn')"
    :progress-text="progressText"
    :progress-percent="progressPercent"
    :score="totalScore"
    :streak="streak"
    :finished-title="$t('solo.continue_verse.finished_title')"
    :finished-subtitle="$t('solo.continue_verse.finished_subtitle', { translation: sessionTranslation || activeTranslation })"
    @start="handleStart"
    @play-again="handleStart"
  >
    <template #icon>
      <AppIcon name="edit" :size="26" aria-hidden="true" />
    </template>

    <template #setup>
      <div class="sg-setting-group" data-testid="cv-setup">
        <span class="sg-setting-label">{{ $t('solo.continue_verse.mode_label') }}</span>
        <div class="sg-mode-grid">
          <button
            v-for="mode in modeOptions"
            :key="mode.id"
            type="button"
            class="sg-mode-card"
            :class="{ 'is-active': selectedMode === mode.id }"
            :aria-pressed="selectedMode === mode.id ? 'true' : 'false'"
            :data-testid="`cv-mode-${mode.id}`"
            @click="selectedMode = mode.id"
          >
            <div class="sg-mode-card__top">
              <span>{{ $t(mode.titleKey) }}</span>
              <span class="sg-mode-card__count">{{ modeCount(mode.id) }}</span>
            </div>
            <span class="sg-mode-card__desc">{{ $t(mode.descKey) }}</span>
          </button>
        </div>
      </div>
    </template>

    <template #hud-badges>
      <span
        v-if="currentRound?.difficulty"
        class="sg-badge sg-diff-badge"
        :class="`is-${currentRound.difficulty}`"
      >
        {{ formatDifficulty(currentRound.difficulty) }}
      </span>
      <span v-if="currentRound?.category" class="sg-badge">
        {{ formatCategory(currentRound.category) }}
      </span>
    </template>

    <template #playing>
      <div v-if="currentRound" class="cv-stage">
        <div class="cv-verse-meta-row">
          <span v-if="visibleRef" class="sg-ref-chip" data-testid="cv-ref-badge">
            {{ visibleRef }}
          </span>
          <span v-if="currentRound.wordCount" class="cv-word-cue" data-testid="cv-word-count">
            {{ $t('solo.continue_verse.word_count_cue', { count: currentRound.wordCount }) }}
          </span>
          <button
            v-if="!roundFeedback && !hintData && (!visibleRef || isTypeRound)"
            type="button"
            class="sg-hint-btn"
            :disabled="hintLoading"
            data-testid="cv-hint-btn"
            @click="handleRequestHint"
          >
            {{ hintLoading ? $t('common.loading') : $t('solo.continue_verse.hint_btn') }}
          </button>
        </div>

        <div v-if="hintData" class="sg-hint-banner" data-testid="cv-hint-banner">
          <span v-if="hintData.hint">{{ hintData.hint }}</span>
          <span
            v-if="hintData.maskedText || hintData.masked"
            class="cv-hint-masked"
            data-testid="cv-hint-masked"
          >
            {{ hintData.maskedText || hintData.masked }}
          </span>
        </div>

        <div v-if="hintError" class="sg-error-banner" role="alert">
          {{ hintError }}
        </div>

        <blockquote class="cv-scripture-block">
          <span>{{ currentRound.prompt }}</span>
          <span
            class="cv-blank-slot"
            :class="blankSlotClass"
            data-testid="cv-blank-slot"
          >
            {{ roundFeedback?.missing || '…' }}
          </span>
          <span v-if="currentRound.suffix">{{ ' ' }}{{ currentRound.suffix }}</span>
        </blockquote>

        <!-- Choice mode -->
        <div v-if="!isTypeRound && !roundFeedback" class="cv-options-list">
          <button
            v-for="(opt, idx) in currentRound.options"
            :key="opt.index ?? idx"
            type="button"
            class="cv-option-btn"
            :class="optionButtonClass(opt.index)"
            :disabled="submitting"
            :data-testid="`cv-option-${opt.index ?? idx}`"
            @click="submitChoice(opt.index)"
          >
            <kbd class="cv-kbd">{{ idx + 1 }}</kbd>
            <span>{{ opt.text }}</span>
          </button>
        </div>

        <!-- Typed mode -->
        <form
          v-else-if="isTypeRound && !roundFeedback"
          class="cv-type-form"
          data-testid="cv-type-form"
          @submit.prevent="submitTyped"
        >
          <textarea
            v-model="typedText"
            rows="3"
            :maxlength="MAX_TYPED_LENGTH"
            class="cv-textarea"
            :placeholder="$t('solo.continue_verse.typed_placeholder')"
            data-testid="cv-typed-input"
          />
          <div class="cv-type-footer">
            <span class="cv-char-counter" data-testid="cv-char-counter">
              {{ typedText.length }} / {{ MAX_TYPED_LENGTH }}
            </span>
            <button
              type="submit"
              class="sg-primary-btn"
              :disabled="!typedText.trim() || submitting"
              data-testid="cv-submit-typed-btn"
            >
              {{ submitting ? $t('common.loading') : $t('solo.continue_verse.submit_btn') }}
            </button>
          </div>
        </form>

        <!-- Round feedback -->
        <div
          v-if="roundFeedback"
          class="sg-feedback"
          :class="`is-${roundFeedback.verdict}`"
          data-testid="cv-feedback"
        >
          <div class="cv-feedback__head">
            <strong class="cv-feedback__verdict" data-testid="cv-verdict-label">
              {{ verdictLabel(roundFeedback.verdict) }}
            </strong>
            <div class="cv-feedback__points-row">
              <span class="cv-points-chip">+{{ roundFeedback.pointsAwarded || 0 }}</span>
              <span
                v-if="roundFeedback.streakBonus > 0"
                class="sg-badge"
                data-testid="cv-streak-bonus"
              >
                +{{ roundFeedback.streakBonus }}
              </span>
            </div>
          </div>

          <div
            v-if="Array.isArray(roundFeedback.wordDiff) && roundFeedback.wordDiff.length > 0"
            class="cv-word-diff"
            data-testid="cv-word-diff"
          >
            <span
              v-for="(chip, cIdx) in roundFeedback.wordDiff"
              :key="cIdx"
              class="cv-diff-chip"
              :class="`is-${chip.status}`"
            >
              {{ chip.word }}
            </span>
          </div>

          <p v-if="roundFeedback.feedback" class="cv-feedback__text">
            {{ roundFeedback.feedback }}
          </p>

          <p v-if="roundFeedback.context" class="cv-feedback__context" data-testid="cv-context">
            <strong>{{ $t('solo.continue_verse.context_label') }}:</strong> {{ roundFeedback.context }}
          </p>

          <div>
            <button
              type="button"
              class="sg-primary-btn"
              data-testid="cv-next-btn"
              @click="advanceRound"
            >
              {{ roundFeedback.finished ? $t('solo.continue_verse.view_results') : $t('solo.continue_verse.next_round') }}
            </button>
          </div>
        </div>
      </div>
    </template>

    <template #finished-stats>
      <div class="cv-finished-proxy" data-testid="cv-finished">
        <div class="sg-stats-grid">
          <div class="sg-stat-tile">
            <span class="sg-stat-tile__label">{{ $t('solo.continue_verse.final_score_label') }}</span>
            <span class="sg-stat-tile__value" data-testid="cv-final-score">{{ summaryStats.totalScore }}</span>
          </div>
          <div class="sg-stat-tile">
            <span class="sg-stat-tile__label">{{ $t('solo.continue_verse.accuracy_label') }}</span>
            <span class="sg-stat-tile__value" data-testid="cv-accuracy">{{ summaryStats.accuracyPercent }}%</span>
          </div>
          <div class="sg-stat-tile">
            <span class="sg-stat-tile__label">{{ $t('solo.continue_verse.max_streak_label') }}</span>
            <span class="sg-stat-tile__value" data-testid="cv-max-streak">{{ summaryStats.maxStreak }}</span>
          </div>
        </div>
      </div>
    </template>

    <template #finished-extra>
      <div v-if="reviewHistory.length > 0" class="sg-history-list" data-testid="cv-history">
        <article
          v-for="(item, idx) in reviewHistory"
          :key="`${idx}-${item.ref}`"
          class="sg-history-item cv-history-item"
          :class="`is-${item.verdict}`"
        >
          <div class="cv-history-item__top">
            <span class="sg-ref-chip">{{ item.ref }}</span>
            <strong>{{ verdictLabel(item.verdict) }}</strong>
          </div>
          <p class="cv-history-item__verse">
            {{ item.prompt }}
            <mark class="cv-history-item__missing">{{ item.missing }}</mark>
            <template v-if="item.suffix">{{ ' ' }}{{ item.suffix }}</template>
          </p>
          <p v-if="item.userAnswer" class="cv-history-item__answer">
            <strong>{{ $t('solo.continue_verse.your_answer_label') }}:</strong> {{ item.userAnswer }}
          </p>
        </article>
      </div>
    </template>
  </SoloBibleGameShell>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from '../components/AppIcon.vue'
import SoloBibleGameShell from '../components/SoloBibleGameShell.vue'
import { useRoundProgress, useSoloBibleGame } from '../composables/useSoloBibleGame'

const MAX_TYPED_LENGTH = 400

const modeOptions = [
  { id: 'ladder', titleKey: 'solo.continue_verse.modes.ladder_title', descKey: 'solo.continue_verse.modes.ladder_desc' },
  { id: 'easy', titleKey: 'solo.continue_verse.modes.easy_title', descKey: 'solo.continue_verse.modes.easy_desc' },
  { id: 'medium', titleKey: 'solo.continue_verse.modes.medium_title', descKey: 'solo.continue_verse.modes.medium_desc' },
  { id: 'hard', titleKey: 'solo.continue_verse.modes.hard_title', descKey: 'solo.continue_verse.modes.hard_desc' }
]

const { t, te } = useI18n()

const selectedMode = ref('ladder')
const currentRound = ref(null)
const totalScore = ref(0)
const streak = ref(0)
const maxStreak = ref(0)
const localHistory = ref([])
const finalSummary = ref(null)

const selectedIndex = ref(null)
const typedText = ref('')
const roundFeedback = ref(null)
const hintLoading = ref(false)
const hintError = ref('')
const hintData = ref(null)

const {
  phase,
  activeTranslation,
  meta,
  metaLoading,
  sessionTranslation,
  submitting,
  submitError,
  shellBindings,
  loadMeta,
  startSession,
  requestHint,
  submitAnswer,
  quitToSetup
} = useSoloBibleGame('continue-verse')

const totalPoolCount = computed(() => {
  if (typeof meta.value?.totalItems === 'number') return meta.value.totalItems
  const counts = meta.value?.counts
  if (!counts || typeof counts !== 'object') return 0
  if (typeof counts.total === 'number') return counts.total
  return Object.values(counts).reduce((sum, val) => sum + (typeof val === 'number' ? val : 0), 0)
})

const metaCountText = computed(() => {
  if (!totalPoolCount.value) return ''
  return t('solo.continue_verse.verses_count', { count: totalPoolCount.value })
})

const isTypeRound = computed(() => currentRound.value?.inputMode === 'type')

const visibleRef = computed(() => (
  roundFeedback.value?.ref || hintData.value?.ref || currentRound.value?.ref || ''
))

const { progressText, progressPercent } = useRoundProgress(currentRound, roundFeedback)

const blankSlotClass = computed(() => {
  if (!roundFeedback.value) return ''
  return `is-filled is-${roundFeedback.value.verdict}`
})

const reviewHistory = computed(() => {
  if (Array.isArray(finalSummary.value?.history) && finalSummary.value.history.length > 0) {
    return finalSummary.value.history
  }
  return localHistory.value
})

const summaryStats = computed(() => {
  const sum = finalSummary.value || {}
  const hist = reviewHistory.value
  const totalRounds = typeof sum.totalRounds === 'number'
    ? sum.totalRounds
    : (hist.length || currentRound.value?.totalRounds || 0)
  const correctCount = typeof sum.correctCount === 'number'
    ? sum.correctCount
    : hist.filter((item) => item.verdict === 'correct').length
  const partialCount = typeof sum.partialCount === 'number'
    ? sum.partialCount
    : hist.filter((item) => item.verdict === 'partial').length
  const incorrectCount = typeof sum.incorrectCount === 'number'
    ? sum.incorrectCount
    : hist.filter((item) => item.verdict === 'incorrect').length
  const accuracyPercent = typeof sum.accuracy === 'number'
    ? Math.round(sum.accuracy)
    : (totalRounds > 0 ? Math.round(((correctCount + 0.5 * partialCount) * 100) / totalRounds) : 0)

  return {
    totalScore: typeof sum.totalScore === 'number' ? sum.totalScore : totalScore.value,
    maxStreak: typeof sum.maxStreak === 'number' ? sum.maxStreak : maxStreak.value,
    correctCount,
    partialCount,
    incorrectCount,
    totalRounds,
    accuracyPercent
  }
})

function modeCount(modeId) {
  const counts = meta.value?.counts
  if (!counts || typeof counts !== 'object') return 0
  if (modeId === 'ladder') return totalPoolCount.value
  return typeof counts[modeId] === 'number' ? counts[modeId] : 0
}

function formatDifficulty(diff) {
  const key = `solo.continue_verse.difficulties.${diff}`
  return te(key) ? t(key) : diff
}

function formatCategory(cat) {
  const key = `solo.continue_verse.categories.${cat}`
  return te(key) ? t(key) : cat
}

function verdictLabel(verdict) {
  if (verdict === 'correct') return t('solo.continue_verse.verdict_correct')
  if (verdict === 'partial') return t('solo.continue_verse.verdict_partial')
  return t('solo.continue_verse.verdict_incorrect')
}

function resetRoundInputs() {
  selectedIndex.value = null
  typedText.value = ''
  submitError.value = ''
  roundFeedback.value = null
  hintData.value = null
  hintError.value = ''
}

async function handleStart() {
  const data = await startSession({ mode: selectedMode.value })
  if (!data) return
  currentRound.value = data.round
  totalScore.value = 0
  streak.value = 0
  maxStreak.value = 0
  localHistory.value = []
  finalSummary.value = null
  resetRoundInputs()
}

async function handleRequestHint() {
  if (hintLoading.value || submitting.value || !currentRound.value || hintData.value || roundFeedback.value) {
    return
  }
  hintLoading.value = true
  hintError.value = ''
  try {
    hintData.value = await requestHint({ roundIndex: currentRound.value.roundIndex })
  } catch (err) {
    hintError.value = err?.message || t('solo.continue_verse.hint_failed')
  } finally {
    hintLoading.value = false
  }
}

async function submitAnswerPayload(payload, userAnswerText) {
  if (roundFeedback.value || submitting.value || !currentRound.value) return
  const res = await submitAnswer(payload)
  if (!res) return
  roundFeedback.value = res
  totalScore.value = typeof res.totalScore === 'number' ? res.totalScore : totalScore.value
  streak.value = typeof res.streak === 'number' ? res.streak : 0
  maxStreak.value = typeof res.maxStreak === 'number'
    ? res.maxStreak
    : Math.max(maxStreak.value, streak.value)

  localHistory.value.push({
    prompt: res.prompt || currentRound.value.prompt,
    missing: res.missing || '',
    suffix: res.suffix ?? currentRound.value.suffix ?? '',
    ref: res.ref || visibleRef.value,
    difficulty: currentRound.value.difficulty,
    inputMode: res.inputMode || currentRound.value.inputMode,
    verdict: res.verdict || 'incorrect',
    userAnswer: userAnswerText,
    pointsAwarded: res.pointsAwarded ?? 0,
    context: res.context || ''
  })

  if (res.finalSummary) {
    finalSummary.value = res.finalSummary
  }
}

function submitChoice(optionIndex) {
  if (roundFeedback.value || submitting.value || !currentRound.value) return
  selectedIndex.value = optionIndex
  const chosen = (currentRound.value.options || []).find((opt) => opt.index === optionIndex)
  submitAnswerPayload(
    { roundIndex: currentRound.value.roundIndex, selectedIndex: optionIndex },
    chosen?.text || ''
  )
}

function submitTyped() {
  const trimmed = typedText.value.trim()
  if (!trimmed || roundFeedback.value || submitting.value || !currentRound.value) return
  submitAnswerPayload(
    { roundIndex: currentRound.value.roundIndex, typedText: trimmed },
    trimmed
  )
}

function advanceRound() {
  if (!roundFeedback.value) return
  if (roundFeedback.value.finished || !roundFeedback.value.nextRound) {
    phase.value = 'finished'
    return
  }
  currentRound.value = roundFeedback.value.nextRound
  resetRoundInputs()
}

function optionButtonClass(optionIndex) {
  if (!roundFeedback.value) {
    return { 'is-selected': selectedIndex.value === optionIndex }
  }
  const fb = roundFeedback.value
  const chosenIdx = fb.selectedIndex ?? selectedIndex.value
  if (fb.correctIndex === optionIndex) {
    return fb.verdict === 'correct' && chosenIdx === optionIndex ? 'is-correct' : 'is-reveal'
  }
  if (chosenIdx === optionIndex && fb.verdict !== 'correct') {
    return 'is-wrong'
  }
  return 'is-dimmed'
}

function handleKeyDown(event) {
  if (phase.value !== 'playing' || !currentRound.value) return
  if (event.metaKey || event.ctrlKey || event.altKey) return

  const tag = event.target?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return

  if (!roundFeedback.value) {
    if (submitting.value || isTypeRound.value) return
    const num = Number(event.key)
    const options = currentRound.value.options || []
    if (num >= 1 && num <= 4 && options[num - 1]) {
      event.preventDefault()
      submitChoice(options[num - 1].index)
    }
  } else if ((event.key === 'Enter' || event.key === ' ') && tag !== 'BUTTON' && tag !== 'A') {
    event.preventDefault()
    advanceRound()
  }
}

onMounted(() => {
  loadMeta()
  window.addEventListener('keydown', handleKeyDown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeyDown)
})
</script>

<style scoped>
:deep(.sg-mode-grid) {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

:deep(.sg-mode-card.is-active .sg-mode-card__count) {
  background: var(--solo-surface);
  color: var(--solo-accent-strong);
  border: 1px solid var(--solo-accent-line);
}

@media (max-width: 640px) {
  :deep(.sg-mode-grid) {
    grid-template-columns: minmax(0, 1fr);
  }
}

.cv-stage {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.cv-verse-meta-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}

.cv-word-cue {
  color: var(--solo-accent-strong);
  font-weight: 700;
  font-size: 0.88rem;
}

.cv-hint-masked {
  font-family: monospace;
  font-weight: 700;
  letter-spacing: 0.04em;
}

.cv-scripture-block {
  margin: 0;
  padding: 20px 18px;
  border-radius: 16px;
  background: var(--solo-surface-muted);
  border: 1px solid var(--solo-border);
  border-left: 4px solid var(--solo-accent);
  font-family: var(--solo-display-font);
  font-size: clamp(1.08rem, 2.4vw, 1.32rem);
  line-height: 1.7;
  color: var(--solo-ink);
}

.cv-blank-slot {
  display: inline-block;
  padding: 2px 10px;
  margin: 0 4px;
  border-radius: 8px;
  background: var(--app-amber-bg);
  border: 1px dashed color-mix(in srgb, var(--app-amber-ink) 55%, transparent);
  color: var(--app-amber-ink);
  font-weight: 700;
}

.cv-blank-slot.is-filled.is-correct {
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 45%, transparent);
  color: var(--app-mint-ink);
}

.cv-blank-slot.is-filled.is-partial {
  background: var(--app-amber-bg);
  border-color: color-mix(in srgb, var(--app-amber-ink) 45%, transparent);
  color: var(--app-amber-ink);
}

.cv-blank-slot.is-filled.is-incorrect {
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 45%, transparent);
  color: var(--app-rose-ink);
}

.cv-options-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.cv-option-btn {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  border-radius: 14px;
  border: 1px solid var(--solo-border);
  background: var(--solo-surface);
  color: var(--solo-ink-body);
  text-align: left;
  font-weight: 600;
  font-size: 0.98rem;
  cursor: pointer;
}

.cv-option-btn:hover:not(:disabled) {
  border-color: var(--solo-accent-line);
  background: var(--solo-accent-soft);
}

.cv-option-btn.is-correct,
.cv-option-btn.is-reveal {
  color: var(--app-mint-ink);
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 45%, transparent);
}

.cv-option-btn.is-wrong {
  color: var(--app-rose-ink);
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 45%, transparent);
}

.cv-kbd {
  padding: 2px 7px;
  border-radius: 6px;
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--solo-ink-muted);
  background: var(--solo-surface-warm);
  border: 1px solid var(--solo-border);
}

@media (max-width: 520px), (pointer: coarse) {
  .cv-kbd {
    display: none;
  }
}

.cv-type-form {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.cv-textarea {
  width: 100%;
  padding: 12px 14px;
  border-radius: 12px;
  border: 1px solid var(--solo-border-strong);
  background: var(--solo-surface);
  color: var(--solo-ink);
  font: inherit;
  resize: vertical;
}

.cv-type-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.cv-char-counter {
  font-size: 0.84rem;
  color: var(--solo-ink-soft);
}

.cv-feedback__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.cv-feedback__points-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.cv-points-chip {
  font-weight: 800;
  color: var(--app-mint-ink);
}

.cv-word-diff {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.cv-diff-chip {
  padding: 3px 8px;
  border-radius: 6px;
  font-size: 0.84rem;
  font-weight: 700;
  background: var(--solo-surface);
  border: 1px solid var(--solo-border);
}

.cv-diff-chip.is-matched {
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 45%, transparent);
  color: var(--app-mint-ink);
}

.cv-diff-chip.is-close {
  background: var(--app-amber-bg);
  border-color: color-mix(in srgb, var(--app-amber-ink) 45%, transparent);
  color: var(--app-amber-ink);
}

.cv-diff-chip.is-missed {
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 45%, transparent);
  color: var(--app-rose-ink);
}

.cv-feedback__text,
.cv-feedback__context {
  margin: 0;
  line-height: 1.5;
}

.cv-finished-proxy {
  width: 100%;
}

.cv-history-item__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.cv-history-item__verse {
  margin: 0;
  font-family: var(--solo-display-font);
  color: var(--solo-ink);
}

.cv-history-item__missing {
  background: var(--app-amber-bg);
  color: var(--app-amber-ink);
  padding: 1px 5px;
  border-radius: 4px;
}

.cv-history-item__answer {
  margin: 0;
  font-size: 0.88rem;
  color: var(--solo-ink-muted);
}
</style>
