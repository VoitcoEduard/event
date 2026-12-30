<template>
  <div ref="rootRef" class="image-uploader" tabindex="-1" @paste="handlePaste">
    <div v-if="modelValue && !hidePreview" class="image-preview-container">
      <img :src="imageUrl" :alt="altText" class="image-preview" decoding="async" />
      <div v-if="isUploading" class="preview-uploading-overlay" role="status">
        <div class="spinner"></div>
        <span>{{ $t('image_uploader.uploading') }}</span>
      </div>
      <div class="image-actions">
        <button
          type="button"
          class="paste-overlay-btn"
          @click="handlePasteButtonClick"
          :disabled="disabled || isUploading"
          :title="$t('image_uploader.paste_replace_title')"
        >
          <AppIcon name="clipboard" :size="14" aria-hidden="true" />
          <span>{{ $t('image_uploader.paste_short') }}</span>
        </button>
        <button type="button" class="remove-btn" @click="removeImage" :disabled="disabled || isUploading">
          {{ $t('image_uploader.remove') }}
        </button>
      </div>
    </div>

    <div v-if="modelValue && hidePreview" class="compact-actions">
      <button type="button" class="change-btn" @click="triggerFileSelect" :disabled="disabled || isUploading">
        <AppIcon name="upload" :size="16" aria-hidden="true" /> {{ $t('image_uploader.change_image') }}
      </button>
      <button type="button" class="change-btn paste-compact-btn" @click="handlePasteButtonClick" :disabled="disabled || isUploading">
        <AppIcon name="clipboard" :size="16" aria-hidden="true" />
        {{ isUploading ? $t('image_uploader.uploading') : $t('image_uploader.paste_clipboard') }}
      </button>
      <button type="button" class="remove-btn-compact" @click="removeImage" :disabled="disabled || isUploading">
        <AppIcon name="close" :size="16" aria-hidden="true" /> {{ $t('image_uploader.remove_short') }}
      </button>
    </div>

    <div v-if="modelValue && awaitingPaste" class="awaiting-paste-banner" role="status">
      <AppIcon name="clipboard" :size="14" aria-hidden="true" />
      <span>{{ $t('image_uploader.awaiting_paste_hint') }}</span>
    </div>

    <div v-if="modelValue" class="alt-text-input">
      <label>{{ $t('image_uploader.alt_label') }}</label>
      <input
        type="text"
        :value="altText"
        @input="updateAltText($event.target.value)"
        :placeholder="$t('image_uploader.alt_placeholder')"
        class="alt-input"
        :disabled="disabled"
      />
    </div>

    <div v-if="!modelValue" class="upload-panel">
      <button
        ref="uploadZoneRef"
        type="button"
        class="upload-zone"
        :class="{ 'drag-over': isDragging, 'awaiting-paste': awaitingPaste, 'disabled': disabled }"
        :disabled="disabled || isUploading"
        @drop.prevent="handleDrop"
        @dragover.prevent="handleDragOver"
        @dragleave.prevent="handleDragLeave"
        @click="triggerFileSelect"
        @blur="clearAwaitingPaste"
      >
        <div v-if="!isUploading" class="upload-content">
          <AppIcon class="upload-icon" name="camera" :size="32" aria-hidden="true" />
          <span class="upload-text">{{ $t('image_uploader.click_drag') }}</span>
          <span class="upload-hint">{{ awaitingPaste ? $t('image_uploader.awaiting_paste_hint') : $t('image_uploader.hint') }}</span>
        </div>
        <div v-else class="uploading-content">
          <div class="spinner"></div>
          <span>{{ $t('image_uploader.uploading') }}</span>
        </div>
      </button>

      <button
        type="button"
        class="paste-btn"
        :disabled="disabled || isUploading"
        @click="handlePasteButtonClick"
      >
        <AppIcon name="clipboard" :size="15" aria-hidden="true" />
        <span>{{ $t('image_uploader.paste_clipboard') }}</span>
      </button>
    </div>

    <input
      ref="fileInput"
      type="file"
      accept="image/jpeg,image/png,image/gif,image/webp"
      @change="handleFileSelect"
      style="display: none"
      :disabled="disabled"
    />
  </div>
</template>

