<template>
  <div class="quiz-player-screen">
    <div class="bg-layer"></div>
	<div v-if="!connectionReady && joined" class="connection-status" role="status">Reconnecting… Your answer is still pending.</div>

    <div class="language-switcher-container">
      <select v-model="$i18n.locale" @change="changeLanguage" class="lang-select">
        <option value="en">English</option>
        <option value="ru">Русский</option>
        <option value="ro">Română</option>
      </select>
    </div>

    <div v-if="joinError" class="state-container">
      <div class="card">
        <p role="alert">{{ joinError }}</p>
        <button class="exit-btn" @click="goHome">{{ $t('quiz.player.exit_btn') }}</button>
      </div>
    </div>

    <div v-else-if="state === States.LOBBY && !joined" class="state-container name-entry-container">
      <h1 class="logo">{{ $t('quiz.player.logo') }}</h1>
      <div class="card">
        <input
          v-model="nickname"
          :placeholder="$t('quiz.player.nickname_placeholder')"
          class="nickname-input"
          @keyup.enter="joinLobby"
        />
        <button class="join-btn" @click="joinLobby" :disabled="!nickname.trim()">
          {{ $t('quiz.player.join_btn') }}
        </button>
      </div>
    </div>

    <div v-else-if="state === States.LOBBY && joined" class="state-container lobby-container">
      <div class="lobby-content">
        <h2 class="waiting-text">{{ $t('quiz.player.you_are_in') }}</h2>
        <div class="nickname-display">{{ nickname }}</div>
        <p class="status-msg">{{ $t('quiz.player.see_name') }}</p>
        <div class="loader" aria-hidden="true"></div>
        <p class="lobby-wait-msg" role="status">{{ $t('quiz.player.waiting_for_host') }}</p>
      </div>
    </div>

    <div v-else-if="state === States.GET_READY || state === States.QUESTION_PRESENTING" class="state-container get-ready-container">
      <div class="ready-content">
        <h1>{{ $t('quiz.player.get_ready') }}</h1>
        <div v-if="explainTimeRemaining > 0" class="explain-timer">{{ explainTimeRemaining }}</div>
        <div v-else class="loader"></div>
      </div>
    </div>

    <div
      v-else-if="state === States.QUESTION_ACTIVE && isCorrectPicture"
      class="state-container correct-picture-container"
    >
      <div class="question-header-area">
        <div class="question-number-badge">{{ currentQuestionIndex + 1 }}</div>
        <h2 class="question-text">{{ currentQuestion?.text }}</h2>
        <div class="timer-bar">
          <div class="timer-progress" :style="{ width: (timeRemaining / (currentQuestion?.timeLimit || 20)) * 100 + '%' }"></div>
        </div>
      </div>

      <div class="carousel-zone">
        <HorizontalCarousel
          :images="imageOptionUrls"
          :initial-index="preselectedIndex"
          @snap="onCarouselSnap"
        />
      </div>

      <div class="action-area">
        <button
          class="submit-selection-btn"
          :class="{ 'active': hasPreselection, 'loading': isSubmitting }"
          :disabled="!hasPreselection || hasSubmitted || isSubmitting"
          @click="confirmSelection"
        >
          <span v-if="!hasPreselection">{{ $t('quiz.player.swipe_to_view') }}</span>
          <span v-else-if="isSubmitting">
            <span class="spinner-small"></span>
            {{ $t('quiz.player.submitting') }}
          </span>
          <span v-else>{{ $t('quiz.player.select_item') }}</span>
        </button>
      </div>
    </div>

    <div
      v-else-if="state === States.QUESTION_ACTIVE && isWrongPictures"
      class="state-container wrong-pictures-container"
    >
      <div class="question-header-area">
        <div class="question-number-badge">{{ currentQuestionIndex + 1 }}</div>
        <h2 class="question-text">{{ currentQuestion?.text }}</h2>
        <div class="timer-bar">
          <div class="timer-progress" :style="{ width: (timeRemaining / (currentQuestion?.timeLimit || 20)) * 100 + '%' }"></div>
        </div>
      </div>

      <div class="wp-interactive-zone-modern" ref="wpOuterContainer">
        <MapCoordinatePicker
          v-if="currentQuestion?.imageId"
          :image-url="getImageUrl(currentQuestion.imageId)"
          :max-targets="currentQuestion?.wrongPictureConfig?.showTargetCount
            ? (currentQuestion?.wrongPictureConfig?.targetCount || 1)
            : (currentQuestion?.wrongPictureConfig?.targetCount || 1) + 3"
          :show-target-count="currentQuestion?.wrongPictureConfig?.showTargetCount"
          :initial-markers="wpGuesses"
          @update:markers="wpGuesses = $event"
        />
      </div>

      <div class="action-area">
        <button
          v-if="!hasSubmitted"
          class="submit-selection-btn"
          :class="{ 'active': wpGuesses.some(g => g.isPlaced) }"
          @click="submitWrongPictures"
        >
          {{ $t('quiz.player.submit_btn') }}
        </button>
        <button v-else class="submit-selection-btn active">
          {{ isCorrect ? Math.round(currentPoints) + ' Points' : '0 Points' }}
        </button>
      </div>
    </div>

    <div
      v-else-if="state === States.QUESTION_ACTIVE && isRange"
      class="state-container range-container"
    >
      <div class="question-prompt-bar">
        <div class="question-info">
          <div class="q-number">{{ currentQuestionIndex + 1 }}</div>
        </div>
        <h2 v-if="currentQuestion?.text" class="player-question-text">{{ currentQuestion.text }}</h2>
      </div>

      <div class="range-question-content">
        <div class="range-wrapper">
          <RangeComponent
            :min="currentQuestion?.rangeConfig?.minValue"
            :max="currentQuestion?.rangeConfig?.maxValue"
            :step="currentQuestion?.rangeConfig?.step"
            :unit="currentQuestion?.rangeConfig?.unit"
            :decimalPlaces="currentQuestion?.rangeConfig?.decimalPlaces"
            v-model="rangeValue"
          />
        </div>

        <button
          class="range-submit-btn"
          :disabled="hasSubmitted"
          @click="submitRangeAnswer"
        >
          <AppIcon v-if="hasSubmitted" name="check" :size="18" />
          <template v-else>{{ $t('quiz.player.submit_btn') }}</template>
        </button>
      </div>
    </div>

    <div
      v-else-if="state === States.QUESTION_ACTIVE && isNumber"
      class="state-container number-container"
    >
      <div class="question-prompt-bar">
        <div class="question-info">
          <div class="q-number">{{ currentQuestionIndex + 1 }}</div>
        </div>
        <h2 v-if="currentQuestion?.text" class="player-question-text">{{ currentQuestion.text }}</h2>
      </div>

      <div class="number-question-content">
        <div class="number-input-wrapper">
          <input
            type="number"
            inputmode="numeric"
            pattern="[0-9]*"
            v-model.number="numberValue"
            class="number-answer-input"
            :placeholder="$t('quiz.player.enter_number')"
            :disabled="hasSubmitted"
            @keyup.enter="submitNumberAnswer"
          />
        </div>

        <button
          class="number-submit-btn"
          :class="{ 'active': numberValue !== null && numberValue !== '' }"
          :disabled="hasSubmitted || numberValue === null || numberValue === ''"
          @click="submitNumberAnswer"
        >
          <AppIcon v-if="hasSubmitted" name="check" :size="18" />
          <template v-else>{{ $t('quiz.player.submit_btn') }}</template>
        </button>
      </div>
    </div>

    <div v-else-if="state === States.QUESTION_ACTIVE" class="state-container question-container">
      <div class="question-prompt-bar">
        <div class="question-info">
          <div class="q-number">{{ currentQuestionIndex + 1 }}</div>
        </div>
        <h2 v-if="currentQuestion?.text" class="player-question-text">{{ currentQuestion.text }}</h2>
      </div>

      <div v-if="isMultiSelect" class="multi-hint-pill">
        <AppIcon class="multi-hint-icon" name="listCheck" :size="18" />
        <span>{{ $t('quiz.player.select_multiple', 'Select all that apply') }}</span>
      </div>

      <div class="answer-grid" :class="{ 'true-false-grid': isTrueFalse, 'multi-select-grid': isMultiSelect }">
         <button
            v-for="(shape, idx) in shapes"
            :key="idx"
            class="answer-btn"
            :class="[
                isTrueFalse ? (idx === 0 ? 'color-true' : 'color-false') : 'color-' + idx,
                isMultiSelect ? 'multi-btn' : '',
                { 'selected': isSelected(idx), 'dimmed': hasSelected && !isSelected(idx) && !isMultiSelect, 'has-text': currentQuestion?.answers?.[idx] }
            ]"
            @click="handleAnswerClick(idx)"
            :disabled="hasSubmitted"
         >
            <div v-if="isMultiSelect" class="ms-checkbox" :class="{ 'ms-checked': isSelected(idx) }">
              <AppIcon v-if="isSelected(idx)" name="check" :size="18" />
            </div>
            <div class="answer-btn-layout" :class="{ 'row-layout': isTrueFalse }">
               <AppIcon class="shape-icon" :name="shape" :size="28" />
               <span v-if="isTrueFalse" class="tf-label">{{ idx === 0 ? $t('quiz.player.true') : $t('quiz.player.false') }}</span>
               <span v-else-if="currentQuestion?.answers?.[idx]" class="answer-text">{{ currentQuestion.answers[idx] }}</span>
            </div>
         </button>
      </div>

      <div v-if="isMultiSelect && !hasSubmitted" class="action-bar">
          <button class="submit-btn" @click="submitMultiSelect" :disabled="selectedIndices.length === 0">
              {{ $t('quiz.player.submit_btn') }}
          </button>
      </div>
    </div>

    <div v-else-if="state === States.ANSWERED" class="state-container answered-container">
       <div class="answered-content">
          <div class="spinner"></div>
          <h2>{{ $t('quiz.player.submitted') }}</h2>
          <p>{{ answerStatus || $t('quiz.player.waiting_others') }}</p>
       </div>
    </div>

    <div v-else-if="state === States.QUESTION_ENDED" class="state-container answered-container">
       <div class="answered-content">
          <div class="spinner"></div>
          <h2>{{ $t('quiz.player.times_up', "Time's up!") }}</h2>
          <p>{{ $t('quiz.player.waiting_results', 'Waiting for results...') }}</p>
       </div>
    </div>

    <div
      v-else-if="state === States.RESULTS && isWrongPictures && wrongPictureReview"
      class="state-container wrong-picture-review-container"
    >
      <WrongPictureAnswerReview :review="wrongPictureReview" />
    </div>

    <div v-else-if="state === States.RESULTS" class="state-container result-container" :class="isCorrect ? 'bg-correct' : 'bg-wrong'">
       <div class="result-content">
          <div class="result-icon" :class="isCorrect ? 'icon-correct' : 'icon-wrong'"><AppIcon :name="isCorrect ? 'check' : 'close'" :size="52" /></div>
          <h1 class="result-title">{{ isCorrect ? $t('quiz.player.correct') : $t('quiz.player.incorrect') }}</h1>

          <div class="score-summary">
             <div class="score-delta" v-if="isCorrect">
               <span class="plus-sign">+</span>{{ currentPoints.toLocaleString() }}
             </div>
             <div class="score-delta wrong-delta" v-else>{{ $t('quiz.player.incorrect') }}</div>
             <div class="streak-badge" v-if="streak > 2">
               <AppIcon name="fire" :size="16" /> {{ $t('quiz.player.streak', { streak: streak }) }}
             </div>
          </div>

       </div>
       <div class="footer-score">
          {{ $t('quiz.player.total_score', { score: score.toLocaleString() }) }}
       </div>
    </div>

    <div v-else-if="state === States.LEADERBOARD" class="state-container player-leaderboard-container">
       <div class="player-leaderboard-content">
          <AppIcon class="leaderboard-icon" name="trophy" :size="72" />
          <h2 class="leaderboard-title">{{ $t('quiz.player.leaderboard', 'Leaderboard') }}</h2>
          <div class="rank-badge-large">
             <span class="rank-num">{{ formattedRank }}</span>
             <span class="rank-label">{{ $t('quiz.player.place') }}</span>
          </div>
          <div class="score-display">
             {{ score.toLocaleString() }} {{ $t('quiz.player.points', 'Points') }}
          </div>
       </div>
    </div>

    <div v-else-if="state === States.FINISHED" class="state-container finished-container">
       <div class="finished-content">
          <h1>{{ $t('quiz.player.quiz_over') }}</h1>
          <div class="final-rank-badge">
             <span class="rank-num">{{ formattedRank }}</span>
             <span class="rank-label">{{ $t('quiz.player.place') }}</span>
          </div>
          <p class="final-score">{{ $t('quiz.player.final_score', { score: score }) }}</p>
       </div>
       <button class="exit-btn" @click="goHome">{{ $t('quiz.player.exit_btn') }}</button>
    </div>

  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { quizWS } from '../services/websocket'
