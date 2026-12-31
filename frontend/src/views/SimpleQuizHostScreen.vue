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
      <div class="sqh-topbar-right">
        <template v-if="isActiveSession">
          <button
            v-if="judgeToken"
            type="button"
            class="sqh-top-btn"
            @click="copyJudgeLink"
          >
            <AppIcon name="copy" :size="14" aria-hidden="true" />
            <span>{{ $t('simple_quiz.host.copy_judge') }}</span>
          </button>
          <button
            v-if="canManageIdentities"
            type="button"
            class="sqh-top-btn"
            :class="{ 'is-active': participantsOpen }"
            :aria-expanded="String(participantsOpen)"
            data-testid="toggle-participants-drawer"
            @click="participantsOpen = !participantsOpen"
          >
            <AppIcon name="teams" :size="14" aria-hidden="true" />
            <span>{{ $t('simple_quiz.host.participants_btn', { count: playerList.length }) }}</span>
          </button>
        </template>
        <AdminThemeToggle variant="inline" />
      </div>
    </div>

    <!-- LOBBY / INACTIVE -->
    <div v-if="!isActiveSession" class="state-container lobby-container">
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

    <!-- ACTIVE HOST CONSOLE -->
    <div v-else class="state-container sqh-workspace">
      <div class="sqh-shell">
        <!-- Top Cue Rail: Question Progress + Background Judge Status -->
        <section class="sqh-rail-wrap" :aria-label="$t('simple_quiz.host.rail_aria_label')">
          <div class="sqh-rail-meta">
            <span class="sqh-status-line">{{ statusLine }}</span>
            <span class="sqh-rail-legend">
              <span class="sqh-legend-item">
                <i class="sqh-legend-swatch is-graded" aria-hidden="true"></i>
                <span>{{ $t('simple_quiz.host.rail_legend_graded') }}</span>
              </span>
              <span class="sqh-legend-item">
                <i class="sqh-legend-swatch is-pending" aria-hidden="true"></i>
                <span>{{ $t('simple_quiz.host.rail_legend_pending') }}</span>
              </span>
            </span>
          </div>
          <div class="sqh-rail">
            <div
              v-for="idx in total"
              :key="idx"
              class="sqh-cue-cell"
              :class="{
                'is-current': isQuestionPhase && stateStatus !== 'between_questions' && (idx - 1) === currentIndex,
                'is-next-hold': stateStatus === 'between_questions' && (idx - 1) === currentIndex,
                'is-past': !isQuestionPhase || (idx - 1) < currentIndex
              }"
              :title="cueCellTitle(idx - 1)"
            >
              <span>{{ idx }}</span>
              <span class="sqh-cue-bar" :class="cueGradeClass(idx - 1)"></span>
            </div>
            <div
              class="sqh-cue-act"
              :class="{
                'is-current': isGradingPhase,
                'is-ready': isGradingPhase && gradingComplete
              }"
            >
              {{ $t('simple_quiz.host.rail_act_grading') }}
            </div>
            <div
              class="sqh-cue-act"
              :class="{ 'is-current': isResultsPhase }"
            >
              {{ $t('simple_quiz.host.rail_act_results') }}
            </div>
          </div>
        </section>

        <p v-if="error" class="host-error">{{ error }}</p>

        <!-- Asymmetric 2-Zone Stage -->
        <div class="sqh-stage">
          <!-- LEFT: Live Room Mirror (Question / Grading Gate / Results) -->
          <section class="sqh-room">
            <!-- ACT 1: Question / Between / Paused -->
            <template v-if="isQuestionPhase">
              <div class="sqh-room-top">
                <span class="sqh-phase-pill" :class="phasePillClass">
                  <span class="sqh-pulse-dot" aria-hidden="true"></span>
                  <span>{{ phasePillText }}</span>
                </span>
                <span class="sqh-room-counter">{{ currentIndex + 1 }} / {{ total }}</span>
              </div>

              <div v-if="stateStatus === 'paused'" class="sqh-paused-banner">
                <AppIcon name="pause" :size="16" aria-hidden="true" />
                <span>{{ $t('simple_quiz.host.paused') }}</span>
              </div>

              <div v-if="stateStatus === 'between_questions'" class="sqh-between-body">
                <h2 class="sqh-room-title">{{ $t('simple_quiz.host.room_between_title') }}</h2>
                <p v-if="currentQuestion?.text" class="sqh-room-sub">
                  {{ $t('simple_quiz.host.room_between_next', { text: currentQuestion.text }) }}
                </p>
              </div>

              <template v-else>
                <div class="sqh-question-surface question-card" :class="{ 'has-image': !!currentImage }">
                  <div v-if="currentImage" class="question-image-container">
                    <img :src="currentImage" class="question-image" :alt="currentQuestion?.imageAlt || ''" />
                    <div class="image-overlay-gradient"></div>
                  </div>
                  <div class="sqh-question-copy" :class="{ 'question-text-overlay': !!currentImage }">
                    <h2 v-if="currentQuestion?.text" class="question-text sqh-question-text">{{ currentQuestion.text }}</h2>
                    <h2 v-else-if="currentAudioClips.length" class="question-text sqh-question-text">{{ $t('simple_quiz.audio.listen_title') }}</h2>
                    <p v-if="!currentImage && roomPhaseHint" class="sqh-room-sub">{{ roomPhaseHint }}</p>
                  </div>
                </div>

                <!-- Inline Audio Strip -->
                <div
                  v-if="currentAudioClips.length && (stateStatus === 'question_open' || stateStatus === 'answers_locked')"
                  class="sqh-audio-strip"
                >
                  <div class="sqh-audio-main">
                    <button
                      type="button"
                      class="sqh-audio-play-btn"
                      :class="{ 'is-playing': audio.isPlaying.value }"
                      @click="audio.isPlaying.value ? triggerStopAudio() : triggerPlayAll()"
                    >
                      <AppIcon :name="audio.isPlaying.value ? 'stop' : 'play'" :size="14" aria-hidden="true" />
                      <span>{{ audio.isPlaying.value ? $t('simple_quiz.audio.stop') : (currentAudioClips.length > 1 ? $t('simple_quiz.audio.play_all') : $t('simple_quiz.audio.play')) }}</span>
                    </button>
                    <button
                      v-if="!audio.isPlaying.value && (audio.isPaused.value || !shouldPlayLocally)"
                      type="button"
                      class="sqh-clip-chip"
                      @click="triggerStopAudio"
                    >
                      <AppIcon name="stop" :size="13" aria-hidden="true" />
                      <span>{{ $t('simple_quiz.audio.stop') }}</span>
                    </button>
                    <div v-if="currentAudioClips.length > 1" class="sqh-audio-clips">
                      <button
                        v-for="(clip, idx) in currentAudioClips"
                        :key="clip.id || clip.mediaId || idx"
                        type="button"
                        class="sqh-clip-chip"
                        :class="{ 'is-active': audio.activeClipIndex.value === idx && audio.isPlaying.value }"
                        @click="triggerPlayClip(idx)"
                      >
                        <AppIcon name="play" :size="12" aria-hidden="true" />
                        <span>{{ clip.label ? `${idx + 1}. ${clip.label}` : $t('simple_quiz.audio.clip_n', { n: idx + 1 }) }}</span>
                      </button>
                    </div>
                  </div>
                  <div class="sqh-audio-meta">
                    <button
                      v-if="audio.autoplayBlocked.value"
                      type="button"
                      class="sqh-clip-chip"
                      @click="audio.unlockAudio()"
                    >
                      <span>{{ $t('simple_quiz.audio.enable_sound') }}</span>
                    </button>
                    <span class="sqh-audio-route">{{ audioOutputLabel }}</span>
                  </div>
                </div>

                <!-- Revealed Answer -->
                <div v-if="revealedAnswer" class="reveal-card sqh-reveal-box">
                  <span class="sqh-reveal-label">
                    <AppIcon name="check" :size="15" aria-hidden="true" />
                    <span>{{ $t('simple_quiz.host.revealed_in_room') }}</span>
                  </span>
                  <span class="sqh-reveal-value">{{ revealedAnswer }}</span>
                </div>
              </template>
            </template>

            <!-- ACT 2: Judge Grading Gate -->
            <template v-else-if="isGradingPhase">
              <div class="sqh-room-top">
                <span class="sqh-phase-pill" :class="gradingComplete ? 'is-ready' : 'is-grading'">
                  <span class="sqh-pulse-dot" aria-hidden="true"></span>
                  <span>{{ gradingComplete ? $t('simple_quiz.host.phase_grading_ready') : $t('simple_quiz.host.phase_grading') }}</span>
                </span>
                <span class="sqh-room-counter">{{ gradingPercent }}%</span>
              </div>

              <div class="sqh-grading-stage">
                <div class="sqh-grading-hero">
                  <div class="sqh-grading-big">
                    {{ gradingSummary.graded }}
                    <span>/ {{ gradingSummary.received }}</span>
                  </div>
                  <span class="sqh-room-sub">{{ $t('simple_quiz.host.grading_answers_of', { graded: gradingSummary.graded, total: gradingSummary.received }) }}</span>
                </div>

                <div
                  class="sqh-progress-track"
                  role="progressbar"
                  :aria-valuenow="gradingPercent"
                  aria-valuemin="0"
                  aria-valuemax="100"
                >
                  <div
                    class="sqh-progress-fill"
                    :class="{ 'is-done': gradingComplete }"
                    :style="{ width: `${gradingPercent}%` }"
                  ></div>
                </div>

                <div v-if="gradingSummary.received === 0" class="sqh-done-banner">
                  <AppIcon name="check" :size="16" aria-hidden="true" />
                  <span>{{ $t('simple_quiz.host.grading_no_answers') }}</span>
                </div>
                <div v-else-if="gradingComplete" class="sqh-done-banner">
                  <AppIcon name="check" :size="16" aria-hidden="true" />
                  <span>{{ $t('simple_quiz.host.grading_all_done_banner') }}</span>
                </div>
                <div v-else class="sqh-pending-list">
                  <div class="sqh-kicker">{{ $t('simple_quiz.host.grading_blockers_title') }}</div>
                  <div
                    v-for="item in pendingQuestions"
                    :key="item.questionIndex"
                    class="sqh-pending-row"
                  >
                    <div class="sqh-pending-copy">
                      <strong>Q{{ item.questionIndex + 1 }}</strong>
                      <span>{{ questionSnippet(item.questionIndex) }}</span>
                    </div>
                    <div class="sqh-pending-tags">
                      <span class="sqh-pending-tag">{{ $t('simple_quiz.host.grading_pending_tag', { count: item.ungraded }) }}</span>
                      <span v-if="item.reviewLater > 0" class="sqh-pending-tag is-subtle">
                        {{ $t('simple_quiz.host.grading_review_tag', { count: item.reviewLater }) }}
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            </template>

            <!-- ACT 3: Results Published / Completed -->
            <template v-else>
              <div class="sqh-room-top">
                <span class="sqh-phase-pill is-published">
                  <span class="sqh-pulse-dot" aria-hidden="true"></span>
                  <span>{{ stateStatus === 'completed' ? $t('simple_quiz.host.phase_completed') : $t('simple_quiz.host.phase_published') }}</span>
                </span>
                <span class="sqh-room-counter" :class="{ 'is-warn': hasUnpublishedChanges }">
                  {{ hasUnpublishedChanges ? $t('simple_quiz.host.judge_edits_badge') : $t('simple_quiz.host.version_label', { v: publishedVersion || 1 }) }}
                </span>
              </div>

              <div class="sqh-leaderboard" data-testid="results-leaderboard">
                <div v-if="!displayedLeaderboard.length" class="sqh-room-sub">
                  {{ $t('simple_quiz.host.no_players_yet') }}
                </div>
                <div
                  v-for="(p, i) in displayedLeaderboard"
                  :key="p.playerId"
                  class="sqh-lb-row"
                  :class="{ 'is-top': i === 0, 'is-changed': p.hasDiff }"
                >
                  <span class="sqh-lb-rank">{{ i + 1 }}</span>
                  <span class="sqh-lb-name">{{ p.nickname }}</span>
                  <span class="sqh-lb-score-wrap">
                    <span class="sqh-lb-score">{{ p.totalScore }}</span>
                    <span v-if="p.scoreDiff" class="sqh-lb-diff">
                      {{ $t('simple_quiz.host.published_changed_hint', { score: p.workingScore }) }}
                    </span>
                  </span>
                </div>
              </div>
            </template>
          </section>

          <!-- RIGHT: Single-Step Command Dock -->
          <aside class="sqh-dock">
            <!-- Contextual Live Meter -->
            <div class="sqh-meter">
              <template v-if="stateStatus === 'between_questions'">
                <div class="sqh-meter-row">
                  <div class="sqh-meter-num">{{ playersCount }}</div>
                  <div class="sqh-meter-chip">{{ $t('simple_quiz.host.between_chip') }}</div>
                </div>
                <div class="sqh-meter-caption">
                  {{ $t('simple_quiz.host.between_players_caption', { n: currentIndex + 1 }) }}
                </div>
              </template>

              <template v-else-if="isQuestionPhase">
                <div class="sqh-meter-row">
                  <div class="sqh-meter-num">
                    {{ answeredCount }}<small v-if="playersCount > 0"> / {{ playersCount }}</small>
                  </div>
                  <div
                    class="timer sqh-meter-timer"
                    :class="{ 'timer-low': deadlineLeft !== null && deadlineLeft <= 10 }"
                  >
                    {{ deadlineLeft !== null ? `${deadlineLeft}s` : '∞' }}
                  </div>
                </div>
                <div
                  v-if="playersCount > 0"
                  class="sqh-progress-track"
                  role="progressbar"
                  :aria-valuenow="answeredPercent"
                  aria-valuemin="0"
                  aria-valuemax="100"
                >
                  <div
                    class="sqh-progress-fill"
                    :class="{ 'is-done': answeredPercent >= 90 }"
                    :style="{ width: `${answeredPercent}%` }"
                  ></div>
                </div>
                <div class="sqh-meter-caption">
                  {{ playersCount > 0
                    ? $t('simple_quiz.host.answered_caption', { n: currentIndex + 1, percent: answeredPercent })
                    : $t('simple_quiz.host.answered_caption_simple', { n: currentIndex + 1 }) }}
                </div>
              </template>

              <template v-else-if="isGradingPhase">
                <div class="sqh-meter-row">
                  <div class="sqh-meter-num">{{ gradingSummary.ungraded }}</div>
                  <div class="sqh-meter-chip" :class="{ 'is-ready': gradingComplete }">
                    {{ gradingComplete ? $t('simple_quiz.host.remaining_ready') : $t('simple_quiz.host.remaining_at_judge') }}
                  </div>
                </div>
                <div class="sqh-meter-caption">
                  {{ gradingComplete ? $t('simple_quiz.host.remaining_none_caption') : $t('simple_quiz.host.remaining_caption') }}
                </div>
              </template>

              <template v-else>
                <div class="sqh-meter-row">
                  <div class="sqh-meter-num">{{ playersCount }}</div>
                  <div class="sqh-meter-chip">
                    v{{ publishedVersion || 1 }}{{ hasUnpublishedChanges ? '*' : '' }}
                  </div>
                </div>
                <div class="sqh-meter-caption">
                  {{ stateStatus === 'completed' ? $t('simple_quiz.host.completed_caption') : $t('simple_quiz.host.published_players_caption') }}
                </div>
              </template>
            </div>

            <!-- Action Stack: ONE Primary Button + at most ONE Contextual Secondary Button -->
            <div class="sqh-actions">
              <div class="sqh-kicker">{{ $t('simple_quiz.host.next_step') }}</div>

              <button
                type="button"
                class="sqh-primary-btn"
                :class="primaryAction.variant"
                :disabled="actionBusy || primaryAction.disabled"
                data-testid="primary-step-btn"
                @click="primaryAction.run"
              >
                <span class="sqh-primary-label">{{ primaryAction.label }}</span>
                <span v-if="primaryAction.sub" class="sqh-primary-sub">{{ primaryAction.sub }}</span>
              </button>

              <button
                v-if="secondaryAction"
                type="button"
                class="sqh-secondary-btn"
                :class="secondaryAction.variant"
                :disabled="actionBusy || secondaryAction.disabled"
                data-testid="secondary-step-btn"
                @click="secondaryAction.run"
              >
                <span>{{ secondaryAction.label }}</span>
                <span v-if="secondaryAction.badge" class="sqh-secondary-badge">{{ secondaryAction.badge }}</span>
              </button>
            </div>

            <!-- Quiet Dock Footer: Background Judge Pulse + Overflow Menu -->
            <div class="sqh-dock-footer" @click.stop>
              <span class="sqh-judge-pulse">
                <span class="sqh-mini-dot" :class="{ 'is-ready': gradingComplete }" aria-hidden="true"></span>
                <span>
                  {{ gradingComplete
                    ? $t('simple_quiz.host.judge_pulse_ready')
                    : $t('simple_quiz.host.judge_pulse_pending', { count: gradingSummary.ungraded }) }}
                </span>
              </span>

              <div class="sqh-more-wrap">
                <button
                  ref="moreBtnRef"
                  type="button"
                  class="sqh-more-btn"
                  aria-haspopup="menu"
                  :aria-expanded="String(moreOpen)"
                  data-testid="more-actions-btn"
                  @click="moreOpen = !moreOpen"
                >
                  <span>⋯ {{ $t('simple_quiz.host.more_actions') }}</span>
                </button>

                <div v-if="moreOpen" class="sqh-more-menu" role="menu" data-testid="more-actions-menu">
                  <button
                    v-if="canPauseBetweenQuestions"
                    type="button"
                    class="sqh-more-item"
                    role="menuitem"
                    :disabled="actionBusy"
                    @click="runFromMenu(doNext)"
                  >
                    {{ $t('simple_quiz.host.pause_before_next', { n: currentIndex + 2 }) }}
                  </button>
                  <button
                    v-if="isResultsPhase && !hasUnpublishedChanges && gradingComplete"
                    type="button"
                    class="sqh-more-item"
                    role="menuitem"
                    :disabled="actionBusy"
                    @click="runFromMenu(doUpdate)"
                  >
                    {{ $t('simple_quiz.host.update_published') }}
                  </button>
                  <button
                    type="button"
                    class="sqh-more-item"
                    role="menuitem"
                    @click="runFromMenu(copyProjectorLink)"
                  >
                    {{ $t('simple_quiz.host.copy_projector') }}
                  </button>
                  <button
                    v-if="judgeToken"
                    type="button"
                    class="sqh-more-item"
                    role="menuitem"
                    @click="runFromMenu(copyJudgeLink)"
                  >
                    {{ $t('simple_quiz.host.copy_judge') }}
                  </button>
                  <button
                    v-if="canEndEarly"
                    type="button"
                    class="sqh-more-item is-danger"
                    role="menuitem"
                    :disabled="actionBusy"
                    @click="runFromMenu(doEnd)"
                  >
                    {{ $t('simple_quiz.host.early_end') }}
                  </button>
                </div>
              </div>
            </div>
          </aside>
        </div>

        <!-- Collapsible Event Identities panel below stage (zero layout shift on live controls, lazy select options for 150+ players) -->
        <section
          v-if="canManageIdentities && participantsOpen"
          class="sqh-participants-panel grading-card"
          data-testid="participants-panel"
        >
          <div class="sqh-panel-head">
            <h4>{{ $t('simple_quiz.host.event_identities') }} ({{ playerList.length }})</h4>
            <div class="sqh-panel-head-actions">
              <input
                v-if="playerList.length > 6"
                v-model="participantSearch"
                type="search"
                class="sqh-search-input"
                :aria-label="$t('simple_quiz.host.search_participants')"
                :placeholder="$t('simple_quiz.host.search_participants')"
              />
              <button
                type="button"
                class="sqh-icon-close"
                :aria-label="$t('common.close')"
                @click="closeParticipants"
              >
                <AppIcon name="close" :size="16" aria-hidden="true" />
              </button>
            </div>
          </div>
          <div class="sqh-participants-list">
            <div v-for="p in filteredPlayerList" :key="p.playerId" class="prog-row">
              <span class="sqh-player-name">{{ p.nickname }}</span>
              <select
                :value="p.participantId || ''"
                :disabled="linkingBusy"
                :aria-label="$t('simple_quiz.host.link_participant_aria', { name: p.nickname })"
                @focus="activeSelectPlayerId = p.playerId"
                @pointerdown="activeSelectPlayerId = p.playerId"
                @change="linkPlayer(p.playerId, $event)"
              >
                <option value="">{{ $t('simple_quiz.host.separate_score_row') }}</option>
                <option
                  v-for="person in optionsForPlayer(p)"
                  :key="person.id"
                  :value="person.id"
                >
                  {{ person.displayName }} ({{ person.id }})
                </option>
              </select>
            </div>
          </div>
        </section>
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

