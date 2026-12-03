<template>
  <div class="solo-player">
    <!-- Top HUD -->
    <header class="solo-hud">
      <div class="solo-hud__left">
        <span class="solo-hud__progress">
          {{ $t('solo.play.question_progress', { current: currentIndex + 1, total: totalQuestions }, `Question ${currentIndex + 1} / ${totalQuestions}`) }}
        </span>
        <div class="solo-hud__stats">
          <span class="solo-hud__pill solo-hud__pill--score">
            <AppIcon name="trophy" :size="15" />
            <span>{{ score.toLocaleString() }}</span>
          </span>
          <span v-if="streak > 0" class="solo-hud__pill solo-hud__pill--streak">
            <AppIcon name="fire" :size="15" />
            <span>{{ streak }}</span>
          </span>
        </div>
      </div>

      <button
        type="button"
        class="solo-hud__quit"
        :disabled="quitting"
        @click="handleQuit"
      >
        <AppIcon name="logOut" :size="16" />
        <span>{{ $t('solo.play.quit', 'Quit') }}</span>
      </button>
    </header>

    <!-- Countdown Bar -->
    <div v-if="useQuestionTimers && !feedback" class="solo-timer" role="timer" :aria-label="$t('solo.play.time_remaining', 'Time remaining')">
      <div class="solo-timer__track">
        <div
          class="solo-timer__fill"
          :class="{ 'is-warning': timerPercent <= 30, 'is-danger': timerPercent <= 15 }"
          :style="{ width: `${timerPercent}%` }"
        ></div>
      </div>
      <span class="solo-timer__label">{{ Math.ceil(timeRemaining) }}s</span>
    </div>

    <!-- Question Body -->
    <main v-if="currentQuestion && !feedback" class="solo-stage">
      <h2 class="solo-question-text">{{ currentQuestion.text }}</h2>

      <!-- Optional Question Image (non-wp / non-correct-picture) -->
      <div
        v-if="currentQuestion.imageId && !isWrongPictures && !isCorrectPicture"
        class="solo-media-box"
      >
        <ZoomPanImage>
          <img
            :src="getImageUrl(currentQuestion.imageId)"
            :alt="currentQuestion.imageAlt || ''"
            class="solo-media-img"
            draggable="false"
          />
        </ZoomPanImage>
      </div>

      <!-- 1 & 2. Classic / True-False -->
      <div
        v-if="isClassic || isTrueFalse"
        class="solo-answer-grid"
        :class="{ 'is-true-false': isTrueFalse }"
      >
        <button
          v-for="(opt, idx) in choiceOptions"
          :key="idx"
          type="button"
          class="solo-choice-card"
          :class="[
            isTrueFalse ? (idx === 0 ? 'tone-true' : 'tone-false') : `tone-${idx % 4}`,
            { 'is-selected': selectedChoice === idx }
          ]"
          :disabled="submitting"
          @click="submitChoice(idx)"
        >
          <span class="solo-choice-card__icon">
            <AppIcon :name="shapes[idx % 4]" :size="22" />
          </span>
          <span class="solo-choice-card__label">{{ opt }}</span>
        </button>
      </div>

      <!-- 3. Multi-Select -->
      <div v-else-if="isMultiSelect" class="solo-multi">
        <div class="solo-multi__grid">
          <button
            v-for="(opt, idx) in choiceOptions"
            :key="idx"
            type="button"
            role="checkbox"
            :aria-checked="selectedIndices.includes(idx)"
            class="solo-choice-card solo-choice-card--multi"
            :class="[`tone-${idx % 4}`, { 'is-selected': selectedIndices.includes(idx) }]"
            :disabled="submitting"
            @click="toggleMultiIndex(idx)"
          >
            <span class="solo-checkbox" :class="{ 'is-checked': selectedIndices.includes(idx) }">
              <AppIcon v-if="selectedIndices.includes(idx)" name="check" :size="16" />
            </span>
            <span class="solo-choice-card__label">{{ opt }}</span>
          </button>
        </div>

        <button
          type="button"
          class="solo-submit-btn"
          :disabled="submitting || selectedIndices.length === 0"
          @click="submitMultiSelect"
        >
          {{ submitting ? $t('solo.play.submitting', 'Submitting...') : $t('solo.play.submit_answer', 'Submit Answer') }}
        </button>
      </div>

      <!-- 4. Number -->
      <div v-else-if="isNumber" class="solo-number">
        <input
          v-model="numberInput"
          type="number"
          inputmode="decimal"
          class="solo-number__input"
          :placeholder="$t('solo.play.enter_number', 'Enter a number')"
          :disabled="submitting"
          @keyup.enter="submitNumber"
        />
        <button
          type="button"
          class="solo-submit-btn solo-submit-btn--active"
          :disabled="submitting || !isNumberValid"
          @click="submitNumber"
        >
          {{ submitting ? $t('solo.play.submitting', 'Submitting...') : $t('solo.play.submit_answer', 'Submit Answer') }}
        </button>
      </div>

      <!-- 5. Range -->
      <div v-else-if="isRange" class="solo-range">
        <div class="solo-range__picker">
          <RangeComponent
            v-model="rangeValue"
            :min="rangeConfig.minValue"
            :max="rangeConfig.maxValue"
            :step="rangeConfig.step"
            :unit="rangeConfig.unit"
            :decimal-places="rangeConfig.decimalPlaces"
          />
        </div>
        <button
          type="button"
          class="solo-submit-btn solo-submit-btn--active"
          :disabled="submitting"
          @click="submitRange"
        >
          {{ submitting ? $t('solo.play.submitting', 'Submitting...') : $t('solo.play.submit_answer', 'Submit Answer') }}
        </button>
      </div>

      <!-- 6. Correct Picture -->
      <div v-else-if="isCorrectPicture" class="solo-correct-picture">
        <div class="solo-carousel-wrap">
          <HorizontalCarousel
            :images="carouselImages"
            :initial-index="0"
            @snap="onCarouselSnap"
          />
        </div>
        <button
          type="button"
          class="solo-submit-btn solo-submit-btn--active"
          :disabled="submitting || carouselImages.length === 0"
          @click="submitCorrectPicture"
        >
          {{ submitting ? $t('solo.play.submitting', 'Submitting...') : $t('solo.play.select_picture', 'Select Picture') }}
        </button>
      </div>

      <!-- 7. Wrong Pictures -->
      <div v-else-if="isWrongPictures" class="solo-wrong-pictures">
        <div class="solo-wp-picker">
          <MapCoordinatePicker
            v-if="currentQuestion.imageId"
            :image-url="getImageUrl(currentQuestion.imageId)"
            :max-targets="wpMaxTargets"
            :show-target-count="Boolean(currentQuestion.wrongPictureConfig?.showTargetCount)"
            :initial-markers="wpGuesses"
            @update:markers="wpGuesses = $event"
          />
        </div>
        <button
          type="button"
          class="solo-submit-btn solo-submit-btn--active"
          :disabled="submitting || placedWpGuesses.length === 0"
          @click="submitWrongPictures"
        >
          {{ submitting ? $t('solo.play.submitting', 'Submitting...') : $t('solo.play.submit_answer', 'Submit Answer') }}
        </button>
      </div>

      <p v-if="submitError" class="solo-error" role="alert">{{ submitError }}</p>
    </main>

    <!-- Feedback State -->
    <section v-else-if="feedback" class="solo-feedback" aria-live="polite">
      <div
        class="solo-feedback__banner"
        :class="feedback.correct ? 'is-correct' : 'is-incorrect'"
      >
        <div class="solo-feedback__icon">
          <AppIcon :name="feedback.correct ? 'check' : 'close'" :size="28" />
        </div>
        <div class="solo-feedback__meta">
          <h3 class="solo-feedback__title">
            {{ feedback.correct ? $t('solo.play.correct', 'Correct!') : $t('solo.play.incorrect', 'Incorrect') }}
          </h3>
          <div class="solo-feedback__points">
            <span>+{{ Number(feedback.pointsEarned || 0).toLocaleString() }} {{ $t('solo.play.points_short', 'pts') }}</span>
            <span v-if="feedback.streak > 0" class="solo-feedback__streak">
              <AppIcon name="fire" :size="14" /> {{ $t('solo.play.streak_count', { count: feedback.streak }, `${feedback.streak} streak`) }}
            </span>
          </div>
        </div>
      </div>

      <!-- Optional Correct Answer Reveal -->
      <div v-if="showCorrectAnswer && hasRevealableAnswer" class="solo-feedback__reveal">
        <WrongPictureAnswerReview
          v-if="isWrongPictures && wrongPictureReview"
          :review="wrongPictureReview"
        />
        <div v-else class="solo-feedback__answer-box">
          <span class="solo-feedback__answer-label">
            {{ $t('solo.play.correct_answer_label', 'Correct Answer:') }}
          </span>
          <strong class="solo-feedback__answer-value">{{ formattedCorrectAnswer }}</strong>
        </div>
      </div>

      <button
        type="button"
        class="solo-submit-btn solo-submit-btn--next"
        @click="handleNext"
      >
        <span>{{ feedback.finished ? $t('solo.play.see_results', 'See Results') : $t('solo.play.next_question', 'Next Question') }}</span>
        <AppIcon name="arrowRight" :size="18" />
      </button>
    </section>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'
