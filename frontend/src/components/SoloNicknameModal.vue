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
.solo-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 900;
  background: rgba(5, 5, 10, 0.78);
  backdrop-filter: blur(6px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.solo-modal-card {
  width: 100%;
  max-width: 420px;
  background: #16161c;
  border: 1px solid #2e2e3d;
  border-radius: 20px;
  padding: 24px;
  color: #f4f4f6;
  box-shadow: 0 24px 60px rgba(0, 0, 0, 0.65);
}

.solo-modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}

.solo-modal-title {
  margin: 0;
  font-size: 19px;
  font-weight: 800;
  color: #ffffff;
}

.solo-modal-close {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  border: 1px solid #2e2e3d;
  background: #1f1f29;
  color: #d4d4dc;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.solo-modal-close:hover {
  color: #ffffff;
  border-color: #4f4f68;
}

.solo-modal-desc {
  margin: 0 0 18px;
  font-size: 14px;
  line-height: 1.5;
  color: #b4b8c2;
}

.solo-modal-form {
  display: flex;
  flex-direction: column;
}

.solo-modal-label {
  font-size: 13px;
  font-weight: 600;
  color: #e4e4ec;
  margin-bottom: 8px;
}

.solo-modal-input {
  width: 100%;
  min-height: 46px;
  padding: 10px 14px;
  border-radius: 12px;
  border: 2px solid #2e2e3d;
  background: #0d0d12;
  color: #ffffff;
  font-size: 15px;
  outline: none;
  box-sizing: border-box;
}

.solo-modal-input:focus {
  border-color: #6366f1;
}

.solo-modal-input.has-error {
  border-color: #f87171;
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

.solo-modal-error {
  color: #f87171;
  font-weight: 500;
}

.solo-modal-hint {
  color: #9ca3af;
}

.solo-modal-count {
  color: #9ca3af;
  flex-shrink: 0;
}

.solo-modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.solo-btn-secondary,
.solo-btn-primary {
  min-height: 44px;
  padding: 10px 18px;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
}

.solo-btn-secondary {
  border: 1px solid #353548;
  background: #1f1f29;
  color: #e4e4ec;
}

.solo-btn-primary {
  border: none;
  background: linear-gradient(135deg, #2d8cff 0%, #0a6cf5 100%);
  color: #ffffff;
}

.solo-btn-secondary:disabled,
.solo-btn-primary:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.solo-modal-backdrop.is-warm {
  color-scheme: light;
  background: rgba(44, 34, 27, 0.45);
}

.solo-modal-backdrop.is-warm .solo-modal-card {
  background: #fffdf9;
  border-color: #e5d6c1;
  color: #2c221b;
  box-shadow: 0 24px 60px rgba(68, 44, 22, 0.2);
}

.solo-modal-backdrop.is-warm .solo-modal-title {
  font-family: 'Lora', Georgia, 'Times New Roman', serif;
  color: #2c221b;
}

.solo-modal-backdrop.is-warm .solo-modal-close {
  border-color: #d9c7b0;
  background: #f7efe2;
  color: #4d3c2e;
}

.solo-modal-backdrop.is-warm .solo-modal-close:hover {
  color: #2c221b;
  border-color: #b84e29;
}

.solo-modal-backdrop.is-warm .solo-modal-desc {
  color: #5e4d40;
}

.solo-modal-backdrop.is-warm .solo-modal-label {
  color: #2c221b;
}

.solo-modal-backdrop.is-warm .solo-modal-input {
  border-color: #b39a7d;
  background: #fffdf9;
  color: #2c221b;
}

.solo-modal-backdrop.is-warm .solo-modal-input::placeholder {
  color: #8a7562;
}

.solo-modal-backdrop.is-warm .solo-modal-input:focus {
  border-color: #b84e29;
  box-shadow: 0 0 0 3px rgba(184, 78, 41, 0.16);
}

.solo-modal-backdrop.is-warm .solo-modal-input.has-error {
  border-color: #b42318;
}

.solo-modal-backdrop.is-warm .solo-modal-error {
  color: #b42318;
}

.solo-modal-backdrop.is-warm .solo-modal-hint,
.solo-modal-backdrop.is-warm .solo-modal-count {
  color: #6b5949;
}

.solo-modal-backdrop.is-warm .solo-btn-secondary {
  border-color: #d4c0a7;
  background: #f4ebdc;
  color: #3e2f25;
}

.solo-modal-backdrop.is-warm .solo-btn-primary {
  background: linear-gradient(135deg, #d16840 0%, #b84e29 100%);
  color: #fffdf9;
}

.solo-modal-backdrop.is-warm :focus-visible {
  outline: 3px solid #b84e29;
  outline-offset: 2px;
}
</style>
