<template>
  <div class="solo-leaderboard-panel" :class="{ 'is-warm': theme === 'warm' }">
    <div v-if="normalizedBoards.length > 1" class="lb-boards" role="tablist">
      <button
        v-for="b in normalizedBoards"
        :key="b.id"
        type="button"
        role="tab"
        class="lb-board-tab"
        :class="{ 'is-active': b.id === activeBoard }"
        :aria-selected="b.id === activeBoard ? 'true' : 'false'"
        :data-testid="`solo-lb-board-${b.id}`"
        @click="emit('change-board', b.id)"
      >
        {{ b.label }}
      </button>
    </div>

    <div v-if="callerEntry" class="your-rank-bar" data-testid="solo-your-rank">
      <div class="your-rank-left">
        <span class="your-rank-label">{{ $t('solo.leaderboard.your_rank') }}</span>
        <strong class="your-rank-value">#{{ callerEntry.rank }}</strong>
        <span class="your-rank-name">{{ callerEntry.displayName }}</span>
      </div>
      <div class="your-rank-score">
        {{ formatScore(callerEntry.primaryValue) }}
      </div>
    </div>

    <div v-if="loading && entries.length === 0" class="lb-state">
      {{ $t('common.loading') }}
    </div>

    <div v-else-if="entries.length === 0" class="lb-state">
      <AppIcon name="trophy" :size="28" class="lb-empty-icon" aria-hidden="true" />
      <p>{{ $t('solo.leaderboard.empty') }}</p>
    </div>

    <div v-else class="lb-table-wrap">
      <div class="lb-header-row">
        <span class="lb-col-rank">{{ $t('solo.leaderboard.col_rank') }}</span>
        <span class="lb-col-player">{{ $t('solo.leaderboard.col_player') }}</span>
        <span class="lb-col-accuracy">{{ $t('solo.leaderboard.col_accuracy') }}</span>
        <span class="lb-col-time">{{ $t('solo.leaderboard.col_time') }}</span>
        <span class="lb-col-score">{{ $t('solo.leaderboard.col_score') }}</span>
      </div>

      <ul class="lb-list">
        <li
          v-for="entry in entries"
          :key="`${entry.playerId}-${entry.rank}`"
          class="lb-row"
          :class="{
            'is-caller': isCaller(entry),
            'is-gold': entry.rank === 1,
            'is-silver': entry.rank === 2,
            'is-bronze': entry.rank === 3
          }"
        >
          <span class="lb-col-rank">
            <span class="rank-badge" :class="rankClass(entry.rank)">
              <AppIcon v-if="entry.rank <= 3" name="medal" :size="14" aria-hidden="true" />
              <span>#{{ entry.rank }}</span>
            </span>
          </span>
          <span class="lb-col-player">
            <span class="player-name">{{ entry.displayName }}</span>
          </span>
          <span class="lb-col-accuracy">{{ formatAccuracy(entry) }}</span>
          <span class="lb-col-time">{{ formatDuration(entry) }}</span>
          <span class="lb-col-score">{{ formatScore(entry.primaryValue) }}</span>
        </li>
      </ul>
    </div>

    <div v-if="hasMore" class="lb-footer">
      <button
        type="button"
        class="lb-load-more"
        :disabled="loading"
        @click="emit('load-more')"
      >
        {{ loading ? $t('common.loading') : $t('solo.leaderboard.load_more') }}
      </button>
      <span v-if="total > 0" class="lb-total">
        {{ $t('solo.leaderboard.showing_count', { shown: entries.length, total }) }}
      </span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'

const { t, te } = useI18n()

const props = defineProps({
  entries: { type: Array, default: () => [] },
  callerEntry: { type: Object, default: null },
  callerPlayerId: { type: String, default: '' },
  total: { type: Number, default: 0 },
  loading: { type: Boolean, default: false },
  hasMore: { type: Boolean, default: false },
  theme: { type: String, default: 'dark' },
  boards: { type: Array, default: () => [] },
  activeBoard: { type: String, default: '' }
})

const emit = defineEmits(['load-more', 'change-board'])

const normalizedBoards = computed(() =>
  (props.boards || []).map((b) => {
    if (typeof b === 'string') {
      const key = `solo.leaderboard.boards.${b}`
      return { id: b, label: te(key) ? t(key) : b }
    }
    return { id: b.id, label: b.label || b.id }
  })
)

function isCaller(entry) {
  if (!entry) return false
  if (props.callerPlayerId && entry.playerId === props.callerPlayerId) return true
  if (props.callerEntry?.playerId && entry.playerId === props.callerEntry.playerId) return true
  return false
}

function rankClass(rank) {
  if (rank === 1) return 'rank-gold'
  if (rank === 2) return 'rank-silver'
  if (rank === 3) return 'rank-bronze'
  return ''
}

function formatScore(value) {
  const num = Number(value)
  return Number.isFinite(num) ? num.toLocaleString() : '0'
}

function formatAccuracy(entry) {
  const stats = entry?.stats || {}
  const correct = Number(stats.correctCount)
  const total = Number(stats.totalQuestions)
  if (Number.isFinite(correct) && Number.isFinite(total) && total > 0) {
    return `${Math.round((correct / total) * 100)}%`
  }
  const accuracy = Number(stats.accuracy)
  if (Number.isFinite(accuracy)) {
    return `${Math.round(accuracy)}%`
  }
  return '—'
}

