<template>
  <div v-if="visible" class="sq-projector">
    <!-- LOBBY / INACTIVE -->
    <section v-if="status === 'lobby' || status === 'inactive'" class="sq-stage sq-lobby">
      <div class="sq-lobby-grid">
        <div class="sq-lobby-copy">
          <div class="sq-kicker">
            <span class="sq-status-dot sq-dot-cobalt" aria-hidden="true"></span>
            <span>{{ quizTitle || $t('simple_quiz.player.logo') }}</span>
          </div>
          <h1 class="sq-lobby-title">{{ $t('simple_quiz.projector.join_title') }}</h1>

          <div class="sq-pin-card">
            <span class="sq-pin-label">{{ $t('simple_quiz.host.game_pin') }}</span>
            <span class="sq-pin-code">{{ pin }}</span>
          </div>

          <div class="sq-lobby-meta">
            <div class="sq-meta-pill">
              <AppIcon name="teams" :size="20" />
              <span class="sq-meta-num">{{ players }}</span>
              <span>{{ $t('simple_quiz.host.players', players) }}</span>
            </div>
            <div v-if="total > 0" class="sq-meta-pill">
              <AppIcon name="listCheck" :size="20" />
              <span class="sq-meta-num">{{ total }}</span>
            </div>
          </div>
        </div>

        <div class="sq-qr-column">
          <div class="sq-qr-frame">
            <QRCodeVue :value="joinUrl" :size="300" level="H" />
          </div>
          <div class="sq-join-url">{{ joinUrl }}</div>
        </div>
      </div>
    </section>

    <!-- QUESTION OPEN / ANSWERS LOCKED -->
    <section
      v-else-if="status === 'question_open' || status === 'answers_locked'"
      class="sq-stage sq-question-stage"
    >
      <header class="sq-header">
        <div class="sq-header-left">
          <span
            class="sq-phase-badge"
            :class="status === 'answers_locked' ? 'is-locked' : (isTimeLow ? 'is-hurry' : 'is-open')"
          >
            <AppIcon v-if="status === 'answers_locked'" name="lock" :size="16" />
            <span v-else class="sq-status-dot" :class="isTimeLow ? 'sq-dot-rose' : 'sq-dot-cobalt'" aria-hidden="true"></span>
            <span>{{ status === 'answers_locked' ? $t('simple_quiz.projector.phase_locked') : $t('simple_quiz.projector.phase_open') }}</span>
          </span>
          <span v-if="quizTitle" class="sq-header-title">{{ quizTitle }}</span>
        </div>

        <div class="sq-header-right">
          <div
            v-if="status === 'question_open' && deadlineLeft !== null"
            class="sq-timer"
            :class="{ 'is-low': isTimeLow }"
          >
            <AppIcon name="clock" :size="20" />
            <span>{{ deadlineLeft }}s</span>
          </div>
          <div v-if="showStepPips" class="sq-step-pips" aria-hidden="true">
            <span
              v-for="n in total"
              :key="n"
              class="sq-step-pip"
              :class="{
                'is-done': n - 1 < currentIndex,
                'is-current': n - 1 === currentIndex
              }"
            ></span>
          </div>
          <div class="sq-counter">{{ currentIndex + 1 }} / {{ total }}</div>
        </div>
      </header>

      <!-- FULL-STAGE REVEALED ANSWER -->
      <div v-if="revealedAnswer" class="sq-reveal-stage">
        <div class="sq-reveal-card sq-reveal-card-full">
          <div class="sq-reveal-header">
            <span class="sq-reveal-icon"><AppIcon name="check" :size="28" /></span>
            <span class="sq-reveal-label">{{ $t('simple_quiz.player.revealed_answer') }}</span>
          </div>
          <div class="sq-reveal-text" :style="{ fontSize: revealedAnswerFontSize }">
            {{ revealedAnswer }}
          </div>
          <p v-if="question?.text" class="sq-reveal-question">{{ question.text }}</p>
        </div>
      </div>

      <div v-else class="sq-main-grid">
        <div class="sq-content-col">
          <!-- QUESTION SLIDE CARD -->
          <div class="sq-question-card" :class="{ 'has-image': !!image, 'has-audio': audioClips.length > 0 }">
            <div class="sq-card-top">
              <span class="sq-q-pill">{{ $t('simple_quiz.projector.question_n', { n: currentIndex + 1 }) }}</span>
              <span v-if="questionPoints > 0" class="sq-points-pill">
                {{ $t('simple_quiz.projector.points_short', { points: questionPoints }) }}
              </span>
              <span v-if="audioClips.length > 0" class="sq-audio-count-pill">
                <AppIcon name="music" :size="15" />
                <span>{{ $t('simple_quiz.projector.sounds_count', { count: audioClips.length }) }}</span>
              </span>
            </div>

            <div v-if="image" class="sq-image-wrap">
              <img :src="image" class="sq-question-image" :alt="question?.imageAlt || ''" />
              <div class="sq-image-scrim"></div>
            </div>

            <div class="sq-question-body">
              <h2 v-if="question?.text" class="sq-question-text" :style="{ fontSize: questionFontSize }">
                {{ question.text }}
              </h2>
              <h2 v-else-if="audioClips.length" class="sq-question-text sq-listen-heading">
                {{ $t('simple_quiz.audio.listen_title') }}
              </h2>
            </div>
          </div>

          <!-- NUMBERED AUDIO TRACK STRIP (no equalizer) -->
          <div v-if="audioClips.length" class="sq-audio-panel" :class="{ 'is-playing': isAudioActive, 'is-replay': isActiveReplay }">
            <div class="sq-audio-header">
              <div class="sq-audio-status-line">
                <span class="sq-audio-status-icon" :class="{ 'is-playing': isAudioActive, 'is-replay': isActiveReplay }">
                  <AppIcon :name="isActiveReplay ? 'repeat' : (isAudioActive ? 'volume' : 'music')" :size="20" />
                </span>
                <span class="sq-audio-status-text">{{ projectorAudioLabel }}</span>
              </div>
              <button
                v-if="audio.autoplayBlocked.value && shouldPlayOnProjector"
                type="button"
                class="sq-unlock-audio-btn"
                @click="audio.unlockAudio()"
              >
                <AppIcon name="volume" :size="16" />
                <span>{{ $t('simple_quiz.audio.enable_sound') }}</span>
              </button>
            </div>

            <div class="sq-clips-grid" :style="clipsGridStyle">
              <div
                v-for="(clip, idx) in audioClips"
                :key="clipKey(clip, idx)"
                class="sq-clip-tile"
                :class="getClipTileClasses(idx)"
              >
                <div class="sq-clip-index">{{ idx + 1 }}</div>
                <div class="sq-clip-info">
                  <div class="sq-clip-title">
                    {{ clip.label || $t('simple_quiz.audio.clip_n', { n: idx + 1 }) }}
                  </div>
                  <div class="sq-clip-state">
                    <template v-if="isClipActive(idx) && isClipReplayed(idx)">
                      <AppIcon name="repeat" :size="13" />
                      <span>{{ $t('simple_quiz.projector.sound_replay') }}</span>
                    </template>
                    <template v-else-if="isClipActive(idx)">
                      <AppIcon name="volume" :size="13" />
                      <span>{{ $t('simple_quiz.projector.sound_playing') }}</span>
                    </template>
                    <template v-else-if="isClipPlayed(idx)">
                      <AppIcon name="check" :size="13" />
                      <span>{{ $t('simple_quiz.projector.sound_played') }}</span>
                    </template>
                    <template v-else>
                      <span>{{ $t('simple_quiz.projector.sound_ready_short') }}</span>
                    </template>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- RIGHT SIDEBAR -->
        <aside class="sq-side-col">
          <div class="sq-stat-card">
            <div class="sq-stat-value">{{ answeredCount }}</div>
            <div class="sq-stat-sub">
              {{ $t('simple_quiz.host.answered') }}
              <template v-if="players > 0">
                · {{ $t('simple_quiz.projector.answered_of', { total: players }) }}
              </template>
            </div>
            <div v-if="players > 0" class="sq-progress-track">
              <div class="sq-progress-fill" :style="{ width: `${answeredPercent}%` }"></div>
            </div>
          </div>

          <div
            v-if="audioClips.length && isAudioActive && displayedActiveClipIndex >= 0"
            class="sq-side-audio-card"
            :class="{ 'is-replay': isActiveReplay }"
          >
            <div class="sq-side-audio-kicker">
              <AppIcon :name="isActiveReplay ? 'repeat' : 'volume'" :size="16" />
              <span>{{ isActiveReplay ? $t('simple_quiz.projector.sound_replay') : $t('simple_quiz.projector.sound_playing') }}</span>
            </div>
            <div class="sq-side-audio-num">{{ displayedActiveClipIndex + 1 }}</div>
            <div class="sq-side-audio-total">
              {{ $t('simple_quiz.projector.answered_of', { total: audioClips.length }) }}
            </div>
          </div>

          <div class="sq-hint-card" :class="{ 'is-locked': status === 'answers_locked' }">
            <AppIcon :name="status === 'answers_locked' ? 'lock' : 'info'" :size="18" />
            <span>{{ status === 'answers_locked' ? $t('simple_quiz.projector.locked_hint') : $t('simple_quiz.projector.open_hint') }}</span>
          </div>
        </aside>
      </div>
    </section>

    <!-- BETWEEN QUESTIONS -->
    <section v-else-if="status === 'between_questions'" class="sq-stage sq-center-stage">
      <div class="sq-status-card">
        <span class="sq-phase-badge is-open">
          <span class="sq-status-dot sq-dot-cobalt" aria-hidden="true"></span>
          <span>{{ $t('simple_quiz.projector.phase_between') }}</span>
        </span>
        <h1 class="sq-center-title">{{ $t('simple_quiz.player.waiting_next') }}</h1>
        <p v-if="quizTitle" class="sq-center-subtitle">{{ quizTitle }}</p>
        <div v-if="showStepPips" class="sq-step-pips sq-step-pips-lg" aria-hidden="true">
          <span
            v-for="n in total"
            :key="n"
            class="sq-step-pip"
            :class="{
              'is-done': n - 1 <= currentIndex,
              'is-current': n - 1 === currentIndex + 1
            }"
          ></span>
        </div>
        <div class="sq-center-meta">
          <span>{{ Math.min(currentIndex + 1, total) }} / {{ total }}</span>
          <span v-if="players > 0">· {{ players }} {{ $t('simple_quiz.host.players', players) }}</span>
        </div>
      </div>
    </section>

    <!-- WAITING FOR GRADING / ANSWERING FINISHED -->
    <section
      v-else-if="status === 'waiting_grading' || status === 'answering_finished'"
      class="sq-stage sq-center-stage"
    >
      <div class="sq-status-card">
        <span class="sq-phase-badge is-grading">
          <AppIcon name="clipboard" :size="16" />
          <span>{{ $t('simple_quiz.projector.phase_grading') }}</span>
        </span>
        <h1 class="sq-center-title">{{ $t('simple_quiz.projector.grading') }}</h1>
        <p class="sq-center-subtitle">{{ $t('simple_quiz.projector.grading_subtitle') }}</p>

        <div v-if="gradingTotals.received > 0" class="sq-grading-box">
          <div class="sq-grading-label">
            {{ $t('simple_quiz.projector.grading_progress_label', gradingTotals) }}
          </div>
          <div class="sq-progress-track sq-progress-track-lg">
            <div class="sq-progress-fill sq-fill-violet" :style="{ width: `${gradingPercent}%` }"></div>
          </div>
          <div v-if="progress.length" class="sq-grading-pills">
            <span
              v-for="p in progress"
              :key="p.questionIndex"
              class="sq-grading-pill"
              :class="{ 'is-done': p.received > 0 && p.graded >= p.received }"
            >
              <span>Q{{ p.questionIndex + 1 }}</span>
              <AppIcon v-if="p.received > 0 && p.graded >= p.received" name="check" :size="13" />
              <span v-else>{{ p.graded }}/{{ p.received }}</span>
            </span>
          </div>
        </div>
      </div>
    </section>

    <!-- PAUSED -->
    <section v-else-if="status === 'paused'" class="sq-stage sq-center-stage">
      <div class="sq-status-card sq-status-card-amber">
        <span class="sq-phase-badge is-paused">
          <AppIcon name="pause" :size="16" />
          <span>{{ $t('simple_quiz.projector.phase_paused') }}</span>
        </span>
        <h1 class="sq-center-title">{{ $t('simple_quiz.host.paused') }}</h1>
        <p class="sq-center-subtitle">{{ $t('simple_quiz.projector.paused_subtitle') }}</p>
      </div>
    </section>

    <!-- RESULTS / COMPLETED -->
    <section
      v-else-if="status === 'results_published' || status === 'completed'"
      class="sq-stage sq-results-stage"
    >
      <header class="sq-results-header">
        <span class="sq-phase-badge is-results">
          <AppIcon name="trophy" :size="16" />
          <span>{{ $t('simple_quiz.projector.phase_results') }}</span>
        </span>
        <h1 class="sq-results-title">{{ $t('simple_quiz.projector.results') }}</h1>
        <p v-if="quizTitle" class="sq-results-subtitle">{{ quizTitle }}</p>
      </header>

      <div v-if="leaderboard.length >= 3" class="sq-podium">
        <div class="sq-podium-slot sq-podium-2">
          <div class="sq-podium-medal"><AppIcon name="medal" :size="28" /></div>
          <div class="sq-podium-name">{{ leaderboard[1].nickname }}</div>
          <div class="sq-podium-score">{{ leaderboard[1].totalScore }}</div>
          <div class="sq-podium-bar">2</div>
        </div>
        <div class="sq-podium-slot sq-podium-1">
          <div class="sq-podium-crown"><AppIcon name="crown" :size="30" /></div>
          <div class="sq-podium-name">{{ leaderboard[0].nickname }}</div>
          <div class="sq-podium-score">{{ leaderboard[0].totalScore }}</div>
          <div class="sq-podium-bar">1</div>
        </div>
        <div class="sq-podium-slot sq-podium-3">
          <div class="sq-podium-medal"><AppIcon name="medal" :size="28" /></div>
          <div class="sq-podium-name">{{ leaderboard[2].nickname }}</div>
          <div class="sq-podium-score">{{ leaderboard[2].totalScore }}</div>
          <div class="sq-podium-bar">3</div>
        </div>
      </div>

      <div class="sq-lb-list">
        <div
          v-for="(p, idx) in remainingLeaderboard"
          :key="p.playerId"
          class="sq-lb-row"
        >
          <div class="sq-lb-rank">{{ leaderboardOffset + idx + 1 }}</div>
          <div class="sq-lb-name">{{ p.nickname }}</div>
          <div class="sq-lb-bar-wrap">
            <div class="sq-lb-bar" :style="{ width: `${getScoreWidth(p.totalScore)}%` }"></div>
          </div>
          <div class="sq-lb-score">{{ p.totalScore }}</div>
        </div>
      </div>
    </section>

    <!-- UNKNOWN STATUS FALLBACK -->
    <section v-else class="sq-stage sq-center-stage">
      <div class="sq-status-card">
        <span class="sq-phase-badge is-open">
          <span class="sq-status-dot sq-dot-cobalt" aria-hidden="true"></span>
          <span>{{ quizTitle || $t('simple_quiz.player.logo') }}</span>
        </span>
        <h1 class="sq-center-title">{{ $t('simple_quiz.player.waiting_next') }}</h1>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCodeVue from 'qrcode.vue'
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

