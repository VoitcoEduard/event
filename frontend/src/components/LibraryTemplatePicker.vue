<template>
  <div class="library-picker" :class="{ 'library-picker--compact': compact }">
    <div class="picker-toolbar">
      <div class="picker-search-wrap">
        <AppIcon name="search" :size="15" class="picker-search-icon" aria-hidden="true" />
        <input
          v-model="searchQuery"
          type="search"
          class="picker-search-input"
          :placeholder="$t('library_import.search_placeholder')"
          :aria-label="$t('library_import.search_placeholder')"
        />
        <button
          v-if="searchQuery"
          type="button"
          class="picker-search-clear"
          :aria-label="$t('common.clear')"
          @click="searchQuery = ''"
        >
          <AppIcon name="close" :size="13" aria-hidden="true" />
        </button>
      </div>

      <div class="picker-filters" role="group" :aria-label="$t('library_import.filter_label')">
        <button
          v-for="pill in filterPills"
          :key="pill.id"
          type="button"
          class="picker-filter-pill"
          :class="{ active: typeFilter === pill.id }"
          :aria-pressed="typeFilter === pill.id ? 'true' : 'false'"
          @click="typeFilter = pill.id"
        >
          <span>{{ pill.label }}</span>
          <span class="picker-filter-count">{{ pill.count }}</span>
        </button>
      </div>
    </div>

    <div v-if="selectedTemplates.length > 0" class="picker-selected-bar">
      <div class="picker-selected-chips">
        <span
          v-for="tpl in selectedTemplates"
          :key="tpl.id"
          class="picker-chip"
        >
          <AppIcon :name="getTemplateTypeIcon(resolveTemplateModuleType(tpl))" :size="13" aria-hidden="true" />
          <span class="picker-chip-name">{{ tpl.name }}</span>
          <button
            type="button"
            class="picker-chip-remove"
            :aria-label="`${$t('library_import.remove_selected')} ${tpl.name}`"
            @click="toggleTemplate(tpl.id)"
          >
            <AppIcon name="close" :size="12" aria-hidden="true" />
          </button>
        </span>
      </div>
      <button type="button" class="picker-clear-btn" @click="clearSelection">
        {{ $t('common.clear') }}
      </button>
    </div>

    <div v-if="loading" class="picker-state">
      {{ $t('common.loading') }}
    </div>
    <div v-else-if="loadError" class="picker-state picker-state--error">
      <span>{{ $t('library_import.load_failed') }}</span>
      <button type="button" class="picker-retry-btn" @click="emit('retry')">
        {{ $t('event_details.retry') }}
      </button>
    </div>
    <div v-else-if="importableTemplates.length === 0" class="picker-state">
      {{ $t('library_import.empty_library') }}
    </div>
    <div v-else-if="filteredTemplates.length === 0" class="picker-state">
      {{ $t('library_import.no_matches') }}
    </div>
    <div
      v-else
      class="picker-list"
      role="listbox"
      aria-multiselectable="true"
      :aria-label="$t('library_import.list_label')"
    >
      <button
        v-for="tpl in filteredTemplates"
        :key="tpl.id"
        type="button"
        role="option"
        class="picker-item"
        :class="{ selected: selectedSet.has(tpl.id) }"
        :aria-selected="selectedSet.has(tpl.id) ? 'true' : 'false'"
        :data-template-id="tpl.id"
        @click="toggleTemplate(tpl.id)"
      >
        <span class="picker-check" :class="{ checked: selectedSet.has(tpl.id) }" aria-hidden="true">
          <AppIcon v-if="selectedSet.has(tpl.id)" name="check" :size="13" />
        </span>
        <span class="picker-item-body">
          <span class="picker-item-top">
            <span class="picker-item-name">{{ tpl.name }}</span>
            <span class="picker-item-meta">
              <span class="picker-type-tag">
                <AppIcon :name="getTemplateTypeIcon(resolveTemplateModuleType(tpl))" :size="12" aria-hidden="true" />
                <span>{{ typeLabel(resolveTemplateModuleType(tpl)) }}</span>
              </span>
              <span class="picker-item-count">{{ formatTemplateCountLabel(tpl, t) }}</span>
            </span>
          </span>
          <span v-if="tpl.description" class="picker-item-desc">{{ tpl.description }}</span>
        </span>
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'
import {
  formatTemplateCountLabel,
  getTemplateTypeIcon,
  isImportableTemplate,
  resolveTemplateModuleType
} from '../utils/templateHelpers'

