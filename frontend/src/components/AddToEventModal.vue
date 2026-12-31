<template>
  <Teleport to="body">
    <div v-if="visible && template" class="modal-overlay add-to-event-overlay" @click.self="handleClose">
      <div
        ref="dialogRef"
        class="add-to-event-dialog"
        role="dialog"
        aria-modal="true"
        :aria-label="$t('library_import.add_to_event_title')"
        tabindex="-1"
        @keydown.escape.stop.prevent="handleClose"
      >
        <div class="modal-header">
          <div class="header-titles">
            <span class="modal-eyebrow">{{ $t('admin_shell.events') }}</span>
            <h2 class="modal-title">{{ $t('library_import.add_to_event_title') }}</h2>
          </div>
          <button
            type="button"
            class="close-btn"
            :aria-label="$t('common.close')"
            @click="handleClose"
          >
            <AppIcon name="close" :size="18" aria-hidden="true" />
          </button>
        </div>

        <div class="template-summary">
          <span class="template-summary-icon">
            <AppIcon :name="getTemplateTypeIcon(resolveTemplateModuleType(template))" :size="18" aria-hidden="true" />
          </span>
          <div class="template-summary-body">
            <strong class="template-summary-name">{{ template.name }}</strong>
            <span class="template-summary-meta">{{ formatTemplateCountLabel(template, t) }}</span>
          </div>
        </div>

        <div class="field-group">
          <label for="add-to-event-module-name" class="field-label">
            {{ $t('library_import.module_name_label') }}
          </label>
          <input
            id="add-to-event-module-name"
            v-model="moduleName"
            type="text"
            class="field-input"
            :placeholder="template.name"
          />
        </div>

        <div class="field-group">
          <span class="field-label">{{ $t('library_import.select_event_label') }}</span>
          <div class="search-wrap">
            <AppIcon name="search" :size="15" class="search-icon" aria-hidden="true" />
            <input
              v-model="searchQuery"
              type="search"
              class="search-input"
              :placeholder="$t('library_import.search_events_placeholder')"
              :aria-label="$t('library_import.search_events_placeholder')"
            />
          </div>

          <div v-if="loadingEvents" class="list-state">
            {{ $t('admin.loading_events') }}
          </div>
          <div v-else-if="eventsLoadError" class="list-state list-state--error">
            <span>{{ $t('library_import.events_load_failed') }}</span>
            <button type="button" class="retry-btn" @click="fetchEvents">
              {{ $t('event_details.retry') }}
            </button>
          </div>
          <div v-else-if="events.length === 0" class="list-state">
            <span>{{ $t('library_import.no_events') }}</span>
          </div>
          <div v-else-if="filteredEvents.length === 0" class="list-state">
            {{ $t('library_import.no_matching_events') }}
          </div>
          <div
            v-else
            class="events-list"
            role="listbox"
            :aria-label="$t('library_import.select_event_label')"
          >
            <button
              v-for="ev in filteredEvents"
              :key="ev.id"
              type="button"
              role="option"
              class="event-option"
              :class="{ selected: selectedEventId === ev.id }"
              :aria-selected="selectedEventId === ev.id ? 'true' : 'false'"
              :data-event-id="ev.id"
              @click="selectedEventId = ev.id"
            >
              <div class="event-option-top">
                <span class="event-option-name">{{ ev.name }}</span>
                <span
                  class="event-status-pill"
                  :class="ev.isActive ? 'is-active' : 'is-inactive'"
                >
                  {{ ev.isActive ? $t('admin.status_active') : $t('admin.status_inactive') }}
                </span>
              </div>
              <div class="event-option-meta">
                <span v-if="ev.pin">PIN {{ ev.pin }}</span>
                <span>{{ $t('library_import.event_modules_count', { count: (ev.modules || []).length }, (ev.modules || []).length) }}</span>
              </div>
            </button>
          </div>
        </div>

        <p v-if="submitError" class="submit-error" role="alert">{{ submitError }}</p>

        <div class="modal-footer">
          <button type="button" class="cancel-btn" :disabled="submitting" @click="handleClose">
            {{ $t('common.cancel') }}
          </button>
          <button
            type="button"
            class="submit-btn"
            :disabled="submitting || !selectedEventId"
            @click="handleSubmit"
          >
            {{ submitting ? $t('library_import.importing') : $t('library_import.add_to_event_confirm') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'
import { API_BASE_URL, getAuthHeaders } from '../utils'
import {
  formatTemplateCountLabel,
  getTemplateTypeIcon,
  resolveTemplateModuleType
} from '../utils/templateHelpers'
import { useToast } from '../composables/useToast'

const props = defineProps({
  visible: { type: Boolean, default: false },
  template: { type: Object, default: null }
})

const emit = defineEmits(['close', 'added'])

const { t } = useI18n()
const { success } = useToast()

const dialogRef = ref(null)
const events = ref([])
const loadingEvents = ref(false)
const eventsLoadError = ref(false)
const searchQuery = ref('')
const selectedEventId = ref('')
const moduleName = ref('')
const submitting = ref(false)
const submitError = ref('')

let fetchSeq = 0
let previousFocusEl = null

const filteredEvents = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return events.value
  return events.value.filter((ev) => (
    String(ev.name || '').toLowerCase().includes(q) ||
    String(ev.description || '').toLowerCase().includes(q) ||
    String(ev.pin || '').toLowerCase().includes(q)
  ))
})