<script setup>
import { ref, computed, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { uploadImage, getImageUrl } from '../services/media'
import { useToast } from '../composables/useToast'
import {
  extractImageFromClipboardData,
  isEditableElement,
  readImageFromClipboard
} from '../utils/clipboard'
import AppIcon from './AppIcon.vue'

const { t } = useI18n()
const toast = useToast()

const props = defineProps({
  modelValue: {
    type: String,
    default: null
  },
  altText: {
    type: String,
    default: ''
  },
  eventId: {
    type: String,
    required: true
  },
  moduleId: {
    type: String,
    required: true
  },
  disabled: {
    type: Boolean,
    default: false
  },
  hidePreview: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue', 'update:altText'])

const rootRef = ref(null)
const uploadZoneRef = ref(null)
const fileInput = ref(null)
const isDragging = ref(false)
const isUploading = ref(false)
const awaitingPaste = ref(false)

let awaitingPasteTimer = null

const imageUrl = computed(() => {
  return props.modelValue ? getImageUrl(props.modelValue) : null
})

function clearAwaitingPaste() {
  awaitingPaste.value = false
  if (awaitingPasteTimer) {
    clearTimeout(awaitingPasteTimer)
    awaitingPasteTimer = null
  }
}

function focusForPaste() {
  if (uploadZoneRef.value && typeof uploadZoneRef.value.focus === 'function') {
    uploadZoneRef.value.focus()
  } else if (rootRef.value && typeof rootRef.value.focus === 'function') {
    rootRef.value.focus()
  }
}

function enterAwaitingPasteMode(toastMessage) {
  clearAwaitingPaste()
  awaitingPaste.value = true
  awaitingPasteTimer = setTimeout(() => {
    awaitingPaste.value = false
    awaitingPasteTimer = null
  }, 6000)
  focusForPaste()
  toast.info(toastMessage)
}

onUnmounted(() => {
  clearAwaitingPaste()
})

function triggerFileSelect() {
  if (props.disabled || isUploading.value) return
  fileInput.value?.click()
}

function handleDragOver() {
  if (props.disabled || isUploading.value) return
  isDragging.value = true
}

function handleDragLeave(event) {
  if (!event?.currentTarget?.contains?.(event.relatedTarget)) {
    isDragging.value = false
  }
}

async function handleFileSelect(event) {
  const file = event.target.files?.[0]
  if (file) {
    await uploadFile(file)
  }
  event.target.value = ''
}

async function handleDrop(event) {
  isDragging.value = false
  if (props.disabled || isUploading.value) return
  const file = event.dataTransfer?.files?.[0]
  if (file && file.type.startsWith('image/')) {
    await uploadFile(file)
  }
}

async function uploadFile(file, { fromClipboard = false } = {}) {
  if (props.disabled || isUploading.value) return false

  isUploading.value = true
  try {
    const result = await uploadImage(file, props.eventId, props.moduleId)
    emit('update:modelValue', result.id)
    if (fromClipboard) {
      toast.success(t('image_uploader.pasted_success'))
    }
    return true
  } catch (error) {
    console.error('Upload failed:', error)
    toast.error(t('image_uploader.error_upload', { error: error?.message || 'Unknown error' }))
    return false
  } finally {
    isUploading.value = false
  }
}

async function handlePasteButtonClick() {
  if (props.disabled || isUploading.value) return

  const result = await readImageFromClipboard()
  switch (result.status) {
    case 'ok':
      clearAwaitingPaste()
      await uploadFile(result.file, { fromClipboard: true })
      break
    case 'empty':
      toast.warning(t('image_uploader.no_image_in_clipboard'))
      break
    case 'unsupported':
      enterAwaitingPasteMode(t('image_uploader.paste_shortcut_fallback'))
      break
    case 'denied':
      enterAwaitingPasteMode(t('image_uploader.paste_permission_denied'))
      break
    case 'error':
    default:
      enterAwaitingPasteMode(t('image_uploader.clipboard_read_failed'))
      break
  }
}

async function handlePaste(event) {
  if (props.disabled || isUploading.value) return false

  const insideEditable = isEditableElement(event?.target)
  const file = extractImageFromClipboardData(event?.clipboardData, {
    ignoreWhenTextPresent: insideEditable
  })

  if (!file) {
    if (!insideEditable && awaitingPaste.value) {
      clearAwaitingPaste()
      toast.warning(t('image_uploader.no_image_in_clipboard'))
    }
    return false
  }

  event?.preventDefault?.()
  event?.stopPropagation?.()
  clearAwaitingPaste()
  await uploadFile(file, { fromClipboard: true })
  return true
}

async function removeImage() {
  if (props.disabled || isUploading.value) return

  clearAwaitingPaste()
  emit('update:modelValue', null)
  emit('update:altText', '')
}

function updateAltText(value) {
  emit('update:altText', value)
}

defineExpose({
  handleClipboardPasteEvent: handlePaste,
  uploadFile
})
</script>

<style scoped>
.image-uploader {
  width: 100%;
  min-inline-size: 0;
  box-sizing: border-box;
  outline: none;
}

.upload-panel {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.upload-zone {
  width: 100%;
  display: block;
  box-sizing: border-box;
  border: 2px dashed var(--admin-border-strong, var(--app-border-strong));
  border-radius: var(--admin-radius-sm, 8px);
  padding: 24px;
  text-align: center;
  font: inherit;
  color: var(--admin-text, var(--app-ink));
  cursor: pointer;
  transition: border-color 0.18s ease, background-color 0.18s ease;
  background-color: var(--admin-surface-subtle, var(--app-surface));
}

.upload-zone:hover:not(:disabled) {
  border-color: var(--admin-primary, var(--app-accent));
  background-color: var(--admin-surface-hover, var(--app-surface-hover));
}

.upload-zone:focus-visible {
  outline: 3px solid var(--admin-focus, var(--app-accent));
  outline-offset: 2px;
}

.upload-zone.drag-over,
.upload-zone.awaiting-paste {
  border-color: var(--admin-primary, var(--app-accent));
  background-color: var(--admin-primary-soft, var(--app-accent-soft));
}

.upload-zone.disabled,
.upload-zone:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.upload-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.upload-icon {
  font-size: 32px;
  color: var(--admin-text-muted, var(--app-muted));
}

.upload-text {
  color: var(--admin-text, var(--app-ink));
  font-size: 14px;
  font-weight: 600;
}

.upload-hint {
  color: var(--admin-text-muted, var(--app-muted));
  font-size: 12px;
}

.paste-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  width: 100%;
  min-block-size: 36px;
  padding: 8px 12px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background-color: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.18s ease, border-color 0.18s ease;
}

.paste-btn:hover:not(:disabled) {
  background-color: var(--admin-surface-hover, var(--app-surface-hover));
  border-color: var(--admin-primary, var(--app-accent));
}

.paste-btn:focus-visible {
  outline: 3px solid var(--admin-focus, var(--app-accent));
  outline-offset: 2px;
}

.paste-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.uploading-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  color: var(--admin-text-muted, var(--app-muted));
}

.spinner {
  width: 24px;
  height: 24px;
  border: 2px solid var(--admin-border-strong, var(--app-border-strong));
  border-top-color: var(--admin-primary, var(--app-accent));
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.image-preview-container {
  position: relative;
  border-radius: var(--admin-radius-md, 10px);
  overflow: hidden;
  background-color: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
}

.image-preview {
  width: 100%;
  max-height: 300px;
  object-fit: contain;
  display: block;
}

.preview-uploading-overlay {
  position: absolute;
  inset: 0;
  background: rgba(16, 17, 20, 0.68);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  color: #ffffff;
  font-size: 13px;
  z-index: 2;
}

.image-actions {
  position: absolute;
  top: 8px;
  right: 8px;
  display: flex;
  align-items: center;
  gap: 6px;
  z-index: 3;
}

.paste-overlay-btn,
.remove-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  background: rgba(20, 24, 34, 0.84);
  color: #ffffff;
  border: 1px solid rgba(255, 255, 255, 0.24);
  border-radius: 999px;
  padding: 6px 12px;
  cursor: pointer;
  font-size: 12px;
  font-weight: 700;
  transition: background-color 0.16s, border-color 0.16s;
}

.paste-overlay-btn:hover:not(:disabled) {
  background: var(--admin-primary-solid, var(--app-accent-solid));
}

.remove-btn:hover:not(:disabled) {
  background: var(--admin-danger-solid, #b91c1c);
}

.paste-overlay-btn:disabled,
.remove-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.compact-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}

.change-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: var(--admin-radius-sm, 8px);
  padding: 8px 16px;
  cursor: pointer;
  font-size: 13px;
  font-weight: 600;
  transition: background-color 0.15s ease;
}

.change-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, var(--app-surface-hover));
}