// Linking players to event identities rewrites scores; hosts/admins on own events can use it.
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
const publishedSnapshot = ref(null)
const publishedVersion = ref(0)
const revealed = ref({})
const deadlineUnix = ref(0)
const deadlineLeft = ref(null)
const allowReveal = ref(true)
const audioOutput = ref('projector')
const autoPlayAudio = ref(false)
const autoAdvance = ref(false)
const judgeToken = ref('')
let hasLoadedInitialState = false
const pinCode = ref(eventId)
const error = ref('')
const actionBusy = ref(false)

const moreOpen = ref(false)
const moreBtnRef = ref(null)
const participantsOpen = ref(false)
const participantSearch = ref('')
const activeSelectPlayerId = ref('')
const linkingBusy = ref(false)

const closeParticipants = () => {
  participantsOpen.value = false
  participantSearch.value = ''
  activeSelectPlayerId.value = ''
}

watch(participantsOpen, (open) => {
  if (!open) {
    participantSearch.value = ''
    activeSelectPlayerId.value = ''
  }
})

const isActiveSession = computed(() => launched.value && stateStatus.value !== 'inactive' && stateStatus.value !== 'lobby')
const isQuestionPhase = computed(() =>
  stateStatus.value === 'question_open' ||
  stateStatus.value === 'answers_locked' ||
  stateStatus.value === 'between_questions' ||
  stateStatus.value === 'paused'
)
const isGradingPhase = computed(() =>
  stateStatus.value === 'waiting_grading' || stateStatus.value === 'answering_finished'
)
const isResultsPhase = computed(() =>
  stateStatus.value === 'results_published' || stateStatus.value === 'completed'
)
const isLastQuestion = computed(() => total.value > 0 && currentIndex.value >= total.value - 1)

