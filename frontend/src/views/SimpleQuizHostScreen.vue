<template>
  <div class="quiz-host-screen simple-quiz-host-screen">
    <div class="bg-layer"></div>

    <div class="host-topbar">
      <div class="host-topbar-left">
        <a :href="backToEventUrl" class="host-back-link" @click="goBackToEvent">
          <AppIcon name="arrowLeft" :size="16" aria-hidden="true" />
          <span>{{ $t('host.back_to_event') }}</span>
        </a>
        <span v-if="hostContextLabel" class="host-topbar-context">{{ hostContextLabel }}</span>
      </div>
      <AdminThemeToggle variant="inline" />
    </div>

    <div v-if="stateStatus === 'inactive' || !launched || stateStatus === 'lobby'" class="state-container lobby-container">
      <div class="lobby-header">
        <h1 class="game-title">{{ $t('simple_quiz.host.join_title') }}</h1>
        <div class="pin-display">
          <span class="pin-label">{{ $t('simple_quiz.host.game_pin') }}</span>
          <span class="pin-code">{{ pinCode }}</span>
        </div>
        <div class="lobby-actions">
          <button type="button" class="copy-link-btn" @click="copyProjectorLink">{{ $t('simple_quiz.host.copy_projector') }}</button>
          <button v-if="judgeToken" type="button" class="copy-link-btn" @click="copyJudgeLink">{{ $t('simple_quiz.host.copy_judge') }}</button>
        </div>
        <p v-if="judgeToken" class="judge-url">{{ judgeUrl }}</p>
      </div>
      <div class="players-area">
        <div class="players-count"><span><AppIcon name="teams" :size="18" aria-hidden="true" /> {{ playersCount }}</span> {{ $t('simple_quiz.host.players', playersCount) }}</div>
        <div class="players-grid">
          <div v-for="p in playerList" :key="p.playerId" class="player-chip">{{ p.nickname }}</div>
        </div>
      </div>
      <p v-if="error" class="host-error">{{ error }}</p>
      <div class="lobby-footer" style="display:flex;gap:8px;justify-content:center;flex-wrap:wrap;">
        <button v-if="!launched || stateStatus === 'inactive'" type="button" class="start-btn" :disabled="actionBusy" @click="doLaunch">{{ $t('simple_quiz.host.start') }}</button>
        <button v-else type="button" class="start-btn" :disabled="actionBusy" @click="doOpen">{{ $t('simple_quiz.host.open') }} (Q{{ currentIndex + 1 }})</button>
      </div>
    </div>

    <div v-else class="state-container question-container">
      <div class="question-header">
        <div class="timer" v-if="deadlineLeft !== null" :class="{ 'timer-low': deadlineLeft <= 10 }">{{ deadlineLeft }}s</div>
        <div class="timer" v-else>∞</div>
        <div class="question-counter">{{ currentIndex + 1 }} / {{ total }} · {{ stateStatus }}</div>
      </div>

      <div class="question-main-content">
        <div class="question-column">
          <div class="question-card" :class="{ 'has-image': !!currentImage }">
            <div v-if="currentImage" class="question-image-container">
              <img :src="currentImage" class="question-image" alt="" />
              <div class="image-overlay-gradient"></div>
            </div>
            <div class="question-text-overlay">
              <h2 v-if="currentQuestion?.text" class="question-text">{{ currentQuestion.text }}</h2>
              <h2 v-else-if="currentAudioClips.length" class="question-text">{{ $t('simple_quiz.audio.listen_title') }}</h2>
            </div>
          </div>
          <div v-if="currentAudioClips.length && (stateStatus === 'question_open' || stateStatus === 'answers_locked')" class="sq-audio-panel">
            <div class="sq-audio-header">
              <span class="sq-audio-title">
                <AppIcon name="music" :size="16" aria-hidden="true" />
                <span>{{ $t('simple_quiz.audio.controls_title') }}</span>
              </span>
              <span class="sq-audio-output-badge">{{ audioOutputLabel }}</span>
            </div>
            <div class="sq-audio-controls">
              <button
                type="button"
                class="control-btn primary sq-audio-btn"
                @click="triggerPlayAll"
              >
                <AppIcon name="play" :size="15" aria-hidden="true" />
                <span>{{ currentAudioClips.length > 1 ? $t('simple_quiz.audio.play_all') : $t('simple_quiz.audio.play') }}</span>
              </button>
              <button
                v-if="audio.isPlaying.value || audio.isPaused.value || !shouldPlayLocally"
                type="button"
                class="control-btn sq-audio-btn"
                @click="triggerStopAudio"
              >
                <AppIcon name="stop" :size="15" aria-hidden="true" />
                <span>{{ $t('simple_quiz.audio.stop') }}</span>
              </button>
              <button
                v-if="audio.autoplayBlocked.value"
                type="button"
                class="control-btn sq-audio-btn"
                @click="audio.unlockAudio()"
              >
                <span>{{ $t('simple_quiz.audio.enable_sound') }}</span>
              </button>
            </div>
            <div v-if="currentAudioClips.length > 1" class="sq-audio-clips-grid">
              <button
                v-for="(clip, idx) in currentAudioClips"
                :key="clip.id || clip.mediaId || idx"
                type="button"
                class="sq-clip-btn"
                :class="{ 'is-active': audio.activeClipIndex.value === idx && audio.isPlaying.value }"
                @click="triggerPlayClip(idx)"
              >
                <AppIcon name="play" :size="13" aria-hidden="true" />
                <span>{{ clip.label ? `${idx + 1}. ${clip.label}` : $t('simple_quiz.audio.clip_n', { n: idx + 1 }) }}</span>
              </button>
            </div>
          </div>
          <div v-if="revealedAnswer" class="reveal-card"><AppIcon name="check" :size="16" aria-hidden="true" /> {{ revealedAnswer }}</div>
        </div>
        <div class="answers-column">
          <div class="answer-counter-widget">
            <div class="counter-value">{{ answeredCount }}</div>
            <div class="counter-label">{{ $t('simple_quiz.host.answered') }}</div>
          </div>
          <div class="grading-card">
            <h4>{{ $t('simple_quiz.host.grading_progress') }}</h4>
            <div v-for="p in progress" :key="p.questionIndex" class="prog-row">
              <span>Q{{ p.questionIndex + 1 }}</span>
              <span>{{ p.received }} / {{ p.graded }} <AppIcon name="check" :size="14" aria-hidden="true" /> / {{ p.reviewLater }}…</span>
            </div>
            <p v-if="gradingComplete"><AppIcon name="check" :size="16" aria-hidden="true" /> {{ $t('simple_quiz.host.grading_ready') }}</p>
            <p v-else>{{ $t('simple_quiz.host.waiting_grading') }}</p>
          </div>
          <div v-if="leaderboard.length" class="grading-card">
            <h4>{{ $t('simple_quiz.player.leaderboard') }}</h4>
            <div v-for="(p, i) in leaderboard" :key="p.playerId" class="prog-row">
              <span>{{ i + 1 }}. {{ p.nickname }}</span><span>{{ p.totalScore }}</span>
            </div>
          </div>
		  <div v-if="canManageContent && playerList.length && participantOptions.length" class="grading-card">
			<h4>{{ $t('simple_quiz.host.event_identities') }}</h4>
			<div v-for="p in playerList" :key="p.playerId" class="prog-row">
				<span>{{ p.nickname }}</span>
				<select :value="p.participantId || ''" :aria-label="$t('simple_quiz.host.link_participant_aria', { name: p.nickname })" @change="linkPlayer(p.playerId, $event)">
					<option value="">{{ $t('simple_quiz.host.separate_score_row') }}</option>
					<option v-for="person in participantOptions" :key="person.id" :value="person.id">{{ person.displayName }} ({{ person.id }})</option>
				</select>
			</div>
		  </div>
        </div>
      </div>

      <p v-if="error" class="host-error">{{ error }}</p>
      <p class="reveal-hint">{{ $t('simple_quiz.host.reveal_hint') }}</p>

      <div class="host-controls">
        <button type="button" class="control-btn" :disabled="actionBusy" @click="doOpen">{{ $t('simple_quiz.host.open') }}</button>
        <button type="button" class="control-btn" :disabled="actionBusy" @click="doLock">{{ $t('simple_quiz.host.lock') }}</button>
        <button type="button" class="control-btn" :disabled="actionBusy" @click="doNext">{{ $t('simple_quiz.host.next') }}</button>
        <button type="button" class="control-btn" :disabled="actionBusy" @click="doReveal">{{ $t('simple_quiz.host.reveal') }}</button>
        <button type="button" class="control-btn" :disabled="actionBusy" @click="doEnd">{{ $t('simple_quiz.host.end_answering') }}</button>
        <button type="button" class="control-btn primary" :disabled="actionBusy" @click="doPublish">{{ $t('simple_quiz.host.publish') }}</button>
        <button type="button" class="control-btn" :disabled="actionBusy" @click="doUpdate">{{ $t('simple_quiz.host.update_published') }}</button>
        <button type="button" class="control-btn" :disabled="actionBusy" @click="doComplete">{{ $t('simple_quiz.host.complete') }}</button>
        <button v-if="stateStatus === 'paused'" type="button" class="control-btn primary" :disabled="actionBusy" @click="doResume">{{ $t('simple_quiz.host.resume') }}</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import * as vueRouter from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppIcon from '../components/AppIcon.vue'
