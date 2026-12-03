<template>
  <main
    class="sg-screen"
    :class="[`sg-screen--${accent}`, rootClass]"
  >
    <header class="sg-topbar">
      <router-link
        to="/play"
        class="sg-back-btn"
        :data-testid="`${testIdPrefix}-back-hub`"
      >
        <AppIcon name="arrowLeft" :size="16" aria-hidden="true" />
        <span>{{ $t('solo.play.back_to_hub') }}</span>
      </router-link>

      <div
        v-if="phase !== 'playing'"
        class="sg-lang-group"
        role="group"
        :aria-label="$t('solo.common.language_label')"
      >
        <button
          v-for="lang in LANGS"
          :key="lang"
          type="button"
          class="sg-lang-pill"
          :class="{ 'is-active': activeLocale === lang }"
          :data-testid="`${testIdPrefix}-lang-${lang}`"
          @click="emit('change-lang', lang)"
        >
          {{ lang.toUpperCase() }}
        </button>
      </div>
    </header>

    <!-- Setup Phase -->
    <section
      v-if="phase === 'setup'"
      class="sg-card"
      :data-testid="`${testIdPrefix}-setup-card`"
    >
      <div class="sg-card__header">
        <div class="sg-card__icon">
          <slot name="icon">
            <AppIcon name="book" :size="26" aria-hidden="true" />
          </slot>
        </div>
        <div>
          <h1 class="sg-card__title">{{ title }}</h1>
          <p v-if="subtitle" class="sg-card__subtitle">{{ subtitle }}</p>
        </div>
      </div>

      <div class="sg-meta-bar">
        <div class="sg-meta-bar__left">
          <span v-if="activeTranslation" class="sg-translation-badge">
            {{ activeTranslation }}
          </span>
          <span v-if="metaLoading" class="sg-meta-status">
            {{ $t('common.loading') }}
          </span>
          <span v-else-if="metaError" class="sg-meta-error">
            {{ metaError }}
            <button
              type="button"
              class="sg-inline-retry"
              @click="emit('retry-meta')"
            >
              {{ $t('common.retry') }}
            </button>
          </span>
          <span v-else-if="metaCountText" class="sg-meta-count">
            {{ metaCountText }}
          </span>
          <slot name="meta-extra" />
        </div>

        <span
          v-if="judgeMode"
          class="sg-judge-badge"
          :class="`is-${judgeMode}`"
          :data-testid="`${testIdPrefix}-judge-badge`"
        >
          {{ judgeLabel }}
        </span>
      </div>

      <slot name="setup" />

      <div v-if="startError" class="sg-error-banner" role="alert">
        {{ startError }}
      </div>

      <div v-if="!hideDefaultStart" class="sg-setup-actions">
        <button
          type="button"
          class="sg-primary-btn"
          :disabled="starting || startDisabled"
          :data-testid="`${testIdPrefix}-start-btn`"
          @click="emit('start')"
        >
          {{ starting ? $t('common.loading') : (startLabel || $t('solo.play.start')) }}
        </button>
        <slot name="setup-actions" />
      </div>
    </section>

    <!-- Playing Phase -->
    <template v-else-if="phase === 'playing'">
      <slot v-if="hideDefaultPlayCard" name="playing" />

      <section
        v-else
        class="sg-card sg-card--playing"
        :data-testid="`${testIdPrefix}-play-card`"
      >
        <div class="sg-hud">
          <div class="sg-hud__left">
            <span
              v-if="progressText"
              class="sg-hud__progress"
              :data-testid="`${testIdPrefix}-progress`"
            >
              {{ progressText }}
            </span>
            <slot name="hud-left" />
          </div>

          <div class="sg-hud__right">
            <slot name="hud-badges" />
            <span
              v-if="streak !== null && streak !== undefined"
              class="sg-badge"
              :data-testid="`${testIdPrefix}-streak`"
            >
              {{ $t('solo.play.streak_label', { count: streak }) }}
            </span>
            <span
              v-if="score !== null && score !== undefined"
              class="sg-badge"
              :data-testid="`${testIdPrefix}-score`"
            >
              {{ $t('solo.play.score_label', { score }) }}
            </span>
            <button
              type="button"
              class="sg-quit-btn"
              :data-testid="`${testIdPrefix}-quit-btn`"
              @click="emit('quit')"
            >
              {{ $t('solo.play.quit') }}
            </button>
          </div>
        </div>

        <div
          v-if="progressPercent !== null && progressPercent !== undefined"
          class="sg-progress-track"
        >
          <div
            class="sg-progress-fill"
            :style="{ width: `${Math.max(0, Math.min(100, progressPercent))}%` }"
          />
        </div>

        <div v-if="showTimer" class="sg-timer-bar">
          <div class="sg-timer-bar__track">
            <div
              class="sg-timer-bar__fill"
              :class="{ 'is-urgent': timerPercent <= 25 }"
              :style="{ width: `${Math.max(0, Math.min(100, timerPercent))}%` }"
            />
          </div>
          <span
            class="sg-timer-bar__label"
            :data-testid="`${testIdPrefix}-timer`"
          >
            {{ timerLabel }}
          </span>
        </div>

        <div v-if="submitError" class="sg-error-banner" role="alert">
          <span>{{ submitError }}</span>
          <button
            v-if="sessionExpired"
            type="button"
            class="sg-btn sg-btn--ghost sg-btn--sm"
            @click="$emit('change-mode')"
          >
            {{ $t('solo.play.start_new_game', 'Start a new game') }}
          </button>
        </div>

        <slot name="playing" />
      </section>
    </template>

    <!-- Finished Phase -->
    <section
      v-else-if="phase === 'finished'"
      class="sg-card sg-card--centered"
      :data-testid="`${testIdPrefix}-finished-card`"
    >
      <template v-if="!hideDefaultFinishedHeader">
        <div class="sg-card__icon sg-card__icon--lg sg-card__icon--trophy">
          <slot name="finished-icon">
            <AppIcon name="trophy" :size="30" aria-hidden="true" />
          </slot>
        </div>

        <div>
          <h1 class="sg-card__title">{{ finishedTitle }}</h1>
          <p v-if="finishedSubtitle" class="sg-card__subtitle">{{ finishedSubtitle }}</p>
        </div>
      </template>

      <div
        v-if="leaderboardResult"
        class="sg-badge"
        :data-testid="`${testIdPrefix}-leaderboard-result`"
      >
        <span v-if="leaderboardResult.isNewBest">
          {{ $t('solo.summary.new_best') }}
        </span>
        <span v-if="leaderboardResult.rank">
          {{ $t('solo.summary.rank_label', { rank: leaderboardResult.rank }) }}
        </span>
      </div>

      <!-- Inline guest claim card when run finished without a solo nickname -->
      <div
        v-if="showClaimCard"
        class="sg-claim-card"
        :data-testid="`${testIdPrefix}-claim-card`"
      >
        <div class="sg-claim-card__text">
          <p class="sg-claim-card__title">{{ $t('solo.claim.title') }}</p>
          <p class="sg-claim-card__desc">{{ $t('solo.claim.description') }}</p>
        </div>
        <button
          type="button"
          class="sg-primary-btn"
          :disabled="claiming"
          :data-testid="`${testIdPrefix}-claim-btn`"
          @click="handleClaimClick"
        >
          {{ claiming ? $t('common.saving') : $t('solo.claim.action') }}
        </button>
      </div>

      <div v-if="claimError" class="sg-error-banner" role="alert">
        {{ claimError }}
      </div>

      <slot name="finished-stats" />
      <slot name="finished-extra" />

      <div class="sg-finished-actions">
        <slot name="finished-actions">
          <button
            type="button"
            class="sg-primary-btn"
            :data-testid="`${testIdPrefix}-play-again-btn`"
            @click="emit('play-again')"
          >
            {{ $t('solo.play.play_again') }}
          </button>
          <button
            type="button"
            class="sg-secondary-btn"
            :data-testid="`${testIdPrefix}-change-mode-btn`"
            @click="emit('change-mode')"
          >
            {{ $t('solo.play.change_mode') }}
          </button>
          <router-link to="/play" class="sg-secondary-btn">
            {{ $t('solo.play.back_to_hub') }}
          </router-link>
        </slot>
      </div>
    </section>

    <SoloNicknameModal
      :open="nicknameModalOpen"
      :initial-name="player?.displayName || ''"
      theme="warm"
      @close="nicknameModalOpen = false"
      @saved="handleNicknameSaved"
    />
  </main>
