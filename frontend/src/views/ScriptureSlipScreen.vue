<template>
  <SoloBibleGameShell
    v-bind="{ ...shellBindings, onQuit: handleQuit }"
    accent="plum"
    root-class="ss-screen"
    test-id-prefix="ss"
    :title="$t('solo.scripture_slip.title')"
    :subtitle="$t('solo.scripture_slip.subtitle')"
    :meta-count-text="metaCountText"
    :start-disabled="metaLoading || !meta?.totalPuzzles"
    :start-label="$t('solo.play.start')"
    :progress-text="progressText"
    :progress-percent="progressPercent"
    :score="score"
    :streak="streak"
    :finished-title="finishedTitle"
    :finished-subtitle="finishedSubtitle"
    :session-expired="sessionExpired"
    @start="handleStart"
    @play-again="handleStart"
  >
    <template #icon>
      <AppIcon name="book" :size="26" aria-hidden="true" />
    </template>

    <template #setup>
      <div class="sg-setting-group">
        <span class="sg-setting-label">{{ $t('solo.scripture_slip.mode_label') }}</span>
        <div class="sg-mode-grid">
          <button
            v-for="m in MODES"
            :key="m.id"
            type="button"
            class="sg-mode-card"
            :class="{ 'is-active': selectedMode === m.id }"
            :aria-pressed="selectedMode === m.id ? 'true' : 'false'"
            :data-testid="`ss-mode-${m.id}`"
            @click="selectedMode = m.id"
          >
            <div class="sg-mode-card__top">
              <span>{{ $t(m.labelKey) }}</span>
              <span v-if="m.badge" class="sg-mode-card__count">{{ m.badge }}</span>
            </div>
            <span class="sg-mode-card__desc">{{ $t(m.descKey) }}</span>
          </button>
        </div>
      </div>

      <div class="sg-setting-group">
        <span class="sg-setting-label">{{ $t('solo.scripture_slip.difficulty_label') }}</span>
        <div class="sg-pill-row">
          <button
            v-for="diff in DIFFICULTIES"
            :key="diff"
            type="button"
            class="sg-pill-btn"
            :class="{ 'is-active': selectedDifficulty === diff }"
            :aria-pressed="selectedDifficulty === diff ? 'true' : 'false'"
            :data-testid="`ss-diff-${diff}`"
            @click="selectedDifficulty = diff"
          >
            {{ $t(`solo.scripture_slip.diff_${diff}`) }}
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
        {{ $t(`solo.scripture_slip.diff_${currentRound.difficulty}`) }}
      </span>
      <span
        v-if="sessionMode === 'endless'"
        class="sg-badge ss-lives-badge"
        data-testid="ss-lives"
      >
        {{ $t('solo.scripture_slip.lives_label', { lives, max: maxLives }) }}
      </span>
      <span
        v-if="multiplier > 1"
        class="sg-badge"
        data-testid="ss-multiplier"
      >
        x{{ multiplier.toFixed(1) }}
      </span>
    </template>

    <template #playing>
      <div v-if="currentRound" class="ss-stage">
        <div class="ss-verse-header">
          <span class="sg-ref-chip" data-testid="ss-reference">{{ currentRound.reference }}</span>
          <span class="ss-translation-tag">{{ currentRound.translation }}</span>
        </div>

        <p class="ss-prompt-hint">{{ $t('solo.scripture_slip.tap_instruction') }}</p>

        <div class="ss-verse-box" data-testid="ss-verse-box">
          <div class="ss-verse-text">
            <template v-for="(part, idx) in currentRound.parts" :key="idx">
              <button
                v-if="part.type === 'word'"
                type="button"
                class="ss-word-token"
                :class="wordTokenClass(part)"
                :disabled="Boolean(roundFeedback) || submitting"
                :data-testid="`ss-word-${part.index}`"
                @click="handleWordTap(part.index)"
              >
                {{ part.text }}
              </button>
              <span v-else class="ss-text-sep">{{ part.value }}</span>
            </template>
          </div>
        </div>

        <div v-if="!roundFeedback" class="ss-actions-row">
          <button
            type="button"
            class="sg-primary-btn"
            :disabled="submitting"
            data-testid="ss-authentic-btn"
            @click="handleAuthentic"
          >
            <AppIcon name="check" :size="17" aria-hidden="true" />
            <span>{{ $t('solo.scripture_slip.authentic_btn') }}</span>
          </button>

          <button
            type="button"
            class="sg-secondary-btn"
            :disabled="submitting"
            data-testid="ss-giveup-btn"
            @click="handleGiveUp"
          >
            {{ $t('solo.scripture_slip.giveup_btn') }}
          </button>
        </div>

        <div
          v-if="roundFeedback"
          class="sg-feedback"
          :class="feedbackClass"
          aria-live="polite"
          data-testid="ss-feedback"
        >
          <div class="ss-feedback__top">
            <strong class="ss-feedback__verdict">{{ verdictLabel }}</strong>
            <span v-if="roundFeedback.pointsAwarded > 0" class="ss-feedback__pts">
              +{{ roundFeedback.pointsAwarded }}
            </span>
          </div>

          <div
            v-if="roundFeedback.flawedWord || roundFeedback.originalWord"
            class="ss-diff-row"
            data-testid="ss-word-diff"
          >
            <span v-if="roundFeedback.flawedWord" class="ss-diff-chip is-flaw">
              {{ $t('solo.scripture_slip.flawed_label') }}: {{ roundFeedback.flawedWord }}
            </span>
            <span v-if="roundFeedback.originalWord" class="ss-diff-chip is-orig">
              {{ $t('solo.scripture_slip.original_label') }}: {{ roundFeedback.originalWord }}
            </span>
          </div>

          <p class="ss-feedback__original" data-testid="ss-original-text">
            {{ roundFeedback.originalText }}
          </p>

          <div>
            <button
              type="button"
              class="sg-primary-btn"
              data-testid="ss-next-btn"
              @click="handleNext"
            >
              {{ roundFeedback.finished ? $t('solo.scripture_slip.summary_btn') : $t('solo.scripture_slip.next_btn') }}
            </button>
          </div>
        </div>
      </div>
    </template>

    <template #finished-stats>
      <div class="sg-stats-grid">
        <div class="sg-stat-tile">
          <span class="sg-stat-tile__label">{{ $t('solo.scripture_slip.stat_score') }}</span>
          <span class="sg-stat-tile__value" data-testid="ss-final-score">{{ score }}</span>
        </div>
        <div class="sg-stat-tile">
          <span class="sg-stat-tile__label">{{ $t('solo.scripture_slip.stat_accuracy') }}</span>
          <span class="sg-stat-tile__value">{{ accuracyText }}</span>
        </div>
        <div class="sg-stat-tile">
          <span class="sg-stat-tile__label">{{ $t('solo.scripture_slip.stat_flaws') }}</span>
          <span class="sg-stat-tile__value">{{ flawsFound }}</span>
        </div>
        <div class="sg-stat-tile">
          <span class="sg-stat-tile__label">{{ $t('solo.scripture_slip.stat_streak') }}</span>
          <span class="sg-stat-tile__value">{{ maxStreak }}</span>
        </div>
      </div>
    </template>
  </SoloBibleGameShell>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from '../components/AppIcon.vue'