import AdminThemeToggle from '../components/AdminThemeToggle.vue'
import { quizWS } from '../services/websocket'
import { API_BASE_URL, getAuthHeaders } from '../utils'
import { simpleQuizApi } from '../services/simpleQuiz'
import { getImageUrl } from '../services/media'
import { session, isHostOrAbove } from '../session'
import { useToast } from '../composables/useToast'
import { useDialog } from '../composables/useDialog'
import { useSimpleQuizAudio } from '../composables/useSimpleQuizAudio'

const props = defineProps({
  eventName: { type: String, default: '' },
  moduleName: { type: String, default: '' }
})

const route = vueRouter.useRoute()
let router = null
try {
  router = typeof vueRouter.useRouter === 'function' ? vueRouter.useRouter() : null
} catch {
  router = null
}
const eventId = route.params.eventId
const moduleId = route.params.moduleId
const backToEventUrl = `/admin/events/${eventId}`
const hostContextLabel = computed(() => [props.eventName, props.moduleName].filter(Boolean).join(' / '))
const goBackToEvent = (event) => {
  if (router) {
    event?.preventDefault?.()
    router.push(backToEventUrl)
  }
}
const { t } = useI18n()
const { success } = useToast()
const { confirm: confirmDialog } = useDialog()

// Linking players to event identities rewrites scores; hosts cannot do it.
const canManageContent = computed(() => isHostOrAbove(session.user))