const quizTitle = ref('')
const status = ref('lobby')
const currentIndex = ref(0)
const total = ref(0)
const players = ref(0)
const answeredCount = ref(0)
const question = ref(null)
const revealedAnswer = ref('')
const leaderboard = ref([])
const progress = ref([])
const deadlineUnix = ref(0)
const deadlineLeft = ref(null)
const audioOutput = ref('projector')
const autoPlayAudio = ref(false)
let hasLoadedInitialState = false
let lastAutoPlay = { questionIndex: -1, at: 0, consumed: false }

// Visual playback & replay tracking (works for both projector-audio and admin-only audio)
const playedClips = ref(new Set())
const replayedClipIndex = ref(-1)
const sequenceReplay = ref(false)
const replayPulseKey = ref(0)
const remoteActiveClipIndex = ref(-1)
const remoteIsPlaying = ref(false)
const PENDING_AUDIO_TTL_MS = 5000

const joinUrl = computed(() => {
  const origin = typeof window !== 'undefined' ? window.location.origin : ''
  return `${origin}/?pin=${encodeURIComponent(props.pin || props.eventId)}`
})

const image = computed(() => (question.value?.imageId ? getImageUrl(question.value.imageId) : null))
const audioClips = computed(() => (Array.isArray(question.value?.audioClips) ? question.value.audioClips : []))
const shouldPlayOnProjector = computed(() => audioOutput.value === 'projector' || audioOutput.value === 'both')
const audio = useSimpleQuizAudio({ clips: audioClips, shouldPlay: shouldPlayOnProjector })

