<template>
  <SoloBibleGameShell
    v-bind="shellBindings"
    accent="terracotta"
    root-class="tn-screen"
    test-id-prefix="true-name"
    :title="$t('solo.true_name.title')"
    :subtitle="$t('solo.true_name.subtitle')"
    :meta-count-text="metaCountText"
    :start-disabled="metaLoading || totalPoolCount === 0"
    :start-label="$t('solo.true_name.start_btn')"
    :progress-text="progressText"
    :progress-percent="progressPercent"
    :score="totalScore"
    :streak="streak"
    :finished-title="$t('solo.true_name.finished_title')"
    :finished-subtitle="$t('solo.true_name.finished_subtitle', { translation: sessionTranslation || activeTranslation })"
    @start="handleStart"
    @play-again="handleStart"
  >
    <template #icon>
      <AppIcon name="listCheck" :size="26" aria-hidden="true" />
    </template>

    <template #setup>
      <div class="sg-setting-group">
        <span class="sg-setting-label">{{ $t('solo.true_name.topic_label') }}</span>
        <div class="sg-mode-grid">
          <button
            v-for="topic in topicOptions"
            :key="topic.id"
            type="button"
            class="sg-mode-card"
            :class="{ 'is-active': selectedTopic === topic.id }"
            :aria-pressed="selectedTopic === topic.id ? 'true' : 'false'"
            :data-testid="`true-name-topic-${topic.id}`"
            @click="selectedTopic = topic.id"
          >
            <div class="sg-mode-card__top">
              <span class="tn-topic-title">
                <AppIcon :name="topic.icon" :size="16" aria-hidden="true" />
                <span>{{ $t(topic.titleKey) }}</span>
              </span>
              <span class="sg-mode-card__count">{{ metaLoading ? '—' : topicCount(topic.id) }}</span>
            </div>
            <span class="sg-mode-card__desc">{{ $t(topic.descKey) }}</span>
          </button>
        </div>
      </div>

      <div class="sg-setting-group">
        <span class="sg-setting-label">{{ $t('solo.true_name.mode_label') }}</span>
        <div class="sg-mode-grid">
          <button
            v-for="mode in modeOptions"
            :key="mode.id"
            type="button"
            class="sg-mode-card"
            :class="{ 'is-active': selectedMode === mode.id }"
            :aria-pressed="selectedMode === mode.id ? 'true' : 'false'"
            :data-testid="`true-name-mode-${mode.id}`"
            @click="selectedMode = mode.id"
          >
            <div class="sg-mode-card__top">
              <span>{{ $t(mode.titleKey) }}</span>
              <span class="sg-mode-card__count">{{ metaLoading ? '—' : modeCount(mode.id) }}</span>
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
      <span
        v-if="sessionTopic === 'other' && currentRound?.category"
        class="sg-badge"
        data-testid="true-name-category-badge"
      >
        {{ formatCategory(currentRound.category) }}
      </span>
    </template>

    <template #playing>
      <div v-if="currentRound" class="tn-stage" data-testid="true-name-playing">
        <p class="tn-prompt-label" data-testid="true-name-prompt-label">{{ activePrompt }}</p>

        <div class="tn-name-box">
          <h2 class="tn-name-display" data-testid="true-name-display">{{ currentRound.name }}</h2>
        </div>

        <div v-if="!roundFeedback" class="tn-decision-grid">
          <button
            type="button"
            class="tn-decision-card is-real"
            :class="decisionCardClass(true)"
            :disabled="submitting"
            data-testid="true-name-real-btn"
            @click="submitGuess(true)"
          >
            <span class="tn-decision-card__check">✓</span>
            <span class="tn-decision-card__label">{{ $t('solo.true_name.choice_real') }}</span>
            <kbd class="tn-kbd">T / 1</kbd>
          </button>

          <button
            type="button"
            class="tn-decision-card is-fake"
            :class="decisionCardClass(false)"
            :disabled="submitting"
            data-testid="true-name-fake-btn"
            @click="submitGuess(false)"
          >
            <span class="tn-decision-card__check">✕</span>
            <span class="tn-decision-card__label">{{ $t('solo.true_name.choice_fake') }}</span>
            <kbd class="tn-kbd">F / 2</kbd>
          </button>
        </div>

        <div
          v-if="roundFeedback"
          class="sg-feedback"
          :class="roundFeedback.isCorrect ? 'is-correct' : 'is-incorrect'"
          data-testid="true-name-feedback"
        >
          <div class="tn-feedback__head">
            <strong class="tn-feedback__verdict" data-testid="true-name-verdict">
              {{ roundFeedback.isCorrect ? $t('solo.true_name.verdict_correct') : $t('solo.true_name.verdict_incorrect') }}
            </strong>
            <span class="tn-points-chip">+{{ roundFeedback.pointsAwarded || 0 }}</span>
          </div>

          <p v-if="roundFeedback.summary" class="tn-feedback__summary">
            {{ roundFeedback.summary }}
          </p>

          <div
            v-if="Array.isArray(roundFeedback.refs) && roundFeedback.refs.length > 0"
            class="tn-refs-row"
          >
            <span v-for="(refItem, rIdx) in roundFeedback.refs" :key="rIdx" class="sg-ref-chip">
              {{ refItem }}
            </span>
          </div>

          <div>
            <button
              type="button"
              class="sg-primary-btn"
              data-testid="true-name-next-btn"
              @click="advanceRound"
            >
              {{ roundFeedback.finished ? $t('solo.true_name.view_results') : $t('solo.true_name.next_round') }}
            </button>
          </div>
        </div>
      </div>
    </template>

    <template #finished-stats>
      <div class="sg-stats-grid" data-testid="true-name-finished">
        <div class="sg-stat-tile">
          <span class="sg-stat-tile__label">{{ $t('solo.true_name.final_score_label') }}</span>
          <span class="sg-stat-tile__value" data-testid="true-name-final-score">{{ summaryStats.totalScore }}</span>
        </div>
        <div class="sg-stat-tile">
          <span class="sg-stat-tile__label">{{ $t('solo.true_name.accuracy_label') }}</span>
          <span class="sg-stat-tile__value">{{ summaryStats.accuracyPercent }}%</span>
        </div>
        <div class="sg-stat-tile">
          <span class="sg-stat-tile__label">{{ $t('solo.true_name.max_streak_label') }}</span>
          <span class="sg-stat-tile__value">{{ summaryStats.maxStreak }}</span>
        </div>
      </div>
    </template>

    <template #finished-extra>
      <div v-if="reviewHistory.length > 0" class="sg-history-list">
        <article
          v-for="(item, idx) in reviewHistory"
          :key="`${idx}-${item.name}`"
          class="sg-history-item"
          :class="item.isCorrect ? 'is-correct' : 'is-incorrect'"
        >
          <div class="tn-history-item__top">
            <strong class="tn-history-item__name">{{ item.name }}</strong>
            <span class="sg-badge">
              {{ item.isTrue ? $t('solo.true_name.badge_real') : $t('solo.true_name.badge_fake') }}
            </span>
          </div>
          <p v-if="item.summary" class="tn-history-item__summary">{{ item.summary }}</p>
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