async function fetchEvents() {
  const seq = ++fetchSeq
  loadingEvents.value = true
  eventsLoadError.value = false
  try {
    const res = await fetch(`${API_BASE_URL}/events`)
    if (seq !== fetchSeq) return
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    if (seq !== fetchSeq) return
    events.value = Array.isArray(data) ? data : []
  } catch {
    if (seq !== fetchSeq) return
    eventsLoadError.value = true
  } finally {
    if (seq === fetchSeq) {
      loadingEvents.value = false
    }
  }
}

watch(
  () => [props.visible, props.template?.id],
  async ([isVisible], [wasVisible] = []) => {
    if (isVisible && props.template) {
      if (!wasVisible && typeof document !== 'undefined') {
        previousFocusEl = document.activeElement
      }
      moduleName.value = props.template.name || ''
      searchQuery.value = ''
      selectedEventId.value = ''
      submitError.value = ''
      submitting.value = false
      fetchEvents()
      await nextTick()
      dialogRef.value?.focus?.()
    } else if (!isVisible && wasVisible) {
      fetchSeq++
      const target = previousFocusEl
      previousFocusEl = null
      if (target && typeof target.focus === 'function' && target.isConnected) {
        target.focus()
      }
    }
  }
)

function handleClose() {
  if (submitting.value) return
  emit('close')
}

