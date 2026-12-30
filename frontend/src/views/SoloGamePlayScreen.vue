<template>
  <div class="solo-play-screen" :class="{ 'solo-play-screen--wrong-pictures': game?.gameType === 'wrong_pictures' }">
    <div class="solo-play-screen__bg"></div>

    <div class="solo-play-screen__container">
      <!-- Top Bar (Lobby & Summary) -->
      <div v-if="phase !== 'playing'" class="solo-topbar">
        <router-link to="/play" class="solo-back-link">
          <AppIcon name="arrowLeft" :size="18" />
          <span>{{ $t('solo.play.back_to_games') }}</span>
        </router-link>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="solo-state-card" role="status">
        <div class="solo-spinner" aria-hidden="true"></div>
        <p>{{ $t('solo.play.loading_game') }}</p>
      </div>

      <!-- Error State -->
      <div v-else-if="loadError" class="solo-state-card" role="alert">
        <AppIcon name="alert" :size="36" class="solo-state-card__icon" />
        <p>{{ loadError }}</p>
        <router-link to="/play" class="solo-btn solo-btn--ghost">
          {{ $t('solo.play.back_to_games') }}
        </router-link>
      </div>

      <!-- Lobby State -->
      <div v-else-if="phase === 'lobby' && game" class="solo-lobby">
        <!-- Resume In-Progress Run Banner -->
        <div v-if="pendingResumeRun" class="solo-resume-card" role="region" :aria-label="$t('solo.play.resume_title')">
          <div class="solo-resume-card__info">
            <h3>{{ $t('solo.play.resume_title') }}</h3>
            <p>
              {{
                $t(
                  'solo.play.resume_desc',
                  { current: (pendingResumeRun.currentIndex || 0) + 1, total: pendingResumeRun.totalQuestions || game.questionCount })
              }}
            </p>
          </div>
          <div class="solo-resume-card__actions">
            <button type="button" class="solo-btn solo-btn--primary" @click="resumePendingRun">
              <AppIcon name="play" :size="16" />
              <span>{{ $t('solo.play.resume_btn') }}</span>
            </button>
            <button type="button" class="solo-btn solo-btn--ghost" @click="discardPendingRun">
              {{ $t('solo.play.discard_run_btn') }}
            </button>
          </div>
        </div>

        <!-- Game Hero Card -->
        <section class="solo-lobby-card">
          <div class="solo-lobby-card__badges">
            <span class="solo-chip solo-chip--type">{{ gameTypeLabel }}</span>
            <span class="solo-chip">
              {{ $t('solo.play.question_count', { count: game.questionCount || 0 }) }}
            </span>
            <span class="solo-chip">
              {{ useTimers ? $t('solo.play.rules_timed') : $t('solo.play.rules_untimed') }}
            </span>
            <span class="solo-chip">
              {{ game.leaderboardEnabled ? $t('solo.play.rules_leaderboard_on') : $t('solo.play.rules_leaderboard_off') }}
            </span>
          </div>

          <h1 class="solo-lobby-card__title">{{ soloGameDisplay(game, $t).title }}</h1>
          <p v-if="soloGameDisplay(game, $t).description" class="solo-lobby-card__desc">{{ soloGameDisplay(game, $t).description }}</p>

          <!-- Player Identity -->
          <div class="solo-player-box">
            <div v-if="player" class="solo-player-box__active">
              <span>
                {{ $t('solo.play.playing_as', { name: player.displayName }) }}
              </span>
              <span aria-hidden="true">·</span>
              <button type="button" class="solo-link-btn" @click="nicknameModalOpen = true">
                {{ $t('solo.play.change_nickname') }}
              </button>
            </div>

            <div v-else class="solo-player-box__inline">
              <label for="solo-inline-nickname" class="solo-player-box__label">
                {{ $t('solo.play.nickname_label') }}
              </label>
              <input
                id="solo-inline-nickname"
                v-model="inlineNickname"
                type="text"
                maxlength="40"
                class="solo-nickname-input"
                :placeholder="$t('solo.play.nickname_placeholder')"
                @keyup.enter="handleStartGame"
              />
            </div>
          </div>

          <p v-if="startError" class="solo-error" role="alert">{{ startError }}</p>

          <button
            type="button"
            class="solo-btn solo-btn--primary solo-btn--lg"
            :disabled="starting || (!player && !inlineNickname.trim())"
            @click="handleStartGame"
          >
            <AppIcon name="play" :size="18" />
            <span>{{ starting ? $t('solo.play.starting') : $t('solo.play.start_game') }}</span>
          </button>
        </section>

        <!-- Embedded Leaderboard -->
        <section v-if="game.leaderboardEnabled" class="solo-lobby-leaderboard">
          <h2 class="solo-section-title">{{ $t('solo.play.leaderboard') }}</h2>
          <SoloLeaderboardPanel
            theme="warm"
            :entries="leaderboardEntries"
            :caller-entry="callerEntry"
            :caller-player-id="player?.id || ''"
            :total="leaderboardTotal"
            :loading="leaderboardLoading"
            :has-more="leaderboardHasMore"
            @load-more="loadMoreLeaderboard"
          />
        </section>
      </div>

      <!-- Active Play State -->
      <SoloQuizPlayer
        v-else-if="phase === 'playing' && activeRun && game"
        :game="game"
        :run-id="activeRun.runId"
        :run-token="activeRun.runToken"
        :initial-state="activeRun"
        @completed="onRunCompleted"
        @quit="onRunQuit"
      />

      <!-- Post-Game Summary State -->
      <SoloPostGameSummary
        v-else-if="phase === 'summary' && summaryState"
        :game="game"
        :summary="summaryState.summary"
        :is-new-best="summaryState.isNewBest"
        :rank="summaryState.rank"
        :leaderboard-entries="leaderboardEntries"
        :caller-entry="callerEntry"
        :caller-player-id="player?.id || ''"
        :leaderboard-total="leaderboardTotal"
        :leaderboard-loading="leaderboardLoading"
        :leaderboard-has-more="leaderboardHasMore"
        @play-again="handlePlayAgain"
        @load-more-leaderboard="loadMoreLeaderboard"
      />
    </div>

    <SoloNicknameModal
      :open="nicknameModalOpen"
      :initial-name="player?.displayName || ''"
      theme="warm"
      @close="nicknameModalOpen = false"
      @saved="onNicknameSaved"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppIcon from '../components/AppIcon.vue'
