<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="solo-modal-backdrop"
      :class="{ 'is-warm': theme === 'warm' }"
      role="presentation"
      @click.self="!saving && emit('close')"
    >
      <div
        class="solo-modal-card"
        role="dialog"
        aria-modal="true"
        aria-labelledby="solo-nickname-modal-title"
      >
        <div class="solo-modal-header">
          <h2 id="solo-nickname-modal-title" class="solo-modal-title">
            {{ initialName ? $t('solo.nickname.edit_title') : $t('solo.nickname.create_title') }}
          </h2>
          <button
            type="button"
            class="solo-modal-close"
            :disabled="saving"
            :aria-label="$t('common.close')"
            @click="!saving && emit('close')"
          >
            <AppIcon name="close" :size="18" aria-hidden="true" />
          </button>
        </div>

        <p class="solo-modal-desc">{{ $t('solo.nickname.description') }}</p>

        <form class="solo-modal-form" @submit.prevent="handleSubmit">
          <label for="solo-nickname-input" class="solo-modal-label">
            {{ $t('solo.nickname.label') }}
          </label>
          <input
            id="solo-nickname-input"
            ref="inputRef"
            v-model="nameInput"
            type="text"
            maxlength="40"
            class="solo-modal-input"
            :class="{ 'has-error': Boolean(errorMessage) }"
            :placeholder="$t('solo.nickname.placeholder')"
            :aria-invalid="errorMessage ? 'true' : undefined"
            :aria-describedby="errorMessage ? 'solo-nickname-error' : undefined"
            @input="errorMessage = ''"
          />
          <div class="solo-modal-meta">
            <span v-if="errorMessage" id="solo-nickname-error" class="solo-modal-error" role="alert">
              {{ errorMessage }}
            </span>
            <span v-else class="solo-modal-hint">{{ $t('solo.nickname.hint') }}</span>
            <span class="solo-modal-count">{{ nameInput.trim().length }}/40</span>
          </div>

          <div class="solo-modal-actions">
            <button
              type="button"
              class="solo-btn-secondary"
              :disabled="saving"
              @click="emit('close')"
            >
              {{ $t('common.cancel') }}
            </button>
            <button
              type="submit"
              class="solo-btn-primary"
              :disabled="saving"
            >
              {{ saving ? $t('common.saving') : $t('solo.nickname.save_btn') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'
import { ensureSoloPlayer } from '../services/soloGames'

const props = defineProps({
  open: { type: Boolean, default: false },
  initialName: { type: String, default: '' },
  theme: { type: String, default: 'dark' }
})

const emit = defineEmits(['close', 'saved'])

const { t } = useI18n()
const nameInput = ref('')
const errorMessage = ref('')
const saving = ref(false)
const inputRef = ref(null)

function handleKeydown(event) {
  if (event.key === 'Escape' && props.open && !saving.value) {
    emit('close')
  }
}

watch(
  () => props.open,
  async (isOpen) => {
    if (isOpen) {
      nameInput.value = props.initialName || ''
      errorMessage.value = ''
      window.addEventListener('keydown', handleKeydown)
      await nextTick()
      inputRef.value?.focus?.()
    } else {
      window.removeEventListener('keydown', handleKeydown)
    }
  },
  { immediate: true }
)

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
})

async function handleSubmit() {
  const trimmed = nameInput.value.trim()
  if (trimmed.length < 1 || trimmed.length > 40) {
    errorMessage.value = t('solo.nickname.validation_length')
    return
  }

  saving.value = true
  errorMessage.value = ''
  try {
    const player = await ensureSoloPlayer(trimmed)
    emit('saved', player)
    emit('close')
  } catch (err) {
    errorMessage.value = err?.message || t('solo.nickname.save_failed')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.solo-modal-backdrop,
.solo-modal-backdrop.is-warm {
  position: fixed;
  inset: 0;
  z-index: 900;
  background: rgba(16, 17, 20, 0.56);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.solo-modal-card,
.solo-modal-backdrop.is-warm .solo-modal-card {
  width: 100%;
  max-width: 420px;
  background: var(--app-card);
  border: 1px solid var(--app-border-strong);
  border-radius: var(--app-radius-md);
  padding: 22px;
  color: var(--app-ink);
  box-shadow: var(--app-shadow-lift);
}

.solo-modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}

.solo-modal-title,
.solo-modal-backdrop.is-warm .solo-modal-title {
  margin: 0;
  font-family: var(--app-font);
  font-size: 18px;
  font-weight: 800;
  letter-spacing: -0.025em;
  color: var(--app-ink);
}

.solo-modal-close,
.solo-modal-backdrop.is-warm .solo-modal-close {
  width: 36px;
  height: 36px;
  border-radius: 8px;
  border: 1px solid var(--app-border-strong);
  background: var(--app-surface);
  color: var(--app-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.solo-modal-close:hover,
.solo-modal-backdrop.is-warm .solo-modal-close:hover {
  color: var(--app-ink);
  border-color: var(--app-accent-border);
}

.solo-modal-desc,
.solo-modal-backdrop.is-warm .solo-modal-desc {
  margin: 0 0 18px;
  font-size: 14px;
  line-height: 1.5;
  color: var(--app-muted);
}

.solo-modal-form {
  display: flex;
  flex-direction: column;
}

.solo-modal-label,
.solo-modal-backdrop.is-warm .solo-modal-label {
  font-size: 13px;
  font-weight: 700;
  color: var(--app-ink);
  margin-bottom: 8px;
}

.solo-modal-input,
.solo-modal-backdrop.is-warm .solo-modal-input {
  width: 100%;
  min-height: 44px;
  padding: 10px 14px;
  border-radius: var(--app-radius-sm);
  border: 1.5px solid var(--app-border-strong);
  background: var(--app-surface);
  color: var(--app-ink);
  font-size: 15px;
  outline: none;
  box-sizing: border-box;
}

.solo-modal-input::placeholder,
.solo-modal-backdrop.is-warm .solo-modal-input::placeholder {
  color: var(--app-placeholder);
}

.solo-modal-input:focus,
.solo-modal-backdrop.is-warm .solo-modal-input:focus {
  background: var(--app-input-focus);
  border-color: var(--app-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 18%, transparent);
}

.solo-modal-input.has-error,
.solo-modal-backdrop.is-warm .solo-modal-input.has-error {
  border-color: var(--app-rose-ink);
}

.solo-modal-meta {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  margin-top: 8px;
  margin-bottom: 20px;
  font-size: 12px;
}

.solo-modal-error,
.solo-modal-backdrop.is-warm .solo-modal-error {
  color: var(--app-rose-ink);
  font-weight: 600;
}

.solo-modal-hint,
.solo-modal-count,
.solo-modal-backdrop.is-warm .solo-modal-hint,
.solo-modal-backdrop.is-warm .solo-modal-count {
  color: var(--app-muted);
}

.solo-modal-count {
  flex-shrink: 0;
}

.solo-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.solo-btn-secondary,
.solo-btn-primary {
  min-height: 42px;
  padding: 9px 18px;
  border-radius: 999px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
}

.solo-btn-secondary,
.solo-modal-backdrop.is-warm .solo-btn-secondary {
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-ink);
}

.solo-btn-primary,
.solo-modal-backdrop.is-warm .solo-btn-primary {
  border: none;
  background: var(--app-accent);
  color: #ffffff;
  box-shadow: var(--app-shadow-btn);
}

.solo-btn-secondary:disabled,
.solo-btn-primary:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.solo-modal-backdrop :focus-visible {
  outline: 3px solid var(--app-accent);
  outline-offset: 2px;
}
</style>
