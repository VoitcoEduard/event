<template>
  <SoloBibleGameShell
    v-bind="shellBindings"
    accent="sage"
    root-class="odd-screen"
    test-id-prefix="odd"
    :title="$t('solo.odd_one_out.title')"
    :subtitle="$t('solo.odd_one_out.subtitle')"
    :meta-count-text="metaCountText"
    :judge-mode="aiJudgeEnabled ? 'ai' : 'fallback'"
    :judge-label="aiJudgeEnabled ? $t('solo.odd_one_out.ai_judge_active') : $t('solo.odd_one_out.ai_judge_fallback')"
    :start-disabled="metaLoading || totalPoolCount === 0"
    :start-label="$t('solo.odd_one_out.start_round')"
    :progress-text="progressText"
    :progress-percent="progressPercent"
    :show-timer="isTimed && !roundFeedback"
    :timer-percent="timerPercent"
    :timer-label="`${Math.ceil(timeRemaining)}s`"
    :score="totalScore"
    :streak="streak"
    :finished-title="$t('solo.odd_one_out.finished_title')"
    :finished-subtitle="accuracySummaryText"
    @start="handleStart"
    @play-again="handleStart"
  >
    <template #icon>
      <AppIcon name="search" :size="26" aria-hidden="true" />
    </template>

    <template #setup>
      <div class="sg-setting-group">
        <span class="sg-setting-label">{{ $t('solo.odd_one_out.mode_label') }}</span>
        <div class="sg-mode-grid">
          <button
            v-for="mode in modeOptions"
            :key="mode.id"
            type="button"
            class="sg-mode-card"
            :class="{ 'is-active': selectedMode === mode.id }"
            :aria-pressed="selectedMode === mode.id ? 'true' : 'false'"
            :data-testid="`odd-mode-${mode.id}`"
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

      <div class="sg-setting-group">
        <span class="sg-setting-label">{{ $t('solo.odd_one_out.pacing_label') }}</span>
        <div class="sg-pill-row">
          <button
            type="button"
            class="sg-pill-btn"
            :class="{ 'is-active': !isTimed }"
            :aria-pressed="!isTimed ? 'true' : 'false'"
            data-testid="odd-pacing-untimed"
            @click="isTimed = false"
          >
            {{ $t('solo.odd_one_out.pacing_untimed_title') }}
          </button>
          <button
            type="button"
            class="sg-pill-btn"
            :class="{ 'is-active': isTimed }"
            :aria-pressed="isTimed ? 'true' : 'false'"
            data-testid="odd-pacing-timed"
            @click="isTimed = true"
          >
            {{ $t('solo.odd_one_out.pacing_timed_title') }}
          </button>
        </div>

        <div v-if="isTimed" class="sg-pill-row" data-testid="odd-timer-presets">
          <button
            v-for="sec in TIMER_PRESETS"
            :key="sec"
            type="button"
            class="sg-pill-btn"
            :class="{ 'is-active': timerSeconds === sec }"
            :aria-pressed="timerSeconds === sec ? 'true' : 'false'"
            :data-testid="`odd-timer-${sec}`"
            @click="timerSeconds = sec"
          >
            {{ sec }}s
          </button>
        </div>
      </div>
    </template>

    <template #hud-badges>
      <span
        v-if="currentRound?.difficulty"
        class="sg-badge sg-diff-badge"
        :class="`is-${currentRound.difficulty}`"
        data-testid="odd-difficulty-badge"
      >
        {{ $t(`solo.odd_one_out.difficulties.${currentRound.difficulty}`) }}
      </span>
      <span
        v-if="currentRound?.category"
        class="sg-badge"
        data-testid="odd-category-badge"
      >
        {{ $te(`solo.odd_one_out.categories.${currentRound.category}`) ? $t(`solo.odd_one_out.categories.${currentRound.category}`) : currentRound.category }}
      </span>
    </template>

    <template #playing>
      <div v-if="currentRound" class="odd-stage" data-testid="odd-playing">
        <span class="sr-only" data-testid="odd-round-progress">{{ progressText }}</span>

        <div class="odd-prompt-row">
          <h2 class="odd-prompt-title">{{ $t('solo.odd_one_out.prompt_classic') }}</h2>
          <button
            v-if="!roundFeedback && !activeHint && currentRound.hasHint"
            type="button"
            class="sg-hint-btn"
            :disabled="hintLoading"
            data-testid="odd-hint-btn"
            @click="handleRequestHint"
          >
            {{ hintLoading ? $t('common.loading') : $t('solo.odd_one_out.hint_btn') }}
          </button>
        </div>

        <div v-if="activeHint" class="sg-hint-banner" data-testid="odd-hint-banner">
          <strong>{{ $t('solo.odd_one_out.hint_banner_label') }}</strong>
          <span>{{ activeHint }}</span>
        </div>

        <div v-if="hintError" class="sg-error-banner" role="alert">
          {{ hintError }}
        </div>

        <!-- Round feedback -->
        <div
          v-if="roundFeedback"
          class="sg-feedback"
          :class="`is-${roundFeedback.verdict}`"
          data-testid="odd-feedback"
        >
          <div class="odd-feedback__head">
            <div class="odd-feedback__title-group">
              <strong class="odd-feedback__verdict" data-testid="odd-verdict-label">
                {{ verdictLabel(roundFeedback.verdict) }}
              </strong>
              <span
                v-if="roundFeedback.isNovelPattern"
                class="sg-badge"
                data-testid="odd-novel-badge"
              >
                {{ $t('solo.odd_one_out.novel_pattern_badge') }}
              </span>
            </div>
            <span class="odd-points-chip" data-testid="odd-points-awarded">
              +{{ roundFeedback.pointsAwarded || 0 }}
            </span>
          </div>

          <p v-if="primaryCommonTrait" class="odd-feedback__trait">
            {{ primaryCommonTrait }}
          </p>
          <p v-if="primaryExplanation" class="odd-feedback__text" data-testid="odd-feedback-text">
            {{ primaryExplanation }}
          </p>

          <div v-if="primaryRefs.length > 0" class="odd-refs-row" data-testid="odd-refs-row">
            <span class="odd-refs-row__label">{{ $t('solo.odd_one_out.refs_label') }}</span>
            <span v-for="refItem in primaryRefs" :key="refItem" class="sg-ref-chip">
              {{ refItem }}
            </span>
          </div>

          <div
            v-if="otherValidSolutions.length > 0"
            class="odd-other-solutions"
            data-testid="odd-other-solutions"
          >
            <span class="odd-other-solutions__title">
              {{ $t('solo.odd_one_out.other_solutions_title') }}
            </span>
            <div
              v-for="(sol, sIdx) in otherValidSolutions"
              :key="sIdx"
              class="odd-solution-item"
            >
              <strong>{{ sol.commonTrait }}</strong>
              <span>{{ sol.explanation }}</span>
            </div>
          </div>

          <div>
            <button
              type="button"
              class="sg-primary-btn"
              data-testid="odd-next-btn"
              @click="advanceRound"
            >
              {{ roundFeedback.finished ? $t('solo.odd_one_out.view_results') : $t('solo.odd_one_out.next_round') }}
            </button>
          </div>
        </div>

        <div class="odd-items-grid">
          <button
            v-for="(item, idx) in currentRound.items"
            :key="idx"
            type="button"
            class="odd-item-card"
            :class="itemCardClass(idx)"
            :disabled="Boolean(roundFeedback) || submitting"
            :data-testid="`odd-item-${idx}`"
            @click="handleItemClick(idx)"
          >
            <span class="odd-item-card__index">{{ idx + 1 }}</span>
            <span class="odd-item-card__label">{{ item.label || item }}</span>
          </button>
        </div>

        <!-- Expert mode reason input or fallback reason picker -->
        <div
          v-if="isExpertRound && !roundFeedback"
          class="odd-expert-panel"
          data-testid="odd-expert-panel"
        >
          <div v-if="useFreeTextInput" class="odd-reason-box">
            <label for="odd-reason-textarea" class="sg-setting-label">
              {{ $t('solo.odd_one_out.reason_label') }}
            </label>
            <textarea
              id="odd-reason-textarea"
              v-model="reasonText"
              rows="2"
              :maxlength="MAX_REASON_LENGTH"
              class="odd-reason-textarea"
              :placeholder="$t('solo.odd_one_out.reason_placeholder')"
              data-testid="odd-reason-input"
            />
            <button
              v-if="hasFallbackReasons"
              type="button"
              class="odd-link-btn"
              data-testid="odd-toggle-reason-mode"
              @click="useFallbackPicker = true"
            >
              {{ $t('solo.odd_one_out.switch_to_choices') }}
            </button>
          </div>

          <div v-else class="odd-fallback-box" data-testid="odd-fallback-box">
            <div class="odd-fallback-header">
              <span class="sg-setting-label">{{ $t('solo.odd_one_out.fallback_reasons_label') }}</span>
              <button
                v-if="sessionAiJudgeEnabled"
                type="button"
                class="odd-link-btn"
                data-testid="odd-toggle-reason-mode"
                @click="useFallbackPicker = false"
              >
                {{ $t('solo.odd_one_out.switch_to_freetext') }}
              </button>
            </div>
            <div class="odd-fallback-options">
              <button
                v-for="(opt, optIdx) in currentRound.fallbackReasons"
                :key="opt.index ?? optIdx"
                type="button"
                class="odd-fallback-option"
                :class="{ 'is-active': selectedReasonIndex === (opt.index ?? optIdx) }"
                :data-testid="`odd-reason-option-${optIdx}`"
                @click="selectedReasonIndex = opt.index ?? optIdx"
              >
                {{ opt.text ?? opt }}
              </button>
            </div>
          </div>

          <button
            type="button"
            class="sg-primary-btn"
            :disabled="!canSubmitExpert || submitting"
            data-testid="odd-submit-btn"
            @click="submitExpertAnswer"
          >
            {{ submitting ? $t('common.loading') : $t('solo.odd_one_out.submit_answer') }}
          </button>
        </div>
      </div>
    </template>

    <template #finished-stats>
      <div class="odd-finished-proxy" data-testid="odd-finished">
        <div class="sg-stats-grid">
          <div class="sg-stat-tile">
            <span class="sg-stat-tile__label">{{ $t('solo.odd_one_out.final_score_label') }}</span>
            <span class="sg-stat-tile__value" data-testid="odd-final-score">{{ totalScore }}</span>
          </div>
          <div class="sg-stat-tile">
            <span class="sg-stat-tile__label">{{ $t('solo.odd_one_out.max_streak_label') }}</span>
            <span class="sg-stat-tile__value">{{ summary?.maxStreak ?? streak }}</span>
          </div>
        </div>
        <p class="odd-accuracy-line" data-testid="odd-accuracy-breakdown">
          {{ accuracySummaryText }}
        </p>
      </div>
    </template>
  </SoloBibleGameShell>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from '../components/AppIcon.vue'
