<template>
  <div class="quiz-player-screen">
    <div class="bg-layer"></div>
	<div v-if="!connectionReady && joined" class="connection-status" role="status">{{ $t('quiz.player.reconnecting') }}</div>
    <TeamModeBanner
      :has-team="tmHasTeam"
      :team-mode-enabled="teamModeActive"
      :rights-loaded="tmRightsLoaded"
      :team-name="tmTeamName"
      :team-color="tmTeamColor"
      :is-responder="tmIsResponder"
      :responder-name="tmResponderName"
      :claiming="tmClaiming"
      :action-error="tmActionError"
      :show-release="true"
      @claim="tmClaim"
      @release="tmRelease"
    />

    <div class="language-switcher-container">
      <select :value="$i18n.locale" @change="changeLanguage" class="lang-select">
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
        <QuizPromptTimerRail
          :progress="countdown.progress.value"
          :seconds="timeRemaining"
          :is-hurry="countdown.isHurry.value"
          :is-critical="countdown.isCritical.value"
        />
      </div>

      <div class="carousel-zone">
        <HorizontalCarousel
          :images="imageOptionUrls"
          :initial-index="preselectedIndex"
          @snap="onCarouselSnap"
        />
      </div>

      <div class="action-area">
        <div v-if="teamObserverNote" class="team-observer-pill" role="status">
          {{ teamObserverNote }}
        </div>
        <button
          v-else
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
        <QuizPromptTimerRail
          :progress="countdown.progress.value"
          :seconds="timeRemaining"
          :is-hurry="countdown.isHurry.value"
          :is-critical="countdown.isCritical.value"
        />
      </div>

      <div class="wp-interactive-zone-modern" ref="wpOuterContainer">
        <MapCoordinatePicker
          v-if="currentQuestion?.imageId"
          :image-url="getImageUrl(currentQuestion.imageId)"
          :max-targets="currentQuestion?.wrongPictureConfig?.showTargetCount
            ? (currentQuestion?.wrongPictureConfig?.targetCount || 1)
            : (currentQuestion?.wrongPictureConfig?.targetCount || 1) + 3"
          :show-target-count="currentQuestion?.wrongPictureConfig?.showTargetCount"
          :initial-markers="wpDisplayedMarkers"
          :view-only="wpViewOnly"
          @update:markers="wpGuesses = $event"
        />
      </div>

      <div class="action-area">
        <div v-if="wpObserverNote" class="team-observer-pill" role="status">
          {{ wpObserverNote }}
        </div>
        <button
          v-else-if="!hasSubmitted"
          class="submit-selection-btn"
          :class="{ 'active': wpGuesses.some(g => g.isPlaced) }"
          :disabled="isSubmitting || teamBlocked || teamAnswered"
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
      <div class="question-prompt-bar has-prompt-timer">
        <QuizPromptTimerRail
          :progress="countdown.progress.value"
          :seconds="timeRemaining"
          :is-hurry="countdown.isHurry.value"
          :is-critical="countdown.isCritical.value"
        />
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

        <div v-if="teamObserverNote" class="team-observer-pill" role="status">
          {{ teamObserverNote }}
        </div>
        <button
          v-else
          class="range-submit-btn"
          :disabled="hasSubmitted || teamBlocked || teamAnswered"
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
      <div class="question-prompt-bar has-prompt-timer">
        <QuizPromptTimerRail
          :progress="countdown.progress.value"
          :seconds="timeRemaining"
          :is-hurry="countdown.isHurry.value"
          :is-critical="countdown.isCritical.value"
        />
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
            :disabled="hasSubmitted || teamBlocked || teamAnswered"
            @keyup.enter="submitNumberAnswer"
          />
        </div>

        <div v-if="teamObserverNote" class="team-observer-pill" role="status">
          {{ teamObserverNote }}
        </div>
        <button
          v-else
          class="number-submit-btn"
          :class="{ 'active': numberValue !== null && numberValue !== '' }"
          :disabled="hasSubmitted || teamBlocked || teamAnswered || numberValue === null || numberValue === ''"
          @click="submitNumberAnswer"
        >
          <AppIcon v-if="hasSubmitted" name="check" :size="18" />
          <template v-else>{{ $t('quiz.player.submit_btn') }}</template>
        </button>
      </div>
    </div>

    <div v-else-if="state === States.QUESTION_ACTIVE" class="state-container question-container">
      <div class="question-prompt-bar has-prompt-timer">
        <QuizPromptTimerRail
          :progress="countdown.progress.value"
          :seconds="timeRemaining"
          :is-hurry="countdown.isHurry.value"
          :is-critical="countdown.isCritical.value"
        />
        <div class="question-info">
          <div class="q-number">{{ currentQuestionIndex + 1 }}</div>
        </div>
        <h2 v-if="currentQuestion?.text" class="player-question-text">{{ currentQuestion.text }}</h2>
      </div>

      <div v-if="isMultiSelect && !teamObserverNote" class="multi-hint-pill">
        <AppIcon class="multi-hint-icon" name="listCheck" :size="18" />
        <span>{{ $t('quiz.player.select_multiple') }}</span>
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
            :disabled="hasSubmitted || teamBlocked || teamAnswered"
         >
            <div v-if="isMultiSelect" class="ms-checkbox" :class="{ 'ms-checked': isSelected(idx) }">
              <AppIcon v-if="isSelected(idx)" name="check" :size="18" />
            </div>
            <div class="answer-btn-layout" :class="{ 'row-layout': isTrueFalse }">
               <AppIcon class="shape-icon" :name="shape" :size="28" />
               <span v-if="isTrueFalse" class="tf-label">{{ idx === 0 ? $t('quiz.player.true') : $t('quiz.player.false') }}</span>
               <span v-else-if="currentQuestion?.answers?.[idx]" class="answer-text">{{ currentQuestion.answers[idx] }}</span>
               <span v-if="autoAdvance && hasSubmitted && isSelected(idx) && !isMultiSelect" class="mob-locked-tag">{{ $t('quiz.timer.locked_badge') }}</span>
            </div>
         </button>
      </div>

      <div v-if="teamObserverNote" class="team-observer-pill" role="status">
        {{ teamObserverNote }}
      </div>

      <div v-else-if="autoAdvance && hasSubmitted" class="mob-status-note" role="status">
        {{ answerStatus || $t('quiz.timer.locked_waiting', { sec: timeRemaining }) }}
      </div>

      <div v-if="isMultiSelect && !hasSubmitted && !teamObserverNote" class="action-bar">
          <button class="submit-btn" @click="submitMultiSelect" :disabled="selectedIndices.length === 0 || teamBlocked || teamAnswered">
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
          <h2>{{ $t('quiz.player.times_up') }}</h2>
          <p>{{ $t('quiz.player.waiting_results') }}</p>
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
          <h1 class="result-title">{{ resultHeadline }}</h1>

          <div class="score-summary">
             <div class="score-delta" v-if="isCorrect">
               <span class="plus-sign">+</span>{{ currentPoints.toLocaleString() }}
             </div>
             <div class="score-delta wrong-delta" v-else>+0</div>
             <div class="streak-badge" v-if="streak > 2">
               <AppIcon name="fire" :size="16" /> {{ $t('quiz.player.streak', { streak: streak }) }}
             </div>
          </div>

          <div v-if="autoAdvance && revealedAnswerText" class="mob-correct-answer-card">
            <span class="mob-correct-answer-card__label">{{ $t('quiz.timer.correct_answer_label') }}</span>
            <div class="mob-correct-pill">
              <AppIcon name="check" :size="16" />
              <span>{{ revealedAnswerText }}</span>
            </div>
          </div>

       </div>
       <div v-if="autoAdvance" class="mob-next-banner" role="timer">
          <div class="mob-next-banner__row">
            <span>{{ isLastQuestion ? $t('quiz.timer.final_results_label') : $t('quiz.timer.next_question_label') }}</span>
            <span>{{ $t('quiz.timer.next_in_short', { sec: revealRemainingLabel }) }}</span>
          </div>
          <div class="mob-next-banner__track">
            <div class="mob-next-banner__fill" :style="{ width: `${revealCountdown.progress.value * 100}%` }"></div>
          </div>
       </div>
       <div class="footer-score">
          {{ $t('quiz.player.total_score', { score: score.toLocaleString() }) }}
       </div>
    </div>

    <div v-else-if="state === States.LEADERBOARD" class="state-container player-leaderboard-container">
       <div class="player-leaderboard-content">
          <AppIcon class="leaderboard-icon" name="trophy" :size="72" />
          <h2 class="leaderboard-title">{{ $t('quiz.player.leaderboard') }}</h2>
          <div class="rank-badge-large">
             <span class="rank-num">{{ formattedRank }}</span>
             <span class="rank-label">{{ $t('quiz.player.place') }}</span>
          </div>
          <div class="score-display">
             {{ score.toLocaleString() }} {{ $t('quiz.player.points') }}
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
import { setLocale } from '../locale.js'
import { quizWS } from '../services/websocket'
import { useQuizStateMachine } from '../composables/useQuizStateMachine'
import RangeComponent from '../components/RangeComponent.vue'
import HorizontalCarousel from '../components/HorizontalCarousel.vue'
import MapCoordinatePicker from '../components/MapCoordinatePicker.vue'
import WrongPictureAnswerReview from '../components/WrongPictureAnswerReview.vue'
import AppIcon from '../components/AppIcon.vue'
import QuizPromptTimerRail from '../components/QuizPromptTimerRail.vue'
import TeamModeBanner from '../components/TeamModeBanner.vue'
import { useTeamModeRights } from '../composables/useTeamModeRights.js'
import { useSmoothCountdown } from '../composables/useSmoothCountdown'
import { questionCache } from '../utils/questionCache'
import { signalQueue } from '../utils/signalQueue'
import * as appUtils from '../utils'
import { getUserName, newUUID } from '../utils'
import { getImageUrl } from '../services/media'
import { calculateTotalScore } from '../utils/wrongPicturesScoring'
import { streakAfterTimeout, streakAfterCatchup } from '../utils/streak'