import RangeComponent from './RangeComponent.vue'
import HorizontalCarousel from './HorizontalCarousel.vue'
import MapCoordinatePicker from './MapCoordinatePicker.vue'
import WrongPictureAnswerReview from './WrongPictureAnswerReview.vue'
import ZoomPanImage from './ZoomPanImage.vue'
import { advanceSoloRun, finishSoloRun, submitSoloAnswer } from '../services/soloGames'
import { getImageUrl } from '../services/media'
import { calculateTotalScore } from '../utils/wrongPicturesScoring'
import { useDialog } from '../composables/useDialog'

const props = defineProps({
  game: { type: Object, required: true },
  runId: { type: String, required: true },
  runToken: { type: String, required: true },
  initialState: { type: Object, required: true }
})

const emit = defineEmits(['completed', 'quit'])

const { t } = useI18n()
const dialog = useDialog()

const shapes = ['triangle', 'diamond', 'circle', 'square']

function computeClockOffset(serverNowMs) {
  const num = Number(serverNowMs)
  return Number.isFinite(num) && num > 0 ? num - Date.now() : 0
}

const totalQuestions = ref(Number(props.initialState?.totalQuestions || 0))
const currentIndex = ref(Number(props.initialState?.currentIndex || 0))
const score = ref(Number(props.initialState?.score || 0))
const streak = ref(Number(props.initialState?.streak || 0))
const questionStartedAt = ref(Number(props.initialState?.questionStartedAt || Date.now()))
const serverClockOffsetMs = ref(computeClockOffset(props.initialState?.serverNowMs))
const currentQuestion = ref(props.initialState?.currentQuestion || null)