import SoloBibleGameShell from '../components/SoloBibleGameShell.vue'
import { useRoundProgress, useSoloBibleGame } from '../composables/useSoloBibleGame'

const MAX_REASON_LENGTH = 220
const DEFAULT_TIMER_SECONDS = 30
const TIMER_PRESETS = [15, 30, 45]

const modeOptions = [
  { id: 'ladder', titleKey: 'solo.odd_one_out.modes.ladder_title', descKey: 'solo.odd_one_out.modes.ladder_desc' },
  { id: 'easy', titleKey: 'solo.odd_one_out.modes.easy_title', descKey: 'solo.odd_one_out.modes.easy_desc' },
  { id: 'medium', titleKey: 'solo.odd_one_out.modes.medium_title', descKey: 'solo.odd_one_out.modes.medium_desc' },
  { id: 'hard', titleKey: 'solo.odd_one_out.modes.hard_title', descKey: 'solo.odd_one_out.modes.hard_desc' },
  { id: 'very_subtle', titleKey: 'solo.odd_one_out.modes.very_subtle_title', descKey: 'solo.odd_one_out.modes.very_subtle_desc' },
  { id: 'expert', titleKey: 'solo.odd_one_out.modes.expert_title', descKey: 'solo.odd_one_out.modes.expert_desc' }
]