const launched = ref(false)
const stateStatus = ref('inactive')
const currentIndex = ref(0)
const total = ref(0)
const playersCount = ref(0)
const answeredCount = ref(0)
const playerList = ref([])
const participantOptions = ref([])
const questions = ref([])
const progress = ref([])
const gradingComplete = ref(false)
const leaderboard = ref([])
const revealed = ref({})
const deadlineUnix = ref(0)
const deadlineLeft = ref(null)
const allowReveal = ref(true)
const audioOutput = ref('projector')
const judgeToken = ref('')
const pinCode = ref(eventId)
const error = ref('')
const actionBusy = ref(false)

const currentQuestion = computed(() => questions.value[currentIndex.value] || null)
const currentImage = computed(() => currentQuestion.value?.imageId ? getImageUrl(currentQuestion.value.imageId) : null)
const currentAudioClips = computed(() => Array.isArray(currentQuestion.value?.audioClips) ? currentQuestion.value.audioClips : [])
const shouldPlayLocally = computed(() => audioOutput.value === 'admin' || audioOutput.value === 'both')
const audioOutputLabel = computed(() => {
  if (audioOutput.value === 'admin') return t('quiz_config.settings.admin_only')
  if (audioOutput.value === 'both') return t('quiz_config.settings.both')
  return t('quiz_config.settings.projector_only')
})
const audio = useSimpleQuizAudio({ clips: currentAudioClips, shouldPlay: shouldPlayLocally })