import SoloLeaderboardPanel from '../components/SoloLeaderboardPanel.vue'
import SoloNicknameModal from '../components/SoloNicknameModal.vue'
import SoloQuizPlayer from '../components/SoloQuizPlayer.vue'
import SoloPostGameSummary from '../components/SoloPostGameSummary.vue'
import {
  createSoloPlayer,
  finishSoloRun,
  getSoloGame,
  getSoloLeaderboard,
  getSoloRun,
  getStoredSoloPlayer,
  startSoloRun
} from '../services/soloGames'
import { safeSessionGet, safeSessionRemove, safeSessionSet } from '../utils/storage'
import { soloGameDisplay } from '../utils/builtinSoloGames'

const route = useRoute()
const { t } = useI18n()

const slug = computed(() => String(route.params.slug || ''))
const storageKey = computed(() => `soloRun:${slug.value}`)

const loading = ref(true)
const loadError = ref('')
const starting = ref(false)
const startError = ref('')

const game = ref(null)
const player = ref(getStoredSoloPlayer())
const inlineNickname = ref('')
const nicknameModalOpen = ref(false)

const phase = ref('lobby') // 'lobby' | 'playing' | 'summary'
const pendingResumeRun = ref(null)
const activeRun = ref(null)
const summaryState = ref(null)

const leaderboardEntries = ref([])
const callerEntry = ref(null)
const leaderboardTotal = ref(0)
const leaderboardLoading = ref(false)
const leaderboardLimit = 25
const leaderboardOffset = ref(0)

let gameRequestSeq = 0
let lbRequestSeq = 0

