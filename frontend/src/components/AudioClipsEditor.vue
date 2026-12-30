<template>
  <div class="audio-clips-editor">
    <div class="audio-clips-header">
      <label class="audio-clips-label">
        <AppIcon name="music" :size="15" aria-hidden="true" />
        <span>{{ $t('quiz_config.question_editor.simple_text.audio_clips') }}</span>
      </label>
      <label class="audio-upload-btn" :class="{ 'is-disabled': uploading }">
        <AppIcon name="upload" :size="14" aria-hidden="true" />
        <span>{{ uploading ? $t('quiz_config.question_editor.simple_text.uploading_audio') : $t('quiz_config.question_editor.simple_text.add_audio') }}</span>
        <input
          ref="fileInputRef"
          type="file"
          accept=".mp3,.wav,.ogg,.m4a,audio/mpeg,audio/wav,audio/ogg,audio/mp4,audio/x-m4a"
          multiple
          :disabled="uploading"
          class="audio-file-input"
          @change="handleFileSelect"
        />
      </label>
    </div>

    <p class="audio-clips-hint">{{ $t('quiz_config.question_editor.simple_text.audio_clips_hint') }}</p>
    <p v-if="uploadError" class="audio-upload-error" role="alert">{{ uploadError }}</p>

    <div v-if="clips.length > 0" class="audio-clips-list">
      <div v-for="(clip, idx) in clips" :key="clip.id || clip.mediaId || idx" class="audio-clip-row">
        <div class="audio-clip-top">
          <span class="audio-clip-badge">#{{ idx + 1 }}</span>
          <input
            type="text"
            :value="clip.label || ''"
            maxlength="80"
            class="audio-clip-label-input"
            :placeholder="$t('quiz_config.question_editor.simple_text.audio_label_placeholder', { index: idx + 1 })"
            @input="updateLabel(idx, $event.target.value)"
          />
          <div class="audio-clip-actions">
            <button
              type="button"
              class="clip-icon-btn"
              :disabled="idx === 0"
              :title="$t('quiz_config.question_editor.simple_text.move_up')"
              :aria-label="$t('quiz_config.question_editor.simple_text.move_up')"
              @click="moveClip(idx, -1)"
            >
              <AppIcon name="chevronUp" :size="14" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="clip-icon-btn"
              :disabled="idx === clips.length - 1"
              :title="$t('quiz_config.question_editor.simple_text.move_down')"
              :aria-label="$t('quiz_config.question_editor.simple_text.move_down')"
              @click="moveClip(idx, 1)"
            >
              <AppIcon name="chevronDown" :size="14" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="clip-icon-btn clip-icon-btn--danger"
              :title="$t('quiz_config.question_editor.simple_text.remove_audio')"
              :aria-label="$t('quiz_config.question_editor.simple_text.remove_audio')"
              @click="removeClip(idx)"
            >
              <AppIcon name="trash" :size="14" aria-hidden="true" />
            </button>
          </div>
        </div>
        <audio
          v-if="clip.mediaId"
          controls
          preload="none"
          class="audio-clip-preview"
          :src="getMediaUrl(clip.mediaId)"
        ></audio>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'
import { uploadAudio, getMediaUrl } from '../services/media'