import SoloBibleGameShell from '../components/SoloBibleGameShell.vue'
import { useSoloBibleGame } from '../composables/useSoloBibleGame'
import { useDialog } from '../composables/useDialog'

const { t } = useI18n()
const dialog = useDialog()

const MODES = [
  {
    id: 'endless',
    labelKey: 'solo.scripture_slip.mode_endless',
    descKey: 'solo.scripture_slip.mode_endless_desc',
    badge: '3 ♥'
  },
  {
    id: 'classic',
    labelKey: 'solo.scripture_slip.mode_classic',
    descKey: 'solo.scripture_slip.mode_classic_desc',
    badge: '10'
  }
]

const DIFFICULTIES = ['all', 'easy', 'medium', 'hard']

const selectedMode = ref('endless')
const selectedDifficulty = ref('all')

const sessionMode = ref('endless')
const totalRounds = ref(0)
const lives = ref(3)
const maxLives = ref(3)
const score = ref(0)
const streak = ref(0)
const maxStreak = ref(0)
const multiplier = ref(1)
const roundsPlayed = ref(0)
const correctCount = ref(0)
const flawsFound = ref(0)
const currentRound = ref(null)
const roundFeedback = ref(null)
const pendingNextRound = ref(null)
const tappedIndex = ref(null)

const {
  phase,
  meta,
  metaLoading,
  submitting,
  sessionExpired,
  shellBindings,
  loadMeta,
  startSession,
  submitAnswer,
  finishEarly,
  quitToSetup
} = useSoloBibleGame('scripture-slip')

const metaCountText = computed(() => {
  const count = meta.value?.totalPuzzles
  if (!count) return ''
  return t('solo.scripture_slip.puzzles_count', { count })
})