const { locale, t } = useI18n()
const router = useRouter()
const route = useRoute()
const eventId = route.params.eventId
const moduleId = route.params.moduleId
const joinError = ref('')
const currentRunId = ref('')
const pendingAnswerId = ref(null)
const answerStatus = ref('')
const teamSourceModuleId = ref('')
const teamRoleId = ref('')
const teamAnswered = ref(false)
const {
    hasTeam: tmHasTeam,
    teamName: tmTeamName,
    teamColor: tmTeamColor,
    isResponder: tmIsResponder,
    responderName: tmResponderName,
    claiming: tmClaiming,
    rightsLoaded: tmRightsLoaded,
    actionError: tmActionError,
    claim: tmClaim,
    release: tmRelease,
    refresh: tmRefresh,
    applyServerContext: tmApplyServerContext,
} = useTeamModeRights(eventId, teamSourceModuleId, teamRoleId, moduleId)
const teamModeActive = computed(() => Boolean(teamSourceModuleId.value))
const teamBlocked = computed(() => teamModeActive.value && (!tmRightsLoaded.value || !tmHasTeam.value || !tmIsResponder.value))
const wpViewOnly = computed(() => teamBlocked.value || hasSubmitted.value || teamAnswered.value)
const wpDisplayedMarkers = computed(() => (
    teamAnswered.value && !hasSubmitted.value && submittedGuesses.value.length > 0
        ? submittedGuesses.value.map((g) => ({ ...g, isPlaced: true }))
        : wpGuesses.value
))
const teamObserverNote = computed(() => {
    if (!teamModeActive.value) return ''
    if (tmRightsLoaded.value && !tmHasTeam.value) return t('team_mode.no_team_observer')
    if (teamAnswered.value && !hasSubmitted.value) return t('team_mode.team_answered')
    if (teamBlocked.value) {
        return tmResponderName.value
            ? t('team_mode.waiting_responder', { name: tmResponderName.value })
            : t('team_mode.role_free')
    }
    return ''
})
const wpObserverNote = computed(() => {
    if (!teamModeActive.value) return ''
    if (tmRightsLoaded.value && !tmHasTeam.value) return t('team_mode.no_team_observer')
    if (teamAnswered.value && !hasSubmitted.value) return t('team_mode.team_answered')
    if (teamBlocked.value) {
        return tmResponderName.value
            ? t('team_mode.view_zoom_hint', { name: tmResponderName.value })
            : t('team_mode.view_zoom_role_free')
    }
    return ''
})
const submittedGuesses = ref([])