const topicOptions = [
  { id: 'people', icon: 'teams', titleKey: 'solo.true_name.topics.people_title', descKey: 'solo.true_name.topics.people_desc' },
  { id: 'other', icon: 'pin', titleKey: 'solo.true_name.topics.other_title', descKey: 'solo.true_name.topics.other_desc' }
]

const modeOptions = [
  { id: 'ladder', titleKey: 'solo.true_name.modes.ladder_title', descKey: 'solo.true_name.modes.ladder_desc' },
  { id: 'random', titleKey: 'solo.true_name.modes.random_title', descKey: 'solo.true_name.modes.random_desc' },
  { id: 'easy', titleKey: 'solo.true_name.modes.easy_title', descKey: 'solo.true_name.modes.easy_desc' },
  { id: 'medium', titleKey: 'solo.true_name.modes.medium_title', descKey: 'solo.true_name.modes.medium_desc' },
  { id: 'hard', titleKey: 'solo.true_name.modes.hard_title', descKey: 'solo.true_name.modes.hard_desc' }
]

const { t, te } = useI18n()

const selectedTopic = ref('people')
const selectedMode = ref('ladder')

const sessionTopic = ref('people')
const currentRound = ref(null)
const totalScore = ref(0)
const streak = ref(0)
const maxStreak = ref(0)
const localHistory = ref([])
const finalSummary = ref(null)
const selectedGuess = ref(null)
const roundFeedback = ref(null)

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
  submitAnswer,
  quitToSetup
} = useSoloBibleGame('true-name', {
  getMetaParams: () => ({ topic: selectedTopic.value })
})