import { useQuizStateMachine } from '../composables/useQuizStateMachine'
import RangeComponent from '../components/RangeComponent.vue'
import HorizontalCarousel from '../components/HorizontalCarousel.vue'
import MapCoordinatePicker from '../components/MapCoordinatePicker.vue'
import WrongPictureAnswerReview from '../components/WrongPictureAnswerReview.vue'
import AppIcon from '../components/AppIcon.vue'
import { questionCache } from '../utils/questionCache'
import { signalQueue } from '../utils/signalQueue'
import * as appUtils from '../utils'
import { getUserName, newUUID } from '../utils'
import { getImageUrl } from '../services/media'
import { calculateTotalScore } from '../utils/wrongPicturesScoring'
import { streakAfterTimeout, streakAfterCatchup } from '../utils/streak'

const { locale } = useI18n()
const router = useRouter()
const route = useRoute()
const eventId = route.params.eventId
const moduleId = route.params.moduleId
const joinError = ref('')
const currentRunId = ref('')
const pendingAnswerId = ref(null)
const answerStatus = ref('')
const submittedGuesses = ref([])

const changeLanguage = () => {
  try { localStorage.setItem('userLanguage', locale.value) } catch {  }
}

const requestedBatchIndexes = new Set()
const questionCacheVersion = ref(0)
let cacheRunId = ''