const changeLanguage = (event) => {
  setLocale(event?.target?.value || locale.value)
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
const autoAdvance = ref(false)
const serverTotalQuestions = ref(0)
const numberValue = ref(null)

const countdown = useSmoothCountdown({
    onExpire: () => {
        autoSubmitOnTimeout()
    }
})
const revealCountdown = useSmoothCountdown()

watch(() => countdown.remainingSec.value, (sec) => {
    if (state.value === States.QUESTION_ACTIVE) {
        timeRemaining.value = sec
    }
})

const isLastQuestion = computed(() => (
    serverTotalQuestions.value > 0 && currentQuestionIndex.value >= serverTotalQuestions.value - 1
))
const revealRemainingLabel = computed(() => (revealCountdown.remainingMs.value / 1000).toFixed(1))
const resultHeadline = computed(() => {
    if (isCorrect.value) return t('quiz.player.correct')
    if (!hasSubmitted.value && !teamAnswered.value) return t('quiz.player.times_up')
    return t('quiz.player.incorrect')
})
const revealedAnswerText = computed(() => {
    const q = currentQuestion.value
    if (!q) return ''
    if (q.type === 'true_false') {
        return q.correctIndex === 0 ? t('quiz.player.true') : (q.correctIndex === 1 ? t('quiz.player.false') : '')
    }
    if (q.type === 'multi_select' && Array.isArray(q.correctIndices) && Array.isArray(q.answers)) {
        return q.correctIndices.map(idx => q.answers[idx]).filter(Boolean).join(', ')
    }
    if (q.type === 'number' && q.correctNumber !== undefined && q.correctNumber !== null) {
        return String(q.correctNumber)
    }
    if (q.type === 'range' && q.correctValue !== undefined && q.correctValue !== null) {
        const unit = q.rangeConfig?.unit ? ` ${q.rangeConfig.unit}` : ''
        return `${q.correctValue}${unit}`
    }
    if (q.type === 'correct_picture' && Number.isInteger(q.correctIndex)) {
        const opt = q.imageOptions?.[q.correctIndex]
        return opt?.label || t('solo.play.picture_option_number', { number: q.correctIndex + 1 })
    }
    if (Array.isArray(q.answers) && Number.isInteger(q.correctIndex) && q.answers[q.correctIndex]) {
        return q.answers[q.correctIndex]
    }
    return ''
})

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
    if (hasSubmitted.value || teamBlocked.value || teamAnswered.value) return
    const placedGuesses = wpGuesses.value.filter(g => g.isPlaced)
    submitAnswer(placedGuesses)
}

const onCarouselSnap = (idx) => {
    preselectedIndex.value = idx
    hasPreselection.value = true
}