const selectedChoice = ref(null)
const selectedIndices = ref([])
const numberInput = ref('')
const rangeValue = ref(50)
const carouselIndex = ref(0)
const wpGuesses = ref([])
const wpAspectRatio = ref(1)

const submitting = ref(false)
const quitting = ref(false)
const submitError = ref('')
const feedback = ref(null)
const wrongPictureReview = ref(null)

const timeRemaining = ref(0)
let timerHandle = null

const useQuestionTimers = computed(() => props.game?.config?.useQuestionTimers !== false)
const showCorrectAnswer = computed(() => props.game?.config?.showCorrectAnswer !== false)

const questionType = computed(() => currentQuestion.value?.type || 'classic')
const isTrueFalse = computed(() => questionType.value === 'true_false')
const isMultiSelect = computed(() => questionType.value === 'multi_select')
const isNumber = computed(() => questionType.value === 'number')
const isRange = computed(() => questionType.value === 'range')
const isCorrectPicture = computed(() => questionType.value === 'correct_picture')
const isWrongPictures = computed(() => questionType.value === 'wrong_pictures')
const isClassic = computed(() => !isTrueFalse.value && !isMultiSelect.value && !isNumber.value && !isRange.value && !isCorrectPicture.value && !isWrongPictures.value)

const choiceOptions = computed(() => {
  const answers = currentQuestion.value?.answers
  if (isTrueFalse.value) {
    if (Array.isArray(answers) && answers.length >= 2) return answers.slice(0, 2)
    return [t('quiz.player.true', 'True'), t('quiz.player.false', 'False')]
  }
  return Array.isArray(answers) ? answers : []
})