const canManageIdentities = computed(() =>
  canManageContent.value && playerList.value.length > 0 && participantOptions.value.length > 0
)

const participantById = computed(() =>
  new Map(participantOptions.value.map(person => [person.id, person]))
)

const filteredPlayerList = computed(() => {
  const q = participantSearch.value.trim().toLowerCase()
  if (!q) return playerList.value
  return playerList.value.filter(p => {
    if ((p.nickname || '').toLowerCase().includes(q)) return true
    const linked = p.participantId ? participantById.value.get(p.participantId) : null
    return !!(linked && (linked.displayName || '').toLowerCase().includes(q))
  })
})

// Avoid mounting 150 x 150 option DOM nodes at once; mount full options lazily on focus/interaction for large rosters.
const optionsForPlayer = (player) => {
  if (participantOptions.value.length <= 25 || activeSelectPlayerId.value === player.playerId) {
    return participantOptions.value
  }
  const linked = player.participantId ? participantById.value.get(player.participantId) : null
  return linked ? [linked] : []
}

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

const progressByIndex = computed(() => {
  const map = new Map()
  for (const item of progress.value) {
    if (item && Number.isInteger(item.questionIndex)) {
      map.set(item.questionIndex, item)
    }
  }
  return map
})

const gradingSummary = computed(() => {
  let received = 0
  let graded = 0
  let ungraded = 0
  let reviewLater = 0
  for (const p of progress.value) {
    received += Number(p?.received) || 0
    graded += Number(p?.graded) || 0
    ungraded += Number(p?.ungraded) || 0
    reviewLater += Number(p?.reviewLater) || 0
  }
  return { received, graded, ungraded, reviewLater }
})

