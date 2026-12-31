<template>
  <Teleport to="body">
    <div v-if="visible" class="modal-overlay import-library-overlay" @click.self="handleClose">
      <div
        ref="dialogRef"
        class="import-library-dialog"
        role="dialog"
        aria-modal="true"
        :aria-label="$t('library_import.modal_title')"
        tabindex="-1"
        @keydown.escape.stop.prevent="handleClose"
      >
        <div class="modal-header">
          <div class="header-titles">
            <span class="modal-eyebrow">{{ $t('library.title') }}</span>
            <h2 class="modal-title">{{ $t('library_import.modal_title') }}</h2>
            <p class="modal-subtitle">{{ $t('library_import.modal_subtitle') }}</p>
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

        <div class="modal-body">
          <LibraryTemplatePicker
            v-model="selectedIds"
            :templates="templates"
            :loading="loadingTemplates"
            :load-error="templatesLoadError"
            @retry="fetchTemplates"
          />

          <p v-if="submitError" class="submit-error" role="alert">{{ submitError }}</p>
        </div>

        <div class="modal-footer">
          <button type="button" class="cancel-btn" :disabled="submitting" @click="handleClose">
            {{ $t('common.cancel') }}
          </button>
          <button
            type="button"
            class="import-submit-btn"
            :disabled="submitting || selectedIds.length === 0"
            @click="handleImport"
          >
            {{
              submitting
                ? $t('library_import.importing')
                : selectedIds.length > 0
                  ? $t('library_import.import_count_btn', { count: selectedIds.length }, selectedIds.length)
                  : $t('library_import.import_btn')
            }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'
import LibraryTemplatePicker from './LibraryTemplatePicker.vue'
import { API_BASE_URL, getAuthHeaders, normalizeTemplates } from '../utils'
import { useToast } from '../composables/useToast'

const props = defineProps({
  visible: { type: Boolean, default: false },
  eventId: { type: [String, Number], default: '' }
})

const emit = defineEmits(['close', 'imported'])

const { t } = useI18n()
const { success } = useToast()

const dialogRef = ref(null)
const templates = ref([])
const loadingTemplates = ref(false)
const templatesLoadError = ref(false)
const selectedIds = ref([])
const submitting = ref(false)
const submitError = ref('')

let fetchSeq = 0
let previousFocusEl = null

async function fetchTemplates() {
  const seq = ++fetchSeq
  loadingTemplates.value = true
  templatesLoadError.value = false
  try {
    const res = await fetch(`${API_BASE_URL}/templates`)
    if (seq !== fetchSeq) return
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const normalized = normalizeTemplates(await res.json())
    if (seq !== fetchSeq) return
    templates.value = normalized
  } catch {
    if (seq !== fetchSeq) return
    templatesLoadError.value = true
  } finally {
    if (seq === fetchSeq) {
      loadingTemplates.value = false
    }
  }
}

watch(
  () => props.visible,
  async (isVisible, wasVisible) => {
    if (isVisible && !wasVisible) {
      if (typeof document !== 'undefined') {
        previousFocusEl = document.activeElement
      }
      selectedIds.value = []
      submitError.value = ''
      submitting.value = false
      fetchTemplates()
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

async function handleImport() {
  if (submitting.value || selectedIds.value.length === 0 || !props.eventId) return
  submitting.value = true
  submitError.value = ''
  try {
    const response = await fetch(
      `${API_BASE_URL}/events/${encodeURIComponent(props.eventId)}/modules/import-templates`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
        body: JSON.stringify({ templateIds: selectedIds.value })
      }
    )
    if (!response.ok) {
      submitError.value = t('library_import.import_failed')
      return
    }
    const payload = await response.json().catch(() => ({}))
    const importedModules = Array.isArray(payload?.modules) ? payload.modules : []
    const count = importedModules.length || selectedIds.value.length
    success(t('library_import.imported_success', { count }, count))
    emit('imported', { modules: importedModules, count })
    emit('close')
  } catch {
    submitError.value = t('library_import.import_failed')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.import-library-overlay {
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

.import-library-dialog {
  background: var(--admin-surface, #1e1e1e);
  color: var(--admin-text, #f5f5f7);
  border: 1px solid var(--admin-border, #353538);
  border-radius: 16px;
  padding: 24px;
  width: 100%;
  max-width: 600px;
  max-height: 90dvh;
  overflow-y: auto;
  overscroll-behavior: contain;
  box-sizing: border-box;
  box-shadow: var(--admin-shadow, 0 12px 28px rgba(0, 0, 0, 0.35));
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.import-library-dialog:focus {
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

.modal-subtitle {
  margin: 0;
  font-size: 13px;
  line-height: 1.4;
  color: var(--admin-text-muted, #c5c5ca);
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

.modal-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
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
.import-submit-btn {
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

.import-submit-btn {
  border: none;
  background: var(--admin-primary-solid, #0b5ed7);
  color: #ffffff;
}

.import-submit-btn:hover:not(:disabled) {
  filter: brightness(1.08);
}

.cancel-btn:disabled,
.import-submit-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