const sendAudioCommand = (action, clipIndex = 0) => {
  quizWS.send('simple:audio', {
    moduleId,
    action,
    questionIndex: currentIndex.value,
    clipIndex
  })
}

let lastHostAudioSync = { playing: false, clipIndex: -1, seq: false }

const triggerPlayAll = () => {
  if (!currentAudioClips.value.length) return
  lastHostAudioSync = { playing: true, clipIndex: 0, seq: true }
  audio.playAll(0)
  sendAudioCommand('play_all', 0)
}

const triggerPlayClip = (idx) => {
  if (idx < 0 || idx >= currentAudioClips.value.length) return
  lastHostAudioSync = { playing: true, clipIndex: idx, seq: false }
  audio.playClip(idx)
  sendAudioCommand('play', idx)
}

const triggerStopAudio = () => {
  lastHostAudioSync = { playing: false, clipIndex: -1, seq: false }
  audio.stop()
  sendAudioCommand('stop', 0)
}

// Keep admin-only projector visual indicator in sync with host sequential progress & natural end.
watch(
  () => [audio.isPlaying.value, audio.activeClipIndex.value, audio.sequenceMode.value, audio.isPaused.value, audio.autoplayBlocked.value],
  ([playing, idx, seq, paused, blocked]) => {
    if (audioOutput.value !== 'admin') {
      lastHostAudioSync = { playing, clipIndex: idx, seq }
      return
    }
    if (playing && idx >= 0 && seq && idx !== lastHostAudioSync.clipIndex) {
      lastHostAudioSync = { playing: true, clipIndex: idx, seq }
      sendAudioCommand('play_all', idx)
      return
    }
    if (!playing && lastHostAudioSync.playing && !paused && !blocked) {
      lastHostAudioSync = { playing: false, clipIndex: -1, seq: false }
      sendAudioCommand('stop', 0)
      return
    }
    lastHostAudioSync = { playing, clipIndex: idx, seq }
  }
)

const onRemoteAudioCommand = (payload) => {
  if (!payload || payload.questionIndex !== currentIndex.value) return
  audio.applyRemoteCommand(payload)
}
const revealedAnswer = computed(() => {
  if (!allowReveal.value || !revealed.value[currentIndex.value]) return ''
  return currentQuestion.value?.correctAnswer || ''
})

const judgeUrl = computed(() => judgeToken.value ? `${window.location.origin}/simple-quiz/${eventId}/${moduleId}/judge?token=${encodeURIComponent(judgeToken.value)}` : '')

let deadlineTimer = null
let refreshSeq = 0
const tick = () => {
  if (!deadlineUnix.value) {
    deadlineLeft.value = null
    return
  }
  deadlineLeft.value = Math.max(0, deadlineUnix.value - Math.floor(Date.now() / 1000))
}