const progressText = computed(() => {
  if (!currentRound.value) return ''
  const idx = currentRound.value.roundIndex + 1
  if (totalRounds.value > 0) {
    return `${idx} / ${totalRounds.value}`
  }
  return t('solo.scripture_slip.round_label', { round: idx })
})

const progressPercent = computed(() => {
  if (!totalRounds.value || !currentRound.value) return null
  return ((currentRound.value.roundIndex + (roundFeedback.value ? 1 : 0)) / totalRounds.value) * 100
})

const feedbackClass = computed(() => {
  if (!roundFeedback.value) return ''
  return roundFeedback.value.correct ? 'is-correct' : 'is-incorrect'
})

const VERDICT_KEY_MAP = {
  authentic_confirmed: 'solo.scripture_slip.verdict_correct',
  flaw_found: 'solo.scripture_slip.verdict_correct',
  wrong_word: 'solo.scripture_slip.verdict_wrong_word',
  flaw_missed: 'solo.scripture_slip.verdict_missed_flaw',
  false_flaw: 'solo.scripture_slip.verdict_false_alarm'
}

const verdictLabel = computed(() => {
  const fb = roundFeedback.value
  if (!fb) return ''
  if (fb.gaveUp) return t('solo.scripture_slip.verdict_gave_up')
  const key = VERDICT_KEY_MAP[fb.result]
  if (key) return t(key)
  return fb.correct
    ? t('solo.scripture_slip.verdict_correct')
    : t('solo.scripture_slip.verdict_wrong_word')
})

const accuracyText = computed(() => {
  if (!roundsPlayed.value) return '0%'
  return `${Math.round((correctCount.value / roundsPlayed.value) * 100)}% (${correctCount.value}/${roundsPlayed.value})`
})

const finishedTitle = computed(() => {
  if (sessionMode.value === 'endless' && lives.value <= 0) {
    return t('solo.scripture_slip.finished_endless_title')
  }
  return t('solo.scripture_slip.finished_classic_title')
})

const finishedSubtitle = computed(() => {
  return t('solo.scripture_slip.finished_subtitle', {
    correct: correctCount.value,
    total: roundsPlayed.value
  })
})

async function handleStart() {
  const res = await startSession({
    mode: selectedMode.value,
    difficulty: selectedDifficulty.value
  })
  if (!res) return
  sessionMode.value = res.mode || selectedMode.value
  totalRounds.value = res.totalRounds || 0
  lives.value = res.lives ?? 3
  maxLives.value = res.maxLives ?? 3
  score.value = 0
  streak.value = 0
  maxStreak.value = 0
  multiplier.value = 1
  roundsPlayed.value = 0
  correctCount.value = 0
  flawsFound.value = 0
  currentRound.value = res.round || null
  roundFeedback.value = null
  pendingNextRound.value = null
  tappedIndex.value = null
}

async function submitChoice(choice, wordIndex = null) {
  if (!currentRound.value || roundFeedback.value || submitting.value) return
  tappedIndex.value = wordIndex
  const payload = {
    roundIndex: currentRound.value.roundIndex,
    choice
  }
  if (wordIndex !== null && wordIndex !== undefined) {
    payload.wordIndex = wordIndex
  }
  const res = await submitAnswer(payload)
  if (!res) return
  score.value = res.totalScore ?? score.value
  streak.value = res.streak ?? 0
  maxStreak.value = res.maxStreak ?? Math.max(maxStreak.value, streak.value)
  multiplier.value = res.multiplier ?? 1
  lives.value = res.lives ?? lives.value
  roundsPlayed.value = res.roundsPlayed ?? roundsPlayed.value + 1
  correctCount.value = res.correctCount ?? correctCount.value
  flawsFound.value = res.flawsFound ?? flawsFound.value
  roundFeedback.value = res
  pendingNextRound.value = res.nextRound || null
}

function handleWordTap(wordIndex) {
  submitChoice('word', wordIndex)
}

function handleAuthentic() {
  submitChoice('authentic')
}

function handleGiveUp() {
  submitChoice('giveup')
}

async function handleQuit() {
  if (roundsPlayed.value > 0) {
    const confirmed = await dialog.confirm({
      title: t('solo.play.quit_confirm_title', 'Quit Solo Run?'),
      message: t('solo.play.quit_confirm_message', 'Your current progress will be finalized and you will exit this run.'),
      confirmLabel: t('solo.play.quit_confirm_btn', 'Quit Run'),
      cancelLabel: t('solo.play.cancel_btn', 'Keep Playing'),
      destructive: true
    })
    if (!confirmed) return
  }
  if (sessionMode.value === 'endless' && roundsPlayed.value > 0) {
    const res = await finishEarly()
    if (res?.finalSummary) {
      phase.value = 'finished'
      return
    }
  }
  quitToSetup()
}