const gradingPercent = computed(() => {
  const rec = gradingSummary.value.received
  if (!rec) return 100
  return Math.min(100, Math.round((gradingSummary.value.graded / rec) * 100))
})

const pendingQuestions = computed(() =>
  progress.value.filter(p => (Number(p?.ungraded) || 0) > 0)
)

const answeredPercent = computed(() => {
  if (!playersCount.value || playersCount.value <= 0) return 0
  return Math.min(100, Math.round((answeredCount.value / playersCount.value) * 100))
})

const cueGradeClass = (idx) => {
  const p = progressByIndex.value.get(idx)
  if (!p || !p.received) return ''
  if (p.ungraded > 0) return 'is-pending'
  if (p.graded >= p.received) return 'is-graded'
  return ''
}

const cueCellTitle = (idx) => {
  const p = progressByIndex.value.get(idx)
  if (!p || !p.received) return `Q${idx + 1}`
  return `Q${idx + 1}: ${p.graded}/${p.received}`
}

const questionSnippet = (idx) => {
  const text = (questions.value[idx]?.text || '').trim()
  if (!text) return t('simple_quiz.audio.listen_title')
  return text.length > 64 ? `${text.slice(0, 64)}…` : text
}

const revealedAnswer = computed(() => {
  if (!allowReveal.value || !revealed.value[currentIndex.value]) return ''
  return currentQuestion.value?.correctAnswer || ''
})

const canRevealCurrent = computed(() =>
  stateStatus.value === 'answers_locked' &&
  allowReveal.value &&
  !!currentQuestion.value?.hasCorrectAnswer &&
  !revealed.value[currentIndex.value]
)

const hasUnpublishedChanges = computed(() => {
  const pubPlayers = publishedSnapshot.value?.players
  if (!Array.isArray(pubPlayers)) return false
  if (pubPlayers.length !== leaderboard.value.length) return true
  const pubById = new Map(pubPlayers.map(p => [p.playerId, p]))
  for (const row of leaderboard.value) {
    const pub = pubById.get(row.playerId)
    if (!pub || pub.totalScore !== row.totalScore) return true
    if (Array.isArray(row.perQuestion) && Array.isArray(pub.perQuestion)) {
      if (row.perQuestion.length !== pub.perQuestion.length) return true
      for (let i = 0; i < row.perQuestion.length; i++) {
        if (row.perQuestion[i]?.verdict !== pub.perQuestion[i]?.verdict) return true
      }
    }
  }
  return false
})

const displayedLeaderboard = computed(() => {
  const workingById = new Map(leaderboard.value.map(row => [row.playerId, row]))
  const baseRows = Array.isArray(publishedSnapshot.value?.players)
    ? publishedSnapshot.value.players
    : leaderboard.value
  return baseRows.map(row => {
    const work = workingById.get(row.playerId)
    const scoreDiff = !!work && work.totalScore !== row.totalScore
    let verdictDiff = false
    if (work && Array.isArray(work.perQuestion) && Array.isArray(row.perQuestion)) {
      verdictDiff = work.perQuestion.length !== row.perQuestion.length ||
        work.perQuestion.some((q, idx) => q?.verdict !== row.perQuestion[idx]?.verdict)
    }
    return {
      ...row,
      workingScore: work ? work.totalScore : row.totalScore,
      scoreDiff,
      hasDiff: scoreDiff || verdictDiff
    }
  })
})

const phasePillClass = computed(() => {
  if (stateStatus.value === 'question_open') return 'is-open'
  if (stateStatus.value === 'answers_locked') return 'is-locked'
  if (stateStatus.value === 'paused') return 'is-locked'
  return ''
})

const phasePillText = computed(() => {
  switch (stateStatus.value) {
    case 'question_open': return t('simple_quiz.host.phase_open')
    case 'answers_locked': return t('simple_quiz.host.phase_locked')
    case 'between_questions': return t('simple_quiz.host.phase_between')
    case 'paused': return t('simple_quiz.host.phase_paused')
    default: return stateStatus.value
  }
})

const roomPhaseHint = computed(() => {
  if (stateStatus.value === 'question_open') return t('simple_quiz.host.room_hint_open')
  if (stateStatus.value === 'answers_locked') {
    return canRevealCurrent.value
      ? t('simple_quiz.host.room_hint_locked')
      : t('simple_quiz.host.room_hint_locked_simple')
  }
  return ''
})

const statusLine = computed(() => {
  const cur = Math.min(currentIndex.value + 1, Math.max(total.value, 1))
  switch (stateStatus.value) {
    case 'question_open':
      return autoAdvance.value
        ? `${t('simple_quiz.config.auto_advance_badge')} · ${t('simple_quiz.host.status_line_open', { current: cur, total: total.value })}`
        : t('simple_quiz.host.status_line_open', { current: cur, total: total.value })
    case 'answers_locked':
      return autoAdvance.value
        ? `${t('simple_quiz.config.auto_advance_badge')} · ${t('simple_quiz.host.status_line_locked', { current: cur, total: total.value })}`
        : t('simple_quiz.host.status_line_locked', { current: cur, total: total.value })
    case 'between_questions':
      return t('simple_quiz.host.status_line_between', { current: cur, total: total.value })
    case 'paused':
      return t('simple_quiz.host.status_line_paused')
    case 'waiting_grading':
    case 'answering_finished':
      return gradingComplete.value
        ? t('simple_quiz.host.status_line_grading_ready')
        : t('simple_quiz.host.status_line_grading', { remaining: gradingSummary.value.ungraded })
    case 'results_published':
      return t('simple_quiz.host.status_line_published')
    case 'completed':
      return t('simple_quiz.host.status_line_completed')
    default:
      return `${cur} / ${total.value}`
  }
})

const canPauseBetweenQuestions = computed(() =>
  (stateStatus.value === 'answers_locked' || stateStatus.value === 'question_open') && !isLastQuestion.value
)

