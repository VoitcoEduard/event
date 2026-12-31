<template>
  <div v-if="hasTeam" class="team-mode-banner" role="status" aria-live="polite">
    <span class="team-mode-chip">
      <span class="team-mode-dot" :style="{ backgroundColor: teamColor || 'var(--app-accent)' }"></span>
      {{ teamName }}
    </span>
    <template v-if="isResponder">
      <span class="team-mode-text">{{ $t('team_mode.you_responder') }}</span>
      <button
        v-if="showRelease"
        type="button"
        class="team-mode-release"
        :disabled="claiming"
        @click="$emit('release')"
      >
        {{ $t('team_mode.release') }}
      </button>
    </template>
    <template v-else-if="confirmingTakeover && responderName">
      <span class="team-mode-text">{{ $t('team_mode.takeover_confirm', { name: responderName }) }}</span>
      <div class="team-mode-confirm-actions">
        <button type="button" class="team-mode-claim team-mode-claim--confirm" :disabled="claiming" @click="confirmTakeoverClaim">
          {{ $t('team_mode.confirm_yes') }}
        </button>
        <button type="button" class="team-mode-cancel" :disabled="claiming" @click="confirmingTakeover = false">
          {{ $t('team_mode.confirm_cancel') }}
        </button>
      </div>
    </template>
    <template v-else>
      <span class="team-mode-text">
        {{ responderName ? $t('team_mode.waiting_responder', { name: responderName }) : $t('team_mode.role_free') }}
      </span>
      <button type="button" class="team-mode-claim" :disabled="claiming" @click="onClaimClick">
        {{ responderName ? $t('team_mode.takeover') : $t('team_mode.claim') }}
      </button>
    </template>
    <span v-if="actionError" class="team-mode-error" role="alert">{{ actionError }}</span>
  </div>
  <div v-else-if="teamModeEnabled && rightsLoaded" class="team-mode-banner team-mode-banner--observer" role="status">
    <span class="team-mode-text">{{ $t('team_mode.no_team_observer') }}</span>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  hasTeam: { type: Boolean, default: false },
  teamModeEnabled: { type: Boolean, default: false },
  rightsLoaded: { type: Boolean, default: true },
  teamName: { type: String, default: '' },
  teamColor: { type: String, default: '' },
  isResponder: { type: Boolean, default: false },
  responderName: { type: String, default: '' },
  claiming: { type: Boolean, default: false },
  showRelease: { type: Boolean, default: false },
  actionError: { type: String, default: '' },
})
const emit = defineEmits(['claim', 'release'])

const confirmingTakeover = ref(false)

watch(
  () => [props.hasTeam, props.isResponder, props.responderName],
  () => {
    confirmingTakeover.value = false
  },
)

function onClaimClick() {
  if (props.responderName) {
    confirmingTakeover.value = true
    return
  }
  emit('claim')
}

function confirmTakeoverClaim() {
  confirmingTakeover.value = false
  emit('claim')
}
</script>

<style scoped>
.team-mode-banner {
  position: relative; z-index: 5;
  display: flex; align-items: center; justify-content: center; flex-wrap: wrap; gap: 8px 12px;
  padding: 10px 16px;
  background: var(--app-card); color: var(--app-ink);
  border-bottom: 1px solid var(--app-border);
  font-weight: 700; font-size: 0.95rem; text-align: center;
}
.team-mode-banner--observer {
  background: var(--app-amber-bg, #fef3c7);
  color: var(--app-amber-ink, #92400e);
}
.team-mode-banner--observer .team-mode-text {
  color: inherit;
}
.team-mode-chip { display: inline-flex; align-items: center; gap: 7px; font-weight: 800; }
.team-mode-dot { width: 12px; height: 12px; border-radius: 50%; flex: none; }
.team-mode-text { color: var(--app-muted); }
.team-mode-confirm-actions { display: inline-flex; align-items: center; gap: 8px; }
.team-mode-claim {
  background: var(--app-accent); color: #ffffff; border: none; border-radius: 999px;
  padding: 7px 16px; font-weight: 800; font-size: 0.9rem; cursor: pointer; min-height: 38px;
}
.team-mode-claim:disabled { opacity: 0.55; }
.team-mode-cancel,
.team-mode-release {
  background: var(--app-surface, #eef2f9); color: var(--app-ink); border: 1px solid var(--app-border-strong, rgba(20, 33, 61, 0.24));
  border-radius: 999px; padding: 7px 14px; font-weight: 700; font-size: 0.85rem; cursor: pointer; min-height: 38px;
}
.team-mode-cancel:disabled,
.team-mode-release:disabled { opacity: 0.55; }
.team-mode-error {
  flex-basis: 100%;
  color: var(--app-rose-ink, #b91c1c);
  font-size: 0.85rem;
}
</style>