const confirmSelection = () => {
    if (hasSubmitted.value || isSubmitting.value || teamBlocked.value || teamAnswered.value || !currentQuestion.value?.imageOptions?.length || !Number.isInteger(preselectedIndex.value) || preselectedIndex.value < 0 || preselectedIndex.value >= currentQuestion.value.imageOptions.length) return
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
    if (hasSubmitted.value || teamBlocked.value || teamAnswered.value) return

    if (isMultiSelect.value) {
        const i = selectedIndices.value.indexOf(idx)
        if (i > -1) {
            selectedIndices.value.splice(i, 1)
        } else {
            selectedIndices.value.push(idx)
        }
    } else {
        selectedAnswer.value = idx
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
    if (teamBlocked.value) {
        answerStatus.value = tmHasTeam.value ? t('team_mode.only_responder') : t('team_mode.no_team_observer')
        void tmRefresh()
        return
    }
    if (teamAnswered.value) {
        answerStatus.value = t('team_mode.team_answered')
        return
    }
    if (!questionCache.get(currentQuestionIndex.value)) return
    hasSubmitted.value = true
    if (!autoAdvance.value) {
        countdown.stop()
        transition(States.ANSWERED)
    }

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
    answerStatus.value = t('quiz.player.waiting_confirm')
    signalQueue.enqueue({
        submissionId,
        runId: currentRunId.value,
        questionIndex: currentQuestionIndex.value,
        ...answerPayload,
    })
}

const startLocalTimer = (timeLimit, serverDeadline = 0, serverNow = 0) => {
    timeRemaining.value = timeLimit
    countdown.start(timeLimit, serverDeadline, serverNow)
    timeRemaining.value = countdown.remainingSec.value
}

const autoSubmitOnTimeout = () => {
    const question = questionCache.get(currentQuestionIndex.value)
    if (
        question?.type === 'wrong_pictures' &&
        !hasSubmitted.value &&
        !teamBlocked.value &&
        !teamAnswered.value &&
        wpGuesses.value.some((guess) => guess.isPlaced)
    ) {
        submitWrongPictures()
        return
    }
    if (autoAdvance.value && hasSubmitted.value) {
        return
    }
    streak.value = streakAfterTimeout({ hasSubmitted: hasSubmitted.value || teamAnswered.value, streak: streak.value })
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
        countdown.stop()
        revealCountdown.stop()
        clearInterval(explainTimerInterval)
        clearTimeout(confirmSelectionTimeout)
        quizWS.disconnect()
    })

    quizWS.on('cmd:state', (payload) => {
        const newState = payload.state
        if (typeof payload.autoAdvance === 'boolean') {
            autoAdvance.value = payload.autoAdvance
        }
        if (typeof payload.totalQuestions === 'number' && payload.totalQuestions > 0) {
            serverTotalQuestions.value = payload.totalQuestions
        }
		if (newState === States.LOBBY && payload.reset === true) {
			const keepFinishedScreen = state.value === States.FINISHED && !isQuickGameContext.value
			countdown.stop()
			revealCountdown.stop()
			autoAdvance.value = false
			serverTotalQuestions.value = 0
			clearInterval(explainTimerInterval)
			clearTimeout(confirmSelectionTimeout)
			confirmSelectionTimeout = null
			currentRunId.value = ''
			currentQuestionIndex.value = 0
			hasSubmitted.value = false
			teamAnswered.value = false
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
			hasOpenedOnce = false
			quizWS.disconnect()
			if (keepFinishedScreen) {
				return
			}
			score.value = 0
			streak.value = 0
			rank.value = 0
			joined.value = false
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
			countdown.stop()
		}
		if (newState !== States.RESULTS) {
			revealCountdown.stop()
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
			teamAnswered.value = false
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
				 startLocalTimer(payload?.timeLimit || (autoAdvance.value ? 15 : 20), payload?.deadline, payload?.serverNow)
            } else if (newState === States.QUESTION_PRESENTING) {
                 startExplainTimer(payload?.timeLimit || 5)
            } else if (newState === States.RESULTS && autoAdvance.value) {
                 revealCountdown.start(payload?.timeLimit || 3, payload?.deadline, payload?.serverNow)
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
			if (payload.reason === 'not_responder' || payload.reason === 'no_team') {
				hasSubmitted.value = false
				answerStatus.value = payload.reason === 'no_team' ? t('team_mode.no_team_observer') : t('team_mode.only_responder')
				if (state.value === States.ANSWERED) {
					transition(States.QUESTION_ACTIVE, {}, { authoritative: true })
				}
				void tmRefresh()
			} else if (payload.reason === 'team_already_answered') {
				hasSubmitted.value = false
				teamAnswered.value = true
				answerStatus.value = t('team_mode.team_answered')
				if (state.value === States.ANSWERED) {
					transition(States.QUESTION_ACTIVE, {}, { authoritative: true })
				}
			} else if (['team_rights_unavailable', 'no_player', 'paused'].includes(payload.reason)) {
				hasSubmitted.value = false
				answerStatus.value = t('quiz.player.answer_rejected', { reason: payload.reason || t('quiz.player.answer_rejected_retry') })
				if (state.value === States.ANSWERED) {
					transition(States.QUESTION_ACTIVE, {}, { authoritative: true })
				}
				if (payload.reason === 'team_rights_unavailable') void tmRefresh()
			} else {
				answerStatus.value = t('quiz.player.answer_rejected', { reason: payload.reason || t('quiz.player.answer_rejected_retry') })
			}
			return
		}
		if (teamModeActive.value) teamAnswered.value = true
		answerStatus.value = t('quiz.player.answer_confirmed')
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
        if (payload.hasActor !== false && typeof payload.score === 'number') {
            score.value = payload.score
        }
        const missedQuestions = payload.missedQuestions || []
        if (missedQuestions.length > 0) {
            console.warn(`You missed ${missedQuestions.length} questions`)
            streak.value = streakAfterCatchup({ missedCount: missedQuestions.length, streak: streak.value })
        } else if (payload.hasActor !== false && typeof payload.streak === 'number') {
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

	quizWS.on('teams:changed', () => {
		if (teamSourceModuleId.value) void tmRefresh()
	})
	quizWS.on('participant:relinked', (payload) => {
		if (payload?.displayName) nickname.value = payload.displayName
		if (teamSourceModuleId.value) void tmRefresh()
	})

    quizWS.on('state:update', (session) => {
        if (typeof session.teamSourceModuleId === 'string') teamSourceModuleId.value = session.teamSourceModuleId
        if (typeof session.teamRoleId === 'string') teamRoleId.value = session.teamRoleId
        if (session.teamContext && typeof session.teamContext === 'object') {
            tmApplyServerContext(session.teamContext)
            teamAnswered.value = Boolean(session.teamContext.teamAnswered)
        } else if (!teamSourceModuleId.value) {
            teamAnswered.value = false
        }
        if (session.teamAnswer && session.teamAnswer.questionIndex === currentQuestionIndex.value) {
            teamAnswered.value = true
            if (Number.isFinite(session.teamAnswer.scoreEarned)) {
                currentPoints.value = session.teamAnswer.scoreEarned
                isCorrect.value = session.teamAnswer.scoreEarned > 0
            }
            if (Array.isArray(session.teamAnswer.guesses)) {
                submittedGuesses.value = session.teamAnswer.guesses.map(({ xPercent, yPercent }) => ({ xPercent, yPercent }))
                const question = questionCache.get(currentQuestionIndex.value)
                if (question?.type === 'wrong_pictures' && (state.value === States.RESULTS || wrongPictureReview.value || question.wrongPictureConfig?.targets?.length)) {
                    refreshWrongPictureReview(question)
                }
            }
        }
        if (typeof session.autoAdvance === 'boolean') {
            autoAdvance.value = session.autoAdvance
        }
        if (typeof session.totalQuestions === 'number' && session.totalQuestions > 0) {
            serverTotalQuestions.value = session.totalQuestions
        }
        const playersMap = session.Players || session.players
        if (!playersMap) return

        const players = Object.values(playersMap)
        const actorId = typeof session.actorId === 'string' && session.actorId ? session.actorId : quizWS.userId

        const me = (actorId && playersMap[actorId]) || players.find(p => p.id === actorId || (!teamModeActive.value && p.nickname === nickname.value))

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
    countdown.stop()
    revealCountdown.stop()
    clearInterval(explainTimerInterval)
    clearTimeout(confirmSelectionTimeout)
    quizWS.disconnect()
    quizWS.clearHandlers()
})
</script>

<style scoped>
.team-observer-pill {
    width: 100%;
    max-width: 520px;
    padding: 12px 18px;
    border-radius: 14px;
    background: var(--app-card, #ffffff);
    color: var(--app-ink, #14213d);
    border: 1px solid var(--app-border-strong, rgba(20, 33, 61, 0.2));
    font-weight: 700;
    font-size: 0.95rem;
    text-align: center;
    box-shadow: var(--app-shadow-soft, 0 4px 12px rgba(20, 33, 61, 0.08));
}
.connection-status {
    position: absolute;
    z-index: 30;
    top: 0;
    left: 0;
    right: 0;
    padding: max(10px, env(safe-area-inset-top, 0px)) max(16px, env(safe-area-inset-right, 0px)) 10px max(16px, env(safe-area-inset-left, 0px));
    text-align: center;
    background: var(--app-amber-bg);
    color: var(--app-amber-ink);
    border-bottom: 1px solid color-mix(in srgb, var(--app-amber-ink) 28%, transparent);
    font-size: 0.88rem;
    font-weight: 700;
}
.quiz-player-screen {
    width: 100%;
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

.quiz-player-screen :is(button, select, input, textarea):focus-visible {
    outline: 3px solid var(--app-accent);
    outline-offset: 2px;
}

.bg-layer {
    position: absolute;
    inset: 0;
    background: var(--app-hero-bg);
    z-index: 0;
}

.language-switcher-container {
    position: absolute;
    top: max(12px, env(safe-area-inset-top, 0px));
    right: max(14px, env(safe-area-inset-right, 0px));
    z-index: 100;
}

.lang-select {
    background: var(--app-card);
    color: var(--app-ink);
    border: 1px solid var(--app-border-strong);
    padding: 8px 28px 8px 14px;
    min-height: 44px;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    outline: none;
    box-shadow: var(--app-shadow-soft);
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
    margin-bottom: 24px;
    color: var(--app-ink);
}

.card {
    background: var(--app-card);
    border: 1px solid var(--app-border);
    padding: 22px;
    border-radius: var(--app-radius-lg);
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
    transition: border-color 0.15s, box-shadow 0.15s, background-color 0.15s;
}
.nickname-input:focus {
    background: var(--app-input-focus);
    border-color: var(--app-accent);
    box-shadow: 0 0 0 3px var(--app-accent-soft);
}

.join-btn {
    background-color: var(--app-accent-solid);
    color: #ffffff;
    padding: 14px;
    border: none;
    border-radius: 999px;
    font-size: 1.02rem;
    font-weight: 700;
    min-height: 48px;
    cursor: pointer;
    box-shadow: var(--app-shadow-btn);
    transition: background-color 0.15s var(--app-ease), transform 0.12s var(--app-ease);
}
.join-btn:hover:not(:disabled) { background-color: var(--app-accent-hover); }
.join-btn:active:not(:disabled) { transform: scale(0.985); }
.join-btn:disabled { opacity: 0.45; cursor: not-allowed; box-shadow: none; }

.lobby-container {
    justify-content: center;
    text-align: center;
    padding: 20px;
}

.lobby-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
}

.waiting-text {
    font-size: 1.15rem;
    font-weight: 800;
    color: var(--app-accent-deep);
    background: var(--app-accent-soft);
    border: 1px solid var(--app-accent-border);
    padding: 6px 16px;
    border-radius: 999px;
}

.nickname-display {
    font-size: 2.3rem;
    font-weight: 800;
    letter-spacing: -0.03em;
    color: var(--app-ink);
    margin: 8px 0 4px;
}

.status-msg {
    color: var(--app-muted);
    font-size: 0.98rem;
    font-weight: 600;
}

.lobby-wait-msg {
    color: var(--app-dim);
    font-size: 0.92rem;
    font-weight: 600;
    margin-top: 4px;
}

.loader,
.spinner {
    width: 48px;
    height: 48px;
    border: 4px solid var(--app-border-strong);
    border-top: 4px solid var(--app-accent);
    border-radius: 50%;
    animation: spin 0.9s linear infinite;
    margin: 20px auto;
}

@keyframes spin { 0% { transform: rotate(0deg); } 100% { transform: rotate(360deg); } }

.get-ready-container {
    justify-content: center;
    text-align: center;
    padding: 20px;
}
.ready-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
    background: var(--app-card);
    border: 1px solid var(--app-border);
    border-radius: 18px;
    padding: 36px 32px;
    min-width: min(320px, 90vw);
    box-shadow: var(--app-shadow-lift);
}
.ready-content h1 {
    font-size: 1.7rem;
    font-weight: 800;
    letter-spacing: -0.025em;
    color: var(--app-ink);
    margin: 0;
}
.explain-timer {
    font-size: 4rem;
    font-weight: 800;
    font-variant-numeric: tabular-nums;
    color: var(--app-accent);
    line-height: 1;
}
.countdown { font-size: 4.5rem; font-weight: 800; color: var(--app-accent); }

.question-container {
    justify-content: flex-start;
    padding: calc(56px + env(safe-area-inset-top, 0px)) max(16px, env(safe-area-inset-right, 0px)) max(env(safe-area-inset-bottom, 0px), 16px) max(16px, env(safe-area-inset-left, 0px));
    gap: 12px;
}

.question-prompt-bar {
    position: relative;
    overflow: hidden;
    width: 100%;
    max-width: 760px;
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 13px 15px 17px;
    box-sizing: border-box;
    flex-shrink: 0;
    background: var(--app-card);
    border: 1px solid var(--app-border);
    border-radius: var(--app-radius-lg);
    box-shadow: var(--app-shadow-soft);
    margin: 0 auto;
}

.question-prompt-bar.has-prompt-timer {
    padding-right: 76px;
}

.question-info {
    position: relative;
    flex-shrink: 0;
    background: var(--app-accent-soft);
    border: 1px solid var(--app-accent-border);
    color: var(--app-accent-deep);
    width: 36px;
    height: 36px;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 0.95rem;
    font-weight: 800;
    font-variant-numeric: tabular-nums;
    z-index: 1;
}

.player-question-text {
    position: relative;
    z-index: 1;
    margin: 0;
    flex: 1;
    font-size: clamp(1rem, 2.3vw, 1.25rem);
    font-weight: 800;
    letter-spacing: -0.015em;
    line-height: 1.35;
    color: var(--app-ink);
    text-align: left;
    overflow-wrap: break-word;
}

.multi-hint-pill {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    background: var(--app-accent-soft);
    border: 1px solid var(--app-accent-border);
    color: var(--app-accent-deep);
    font-size: 0.82rem;
    font-weight: 700;
    padding: 5px 13px;
    border-radius: 999px;
    flex-shrink: 0;
}
.multi-hint-icon {
    font-size: 1rem;
    line-height: 1;
}

.answer-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    grid-auto-rows: 1fr;
    gap: 10px;
    width: 100%;
    max-width: 760px;
    margin: 0 auto;
    padding: 4px 0;
    box-sizing: border-box;
    flex: 1;
    min-height: 0;
    align-content: start;
    overflow-y: auto;
}

.answer-btn {
    border: 1.5px solid var(--app-border);
    border-radius: var(--app-radius-lg);
    background: var(--app-card);
    color: var(--app-ink);
    display: flex;
    align-items: center;
    justify-content: flex-start;
    font-size: 1rem;
    font-weight: 700;
    cursor: pointer;
    transition: border-color 0.14s var(--app-ease), background-color 0.14s var(--app-ease), transform 0.12s var(--app-ease), box-shadow 0.14s var(--app-ease), opacity 0.15s;
    box-shadow: var(--app-shadow-soft);
    min-height: 76px;
    padding: 0;
    position: relative;
    text-align: left;
}

.answer-btn:hover:not(:disabled) {
    border-color: var(--app-accent-border);
    background: var(--app-surface);
}

.answer-btn:active:not(:disabled) {
    transform: scale(0.985);
}

.answer-btn.multi-btn {
    border-radius: var(--app-radius-lg);
    border: 1.5px solid var(--app-border);
    padding-right: 42px;
}

.answer-btn.selected,
.answer-btn.multi-btn.selected {
    background: var(--app-accent-soft);
    border: 2px solid var(--app-accent);
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 18%, transparent);
    opacity: 1;
    transform: none;
}

.answer-btn.dimmed {
    opacity: 0.52;
    transform: none;
}

.ms-checkbox {
    position: absolute;
    top: 50%;
    right: 12px;
    transform: translateY(-50%);
    width: 24px;
    height: 24px;
    border-radius: 7px;
    border: 1.5px solid var(--app-border-strong);
    background: var(--app-card);
    display: flex;
    align-items: center;
    justify-content: center;
    color: transparent;
    transition: background-color 0.14s, border-color 0.14s, color 0.14s;
    z-index: 2;
}
.ms-checkbox.ms-checked {
    background: var(--app-accent-solid);
    border-color: var(--app-accent-solid);
    color: #ffffff;
}

.answer-btn-layout {
    display: flex;
    flex-direction: row;
    align-items: center;
    justify-content: flex-start;
    width: 100%;
    height: 100%;
    box-sizing: border-box;
    padding: 14px 16px;
    gap: 12px;
}
.answer-btn-layout.row-layout {
    flex-direction: column;
    justify-content: center;
    text-align: center;
    padding: 26px 14px;
    gap: 10px;
}
.answer-btn.has-text {
    font-size: 1rem;
}

.shape-icon {
    width: 40px;
    height: 40px;
    padding: 8px;
    border-radius: 10px;
    box-sizing: border-box;
    flex-shrink: 0;
    background: var(--app-surface);
    color: var(--app-muted);
    transition: background-color 0.14s, color 0.14s;
}

.color-0 .shape-icon { background: var(--app-brick-bg); color: var(--app-brick-ink); }
.color-1 .shape-icon { background: var(--app-accent-soft); color: var(--app-accent-deep); }
.color-2 .shape-icon { background: var(--app-amber-bg); color: var(--app-amber-ink); }
.color-3 .shape-icon { background: var(--app-mint-bg); color: var(--app-mint-ink); }

.answer-btn.selected .shape-icon {
    background: var(--app-accent-solid);
    color: #ffffff;
}

.color-true .shape-icon {
    width: 52px;
    height: 52px;
    padding: 12px;
    border-radius: 14px;
    background: var(--app-mint-bg);
    color: var(--app-mint-ink);
}
.color-false .shape-icon {
    width: 52px;
    height: 52px;
    padding: 12px;
    border-radius: 14px;
    background: var(--app-rose-bg);
    color: var(--app-rose-ink);
}

.color-true.selected .shape-icon {
    background: var(--app-mint-ink);
    color: var(--app-mint-bg);
}
.color-false.selected .shape-icon {
    background: var(--app-rose-ink);
    color: var(--app-rose-bg);
}

.answer-text {
    font-size: 1rem;
    font-weight: 700;
    text-align: left;
    line-height: 1.3;
    color: var(--app-ink);
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
    text-overflow: ellipsis;
    word-break: break-word;
}

.true-false-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    flex: 0 1 auto;
    gap: 12px;
}

.tf-label {
    font-size: 1.2rem;
    font-weight: 800;
    color: var(--app-ink);
}

.answered-container {
    justify-content: center;
    text-align: center;
    padding: 20px;
}
.answered-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    background: var(--app-card);
    border: 1px solid var(--app-border);
    border-radius: 18px;
    padding: 32px 28px;
    min-width: min(320px, 90vw);
    box-shadow: var(--app-shadow-lift);
}
.answered-content h2 {
    font-size: 1.4rem;
    font-weight: 800;
    color: var(--app-ink);
    margin: 0;
}
.answered-content p {
    color: var(--app-muted);
    font-size: 0.95rem;
    font-weight: 600;
    margin: 0;
}