const applyState = (s) => {
  if (!s || s.status === 'inactive') {
    launched.value = false
    stateStatus.value = 'inactive'
    audio.stop()
    return
  }
  const prevStatus = stateStatus.value
  const prevIdx = currentIndex.value
  launched.value = true
  stateStatus.value = s.status
  currentIndex.value = s.currentIndex || 0
  total.value = s.total || 0
  playersCount.value = s.players || 0
  answeredCount.value = s.answeredCount || 0
  playerList.value = s.playerList || []
  questions.value = (s.questions || []).map(q => ({ ...q, text: q.text, correctAnswer: q.correctAnswer || '' }))
  progress.value = s.progress || []
  gradingComplete.value = !!s.gradingComplete
  leaderboard.value = s.working || []
  revealed.value = s.revealed || {}
  deadlineUnix.value = s.deadlineUnix || 0
  allowReveal.value = s.allowReveal !== false
  audioOutput.value = s.audioOutput || 'projector'
  const isAudioPhase = (st) => st === 'question_open' || st === 'answers_locked'
  if (
    prevIdx !== currentIndex.value ||
    !isAudioPhase(stateStatus.value) ||
    (prevStatus === 'question_open' && stateStatus.value === 'answers_locked')
  ) {
    audio.stop()
  }
  tick()
}

const refresh = async () => {
  const reqSeq = ++refreshSeq
  try {
    const s = await simpleQuizApi.state(eventId, moduleId, { view: 'host' })
    if (stopped || reqSeq !== refreshSeq) return
    applyState(s)
    error.value = ''
  } catch (e) {
    if (!stopped && reqSeq === refreshSeq) error.value = e.message
  }
}

const wrap = (fn, confirmOpts = null) => async () => {
  if (actionBusy.value) return
  if (confirmOpts) {
    const opts = typeof confirmOpts === 'string' ? { message: confirmOpts } : confirmOpts
    const confirmed = await confirmDialog({
      title: opts.title || t('dialog.confirm_title'),
      message: opts.message,
      confirmLabel: opts.confirmLabel || t('dialog.confirm'),
      cancelLabel: t('dialog.cancel'),
      destructive: opts.destructive ?? true
    })
    if (!confirmed) return
  }
  actionBusy.value = true
  try {
    error.value = ''
    const res = await fn()
    if (res?.judgeToken) judgeToken.value = res.judgeToken
    await refresh()
  } catch (e) {
    error.value = e?.code === 'service_busy' || e?.status === 503
      ? t('common.service_busy')
      : e.message
  } finally {
    actionBusy.value = false
  }
}

const doLaunch = wrap(async () => {
  const res = await simpleQuizApi.launch(eventId, moduleId)
  if (res?.judgeToken) judgeToken.value = res.judgeToken
  return res
})
const doOpen = wrap(() => simpleQuizApi.open(eventId, moduleId))
const doLock = wrap(() => simpleQuizApi.lock(eventId, moduleId))
const doNext = wrap(() => simpleQuizApi.next(eventId, moduleId))
const doReveal = wrap(() => simpleQuizApi.reveal(eventId, moduleId))
const doEnd = wrap(() => simpleQuizApi.endAnswering(eventId, moduleId), {
  title: t('simple_quiz.host.end_answering'),
  message: t('simple_quiz.host.confirm_end'),
  confirmLabel: t('simple_quiz.host.end_answering'),
  destructive: true
})
const doPublish = wrap(() => simpleQuizApi.publish(eventId, moduleId), {
  title: t('simple_quiz.host.publish'),
  message: t('simple_quiz.host.confirm_publish'),
  confirmLabel: t('simple_quiz.host.publish'),
  destructive: false
})
const doUpdate = wrap(() => simpleQuizApi.updatePublished(eventId, moduleId))
const doComplete = wrap(() => simpleQuizApi.complete(eventId, moduleId))
const doResume = wrap(() => simpleQuizApi.resume(eventId, moduleId))

const linkPlayer = async (playerId, event) => {
	try {
		await simpleQuizApi.linkParticipant(eventId, moduleId, playerId, event.target.value)
		await refresh()
	} catch (e) {
		error.value = e.message
		const player = playerList.value.find(p => p.playerId === playerId)
		event.target.value = player?.participantId || ''
	}
}

