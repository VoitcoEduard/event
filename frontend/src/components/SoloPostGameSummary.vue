<template>
  <section class="solo-summary" aria-labelledby="solo-summary-title">
    <div class="solo-summary__card">
      <div v-if="isNewBest" class="solo-summary__best-badge" role="status">
        <AppIcon name="crown" :size="18" />
        <span>{{ $t('solo.play.new_personal_best') }}</span>
      </div>

      <p class="solo-summary__eyebrow">{{ game ? soloGameDisplay(game, $t).title : $t('solo.play.run_complete') }}</p>
      <h1 id="solo-summary-title" class="solo-summary__title">
        {{ $t('solo.play.final_score_label') }}
      </h1>

      <div class="solo-summary__score">{{ formattedScore }}</div>

      <div v-if="rank" class="solo-summary__rank">
        <AppIcon name="trophy" :size="16" />
        <span>{{ $t('solo.play.current_rank', { rank: `#${rank}` }) }}</span>
      </div>

      <div class="solo-summary__stats">
        <div class="solo-summary__stat">
          <span class="solo-summary__stat-label">{{ $t('solo.play.accuracy') }}</span>
          <strong class="solo-summary__stat-value">
            {{ correctCount }} / {{ totalQuestions }}
            <span class="solo-summary__stat-sub">({{ accuracyDisplay }}%)</span>
          </strong>
        </div>
        <div class="solo-summary__stat">
          <span class="solo-summary__stat-label">{{ $t('solo.play.total_time') }}</span>
          <strong class="solo-summary__stat-value">{{ formattedTime }}</strong>
        </div>
      </div>

      <div class="solo-summary__actions">
        <button type="button" class="solo-btn solo-btn--primary" @click="$emit('play-again')">
          <AppIcon name="play" :size="18" />
          <span>{{ $t('solo.play.play_again') }}</span>
        </button>
        <router-link to="/play" class="solo-btn solo-btn--ghost">
          <AppIcon name="arrowLeft" :size="18" />
          <span>{{ $t('solo.play.back_to_games') }}</span>
        </router-link>
      </div>
    </div>

    <div v-if="showLeaderboard" class="solo-summary__leaderboard">
      <h2 class="solo-summary__section-title">{{ $t('solo.play.leaderboard') }}</h2>
      <SoloLeaderboardPanel
        theme="warm"
        :entries="leaderboardEntries"
        :caller-entry="callerEntry"
        :caller-player-id="callerPlayerId"
        :total="leaderboardTotal"
        :loading="leaderboardLoading"
        :has-more="leaderboardHasMore"
        @load-more="$emit('load-more-leaderboard')"
      />
    </div>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import AppIcon from './AppIcon.vue'
import SoloLeaderboardPanel from './SoloLeaderboardPanel.vue'
import { soloGameDisplay } from '../utils/builtinSoloGames'

const props = defineProps({
  game: { type: Object, default: () => ({}) },
  summary: { type: Object, required: true },
  isNewBest: { type: Boolean, default: false },
  rank: { type: Number, default: null },
  leaderboardEntries: { type: Array, default: () => [] },
  callerEntry: { type: Object, default: null },
  callerPlayerId: { type: String, default: '' },
  leaderboardTotal: { type: Number, default: 0 },
  leaderboardLoading: { type: Boolean, default: false },
  leaderboardHasMore: { type: Boolean, default: false }
})

defineEmits(['play-again', 'load-more-leaderboard'])

const formattedScore = computed(() => Number(props.summary?.score || 0).toLocaleString())
const correctCount = computed(() => Number(props.summary?.correctCount || 0))
const totalQuestions = computed(() => Number(props.summary?.totalQuestions || 0))

const accuracyDisplay = computed(() => {
  if (Number.isFinite(props.summary?.accuracyPercent)) {
    return Math.round(props.summary.accuracyPercent * 10) / 10
  }
  if (!totalQuestions.value) return 0
  return Math.round((correctCount.value / totalQuestions.value) * 1000) / 10
})