.wrong-picture-review-container {
    align-items: stretch;
    padding-top: calc(56px + env(safe-area-inset-top, 0px));
    padding-right: 0;
    padding-left: 0;
    background: var(--app-bg);
}

.result-container {
    justify-content: center;
    align-items: center;
    text-align: center;
    padding: 24px 20px;
    gap: 16px;
}
.bg-correct {
    background:
      radial-gradient(60% 50% at 50% 25%, color-mix(in srgb, var(--app-mint-bg) 88%, transparent) 0%, transparent 72%),
      var(--app-bg);
}
.bg-wrong {
    background:
      radial-gradient(60% 50% at 50% 25%, color-mix(in srgb, var(--app-rose-bg) 88%, transparent) 0%, transparent 72%),
      var(--app-bg);
}

.result-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 14px;
    flex: 1;
    justify-content: center;
    animation: resultReveal 0.42s var(--app-ease) both;
}

@keyframes resultReveal {
    from { opacity: 0; transform: scale(0.92) translateY(16px); }
    to   { opacity: 1; transform: scale(1) translateY(0); }
}

.result-icon {
    width: 84px;
    height: 84px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    box-shadow: var(--app-shadow-soft);
}
.icon-correct {
    background: var(--app-mint-bg);
    color: var(--app-mint-ink);
    border: 2px solid color-mix(in srgb, var(--app-mint-ink) 35%, transparent);
    animation: iconBounce 0.45s 0.1s var(--app-ease) both;
}
.icon-wrong {
    background: var(--app-rose-bg);
    color: var(--app-rose-ink);
    border: 2px solid color-mix(in srgb, var(--app-rose-ink) 35%, transparent);
    animation: iconShake 0.4s 0.1s ease both;
}