const { t } = useI18n()

const selectedMode = ref('ladder')
const isTimed = ref(false)
const timerSeconds = ref(DEFAULT_TIMER_SECONDS)

const sessionAiJudgeEnabled = ref(false)
const currentRound = ref(null)
const totalScore = ref(0)
const streak = ref(0)
const summary = ref(null)

const selectedIndex = ref(null)
const reasonText = ref('')
const selectedReasonIndex = ref(null)
const useFallbackPicker = ref(false)

const activeHint = ref('')
const hintLoading = ref(false)
const hintError = ref('')
const roundFeedback = ref(null)

function handleTimeout() {
  if (!currentRound.value || roundFeedback.value || submitting.value) return
  const payload = {
    roundIndex: currentRound.value.roundIndex,
    selectedIndex: selectedIndex.value ?? -1,
    timedOut: true
  }
  if (isExpertRound.value) {
    if (useFreeTextInput.value && reasonText.value.trim()) {
      payload.reasonText = reasonText.value.trim()
    } else if (selectedReasonIndex.value !== null) {
      payload.selectedReasonIndex = selectedReasonIndex.value
    }
  }
  submitRoundAnswer(payload)
}

const {
  phase,
  meta,
  metaLoading,
  submitting,
  submitError,
  timeRemaining,
  timerPercent,
  shellBindings,
  loadMeta,
  startSession,
  requestHint,
  submitAnswer,
  startCountdown,
  stopCountdown,
  quitToSetup
} = useSoloBibleGame('odd-one-out', {
  defaultTimerSeconds: DEFAULT_TIMER_SECONDS,
  onTimeout: handleTimeout
})