function handleNext() {
  if (!roundFeedback.value) return
  if (roundFeedback.value.finished) {
    phase.value = 'finished'
    return
  }
  currentRound.value = pendingNextRound.value
  roundFeedback.value = null
  pendingNextRound.value = null
  tappedIndex.value = null
}

function wordTokenClass(part) {
  if (!roundFeedback.value) return ''
  const isTapped = tappedIndex.value === part.index
  const isFlawedToken = Boolean(
    roundFeedback.value.highlight &&
    part.start !== undefined &&
    part.start === roundFeedback.value.highlight.start
  )
  if (isFlawedToken) {
    return roundFeedback.value.correct ? 'is-correct' : 'is-reveal'
  }
  if (isTapped && !roundFeedback.value.correct) {
    return 'is-wrong'
  }
  return ''
}

onMounted(() => {
  loadMeta()
})
</script>

<style scoped>
.ss-stage {
  container: ss-stage / inline-size;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.ss-verse-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}

.ss-translation-tag {
  font-size: 0.84rem;
  font-weight: 600;
  color: var(--solo-ink-muted);
}

.ss-prompt-hint {
  margin: 0;
  font-size: 0.9rem;
  color: var(--solo-ink-muted);
}

.ss-verse-box {
  padding: 20px 18px;
  border-radius: 16px;
  background: var(--solo-surface-muted);
  border: 1px solid var(--solo-border);
  border-left: 4px solid var(--solo-accent);
  font-family: var(--solo-display-font);
  font-size: clamp(1.1rem, 2.5vw, 1.35rem);
  line-height: 1.75;
  color: var(--solo-ink);
  display: flex;
  align-items: center;
}

.ss-verse-text {
  width: 100%;
}

.ss-word-token {
  display: inline;
  padding: 2px 5px;
  margin: 0 1px;
  border-radius: 6px;
  border: 1px solid transparent;
  background: transparent;
  color: inherit;
  font: inherit;
  cursor: pointer;
  transition: background-color 0.14s ease, border-color 0.14s ease;
}

.ss-word-token:focus-visible {
  outline: 2px solid var(--solo-accent);
  outline-offset: 2px;
}

@media (hover: hover) {
  .ss-word-token:hover:not(:disabled) {
    background: var(--solo-accent-soft);
    border-color: var(--solo-accent-line);
  }
}

.ss-word-token.is-correct {
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 45%, transparent);
  color: var(--app-mint-ink);
  font-weight: 700;
}

.ss-word-token.is-reveal {
  background: var(--app-amber-bg);
  border-color: color-mix(in srgb, var(--app-amber-ink) 45%, transparent);
  color: var(--app-amber-ink);
  font-weight: 700;
}

.ss-word-token.is-wrong {
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 45%, transparent);
  color: var(--app-rose-ink);
  text-decoration: line-through;
}

.ss-actions-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.ss-feedback__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.ss-feedback__verdict {
  font-size: 1rem;
}

.ss-feedback__pts {
  font-weight: 800;
  color: var(--app-mint-ink);
}

.ss-diff-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.ss-diff-chip {
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 0.84rem;
  font-weight: 700;
}

.ss-diff-chip.is-flaw {
  background: var(--app-rose-bg);
  color: var(--app-rose-ink);
  border: 1px solid color-mix(in srgb, var(--app-rose-ink) 45%, transparent);
}

.ss-diff-chip.is-orig {
  background: var(--app-mint-bg);
  color: var(--app-mint-ink);
  border: 1px solid color-mix(in srgb, var(--app-mint-ink) 45%, transparent);
}

.ss-feedback__original {
  margin: 0;
  font-family: var(--solo-display-font);
  font-size: 0.98rem;
  line-height: 1.55;
  color: var(--solo-ink);
}

@container ss-stage (inline-size < 540px) {
  .ss-verse-box {
    padding: 20px 16px;
    font-size: clamp(1.18rem, 4.2vw, 1.4rem);
    line-height: 1.85;
  }

  .ss-word-token {
    padding: 4px 6px;
  }

  .ss-actions-row {
    flex-direction: column;
    gap: 10px;
  }

  .ss-actions-row > *,
  .sg-feedback .sg-primary-btn {
    width: 100%;
  }
}

@media (max-width: 640px) {
  .ss-stage:not(:has(.sg-feedback)) .ss-verse-box {
    flex: 1;
  }
}
</style>