const rangeConfig = computed(() => {
  const cfg = currentQuestion.value?.rangeConfig || {}
  const minValue = Number.isFinite(Number(cfg.minValue)) ? Number(cfg.minValue) : 0
  const maxValue = Number.isFinite(Number(cfg.maxValue)) ? Number(cfg.maxValue) : 100
  const step = Number.isFinite(Number(cfg.step)) && Number(cfg.step) > 0 ? Number(cfg.step) : 1
  const decimalPlaces = Number.isFinite(Number(cfg.decimalPlaces)) ? Number(cfg.decimalPlaces) : 0
  return {
    minValue,
    maxValue,
    step,
    unit: cfg.unit || '',
    decimalPlaces
  }
})

const isNumberValid = computed(() => {
  if (numberInput.value === '' || numberInput.value === null || numberInput.value === undefined) return false
  return Number.isFinite(Number(numberInput.value))
})

const carouselImages = computed(() => {
  const opts = currentQuestion.value?.imageOptions
  if (!Array.isArray(opts)) return []
  return opts.map((opt, idx) => ({
    url: getImageUrl(opt.imageId),
    alt: opt.alt || `Option ${idx + 1}`
  }))
})

const wpMaxTargets = computed(() => {
  const cfg = currentQuestion.value?.wrongPictureConfig || {}
  const targetCount = Number(cfg.targetCount || 1)
  return cfg.showTargetCount ? targetCount : targetCount + 3
})

const placedWpGuesses = computed(() => {
  if (!Array.isArray(wpGuesses.value)) return []
  return wpGuesses.value.filter((g) => g && g.isPlaced !== false)
})

const timeLimitSeconds = computed(() => {
  const raw = Number(currentQuestion.value?.timeLimit)
  return Number.isFinite(raw) && raw > 0 ? raw : 20
})

const timerPercent = computed(() => {
  if (!timeLimitSeconds.value) return 0
  return Math.max(0, Math.min(100, (timeRemaining.value / timeLimitSeconds.value) * 100))
})

function clearTimer() {
  if (timerHandle !== null) {
    clearInterval(timerHandle)
    timerHandle = null
  }
}

function startTimer() {
  clearTimer()
  if (!useQuestionTimers.value || !currentQuestion.value || feedback.value) return

  const update = () => {
    const started = Number(questionStartedAt.value) || Date.now()
    const serverNow = Date.now() + serverClockOffsetMs.value
    const elapsedSec = Math.max(0, (serverNow - started) / 1000)
    const remaining = Math.max(0, timeLimitSeconds.value - elapsedSec)
    timeRemaining.value = remaining
    if (remaining <= 0) {
      clearTimer()
      if (!submitting.value && !feedback.value) {
        submitTimeout()
      }
    }
  }

  update()
  timerHandle = setInterval(update, 100)
}

function loadQuestionAspectRatio(q) {
  wpAspectRatio.value = 1
  if (!q || q.type !== 'wrong_pictures' || !q.imageId || typeof Image === 'undefined') return
  const img = new Image()
  img.onload = () => {
    if (img.naturalWidth && img.naturalHeight) {
      wpAspectRatio.value = img.naturalWidth / img.naturalHeight
    }
  }
  img.src = getImageUrl(q.imageId)
}

function resetQuestionInputs() {
  selectedChoice.value = null
  selectedIndices.value = []
  numberInput.value = ''
  carouselIndex.value = 0
  wpGuesses.value = []
  submitError.value = ''
  wrongPictureReview.value = null

  if (isRange.value) {
    const { minValue, maxValue, step, decimalPlaces } = rangeConfig.value
    const mid = (minValue + maxValue) / 2
    const snapped = Math.round((mid - minValue) / step) * step + minValue
    rangeValue.value = Number(Math.min(maxValue, Math.max(minValue, snapped)).toFixed(decimalPlaces))
  }
  loadQuestionAspectRatio(currentQuestion.value)
}

function toggleMultiIndex(idx) {
  if (submitting.value) return
  const pos = selectedIndices.value.indexOf(idx)
  if (pos === -1) {
    selectedIndices.value = [...selectedIndices.value, idx]
  } else {
    selectedIndices.value = selectedIndices.value.filter((i) => i !== idx)
  }
}

function onCarouselSnap(idx) {
  carouselIndex.value = idx
}

