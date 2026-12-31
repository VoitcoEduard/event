<template>
  <section class="editor-settings-card team-mode-settings-card">
    <h2 class="settings-card-heading">{{ $t('team_mode.editor_title') }}</h2>
    <p class="setting-help">{{ $t('team_mode.editor_help') }}</p>
    <label class="checkbox-setting-label">
      <input type="checkbox" :checked="enabled" @change="toggle($event.target.checked)" />
      <span>{{ $t('team_mode.editor_enable') }}</span>
    </label>
    <template v-if="enabled">
      <div class="setting-field">
        <label for="team-mode-source">{{ $t('team_mode.editor_source') }}</label>
        <select id="team-mode-source" class="setting-select" :value="modelValue.sourceModuleId" @change="setSource($event.target.value)">
          <option v-for="source in sources" :key="source.id" :value="source.id">{{ source.name }}</option>
        </select>
      </div>
      <div class="setting-field">
        <label for="team-mode-role">{{ $t('team_mode.editor_role') }}</label>
        <select id="team-mode-role" class="setting-select" :value="modelValue.roleId" @change="setRole($event.target.value)">
          <option :value="DEFAULT_RESPONDER_ROLE_ID">{{ $t('team_mode.editor_role_default_responder') }}</option>
          <option value="">{{ $t('team_mode.editor_role_module_default') }}</option>
          <option v-for="role in roles" :key="role.id" :value="role.id">{{ role.name }}</option>
        </select>
        <p class="setting-help">{{ $t('team_mode.editor_role_default_help') }}</p>
      </div>
    </template>
    <p v-else-if="!sources.length" class="setting-help">{{ $t('team_mode.editor_no_sources') }}</p>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import { DEFAULT_RESPONDER_ROLE_ID } from '../utils/teamsActivity'

const props = defineProps({
  modelValue: { type: Object, required: true },
  sources: { type: Array, default: () => [] },
})
const emit = defineEmits(['update:modelValue'])

const enabled = computed(() => Boolean(props.modelValue?.sourceModuleId))
const roles = computed(() => {
  const source = props.sources.find((m) => String(m.id) === String(props.modelValue?.sourceModuleId))
  const list = source?.data?.teamsConfig?.roles
  return Array.isArray(list) ? list.filter((r) => r?.id) : []
})

function toggle(checked) {
  if (!checked) {
    emit('update:modelValue', { sourceModuleId: '', roleId: '' })
    return
  }
  const source = props.sources[0]
  emit('update:modelValue', { sourceModuleId: source?.id || '', roleId: DEFAULT_RESPONDER_ROLE_ID })
}

function setSource(sourceModuleId) {
  emit('update:modelValue', { sourceModuleId, roleId: DEFAULT_RESPONDER_ROLE_ID })
}

function setRole(roleId) {
  emit('update:modelValue', { ...props.modelValue, roleId })
}
</script>