const aiJudgeEnabled = computed(() => Boolean(meta.value?.aiJudgeEnabled))

const totalPoolCount = computed(() => {
  const counts = meta.value?.counts
  if (!counts || typeof counts !== 'object') return 0
  if (typeof counts.total === 'number') return counts.total
  return Object.values(counts).reduce((sum, val) => sum + (typeof val === 'number' ? val : 0), 0)
})

const metaCountText = computed(() => {
  if (!totalPoolCount.value) return ''
  return t('solo.odd_one_out.puzzles_count', { count: totalPoolCount.value })
})

const { progressText, progressPercent } = useRoundProgress(currentRound, roundFeedback, { nullablePercent: true })

const isExpertRound = computed(() => currentRound.value?.mode === 'open_reason')

const hasFallbackReasons = computed(() => (
  Array.isArray(currentRound.value?.fallbackReasons) && currentRound.value.fallbackReasons.length > 0
))

const useFreeTextInput = computed(() => (
  sessionAiJudgeEnabled.value && !useFallbackPicker.value
))

const canSubmitExpert = computed(() => {
  if (selectedIndex.value === null) return false
  if (useFreeTextInput.value) return reasonText.value.trim().length > 0
  return selectedReasonIndex.value !== null
})

const primaryCommonTrait = computed(() => roundFeedback.value?.matchedSolution?.commonTrait || '')
const primaryExplanation = computed(() => (
  roundFeedback.value?.matchedSolution?.explanation || roundFeedback.value?.feedback || ''
))

const primaryRefs = computed(() => {
  if (Array.isArray(roundFeedback.value?.matchedSolution?.refs) && roundFeedback.value.matchedSolution.refs.length > 0) {
    return roundFeedback.value.matchedSolution.refs
  }
  if (roundFeedback.value?.verdict !== 'incorrect' && Array.isArray(roundFeedback.value?.allSolutions?.[0]?.refs)) {
    return roundFeedback.value.allSolutions[0].refs
  }
  return []
})

const otherValidSolutions = computed(() => {
  const all = roundFeedback.value?.allSolutions
  if (!Array.isArray(all) || all.length === 0) return []
  const matched = roundFeedback.value?.matchedSolution
  const remaining = matched
    ? all.filter((sol) => !(
        sol.oddIndex === matched.oddIndex &&
        sol.commonTrait === matched.commonTrait &&
        sol.explanation === matched.explanation
      ))
    : all
  if (isExpertRound.value || roundFeedback.value?.verdict === 'incorrect') {
    return remaining
  }
  return []
})

const accuracySummaryText = computed(() => {
  if (!summary.value) return ''
  return t('solo.odd_one_out.accuracy_breakdown', {
    correct: summary.value.correctCount ?? 0,
    partial: summary.value.partialCount ?? 0,
    incorrect: summary.value.incorrectCount ?? 0
  })
})

function modeCount(modeId) {
  const counts = meta.value?.counts
  if (!counts || typeof counts !== 'object') return 0
  if (modeId === 'ladder') return totalPoolCount.value
  return typeof counts[modeId] === 'number' ? counts[modeId] : 0
}

