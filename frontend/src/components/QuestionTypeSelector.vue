<template>
  <Teleport to="body">
    <div v-if="visible" class="modal-overlay" @click.self="handleClose">
      <div
        ref="modalContainerRef"
        class="modal-container"
        role="dialog"
        aria-modal="true"
        :aria-label="$t('quiz_config.question_editor.selector.title')"
        tabindex="-1"
        @keydown.escape.stop.prevent="handleClose"
      >
        <div class="selector-header">
          <h3>{{ $t('quiz_config.question_editor.selector.title') }}</h3>
          <button type="button" class="close-btn" @click="handleClose" :aria-label="$t('common.close')">
            <AppIcon name="close" :size="18" aria-hidden="true" />
          </button>
        </div>

        <div class="types-grid">
          <button
            v-for="type in questionTypes"
            :key="type.id"
            type="button"
            class="type-card"
            @click="selectType(type.id)"
          >
            <AppIcon class="type-icon-svg" :name="type.icon" :size="36" aria-hidden="true" />
            <span class="type-label">{{ type.label }}</span>
            <span class="type-desc">{{ type.hint }}</span>
          </button>
        </div>

        <div class="selector-footer">
          <button type="button" class="cancel-btn" @click="handleClose">
            {{ $t('quiz_config.question_editor.selector.cancel') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { ref, computed, watch, nextTick, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'

const props = defineProps({ visible: { type: Boolean, default: false } })
const emit = defineEmits(['close', 'select'])
const { t } = useI18n()
const modalContainerRef = ref(null)
let previouslyFocusedEl = null

const questionTypes = computed(() => [
  { id: 'classic', icon: 'quiz', label: t('quiz_config.question_editor.types.classic'), hint: t('quiz_editor.type_hints.classic') },
  { id: 'multi_select', icon: 'listCheck', label: t('quiz_config.question_editor.types.multi_select'), hint: t('quiz_editor.type_hints.multi_select') },
  { id: 'true_false', icon: 'check', label: t('quiz_config.question_editor.types.true_false'), hint: t('quiz_editor.type_hints.true_false') },
  { id: 'range', icon: 'sliders', label: t('quiz_config.question_editor.types.range'), hint: t('quiz_editor.type_hints.range') },
  { id: 'number', icon: 'hash', label: t('quiz_config.question_editor.types.number'), hint: t('quiz_editor.type_hints.number') },
  { id: 'correct_picture', icon: 'image', label: t('quiz_config.question_editor.types.correct_picture'), hint: t('quiz_editor.type_hints.correct_picture') },
  { id: 'wrong_pictures', icon: 'search', label: t('quiz_config.question_editor.types.wrong_pictures'), hint: t('quiz_editor.type_hints.wrong_pictures') },
  { id: 'simple_text', icon: 'form', label: t('quiz_config.question_editor.types.simple_text'), hint: t('quiz_editor.type_hints.simple_text') }
])

const handleClose = () => emit('close')
const selectType = (typeId) => {
  emit('select', typeId)
  handleClose()
}

const handleWindowKeydown = (event) => {
  if (event.key === 'Escape' && props.visible) {
    event.preventDefault()
    event.stopPropagation()
    event.stopImmediatePropagation()
    handleClose()
  }
}

watch(() => props.visible, (isOpen) => {
  if (typeof window !== 'undefined') {
    if (isOpen) {
      window.addEventListener('keydown', handleWindowKeydown, true)
    } else {
      window.removeEventListener('keydown', handleWindowKeydown, true)
    }
  }
  if (typeof document === 'undefined') return
  if (isOpen) {
    previouslyFocusedEl = document.activeElement
    nextTick(() => {
      modalContainerRef.value?.focus()
    })
  } else {
    if (previouslyFocusedEl && typeof previouslyFocusedEl.focus === 'function') {
      const target = previouslyFocusedEl
      previouslyFocusedEl = null
      nextTick(() => {
        if (target.isConnected) target.focus()
      })
    }
  }
}, { immediate: true })

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleWindowKeydown, true)
  }
})
</script>