@keyframes iconBounce {
    from { transform: scale(0.7); }
    to   { transform: scale(1); }
}
@keyframes iconShake {
    0%,100% { transform: translateX(0); }
    25% { transform: translateX(-8px); }
    50% { transform: translateX(8px); }
    75% { transform: translateX(-4px); }
}

.result-title {
    font-size: 2rem;
    font-weight: 800;
    letter-spacing: -0.03em;
    color: var(--app-ink);
    animation: fadeSlideUp 0.25s 0.05s ease both;
}

@keyframes fadeSlideUp {
    from { opacity: 0; transform: translateY(14px); }
    to   { opacity: 1; transform: translateY(0); }
}

.score-summary {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    animation: fadeSlideUp 0.25s 0.1s ease both;
}

.score-delta {
    font-size: 3rem;
    font-weight: 800;
    font-variant-numeric: tabular-nums;
    color: var(--app-mint-ink);
    letter-spacing: -0.03em;
    line-height: 1;
}
.score-delta .plus-sign {
    font-size: 2.2rem;
    margin-right: 2px;
}
.wrong-delta {
    color: var(--app-rose-ink);
    font-size: 1.05rem;
    font-weight: 700;
}

.streak-badge {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    background: var(--app-amber-bg);
    border: 1px solid color-mix(in srgb, var(--app-amber-ink) 30%, transparent);
    color: var(--app-amber-ink);
    padding: 6px 14px;
    border-radius: 999px;
    font-size: 0.92rem;
    font-weight: 800;
}

.mob-locked-tag {
    margin-left: auto;
    font-size: 0.7rem;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    padding: 4px 10px;
    border-radius: 999px;
    background: var(--app-accent-solid);
    color: #ffffff;
    flex-shrink: 0;
}

.mob-status-note {
    width: 100%;
    max-width: 760px;
    margin: 0 auto;
    text-align: center;
    font-size: 0.85rem;
    font-weight: 700;
    color: var(--app-muted);
    background: var(--app-card);
    border: 1px solid var(--app-border);
    border-radius: 999px;
    padding: 8px 14px;
    box-shadow: var(--app-shadow-soft);
    font-variant-numeric: tabular-nums;
    flex-shrink: 0;
}

