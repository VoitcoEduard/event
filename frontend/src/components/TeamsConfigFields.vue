<template>
  <fieldset class="teams-config-fields" :disabled="locked">
    <label>{{ $t('teams_module.source') }}
      <select :value="modelValue.sourceModuleId" :disabled="locked || sourceLocked" @change="update('sourceModuleId', $event.target.value)">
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
    <div class="roles-config">
      <div class="roles-config-head">
        <div>
          <span class="roles-config-title">{{ $t('teams_module.roles_heading') }}</span>
          <p class="hint">{{ $t('teams_module.roles_config_help') }}</p>
        </div>
        <button type="button" class="role-add-btn" :disabled="locked || roles.length >= 20" @click="addRole">+ {{ $t('teams_module.add_role') }}</button>
      </div>
      <div v-if="roles.length" class="roles-config-list">
        <div v-for="(role, index) in roles" :key="role.id || index" class="role-config-item">
          <div class="role-config-fields">
            <input
              :value="role.name"
              maxlength="80"
              :aria-label="$t('teams_module.role_name')"
              :placeholder="$t('teams_module.role_name_placeholder')"
              @input="updateRole(index, 'name', $event.target.value)"
            />
            <input
              :value="role.description || ''"
              maxlength="400"
              :aria-label="$t('teams_module.role_description')"
              :placeholder="$t('teams_module.role_description_placeholder')"
              @input="updateRole(index, 'description', $event.target.value)"
            />
          </div>
          <button type="button" class="role-remove-btn" :aria-label="$t('teams_module.remove_role')" @click="removeRole(index)">{{ $t('teams_module.delete') }}</button>
        </div>
      </div>
    </div>
  </fieldset>
</template>
<script setup>
import { computed } from 'vue'
import { newUUID } from '../utils'
const props = defineProps({ modelValue: { type: Object, required: true }, sources: { type: Array, default: () => [] }, sourceLocked: Boolean, locked: Boolean })
const emit = defineEmits(['update:modelValue'])
const roles = computed(() => Array.isArray(props.modelValue.roles) ? props.modelValue.roles : [])
function update(key, value) {
  const next = { ...props.modelValue, [key]: value }
  if (key === 'teamCount' && value > 0) next.targetSize = 0
  if (key === 'targetSize' && value > 0) next.teamCount = 0
  emit('update:modelValue', next)
}
function addRole() {
  if (roles.value.length >= 20) return
  update('roles', [...roles.value, { id: newUUID(), name: '', description: '' }])
}
function updateRole(index, key, value) {
  const next = roles.value.map((role, idx) => idx === index ? { ...role, [key]: value } : role)
  update('roles', next)
}
function removeRole(index) {
  update('roles', roles.value.filter((_, idx) => idx !== index))
}
</script>
<style scoped>
.teams-config-fields {
  display: grid;
  gap: 14px;
  color: var(--admin-text, var(--app-ink));
  border: 0;
  padding: 0;
  margin: 0;
  min-inline-size: 0;
}
.teams-config-fields:disabled {
  opacity: 0.72;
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
.roles-config {
  display: grid;
  gap: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--admin-border, var(--app-border));
}
.roles-config-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  flex-wrap: wrap;
}
.roles-config-title {
  display: block;
  font-weight: 700;
  font-size: 14px;
  color: var(--admin-text, var(--app-ink));
  margin-bottom: 4px;
}
.roles-config-list {
  display: grid;
  gap: 10px;
}
.role-config-item {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  padding: 10px;
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: var(--admin-radius-sm, var(--app-radius-sm));
  background: var(--admin-surface, var(--app-card));
}
.role-config-fields {
  flex: 1 1 auto;
  min-width: 0;
  display: grid;
  gap: 8px;
}
.role-add-btn,
.role-remove-btn {
  flex-shrink: 0;
  padding: 8px 12px;
  border-radius: var(--admin-radius-sm, var(--app-radius-sm));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}
.role-remove-btn {
  color: var(--admin-danger, var(--app-rose-ink));
}
@media (max-width: 520px) {
  .role-config-item {
    flex-direction: column;
    align-items: stretch;
  }
}
@media (pointer: coarse) {
  select, input, .role-add-btn, .role-remove-btn {
    min-block-size: var(--target-size, 44px);
  }
}
</style>