const leaderboardHasMore = computed(() => leaderboardEntries.value.length < leaderboardTotal.value)
const useTimers = computed(() => game.value?.config?.useQuestionTimers !== false)

const gameTypeLabel = computed(() => {
  if (game.value?.gameType === 'wrong_pictures') {
    return t('solo.play.type_wrong_pictures')
  }
  return t('solo.play.type_quiz')
})

function readStoredRun() {
  const raw = safeSessionGet(storageKey.value, null)
  if (!raw) return null
  try {
    const parsed = JSON.parse(raw)
    if (parsed?.runId && parsed?.runToken) return parsed
  } catch {
    // ignore malformed session storage
  }
  return null
}

function saveStoredRun(runId, runToken) {
  safeSessionSet(storageKey.value, JSON.stringify({ runId, runToken }))
}

function clearStoredRun() {
  safeSessionRemove(storageKey.value)
}

async function fetchLeaderboard({ append = false } = {}) {
  const targetSlug = slug.value
  if (!targetSlug || game.value?.leaderboardEnabled === false) return
  const seq = ++lbRequestSeq
  leaderboardLoading.value = true
  try {
    const offset = append ? leaderboardOffset.value : 0
    const res = await getSoloLeaderboard(targetSlug, { limit: leaderboardLimit, offset })
    if (seq !== lbRequestSeq) return
    const entries = Array.isArray(res?.entries) ? res.entries : []
    leaderboardEntries.value = append ? [...leaderboardEntries.value, ...entries] : entries
    callerEntry.value = res?.callerEntry || null
    leaderboardTotal.value = Number(res?.total ?? leaderboardEntries.value.length)
    leaderboardOffset.value = offset + entries.length
  } catch {
    // Keep UI functional if leaderboard fetch fails
  } finally {
    if (seq === lbRequestSeq) {
      leaderboardLoading.value = false
    }
  }
}

async function loadMoreLeaderboard() {
  if (leaderboardLoading.value || !leaderboardHasMore.value) return
  await fetchLeaderboard({ append: true })
}

async function loadGameAndState() {
  const seq = ++gameRequestSeq
  lbRequestSeq++
  leaderboardLoading.value = false
  leaderboardEntries.value = []
  callerEntry.value = null
  leaderboardTotal.value = 0
  leaderboardOffset.value = 0

  const targetSlug = slug.value
  if (!targetSlug) {
    game.value = null
    loadError.value = t('solo.play.game_not_found')
    loading.value = false
    return
  }

  loading.value = true
  loadError.value = ''
  game.value = null
  phase.value = 'lobby'
  pendingResumeRun.value = null
  activeRun.value = null
  summaryState.value = null
  player.value = getStoredSoloPlayer()

  try {
    const fetchedGame = await getSoloGame(targetSlug)
    if (seq !== gameRequestSeq) return
    game.value = fetchedGame

    const tasks = []
    if (fetchedGame?.leaderboardEnabled !== false) {
      tasks.push(fetchLeaderboard({ append: false }))
    }

    const stored = readStoredRun()
    if (stored) {
      tasks.push(
        getSoloRun(stored.runId, stored.runToken)
          .then((runData) => {
            if (seq !== gameRequestSeq) return
            if (runData?.status === 'in_progress' && runData?.currentQuestion) {
              pendingResumeRun.value = {
                ...runData,
                runToken: stored.runToken
              }
            } else {
              clearStoredRun()
            }
          })
          .catch(() => {
            if (seq !== gameRequestSeq) return
            clearStoredRun()
          })
      )
    }

    await Promise.all(tasks)
  } catch (err) {
    if (seq !== gameRequestSeq) return
    loadError.value = err?.message || t('solo.play.load_failed')
  } finally {
    if (seq === gameRequestSeq) {
      loading.value = false
    }
  }
}

function resumePendingRun() {
  if (!pendingResumeRun.value) return
  activeRun.value = pendingResumeRun.value
  pendingResumeRun.value = null
  phase.value = 'playing'
}