.mob-correct-answer-card {
    width: min(100%, 340px);
    background: var(--app-card);
    border: 1px solid var(--app-border);
    border-radius: var(--app-radius-lg);
    padding: 12px 14px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    text-align: left;
    box-shadow: var(--app-shadow-soft);
}

.mob-correct-answer-card__label {
    font-size: 0.72rem;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--app-dim);
}

.mob-correct-pill {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    border-radius: 10px;
    background: var(--app-mint-bg);
    border: 1.5px solid color-mix(in srgb, var(--app-mint-ink) 45%, transparent);
    color: var(--app-mint-ink);
    font-size: 0.96rem;
    font-weight: 800;
}

.mob-next-banner {
    width: min(100%, 340px);
    background: var(--app-card);
    border: 1px solid var(--app-border);
    border-radius: var(--app-radius-lg);
    padding: 10px 14px;
    display: flex;
    flex-direction: column;
    gap: 7px;
    box-shadow: var(--app-shadow-soft);
}

.mob-next-banner__row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 0.85rem;
    font-weight: 800;
    color: var(--app-ink);
    font-variant-numeric: tabular-nums;
}

.mob-next-banner__track {
    height: 6px;
    border-radius: 999px;
    background: var(--app-surface);
    overflow: hidden;
}

.mob-next-banner__fill {
    height: 100%;
    border-radius: 999px;
    background: var(--app-mint-ink);
    transition: width 110ms linear;
}

.footer-score {
    padding: 11px 22px;
    background: var(--app-card);
    border: 1px solid var(--app-border);
    border-radius: 999px;
    color: var(--app-ink);
    font-weight: 800;
    font-size: 1rem;
    font-variant-numeric: tabular-nums;
    margin-bottom: 16px;
    box-shadow: var(--app-shadow-soft);
    animation: fadeSlideUp 0.25s 0.15s ease both;
}

@media (pointer: coarse) {
    .lang-select {
        min-height: 44px;
    }
}

.finished-container {
    justify-content: center;
    text-align: center;
    padding: 24px 20px;
}

.finished-content h1 {
    font-size: 1.9rem;
    font-weight: 800;
    letter-spacing: -0.025em;
    color: var(--app-ink);
}

.final-rank-badge {
    background: var(--app-accent-soft);
    border: 2px solid var(--app-accent-border);
    color: var(--app-accent-deep);
    width: 148px;
    height: 148px;
    border-radius: 50%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    margin: 24px auto;
    box-shadow: var(--app-shadow-lift);
}

.final-score {
    font-size: 1.15rem;
    font-weight: 800;
    color: var(--app-muted);
    font-variant-numeric: tabular-nums;
}

.rank-num { font-size: 2.9rem; font-weight: 800; line-height: 1; font-variant-numeric: tabular-nums; }
.rank-label { font-size: 0.85rem; font-weight: 700; text-transform: uppercase; letter-spacing: 0.06em; margin-top: 4px; }

.exit-btn {
    margin-top: 28px;
    background: var(--app-card);
    border: 1.5px solid var(--app-border-strong);
    color: var(--app-ink);
    padding: 12px 28px;
    min-height: 44px;
    border-radius: 999px;
    cursor: pointer;
    font-weight: 700;
    box-shadow: var(--app-shadow-soft);
}
.exit-btn:hover { background: var(--app-surface); }

.player-leaderboard-container {
    justify-content: center;
    background: var(--app-bg);
    color: var(--app-ink);
    text-align: center;
    padding: 24px 20px;
}

.player-leaderboard-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 16px;
    animation: fadeSlideUp 0.4s ease both;
}

.leaderboard-icon {
    color: var(--app-amber-ink);
}

.leaderboard-title {
    font-size: 1.65rem;
    font-weight: 800;
    color: var(--app-ink);
    letter-spacing: -0.02em;
}

.rank-badge-large {
    background: var(--app-accent-soft);
    border: 2px solid var(--app-accent-border);
    color: var(--app-accent-deep);
    width: 152px;
    height: 152px;
    border-radius: 50%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    margin: 8px 0;
    box-shadow: var(--app-shadow-lift);
    animation: popIn 0.45s var(--app-ease) both;
}

@keyframes popIn {
    from { transform: scale(0.85); opacity: 0; }
    to { transform: scale(1); opacity: 1; }
}

.score-display {
    font-size: 1.35rem;
    font-weight: 800;
    font-variant-numeric: tabular-nums;
    background: var(--app-card);
    color: var(--app-ink);
    padding: 11px 28px;
    border-radius: 999px;
    border: 1px solid var(--app-border);
    box-shadow: var(--app-shadow-soft);
}

.action-bar {
    width: 100%;
    max-width: 760px;
    padding: 8px 0 4px;
    display: flex;
    justify-content: center;
    flex-shrink: 0;
}

.submit-btn {
    background: var(--app-accent-solid);
    color: #ffffff;
    font-weight: 800;
    font-size: 1rem;
    padding: 14px 36px;
    min-height: 48px;
    width: 100%;
    max-width: 360px;
    border-radius: 999px;
    border: none;
    box-shadow: var(--app-shadow-btn);
    cursor: pointer;
    transition: background-color 0.15s var(--app-ease), transform 0.12s var(--app-ease);
}

.submit-btn:hover:not(:disabled) {
    background: var(--app-accent-hover);
}
.submit-btn:active:not(:disabled) {
    transform: scale(0.985);
}
.submit-btn:disabled {
    background: var(--app-surface);
    color: var(--app-dim);
    border: 1px solid var(--app-border);
    box-shadow: none;
    cursor: not-allowed;
}