const displayedActiveClipIndex = computed(() => {
  if (shouldPlayOnProjector.value) return audio.activeClipIndex.value
  return remoteActiveClipIndex.value
})

const isAudioActive = computed(() => {
  if (shouldPlayOnProjector.value) return audio.isPlaying.value
  return remoteIsPlaying.value
})

const isActiveReplay = computed(
  () => isAudioActive.value && displayedActiveClipIndex.value >= 0 && replayedClipIndex.value === displayedActiveClipIndex.value
)

const isTimeLow = computed(() => status.value === 'question_open' && deadlineLeft.value !== null && deadlineLeft.value <= 10)
const showStepPips = computed(() => total.value > 0 && total.value <= 20)
const questionPoints = computed(() => Number(question.value?.points) || 0)

const answeredPercent = computed(() => {
  if (!players.value || players.value <= 0) return 0
  return Math.min(100, Math.round((answeredCount.value / players.value) * 100))
})

const questionFontSize = computed(() => {
  const len = (question.value?.text || '').length
  if (image.value) {
    if (len > 140) return 'clamp(1.35rem, 2vw, 2.2rem)'
    if (len > 80) return 'clamp(1.6rem, 2.5vw, 2.8rem)'
    return 'clamp(1.9rem, 3vw, 3.4rem)'
  }
  if (audioClips.value.length > 0) {
    if (len > 140) return 'clamp(1.5rem, 2.2vw, 2.5rem)'
    if (len > 80) return 'clamp(1.85rem, 2.8vw, 3.2rem)'
    return 'clamp(2.2rem, 3.5vw, 4rem)'
  }
  if (len > 180) return 'clamp(1.6rem, 2.4vw, 2.6rem)'
  if (len > 100) return 'clamp(2rem, 3vw, 3.4rem)'
  if (len > 50) return 'clamp(2.4rem, 3.8vw, 4.2rem)'
  return 'clamp(2.8rem, 4.4vw, 4.8rem)'
})

const revealedAnswerFontSize = computed(() => {
  const len = (revealedAnswer.value || '').length
  if (len > 140) return 'clamp(2.1rem, 3.4vw, 4.2rem)'
  if (len > 90) return 'clamp(2.6rem, 4.3vw, 5.2rem)'
  if (len > 55) return 'clamp(3.2rem, 5.2vw, 6.2rem)'
  if (len > 30) return 'clamp(3.8rem, 6.2vw, 7.2rem)'
  return 'clamp(4.6rem, 7.4vw, 8.6rem)'
})

const clipsGridStyle = computed(() => {
  const count = audioClips.value.length
  const cols = count <= 1 ? 1 : count <= 4 ? count : Math.min(4, Math.ceil(count / 2))
  return { '--sq-clips-cols': String(cols) }
})

const gradingTotals = computed(() => {
  return progress.value.reduce(
    (acc, item) => {
      acc.received += Number(item?.received) || 0
      acc.graded += Number(item?.graded) || 0
      return acc
    },
    { received: 0, graded: 0 }
  )
})

const gradingPercent = computed(() => {
  if (!gradingTotals.value.received) return 0
  return Math.min(100, Math.round((gradingTotals.value.graded / gradingTotals.value.received) * 100))
})

const leaderboardOffset = computed(() => (leaderboard.value.length >= 3 ? 3 : 0))
const remainingLeaderboard = computed(() => leaderboard.value.slice(leaderboardOffset.value))
const maxScore = computed(() => Math.max(1, ...leaderboard.value.map((p) => Number(p?.totalScore) || 0)))
const getScoreWidth = (score) => Math.max(0, Math.min(100, Math.round(((Number(score) || 0) / maxScore.value) * 100)))

const projectorAudioLabel = computed(() => {
  const count = audioClips.value.length
  if (!count) return ''
  const activeIdx = displayedActiveClipIndex.value
  if (isAudioActive.value && activeIdx >= 0) {
    if (replayedClipIndex.value === activeIdx) {
      return count > 1
        ? t('simple_quiz.projector.playing_replay_of', { current: activeIdx + 1, total: count })
        : t('simple_quiz.projector.playing_replay_single')
    }
    return count > 1
      ? t('simple_quiz.audio.playing_of', { current: activeIdx + 1, total: count })
      : t('simple_quiz.audio.playing_single')
  }
  return count > 1
    ? t('simple_quiz.audio.clips_ready', { count })
    : t('simple_quiz.audio.sound_ready')
})

const clipKey = (clip, idx) => `${clip?.id || clip?.mediaId || idx}-${replayPulseKey.value && isClipActive(idx) ? replayPulseKey.value : 'base'}`
const isClipActive = (idx) => isAudioActive.value && displayedActiveClipIndex.value === idx
const isClipReplayed = (idx) => replayedClipIndex.value === idx
const isClipPlayed = (idx) => playedClips.value.has(idx)

const getClipTileClasses = (idx) => ({
  'is-active': isClipActive(idx),
  'is-replay': isClipActive(idx) && isClipReplayed(idx),
  'is-played': !isClipActive(idx) && isClipPlayed(idx)
})

const markClipPlayed = (idx) => {
  if (idx < 0) return
  if (!playedClips.value.has(idx)) {
    const next = new Set(playedClips.value)
    next.add(idx)
    playedClips.value = next
  }
}

const resetAudioVisualState = () => {
  playedClips.value = new Set()
  lastWatchedLocalClip = -1
  replayedClipIndex.value = -1
  sequenceReplay.value = false
  remoteActiveClipIndex.value = -1
  remoteIsPlaying.value = false
  lastAutoPlay = { questionIndex: -1, at: 0, consumed: false }
}