async function discardPendingRun() {
  const pending = pendingResumeRun.value
  pendingResumeRun.value = null
  clearStoredRun()
  if (pending?.runId && pending?.runToken) {
    try {
      await finishSoloRun(pending.runId, pending.runToken)
    } catch {
      // ignore abandon error
    }
  }
}

async function handleStartGame() {
  if (starting.value || !game.value) return
  startError.value = ''
  starting.value = true

  try {
    if (!player.value) {
      const trimmed = inlineNickname.value.trim()
      if (!trimmed) {
        startError.value = t('solo.play.nickname_required')
        starting.value = false
        return
      }
      player.value = await createSoloPlayer(trimmed)
      inlineNickname.value = ''
    }

    if (pendingResumeRun.value) {
      await discardPendingRun()
    }

    const run = await startSoloRun(slug.value)
    saveStoredRun(run.runId, run.runToken)
    summaryState.value = null
    activeRun.value = run
    phase.value = 'playing'
  } catch (err) {
    startError.value = err?.code === 'service_busy' || err?.status === 503
      ? t('common.service_busy')
      : (err?.message || t('solo.play.start_failed'))
    if (!summaryState.value && phase.value === 'summary') {
      phase.value = 'lobby'
    }
  } finally {
    starting.value = false
  }
}

function onNicknameSaved(updatedPlayer) {
  player.value = updatedPlayer
  nicknameModalOpen.value = false
  if (game.value?.leaderboardEnabled !== false) {
    fetchLeaderboard({ append: false })
  }
}

function onRunCompleted(payload) {
  clearStoredRun()
  activeRun.value = null
  summaryState.value = {
    summary: payload.summary,
    isNewBest: Boolean(payload.isNewBest),
    rank: payload.rank ?? null
  }
  if (Array.isArray(payload.leaderboardTop) && payload.leaderboardTop.length) {
    leaderboardEntries.value = payload.leaderboardTop
  }
  phase.value = 'summary'
  if (game.value?.leaderboardEnabled !== false) {
    fetchLeaderboard({ append: false })
  }
}

function onRunQuit(res) {
  clearStoredRun()
  activeRun.value = null
  if (res?.summary) {
    onRunCompleted(res)
    return
  }
  phase.value = 'lobby'
  if (game.value?.leaderboardEnabled !== false) {
    fetchLeaderboard({ append: false })
  }
}

function handlePlayAgain() {
  handleStartGame()
}

watch(slug, () => {
  loadGameAndState()
})

onMounted(() => {
  loadGameAndState()
})
</script>

<style scoped>
.solo-play-screen {
  min-height: 100vh;
  min-height: 100dvh;
  background: var(--app-bg);
  color: var(--app-ink);
  font-family: var(--app-font);
  position: relative;
  padding: 24px 16px 48px;
}

.solo-play-screen__bg {
  display: none;
}

.solo-play-screen__container {
  position: relative;
  z-index: 1;
  width: min(100%, 880px);
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.solo-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.solo-back-link {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--app-ink);
  background: var(--app-card);
  border: 1px solid var(--app-border-strong);
  box-shadow: var(--app-shadow-soft);
  text-decoration: none;
  font-weight: 700;
  font-size: 0.9rem;
  min-height: 40px;
  padding: 7px 14px;
  border-radius: var(--app-radius-pill);
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.solo-back-link:hover {
  background: var(--app-surface-hover);
  border-color: var(--app-accent-border);
}

.solo-state-card {
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-md);
  box-shadow: var(--app-shadow-soft);
  padding: 40px 24px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  color: var(--app-ink);
}

.solo-state-card__icon {
  color: var(--app-rose-ink);
}

.solo-spinner {
  width: 34px;
  height: 34px;
  border: 3px solid var(--app-border);
  border-top-color: var(--app-accent);
  border-radius: 50%;
  animation: solo-spin 0.8s linear infinite;
}

@keyframes solo-spin {
  to { transform: rotate(360deg); }
}

