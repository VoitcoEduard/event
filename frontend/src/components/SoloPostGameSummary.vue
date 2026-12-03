<template>
  <section class="solo-summary" aria-labelledby="solo-summary-title">
    <div class="solo-summary__card">
      <div v-if="isNewBest" class="solo-summary__best-badge" role="status">
        <AppIcon name="crown" :size="18" />
        <span>{{ $t('solo.play.new_personal_best', 'New Personal Best!') }}</span>
      </div>

      <p class="solo-summary__eyebrow">{{ game?.title || $t('solo.play.run_complete', 'Run Complete') }}</p>
      <h1 id="solo-summary-title" class="solo-summary__title">
        {{ $t('solo.play.final_score_label', 'Final Score') }}
      </h1>

      <div class="solo-summary__score">{{ formattedScore }}</div>

      <div v-if="rank" class="solo-summary__rank">
        <AppIcon name="trophy" :size="16" />
        <span>{{ $t('solo.play.current_rank', { rank: `#${rank}` }, `Rank #${rank}`) }}</span>
      </div>

      <div class="solo-summary__stats">
        <div class="solo-summary__stat">
          <span class="solo-summary__stat-label">{{ $t('solo.play.accuracy', 'Accuracy') }}</span>
          <strong class="solo-summary__stat-value">
            {{ correctCount }} / {{ totalQuestions }}
            <span class="solo-summary__stat-sub">({{ accuracyDisplay }}%)</span>
          </strong>
        </div>
        <div class="solo-summary__stat">
          <span class="solo-summary__stat-label">{{ $t('solo.play.total_time', 'Total Time') }}</span>
          <strong class="solo-summary__stat-value">{{ formattedTime }}</strong>
        </div>
      </div>

      <div class="solo-summary__actions">
        <button type="button" class="solo-btn solo-btn--primary" @click="$emit('play-again')">
          <AppIcon name="play" :size="18" />
          <span>{{ $t('solo.play.play_again', 'Play Again') }}</span>
        </button>
        <router-link to="/play" class="solo-btn solo-btn--ghost">
          <AppIcon name="arrowLeft" :size="18" />
          <span>{{ $t('solo.play.back_to_games', 'Back to Solo Games') }}</span>
        </router-link>
      </div>
    </div>

    <div v-if="showLeaderboard" class="solo-summary__leaderboard">
      <h2 class="solo-summary__section-title">{{ $t('solo.play.leaderboard', 'Leaderboard') }}</h2>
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
}

.solo-summary__card {
  background: var(--solo-surface, #fffdf9);
  border: 1px solid var(--solo-border, #e5d6c1);
  border-radius: 20px;
  padding: 28px 24px;
  text-align: center;
  box-shadow: 0 8px 26px rgba(92, 62, 34, 0.07);
}

.solo-summary__best-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 14px;
  border-radius: 999px;
  background: #fdf1dc;
  border: 1px solid #e4c188;
  color: #704b16;
  font-weight: 700;
  font-size: 0.875rem;
  margin-bottom: 14px;
}

.solo-summary__eyebrow {
  margin: 0 0 4px;
  color: var(--solo-ink-muted, #665548);
  font-size: 0.9rem;
  font-weight: 600;
}

.solo-summary__title {
  margin: 0;
  font-family: var(--solo-display-font, Lora, Georgia, "Times New Roman", serif);
  font-size: 1.15rem;
  font-weight: 600;
  color: var(--solo-ink, #2c221b);
}

.solo-summary__score {
  margin: 8px 0 10px;
  font-size: clamp(2.5rem, 6vw, 3.5rem);
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--solo-ink, #2c221b);
}

.solo-summary__rank {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border-radius: 999px;
  background: #fdf1dc;
  border: 1px solid #e4c188;
  color: #704b16;
  font-weight: 600;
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
  background: var(--solo-surface-muted, #f7efe2);
  border: 1px solid var(--solo-border, #e5d6c1);
  border-radius: 14px;
  padding: 14px 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.solo-summary__stat-label {
  font-size: 0.8rem;
  color: var(--solo-ink-muted, #665548);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.solo-summary__stat-value {
  font-size: 1.2rem;
  font-weight: 700;
  color: var(--solo-ink, #2c221b);
}

.solo-summary__stat-sub {
  font-size: 0.9rem;
  font-weight: 500;
  color: var(--solo-ink-muted, #665548);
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
  padding: 10px 20px;
  border-radius: 12px;
  font-weight: 700;
  font-size: 0.95rem;
  text-decoration: none;
  cursor: pointer;
  border: 1px solid transparent;
  transition: transform 0.12s ease, background-color 0.15s ease, border-color 0.15s ease;
}

.solo-btn--primary {
  border-color: var(--solo-accent, #b84e29);
  background: linear-gradient(135deg, #d16840, var(--solo-accent, #b84e29));
  color: #fffdf9;
  box-shadow: 0 4px 12px rgba(184, 78, 41, 0.22);
}

.solo-btn--primary:hover {
  background: var(--solo-accent-strong, #963c1e);
}

.solo-btn--ghost {
  background: #f4ebdc;
  border-color: #d4c0a7;
  color: #4d3c2e;
}

.solo-btn--ghost:hover {
  background: #ecdec8;
  color: #2c221b;
}

.solo-summary__leaderboard {
  background: var(--solo-surface, #fffdf9);
  border: 1px solid var(--solo-border, #e5d6c1);
  border-radius: 20px;
  padding: 20px;
  box-shadow: 0 8px 26px rgba(92, 62, 34, 0.07);
}

.solo-summary__section-title {
  margin: 0 0 14px;
  font-family: var(--solo-display-font, Lora, Georgia, "Times New Roman", serif);
  font-size: 1.05rem;
  font-weight: 700;
  color: var(--solo-ink, #2c221b);
}

@media (max-width: 520px) {
  .solo-summary__stats {
    grid-template-columns: 1fr;
  }
}
</style>