const requestBatch = (batchIndex) => {
    if (!Number.isInteger(batchIndex) || batchIndex < 0 || requestedBatchIndexes.has(batchIndex)) return

    requestedBatchIndexes.add(batchIndex)
    quizWS.send('player:batch_request', { currentBatchIndex: batchIndex })
}

const { state, transition, canTransition, currentQuestionIndex, score, streak, States } = useQuizStateMachine({ requestBatch })

const nickname = ref(getUserName())
const joined = ref(false)
const connectionReady = ref(false)
const selectedAnswer = ref(null)
const selectedIndices = ref([])
const rangeValue = ref(50)
const hasSubmitted = ref(false)
const isCorrect = ref(false)
const currentPoints = ref(0)
const rank = ref(0)
const formattedRank = computed(() => {
    const n = Number(rank.value)
    if (!Number.isInteger(n) || n <= 0) return '—'
    if (locale.value === 'en') {
        const mod100 = n % 100
        if (mod100 >= 11 && mod100 <= 13) return `${n}th`
        const suffix = { 1: 'st', 2: 'nd', 3: 'rd' }[n % 10] || 'th'
        return `${n}${suffix}`
    }
    if (locale.value === 'ru') return `${n}-е`
    return `${n}`
})
const timeRemaining = ref(5)
const explainTimeRemaining = ref(0)
const numberValue = ref(null)

const preselectedIndex = ref(0)
const isSubmitting = ref(false)
const hasPreselection = ref(true)

const wpGuesses = ref([])
const wrongPictureReview = ref(null)
const activeMarkerIndex = ref(null)
const wpOuterContainer = ref(null)
const wpImageContainer = ref(null)
const wpContainerRect = ref(null)
const wpAspectRatio = ref(1)

let aspectLoadGeneration = 0
const loadWpAspectRatio = (question) => {
    const generation = ++aspectLoadGeneration
    wpAspectRatio.value = 1
    if (question?.type !== 'wrong_pictures' || !question?.imageId) return
    const url = getImageUrl(question.imageId)
    if (!url) return
    const img = new Image()
    img.onload = () => {
        if (generation === aspectLoadGeneration && img.naturalWidth && img.naturalHeight) {
            wpAspectRatio.value = img.naturalWidth / img.naturalHeight
        }
    }
    img.src = url
}

const createWrongPictureReview = (question, result = { totalScore: 0, scoredGuesses: [] }) => ({
    questionId: question.id,
    questionIndex: currentQuestionIndex.value,
    imageId: question.imageId,
    imageUrl: question.imageId ? getImageUrl(question.imageId) : '',
    targets: question.wrongPictureConfig?.targets || [],
    totalScore: result.totalScore,
    correctCount: result.scoredGuesses.filter((guess) => guess.isCorrect).length,
    incorrectCount: result.scoredGuesses.filter((guess) => !guess.isCorrect).length,
    guesses: result.scoredGuesses.map((guess, index) => ({
        ...guess,
        number: index + 1
    }))
})

const refreshWrongPictureReview = (question) => {
    if (!question || question.type !== 'wrong_pictures') return
    const config = question.wrongPictureConfig || { targets: [], maxPoints: 0, tolerancePercent: 0 }
    const review = calculateTotalScore(submittedGuesses.value, config.targets || [], config, wpAspectRatio.value)
    wrongPictureReview.value = createWrongPictureReview(question, { ...review, totalScore: currentPoints.value })
}

const updateWpContainerRect = () => {
}

const updateGuessPosition = (index, pos) => {
}

const submitWrongPictures = () => {
    if (hasSubmitted.value) return
    const placedGuesses = wpGuesses.value.filter(g => g.isPlaced)
    submitAnswer(placedGuesses)
}

const onCarouselSnap = (idx) => {
    preselectedIndex.value = idx
    hasPreselection.value = true
}

const confirmSelection = () => {
    if (hasSubmitted.value || isSubmitting.value || !currentQuestion.value?.imageOptions?.length || !Number.isInteger(preselectedIndex.value) || preselectedIndex.value < 0 || preselectedIndex.value >= currentQuestion.value.imageOptions.length) return
    isSubmitting.value = true

    confirmSelectionTimeout = setTimeout(() => {
        confirmSelectionTimeout = null
        if (hasSubmitted.value) {
            isSubmitting.value = false
            return
        }
        submitAnswer(preselectedIndex.value)
        isSubmitting.value = false
    }, 300)
}

const currentQuestion = computed(() => {
    questionCacheVersion.value
    return questionCache.get(currentQuestionIndex.value)
})

const isTrueFalse = computed(() => {
    return currentQuestion.value?.type === 'true_false'
})

const isMultiSelect = computed(() => {
    return currentQuestion.value?.type === 'multi_select'
})

const isRange = computed(() => {
    return currentQuestion.value?.type === 'range'
})

const isMobile = computed(() => {
    return window.innerWidth < 600
})

const isCorrectPicture = computed(() => {
    return currentQuestion.value?.type === 'correct_picture'
})

const isWrongPictures = computed(() => {
    return currentQuestion.value?.type === 'wrong_pictures'
})

const isNumber = computed(() => {
    return currentQuestion.value?.type === 'number'
})

const imageOptionUrls = computed(() => {
    if (!currentQuestion.value?.imageOptions) return []
    return currentQuestion.value.imageOptions.map(opt => ({
        url: getImageUrl(opt.imageId),
        alt: opt.label,
        id: opt.id
    }))
})

const preloadImages = (question) => {
    if (question?.type !== 'correct_picture') return
    const imageUrls = question.imageOptions?.map(opt => getImageUrl(opt.imageId)) || []
    imageUrls.forEach(url => {
        if (url) {
            const img = new Image()
            img.src = url
        }
    })
}

const hasSelected = computed(() => {
    return selectedAnswer.value !== null || selectedIndices.value.length > 0
})

const isSelected = (idx) => {
    if (isMultiSelect.value) {
        return selectedIndices.value.includes(idx)
    }
    return selectedAnswer.value === idx
}

const shapes = computed(() => {
    if (isTrueFalse.value) {
        return ['check', 'close']
    }
    return ['triangle', 'diamond', 'circle', 'square']
})

watch(currentQuestion, (question) => {
    if (!question) return

    if (question.type === 'range' && selectedAnswer.value === null) {
        rangeValue.value = question.rangeConfig?.minValue ?? 0
    }
    loadWpAspectRatio(question)
    preloadImages(question)
})

const safeAppUtil = (key) => {
    try {
        return Object.prototype.hasOwnProperty.call(appUtils, key) ? appUtils[key] : undefined
    } catch {
        return undefined
    }
}

const isQuickGameContext = computed(() => {
    if (route.query?.quick === '1') return true
    try {
        const stored = JSON.parse(sessionStorage.getItem('currentEvent') || 'null')
        return stored?.id === eventId && stored?.kind === 'quick_game'
    } catch {
        return false
    }
})