.change-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.remove-btn-compact {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  background: var(--admin-danger-soft, var(--app-rose-bg));
  color: var(--admin-danger, var(--app-rose-ink));
  border: 1px solid color-mix(in srgb, var(--admin-danger, var(--app-rose-ink)) 32%, transparent);
  border-radius: var(--admin-radius-sm, 8px);
  padding: 8px 16px;
  cursor: pointer;
  font-size: 13px;
  font-weight: 600;
  transition: filter 0.15s ease;
}

.remove-btn-compact:hover:not(:disabled) {
  filter: brightness(0.95);
}

.remove-btn-compact:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.awaiting-paste-banner {
  margin-top: 8px;
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px;
  border-radius: var(--admin-radius-sm, 8px);
  background: var(--admin-primary-soft, var(--app-accent-soft));
  border: 1px solid var(--admin-primary-border, var(--app-accent-border));
  color: var(--admin-primary, var(--app-accent));
  font-size: 12px;
  font-weight: 600;
}

.alt-text-input {
  margin-top: 12px;
}

.alt-text-input label {
  display: block;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--admin-text-muted, var(--app-muted));
  margin-bottom: 6px;
}

.alt-input {
  width: 100%;
  min-inline-size: 0;
  background-color: var(--admin-surface-subtle, var(--app-surface));
  border: 1.5px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: var(--admin-radius-sm, 8px);
  padding: 10px 12px;
  color: var(--admin-text, var(--app-ink));
  font-size: 14px;
  font-weight: 500;
  box-sizing: border-box;
}