<style scoped>
.modal-overlay { position: fixed; inset: 0; background: var(--admin-overlay, rgba(20, 33, 61, 0.42)); display: flex; justify-content: center; align-items: center; z-index: 3000; overscroll-behavior: contain; }
.modal-container { background: var(--admin-surface, var(--app-card)); width: 95%; max-width: 780px; border-radius: 16px; overflow: hidden; border: 1px solid var(--admin-border-strong, var(--app-border-strong)); display: flex; flex-direction: column; box-shadow: var(--app-shadow-lift, 0 24px 48px -20px rgba(37, 52, 120, 0.22)); overscroll-behavior: contain; }
.modal-container:focus { outline: none; }
.selector-header { padding: 20px 24px; display: flex; justify-content: space-between; align-items: center; gap: 12px; border-bottom: 1px solid var(--admin-border, var(--app-border)); background: var(--admin-surface, var(--app-card)); }
.selector-header h3 { margin: 0; color: var(--admin-text, var(--app-ink)); font-size: 1.2rem; font-weight: 800; letter-spacing: -.02em; }
.close-btn { background: var(--admin-surface-subtle, var(--app-surface)); border: 1px solid var(--admin-border, var(--app-border)); color: var(--admin-text-muted, var(--app-muted)); min-width: 44px; min-height: 44px; border-radius: var(--admin-radius-sm, 8px); display: flex; align-items: center; justify-content: center; cursor: pointer; flex-shrink: 0; transition: background-color 0.15s, color 0.15s; }
.close-btn:hover { background: var(--admin-surface-hover, var(--app-surface-hover)); color: var(--admin-text, var(--app-ink)); }
.types-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 10px; padding: 20px 24px 8px; }
.type-card { width: 100%; min-inline-size: 0; font: inherit; text-align: center; background: var(--admin-surface-subtle, var(--app-surface)); border-radius: var(--admin-radius-md, 10px); padding: 18px 12px; display: flex; flex-direction: column; align-items: center; justify-content: flex-start; gap: 8px; cursor: pointer; transition: background-color 0.15s var(--app-ease, ease), border-color 0.15s var(--app-ease, ease), transform 0.14s var(--app-ease, ease); border: 1px solid var(--admin-border, var(--app-border)); color: var(--admin-primary, var(--app-accent)); }
.type-card:hover { background: var(--admin-primary-soft, var(--app-accent-soft)); border-color: var(--admin-primary-border, var(--app-accent-border)); color: var(--admin-primary, var(--app-accent)); transform: translateY(-2px); box-shadow: var(--admin-shadow, var(--app-shadow-soft)); }
.type-card:focus-visible { outline: 3px solid var(--admin-focus, var(--app-accent)); outline-offset: 2px; }
.type-label { color: var(--admin-text, var(--app-ink)); font-size: .92rem; font-weight: 800; text-align: center; overflow-wrap: break-word; }
.type-desc { color: var(--admin-text-muted, var(--app-muted)); font-size: .78rem; line-height: 1.35; text-align: center; overflow-wrap: break-word; }
.selector-footer { padding: 14px 24px 20px; display: flex; justify-content: flex-end; }
.cancel-btn { background: var(--admin-surface, var(--app-card)); border: 1px solid var(--admin-border-strong, var(--app-border-strong)); color: var(--admin-text-muted, var(--app-muted)); border-radius: 999px; padding: 8px 18px; font-weight: 700; cursor: pointer; transition: background-color 0.15s, color 0.15s; }
.cancel-btn:hover { background: var(--admin-surface-hover, var(--app-surface-hover)); color: var(--admin-text, var(--app-ink)); }

@media (max-width: 640px) {
  .modal-container {
    width: calc(100% - 24px);
    max-height: 92vh;
    max-height: 92dvh;
    overflow-y: auto;
    overscroll-behavior: contain;
  }

  .selector-header {
    padding: 14px 18px;
  }

  .selector-header h3 {
    font-size: 1.15rem;
  }

  .types-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
    padding: 16px 18px 8px;
  }

  .type-card {
    padding: 14px 10px;
    gap: 6px;
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .close-btn,
  .cancel-btn {
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .selector-footer {
    padding: 12px 18px max(16px, env(safe-area-inset-bottom, 0px));
  }
}

@media (pointer: coarse) {
  .close-btn,
  .cancel-btn,
  .type-card {
    min-block-size: 44px;
    min-inline-size: 44px;
  }
}
</style>