function resetRoundInputs() {
  selectedIndex.value = null
  reasonText.value = ''
  selectedReasonIndex.value = null
  useFallbackPicker.value = false
  activeHint.value = ''
  hintError.value = ''
  submitError.value = ''
  roundFeedback.value = null
}

async function handleStart() {
  const data = await startSession({ mode: selectedMode.value })
  if (!data) return
  sessionAiJudgeEnabled.value = Boolean(data.aiJudgeEnabled)
  currentRound.value = data.round
  totalScore.value = 0
  streak.value = 0
  summary.value = null
  resetRoundInputs()
  if (isTimed.value) {
    startCountdown(timerSeconds.value)
  }
}

async function handleRequestHint() {
  if (!currentRound.value || hintLoading.value || activeHint.value || roundFeedback.value) return
  hintLoading.value = true
  hintError.value = ''
  try {
    const res = await requestHint({ roundIndex: currentRound.value.roundIndex })
    activeHint.value = res?.hint || ''
  } catch (err) {
    hintError.value = err?.message || t('solo.odd_one_out.hint_failed')
  } finally {
    hintLoading.value = false
  }
}

function handleItemClick(idx) {
  if (roundFeedback.value || submitting.value) return
  selectedIndex.value = idx
  submitError.value = ''
  if (!isExpertRound.value) {
    submitRoundAnswer({ roundIndex: currentRound.value.roundIndex, selectedIndex: idx })
  }
}

function submitExpertAnswer() {
  if (!canSubmitExpert.value || submitting.value || roundFeedback.value) {
    if (selectedIndex.value !== null && !canSubmitExpert.value) {
      submitError.value = t('solo.odd_one_out.reason_required')
    }
    return
  }
  const payload = {
    roundIndex: currentRound.value.roundIndex,
    selectedIndex: selectedIndex.value
  }
  if (useFreeTextInput.value) {
    payload.reasonText = reasonText.value.trim()
  } else {
    payload.selectedReasonIndex = selectedReasonIndex.value
  }
  submitRoundAnswer(payload)
}

async function submitRoundAnswer(payload) {
  if (submitting.value || roundFeedback.value) return
  const res = await submitAnswer(payload)
  if (!res) return
  roundFeedback.value = res
  totalScore.value = typeof res.totalScore === 'number' ? res.totalScore : totalScore.value
  streak.value = typeof res.streak === 'number' ? res.streak : 0
  if (res.summary) {
    summary.value = res.summary
  }
}

function advanceRound() {
  if (!roundFeedback.value) return
  if (roundFeedback.value.finished || !roundFeedback.value.nextRound) {
    stopCountdown()
    phase.value = 'finished'
    return
  }
  currentRound.value = roundFeedback.value.nextRound
  resetRoundInputs()
  if (isTimed.value) {
    startCountdown(timerSeconds.value)
  }
}

function itemCardClass(idx) {
  if (!roundFeedback.value) {
    return { 'is-selected': selectedIndex.value === idx }
  }
  const fb = roundFeedback.value
  if (fb.chosenIndex === idx) {
    if (fb.verdict === 'correct') return 'is-correct'
    if (fb.verdict === 'partial') return 'is-partial'
    return 'is-wrong'
  }
  const isReveal = Array.isArray(fb.allSolutions) && fb.allSolutions.some((s) => s.oddIndex === idx)
  return isReveal && fb.verdict === 'incorrect' ? 'is-reveal' : ''
}

function verdictLabel(verdict) {
  if (verdict === 'correct') return t('solo.odd_one_out.verdict_correct')
  if (verdict === 'partial') return t('solo.odd_one_out.verdict_partial')
  return t('solo.odd_one_out.verdict_incorrect')
}

onMounted(() => {
  loadMeta()
})
</script>

<style scoped>
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
}

.odd-translation-badge {
  color: var(--app-ink);
  font-weight: 600;
}

.odd-stage {
  container: odd-stage / inline-size;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.odd-prompt-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.odd-prompt-title {
  margin: 0;
  font-family: var(--solo-display-font);
  font-size: clamp(1.2rem, 4vw, 1.45rem);
  color: var(--solo-ink);
  text-wrap: balance;
}

.odd-items-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 12px;
}