async function handleSubmit() {
  if (submitting.value || !selectedEventId.value || !props.template?.id) return
  const targetEvent = events.value.find((ev) => ev.id === selectedEventId.value) || null
  submitting.value = true
  submitError.value = ''
  try {
    const body = { templateIds: [props.template.id] }
    const trimmedName = moduleName.value.trim()
    if (trimmedName) {
      body.name = trimmedName
    }
    const response = await fetch(
      `${API_BASE_URL}/events/${encodeURIComponent(selectedEventId.value)}/modules/import-templates`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
        body: JSON.stringify(body)
      }
    )
    if (!response.ok) {
      submitError.value = t('library_import.import_failed')
      return
    }
    const payload = await response.json().catch(() => ({}))
    const modules = Array.isArray(payload?.modules) ? payload.modules : []
    success(
      t('library_import.added_to_event_success', {
        name: trimmedName || props.template.name,
        event: targetEvent?.name || ''
      })
    )
    emit('added', { event: targetEvent, modules })
    emit('close')
  } catch {
    submitError.value = t('library_import.import_failed')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.add-to-event-overlay {
  position: fixed;
  inset: 0;
  background: var(--admin-overlay, rgba(0, 0, 0, 0.7));
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  z-index: 1000;
  overscroll-behavior: contain;
}

.add-to-event-dialog {
  background: var(--admin-surface, #1e1e1e);
  color: var(--admin-text, #f5f5f7);
  border: 1px solid var(--admin-border, #353538);
  border-radius: 16px;
  padding: 24px;
  width: 100%;
  max-width: 540px;
  max-height: 90dvh;
  overflow-y: auto;
  overscroll-behavior: contain;
  box-sizing: border-box;
  box-shadow: var(--admin-shadow, 0 12px 28px rgba(0, 0, 0, 0.35));
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.add-to-event-dialog:focus {
  outline: none;
}

.modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.header-titles {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.modal-eyebrow {
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--admin-primary, #75b7ff);
}

.modal-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: var(--admin-text, #ffffff);
}

.close-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 40px;
  min-height: 40px;
  padding: 0;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  color: var(--admin-text-muted, #c5c5ca);
  cursor: pointer;
}

.close-btn:hover {
  background: var(--admin-surface-hover, #303034);
  color: var(--admin-text, #ffffff);
}

.template-summary {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--admin-surface-subtle, #252528);
  border: 1px solid var(--admin-border, #353538);
}

.template-summary-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 9px;
  background: var(--admin-primary-soft, #162e4d);
  color: var(--admin-primary, #75b7ff);
  flex-shrink: 0;
}

.template-summary-body {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.template-summary-name {
  font-size: 14px;
  font-weight: 700;
  color: var(--admin-text, #ffffff);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.template-summary-meta {
  font-size: 12px;
  color: var(--admin-text-muted, #c5c5ca);
}

.field-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.field-label {
  font-size: 13px;
  font-weight: 700;
  color: var(--admin-text, #f5f5f7);
}

.field-input,
.search-input {
  width: 100%;
  min-height: 40px;
  padding: 8px 12px;
  border-radius: 9px;
  border: 1px solid var(--admin-border-strong, #4b4b50);
  background: var(--admin-input-bg, #2c2c2e);
  color: var(--admin-text, #ffffff);
  font: inherit;
  font-size: 14px;
  box-sizing: border-box;
}

.search-wrap {
  position: relative;
  display: flex;
  align-items: center;
}

.search-icon {
  position: absolute;
  left: 11px;
  color: var(--admin-text-dim, #a3a3aa);
  pointer-events: none;
}

.search-input {
  padding-left: 34px;
}

.field-input:focus,
.search-input:focus {
  outline: none;
  border-color: var(--admin-primary, #75b7ff);
}

.list-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 18px 12px;
  border-radius: 10px;
  border: 1px dashed var(--admin-border, #353538);
  color: var(--admin-text-muted, #c5c5ca);
  font-size: 13px;
  text-align: center;
}

.list-state--error {
  color: var(--admin-danger, #ff6961);
  border-color: var(--admin-danger, #ff6961);
}

.retry-btn {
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

.events-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 240px;
  overflow-y: auto;
}

.event-option {
  display: flex;
  flex-direction: column;
  gap: 4px;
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

.event-option:hover {
  background: var(--admin-surface-hover, #303034);
  border-color: var(--admin-primary, #75b7ff);
}

.event-option.selected {
  background: var(--admin-primary-soft, #162e4d);
  border-color: var(--admin-primary, #75b7ff);
}

.event-option-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.event-option-name {
  font-size: 14px;
  font-weight: 700;
  color: var(--admin-text, #ffffff);
}

.event-status-pill {
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 700;
  flex-shrink: 0;
}

.event-status-pill.is-active {
  background: rgba(43, 138, 87, 0.22);
  color: #7ee2a8;
}

.event-status-pill.is-inactive {
  background: var(--admin-surface, #1d1d1f);
  color: var(--admin-text-dim, #a3a3aa);
}

.event-option-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;
  color: var(--admin-text-muted, #c5c5ca);
}

.submit-error {
  margin: 0;
  padding: 10px 12px;
  border-radius: 8px;
  background: rgba(255, 69, 58, 0.14);
  border: 1px solid var(--admin-danger, #ff453a);
  color: var(--admin-danger, #ff6961);
  font-size: 13px;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding-top: 8px;
  border-top: 1px solid var(--admin-border, #353538);
}

.cancel-btn,
.submit-btn {
  min-height: 42px;
  padding: 9px 16px;
  border-radius: 10px;
  font: inherit;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
}

.cancel-btn {
  border: 1px solid var(--admin-border-strong, #4b4b50);
  background: var(--admin-surface-subtle, #252528);
  color: var(--admin-text, #f5f5f7);
}

.cancel-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, #303034);
}

.submit-btn {
  border: none;
  background: var(--admin-primary-solid, #0b5ed7);
  color: #ffffff;
}

.submit-btn:hover:not(:disabled) {
  filter: brightness(1.08);
}

.cancel-btn:disabled,
.submit-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