const canEndEarly = computed(() =>
  isQuestionPhase.value && !(stateStatus.value === 'answers_locked' && isLastQuestion.value)
)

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
    moreOpen.value = false
    closeParticipants()
    audio.stop()
    hasLoadedInitialState = true
    return
  }
  const prevStatus = stateStatus.value
  const prevIdx = currentIndex.value
  launched.value = true
  stateStatus.value = s.status
  if (prevStatus !== stateStatus.value) {
    moreOpen.value = false
  }
  currentIndex.value = s.currentIndex || 0
  total.value = s.total || 0
  playersCount.value = s.players || 0
  answeredCount.value = s.answeredCount || 0
  playerList.value = s.playerList || []
  questions.value = (s.questions || []).map(q => ({
    ...q,
    text: q.text,
    correctAnswer: q.correctAnswer || '',
    hasCorrectAnswer: !!q.hasCorrectAnswer
  }))
  progress.value = s.progress || []
  gradingComplete.value = !!s.gradingComplete
  leaderboard.value = s.working || []
  publishedSnapshot.value = s.published || null
  publishedVersion.value = s.publishedVersion || s.published?.version || 0
  revealed.value = s.revealed || {}
  deadlineUnix.value = s.deadlineUnix || 0
  allowReveal.value = s.allowReveal !== false
  audioOutput.value = s.audioOutput || 'projector'
  autoPlayAudio.value = Boolean(s.autoPlayAudio)
  autoAdvance.value = Boolean(s.autoAdvance)
  const isAudioPhase = (st) => st === 'question_open' || st === 'answers_locked'
  if (
    prevIdx !== currentIndex.value ||
    !isAudioPhase(stateStatus.value) ||
    (prevStatus === 'question_open' && stateStatus.value === 'answers_locked')
  ) {
    audio.stop()
  }
  const enteredQuestionOpen =
    hasLoadedInitialState &&
    stateStatus.value === 'question_open' &&
    prevStatus !== 'paused' &&
    (prevStatus !== 'question_open' || prevIdx !== currentIndex.value)
  hasLoadedInitialState = true
  if (enteredQuestionOpen && autoPlayAudio.value && currentAudioClips.value.length > 0) {
    triggerPlayAll()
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
  actionBusy.value = true
  try {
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

const primeAudioIfNeeded = () => {
  if (autoPlayAudio.value && shouldPlayLocally.value && typeof audio.primeAudio === 'function') {
    audio.primeAudio()
  }
}

const doLaunch = wrap(async () => {
  primeAudioIfNeeded()
  const res = await simpleQuizApi.launch(eventId, moduleId)
  if (res?.judgeToken) judgeToken.value = res.judgeToken
  try {
    await simpleQuizApi.open(eventId, moduleId, 0)
  } catch (e) {
    await refresh()
    throw e
  }
  return res
})
const doOpen = wrap(() => {
  primeAudioIfNeeded()
  return simpleQuizApi.open(eventId, moduleId)
})
const doOpenNext = wrap(() => {
  primeAudioIfNeeded()
  return simpleQuizApi.open(eventId, moduleId, currentIndex.value + 1)
})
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

const runFromMenu = (fn) => {
  moreOpen.value = false
  fn()
}

const primaryAction = computed(() => {
  const n = currentIndex.value + 1
  if (stateStatus.value === 'paused') {
    return {
      label: t('simple_quiz.host.resume'),
      sub: t('simple_quiz.host.sub_resume'),
      disabled: false,
      variant: '',
      run: doResume
    }
  }
  if (stateStatus.value === 'question_open') {
    return {
      label: t('simple_quiz.host.lock'),
      sub: t('simple_quiz.host.sub_lock', { n }),
      disabled: false,
      variant: '',
      run: doLock
    }
  }
  if (stateStatus.value === 'answers_locked') {
    if (!isLastQuestion.value) {
      return {
        label: `${t('simple_quiz.host.open_next_question', { n: n + 1 })} →`,
        sub: t('simple_quiz.host.sub_open_next'),
        disabled: false,
        variant: '',
        run: doOpenNext
      }
    }
    return {
      label: `${t('simple_quiz.host.to_grading')} →`,
      sub: t('simple_quiz.host.sub_to_grading'),
      disabled: false,
      variant: '',
      run: doEnd
    }
  }
  if (stateStatus.value === 'between_questions') {
    return {
      label: t('simple_quiz.host.open_question_n', { n }),
      sub: t('simple_quiz.host.sub_open_current'),
      disabled: false,
      variant: '',
      run: doOpen
    }
  }
  if (isGradingPhase.value) {
    return {
      label: t('simple_quiz.host.publish'),
      sub: gradingComplete.value
        ? t('simple_quiz.host.sub_publish_ready')
        : t('simple_quiz.host.sub_publish_wait', { count: gradingSummary.value.ungraded }),
      disabled: !gradingComplete.value,
      variant: gradingComplete.value ? 'is-success' : '',
      run: doPublish
    }
  }
  if (stateStatus.value === 'results_published') {
    return {
      label: t('simple_quiz.host.complete'),
      sub: t('simple_quiz.host.sub_complete'),
      disabled: false,
      variant: '',
      run: doComplete
    }
  }
  return {
    label: t('host.back_to_event'),
    sub: t('simple_quiz.host.sub_completed'),
    disabled: false,
    variant: '',
    run: () => goBackToEvent()
  }
})

const secondaryAction = computed(() => {
  if (canRevealCurrent.value) {
    return {
      label: t('simple_quiz.host.reveal'),
      badge: t('simple_quiz.host.reveal_badge'),
      disabled: false,
      variant: '',
      run: doReveal
    }
  }
  if (isGradingPhase.value && !gradingComplete.value && judgeToken.value) {
    return {
      label: t('simple_quiz.host.copy_judge'),
      badge: '',
      disabled: false,
      variant: '',
      run: copyJudgeLink
    }
  }
  if (isResultsPhase.value && (hasUnpublishedChanges.value || !gradingComplete.value)) {
    return {
      label: t('simple_quiz.host.update_published'),
      badge: !gradingComplete.value
        ? t('simple_quiz.host.sub_publish_wait', { count: gradingSummary.value.ungraded })
        : t('simple_quiz.host.judge_edits_badge'),
      disabled: !gradingComplete.value,
      variant: hasUnpublishedChanges.value && gradingComplete.value ? 'is-alert' : 'is-subtle',
      run: doUpdate
    }
  }
  return null
})

const linkPlayer = async (playerId, event) => {
  if (linkingBusy.value) {
    const player = playerList.value.find(p => p.playerId === playerId)
    event.target.value = player?.participantId || ''
    return
  }
  linkingBusy.value = true
  try {
    await simpleQuizApi.linkParticipant(eventId, moduleId, playerId, event.target.value)
    await refresh()
  } catch (e) {
    error.value = e.message
    const player = playerList.value.find(p => p.playerId === playerId)
    event.target.value = player?.participantId || ''
  } finally {
    linkingBusy.value = false
  }
}

const copyJudgeLink = async () => {
  try {
    await navigator.clipboard.writeText(judgeUrl.value)
    success(t('simple_quiz.config.copied'))
  } catch { }
}
const copyProjectorLink = async () => {
  try {
    await navigator.clipboard.writeText(`${window.location.origin}/projector/${eventId}`)
    success(t('quiz.host.toast.link_copied'))
  } catch { }
}

const closeMenus = () => {
  moreOpen.value = false
}
const onKeydown = (e) => {
  if (e.key === 'Escape' && moreOpen.value) {
    moreOpen.value = false
    moreBtnRef.value?.focus?.()
  }
}

let stopped = false
onMounted(async () => {
  document.addEventListener('click', closeMenus)
  document.addEventListener('keydown', onKeydown)
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId}`)
    if (stopped) return
    const data = await res.json()
    if (stopped) return
    pinCode.value = data.pin || eventId
  } catch { }
  if (stopped) return
  try {
    const response = await fetch(`${API_BASE_URL}/events/${eventId}/participants`, { headers: getAuthHeaders() })
    if (response.ok && !stopped) participantOptions.value = await response.json()
  } catch { }
  if (stopped) return
  try {
    const modRes = await fetch(`${API_BASE_URL}/events/${eventId}/modules/${moduleId}`, { headers: getAuthHeaders() })
    if (modRes.ok && !stopped) {
      const mod = await modRes.json()
      if (!stopped && mod?.data?.judgeToken && !judgeToken.value) {
        judgeToken.value = mod.data.judgeToken
      }
    }
  } catch { }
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
  document.removeEventListener('click', closeMenus)
  document.removeEventListener('keydown', onKeydown)
  audio.stop()
  if (deadlineTimer) clearInterval(deadlineTimer)
  quizWS.disconnect()
  quizWS.clearHandlers()
})
</script>

<style scoped src="../styles/quiz-host.css"></style>
<style scoped>
.simple-quiz-host-screen {
  min-height: 100vh;
  min-height: 100dvh;
  height: auto;
  overflow-y: auto;
  overflow-x: clip;
}

.sqh-topbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.sqh-top-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-block-size: 36px;
  padding: 6px 11px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid var(--admin-border-strong, rgba(255, 255, 255, 0.22));
  background: var(--admin-surface, rgba(255, 255, 255, 0.08));
  color: var(--admin-text, #ffffff);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color 0.15s, border-color 0.15s;
}

.sqh-top-btn:hover {
  background: var(--admin-surface-hover, rgba(255, 255, 255, 0.16));
}

.sqh-top-btn.is-active {
  border-color: var(--admin-primary, #4c7cf0);
  background: var(--admin-primary-soft, rgba(76, 124, 240, 0.2));
  color: var(--admin-primary, #9db9fb);
}

.host-error {
  color: var(--admin-danger, var(--app-rose-ink, #eea3ab));
  text-align: center;
  margin: 0;
}

.lobby-actions { flex-wrap: wrap; gap: 10px; }
.judge-url { font-size: 11px; color: var(--admin-primary, var(--app-accent)); word-break: break-all; overflow-wrap: anywhere; }

/* Active Console Container */
.sqh-workspace {
  align-items: stretch;
  padding: 12px 20px 28px;
}

.sqh-shell {
  width: 100%;
  max-width: 1240px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* Participants Collapsible Panel */
.sqh-participants-panel {
  background: var(--admin-surface, #1e2026);
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.12));
  color: var(--admin-text, #f1f3f5);
  border-radius: var(--admin-radius-md, 12px);
  padding: 14px 16px;
  box-shadow: var(--admin-shadow, 0 8px 24px rgba(0, 0, 0, 0.18));
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sqh-panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.sqh-panel-head h4 {
  margin: 0;
  font-size: 14px;
  font-weight: 700;
}

.sqh-panel-head-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.sqh-search-input {
  padding: 6px 10px;
  border-radius: 8px;
  border: 1px solid var(--admin-border-strong, rgba(255, 255, 255, 0.2));
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.06));
  color: var(--admin-text, #f1f3f5);
  font: inherit;
  font-size: 13px;
  min-width: 180px;
}

.sqh-icon-close {
  appearance: none;
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.16));
  background: transparent;
  color: var(--admin-text-muted, #9aa0ab);
  border-radius: 8px;
  width: 32px;
  height: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.sqh-icon-close:hover {
  color: var(--admin-text, #ffffff);
  background: var(--admin-surface-hover, rgba(255, 255, 255, 0.08));
}

.sqh-participants-list {
  max-height: 240px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-right: 4px;
}

.prog-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  font-size: 13px;
  padding: 4px 0;
}

.sqh-player-name {
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.prog-row select {
  border: 1px solid var(--admin-border-strong, rgba(255, 255, 255, 0.2));
  background: var(--admin-surface-subtle, #2b2e36);
  color: var(--admin-text, #f1f3f5);
  border-radius: 8px;
  padding: 6px 10px;
  font: inherit;
  font-size: 13px;
  max-width: 320px;
}

/* Cue Rail */
.sqh-rail-wrap {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sqh-rail-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  font-size: 12.5px;
  color: var(--admin-text-muted, #9aa0ab);
  font-weight: 600;
}

.sqh-rail-legend {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  font-size: 12px;
}

.sqh-legend-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.sqh-legend-swatch {
  width: 10px;
  height: 4px;
  border-radius: 2px;
  display: inline-block;
}

.sqh-legend-swatch.is-graded {
  background: var(--admin-success, #22c55e);
}

.sqh-legend-swatch.is-pending {
  background: var(--admin-warning, #f59e0b);
}

.sqh-rail {
  display: flex;
  align-items: stretch;
  gap: 4px;
  overflow-x: auto;
  padding-bottom: 2px;
}

.sqh-cue-cell {
  flex: 1 0 32px;
  min-width: 32px;
  max-width: 56px;
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.14));
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.05));
  color: var(--admin-text-muted, #9aa0ab);
  border-radius: 8px;
  padding: 6px 2px 5px;
  font-size: 12px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  user-select: none;
}

.sqh-cue-cell.is-past {
  background: var(--admin-surface, #1e2026);
  color: var(--admin-text, #f1f3f5);
}

.sqh-cue-cell.is-current {
  background: var(--admin-primary-solid, #2563eb);
  border-color: var(--admin-primary-solid, #2563eb);
  color: #ffffff;
}

.sqh-cue-cell.is-next-hold {
  background: var(--admin-primary-soft, rgba(76, 124, 240, 0.16));
  border-color: var(--admin-primary, #4c7cf0);
  border-style: dashed;
  color: var(--admin-primary, #9db9fb);
}

.sqh-cue-bar {
  width: 68%;
  height: 3px;
  border-radius: 2px;
  background: transparent;
}

.sqh-cue-bar.is-graded {
  background: var(--admin-success, #22c55e);
}

.sqh-cue-bar.is-pending {
  background: var(--admin-warning, #f59e0b);
}

.sqh-cue-cell.is-current .sqh-cue-bar.is-graded,
.sqh-cue-cell.is-current .sqh-cue-bar.is-pending {
  background: rgba(255, 255, 255, 0.8);
}

.sqh-cue-act {
  flex: 0 0 auto;
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.14));
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.05));
  color: var(--admin-text-muted, #9aa0ab);
  border-radius: 8px;
  padding: 0 12px;
  font-size: 12px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  white-space: nowrap;
  user-select: none;
}

.sqh-cue-act.is-current {
  background: var(--admin-primary-solid, #2563eb);
  border-color: var(--admin-primary-solid, #2563eb);
  color: #ffffff;
}

.sqh-cue-act.is-ready:not(.is-current) {
  border-color: var(--admin-success, #22c55e);
  color: var(--admin-success, #22c55e);
}

/* Asymmetric 2-Zone Stage */
.sqh-stage {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) minmax(290px, 1fr);
  gap: 18px;
  align-items: start;
}

/* Left: Live Room Canvas */
.sqh-room {
  background: var(--admin-surface, #1c1e24);
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.12));
  border-radius: var(--admin-radius-lg, 14px);
  padding: 20px;
  box-shadow: var(--admin-shadow, 0 8px 28px rgba(0, 0, 0, 0.2));
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-height: 360px;
}

.sqh-room-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.sqh-phase-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 800;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  border: 1px solid var(--admin-border-strong, rgba(255, 255, 255, 0.2));
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.06));
  color: var(--admin-text, #f1f3f5);
}

.sqh-phase-pill.is-open {
  background: var(--admin-primary-soft, rgba(76, 124, 240, 0.18));
  border-color: var(--admin-primary-border, rgba(76, 124, 240, 0.5));
  color: var(--admin-primary, #9db9fb);
}

.sqh-phase-pill.is-locked,
.sqh-phase-pill.is-grading {
  background: var(--admin-warning-soft, rgba(245, 158, 11, 0.16));
  border-color: color-mix(in srgb, var(--admin-warning, #f59e0b) 48%, transparent);
  color: var(--admin-warning, #f59e0b);
}

.sqh-phase-pill.is-ready,
.sqh-phase-pill.is-published {
  background: var(--admin-success-soft, rgba(34, 197, 94, 0.16));
  border-color: color-mix(in srgb, var(--admin-success, #22c55e) 48%, transparent);
  color: var(--admin-success, #22c55e);
}

.sqh-pulse-dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: currentColor;
}

.sqh-room-counter {
  font-size: 13px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  color: var(--admin-text-muted, #9aa0ab);
  letter-spacing: 0.02em;
}

.sqh-room-counter.is-warn {
  color: var(--admin-warning, #f59e0b);
}

.sqh-paused-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-radius: 10px;
  background: var(--admin-warning-soft, rgba(245, 158, 11, 0.16));
  border: 1px solid color-mix(in srgb, var(--admin-warning, #f59e0b) 45%, transparent);
  color: var(--admin-warning, #f59e0b);
  font-size: 13.5px;
  font-weight: 700;
}

.sqh-between-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 10px;
  padding: 20px 6px;
}

.sqh-room-title {
  margin: 0;
  font-size: clamp(1.25rem, 1rem + 1.2vw, 1.75rem);
  font-weight: 800;
  line-height: 1.25;
  color: var(--admin-text, #ffffff);
}

.sqh-room-sub {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.5;
  color: var(--admin-text-muted, #9aa0ab);
}

.sqh-question-surface {
  flex: 1;
  min-height: 200px;
  height: auto;
  border-radius: 12px;
  box-shadow: none;
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.1));
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.03));
}

.sqh-question-surface:not(.has-image) {
  align-items: flex-start;
  justify-content: center;
  padding: 22px 24px;
  text-align: left;
}

.sqh-question-surface.has-image {
  min-height: 280px;
}

.sqh-question-copy {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 100%;
}

.sqh-question-text {
  font-size: clamp(1.35rem, 1rem + 1.4vw, 2rem);
  line-height: 1.26;
  font-weight: 800;
  letter-spacing: -0.02em;
  text-align: left;
}

/* Inline Audio Strip (non-competing with the primary blue step button) */
.sqh-audio-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.05));
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.12));
}

.sqh-audio-main {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.sqh-audio-play-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 13px;
  border-radius: 8px;
  border: 1px solid var(--admin-text, #ffffff);
  background: var(--admin-text, #ffffff);
  color: var(--admin-bg, #121212);
  font: inherit;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  white-space: nowrap;
}

.sqh-audio-play-btn.is-playing {
  background: var(--admin-danger, #dc2626);
  border-color: var(--admin-danger, #dc2626);
  color: #ffffff;
}

.sqh-audio-clips {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.sqh-clip-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 6px 10px;
  border-radius: 8px;
  border: 1px solid var(--admin-border-strong, rgba(255, 255, 255, 0.2));
  background: var(--admin-surface, #1e2026);
  color: var(--admin-text, #f1f3f5);
  font: inherit;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}

.sqh-clip-chip:hover:not(.is-active) {
  background: var(--admin-surface-hover, rgba(255, 255, 255, 0.1));
}

.sqh-clip-chip.is-active {
  border-color: var(--admin-primary, #4c7cf0);
  background: var(--admin-primary-soft, rgba(76, 124, 240, 0.2));
  color: var(--admin-primary, #9db9fb);
}

.sqh-audio-meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.sqh-audio-route {
  font-size: 12px;
  font-weight: 600;
  color: var(--admin-text-muted, #9aa0ab);
}

/* Revealed Answer */
.reveal-card {
  background: var(--admin-success-soft, var(--app-mint-bg, rgba(34, 197, 94, 0.14)));
  border: 1px solid var(--admin-success, var(--app-mint-ink, #22c55e));
  color: var(--admin-text, var(--app-ink, #f1f3f5));
  border-radius: var(--admin-radius-sm, 10px);
  padding: 12px 14px;
  margin-top: 0;
  font-weight: 700;
}

.sqh-reveal-box {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.sqh-reveal-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--admin-success, #22c55e);
}

.sqh-reveal-value {
  font-size: 15px;
  font-weight: 800;
}

/* Grading Stage (Act 2) */
.sqh-grading-stage {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.sqh-grading-hero {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.sqh-grading-big {
  font-size: 36px;
  font-weight: 900;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  color: var(--admin-text, #ffffff);
}

.sqh-grading-big span {
  font-size: 18px;
  font-weight: 700;
  color: var(--admin-text-muted, #9aa0ab);
}

.sqh-done-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--admin-success-soft, rgba(34, 197, 94, 0.14));
  border: 1px solid color-mix(in srgb, var(--admin-success, #22c55e) 50%, transparent);
  color: var(--admin-success, #22c55e);
  font-size: 13.5px;
  font-weight: 700;
}

.sqh-pending-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sqh-pending-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.04));
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.1));
  font-size: 13px;
}

.sqh-pending-copy {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}

.sqh-pending-copy strong {
  font-variant-numeric: tabular-nums;
  flex-shrink: 0;
}

.sqh-pending-copy span {
  color: var(--admin-text-muted, #9aa0ab);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sqh-pending-tags {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.sqh-pending-tag {
  font-size: 11.5px;
  font-weight: 700;
  padding: 3px 8px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--admin-warning, #f59e0b) 55%, transparent);
  background: var(--admin-warning-soft, rgba(245, 158, 11, 0.14));
  color: var(--admin-warning, #f59e0b);
  white-space: nowrap;
}

.sqh-pending-tag.is-subtle {
  border-color: var(--admin-border-strong, rgba(255, 255, 255, 0.2));
  background: transparent;
  color: var(--admin-text-muted, #9aa0ab);
}

/* Results Stage (Act 3) */
.sqh-leaderboard {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 340px;
  overflow-y: auto;
}

.sqh-lb-row {
  display: grid;
  grid-template-columns: 32px 1fr auto;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.04));
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.1));
  font-size: 14px;
  font-weight: 700;
}

.sqh-lb-row.is-top {
  border-color: var(--admin-primary, #4c7cf0);
  background: var(--admin-primary-soft, rgba(76, 124, 240, 0.12));
}

.sqh-lb-row.is-changed {
  border-color: var(--admin-warning, #f59e0b);
}

.sqh-lb-rank {
  text-align: center;
  font-variant-numeric: tabular-nums;
  color: var(--admin-text-muted, #9aa0ab);
}

.sqh-lb-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sqh-lb-score-wrap {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.sqh-lb-score {
  font-variant-numeric: tabular-nums;
  color: var(--admin-primary, #9db9fb);
}

.sqh-lb-diff {
  font-size: 11.5px;
  font-weight: 700;
  padding: 2px 7px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--admin-warning, #f59e0b) 55%, transparent);
  background: var(--admin-warning-soft, rgba(245, 158, 11, 0.14));
  color: var(--admin-warning, #f59e0b);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

/* Right: Single-Step Command Dock */
.sqh-dock {
  background: var(--admin-surface, #1c1e24);
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.12));
  border-radius: var(--admin-radius-lg, 14px);
  padding: 20px;
  box-shadow: var(--admin-shadow, 0 8px 28px rgba(0, 0, 0, 0.2));
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 18px;
}

.sqh-meter {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sqh-meter-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
}

.sqh-meter-num {
  font-size: 38px;
  font-weight: 900;
  line-height: 1;
  letter-spacing: -0.03em;
  font-variant-numeric: tabular-nums;
  color: var(--admin-text, #ffffff);
}

.sqh-meter-num small {
  font-size: 18px;
  font-weight: 700;
  color: var(--admin-text-muted, #9aa0ab);
}

.sqh-meter-timer {
  font-size: 15px;
  padding: 5px 10px;
  border-radius: 8px;
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.16));
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.06));
}

.sqh-meter-chip {
  font-size: 12.5px;
  font-weight: 800;
  padding: 4px 10px;
  border-radius: 8px;
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.16));
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.06));
  color: var(--admin-text-muted, #9aa0ab);
}

.sqh-meter-chip.is-ready {
  border-color: color-mix(in srgb, var(--admin-success, #22c55e) 50%, transparent);
  background: var(--admin-success-soft, rgba(34, 197, 94, 0.14));
  color: var(--admin-success, #22c55e);
}

.sqh-meter-caption {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--admin-text-muted, #9aa0ab);
}

.sqh-progress-track {
  width: 100%;
  height: 8px;
  border-radius: 999px;
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.08));
  border: 1px solid var(--admin-border, rgba(255, 255, 255, 0.1));
  overflow: hidden;
}

.sqh-progress-fill {
  height: 100%;
  border-radius: 999px;
  background: var(--admin-primary-solid, #2563eb);
  transition: width 0.25s ease;
}

.sqh-progress-fill.is-done {
  background: var(--admin-success-solid, #16a34a);
}

/* Action Stack */
.sqh-actions {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sqh-kicker {
  font-size: 11px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--admin-text-muted, #9aa0ab);
}

.sqh-primary-btn {
  appearance: none;
  width: 100%;
  border: none;
  border-radius: 12px;
  padding: 15px 18px;
  background: var(--admin-primary-solid, #2563eb);
  color: #ffffff;
  font: inherit;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 3px;
  text-align: left;
  transition: background-color 0.15s, transform 0.1s, opacity 0.15s;
}

.sqh-primary-btn:hover:not(:disabled) {
  background: var(--admin-primary-hover, #1d4ed8);
}

.sqh-primary-btn:active:not(:disabled) {
  transform: translateY(1px);
}

.sqh-primary-btn.is-success {
  background: var(--admin-success-solid, #16a34a);
  color: #ffffff;
}

.sqh-primary-btn.is-success:hover:not(:disabled) {
  opacity: 0.92;
}

.sqh-primary-btn:disabled {
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.08));
  color: var(--admin-text-muted, #9aa0ab);
  border: 1px solid var(--admin-border-strong, rgba(255, 255, 255, 0.16));
  cursor: not-allowed;
}

.sqh-primary-label {
  font-size: 16px;
  font-weight: 800;
  line-height: 1.25;
}

.sqh-primary-sub {
  font-size: 12.5px;
  font-weight: 600;
  opacity: 0.88;
}

.sqh-secondary-btn {
  appearance: none;
  width: 100%;
  border: 1px solid var(--admin-border-strong, rgba(255, 255, 255, 0.22));
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.05));
  color: var(--admin-text, #f1f3f5);
  border-radius: 10px;
  padding: 11px 14px;
  font: inherit;
  font-size: 13.5px;
  font-weight: 700;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  text-align: left;
  transition: background-color 0.15s, border-color 0.15s;
}

.sqh-secondary-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, rgba(255, 255, 255, 0.1));
  border-color: var(--admin-primary, #4c7cf0);
}

.sqh-secondary-btn.is-subtle {
  opacity: 0.78;
}

.sqh-secondary-btn.is-alert {
  border-color: var(--admin-warning, #f59e0b);
  background: var(--admin-warning-soft, rgba(245, 158, 11, 0.14));
  color: var(--admin-warning, #f59e0b);
}

.sqh-secondary-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.sqh-secondary-badge {
  font-size: 11px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 999px;
  border: 1px solid currentColor;
  white-space: nowrap;
}

/* Dock Footer + Overflow Menu */
.sqh-dock-footer {
  border-top: 1px solid var(--admin-border, rgba(255, 255, 255, 0.12));
  padding-top: 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.sqh-judge-pulse {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--admin-text-muted, #9aa0ab);
}

.sqh-mini-dot {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  background: var(--admin-warning, #f59e0b);
  flex-shrink: 0;
}

.sqh-mini-dot.is-ready {
  background: var(--admin-success, #22c55e);
}

.sqh-more-wrap {
  position: relative;
}

.sqh-more-btn {
  appearance: none;
  border: 1px solid var(--admin-border-strong, rgba(255, 255, 255, 0.2));
  background: transparent;
  color: var(--admin-text-muted, #9aa0ab);
  border-radius: 8px;
  padding: 6px 10px;
  font: inherit;
  font-size: 12.5px;
  font-weight: 700;
  cursor: pointer;
  white-space: nowrap;
}

.sqh-more-btn:hover {
  color: var(--admin-text, #ffffff);
  background: var(--admin-surface-hover, rgba(255, 255, 255, 0.08));
}

.sqh-more-menu {
  position: absolute;
  right: 0;
  bottom: calc(100% + 8px);
  min-width: 240px;
  background: var(--admin-surface, #1e2026);
  border: 1px solid var(--admin-border-strong, rgba(255, 255, 255, 0.2));
  border-radius: 10px;
  padding: 6px;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.28);
  display: flex;
  flex-direction: column;
  gap: 2px;
  z-index: 40;
}

.sqh-more-item {
  appearance: none;
  border: none;
  background: transparent;
  color: var(--admin-text, #f1f3f5);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  padding: 9px 10px;
  border-radius: 7px;
  text-align: left;
  cursor: pointer;
}

.sqh-more-item:hover:not(:disabled) {
  background: var(--admin-surface-hover, rgba(255, 255, 255, 0.1));
}

.sqh-more-item.is-danger {
  color: var(--admin-danger, #f87171);
}

.sqh-more-item:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* Admin appearance theme integration (preserving screen isolation) */
:global(html[data-admin-appearance="true"] .simple-quiz-host-screen .grading-card) {
  background: var(--admin-surface) !important;
  border: 1px solid var(--admin-border) !important;
  color: var(--admin-text) !important;
  box-shadow: var(--admin-shadow) !important;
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

:global(html[data-admin-appearance="true"] .simple-quiz-host-screen .sqh-question-surface:not(.has-image)) {
  background: var(--admin-surface-subtle) !important;
  border-color: var(--admin-border) !important;
  box-shadow: none !important;
}

.sqh-top-btn:focus-visible,
.sqh-primary-btn:focus-visible,
.sqh-secondary-btn:focus-visible,
.sqh-more-btn:focus-visible,
.sqh-more-item:focus-visible,
.sqh-audio-play-btn:focus-visible,
.sqh-clip-chip:focus-visible,
.sqh-icon-close:focus-visible {
  outline: 2px solid var(--admin-focus, var(--admin-primary, #4c7cf0));
  outline-offset: 2px;
}

@media (max-width: 900px) {
  .sqh-workspace {
    padding: 10px 14px calc(28px + env(safe-area-inset-bottom, 0px));
  }

  .sqh-stage {
    grid-template-columns: 1fr;
  }

  .sqh-room {
    min-height: 220px;
  }

  .sqh-dock {
    position: sticky;
    bottom: 0;
    z-index: 25;
    padding: 14px 16px calc(14px + env(safe-area-inset-bottom, 0px));
    gap: 12px;
    box-shadow: 0 -8px 24px rgba(0, 0, 0, 0.18);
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
    max-width: none;
    min-block-size: 44px;
    font-size: 16px;
    box-sizing: border-box;
  }

  .sqh-top-btn,
  .sqh-primary-btn,
  .sqh-secondary-btn,
  .sqh-more-btn,
  .sqh-audio-play-btn {
    min-block-size: 44px;
  }
}

@media (pointer: coarse) {
  .copy-link-btn,
  .start-btn,
  .sqh-top-btn,
  .sqh-primary-btn,
  .sqh-secondary-btn,
  .sqh-more-btn,
  .sqh-more-item,
  .prog-row select {
    min-block-size: 44px;
  }
}
</style>