async function sendAnswer(payload, submittedWp = []) {
  if (submitting.value) return
  submitting.value = true
  submitError.value = ''
  clearTimer()

  try {
    const res = await submitSoloAnswer(props.runId, props.runToken, {
      questionIndex: currentIndex.value,
      ...payload
    })

    score.value = Number(res.totalScore ?? score.value)
    streak.value = Number(res.streak ?? 0)
    feedback.value = res

    if (isWrongPictures.value && showCorrectAnswer.value && Array.isArray(res.correctAnswer)) {
      const cfg = currentQuestion.value?.wrongPictureConfig || { maxPoints: 1000, tolerancePercent: 5 }
      const scored = calculateTotalScore(
        submittedWp,
        res.correctAnswer,
        { maxPoints: cfg.maxPoints || 1000, tolerancePercent: cfg.tolerancePercent ?? 5 },
        wpAspectRatio.value
      )
      wrongPictureReview.value = {
        questionId: currentQuestion.value.id,
        questionIndex: currentIndex.value,
        imageId: currentQuestion.value.imageId,
        imageUrl: currentQuestion.value.imageId ? getImageUrl(currentQuestion.value.imageId) : '',
        targets: res.correctAnswer,
        totalScore: Number(res.pointsEarned || 0),
        correctCount: scored.scoredGuesses.filter((g) => g.isCorrect).length,
        incorrectCount: scored.scoredGuesses.filter((g) => !g.isCorrect).length,
        guesses: scored.scoredGuesses.map((g, idx) => ({ ...g, number: idx + 1 }))
      }
    }
  } catch (err) {
    submitError.value = err?.message || t('solo.play.submit_failed', 'Failed to submit answer.')
  } finally {
    submitting.value = false
  }
}

function submitChoice(idx) {
  selectedChoice.value = idx
  sendAnswer({ answerIndex: idx })
}

function submitMultiSelect() {
  if (selectedIndices.value.length === 0) return
  const sorted = [...selectedIndices.value].sort((a, b) => a - b)
  sendAnswer({ answerIndices: sorted })
}

function submitNumber() {
  if (!isNumberValid.value) return
  sendAnswer({ answerValue: Number(numberInput.value) })
}

function submitRange() {
  sendAnswer({ answerValue: Number(rangeValue.value) })
}

function submitCorrectPicture() {
  sendAnswer({ answerIndex: carouselIndex.value })
}

function submitWrongPictures() {
  const placed = placedWpGuesses.value.map((g) => ({
    xPercent: g.xPercent,
    yPercent: g.yPercent
  }))
  if (placed.length === 0) return
  sendAnswer({ guesses: placed }, placed)
}

function submitTimeout() {
  sendAnswer({ timedOut: true })
}

async function handleNext() {
  if (!feedback.value) return
  if (feedback.value.finished) {
    emit('completed', {
      summary: feedback.value.summary,
      isNewBest: Boolean(feedback.value.isNewBest),
      rank: feedback.value.rank ?? null,
      leaderboardTop: feedback.value.leaderboardTop || []
    })
    return
  }

  const nextIdx = Number(feedback.value.currentIndex ?? currentIndex.value + 1)
  const nextQ = feedback.value.nextQuestion || null
  let nextStartedAt = Number(feedback.value.questionStartedAt || Date.now())
  let nextOffset = computeClockOffset(feedback.value.serverNowMs)

  if (useQuestionTimers.value) {
    try {
      const adv = await advanceSoloRun(props.runId, props.runToken)
      if (adv?.questionStartedAt) {
        nextStartedAt = Number(adv.questionStartedAt)
      }
      if (adv?.serverNowMs) {
        nextOffset = computeClockOffset(adv.serverNowMs)
      }
    } catch {
      // Fall back to the timestamp returned by submitSoloAnswer.
    }
  }

  currentIndex.value = nextIdx
  currentQuestion.value = nextQ
  questionStartedAt.value = nextStartedAt
  serverClockOffsetMs.value = nextOffset
  feedback.value = null
  resetQuestionInputs()
  startTimer()
}

async function handleQuit() {
  const confirmed = await dialog.confirm({
    title: t('solo.play.quit_confirm_title', 'Quit Solo Run?'),
    message: t('solo.play.quit_confirm_message', 'Your current progress will be finalized and you will exit this run.'),
    confirmLabel: t('solo.play.quit_confirm_btn', 'Quit Run'),
    cancelLabel: t('solo.play.cancel_btn', 'Keep Playing'),
    destructive: true
  })
  if (!confirmed) return

  quitting.value = true
  clearTimer()
  try {
    const res = await finishSoloRun(props.runId, props.runToken)
    emit('quit', res)
  } catch {
    emit('quit', null)
  } finally {
    quitting.value = false
  }
}