@container odd-stage (inline-size < 540px) {
  .odd-prompt-row {
    align-items: stretch;
    gap: 10px;
  }

  .odd-prompt-row .sg-hint-btn,
  .sg-feedback .sg-primary-btn {
    width: 100%;
  }

  .odd-items-grid {
    grid-template-columns: 1fr;
    gap: 12px;
  }

  .odd-item-card {
    min-height: 76px;
    padding: 16px 18px;
    font-size: 1.04rem;
  }
}

.odd-item-card {
  min-height: 76px;
  padding: 14px 16px;
  border-radius: var(--app-radius-md);
  border: 1px solid var(--app-border-strong);
  background: var(--solo-surface);
  color: var(--solo-ink-body);
  box-shadow: var(--app-shadow-soft);
  display: flex;
  align-items: center;
  gap: 12px;
  text-align: left;
  font-weight: 700;
  font-size: 1rem;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease, transform 0.12s ease;
}

.odd-item-card:hover:not(:disabled) {
  color: var(--solo-ink);
  border-color: var(--solo-accent-line);
  background: var(--solo-accent-soft);
}

.odd-item-card.is-selected {
  border-color: var(--solo-accent);
  background: var(--solo-accent-soft);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--solo-accent) 24%, transparent);
}

.odd-item-card.is-correct,
.odd-item-card.is-reveal {
  color: var(--app-mint-ink);
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 38%, transparent);
}

.odd-item-card.is-partial {
  color: var(--app-amber-ink);
  background: var(--app-amber-bg);
  border-color: color-mix(in srgb, var(--app-amber-ink) 38%, transparent);
}

.odd-item-card.is-wrong {
  color: var(--app-rose-ink);
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 38%, transparent);
}

.odd-item-card__index {
  width: 28px;
  height: 28px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  flex-shrink: 0;
  font-size: 0.85rem;
  font-weight: 800;
  color: var(--solo-ink-muted);
  background: var(--solo-surface-warm);
  border: 1px solid var(--solo-border);
}

.odd-expert-panel,
.odd-reason-box,
.odd-fallback-box {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.odd-fallback-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.odd-reason-textarea {
  width: 100%;
  padding: 12px 14px;
  border-radius: var(--app-radius-sm);
  border: 1px solid var(--solo-border-strong);
  background: var(--solo-surface);
  color: var(--solo-ink);
  font: inherit;
  resize: vertical;
}

.odd-reason-textarea::placeholder {
  color: var(--app-muted);
  opacity: 1;
}

.odd-reason-textarea:focus {
  outline: 3px solid color-mix(in srgb, var(--solo-accent) 28%, transparent);
  border-color: var(--solo-accent);
}

.odd-link-btn {
  align-self: flex-start;
  border: none;
  background: transparent;
  padding: 0;
  color: var(--solo-accent-strong);
  font-weight: 700;
  font-size: 0.86rem;
  cursor: pointer;
  text-decoration: underline;
}

.odd-fallback-options {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.odd-fallback-option {
  padding: 12px 14px;
  border-radius: var(--app-radius-sm);
  border: 1px solid var(--app-border-strong);
  background: var(--solo-surface);
  color: var(--solo-ink-body);
  text-align: left;
  font-weight: 600;
  cursor: pointer;
}

.odd-fallback-option.is-active {
  border-color: var(--solo-accent);
  background: var(--solo-accent-soft);
  color: var(--solo-accent-strong);
}

.odd-feedback__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.odd-feedback__title-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.odd-points-chip {
  font-weight: 800;
  color: var(--app-mint-ink);
}

.odd-feedback__trait {
  margin: 0;
  font-weight: 700;
}

.odd-feedback__text {
  margin: 0;
  line-height: 1.5;
}

.odd-refs-row,
.odd-other-solutions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.odd-refs-row__label,
.odd-other-solutions__title {
  font-size: 0.8rem;
  font-weight: 700;
  color: var(--solo-ink-soft);
}

.odd-other-solutions {
  flex-direction: column;
  align-items: stretch;
}

.odd-solution-item {
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--solo-surface);
  border: 1px solid var(--solo-border);
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 0.88rem;
}

.odd-finished-proxy {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.odd-accuracy-line {
  margin: 0;
  color: var(--solo-ink-muted);
  font-size: 0.94rem;
}
</style>