.alt-input:focus {
  outline: none;
  background-color: var(--admin-input-focus, var(--app-input-focus));
  border-color: var(--admin-primary, var(--app-accent));
}

.alt-input::placeholder {
  color: var(--admin-text-muted, var(--app-muted));
  opacity: 1;
}

:global(html[data-admin-appearance="true"] .image-uploader .upload-zone) {
  background: var(--admin-surface-subtle) !important;
  border: 2px dashed var(--admin-border-strong) !important;
  color: var(--admin-text) !important;
}

:global(html[data-admin-appearance="true"] .image-uploader .upload-zone:hover:not(:disabled)) {
  background: var(--admin-surface-hover) !important;
  border-color: var(--admin-primary) !important;
}

:global(html[data-admin-appearance="true"] .image-uploader .upload-zone.drag-over),
:global(html[data-admin-appearance="true"] .image-uploader .upload-zone.awaiting-paste) {
  background: var(--admin-primary-soft) !important;
  border-color: var(--admin-primary) !important;
}

:global(html[data-admin-appearance="true"] .image-uploader .upload-text) {
  color: var(--admin-text) !important;
}

:global(html[data-admin-appearance="true"] .image-uploader .upload-hint) {
  color: var(--admin-text-muted) !important;
}

:global(html[data-admin-appearance="true"] .image-uploader .paste-btn) {
  background: var(--admin-surface) !important;
  border: 1px solid var(--admin-border-strong) !important;
  color: var(--admin-text) !important;
}

:global(html[data-admin-appearance="true"] .image-uploader .paste-btn:hover:not(:disabled)) {
  background: var(--admin-surface-hover) !important;
  border-color: var(--admin-primary) !important;
}

:global(html[data-admin-appearance="true"] .image-uploader .awaiting-paste-banner) {
  background: var(--admin-primary-soft) !important;
  border-color: var(--admin-primary) !important;
  color: var(--admin-primary) !important;
}

@media (pointer: coarse) {
  .change-btn,
  .remove-btn-compact,
  .remove-btn,
  .paste-overlay-btn,
  .paste-btn,
  .upload-zone {
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .alt-input {
    min-block-size: 44px;
    font-size: 16px;
  }
}
</style>