const ensureParticipantRegistered = async (displayName) => {
    const getSecret = safeAppUtil('getParticipantSecret')
    const setSecret = safeAppUtil('setParticipantSecret')
    const getUid = safeAppUtil('getUserId')
    const setUid = safeAppUtil('setUserId')
    const apiBase = safeAppUtil('API_BASE_URL')
    if (typeof getSecret !== 'function' || typeof getUid !== 'function' || typeof apiBase !== 'string') {
        return
    }
    if (getSecret(eventId)) return
    const join = (id, secret) => fetch(`${apiBase}/events/${encodeURIComponent(eventId)}/participants/join`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ userId: id, displayName, joinSecret: secret })
    })
    try {
        let uid = getUid()
        let res = await join(uid, '')
        if (res.status === 409) {
            uid = newUUID()
            res = await join(uid, '')
            if (res.ok && typeof setUid === 'function') {
                setUid(uid)
            }
        }
        if (res.ok) {
            const participant = await res.json()
            if (participant?.joinSecret && typeof setSecret === 'function') {
                setSecret(eventId, participant.joinSecret)
            }
        }
    } catch {
        // Let WebSocket join report any connectivity issue.
    }
}

const joinLobby = () => {
    const trimmed = nickname.value.trim()
    if (!trimmed) return
    const setName = safeAppUtil('setUserName')
    if (typeof setName === 'function') {
        setName(trimmed)
    }
    const getSecret = safeAppUtil('getParticipantSecret')
    if (isQuickGameContext.value && typeof getSecret === 'function' && !getSecret(eventId)) {
        joined.value = true
        void ensureParticipantRegistered(trimmed).finally(() => {
            quizWS.connect(moduleId, trimmed, false, false, eventId)
        })
        return
    }
    quizWS.connect(moduleId, trimmed, false, false, eventId)
    joined.value = true
}

const handleAnswerClick = (idx) => {
    if (hasSubmitted.value) return

    if (isMultiSelect.value) {
        const i = selectedIndices.value.indexOf(idx)
        if (i > -1) {
            selectedIndices.value.splice(i, 1)
        } else {
            selectedIndices.value.push(idx)
        }
    } else {
        submitAnswer(idx)
    }
}

const submitMultiSelect = () => {
    if (selectedIndices.value.length === 0) return
    submitAnswer(selectedIndices.value)
}

const submitRangeAnswer = () => {
  if (hasSubmitted.value) return
  selectedAnswer.value = rangeValue.value
  submitAnswer(rangeValue.value)
}

const submitNumberAnswer = () => {
  if (hasSubmitted.value || numberValue.value === null || numberValue.value === '') return
  submitAnswer(numberValue.value)
}

const submitAnswer = (answerData) => {
    if (hasSubmitted.value) return
    if (!questionCache.get(currentQuestionIndex.value)) return
    hasSubmitted.value = true
    clearInterval(timerInterval)
    transition(States.ANSWERED)

    validateAndScore(answerData)
}

const goHome = () => {
    quizWS.disconnect()
    if (isQuickGameContext.value) {
        router.push('/')
        return
    }
    router.push({ path: '/event', query: { id: eventId } })
}

let timerInterval
let explainTimerInterval
let confirmSelectionTimeout = null

const validateAndScore = (answerData) => {
    const question = questionCache.get(currentQuestionIndex.value)
    if (!question) return

    let answerPayload
    if (question.type === 'wrong_pictures') {
        const guesses = Array.isArray(answerData) ? answerData : []
        submittedGuesses.value = guesses.map(({ xPercent, yPercent }) => ({ xPercent, yPercent }))
        answerPayload = { guesses: submittedGuesses.value }
    } else if (question.type === 'multi_select') {
        answerPayload = { answerIndices: Array.isArray(answerData) ? [...answerData] : [] }
    } else if (question.type === 'range' || question.type === 'number') {
        answerPayload = { answerValue: Number(answerData) }
    } else {
        answerPayload = { answerIndex: Number(answerData) }
    }
    const submissionId = newUUID()
    pendingAnswerId.value = submissionId
    answerStatus.value = 'Waiting for confirmation…'
    signalQueue.enqueue({
        submissionId,
        runId: currentRunId.value,
        questionIndex: currentQuestionIndex.value,
        ...answerPayload,
    })
}

const startLocalTimer = (timeLimit, serverDeadline = 0, serverNow = 0) => {
    clearInterval(timerInterval)
    timeRemaining.value = timeLimit
	const offset = serverNow ? serverNow - Date.now() : 0
    const deadline = serverDeadline ? serverDeadline - offset : Date.now() + timeLimit * 1000
    timerInterval = setInterval(() => {
        timeRemaining.value = Math.max(0, Math.ceil((deadline - Date.now()) / 1000))
        if (timeRemaining.value <= 0) {
            clearInterval(timerInterval)
            autoSubmitOnTimeout()
        }
    }, 1000)
}

const autoSubmitOnTimeout = () => {
    const question = questionCache.get(currentQuestionIndex.value)
    if (
        question?.type === 'wrong_pictures' &&
        !hasSubmitted.value &&
        wpGuesses.value.some((guess) => guess.isPlaced)
    ) {
        submitWrongPictures()
        return
    }
    streak.value = streakAfterTimeout({ hasSubmitted: hasSubmitted.value, streak: streak.value })
    transition(States.QUESTION_ENDED)
}

const startExplainTimer = (timeLimit) => {
    clearInterval(explainTimerInterval)
    explainTimeRemaining.value = timeLimit
    if (timeLimit <= 0) return
    explainTimerInterval = setInterval(() => {
        explainTimeRemaining.value--
        if (explainTimeRemaining.value <= 0) {
            clearInterval(explainTimerInterval)
        }
    }, 1000)
}