const props = defineProps({
  modelValue: {
    type: Array,
    default: () => []
  },
  eventId: {
    type: String,
    default: ''
  },
  moduleId: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['update:modelValue'])
const { t } = useI18n()

const fileInputRef = ref(null)
const uploading = ref(false)
const uploadError = ref('')

const clips = computed(() => (Array.isArray(props.modelValue) ? props.modelValue : []))

function makeClipId() {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `clip_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`
}

function emitClips(next) {
  emit('update:modelValue', next.map((c) => ({
    id: c.id || makeClipId(),
    mediaId: c.mediaId,
    label: c.label || ''
  })))
}

async function handleFileSelect(event) {
  const files = Array.from(event?.target?.files || [])
  if (fileInputRef.value) fileInputRef.value.value = ''
  if (!files.length) return

  uploading.value = true
  uploadError.value = ''
  const next = clips.value.map((c) => ({ ...c }))

  try {
    for (const file of files) {
      const res = await uploadAudio(file, props.eventId, props.moduleId)
      if (res?.id) {
        next.push({
          id: makeClipId(),
          mediaId: res.id,
          label: ''
        })
        emitClips(next)
      }
    }
  } catch (err) {
    uploadError.value = err?.message || t('quiz_config.question_editor.simple_text.audio_upload_failed')
  } finally {
    uploading.value = false
  }
}

function updateLabel(index, value) {
  const next = clips.value.map((c, i) => (i === index ? { ...c, label: value } : { ...c }))
  emitClips(next)
}

function moveClip(index, delta) {
  const target = index + delta
  if (target < 0 || target >= clips.value.length) return
  const next = clips.value.map((c) => ({ ...c }))
  const [moved] = next.splice(index, 1)
  next.splice(target, 0, moved)
  emitClips(next)
}

function removeClip(index) {
  const next = clips.value.filter((_, i) => i !== index).map((c) => ({ ...c }))
  emitClips(next)
}
</script>

<style scoped>
.audio-clips-editor {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  border-radius: var(--admin-radius-md, 10px);
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  background: var(--admin-surface-subtle, var(--app-surface, #eef2f9));
}

.audio-clips-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.audio-clips-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-weight: 700;
  font-size: 13px;
  color: var(--admin-text, var(--app-ink, #14213d));
}

.audio-upload-btn {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 14px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  background: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  color: #ffffff;
  transition: background-color 0.15s ease, opacity 0.15s ease;
}

.audio-upload-btn:hover {
  background: var(--admin-primary-hover, var(--app-accent-hover, #1d4ed8));
}

.audio-upload-btn.is-disabled {
  opacity: 0.6;
  pointer-events: none;
}

.audio-upload-btn:focus-within {
  outline: 3px solid var(--admin-focus, var(--app-accent, #2563eb));
  outline-offset: 2px;
}

.audio-file-input {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

.audio-clips-hint {
  margin: 0;
  font-size: 12px;
  color: var(--admin-text-muted, var(--app-muted, #465472));
}

.audio-upload-error {
  margin: 0;
  font-size: 12px;
  color: var(--admin-danger, var(--app-rose-ink, #b91c1c));
}

.audio-clips-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.audio-clip-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 8px 10px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  background: var(--admin-surface, var(--app-card, #ffffff));
}

.audio-clip-top {
  display: flex;
  align-items: center;
  gap: 8px;
}

.audio-clip-badge {
  font-size: 12px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--admin-primary-soft, var(--app-accent-soft, #e3ecff));
  color: var(--admin-primary, var(--app-accent-deep, #1d4ed8));
  flex-shrink: 0;
}

.audio-clip-label-input {
  flex: 1;
  min-width: 0;
  padding: 6px 10px;
  border-radius: 6px;
  border: 1px solid var(--admin-border-strong, var(--app-border-strong, rgba(20, 33, 61, 0.24)));
  background: var(--admin-surface-subtle, var(--app-surface, #eef2f9));
  color: var(--admin-text, var(--app-ink, #14213d));
  font-size: 13px;
}

.audio-clip-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.clip-icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border-radius: 6px;
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  background: var(--admin-surface-subtle, var(--app-surface, #eef2f9));
  color: var(--admin-text, var(--app-ink, #14213d));
  cursor: pointer;
}

.clip-icon-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.clip-icon-btn--danger {
  color: var(--admin-danger, var(--app-rose-ink, #b91c1c));
}

@media (pointer: coarse) {
  .audio-upload-btn,
  .clip-icon-btn {
    min-height: 44px;
    min-width: 44px;
  }
}

.audio-clip-preview {
  width: 100%;
  height: 32px;
}
</style>