const activeTopicMeta = computed(() => {
  const byTopic = meta.value?.topicCounts?.[selectedTopic.value]
  if (byTopic && typeof byTopic === 'object') return byTopic
  return {
    totalItems: meta.value?.totalItems,
    counts: meta.value?.counts
  }
})

const totalPoolCount = computed(() => {
  if (typeof activeTopicMeta.value?.totalItems === 'number') return activeTopicMeta.value.totalItems
  const counts = activeTopicMeta.value?.counts
  if (!counts || typeof counts !== 'object') return 0
  if (typeof counts.total === 'number') return counts.total
  return Object.values(counts).reduce((sum, val) => sum + (typeof val === 'number' ? val : 0), 0)
})

const metaCountText = computed(() => {
  if (!totalPoolCount.value) return ''
  return t('solo.true_name.names_count', { count: totalPoolCount.value })
})

const activePrompt = computed(() => (
  sessionTopic.value === 'other'
    ? t('solo.true_name.prompt_other')
    : t('solo.true_name.prompt_people')
))

const { progressText, progressPercent } = useRoundProgress(currentRound, roundFeedback)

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
    : hist.filter((item) => item.isCorrect).length
  const accuracyPercent = typeof sum.accuracy === 'number'
    ? Math.round(sum.accuracy)
    : (totalRounds > 0 ? Math.round((correctCount / totalRounds) * 100) : 0)

  return {
    totalScore: typeof sum.totalScore === 'number' ? sum.totalScore : totalScore.value,
    maxStreak: typeof sum.maxStreak === 'number' ? sum.maxStreak : maxStreak.value,
    correctCount,
    totalRounds,
    accuracyPercent
  }
})

function topicCount(topicId) {
  const tc = meta.value?.topicCounts?.[topicId]
  if (tc && typeof tc.totalItems === 'number') return tc.totalItems
  if (topicId === (meta.value?.topic || 'people') && typeof meta.value?.totalItems === 'number') {
    return meta.value.totalItems
  }
  return 0
}

function modeCount(modeId) {
  const counts = activeTopicMeta.value?.counts
  if (!counts || typeof counts !== 'object') return 0
  if (modeId === 'ladder' || modeId === 'random') return totalPoolCount.value
  return typeof counts[modeId] === 'number' ? counts[modeId] : 0
}

function formatDifficulty(diff) {
  const key = `solo.true_name.difficulties.${diff}`
  return te(key) ? t(key) : diff
}

function formatCategory(cat) {
  const key = `solo.true_name.categories.${cat}`
  return te(key) ? t(key) : cat
}

function resetRoundInputs() {
  selectedGuess.value = null
  submitError.value = ''
  roundFeedback.value = null
}

async function handleStart() {
  const data = await startSession({
    mode: selectedMode.value,
    topic: selectedTopic.value
  })
  if (!data) return
  sessionTopic.value = data.topic || selectedTopic.value
  currentRound.value = data.round
  totalScore.value = 0
  streak.value = 0
  maxStreak.value = 0
  localHistory.value = []
  finalSummary.value = null
  resetRoundInputs()
}