const hasRevealableAnswer = computed(() => {
  const ans = feedback.value?.correctAnswer
  return ans !== undefined && ans !== null
})

const formattedCorrectAnswer = computed(() => {
  const ans = feedback.value?.correctAnswer
  if (ans === undefined || ans === null) return ''
  if (isMultiSelect.value && Array.isArray(ans)) {
    return ans.map((idx) => choiceOptions.value[idx] ?? `#${idx + 1}`).join(', ')
  }
  if (isClassic.value || isTrueFalse.value) {
    const idx = Number(ans)
    return choiceOptions.value[idx] ?? String(ans)
  }
  if (isCorrectPicture.value) {
    const idx = Number(ans)
    return t('solo.play.picture_option_number', { number: idx + 1 }, `Option #${idx + 1}`)
  }
  if (isRange.value && rangeConfig.value.unit) {
    return `${ans} ${rangeConfig.value.unit}`
  }
  return String(ans)
})

watch(
  () => props.initialState,
  (next) => {
    if (!next) return
    totalQuestions.value = Number(next.totalQuestions || 0)
    currentIndex.value = Number(next.currentIndex || 0)
    score.value = Number(next.score || 0)
    streak.value = Number(next.streak || 0)
    questionStartedAt.value = Number(next.questionStartedAt || Date.now())
    serverClockOffsetMs.value = computeClockOffset(next.serverNowMs)
    currentQuestion.value = next.currentQuestion || null
    feedback.value = null
    resetQuestionInputs()
    startTimer()
  }
)

onMounted(() => {
  resetQuestionInputs()
  startTimer()
})

onBeforeUnmount(() => {
  clearTimer()
})
</script>