onMounted(async () => {
    let hasOpenedOnce = false

    if (nickname.value) {
        joinLobby()
    }

    quizWS.on('cmd:error', (payload) => {
        if (!['join_closed', 'join_failed', 'invalid_identity', 'upgrade_required'].includes(payload?.code)) return
        joinError.value = payload.message
        clearInterval(timerInterval)
        clearInterval(explainTimerInterval)
        clearTimeout(confirmSelectionTimeout)
        quizWS.disconnect()
    })

    quizWS.on('cmd:state', (payload) => {
        const newState = payload.state
		if (newState === States.LOBBY && payload.reset === true) {
			clearInterval(timerInterval)
			clearInterval(explainTimerInterval)
			clearTimeout(confirmSelectionTimeout)
			confirmSelectionTimeout = null
			currentRunId.value = ''
			currentQuestionIndex.value = 0
			score.value = 0
			streak.value = 0
			rank.value = 0
			hasSubmitted.value = false
			pendingAnswerId.value = null
			answerStatus.value = ''
			submittedGuesses.value = []
			isCorrect.value = false
			currentPoints.value = 0
			selectedAnswer.value = null
			selectedIndices.value = []
			wpGuesses.value = []
			wrongPictureReview.value = null
			activeMarkerIndex.value = null
			questionCache.clear()
			requestedBatchIndexes.clear()
			cacheRunId = ''
			questionCacheVersion.value++
			joined.value = false
			hasOpenedOnce = false
			quizWS.disconnect()
			transition(States.LOBBY, payload, { authoritative: true })
			return
		}
		const nextRunId = typeof payload.runId === 'string' ? payload.runId : currentRunId.value
		const nextIndex = Number.isInteger(payload.currentIndex) ? payload.currentIndex : currentQuestionIndex.value
		const runChanged = nextRunId !== currentRunId.value
		const questionChanged = runChanged || nextIndex !== currentQuestionIndex.value
		if (runChanged && nextRunId && nextRunId !== cacheRunId && (currentRunId.value !== '' || cacheRunId !== '')) {
			questionCache.clear()
			requestedBatchIndexes.clear()
			cacheRunId = nextRunId
			questionCacheVersion.value++
		}
		if (newState !== States.QUESTION_ACTIVE || questionChanged) {
			clearInterval(timerInterval)
		}
		if (newState !== States.QUESTION_PRESENTING) {
			clearInterval(explainTimerInterval)
		}
		currentRunId.value = nextRunId
		currentQuestionIndex.value = nextIndex

        if (questionChanged && (newState === States.GET_READY || newState === States.QUESTION_PRESENTING || newState === States.QUESTION_ACTIVE)) {

            if (payload.currentIndex !== undefined) {
                currentQuestionIndex.value = payload.currentIndex
            }

            selectedAnswer.value = null
            selectedIndices.value = []
            const cachedQuestion = questionCache.get(currentQuestionIndex.value)
            if (cachedQuestion?.type === 'range') {
                rangeValue.value = cachedQuestion.rangeConfig?.minValue ?? 0
            }
            hasSubmitted.value = false
			pendingAnswerId.value = null
			answerStatus.value = ''
			submittedGuesses.value = []
            isCorrect.value = false
            currentPoints.value = 0

            preselectedIndex.value = 0
            isSubmitting.value = false
            clearTimeout(confirmSelectionTimeout)
            confirmSelectionTimeout = null
            hasPreselection.value = true

            wpGuesses.value = []
            wrongPictureReview.value = null
            activeMarkerIndex.value = null
            wpAspectRatio.value = 1

            const question = questionCache.get(currentQuestionIndex.value)

            if (question && question.type === 'wrong_pictures' && question.wrongPictureConfig) {
                 wpGuesses.value = []
                 setTimeout(updateWpContainerRect, 500)
            }
            if (question && question.type === 'number') {
                numberValue.value = null
            }
            if (question) {
                preloadImages(question)
            }
        }

        if (newState === States.RESULTS) {
            const question = questionCache.get(currentQuestionIndex.value)
            if (question?.type === 'wrong_pictures' && (!wrongPictureReview.value || question.wrongPictureConfig?.targets?.length)) {
                refreshWrongPictureReview(question)
            }
        }

        if (newState === States.QUESTION_ACTIVE && hasSubmitted.value && !questionChanged) return
		if (Object.values(States).includes(newState)) {
            transition(newState, payload, { authoritative: true })

            if (newState === States.QUESTION_ACTIVE) {
				 startLocalTimer(payload?.timeLimit || 20, payload?.deadline, payload?.serverNow)
            } else if (newState === States.QUESTION_PRESENTING) {
                 startExplainTimer(payload?.timeLimit || 5)
            }
        } else {
            console.warn('Invalid state transition attempted:', state.value, '->', newState)
        }
    })

    quizWS.on('data:batch', (batch) => {
        const batchRunId = typeof batch.runId === 'string' ? batch.runId : ''
        if ((batchRunId && batchRunId !== cacheRunId) || (!batchRunId && batch.startIndex === 0)) {
            questionCache.clear()
            requestedBatchIndexes.clear()
            if (batchRunId) cacheRunId = batchRunId
        }
        questionCache.addBatch(batch)
        requestedBatchIndexes.add(batch.batchIndex)
        questionCacheVersion.value++
    })

    quizWS.on('data:reveal', (payload) => {
        const question = questionCache.get(payload.questionIndex)
        if (!question) return
        Object.assign(question, payload)
		if (question.type === 'wrong_pictures' && payload.questionIndex === currentQuestionIndex.value) {
			refreshWrongPictureReview(question)
		}
        questionCacheVersion.value++
    })

	quizWS.on('answer:ack', (payload) => {
		if (payload?.submissionId !== pendingAnswerId.value || payload.questionIndex !== currentQuestionIndex.value || payload.runId !== currentRunId.value) return
		pendingAnswerId.value = null
		if (!payload.accepted) {
			answerStatus.value = `Answer rejected: ${payload.reason || 'please try again'}`
			return
		}
		answerStatus.value = 'Answer confirmed'
		currentPoints.value = payload.awarded || 0
		if (Number.isFinite(payload.total)) score.value = payload.total
		if (Number.isInteger(payload.streak)) streak.value = payload.streak
		isCorrect.value = currentPoints.value > 0
		const question = questionCache.get(currentQuestionIndex.value)
		if (question?.type === 'wrong_pictures' && (wrongPictureReview.value || state.value === States.RESULTS || question.wrongPictureConfig?.targets?.length)) {
			refreshWrongPictureReview(question)
		}
	})

    quizWS.on('sync:catchup', (payload) => {
        if (Number.isInteger(payload.currentQuestionIndex)) {
            currentQuestionIndex.value = payload.currentQuestionIndex
        }
        if (typeof payload.score === 'number') {
            score.value = payload.score
        }
        const missedQuestions = payload.missedQuestions || []
        if (missedQuestions.length > 0) {
            console.warn(`You missed ${missedQuestions.length} questions`)
            streak.value = streakAfterCatchup({ missedCount: missedQuestions.length, streak: streak.value })
        } else if (typeof payload.streak === 'number') {
            streak.value = payload.streak
        }
        const batchesNeeded = payload.batchesNeeded || []
        batchesNeeded.forEach(requestBatch)
    })

    quizWS.on('open', () => {
		connectionReady.value = true
        if (hasOpenedOnce) {
            const lastKnownQuestionIndex = questionCache.has(currentQuestionIndex.value)
                ? currentQuestionIndex.value
                : currentQuestionIndex.value - 1
            quizWS.send('player:reconnect', {
                moduleId,
                nickname: nickname.value,
                lastKnownQuestionIndex,
                lastKnownState: state.value,
            })
        }
        hasOpenedOnce = true
    })
	quizWS.on('disconnect', () => { connectionReady.value = false })

    quizWS.on('state:update', (session) => {
        const playersMap = session.Players || session.players
        if (!playersMap) return

        const players = Object.values(playersMap)
        const myId = quizWS.userId

        const me = players.find(p => p.id === myId || p.nickname === nickname.value)

        if (me) {
            score.value = me.score

            const sorted = players.sort((a, b) => b.score - a.score)
            rank.value = Number.isInteger(session.rank) && session.rank > 0
                ? session.rank : sorted.findIndex(p => p.id === me.id) + 1
        }
    })
})

onUnmounted(() => {
    aspectLoadGeneration++
    clearInterval(timerInterval)
    clearInterval(explainTimerInterval)
    clearTimeout(confirmSelectionTimeout)
    quizWS.disconnect()
    quizWS.clearHandlers()
})
</script>