let lastWatchedLocalClip = -1

// Track sequential clip progression when projector plays audio directly
watch(
  () => [audio.activeClipIndex.value, audio.isPlaying.value],
  ([idx, playing]) => {
    if (!shouldPlayOnProjector.value) return
    if (playing && idx >= 0) {
      if (idx === lastWatchedLocalClip) return
      lastWatchedLocalClip = idx
      if (sequenceReplay.value || playedClips.value.has(idx)) {
        replayedClipIndex.value = idx
        replayPulseKey.value++
      }
      markClipPlayed(idx)
    } else if (!playing && !audio.autoplayBlocked.value) {
      lastWatchedLocalClip = -1
      replayedClipIndex.value = -1
      sequenceReplay.value = false
    }
  }
)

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

const applyAudioCommandVisuals = (cmd) => {
  if (!cmd || typeof cmd !== 'object') return
  const action = cmd.action
  const rawIdx = Number.isInteger(cmd.clipIndex) ? cmd.clipIndex : 0
  const maxIdx = audioClips.value.length - 1

  if (action === 'stop' || action === 'pause') {
    remoteIsPlaying.value = false
    if (action === 'stop') {
      remoteActiveClipIndex.value = -1
      replayedClipIndex.value = -1
      sequenceReplay.value = false
    }
    return
  }

  if (action === 'play' || action === 'play_all') {
    if (maxIdx < 0 || rawIdx < 0 || rawIdx > maxIdx) return
    const idx = rawIdx
    if (action === 'play_all' && rawIdx === 0) {
      sequenceReplay.value = playedClips.value.size > 0
    } else if (action === 'play') {
      sequenceReplay.value = false
    }
    const isRepeat = (action === 'play_all' && sequenceReplay.value) || playedClips.value.has(idx)
    replayedClipIndex.value = isRepeat ? idx : -1
    if (isRepeat) replayPulseKey.value++
    lastWatchedLocalClip = idx
    markClipPlayed(idx)
    remoteActiveClipIndex.value = idx
    remoteIsPlaying.value = true
  }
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
    quizTitle.value = s.title || ''
    status.value = s.status || 'lobby'
    currentIndex.value = s.currentIndex || 0
    total.value = s.total || 0
    players.value = s.players || 0
    answeredCount.value = s.answeredCount || 0
    progress.value = Array.isArray(s.progress) ? s.progress : []
    deadlineUnix.value = s.deadlineUnix || 0
    audioOutput.value = s.audioOutput || 'projector'
    autoPlayAudio.value = Boolean(s.autoPlayAudio)
    tickDeadline()
    question.value = s.question || null
    revealedAnswer.value = question.value?.correctAnswer || ''
    const isAudioPhase = (st) => st === 'question_open' || st === 'answers_locked'
    const lockedJustNow = prevStatus === 'question_open' && status.value === 'answers_locked'
    const enteredQuestionOpen =
      hasLoadedInitialState &&
      status.value === 'question_open' &&
      prevStatus !== 'paused' &&
      (prevStatus !== 'question_open' || prevIdx !== currentIndex.value)
    hasLoadedInitialState = true
    if (prevIdx !== currentIndex.value || (!isAudioPhase(status.value) && status.value !== 'paused')) {
      audio.stop()
      resetAudioVisualState()
    } else if (lockedJustNow || status.value === 'paused') {
      audio.stop()
      remoteIsPlaying.value = false
      remoteActiveClipIndex.value = -1
      replayedClipIndex.value = -1
      sequenceReplay.value = false
    }
    let handledPendingAudio = false
    if (pendingAudioCommand) {
      const expired = Date.now() - (pendingAudioCommand.receivedAt || 0) > PENDING_AUDIO_TTL_MS
      if (expired || lockedJustNow) {
        pendingAudioCommand = null
      } else if (
        status.value === 'question_open' &&
        pendingAudioCommand.questionIndex === currentIndex.value &&
        audioClips.value.length > 0
      ) {
        const cmd = pendingAudioCommand
        pendingAudioCommand = null
        handledPendingAudio = true
        applyAudioCommandVisuals(cmd)
        if (shouldPlayOnProjector.value) audio.applyRemoteCommand(cmd)
      } else if (pendingAudioCommand.questionIndex !== currentIndex.value && !isAudioPhase(status.value)) {
        pendingAudioCommand = null
      }
    }
    if (
      !handledPendingAudio &&
      enteredQuestionOpen &&
      autoPlayAudio.value &&
      shouldPlayOnProjector.value &&
      audioClips.value.length > 0
    ) {
      lastAutoPlay = { questionIndex: currentIndex.value, at: Date.now(), consumed: false }
      audio.playAll(0)
    }
    if (s.status === 'results_published' || s.status === 'completed') {
      const r = await simpleQuizApi.results(props.eventId, activeModuleId, { view: 'projector' })
      if (unmounted || reqSeq !== refreshSeq || props.moduleId !== activeModuleId) return
      // In team mode teams are the actors on the podium, not the
      // individual responders who submitted their answers.
      leaderboard.value = Array.isArray(r.teams) && r.teams.length
        ? r.teams.map(team => ({ playerId: team.teamId, nickname: team.nickname || team.teamId, totalScore: team.totalScore }))
        : r.published?.players || []
    } else {
      leaderboard.value = []
    }
  } catch { }
}

const onStateUpdate = () => refresh()
const onAudioCommand = (payload) => {
  if (!payload || !props.visible || unmounted) return
  const isAudioPhase = status.value === 'question_open' || status.value === 'answers_locked'
  if (
    !isAudioPhase ||
    payload.questionIndex !== currentIndex.value ||
    audioClips.value.length === 0
  ) {
    pendingAudioCommand = payload.action === 'stop' ? null : { ...payload, receivedAt: Date.now() }
    if (payload.action === 'stop') {
      audio.stop()
      remoteIsPlaying.value = false
      remoteActiveClipIndex.value = -1
      replayedClipIndex.value = -1
      sequenceReplay.value = false
    }
    return
  }
  pendingAudioCommand = null
  if (payload.action === 'stop' || payload.action === 'pause') {
    lastAutoPlay = { questionIndex: -1, at: 0, consumed: false }
  }
  const isDuplicateAutoPlay =
    !lastAutoPlay.consumed &&
    payload.action === 'play_all' &&
    (payload.clipIndex ?? 0) === 0 &&
    payload.questionIndex === lastAutoPlay.questionIndex &&
    Date.now() - lastAutoPlay.at < 2000 &&
    shouldPlayOnProjector.value &&
    audio.activeClipIndex.value === 0
  if (isDuplicateAutoPlay) {
    lastAutoPlay.consumed = true
    return
  }
  applyAudioCommandVisuals(payload)
  if (shouldPlayOnProjector.value) {
    audio.applyRemoteCommand(payload)
  }
}

