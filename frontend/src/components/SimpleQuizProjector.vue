<template>
  <div v-if="visible" class="sq-projector">
    <div v-if="status === 'lobby' || status === 'inactive'" class="state-container lobby-container">
      <div class="lobby-header">
        <h1 class="game-title">{{ $t('simple_quiz.projector.join_title') }}</h1>
        <div class="pin-display">
          <span class="pin-label">{{ $t('simple_quiz.host.game_pin') }}</span>
          <span class="pin-code">{{ pin }}</span>
        </div>
      </div>
      <div class="players-area">
        <div class="players-count"><span><AppIcon name="teams" :size="18" /> {{ players }}</span></div>
      </div>
    </div>

    <div v-else-if="status === 'question_open' || status === 'answers_locked'" class="state-container question-container">
      <div class="question-header">
        <div class="timer" v-if="status === 'question_open' && deadlineLeft !== null" :class="{ 'timer-low': deadlineLeft <= 10 }">{{ deadlineLeft }}s</div>
        <div class="question-counter">{{ currentIndex + 1 }} / {{ total }}</div>
      </div>
      <div class="question-main-content">
        <div class="question-column">
          <div class="question-card" :class="{ 'has-image': !!image }">
            <div v-if="image" class="question-image-container">
              <img :src="image" class="question-image" alt="" />
              <div class="image-overlay-gradient"></div>
            </div>
            <div class="question-text-overlay">
              <h2 v-if="question?.text" class="question-text">{{ question.text }}</h2>
              <h2 v-else-if="audioClips.length" class="question-text">{{ $t('simple_quiz.audio.listen_title') }}</h2>
            </div>
          </div>
          <div v-if="audioClips.length" class="sq-projector-audio" :class="{ 'is-playing': audio.isPlaying.value }">
            <div class="sq-audio-visual" aria-hidden="true">
              <div v-if="audio.isPlaying.value" class="sq-eq-bars">
                <span></span><span></span><span></span><span></span>
              </div>
              <AppIcon v-else name="music" :size="28" />
            </div>
            <div class="sq-audio-status">
              <div class="sq-audio-status-main">{{ projectorAudioLabel }}</div>
              <div v-if="activeClipLabel" class="sq-audio-status-sub">{{ activeClipLabel }}</div>
            </div>
            <button
              v-if="audio.autoplayBlocked.value"
              type="button"
              class="sq-unlock-audio-btn"
              @click="audio.unlockAudio()"
            >
              {{ $t('simple_quiz.audio.enable_sound') }}
            </button>
          </div>
          <div v-if="revealedAnswer" class="reveal-card"><AppIcon name="check" :size="16" /> {{ revealedAnswer }}</div>
        </div>
        <div class="answers-column">
          <div class="answer-counter-widget">
            <div class="counter-value">{{ answeredCount }}</div>
            <div class="counter-label">{{ $t('simple_quiz.host.answered') }}</div>
          </div>
        </div>
      </div>
    </div>

    <div v-else-if="status === 'between_questions'" class="state-container get-ready-container">
      <div class="loading-content">
        <h1>{{ $t('simple_quiz.player.waiting_next') }}</h1>
        <div class="loader"></div>
      </div>
    </div>

    <div v-else-if="status === 'waiting_grading' || status === 'answering_finished'" class="state-container get-ready-container">
      <div class="loading-content">
        <h1>{{ $t('simple_quiz.projector.grading') }}</h1>
        <div class="loader"></div>
      </div>
    </div>

    <div v-else-if="status === 'paused'" class="state-container get-ready-container">
      <div class="loading-content">
        <h1>{{ $t('simple_quiz.host.paused') }}</h1>
        <div class="loader"></div>
      </div>
    </div>

    <div v-else-if="status === 'results_published' || status === 'completed'" class="state-container leaderboard-container">
      <div class="lb-header">
        <AppIcon class="lb-trophy" name="trophy" :size="54" />
        <h2 class="lb-title">{{ $t('simple_quiz.projector.results') }}</h2>
      </div>
      <div class="lb-list">
        <div v-for="(p, idx) in leaderboard" :key="p.playerId" class="lb-row">
          <div class="lb-rank-badge">{{ idx + 1 }}</div>
          <div class="lb-player-name">{{ p.nickname }}</div>
          <div class="lb-score-value">{{ p.totalScore }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { simpleQuizApi } from '../services/simpleQuiz'
import { getImageUrl } from '../services/media'
import { quizWS } from '../services/websocket'
import AppIcon from './AppIcon.vue'
import { useSimpleQuizAudio } from '../composables/useSimpleQuizAudio'

const { t } = useI18n()

const props = defineProps({
  eventId: { type: String, required: true },
  moduleId: { type: String, required: true },
  pin: { type: String, default: '' },
  visible: { type: Boolean, default: true }
})

const status = ref('lobby')
const currentIndex = ref(0)
const total = ref(0)
const players = ref(0)
const answeredCount = ref(0)
const question = ref(null)
const revealedAnswer = ref('')
const leaderboard = ref([])
const deadlineUnix = ref(0)
const deadlineLeft = ref(null)
const audioOutput = ref('projector')

const image = computed(() => question.value?.imageId ? getImageUrl(question.value.imageId) : null)
const audioClips = computed(() => Array.isArray(question.value?.audioClips) ? question.value.audioClips : [])
const shouldPlayOnProjector = computed(() => audioOutput.value === 'projector' || audioOutput.value === 'both')
const audio = useSimpleQuizAudio({ clips: audioClips, shouldPlay: shouldPlayOnProjector })

const activeClipLabel = computed(() => {
  const idx = audio.activeClipIndex.value
  if (idx < 0 || idx >= audioClips.value.length) return ''
  return audioClips.value[idx]?.label || ''
})

const projectorAudioLabel = computed(() => {
  const count = audioClips.value.length
  if (!count) return ''
  if (audio.isPlaying.value && audio.activeClipIndex.value >= 0) {
    return count > 1
      ? t('simple_quiz.audio.playing_of', { current: audio.activeClipIndex.value + 1, total: count })
      : t('simple_quiz.audio.playing_single')
  }
  return count > 1
    ? t('simple_quiz.audio.clips_ready', { count })
    : t('simple_quiz.audio.sound_ready')
})

let refreshSeq = 0
let unmounted = false
let poll = null
let deadlineTimer = null
let pendingAudioCommand = null

const tickDeadline = () => {
  if (!deadlineUnix.value) {
    deadlineLeft.value = null
    return
  }
  deadlineLeft.value = Math.max(0, deadlineUnix.value - Math.floor(Date.now() / 1000))
}

const refresh = async () => {
  if (!props.visible || unmounted) return
  const reqSeq = ++refreshSeq
  const activeModuleId = props.moduleId
  try {
    const s = await simpleQuizApi.state(props.eventId, activeModuleId, { view: 'projector' })
    if (unmounted || reqSeq !== refreshSeq || props.moduleId !== activeModuleId) return
    const prevStatus = status.value
    const prevIdx = currentIndex.value
    status.value = s.status || 'lobby'
    currentIndex.value = s.currentIndex || 0
    total.value = s.total || 0
    players.value = s.players || 0
    answeredCount.value = s.answeredCount || 0
    deadlineUnix.value = s.deadlineUnix || 0
    audioOutput.value = s.audioOutput || 'projector'
    tickDeadline()
    question.value = s.question || null
    revealedAnswer.value = question.value?.correctAnswer || ''
    const isAudioPhase = (st) => st === 'question_open' || st === 'answers_locked'
    if (
      prevIdx !== currentIndex.value ||
      !isAudioPhase(status.value) ||
      (prevStatus === 'question_open' && status.value === 'answers_locked')
    ) {
      audio.stop()
    }
    if (pendingAudioCommand) {
      if (
        isAudioPhase(status.value) &&
        pendingAudioCommand.questionIndex === currentIndex.value &&
        audioClips.value.length > 0
      ) {
        const cmd = pendingAudioCommand
        pendingAudioCommand = null
        audio.applyRemoteCommand(cmd)
      } else if (pendingAudioCommand.questionIndex !== currentIndex.value && !isAudioPhase(status.value)) {
        pendingAudioCommand = null
      }
    }
    if (s.status === 'results_published' || s.status === 'completed') {
      const r = await simpleQuizApi.results(props.eventId, activeModuleId, { view: 'projector' })
      if (unmounted || reqSeq !== refreshSeq || props.moduleId !== activeModuleId) return
      leaderboard.value = r.published?.players || []
    } else {
      leaderboard.value = []
    }
  } catch {  }
}

const onStateUpdate = () => refresh()
const onAudioCommand = (payload) => {
  if (!payload) return
  const isAudioPhase = status.value === 'question_open' || status.value === 'answers_locked'
  if (
    !isAudioPhase ||
    payload.questionIndex !== currentIndex.value ||
    audioClips.value.length === 0
  ) {
    pendingAudioCommand = payload.action === 'stop' ? null : { ...payload }
    if (payload.action === 'stop') audio.stop()
    return
  }
  pendingAudioCommand = null
  audio.applyRemoteCommand(payload)
}

watch(() => [props.moduleId, props.visible], () => {
  pendingAudioCommand = null
  audio.stop()
  refresh()
})

onMounted(() => {
  refresh()
  quizWS.on('simple:state', onStateUpdate)
  quizWS.on('simple:audio', onAudioCommand)
  poll = setInterval(refresh, 4000)
  deadlineTimer = setInterval(tickDeadline, 1000)
})
onUnmounted(() => {
  unmounted = true
  audio.stop()
  quizWS.off('simple:state', onStateUpdate)
  quizWS.off('simple:audio', onAudioCommand)
  if (poll) clearInterval(poll)
  if (deadlineTimer) clearInterval(deadlineTimer)
})
</script>

<style scoped>
.sq-projector { width: 100%; }
.reveal-card { background: rgba(50,215,75,0.15); border: 1px solid #32D74B; border-radius: 8px; padding: 16px; margin-top: 12px; font-weight: 800; font-size: 1.4rem; text-align: center; }
.sq-projector-audio { display: flex; align-items: center; justify-content: center; gap: 16px; margin-top: 16px; padding: 16px 24px; border-radius: 14px; background: rgba(10,132,255,0.14); border: 1px solid rgba(10,132,255,0.4); }
.sq-projector-audio.is-playing { background: rgba(10,132,255,0.26); border-color: #5ac8fa; }
.sq-audio-visual { display: flex; align-items: center; justify-content: center; width: 42px; height: 42px; color: #5ac8fa; }
.sq-eq-bars { display: flex; align-items: flex-end; gap: 4px; height: 28px; }
.sq-eq-bars span { width: 5px; border-radius: 3px; background: #5ac8fa; animation: sqEqPulse 0.75s ease-in-out infinite alternate; }
.sq-eq-bars span:nth-child(1) { height: 12px; animation-delay: 0s; }
.sq-eq-bars span:nth-child(2) { height: 26px; animation-delay: 0.15s; }
.sq-eq-bars span:nth-child(3) { height: 18px; animation-delay: 0.3s; }
.sq-eq-bars span:nth-child(4) { height: 24px; animation-delay: 0.45s; }
@keyframes sqEqPulse { from { transform: scaleY(0.35); } to { transform: scaleY(1); } }
.sq-audio-status { display: flex; flex-direction: column; gap: 4px; text-align: left; }
.sq-audio-status-main { font-size: 1.35rem; font-weight: 800; }
.sq-audio-status-sub { font-size: 1.05rem; opacity: 0.85; }
.sq-unlock-audio-btn { margin-left: auto; padding: 10px 16px; border-radius: 10px; border: none; background: #0A84FF; color: #fff; font-weight: 700; font-size: 1rem; cursor: pointer; }
</style>