<style scoped>
.connection-status {
    position: absolute;
    z-index: 30;
    top: 0;
    left: 0;
    right: 0;
    padding: 10px;
    text-align: center;
    background: #5b3300;
    color: white;
}
.quiz-player-screen {
    width: 100vw;
    height: 100vh;
    height: 100dvh;
    background-color: var(--app-bg);
    color: var(--app-ink);
    display: flex;
    flex-direction: column;
    overflow: hidden;
    position: relative;
    font-family: var(--app-font);
    box-sizing: border-box;
}

.bg-layer {
    position: absolute;
    top: 0; left: 0; right: 0; bottom: 0;
    background: var(--app-hero-bg);
    z-index: 0;
}

.language-switcher-container {
    position: absolute;
    top: 12px;
    right: 14px;
    z-index: 100;
}

.lang-select {
    background: var(--app-card);
    color: var(--app-ink);
    border: 1px solid var(--app-border-strong);
    padding: 6px 12px;
    border-radius: 999px;
    font-size: 12.5px;
    font-weight: 700;
    cursor: pointer;
    outline: none;
}
.lang-select option {
    background: var(--app-card);
    color: var(--app-ink);
}

.state-container {
    z-index: 1;
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    width: 100%;
    overflow: hidden;
    box-sizing: border-box;
    min-height: 0;
    padding-top: 56px;
}

.name-entry-container {
    justify-content: center;
    padding: 20px;
}

.logo {
    font-size: clamp(2.1rem, 6vw, 3rem);
    font-weight: 800;
    letter-spacing: -0.04em;
    margin-bottom: 28px;
    color: var(--app-ink);
}

.card {
    background: var(--app-card);
    border: 1px solid var(--app-border-strong);
    padding: 22px;
    border-radius: var(--app-radius-md);
    width: 100%;
    max-width: 400px;
    display: flex;
    flex-direction: column;
    gap: 12px;
    box-shadow: var(--app-shadow-lift);
}

.nickname-input {
    padding: 14px;
    border: 1.5px solid var(--app-border-strong);
    border-radius: var(--app-radius-sm);
    background: var(--app-surface);
    color: var(--app-ink);
    font-size: 1.1rem;
    text-align: center;
    font-weight: 700;
}

.join-btn {
    background-color: var(--app-accent);
    color: #ffffff;
    padding: 14px;
    border: none;
    border-radius: 999px;
    font-size: 1.05rem;
    font-weight: 700;
    cursor: pointer;
    box-shadow: var(--app-shadow-btn);
}
.join-btn:disabled { opacity: 0.5; }

.lobby-container {
    justify-content: center;
    text-align: center;
}

.nickname-display {
    font-size: 2.3rem;
    font-weight: 800;
    letter-spacing: -0.03em;
    color: var(--app-ink);
    margin: 16px 0;
}

.lobby-wait-msg {
    color: var(--app-muted);
    font-size: 1rem;
    font-weight: 600;
    margin-top: 8px;
}

.loader {
    width: 52px;
    height: 52px;
    border: 5px solid var(--app-border-strong);
    border-top: 5px solid var(--app-accent);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin: 24px auto;
}

@keyframes spin { 0% { transform: rotate(0deg); } 100% { transform: rotate(360deg); } }

.get-ready-container {
    justify-content: center;
    background-color: #FF3B30;
}
.ready-content h1 { font-size: 2rem; margin-bottom: 20px; }
.countdown { font-size: 5rem; font-weight: 900; }

.question-container {
    justify-content: flex-end;
    padding: 56px 16px max(env(safe-area-inset-bottom, 0px), 16px);
}

.question-prompt-bar {
    width: 100%;
    max-width: 960px;
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 16px;
    box-sizing: border-box;
    flex-shrink: 0;
    background: rgba(15, 23, 42, 0.35);
    border: 1px solid rgba(255, 255, 255, 0.16);
    border-radius: 14px;
    margin: 0 auto 10px;
}

.question-info {
    position: static;
    flex-shrink: 0;
    background: white;
    color: black;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: bold;
    z-index: 2;
}

.player-question-text {
    margin: 0;
    flex: 1;
    font-size: clamp(1rem, 2.4vw, 1.35rem);
    font-weight: 800;
    line-height: 1.3;
    color: #ffffff;
    text-align: left;
    overflow-wrap: break-word;
    max-height: 22vh;
    overflow-y: auto;
}

.multi-hint-pill {
    display: flex;
    align-items: center;
    gap: 6px;
    background: rgba(255, 214, 10, 0.18);
    border: 1.5px solid rgba(255, 214, 10, 0.55);
    color: #FFD60A;
    font-size: 0.85rem;
    font-weight: 700;
    padding: 6px 14px;
    border-radius: 20px;
    letter-spacing: 0.3px;
    margin-bottom: 4px;
    animation: pill-pulse 2.5s ease-in-out infinite;
    flex-shrink: 0;
}
.multi-hint-icon {
    font-size: 1.1rem;
    line-height: 1;
}
@keyframes pill-pulse {
    0%, 100% { box-shadow: 0 0 0 0 rgba(255, 214, 10, 0); }
    50%       { box-shadow: 0 0 10px 3px rgba(255, 214, 10, 0.25); }
}

.answer-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    width: 100%;
    max-width: 960px;
    margin: 0 auto;
    padding: 8px;
    box-sizing: border-box;
    flex: 1;
    min-height: 0;
}

.answer-btn {
    border: none;
    border-radius: 4px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 3rem;
    cursor: pointer;
    transition: transform 0.1s, box-shadow 0.1s, opacity 0.15s;
    box-shadow: 0 4px 0 rgba(0,0,0,0.2);
    min-height: 0;
    padding: 0;
    position: relative;
}

.answer-btn.multi-btn {
    border-radius: 14px;
    border: 3px solid rgba(255, 255, 255, 0.35);
    box-shadow: 0 4px 0 rgba(0,0,0,0.2), inset 0 0 0 0 transparent;
    opacity: 0.9;
    transition: border-color 0.15s, box-shadow 0.15s, opacity 0.15s, transform 0.1s;
}
.answer-btn.multi-btn.selected {
    border: 4px solid #ffffff;
    box-shadow: 0 0 0 3px rgba(255,255,255,0.65), 0 6px 16px rgba(0,0,0,0.35);
    opacity: 1;
    transform: translateY(-2px);
}

.ms-checkbox {
    position: absolute;
    top: 10px;
    right: 10px;
    width: 28px;
    height: 28px;
    border-radius: 8px;
    border: 2.5px solid #ffffff;
    background: rgba(15, 23, 42, 0.58);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    font-weight: 900;
    color: #0f172a;
    transition: background 0.15s, border-color 0.15s, box-shadow 0.15s;
    z-index: 2;
    line-height: 1;
}
.ms-checkbox.ms-checked {
    background: #ffffff;
    border-color: #ffffff;
    color: #0f172a;
    box-shadow: 0 2px 8px rgba(0,0,0,0.35);
}

.answer-btn-layout {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    box-sizing: border-box;
    padding: 10px;
    gap: 8px;
}
.answer-btn-layout.row-layout {
    flex-direction: row;
}
.answer-btn.has-text {
    font-size: 1.8rem;
}