<style scoped>
.solo-player {
  width: min(100%, 860px);
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.solo-hud {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  background: rgba(18, 22, 34, 0.88);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 16px;
}

.solo-hud__left {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.solo-hud__progress {
  font-weight: 700;
  color: #f8fafc;
  font-size: 0.95rem;
}

.solo-hud__stats {
  display: flex;
  align-items: center;
  gap: 8px;
}

.solo-hud__pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 0.85rem;
  font-weight: 700;
}

.solo-hud__pill--score {
  background: rgba(99, 102, 241, 0.22);
  color: #c7d2fe;
}

.solo-hud__pill--streak {
  background: rgba(245, 158, 11, 0.22);
  color: #fde68a;
}

.solo-hud__quit {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 40px;
  padding: 8px 14px;
  border-radius: 10px;
  background: rgba(239, 68, 68, 0.14);
  border: 1px solid rgba(239, 68, 68, 0.35);
  color: #fecaca;
  font-weight: 600;
  font-size: 0.875rem;
  cursor: pointer;
}

.solo-hud__quit:hover:not(:disabled) {
  background: rgba(239, 68, 68, 0.24);
}

.solo-timer {
  display: flex;
  align-items: center;
  gap: 10px;
}

.solo-timer__track {
  flex: 1;
  height: 8px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 999px;
  overflow: hidden;
}

.solo-timer__fill {
  height: 100%;
  background: #6366f1;
  border-radius: 999px;
  transition: width 0.1s linear, background-color 0.2s ease;
}

.solo-timer__fill.is-warning {
  background: #f59e0b;
}

.solo-timer__fill.is-danger {
  background: #ef4444;
}

.solo-timer__label {
  min-width: 36px;
  text-align: right;
  font-weight: 700;
  font-size: 0.85rem;
  color: #e2e8f0;
}

.solo-stage {
  background: rgba(18, 22, 34, 0.9);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 20px;
  padding: 24px 20px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.solo-question-text {
  margin: 0;
  font-size: clamp(1.2rem, 2.8vw, 1.65rem);
  font-weight: 700;
  line-height: 1.35;
  color: #ffffff;
  text-align: center;
}

.solo-media-box {
  height: 260px;
  border-radius: 14px;
  overflow: hidden;
  background: rgba(0, 0, 0, 0.3);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.solo-media-img {
  max-width: 100%;
  max-height: 240px;
  object-fit: contain;
}

.solo-answer-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.solo-choice-card {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 60px;
  padding: 14px 16px;
  border-radius: 14px;
  border: 2px solid transparent;
  color: #ffffff;
  font-size: 1rem;
  font-weight: 700;
  text-align: left;
  cursor: pointer;
  transition: transform 0.1s ease, filter 0.15s ease, border-color 0.15s ease;
}

.solo-choice-card:hover:not(:disabled) {
  filter: brightness(1.08);
  transform: translateY(-1px);
}

.solo-choice-card:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.solo-choice-card.tone-0 { background: #dc2626; }
.solo-choice-card.tone-1 { background: #2563eb; }
.solo-choice-card.tone-2 { background: #d97706; }
.solo-choice-card.tone-3 { background: #16a34a; }
.solo-choice-card.tone-true { background: #16a34a; }
.solo-choice-card.tone-false { background: #dc2626; }

.solo-choice-card.is-selected {
  border-color: #ffffff;
  box-shadow: 0 0 0 3px rgba(255, 255, 255, 0.28);
}

.solo-choice-card__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
}

.solo-choice-card__label {
  flex: 1;
  word-break: break-word;
}

.solo-multi {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.solo-multi__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.solo-checkbox {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  border: 2px solid rgba(255, 255, 255, 0.85);
  background: rgba(0, 0, 0, 0.25);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
}

.solo-checkbox.is-checked {
  background: #ffffff;
  color: #0f172a;
}

.solo-number {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

.solo-number__input {
  width: min(100%, 340px);
  min-height: 54px;
  padding: 12px 16px;
  border-radius: 14px;
  background: #0f172a;
  border: 2px solid rgba(148, 163, 184, 0.55);
  color: #f8fafc;
  font-size: 1.35rem;
  font-weight: 700;
  text-align: center;
  outline: none;
}

.solo-number__input::placeholder {
  color: #94a3b8;
}

.solo-number__input:focus {
  border-color: #818cf8;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.35);
}

.solo-range {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

.solo-range__picker {
  width: 100%;
  height: 300px;
}

.solo-correct-picture {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

.solo-carousel-wrap {
  width: 100%;
  height: 320px;
}

.solo-wrong-pictures {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

.solo-wp-picker {
  width: 100%;
  height: 380px;
  border-radius: 14px;
  overflow: hidden;
}

.solo-submit-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  align-self: center;
  min-width: 200px;
  min-height: 46px;
  padding: 12px 24px;
  border-radius: 12px;
  border: none;
  background: #6366f1;
  color: #ffffff;
  font-size: 1rem;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 0.15s ease, opacity 0.15s ease;
}

.solo-submit-btn:hover:not(:disabled) {
  background: #4f46e5;
}

.solo-submit-btn:disabled {
  background: #334155;
  color: #94a3b8;
  cursor: not-allowed;
}

.solo-feedback {
  background: rgba(18, 22, 34, 0.92);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 20px;
  padding: 24px 20px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.solo-feedback__banner {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px 18px;
  border-radius: 14px;
}

.solo-feedback__banner.is-correct {
  background: rgba(22, 163, 74, 0.2);
  border: 1px solid rgba(74, 222, 128, 0.45);
  color: #dcfce7;
}

.solo-feedback__banner.is-incorrect {
  background: rgba(220, 38, 38, 0.2);
  border: 1px solid rgba(248, 113, 113, 0.45);
  color: #fee2e2;
}

.solo-feedback__title {
  margin: 0 0 4px;
  font-size: 1.25rem;
  font-weight: 800;
}

.solo-feedback__points {
  display: flex;
  align-items: center;
  gap: 12px;
  font-weight: 700;
  font-size: 0.95rem;
}

.solo-feedback__streak {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: #fde68a;
}

.solo-feedback__reveal {
  padding: 14px 16px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.solo-feedback__answer-box {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: baseline;
  color: #e2e8f0;
}

.solo-feedback__answer-label {
  color: #94a3b8;
  font-size: 0.9rem;
}

.solo-feedback__answer-value {
  color: #ffffff;
  font-size: 1.05rem;
}

.solo-error {
  margin: 0;
  color: #fca5a5;
  text-align: center;
  font-weight: 600;
}

@media (max-width: 640px) {
  .solo-answer-grid,
  .solo-multi__grid {
    grid-template-columns: 1fr;
  }
}
</style>