@media (max-width: 600px) {
    .answer-grid {
        grid-template-columns: 1fr;
        gap: 8px;
    }
    .true-false-grid {
        grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .answer-btn {
        min-height: 62px;
    }
    .action-bar {
        padding: 6px 0 2px;
    }
}

.range-container {
    justify-content: flex-start;
    padding: calc(56px + env(safe-area-inset-top, 0px)) max(16px, env(safe-area-inset-right, 0px)) max(env(safe-area-inset-bottom, 0px), 16px) max(16px, env(safe-area-inset-left, 0px));
    gap: 12px;
}

.correct-picture-container {
    display: flex;
    flex-direction: column;
    height: 100%;
    justify-content: space-between;
    background: var(--app-bg);
    padding-top: 0;
}

.question-header-area {
    flex: 0 0 auto;
    padding: calc(52px + env(safe-area-inset-top, 0px)) max(16px, env(safe-area-inset-right, 0px)) 18px max(16px, env(safe-area-inset-left, 0px));
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    position: relative;
    overflow: hidden;
    width: 100%;
    z-index: 20;
    background: var(--app-card);
    border-bottom: 1px solid var(--app-border);
    box-shadow: var(--app-shadow-soft);
}

.question-number-badge {
    position: relative;
    z-index: 1;
    background: var(--app-accent-soft);
    border: 1px solid var(--app-accent-border);
    color: var(--app-accent-deep);
    padding: 3px 11px;
    border-radius: 999px;
    font-size: 0.78rem;
    font-weight: 800;
    font-variant-numeric: tabular-nums;
}

.question-text {
    position: relative;
    z-index: 1;
    font-size: 1.12rem;
    font-weight: 800;
    letter-spacing: -0.015em;
    text-align: center;
    color: var(--app-ink);
    margin: 0;
    line-height: 1.3;
    max-width: 720px;
}

.timer-bar {
    position: absolute;
    bottom: 0;
    left: 0;
    width: 100%;
    height: 4px;
    background: var(--app-surface);
}

.timer-progress {
    height: 100%;
    background: var(--app-accent);
    transition: width 0.1s linear;
}

.carousel-zone {
    flex: 1;
    width: 100%;
    min-height: 0;
    overflow: hidden;
    position: relative;
    display: flex;
    align-items: center;
    padding: 12px 0;
}

.action-area {
    flex: 0 0 auto;
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 12px 16px max(env(safe-area-inset-bottom, 0px), 16px);
    z-index: 20;
    background: var(--app-card);
    border-top: 1px solid var(--app-border);
}

.submit-selection-btn {
    background: var(--app-surface);
    color: var(--app-muted);
    border: 1.5px solid var(--app-border-strong);
    padding: 14px 28px;
    min-height: 48px;
    border-radius: 999px;
    font-size: 1rem;
    font-weight: 800;
    transition: background-color 0.2s var(--app-ease), color 0.2s var(--app-ease), border-color 0.2s var(--app-ease), transform 0.12s;
    width: 100%;
    max-width: 340px;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
}

.submit-selection-btn.active {
    background: var(--app-accent-solid);
    border-color: var(--app-accent-solid);
    color: #ffffff;
    box-shadow: var(--app-shadow-btn);
}

.submit-selection-btn:active:not(:disabled) {
    transform: scale(0.985);
}

.submit-selection-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
    transform: none;
    box-shadow: none;
}

.spinner-small {
    width: 18px;
    height: 18px;
    border: 2px solid rgba(255,255,255,0.35);
    border-top-color: #ffffff;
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
    padding: 16px;
    background: var(--app-card);
    border: 1px solid var(--app-border);
    border-radius: var(--app-radius-lg);
    box-shadow: var(--app-shadow-soft);
    box-sizing: border-box;
    gap: 16px;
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
    max-width: 340px;
    min-height: 48px;
    padding: 14px 24px;
    background: var(--app-accent-solid);
    color: #ffffff;
    font-size: 1rem;
    font-weight: 800;
    border: none;
    border-radius: 999px;
    cursor: pointer;
    flex-shrink: 0;
    box-shadow: var(--app-shadow-btn);
    transition: background-color 0.15s, transform 0.12s;
}
.range-submit-btn:hover:not(:disabled) { background: var(--app-accent-hover); }
.range-submit-btn:active:not(:disabled) { transform: scale(0.985); }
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
    height: 100dvh;
    width: 100%;
    justify-content: space-between;
    background: var(--app-bg);
    overflow: hidden;
    padding-top: 0;
}

.wp-interactive-zone-modern {
    flex: 1;
    width: 100%;
    min-height: 0;
    position: relative;
    overflow: hidden;
    background: var(--app-surface);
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
    max-width: 100%;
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
    padding: calc(56px + env(safe-area-inset-top, 0px)) max(16px, env(safe-area-inset-right, 0px)) max(env(safe-area-inset-bottom, 0px), 16px) max(16px, env(safe-area-inset-left, 0px));
    gap: 12px;
}

.number-question-content {
    width: 100%;
    max-width: 400px;
    display: flex;
    flex-direction: column;
    gap: 16px;
    align-items: center;
    margin: auto 0;
    background: var(--app-card);
    border: 1px solid var(--app-border);
    border-radius: var(--app-radius-lg);
    padding: 24px 20px;
    box-shadow: var(--app-shadow-soft);
}

.number-input-wrapper {
    width: 100%;
}

.number-answer-input {
    width: 100%;
    background: var(--app-surface);
    border: 1.5px solid var(--app-border-strong);
    border-radius: var(--app-radius-md);
    padding: 16px;
    color: var(--app-ink);
    font-size: 2.2rem;
    font-weight: 800;
    font-variant-numeric: tabular-nums;
    text-align: center;
    outline: none;
    transition: border-color 0.15s, box-shadow 0.15s, background-color 0.15s;
}

.number-answer-input:focus {
    background: var(--app-input-focus);
    border-color: var(--app-accent);
    box-shadow: 0 0 0 3px var(--app-accent-soft);
}

.number-answer-input::placeholder {
    color: var(--app-placeholder);
    opacity: 1;
    font-size: 1.15rem;
    font-weight: 600;
}

.number-answer-input::-webkit-outer-spin-button,
.number-answer-input::-webkit-inner-spin-button {
    -webkit-appearance: none;
    margin: 0;
}

.number-submit-btn {
    width: 100%;
    min-height: 48px;
    padding: 14px;
    background: var(--app-surface);
    color: var(--app-muted);
    font-size: 1rem;
    font-weight: 800;
    border: 1.5px solid var(--app-border-strong);
    border-radius: 999px;
    cursor: pointer;
    transition: background-color 0.15s, border-color 0.15s, color 0.15s, transform 0.12s;
}

.number-submit-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
}

.number-submit-btn.active {
    background: var(--app-accent-solid);
    color: #ffffff;
    border-color: var(--app-accent-solid);
    opacity: 1;
    box-shadow: var(--app-shadow-btn);
}

.number-submit-btn:active:not(:disabled) {
    transform: scale(0.985);
}

.config-note {
    font-size: 12px;
    color: var(--app-dim);
    margin-top: 10px;
    text-align: center;
}

@media (prefers-reduced-motion: reduce) {
    .result-content,
    .result-icon,
    .result-title,
    .score-summary,
    .footer-score,
    .player-leaderboard-content,
    .rank-badge-large,
    .loader,
    .spinner,
    .spinner-small {
        animation: none;
    }
}
</style>