.solo-lobby {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.solo-resume-card {
  background: var(--app-accent-soft);
  border: 1px solid var(--app-accent-border);
  border-radius: var(--app-radius-md);
  padding: 18px 20px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
}

.solo-resume-card__info h3 {
  margin: 0 0 4px;
  font-size: 1.05rem;
  font-weight: 800;
  color: var(--app-ink);
}

.solo-resume-card__info p {
  margin: 0;
  color: var(--app-muted);
  font-size: 0.9rem;
}

.solo-resume-card__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.solo-lobby-card {
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-md);
  box-shadow: var(--app-shadow-soft);
  padding: 28px 24px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 16px;
}

.solo-lobby-card__badges {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.solo-chip {
  padding: 5px 12px;
  border-radius: var(--app-radius-pill);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  color: var(--app-muted);
  font-size: 0.8rem;
  font-weight: 700;
}

.solo-chip--type {
  background: var(--app-accent-soft);
  border-color: var(--app-accent-border);
  color: var(--app-accent-deep);
}

.solo-lobby-card__title {
  margin: 0;
  font-size: clamp(1.6rem, 4vw, 2.2rem);
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--app-ink);
}

.solo-lobby-card__desc {
  margin: 0;
  color: var(--app-muted);
  line-height: 1.55;
}

.solo-player-box {
  width: 100%;
  padding-top: 6px;
}

.solo-player-box__active {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 10px 14px;
  border-radius: var(--app-radius-sm);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  color: var(--app-ink);
  font-weight: 600;
}

.solo-link-btn {
  background: none;
  border: none;
  color: var(--app-accent-deep);
  font-weight: 700;
  cursor: pointer;
  padding: 4px 6px;
  text-decoration: underline;
}

.solo-player-box__inline {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-width: 380px;
  padding: 14px 16px;
  border-radius: var(--app-radius-sm);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
}

.solo-player-box__label {
  font-size: 0.9rem;
  font-weight: 700;
  color: var(--app-muted);
}

.solo-nickname-input {
  min-height: 44px;
  padding: 10px 14px;
  border-radius: var(--app-radius-sm);
  background: var(--app-card);
  border: 1.5px solid var(--app-border-strong);
  color: var(--app-ink);
  font-size: 1rem;
  outline: none;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.solo-nickname-input::placeholder {
  color: var(--app-muted);
  opacity: 1;
}

.solo-nickname-input:focus {
  background: var(--app-input-focus);
  border-color: var(--app-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 20%, transparent);
}

.solo-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 44px;
  padding: 10px 20px;
  border-radius: var(--app-radius-pill);
  font-weight: 700;
  font-size: 0.95rem;
  border: 1px solid transparent;
  cursor: pointer;
  text-decoration: none;
  transition: background-color 0.15s ease, border-color 0.15s ease, transform 0.15s ease;
}

.solo-btn--lg {
  min-height: 48px;
  padding: 12px 26px;
  font-size: 1rem;
}

.solo-btn--primary {
  background: var(--app-accent-solid);
  color: #ffffff;
  box-shadow: var(--app-shadow-btn);
}

.solo-btn--primary:hover:not(:disabled) {
  background: var(--app-accent-hover);
}

.solo-btn--primary:disabled {
  background: var(--app-surface);
  border-color: var(--app-border);
  color: var(--app-dim);
  box-shadow: none;
  cursor: not-allowed;
}

.solo-btn--ghost {
  background: var(--app-card);
  border-color: var(--app-border-strong);
  color: var(--app-ink);
}

.solo-btn--ghost:hover:not(:disabled) {
  background: var(--app-surface-hover);
}

.solo-lobby-leaderboard {
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-md);
  box-shadow: var(--app-shadow-soft);
  padding: 20px;
}

.solo-section-title {
  margin: 0 0 14px;
  font-size: 1.05rem;
  font-weight: 800;
  color: var(--app-ink);
}

.solo-error {
  margin: 0;
  padding: 10px 14px;
  border-radius: var(--app-radius-sm);
  background: var(--app-rose-bg);
  color: var(--app-rose-ink);
  font-weight: 600;
}
</style>