</template>

<script setup>
import { computed, ref } from 'vue'
import AppIcon from './AppIcon.vue'
import SoloNicknameModal from './SoloNicknameModal.vue'

const LANGS = ['en', 'ru', 'ro']

const props = defineProps({
  phase: { type: String, required: true },
  accent: { type: String, default: 'terracotta' },
  rootClass: { type: String, default: '' },
  testIdPrefix: { type: String, default: 'sg' },
  title: { type: String, default: '' },
  subtitle: { type: String, default: '' },
  activeLocale: { type: String, default: 'en' },
  activeTranslation: { type: String, default: '' },
  metaLoading: { type: Boolean, default: false },
  metaError: { type: String, default: '' },
  metaCountText: { type: String, default: '' },
  judgeMode: { type: String, default: '' },
  judgeLabel: { type: String, default: '' },
  starting: { type: Boolean, default: false },
  startDisabled: { type: Boolean, default: false },
  startLabel: { type: String, default: '' },
  startError: { type: String, default: '' },
  submitError: { type: String, default: '' },
  hideDefaultStart: { type: Boolean, default: false },
  hideDefaultPlayCard: { type: Boolean, default: false },
  hideDefaultFinishedHeader: { type: Boolean, default: false },
  progressText: { type: String, default: '' },
  progressPercent: { type: Number, default: null },
  showTimer: { type: Boolean, default: false },
  timerPercent: { type: Number, default: 100 },
  timerLabel: { type: String, default: '' },
  score: { type: Number, default: null },
  streak: { type: Number, default: null },
  finishedTitle: { type: String, default: '' },
  finishedSubtitle: { type: String, default: '' },
  leaderboardResult: { type: Object, default: null },
  player: { type: Object, default: null },
  claiming: { type: Boolean, default: false },
  claimError: { type: String, default: '' },
  sessionId: { type: String, default: '' },
  leaderboardEnabled: { type: Boolean, default: true },
  sessionExpired: { type: Boolean, default: false }
})

const emit = defineEmits([
  'change-lang',
  'retry-meta',
  'start',
  'quit',
  'play-again',
  'change-mode',
  'claim-score'
])

const nicknameModalOpen = ref(false)

const showClaimCard = computed(() => {
  return Boolean(props.sessionId && props.leaderboardEnabled && !props.leaderboardResult)
})

function handleClaimClick() {
  if (props.player?.id) {
    emit('claim-score', props.player)
    return
  }
  nicknameModalOpen.value = true
}

function handleNicknameSaved(savedPlayer) {
  nicknameModalOpen.value = false
  emit('claim-score', savedPlayer)
}
</script>

<style scoped>
.sg-setup-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}
</style>