function formatDuration(entry) {
  const stats = entry?.stats || {}
  const ms = Number(stats.totalTimeMs ?? entry?.secondaryValue)
  if (!Number.isFinite(ms) || ms <= 0) return '—'
  if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`
  const roundedSec = Math.round(ms / 1000)
  const mins = Math.floor(roundedSec / 60)
  const secs = roundedSec % 60
  return `${mins}m ${String(secs).padStart(2, '0')}s`
}
</script>

<style scoped>
.solo-leaderboard-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.lb-boards {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.lb-board-tab,
.solo-leaderboard-panel.is-warm .lb-board-tab {
  min-height: 34px;
  padding: 5px 12px;
  border-radius: 999px;
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-muted);
  font-size: 12.5px;
  font-weight: 700;
  cursor: pointer;
}

.solo-leaderboard-panel.is-warm .lb-board-tab.is-active,
.lb-board-tab.is-active {
  background: var(--app-accent);
  border-color: var(--app-accent);
  color: #ffffff;
}

.your-rank-bar,
.solo-leaderboard-panel.is-warm .your-rank-bar {
  position: sticky;
  top: 0;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--app-accent-soft);
  border: 1px solid var(--app-accent-border);
  color: var(--app-ink);
}

.your-rank-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.your-rank-label,
.solo-leaderboard-panel.is-warm .your-rank-label {
  font-size: 11.5px;
  font-weight: 700;
  color: var(--app-accent-deep);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.your-rank-value,
.solo-leaderboard-panel.is-warm .your-rank-value {
  font-size: 15px;
  font-weight: 800;
  color: var(--app-ink);
}

.your-rank-name {
  font-size: 14px;
  font-weight: 700;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.your-rank-score,
.solo-leaderboard-panel.is-warm .your-rank-score {
  font-size: 15px;
  font-weight: 800;
  color: var(--app-accent-deep);
  flex-shrink: 0;
}

.lb-state,
.solo-leaderboard-panel.is-warm .lb-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 28px 16px;
  text-align: center;
  color: var(--app-muted);
  font-size: 14px;
}

.lb-empty-icon,
.solo-leaderboard-panel.is-warm .lb-empty-icon {
  color: var(--app-accent);
}

.lb-table-wrap {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.lb-header-row,
.lb-row {
  display: grid;
  grid-template-columns: 64px minmax(0, 1.5fr) 72px 72px 84px;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
}

.lb-header-row,
.solo-leaderboard-panel.is-warm .lb-header-row {
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--app-muted);
}

.lb-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.lb-row,
.solo-leaderboard-panel.is-warm .lb-row {
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: 8px;
  font-size: 13.5px;
  color: var(--app-ink);
}

.lb-row.is-caller,
.solo-leaderboard-panel.is-warm .lb-row.is-caller {
  border-color: var(--app-accent);
  background: var(--app-accent-soft);
}

.lb-col-accuracy,
.lb-col-time,
.lb-col-score {
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.lb-col-score,
.solo-leaderboard-panel.is-warm .lb-col-score {
  font-weight: 800;
  color: var(--app-ink);
}

.player-name {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 700;
}

.rank-badge,
.solo-leaderboard-panel.is-warm .rank-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 8px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
  background: var(--app-card);
  border: 1px solid var(--app-border);
  color: var(--app-muted);
}

.rank-badge.rank-gold,
.solo-leaderboard-panel.is-warm .rank-badge.rank-gold {
  background: var(--app-amber-bg);
  color: var(--app-amber-ink);
  border-color: color-mix(in srgb, currentColor 35%, transparent);
}

.rank-badge.rank-silver,
.solo-leaderboard-panel.is-warm .rank-badge.rank-silver {
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
  border-color: color-mix(in srgb, currentColor 35%, transparent);
}

.rank-badge.rank-bronze,
.solo-leaderboard-panel.is-warm .rank-badge.rank-bronze {
  background: var(--app-peach-bg);
  color: var(--app-peach-ink);
  border-color: color-mix(in srgb, currentColor 35%, transparent);
}

:global(html[data-app-theme="dark"]) .rank-badge.rank-bronze,
:global(html[data-app-theme="dark"]) .solo-leaderboard-panel.is-warm .rank-badge.rank-bronze {
  background: #47281c;
  color: #f4a472;
  border-color: rgba(244, 164, 114, 0.42);
}

.lb-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding-top: 4px;
}

.lb-load-more,
.solo-leaderboard-panel.is-warm .lb-load-more {
  min-height: 38px;
  padding: 8px 16px;
  border-radius: 999px;
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-ink);
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
}

.lb-load-more:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.lb-total,
.solo-leaderboard-panel.is-warm .lb-total {
  font-size: 12px;
  color: var(--app-muted);
}

@media (max-width: 560px) {
  .lb-header-row,
  .lb-row {
    grid-template-columns: 56px minmax(0, 1fr) 72px;
  }

  .lb-col-accuracy,
  .lb-col-time {
    display: none;
  }
}
</style>