const copyJudgeLink = async () => {
  try {
    await navigator.clipboard.writeText(judgeUrl.value)
    success(t('simple_quiz.config.copied'))
  } catch {  }
}
const copyProjectorLink = async () => {
  try {
    await navigator.clipboard.writeText(`${window.location.origin}/projector/${eventId}`)
    success(t('quiz.host.toast.link_copied'))
  } catch {  }
}

let stopped = false
onMounted(async () => {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId}`)
    if (stopped) return
    const data = await res.json()
    if (stopped) return
    pinCode.value = data.pin || eventId
  } catch {  }
  if (stopped) return
	try {
		const response = await fetch(`${API_BASE_URL}/events/${eventId}/participants`, { headers: getAuthHeaders() })
		if (response.ok && !stopped) participantOptions.value = await response.json()
	} catch {  }
	if (stopped) return
  try {
    const modRes = await fetch(`${API_BASE_URL}/events/${eventId}/modules/${moduleId}`, { headers: getAuthHeaders() })
    if (modRes.ok && !stopped) {
      const mod = await modRes.json()
      if (!stopped && mod?.data?.judgeToken && !judgeToken.value) {
        judgeToken.value = mod.data.judgeToken
      }
    }
  } catch {  }
  if (stopped) return
  await refresh()
  if (stopped) return
  quizWS.on('simple:state', refresh)
  quizWS.on('simple:audio', onRemoteAudioCommand)
  quizWS.connect(moduleId, '', true, false, eventId, { type: 'simple:host_join', payload: { moduleId } })
  deadlineTimer = setInterval(tick, 1000)
})

onUnmounted(() => {
  stopped = true
  audio.stop()
  if (deadlineTimer) clearInterval(deadlineTimer)
  quizWS.disconnect()
  quizWS.clearHandlers()
})
</script>

<style scoped src="../styles/quiz-host.css"></style>
<style scoped>
.host-error { color: var(--admin-danger, var(--app-rose-ink)); text-align: center; }
.lobby-actions { flex-wrap: wrap; gap: 10px; }
.judge-url { font-size: 11px; color: var(--admin-primary, var(--app-accent)); word-break: break-all; overflow-wrap: anywhere; }
.reveal-card { background: var(--admin-success-soft, var(--app-mint-bg)); border: 1px solid var(--admin-success, var(--app-mint-ink)); color: var(--admin-text, var(--app-ink)); border-radius: var(--admin-radius-sm, 8px); padding: 12px; margin-top: 12px; font-weight: 700; }
.sq-audio-panel { background: var(--admin-surface, var(--app-card)); border: 1px solid var(--admin-border, var(--app-border)); color: var(--admin-text, var(--app-ink)); box-shadow: var(--admin-shadow, var(--app-shadow-soft)); border-radius: var(--admin-radius-md, 10px); padding: 12px; margin-top: 12px; display: flex; flex-direction: column; gap: 10px; }
.sq-audio-header { display: flex; align-items: center; justify-content: space-between; gap: 8px; flex-wrap: wrap; }
.sq-audio-title { display: inline-flex; align-items: center; gap: 6px; font-weight: 700; font-size: 14px; color: var(--admin-text, var(--app-ink)); }
.sq-audio-output-badge { font-size: 12px; padding: 3px 9px; border-radius: 999px; background: var(--admin-primary-soft, var(--app-accent-soft)); border: 1px solid var(--admin-primary-border, var(--app-accent-border)); color: var(--admin-primary, var(--app-accent)); font-weight: 700; }
.sq-audio-controls { display: flex; gap: 8px; flex-wrap: wrap; }
.sq-audio-btn { display: inline-flex; align-items: center; justify-content: center; gap: 6px; }
.sq-audio-clips-grid { display: flex; flex-wrap: wrap; gap: 6px; }
.sq-clip-btn { display: inline-flex; align-items: center; gap: 5px; padding: 6px 10px; border-radius: var(--admin-radius-sm, 8px); border: 1px solid var(--admin-border-strong, var(--app-border-strong)); background: var(--admin-surface-subtle, var(--app-surface)); color: var(--admin-text, var(--app-ink)); font-size: 13px; font-weight: 600; cursor: pointer; }
.sq-clip-btn:hover:not(.is-active) { background: var(--admin-surface-hover, var(--app-surface-hover)); }
.sq-clip-btn.is-active { background: var(--admin-primary-solid, var(--app-accent-solid)); border-color: var(--admin-primary-solid, var(--app-accent-solid)); color: #ffffff; }
.grading-card { background: var(--admin-surface, var(--app-card)); border: 1px solid var(--admin-border, var(--app-border)); color: var(--admin-text, var(--app-ink)); border-radius: var(--admin-radius-sm, 8px); padding: 12px; margin-top: 12px; }
.grading-card h4 { margin: 0 0 8px; }
.prog-row { display: flex; justify-content: space-between; align-items: center; gap: 8px; font-size: 13px; padding: 4px 0; }
.reveal-hint { text-align: center; color: var(--admin-text-muted, var(--app-muted)); font-size: 12px; }

:global(html[data-admin-appearance="true"] .simple-quiz-host-screen .grading-card) {
  background: var(--admin-surface) !important;
  border: 1px solid var(--admin-border) !important;
  color: var(--admin-text) !important;
  box-shadow: var(--admin-shadow) !important;
}

:global(html[data-admin-appearance="true"] .simple-quiz-host-screen .reveal-hint) {
  color: var(--admin-text-muted) !important;
  opacity: 1;
}

:global(html[data-admin-appearance="true"] .simple-quiz-host-screen .reveal-card) {
  background: var(--admin-success-soft) !important;
  border: 1px solid var(--admin-success) !important;
  color: var(--admin-text) !important;
}

:global(html[data-admin-appearance="true"] .simple-quiz-host-screen .host-error) {
  background: var(--admin-danger-soft) !important;
  border: 1px solid color-mix(in srgb, var(--admin-danger) 35%, var(--admin-border)) !important;
  color: var(--admin-danger) !important;
  padding: 10px 14px;
  border-radius: 8px;
}

:global(html[data-admin-appearance="true"] .simple-quiz-host-screen .judge-url) {
  color: var(--admin-primary) !important;
}

:global(html[data-admin-appearance="true"] .simple-quiz-host-screen .prog-row select) {
  border: 1px solid var(--admin-border-strong) !important;
  border-radius: 8px;
  padding: 6px 10px;
}

@media (max-width: 900px) {
  .quiz-host-screen,
  .state-container,
  .question-container {
    width: 100%;
    min-height: 100vh;
    min-height: 100dvh;
    height: auto;
    overflow-y: auto;
    overflow-x: clip;
    box-sizing: border-box;
    padding-bottom: calc(88px + env(safe-area-inset-bottom, 0px));
  }

  .answer-counter-widget {
    position: static;
    align-self: stretch;
  }
}

@media (max-width: 640px) {
  .lobby-footer {
    width: 100%;
  }

  .start-btn {
    width: 100%;
    min-block-size: 44px;
  }

  .prog-row:has(select) {
    flex-direction: column;
    align-items: stretch;
    gap: 6px;
  }

  .prog-row select {
    width: 100%;
    min-block-size: 44px;
    font-size: 16px;
    box-sizing: border-box;
  }

  .host-controls {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
    width: 100%;
    padding: 12px 0;
    box-sizing: border-box;
  }

  .control-btn {
    min-block-size: 44px;
    width: 100%;
    padding: 10px 12px;
  }

  .control-btn.primary {
    grid-column: 1 / -1;
  }
}

@media (pointer: coarse) {
  .copy-link-btn,
  .start-btn,
  .control-btn,
  .prog-row select {
    min-block-size: 44px;
  }
}
</style>
