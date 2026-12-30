<template>
  <div class="teams-config-fields">
    <label>{{ $t('teams_module.source') }}
      <select :value="modelValue.sourceModuleId" :disabled="sourceLocked" @change="update('sourceModuleId', $event.target.value)">
        <option value="">{{ $t('teams_module.new_teams') }}</option>
        <option v-for="module in sources" :key="module.id" :value="module.id">{{ module.name }}</option>
      </select>
    </label>
    <label>{{ $t('teams_module.formation') }}
      <select :value="modelValue.method" @change="update('method', $event.target.value)">
        <option value="random">{{ $t('teams_module.random') }}</option>
        <option value="choice">{{ $t('teams_module.choice') }}</option>
        <option value="manual">{{ $t('teams_module.manual') }}</option>
      </select>
    </label>
    <div v-if="modelValue.method === 'random'" class="config-grid">
      <label>{{ $t('teams_module.team_count') }}<input type="number" min="0" max="200" :value="modelValue.teamCount" @input="update('teamCount', Number($event.target.value))" /></label>
      <label>{{ $t('teams_module.target_size') }}<input type="number" min="0" :value="modelValue.targetSize" @input="update('targetSize', Number($event.target.value))" /></label>
    </div>
    <p v-if="modelValue.method === 'random'" class="hint">{{ $t('teams_module.random_help') }}</p>
    <label>{{ $t('teams_module.capacity') }}<input type="number" min="0" :value="modelValue.capacity" @input="update('capacity', Number($event.target.value))" /></label>
    <label>{{ $t('teams_module.presets') }}<input :value="modelValue.presets.join(', ')" @change="update('presets', $event.target.value.split(',').map(value => Number(value.trim())))" /></label>
    <p class="hint">{{ $t('teams_module.full_points_help') }}</p>
  </div>
</template>
<script setup>
const props = defineProps({ modelValue: { type: Object, required: true }, sources: { type: Array, default: () => [] }, sourceLocked: Boolean })
const emit = defineEmits(['update:modelValue'])
function update(key, value) {
  const next = { ...props.modelValue, [key]: value }
  if (key === 'teamCount' && value > 0) next.targetSize = 0
  if (key === 'targetSize' && value > 0) next.teamCount = 0
  emit('update:modelValue', next)
}
</script>
<style scoped>
.teams-config-fields {
  display: grid;
  gap: 14px;
  color: var(--admin-text, var(--app-ink));
}
label {
  display: grid;
  gap: 6px;
  font-weight: 600;
  font-size: 13.5px;
  color: var(--admin-text, var(--app-ink));
  min-inline-size: 0;
}
select, input {
  width: 100%;
  min-inline-size: 0;
  box-sizing: border-box;
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: var(--admin-radius-sm, var(--app-radius-sm));
  padding: 10px 12px;
  color: var(--admin-text, var(--app-ink));
  font: inherit;
}
select:focus, input:focus {
  background: var(--admin-input-focus, var(--app-input-focus));
  border-color: var(--admin-primary, var(--app-accent));
  outline: none;
}
.config-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 140px), 1fr));
  gap: 14px;
}
.hint {
  font-size: 13px;
  line-height: 1.5;
  color: var(--admin-text-muted, var(--app-muted));
  margin: 0;
}
@media (pointer: coarse) {
  select, input {
    min-block-size: var(--target-size, 44px);
  }
}
</style>