watch(
  () => [props.moduleId, props.visible],
  () => {
    pendingAudioCommand = null
    audio.stop()
    resetAudioVisualState()
    refresh()
  }
)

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
.sq-projector {
  width: 100vw;
  min-height: 100vh;
  height: 100vh;
  overflow: hidden;
  font-family: var(--app-font, 'Manrope', ui-sans-serif, system-ui, sans-serif);
  color: #f1f3f5;
  background:
    radial-gradient(60% 55% at 14% 0%, rgba(76, 124, 240, 0.16) 0%, rgba(76, 124, 240, 0) 70%),
    radial-gradient(55% 60% at 86% 6%, rgba(139, 92, 246, 0.13) 0%, rgba(139, 92, 246, 0) 72%),
    linear-gradient(180deg, #252830 0%, #22242a 55%, #202124 100%);
  box-sizing: border-box;
}

.sq-stage {
  width: 100%;
  height: 100%;
  padding: 2.6vh 3.2vw;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
}

/* Status dots & phase badges */
.sq-status-dot {
  width: 10px;
  height: 10px;
  border-radius: 999px;
  flex-shrink: 0;
}

.sq-dot-cobalt {
  background: #4c7cf0;
  box-shadow: 0 0 0 4px rgba(76, 124, 240, 0.25);
}

.sq-dot-rose {
  background: #eea3ab;
  box-shadow: 0 0 0 4px rgba(238, 163, 171, 0.28);
}

.sq-phase-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  border-radius: 999px;
  font-size: clamp(12px, 1vw, 17px);
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  border: 1px solid #454b57;
  background: #2b2e34;
  color: #c4c9d4;
  white-space: nowrap;
}

.sq-phase-badge.is-open {
  background: #26334c;
  border-color: #435c8d;
  color: #9db9fb;
}

.sq-phase-badge.is-hurry {
  background: #3b2629;
  border-color: rgba(238, 163, 171, 0.55);
  color: #eea3ab;
}

.sq-phase-badge.is-locked {
  background: #3a3122;
  border-color: rgba(240, 201, 128, 0.45);
  color: #f0c980;
}

.sq-phase-badge.is-grading {
  background: #312b3d;
  border-color: rgba(202, 184, 235, 0.45);
  color: #cab8eb;
}

.sq-phase-badge.is-paused {
  background: #3a3122;
  border-color: rgba(240, 201, 128, 0.48);
  color: #f0c980;
}

.sq-phase-badge.is-results {
  background: #233229;
  border-color: rgba(146, 207, 168, 0.48);
  color: #92cfa8;
}

/* LOBBY */
.sq-lobby {
  justify-content: center;
  padding: 4vh 5vw;
}

.sq-lobby-grid {
  width: 100%;
  max-width: 1440px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: minmax(0, 1.25fr) minmax(280px, 0.75fr);
  gap: 5vw;
  align-items: center;
}

.sq-kicker {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 8px 16px;
  border-radius: 999px;
  background: #2b2e34;
  border: 1px solid #454b57;
  color: #c4c9d4;
  font-size: clamp(13px, 1.1vw, 19px);
  font-weight: 700;
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.sq-lobby-title {
  margin: 1.8vh 0 3vh;
  font-size: clamp(3rem, 5.4vw, 5.8rem);
  font-weight: 800;
  line-height: 1.02;
  letter-spacing: -0.03em;
  color: #f1f3f5;
}

.sq-pin-card {
  display: inline-flex;
  align-items: center;
  gap: 20px;
  padding: 18px 30px;
  border-radius: 20px;
  background: #2b2e34;
  border: 1px solid #454b57;
  box-shadow: 0 12px 32px -12px rgba(0, 0, 0, 0.5);
}

.sq-pin-label {
  font-size: clamp(14px, 1.2vw, 22px);
  font-weight: 700;
  color: #9aa0ab;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

.sq-pin-code {
  font-size: clamp(2.4rem, 4.4vw, 4.6rem);
  font-weight: 800;
  letter-spacing: 0.08em;
  font-variant-numeric: tabular-nums;
  color: #9db9fb;
}

.sq-lobby-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  margin-top: 2.6vh;
}

.sq-meta-pill {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 10px 18px;
  border-radius: 12px;
  background: #2b2e34;
  border: 1px solid #454b57;
  color: #c4c9d4;
  font-size: clamp(15px, 1.25vw, 22px);
  font-weight: 700;
}

.sq-meta-num {
  color: #f1f3f5;
  font-variant-numeric: tabular-nums;
}

.sq-qr-column {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 18px;
}

.sq-qr-frame {
  padding: 22px;
  border-radius: 28px;
  background: #ffffff;
  box-shadow: 0 28px 70px rgba(0, 0, 0, 0.45);
}

.sq-join-url {
  font-size: clamp(13px, 1.15vw, 19px);
  color: #c4c9d4;
  text-align: center;
  word-break: break-word;
}

/* QUESTION STAGE */
.sq-question-stage {
  gap: 2.2vh;
}

.sq-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  flex-shrink: 0;
  padding-right: 110px; /* space for ProjectorView language switcher */
}

.sq-header-left,
.sq-header-right {
  display: flex;
  align-items: center;
  gap: 16px;
  min-width: 0;
}