const props = defineProps({
  modelValue: { type: Array, default: () => [] },
  templates: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false },
  loadError: { type: Boolean, default: false },
  compact: { type: Boolean, default: false }
})

const emit = defineEmits(['update:modelValue', 'retry'])

const { t } = useI18n()

const searchQuery = ref('')
const typeFilter = ref('all')

const importableTemplates = computed(() => (
  props.templates.filter((tpl) => isImportableTemplate(tpl))
))

const countByType = computed(() => {
  const counts = { all: importableTemplates.value.length, quiz: 0, simple_quiz: 0, wrong_pictures: 0, form: 0 }
  for (const tpl of importableTemplates.value) {
    const type = resolveTemplateModuleType(tpl)
    if (type in counts) counts[type]++
  }
  return counts
})

const filterPills = computed(() => [
  { id: 'all', label: t('library_import.filter_all'), count: countByType.value.all },
  { id: 'quiz', label: t('library_import.filter_quiz'), count: countByType.value.quiz },
  { id: 'simple_quiz', label: t('library_import.filter_simple_quiz'), count: countByType.value.simple_quiz },
  { id: 'wrong_pictures', label: t('library_import.filter_wrong_pictures'), count: countByType.value.wrong_pictures },
  { id: 'form', label: t('library_import.filter_form'), count: countByType.value.form }
])

const filteredTemplates = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return importableTemplates.value.filter((tpl) => {
    const type = resolveTemplateModuleType(tpl)
    if (typeFilter.value !== 'all' && type !== typeFilter.value) return false
    if (!q) return true
    return (
      String(tpl.name || '').toLowerCase().includes(q) ||
      String(tpl.description || '').toLowerCase().includes(q)
    )
  })
})

const selectedSet = computed(() => new Set(props.modelValue))

const selectedTemplates = computed(() => {
  const byId = new Map(importableTemplates.value.map((tpl) => [tpl.id, tpl]))
  return props.modelValue.map((id) => byId.get(id)).filter(Boolean)
})

function typeLabel(type) {
  if (type === 'simple_quiz') return t('library_import.filter_simple_quiz')
  if (type === 'wrong_pictures') return t('library_import.filter_wrong_pictures')
  if (type === 'form') return t('library_import.filter_form')
  return t('library_import.filter_quiz')
}

function toggleTemplate(id) {
  const current = Array.isArray(props.modelValue) ? props.modelValue : []
  if (current.includes(id)) {
    emit('update:modelValue', current.filter((item) => item !== id))
  } else {
    emit('update:modelValue', [...current, id])
  }
}

function clearSelection() {
  emit('update:modelValue', [])
}
</script>