async function submitGuess(guess) {
  if (roundFeedback.value || submitting.value || !currentRound.value) return
  selectedGuess.value = guess
  const res = await submitAnswer({
    roundIndex: currentRound.value.roundIndex,
    guess
  })
  if (!res) return
  roundFeedback.value = res
  totalScore.value = typeof res.totalScore === 'number' ? res.totalScore : totalScore.value
  streak.value = typeof res.streak === 'number' ? res.streak : 0
  maxStreak.value = typeof res.maxStreak === 'number'
    ? res.maxStreak
    : Math.max(maxStreak.value, streak.value)

  localHistory.value.push({
    roundIndex: res.roundIndex ?? currentRound.value.roundIndex,
    name: res.name || currentRound.value.name,
    guess: res.guess ?? guess,
    isTrue: Boolean(res.isTrue),
    isCorrect: Boolean(res.isCorrect),
    pointsAwarded: res.pointsAwarded ?? 0,
    summary: res.summary || '',
    refs: Array.isArray(res.refs) ? res.refs : []
  })

  if (res.finalSummary) {
    finalSummary.value = res.finalSummary
  }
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

function decisionCardClass(choiceBool) {
  if (!roundFeedback.value) {
    return { 'is-selected': selectedGuess.value === choiceBool }
  }
  const fb = roundFeedback.value
  const isChosen = (fb.guess ?? selectedGuess.value) === choiceBool
  if (isChosen) {
    return fb.isCorrect ? 'is-correct' : 'is-wrong'
  }
  if (fb.isTrue === choiceBool && !fb.isCorrect) {
    return 'is-reveal'
  }
  return 'is-dimmed'
}

function handleKeyDown(event) {
  if (phase.value !== 'playing' || !currentRound.value) return
  if (event.metaKey || event.ctrlKey || event.altKey) return

  const tag = event.target?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return

  if (!roundFeedback.value) {
    if (submitting.value) return
    const key = event.key.toLowerCase()
    if (key === 't' || key === 'п' || key === 'д' || key === '1' || event.key === 'ArrowLeft') {
      event.preventDefault()
      submitGuess(true)
    } else if (key === 'f' || key === 'л' || key === 'н' || key === '2' || event.key === 'ArrowRight') {
      event.preventDefault()
      submitGuess(false)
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
.tn-topic-title {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.tn-stage {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 18px;
  text-align: center;
}

.tn-prompt-label {
  margin: 0;
  font-size: 0.96rem;
  color: var(--solo-ink-muted);
}

.tn-name-box {
  width: 100%;
  padding: 26px 18px;
  border-radius: 18px;
  background: var(--solo-surface-muted);
  border: 1px solid var(--solo-border);
}

.tn-name-display {
  margin: 0;
  font-family: var(--solo-display-font);
  font-size: clamp(1.8rem, 4.5vw, 2.5rem);
  color: var(--solo-ink);
}

.tn-decision-grid {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.tn-decision-card {
  min-height: 76px;
  padding: 16px;
  border-radius: 16px;
  border: 1px solid var(--solo-border-strong);
  background: var(--solo-surface);
  color: var(--solo-ink-body);
  box-shadow: var(--app-shadow-soft);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 10px;
  font-weight: 700;
  font-size: 1.02rem;
  cursor: pointer;
  transition: border-color 0.16s ease, background-color 0.16s ease, color 0.16s ease;
}

.tn-decision-card.is-real:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--app-mint-ink) 45%, transparent);
  background: var(--app-mint-bg);
}

.tn-decision-card.is-fake:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--app-rose-ink) 45%, transparent);
  background: var(--app-rose-bg);
}

.tn-decision-card.is-correct,
.tn-decision-card.is-reveal {
  color: var(--app-mint-ink);
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 45%, transparent);
}

.tn-decision-card.is-wrong {
  color: var(--app-rose-ink);
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 45%, transparent);
}

.tn-decision-card__check {
  width: 28px;
  height: 28px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  background: var(--solo-surface-warm);
  border: 1px solid var(--solo-border);
}

.tn-decision-card.is-real .tn-decision-card__check {
  color: var(--app-mint-ink);
}

.tn-decision-card.is-fake .tn-decision-card__check {
  color: var(--app-rose-ink);
}

.tn-kbd {
  padding: 2px 7px;
  border-radius: 6px;
  font-size: 0.76rem;
  font-weight: 700;
  color: var(--solo-ink-muted);
  background: var(--solo-surface-warm);
  border: 1px solid var(--solo-border);
}

.tn-feedback__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.tn-points-chip {
  font-weight: 800;
  color: var(--app-mint-ink);
}

.tn-feedback__summary {
  margin: 0;
  text-align: left;
  line-height: 1.5;
}

.tn-refs-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.tn-history-item__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.tn-history-item__summary {
  margin: 0;
  font-size: 0.88rem;
  color: var(--solo-ink-muted);
}

@media (max-width: 520px) {
  .tn-decision-grid {
    grid-template-columns: 1fr;
  }

  .tn-kbd {
    display: none;
  }
}

@media (pointer: coarse) {
  .tn-kbd {
    display: none;
  }
}
</style>