.sq-header-title {
  font-size: clamp(15px, 1.3vw, 24px);
  font-weight: 700;
  color: #c4c9d4;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sq-timer {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  border-radius: 12px;
  background: #2b2e34;
  border: 1px solid #454b57;
  color: #f1f3f5;
  font-size: clamp(18px, 1.6vw, 28px);
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.sq-timer.is-low {
  background: #3b2629;
  border-color: rgba(238, 163, 171, 0.55);
  color: #eea3ab;
}

.sq-step-pips {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}

.sq-step-pips-lg {
  gap: 10px;
  margin-top: 24px;
}

.sq-step-pip {
  width: 9px;
  height: 9px;
  border-radius: 999px;
  background: rgba(241, 243, 245, 0.18);
  transition: all 0.25s ease;
}

.sq-step-pip.is-done {
  background: #92cfa8;
}

.sq-step-pip.is-current {
  width: 26px;
  background: #4c7cf0;
}

.sq-counter {
  font-size: clamp(18px, 1.7vw, 30px);
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  color: #f1f3f5;
  white-space: nowrap;
}

.sq-main-grid {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(240px, 290px);
  gap: 2vw;
}

.sq-content-col {
  display: flex;
  flex-direction: column;
  gap: 1.8vh;
  min-height: 0;
  min-width: 0;
}

.sq-question-card {
  position: relative;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  border-radius: 24px;
  background:
    radial-gradient(70% 80% at 50% 0%, rgba(76, 124, 240, 0.08) 0%, rgba(76, 124, 240, 0) 65%),
    #2b2e34;
  border: 1px solid #454b57;
  box-shadow: 0 18px 44px -16px rgba(0, 0, 0, 0.55);
  overflow: hidden;
  padding: 2.6vh 3vw;
}

.sq-question-card.has-image {
  padding: 0;
}

.sq-card-top {
  position: relative;
  z-index: 3;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.sq-question-card.has-image .sq-card-top {
  padding: 20px 24px 0;
}

.sq-q-pill,
.sq-points-pill,
.sq-audio-count-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  border-radius: 999px;
  font-size: clamp(13px, 1vw, 17px);
  font-weight: 700;
}

.sq-q-pill {
  background: rgba(32, 33, 36, 0.72);
  border: 1px solid #454b57;
  color: #f1f3f5;
  backdrop-filter: blur(8px);
}

.sq-points-pill {
  background: #233229;
  border: 1px solid rgba(146, 207, 168, 0.42);
  color: #92cfa8;
}

.sq-audio-count-pill {
  background: #26334c;
  border: 1px solid #435c8d;
  color: #9db9fb;
}

.sq-image-wrap {
  position: absolute;
  inset: 0;
  z-index: 1;
}

.sq-question-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.sq-image-scrim {
  position: absolute;
  inset: 0;
  background: linear-gradient(180deg, rgba(20, 22, 26, 0.45) 0%, rgba(20, 22, 26, 0.2) 38%, rgba(20, 22, 26, 0.88) 100%);
}

.sq-question-body {
  position: relative;
  z-index: 3;
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 2vh 1vw;
}

.sq-question-card.has-image .sq-question-body {
  align-items: flex-end;
  padding: 0 32px 30px;
}

.sq-question-text {
  margin: 0;
  font-weight: 800;
  line-height: 1.2;
  letter-spacing: -0.02em;
  color: #f1f3f5;
  white-space: pre-wrap;
  overflow-wrap: break-word;
  max-width: 100%;
}

.sq-question-card.has-image .sq-question-text {
  text-shadow: 0 4px 20px rgba(0, 0, 0, 0.8);
}

.sq-listen-heading {
  color: #9db9fb;
}

/* NUMBERED AUDIO TRACK STRIP */
.sq-audio-panel {
  flex-shrink: 0;
  background: #2b2e34;
  border: 1px solid #454b57;
  border-radius: 20px;
  padding: 16px 20px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  transition: border-color 0.25s ease, background-color 0.25s ease;
}

.sq-audio-panel.is-playing {
  border-color: #4c7cf0;
  background: linear-gradient(180deg, rgba(38, 51, 76, 0.92) 0%, #2b2e34 100%);
}

.sq-audio-panel.is-replay {
  border-color: #f0c980;
  background: linear-gradient(180deg, rgba(58, 49, 34, 0.9) 0%, #2b2e34 100%);
}

.sq-audio-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.sq-audio-status-line {
  display: flex;
  align-items: center;
  gap: 12px;
}

.sq-audio-status-icon {
  width: 38px;
  height: 38px;
  border-radius: 12px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: #33363c;
  color: #c4c9d4;
}

.sq-audio-status-icon.is-playing {
  background: #26334c;
  color: #9db9fb;
}

.sq-audio-status-icon.is-replay {
  background: #3a3122;
  color: #f0c980;
}

.sq-audio-status-text {
  font-size: clamp(16px, 1.3vw, 24px);
  font-weight: 800;
  color: #f1f3f5;
}

.sq-unlock-audio-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 18px;
  border-radius: 12px;
  background: #3b6be0;
  color: #ffffff;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
}

.sq-clips-grid {
  display: grid;
  grid-template-columns: repeat(var(--sq-clips-cols, 3), minmax(0, 1fr));
  gap: 12px;
  max-height: 24vh;
  overflow-y: auto;
  padding: 4px;
}

.sq-clip-tile {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 16px;
  border-radius: 16px;
  background: #33363c;
  border: 2px solid #454b57;
  transition: transform 0.2s ease, border-color 0.2s ease, background-color 0.2s ease, box-shadow 0.2s ease;
  min-width: 0;
}

.sq-clip-tile.is-played {
  background: #2a3130;
  border-color: rgba(146, 207, 168, 0.45);
}

.sq-clip-tile.is-active {
  background: #26334c;
  border-color: #4c7cf0;
  box-shadow: 0 0 0 4px rgba(76, 124, 240, 0.22);
  transform: translateY(-2px);
}

.sq-clip-tile.is-replay {
  background: #3a3122;
  border-color: #f0c980;
  box-shadow: 0 0 0 4px rgba(240, 201, 128, 0.25);
  animation: sqReplayFlash 0.65s ease-out;
}

@keyframes sqReplayFlash {
  0% { transform: scale(1); }
  35% { transform: scale(1.03); }
  100% { transform: translateY(-2px) scale(1); }
}

.sq-clip-index {
  width: 48px;
  height: 48px;
  border-radius: 14px;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 1.65rem;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  background: #232529;
  color: #c4c9d4;
}

.sq-clip-tile.is-played .sq-clip-index {
  background: #233229;
  color: #92cfa8;
}

.sq-clip-tile.is-active .sq-clip-index {
  background: #4c7cf0;
  color: #ffffff;
}

.sq-clip-tile.is-replay .sq-clip-index {
  background: #f0c980;
  color: #202124;
}

.sq-clip-info {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.sq-clip-title {
  font-size: clamp(15px, 1.1vw, 20px);
  font-weight: 800;
  color: #f1f3f5;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sq-clip-state {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: clamp(12px, 0.9vw, 15px);
  font-weight: 700;
  color: #9aa0ab;
}

.sq-clip-tile.is-played .sq-clip-state {
  color: #92cfa8;
}

.sq-clip-tile.is-active .sq-clip-state {
  color: #9db9fb;
}

.sq-clip-tile.is-replay .sq-clip-state {
  color: #f0c980;
}

/* REVEAL CARD */
.sq-reveal-stage {
  flex: 1;
  min-height: 0;
  display: flex;
  align-items: stretch;
  justify-content: center;
  padding-top: 12px;
}

.sq-reveal-card {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: clamp(18px, 3.2vh, 36px);
  padding: clamp(32px, 6vh, 80px) clamp(28px, 5vw, 84px);
  border-radius: 30px;
  background: linear-gradient(145deg, #14532d 0%, #15803d 48%, #16a34a 100%);
  border: 3px solid #86efac;
  box-shadow: 0 24px 64px rgba(22, 163, 74, 0.42), 0 0 0 6px rgba(134, 239, 172, 0.22);
  color: #ffffff;
  font-weight: 800;
  text-shadow: 0 2px 10px rgba(0, 0, 0, 0.22);
  animation: sqRevealPop 0.35s cubic-bezier(0.22, 1, 0.36, 1);
  overflow: hidden;
}

.sq-reveal-header {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  padding: 10px 24px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.14);
  border: 1px solid rgba(220, 252, 231, 0.4);
}

@media (prefers-reduced-motion: reduce) {
  .sq-reveal-card {
    animation: none;
  }
}

@keyframes sqRevealPop {
  0% { transform: scale(0.96); opacity: 0.7; }
  100% { transform: scale(1); opacity: 1; }
}

.sq-reveal-icon {
  color: #dcfce7;
  display: inline-flex;
  filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.18));
}

.sq-reveal-label {
  color: #dcfce7;
  font-size: clamp(1.1rem, 1.8vw, 2rem);
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.sq-reveal-text {
  color: #ffffff;
  line-height: 1.12;
  letter-spacing: -0.025em;
  text-wrap: balance;
  overflow-wrap: break-word;
  max-width: 100%;
}

.sq-reveal-question {
  margin: 0;
  color: rgba(220, 252, 231, 0.85);
  font-size: clamp(1.1rem, 1.6vw, 1.9rem);
  font-weight: 600;
  line-height: 1.3;
  max-width: 82%;
  text-wrap: balance;
}

/* SIDEBAR */
.sq-side-col {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-height: 0;
}

.sq-stat-card {
  background: #2b2e34;
  border: 1px solid #454b57;
  border-radius: 22px;
  padding: 26px 22px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 8px;
}

.sq-stat-value {
  font-size: clamp(3rem, 4.6vw, 5.2rem);
  font-weight: 800;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  color: #f1f3f5;
}

.sq-stat-sub {
  font-size: clamp(14px, 1.1vw, 18px);
  font-weight: 700;
  color: #c4c9d4;
}

.sq-progress-track {
  width: 100%;
  height: 10px;
  border-radius: 999px;
  background: #33363c;
  overflow: hidden;
  margin-top: 8px;
}

.sq-progress-track-lg {
  height: 14px;
}

.sq-progress-fill {
  height: 100%;
  border-radius: 999px;
  background: #4c7cf0;
  transition: width 0.35s ease;
}

.sq-fill-violet {
  background: #cab8eb;
}

.sq-side-audio-card {
  background: #26334c;
  border: 2px solid #4c7cf0;
  border-radius: 22px;
  padding: 22px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 6px;
}

.sq-side-audio-card.is-replay {
  background: #3a3122;
  border-color: #f0c980;
}

.sq-side-audio-kicker {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: #9db9fb;
}

.sq-side-audio-card.is-replay .sq-side-audio-kicker {
  color: #f0c980;
}

.sq-side-audio-num {
  font-size: clamp(3rem, 4.4vw, 4.8rem);
  font-weight: 800;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  color: #ffffff;
}

.sq-side-audio-total {
  font-size: 15px;
  font-weight: 700;
  color: #c4c9d4;
}

.sq-hint-card {
  margin-top: auto;
  background: #2b2e34;
  border: 1px solid #454b57;
  border-radius: 16px;
  padding: 16px 18px;
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: clamp(14px, 1vw, 17px);
  font-weight: 600;
  color: #c4c9d4;
  line-height: 1.35;
}

.sq-hint-card.is-locked {
  background: #3a3122;
  border-color: rgba(240, 201, 128, 0.4);
  color: #f0c980;
}

/* CENTER STATUS STAGES (BETWEEN / GRADING / PAUSED) */
.sq-center-stage {
  align-items: center;
  justify-content: center;
}

.sq-status-card {
  width: min(820px, 92vw);
  background: #2b2e34;
  border: 1px solid #454b57;
  border-radius: 28px;
  padding: 6vh 4vw;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  box-shadow: 0 24px 60px -20px rgba(0, 0, 0, 0.55);
}

.sq-status-card-amber {
  border-color: rgba(240, 201, 128, 0.45);
}

.sq-center-title {
  margin: 24px 0 12px;
  font-size: clamp(2.2rem, 3.8vw, 4rem);
  font-weight: 800;
  line-height: 1.1;
  color: #f1f3f5;
}

.sq-center-subtitle {
  margin: 0;
  font-size: clamp(1.1rem, 1.5vw, 1.7rem);
  font-weight: 600;
  color: #c4c9d4;
}

.sq-center-meta {
  margin-top: 18px;
  display: inline-flex;
  gap: 8px;
  font-size: clamp(1rem, 1.25vw, 1.4rem);
  font-weight: 700;
  color: #9aa0ab;
  font-variant-numeric: tabular-nums;
}

.sq-grading-box {
  width: 100%;
  margin-top: 32px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.sq-grading-label {
  font-size: clamp(1rem, 1.25vw, 1.4rem);
  font-weight: 700;
  color: #cab8eb;
  font-variant-numeric: tabular-nums;
}

.sq-grading-pills {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
  margin-top: 8px;
}

.sq-grading-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  border-radius: 999px;
  background: #33363c;
  border: 1px solid #454b57;
  color: #c4c9d4;
  font-size: 14px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.sq-grading-pill.is-done {
  background: #233229;
  border-color: rgba(146, 207, 168, 0.45);
  color: #92cfa8;
}

/* RESULTS */
.sq-results-stage {
  gap: 2.5vh;
  align-items: center;
}

.sq-results-header {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 10px;
}

.sq-results-title {
  margin: 0;
  font-size: clamp(2.2rem, 3.8vw, 4rem);
  font-weight: 800;
  color: #f1f3f5;
}

.sq-results-subtitle {
  margin: 0;
  font-size: clamp(1rem, 1.3vw, 1.5rem);
  font-weight: 600;
  color: #c4c9d4;
}

.sq-podium {
  width: min(920px, 92vw);
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  align-items: end;
  gap: 20px;
  margin-top: 1vh;
}

.sq-podium-slot {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 8px;
}

.sq-podium-crown {
  color: #f0c980;
}

.sq-podium-medal {
  color: #c4c9d4;
}

.sq-podium-3 .sq-podium-medal {
  color: #ebb98a;
}

.sq-podium-name {
  font-size: clamp(1.1rem, 1.5vw, 1.8rem);
  font-weight: 800;
  color: #f1f3f5;
  overflow-wrap: anywhere;
}

.sq-podium-score {
  font-size: clamp(1.25rem, 1.8vw, 2.2rem);
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  color: #92cfa8;
}

.sq-podium-bar {
  width: 100%;
  border-radius: 18px 18px 8px 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 2.2rem;
  font-weight: 800;
  color: #f1f3f5;
  border: 1px solid #454b57;
}

.sq-podium-1 .sq-podium-bar {
  height: 150px;
  background: linear-gradient(180deg, #3b6be0 0%, #26334c 100%);
  border-color: #4c7cf0;
}

.sq-podium-2 .sq-podium-bar {
  height: 112px;
  background: #33363c;
}

.sq-podium-3 .sq-podium-bar {
  height: 84px;
  background: #2b2e34;
}

.sq-lb-list {
  width: min(920px, 92vw);
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sq-lb-row {
  display: grid;
  grid-template-columns: 52px minmax(140px, 1fr) minmax(80px, 180px) auto;
  align-items: center;
  gap: 16px;
  padding: 14px 20px;
  border-radius: 16px;
  background: #2b2e34;
  border: 1px solid #454b57;
}

.sq-lb-rank {
  width: 38px;
  height: 38px;
  border-radius: 12px;
  background: #33363c;
  color: #c4c9d4;
  font-weight: 800;
  font-size: 1.1rem;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-variant-numeric: tabular-nums;
}

.sq-lb-name {
  font-size: clamp(1rem, 1.3vw, 1.5rem);
  font-weight: 700;
  color: #f1f3f5;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sq-lb-bar-wrap {
  height: 8px;
  border-radius: 999px;
  background: #33363c;
  overflow: hidden;
}

.sq-lb-bar {
  height: 100%;
  border-radius: 999px;
  background: #4c7cf0;
}

.sq-lb-score {
  font-size: clamp(1.1rem, 1.5vw, 1.7rem);
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  color: #92cfa8;
  min-width: 60px;
  text-align: right;
}

@media (max-width: 960px) {
  .sq-lobby-grid,
  .sq-main-grid {
    grid-template-columns: 1fr;
  }

  .sq-header {
    padding-right: 0;
    flex-wrap: wrap;
  }

  .sq-clips-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

/* =========================================================
   LIGHT THEME — DAYLIGHT COBALT
   ========================================================= */
:global([data-projector-theme="light"]) .sq-projector {
  color: var(--app-ink, #14213d);
  background:
    radial-gradient(50% 80% at 15% 10%, rgba(191, 227, 255, 0.5) 0%, rgba(191, 227, 255, 0) 70%),
    radial-gradient(45% 70% at 90% 90%, rgba(220, 211, 255, 0.42) 0%, rgba(220, 211, 255, 0) 72%),
    var(--app-bg, #f4f6fb);
}

:global([data-projector-theme="light"]) .sq-projector .sq-lobby {
  background: var(--app-hero-bg,
    radial-gradient(60% 55% at 12% 0%, #bfe3ff 0%, rgba(191, 227, 255, 0) 70%),
    radial-gradient(55% 60% at 88% 4%, #dcd3ff 0%, rgba(220, 211, 255, 0) 72%),
    radial-gradient(50% 42% at 62% 56%, #ffe1cf 0%, rgba(255, 225, 207, 0) 70%),
    linear-gradient(180deg, #cfe8ff 0%, #e6e0ff 42%, #f4effe 74%, #f4f6fb 100%));
}

:global([data-projector-theme="light"]) .sq-projector .sq-dot-cobalt {
  background: #2563eb;
  box-shadow: 0 0 0 4px rgba(37, 99, 235, 0.18);
}

:global([data-projector-theme="light"]) .sq-projector .sq-dot-rose {
  background: #dc2626;
  box-shadow: 0 0 0 4px rgba(220, 38, 38, 0.18);
}

:global([data-projector-theme="light"]) .sq-projector .sq-phase-badge {
  background: #ffffff;
  border-color: rgba(20, 33, 61, 0.16);
  color: #465472;
}
:global([data-projector-theme="light"]) .sq-projector .sq-phase-badge.is-open { background: #e3ecff; border-color: rgba(37, 99, 235, 0.36); color: #1d4ed8; }
:global([data-projector-theme="light"]) .sq-projector .sq-phase-badge.is-hurry { background: #fee2e2; border-color: rgba(185, 28, 28, 0.36); color: #b91c1c; }
:global([data-projector-theme="light"]) .sq-projector .sq-phase-badge.is-locked,
:global([data-projector-theme="light"]) .sq-projector .sq-phase-badge.is-paused { background: #fef3c7; border-color: rgba(180, 83, 9, 0.32); color: #92400e; }
:global([data-projector-theme="light"]) .sq-projector .sq-phase-badge.is-grading { background: #ede9fe; border-color: rgba(109, 40, 217, 0.3); color: #6d28d9; }
:global([data-projector-theme="light"]) .sq-projector .sq-phase-badge.is-results { background: #dcfce7; border-color: rgba(21, 128, 61, 0.32); color: #15803d; }

:global([data-projector-theme="light"]) .sq-projector .sq-kicker,
:global([data-projector-theme="light"]) .sq-projector .sq-pin-card,
:global([data-projector-theme="light"]) .sq-projector .sq-meta-pill,
:global([data-projector-theme="light"]) .sq-projector .sq-timer,
:global([data-projector-theme="light"]) .sq-projector .sq-question-card,
:global([data-projector-theme="light"]) .sq-projector .sq-audio-panel,
:global([data-projector-theme="light"]) .sq-projector .sq-stat-card,
:global([data-projector-theme="light"]) .sq-projector .sq-hint-card,
:global([data-projector-theme="light"]) .sq-projector .sq-status-card,
:global([data-projector-theme="light"]) .sq-projector .sq-lb-row {
  background: #ffffff;
  border-color: rgba(20, 33, 61, 0.14);
  box-shadow: 0 2px 4px rgba(20, 33, 61, 0.05), 0 14px 28px -18px rgba(37, 52, 120, 0.18);
}

:global([data-projector-theme="light"]) .sq-projector .sq-kicker,
:global([data-projector-theme="light"]) .sq-projector .sq-meta-pill,
:global([data-projector-theme="light"]) .sq-projector .sq-header-title,
:global([data-projector-theme="light"]) .sq-projector .sq-join-url,
:global([data-projector-theme="light"]) .sq-projector .sq-stat-sub,
:global([data-projector-theme="light"]) .sq-projector .sq-center-subtitle,
:global([data-projector-theme="light"]) .sq-projector .sq-results-subtitle,
:global([data-projector-theme="light"]) .sq-projector .sq-clip-state,
:global([data-projector-theme="light"]) .sq-projector .sq-audio-status-text,
:global([data-projector-theme="light"]) .sq-projector .sq-side-audio-total {
  color: #465472;
}

:global([data-projector-theme="light"]) .sq-projector .sq-pin-label,
:global([data-projector-theme="light"]) .sq-projector .sq-grading-label {
  color: #60708f;
}

:global([data-projector-theme="light"]) .sq-projector .sq-lobby-title,
:global([data-projector-theme="light"]) .sq-projector .sq-meta-num,
:global([data-projector-theme="light"]) .sq-projector .sq-timer,
:global([data-projector-theme="light"]) .sq-projector .sq-counter,
:global([data-projector-theme="light"]) .sq-projector .sq-question-text,
:global([data-projector-theme="light"]) .sq-projector .sq-listen-heading,
:global([data-projector-theme="light"]) .sq-projector .sq-clip-title,
:global([data-projector-theme="light"]) .sq-projector .sq-stat-value,
:global([data-projector-theme="light"]) .sq-projector .sq-center-title,
:global([data-projector-theme="light"]) .sq-projector .sq-results-title,
:global([data-projector-theme="light"]) .sq-projector .sq-podium-name,
:global([data-projector-theme="light"]) .sq-projector .sq-lb-name {
  color: #14213d;
}

:global([data-projector-theme="light"]) .sq-projector .sq-pin-code {
  color: #2563eb;
}

:global([data-projector-theme="light"]) .sq-projector .sq-qr-frame {
  border: 1px solid rgba(20, 33, 61, 0.12);
  box-shadow: 0 24px 56px -22px rgba(20, 33, 61, 0.24);
}

:global([data-projector-theme="light"]) .sq-projector .sq-timer.is-low {
  background: #fee2e2;
  border-color: rgba(185, 28, 28, 0.36);
  color: #b91c1c;
}

:global([data-projector-theme="light"]) .sq-projector .sq-step-pip {
  background: rgba(20, 33, 61, 0.16);
}
:global([data-projector-theme="light"]) .sq-projector .sq-step-pip.is-done {
  background: #15803d;
}
:global([data-projector-theme="light"]) .sq-projector .sq-step-pip.is-current {
  background: #2563eb;
}

:global([data-projector-theme="light"]) .sq-projector .sq-q-pill,
:global([data-projector-theme="light"]) .sq-projector .sq-audio-count-pill {
  background: #e3ecff;
  color: #1d4ed8;
}
:global([data-projector-theme="light"]) .sq-projector .sq-points-pill {
  background: #dcfce7;
  color: #15803d;
}

:global([data-projector-theme="light"]) .sq-projector .sq-clip-tile,
:global([data-projector-theme="light"]) .sq-projector .sq-audio-status-icon,
:global([data-projector-theme="light"]) .sq-projector .sq-progress-track,
:global([data-projector-theme="light"]) .sq-projector .sq-grading-pill,
:global([data-projector-theme="light"]) .sq-projector .sq-lb-rank,
:global([data-projector-theme="light"]) .sq-projector .sq-lb-bar-wrap {
  background: #eef2f9;
  color: #465472;
}

:global([data-projector-theme="light"]) .sq-projector .sq-clip-tile.is-active,
:global([data-projector-theme="light"]) .sq-projector .sq-audio-status-icon.is-playing,
:global([data-projector-theme="light"]) .sq-projector .sq-side-audio-card {
  background: #e3ecff;
  border-color: rgba(37, 99, 235, 0.32);
  color: #1d4ed8;
}

:global([data-projector-theme="light"]) .sq-projector .sq-clip-tile.is-replay,
:global([data-projector-theme="light"]) .sq-projector .sq-audio-status-icon.is-replay,
:global([data-projector-theme="light"]) .sq-projector .sq-side-audio-card.is-replay,
:global([data-projector-theme="light"]) .sq-projector .sq-hint-card.is-locked {
  background: #fef3c7;
  border-color: rgba(180, 83, 9, 0.3);
  color: #92400e;
}

:global([data-projector-theme="light"]) .sq-projector .sq-clip-tile.is-played .sq-clip-index,
:global([data-projector-theme="light"]) .sq-projector .sq-grading-pill.is-done {
  background: #dcfce7;
  color: #15803d;
}

:global([data-projector-theme="light"]) .sq-projector .sq-progress-fill,
:global([data-projector-theme="light"]) .sq-projector .sq-lb-bar {
  background: #2563eb;
}

:global([data-projector-theme="light"]) .sq-projector .sq-lb-score,
:global([data-projector-theme="light"]) .sq-projector .sq-podium-score {
  color: #15803d;
}

:global([data-projector-theme="light"]) .sq-projector .sq-podium-2 .sq-podium-bar {
  background: #cbd5e1;
}

:global([data-projector-theme="light"]) .sq-projector .sq-podium-3 .sq-podium-bar {
  background: #fed7aa;
}
</style>