.answer-text {
    font-size: 1.2rem;
    font-weight: 700;
    text-align: center;
    line-height: 1.2;
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
    text-overflow: ellipsis;
    word-break: break-word;
}

.answer-btn:active { transform: translateY(4px); box-shadow: none; }
.answer-btn.multi-btn.selected:active { transform: translateY(2px); }

.color-0 { background-color: #FF3B30; }
.color-1 { background-color: #0A84FF; }
.color-2 { background-color: #FFD60A; }
.color-2 .shape-icon,
.color-3 .shape-icon,
.color-2 .answer-text,
.color-3 .answer-text { color: #172033; }
.color-3 { background-color: #32D74B; }

.dimmed { opacity: 0.45; }

.true-false-grid {
    grid-template-columns: 1fr;
    flex: 1;
}

.color-true { background-color: #0A84FF; }
.color-false { background-color: #FF3B30; }

.tf-label {
    margin-left: 10px;
    font-size: 2rem;
    font-weight: 900;
}

.answered-container {
    justify-content: center;
    text-align: center;
    background-color: #0A84FF;
}

.wrong-picture-review-container {
    align-items: stretch;
    padding-right: 0;
    padding-left: 0;
    background: linear-gradient(160deg, #1d123f 0%, #27125a 52%, #140c2c 100%);
}

.result-container {
    justify-content: center;
    align-items: center;
    text-align: center;
    padding: 20px;
    gap: 0;
}
.bg-correct { background: linear-gradient(160deg, #1a5c2e 0%, #145c2e 50%, #0e3d1e 100%); }
.bg-wrong { background: linear-gradient(160deg, #5c1a1a 0%, #4a0f0f 50%, #2d0808 100%); }

.result-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 16px;
    flex: 1;
    justify-content: center;
    animation: resultReveal 0.5s cubic-bezier(0.34, 1.56, 0.64, 1) both;
}

@keyframes resultReveal {
    from { opacity: 0; transform: scale(0.7) translateY(30px); }
    to   { opacity: 1; transform: scale(1) translateY(0); }
}

.result-icon {
    font-size: 5rem;
    line-height: 1;
    filter: drop-shadow(0 4px 16px rgba(0,0,0,0.4));
    animation: iconBounce 0.6s 0.2s cubic-bezier(0.34, 1.56, 0.64, 1) both;
}
.icon-correct { animation: iconBounce 0.6s 0.2s cubic-bezier(0.34, 1.56, 0.64, 1) both; }
.icon-wrong   { animation: iconShake 0.5s 0.2s ease both; }

@keyframes iconBounce {
    from { transform: scale(0) rotate(-15deg); }
    to   { transform: scale(1) rotate(0deg); }
}
@keyframes iconShake {
    0%,100% { transform: translateX(0); }
    20% { transform: translateX(-12px); }
    40% { transform: translateX(12px); }
    60% { transform: translateX(-8px); }
    80% { transform: translateX(8px); }
}

.result-title {
    font-size: 2.2rem;
    font-weight: 900;
    letter-spacing: -0.5px;
    text-shadow: 0 2px 8px rgba(0,0,0,0.3);
    animation: fadeSlideUp 0.25s 0.05s ease both;
}

@keyframes fadeSlideUp {
    from { opacity: 0; transform: translateY(20px); }
    to   { opacity: 1; transform: translateY(0); }
}

.score-summary {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    animation: fadeSlideUp 0.25s 0.1s ease both;
}

.score-delta {
    font-size: 3.5rem;
    font-weight: 900;
    color: #FFDF00;
    text-shadow: 0 2px 16px rgba(255,220,0,0.4);
    letter-spacing: -1px;
    line-height: 1;
}
.score-delta .plus-sign {
    font-size: 2.5rem;
    margin-right: 2px;
}
.wrong-delta {
    color: rgba(255,255,255,0.3);
    font-size: 1.2rem;
    font-weight: 600;
}

.streak-badge {
    background: rgba(255,150,0,0.25);
    border: 1px solid rgba(255,150,0,0.5);
    color: #FFAA00;
    padding: 6px 16px;
    border-radius: 20px;
    font-size: 1rem;
    font-weight: 700;
    letter-spacing: 0.5px;
}

.rank-chip {
    background: rgba(255,255,255,0.1);
    border: 1px solid rgba(255,255,255,0.15);
    padding: 8px 20px;
    border-radius: 20px;
    font-size: 1rem;
    font-weight: 600;
    animation: fadeSlideUp 0.4s 0.6s ease both;
}

.footer-score {
    padding: 12px 24px;
    background: rgba(0,0,0,0.3);
    border-radius: 20px;
    font-weight: 700;
    font-size: 1.1rem;
    margin-bottom: 20px;
    animation: fadeSlideUp 0.25s 0.15s ease both;
}

@media (prefers-reduced-motion: reduce) {
    .result-content,
    .result-icon,
    .result-title,
    .score-summary,
    .footer-score {
        animation: none;
    }
}

.finished-container {
    justify-content: center;
    text-align: center;
}

.final-rank-badge {
    background: #FFD700;
    color: black;
    width: 150px;
    height: 150px;
    border-radius: 50%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    margin: 30px auto;
    box-shadow: 0 0 20px rgba(255, 215, 0, 0.5);
    animation: bounce 2s infinite;
}

@keyframes bounce {
    0%, 20%, 50%, 80%, 100% {transform: translateY(0);}
    40% {transform: translateY(-20px);}
    60% {transform: translateY(-10px);}
}

.rank-num { font-size: 3.1rem; font-weight: 900; line-height: 1; text-transform: uppercase; }
.rank-label { font-size: 1rem; font-weight: 600; text-transform: uppercase; }

.exit-btn {
    margin-top: 32px;
    background: var(--app-card);
    border: 1.5px solid var(--app-border-strong);
    color: var(--app-ink);
    padding: 12px 28px;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 700;
}

.player-leaderboard-container {
    justify-content: center;
    background: var(--app-bg);
    color: var(--app-ink);
    text-align: center;
}

.player-leaderboard-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 20px;
    animation: fadeSlideUp 0.5s ease both;
}

.leaderboard-icon {
    font-size: 5rem;
    animation: iconBounce 1s infinite alternate;
}

.leaderboard-title {
    font-size: 2rem;
    font-weight: 900;
    color: #FFDF00;
    text-shadow: 0 4px 12px rgba(255, 223, 0, 0.4);
    letter-spacing: 2px;
    text-transform: uppercase;
}

.rank-badge-large {
    background: linear-gradient(135deg, #FFD700, #FDB931);
    color: #1a1a2e;
    width: 160px;
    height: 160px;
    border-radius: 50%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    margin: 20px 0;
    box-shadow: 0 10px 30px rgba(255, 215, 0, 0.4), inset 0 -5px 15px rgba(0,0,0,0.2);
    border: 6px solid rgba(255,255,255,0.2);
    animation: popIn 0.6s cubic-bezier(0.34, 1.56, 0.64, 1) both;
}

@keyframes popIn {
    from { transform: scale(0.5); opacity: 0; }
    to { transform: scale(1); opacity: 1; }
}

.score-display {
    font-size: 1.5rem;
    font-weight: 700;
    background: rgba(0,0,0,0.3);
    padding: 12px 30px;
    border-radius: 30px;
    border: 1px solid rgba(255,255,255,0.1);
    box-shadow: 0 4px 15px rgba(0,0,0,0.2);
}

.answer-btn.selected {
    border: 8px solid white;
    transform: scale(0.98);
}

.answer-btn.dimmed {
    opacity: 0.5;
    transform: scale(0.95);
}

.checkmark-badge {
    position: absolute;
    top: 10px;
    right: 10px;
    background: white;
    color: #4cd964;
    width: 30px;
    height: 30px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 900;
}

.action-bar {
    width: 100%;
    padding: 20px;
    display: flex;
    justify-content: center;
}

.submit-btn {
    background: #FFD700;
    color: black;
    font-weight: 900;
    font-size: 1.5rem;
    padding: 15px 40px;
    border-radius: 50px;
    border: none;
    box-shadow: 0 4px 0 #b39700;
    cursor: pointer;
    transition: transform 0.1s;
}

.submit-btn:active {
    transform: translateY(4px);
    box-shadow: none;
}
.submit-btn:disabled {
    background: #ccc;
    box-shadow: none;
    cursor: not-allowed;
}

@media (max-width: 600px) {
    .answer-grid {
        grid-template-columns: 1fr;
        gap: 6px;
        padding: 6px;
    }
    .answer-btn {
        font-size: 2.5rem;
    }
    .action-bar {
        padding: 10px;
    }
}

.range-container {
  justify-content: flex-start;
  padding: 56px 16px max(env(safe-area-inset-bottom, 0px), 16px);
}

.correct-picture-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  justify-content: space-between;
  background: #1C1C1E;
}

.question-header-area {
  flex: 0 0 auto;
  padding: 12px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  z-index: 100;
  background: linear-gradient(to bottom, rgba(0,0,0,0.8), transparent);
}

.question-number-badge {
  background: rgba(255,255,255,0.2);
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 0.8rem;
  margin-bottom: 8px;
  text-transform: uppercase;
  letter-spacing: 1px;
}

.question-text {
  font-size: 1.2rem;
  text-align: center;
  margin: 0;
  line-height: 1.3;
}

.timer-bar {
  position: absolute;
  bottom: 0;
  left: 0;
  width: 100%;
  height: 4px;
  background: rgba(255,255,255,0.1);
}

.timer-progress {
  height: 100%;
  background: #32D74B;
  transition: width 0.1s linear;
}

.carousel-zone {
  flex: 1;
  overflow: hidden;
  position: relative;
  display: flex;
  align-items: center;
}

.action-area {
  flex: 0 0 auto;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 20px;
  z-index: 100;
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  background: linear-gradient(to top, rgba(0,0,0,0.8), transparent);
}

.submit-selection-btn {
  background: rgba(58, 58, 60, 0.8);
  backdrop-filter: blur(10px);
  color: #8E8E93;
  border: 1px solid rgba(255, 255, 255, 0.1);
  padding: 14px 28px;
  border-radius: 20px;
  font-size: 1.1rem;
  font-weight: 800;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  width: auto;
  min-width: 200px;
  max-width: 300px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  box-shadow: 0 8px 32px rgba(0,0,0,0.4);
}

.submit-selection-btn.active {
  background: #32D74B;
  color: white;
  box-shadow: 0 4px 20px rgba(50, 215, 75, 0.4);
  transform: translateY(-2px);
}

.submit-selection-btn:active {
  transform: translateY(1px);
}

.submit-selection-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
  transform: none;
}

.spinner-small {
  width: 20px;
  height: 20px;
  border: 2px solid rgba(255,255,255,0.3);
  border-top-color: white;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

.range-question-content {
  width: 100%;
  max-width: 600px;
  display: flex;
  flex-direction: column;
  align-items: center;
  flex: 1;
  min-height: 0;
  padding: 8px 16px 16px;
  box-sizing: border-box;
  gap: 12px;
}

.range-wrapper {
  width: 100%;
  flex: 1;
  min-height: 0;
  display: flex;
  justify-content: center;
}

.range-submit-btn {
  width: 100%;
  max-width: 320px;
  padding: 16px 0;
  background: white;
  color: #1a1a2e;
  font-size: 1.1rem;
  font-weight: 800;
  border: none;
  border-radius: 14px;
  cursor: pointer;
  letter-spacing: 0.04em;
  flex-shrink: 0;
  transition: background 0.15s, transform 0.1s;
  box-shadow: 0 4px 0 rgba(0,0,0,0.25);
}
.range-submit-btn:active {
  transform: translateY(4px);
  box-shadow: none;
}
.range-submit-btn:disabled {
  opacity: 0.5;
  cursor: default;
  transform: none;
  box-shadow: none;
}

.wrong-pictures-container {
  display: flex;
  flex-direction: column;
  height: 100vh;
  width: 100%;
  justify-content: flex-start;
  background: #000;
  overflow: hidden;
}

.wp-interactive-zone-modern {
  flex: 1;
  width: 100%;
  position: relative;
  overflow: hidden;
  background: #000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
}

.wp-image-wrapper {
  position: relative;
  max-width: 100%;
  max-height: 100%;
  display: inline-block;
  vertical-align: middle;
}

.wp-main-img {
  max-width: 100vw;
  max-height: 65vh;
  display: block;
  user-select: none;
  -webkit-user-drag: none;
}

.number-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-start;
  padding: 56px 16px max(env(safe-area-inset-bottom, 0px), 16px);
}

.number-question-content {
  width: 100%;
  max-width: 400px;
  display: flex;
  flex-direction: column;
  gap: 24px;
  align-items: center;
  margin: auto 0;
}

.number-input-wrapper {
  width: 100%;
}

.number-answer-input {
  width: 100%;
  background: var(--app-card);
  border: 1.5px solid var(--app-border-strong);
  border-radius: var(--app-radius-md);
  padding: 18px;
  color: var(--app-ink);
  font-size: 2.3rem;
  font-weight: 800;
  text-align: center;
  outline: none;
  transition: all 0.2s ease;
}

.number-answer-input:focus {
  border-color: var(--app-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 20%, transparent);
}

.number-answer-input::placeholder {
  color: var(--app-placeholder);
  opacity: 1;
  font-size: 1.2rem;
  font-weight: 500;
}

.number-answer-input::-webkit-outer-spin-button,
.number-answer-input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.number-submit-btn {
  width: 100%;
  padding: 16px;
  background: var(--app-surface);
  color: var(--app-muted);
  font-size: 1.1rem;
  font-weight: 800;
  border: 1.5px solid var(--app-border-strong);
  border-radius: 999px;
  cursor: pointer;
  transition: all 0.2s ease;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.number-submit-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.number-submit-btn.active {
  background: var(--app-accent);
  color: #ffffff;
  border-color: var(--app-accent);
  opacity: 1;
  box-shadow: var(--app-shadow-btn);
}

.number-submit-btn:active:not(:disabled) {
  transform: scale(0.98);
}

.config-note {
  font-size: 12px;
  color: #8E8E93;
  margin-top: 10px;
  text-align: center;
}
</style>
