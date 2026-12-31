<template>
  <div v-if="hasTeam" class="team-mode-banner" role="status">
    <span class="team-mode-chip">
      <span class="team-mode-dot" :style="{ backgroundColor: teamColor || 'var(--app-accent)' }"></span>
      {{ teamName }}
    </span>
    <template v-if="isResponder">
      <span class="team-mode-text">{{ $t('team_mode.you_responder') }}</span>
    </template>
    <template v-else>
      <span class="team-mode-text">
        {{ responderName ? $t('team_mode.waiting_responder', { name: responderName }) : $t('team_mode.role_free') }}
      </span>
      <button type="button" class="team-mode-claim" :disabled="claiming" @click="$emit('claim')">
        {{ $t('team_mode.claim') }}
      </button>
    </template>
  </div>
</template>

<script setup>
defineProps({
  hasTeam: { type: Boolean, default: false },
  teamName: { type: String, default: '' },
  teamColor: { type: String, default: '' },
  isResponder: { type: Boolean, default: false },
  responderName: { type: String, default: '' },
  claiming: { type: Boolean, default: false },
})
defineEmits(['claim'])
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
.team-mode-chip { display: inline-flex; align-items: center; gap: 7px; font-weight: 800; }
.team-mode-dot { width: 12px; height: 12px; border-radius: 50%; flex: none; }
.team-mode-text { color: var(--app-muted); }
.team-mode-claim {
  background: var(--app-accent); color: #ffffff; border: none; border-radius: 999px;
  padding: 7px 16px; font-weight: 800; font-size: 0.9rem; cursor: pointer; min-height: 38px;
}
.team-mode-claim:disabled { opacity: 0.55; }
</style>