const formattedTime = computed(() => {
  const ms = Math.max(0, Number(props.summary?.totalTimeMs || 0))
  if (ms < 60000) {
    return `${(ms / 1000).toFixed(1)}s`
  }
  const roundedSec = Math.round(ms / 1000)
  const mins = Math.floor(roundedSec / 60)
  const secs = roundedSec % 60
  return `${mins}m ${secs}s`
})

const showLeaderboard = computed(() => {
  if (props.game?.leaderboardEnabled === false) return false
  return true
})
</script>

<style scoped>
.solo-summary {
  width: min(100%, 760px);
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 24px;
  font-family: var(--app-font);
}

.solo-summary__card {
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-md);
  padding: 28px 24px;
  text-align: center;
  box-shadow: var(--app-shadow-soft);
}

.solo-summary__best-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 14px;
  border-radius: var(--app-radius-pill);
  background: var(--app-amber-bg);
  border: 1px solid color-mix(in srgb, var(--app-amber-ink) 32%, transparent);
  color: var(--app-amber-ink);
  font-weight: 700;
  font-size: 0.875rem;
  margin-bottom: 14px;
}

.solo-summary__eyebrow {
  margin: 0 0 4px;
  color: var(--app-muted);
  font-size: 0.9rem;
  font-weight: 600;
}

.solo-summary__title {
  margin: 0;
  font-family: var(--app-font);
  font-size: 1.15rem;
  font-weight: 700;
  color: var(--app-ink);
}

.solo-summary__score {
  margin: 8px 0 10px;
  font-size: clamp(2.5rem, 6vw, 3.5rem);
  font-weight: 800;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
  color: var(--app-ink);
}

.solo-summary__rank {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border-radius: var(--app-radius-pill);
  background: var(--app-accent-soft);
  border: 1px solid var(--app-accent-border);
  color: var(--app-accent-deep);
  font-weight: 700;
  font-size: 0.9rem;
  margin-bottom: 18px;
}

.solo-summary__stats {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  margin: 18px 0 24px;
}

.solo-summary__stat {
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-sm);
  padding: 14px 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.solo-summary__stat-label {
  font-size: 0.8rem;
  color: var(--app-muted);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  font-weight: 700;
}

.solo-summary__stat-value {
  font-size: 1.2rem;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  color: var(--app-ink);
}

.solo-summary__stat-sub {
  font-size: 0.9rem;
  font-weight: 500;
  color: var(--app-muted);
}

.solo-summary__actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 12px;
}

.solo-summary__actions > * {
  min-width: 0;
}

.solo-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 44px;
  padding: 10px 22px;
  border-radius: var(--app-radius-pill);
  font-weight: 700;
  font-size: 0.95rem;
  text-decoration: none;
  cursor: pointer;
  border: 1px solid transparent;
  transition: transform 0.12s ease, background-color 0.15s ease, border-color 0.15s ease;
}

.solo-btn--primary {
  border-color: var(--app-accent-solid);
  background: var(--app-accent-solid);
  color: #ffffff;
  box-shadow: var(--app-shadow-btn);
}

.solo-btn--primary:hover {
  background: var(--app-accent-hover);
}

.solo-btn--ghost {
  background: var(--app-card);
  border-color: var(--app-border-strong);
  color: var(--app-ink);
}

.solo-btn--ghost:hover {
  background: var(--app-surface-hover);
}

.solo-summary__leaderboard {
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-md);
  padding: 20px;
  box-shadow: var(--app-shadow-soft);
}

.solo-summary__section-title {
  margin: 0 0 14px;
  font-family: var(--app-font);
  font-size: 1.05rem;
  font-weight: 800;
  color: var(--app-ink);
}

@media (max-width: 520px) {
  .solo-summary__stats {
    grid-template-columns: 1fr;
  }
}
</style>