<style scoped>
.library-picker {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.picker-toolbar {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.picker-search-wrap {
  position: relative;
  display: flex;
  align-items: center;
}

.picker-search-icon {
  position: absolute;
  left: 11px;
  color: var(--admin-text-dim, #a3a3aa);
  pointer-events: none;
}

.picker-search-input {
  width: 100%;
  min-height: 40px;
  padding: 8px 34px 8px 34px;
  border-radius: 9px;
  border: 1px solid var(--admin-border-strong, #4b4b50);
  background: var(--admin-input-bg, #2c2c2e);
  color: var(--admin-text, #ffffff);
  font: inherit;
  font-size: 14px;
  box-sizing: border-box;
}

.picker-search-input:focus {
  outline: none;
  border-color: var(--admin-primary, #75b7ff);
}

.picker-search-clear {
  position: absolute;
  right: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--admin-text-muted, #c5c5ca);
  cursor: pointer;
}

.picker-search-clear:hover {
  background: var(--admin-surface-hover, #38383d);
  color: var(--admin-text, #ffffff);
}

.picker-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.picker-filter-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 32px;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--admin-border, #353538);
  background: var(--admin-surface-subtle, #252528);
  color: var(--admin-text-muted, #c5c5ca);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: border-color 0.15s, background-color 0.15s, color 0.15s;
}

.picker-filter-pill:hover {
  background: var(--admin-surface-hover, #303034);
  color: var(--admin-text, #ffffff);
}

.picker-filter-pill.active {
  background: var(--admin-primary-soft, #162e4d);
  border-color: var(--admin-primary, #75b7ff);
  color: var(--admin-primary, #75b7ff);
}

.picker-filter-count {
  font-size: 11px;
  opacity: 0.85;
}

.picker-selected-bar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 10px;
  border-radius: 10px;
  background: var(--admin-primary-soft, #162e4d);
  border: 1px solid var(--admin-primary, #75b7ff);
}

.picker-selected-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  flex: 1;
  min-width: 0;
}

.picker-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 100%;
  padding: 3px 6px 3px 8px;
  border-radius: 999px;
  background: var(--admin-surface, #1d1d1f);
  border: 1px solid var(--admin-border-strong, #4b4b50);
  color: var(--admin-text, #ffffff);
  font-size: 12px;
  font-weight: 600;
}

.picker-chip-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 180px;
}

.picker-chip-remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  padding: 0;
  border: none;
  border-radius: 50%;
  background: transparent;
  color: var(--admin-text-muted, #c5c5ca);
  cursor: pointer;
}

.picker-chip-remove:hover {
  background: var(--admin-surface-hover, #38383d);
  color: var(--admin-text, #ffffff);
}

.picker-clear-btn {
  flex-shrink: 0;
  min-height: 28px;
  padding: 4px 8px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--admin-primary, #75b7ff);
  font: inherit;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
}

.picker-clear-btn:hover {
  text-decoration: underline;
}

.picker-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 18px 14px;
  border-radius: 10px;
  border: 1px dashed var(--admin-border, #353538);
  color: var(--admin-text-muted, #c5c5ca);
  font-size: 13px;
  text-align: center;
}

.picker-state--error {
  color: var(--admin-danger, #ff6961);
  border-color: var(--admin-danger, #ff6961);
}

.picker-retry-btn {
  padding: 5px 10px;
  border-radius: 7px;
  border: 1px solid var(--admin-border-strong, #4b4b50);
  background: var(--admin-surface, #1d1d1f);
  color: var(--admin-text, #ffffff);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}

.picker-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 280px;
  overflow-y: auto;
  padding-right: 2px;
}

.library-picker--compact .picker-list {
  max-height: 220px;
}

.picker-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  width: 100%;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--admin-border, #353538);
  background: var(--admin-surface-subtle, #252528);
  color: var(--admin-text, #f5f5f7);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s, background-color 0.15s;
}

.picker-item:hover {
  background: var(--admin-surface-hover, #303034);
  border-color: var(--admin-primary, #75b7ff);
}

.picker-item.selected {
  background: var(--admin-primary-soft, #162e4d);
  border-color: var(--admin-primary, #75b7ff);
}

.picker-check {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  margin-top: 1px;
  border-radius: 6px;
  border: 1.5px solid var(--admin-border-strong, #55555c);
  background: var(--admin-surface, #1d1d1f);
  color: #ffffff;
  flex-shrink: 0;
  transition: background-color 0.15s, border-color 0.15s;
}

.picker-check.checked {
  background: var(--admin-primary-solid, #0b5ed7);
  border-color: var(--admin-primary-solid, #0b5ed7);
}

.picker-item-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
  min-width: 0;
}

.picker-item-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.picker-item-name {
  font-size: 14px;
  font-weight: 700;
  color: var(--admin-text, #ffffff);
  word-break: break-word;
}

.picker-item-meta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.picker-type-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 7px;
  border-radius: 999px;
  background: var(--admin-surface, #1d1d1f);
  border: 1px solid var(--admin-border, #353538);
  color: var(--admin-text-muted, #c5c5ca);
  font-size: 11px;
  font-weight: 600;
}

.picker-item-count {
  font-size: 12px;
  font-weight: 600;
  color: var(--admin-text-dim, #a3a3aa);
}

.picker-item-desc {
  font-size: 12px;
  line-height: 1.35;
  color: var(--admin-text-muted, #c5c5ca);
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
</style>
