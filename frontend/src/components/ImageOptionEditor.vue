<template>
  <div class="image-options-editor">
    <div class="options-header">
      <label>{{ $t('image_options_editor.label') }}</label>
      <button 
        v-if="imageOptions.length < 4" 
        type="button"
        @click="addOption"
        class="add-option-btn"
      >
        {{ $t('image_options_editor.add_image') }}
      </button>
    </div>
    
    <div class="image-options-grid">
      <div 
        v-for="(option, idx) in imageOptions" 
        :key="option.id"
        class="image-option-card"
        :class="{ 'is-correct': correctIndex === idx }"
        @paste="(event) => handleOptionPaste(idx, event)"
      >
        <div class="option-header">
          <span class="option-number">{{ idx + 1 }}</span>
          <label class="correct-radio">
            <input 
              type="radio" 
              :value="idx" 
              :checked="correctIndex === idx"
              @change="updateCorrectIndex(idx)"
            />
            <span class="radio-label">{{ $t('image_options_editor.correct') }}</span>
          </label>
          <button 
            v-if="imageOptions.length > 2" 
            type="button"
            @click="removeOption(idx)"
            class="remove-btn"
            :title="$t('image_options_editor.remove_option')"
            :aria-label="$t('image_options_editor.remove_option')"
          >
            <AppIcon name="close" :size="16" aria-hidden="true" />
          </button>
        </div>
        
        <ImageUploader
          :ref="(el) => setOptionUploaderRef(idx, el)"
          v-model="option.imageId"
          :event-id="eventId"
          :module-id="moduleId"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ImageUploader from './ImageUploader.vue'
import AppIcon from './AppIcon.vue'

const { t } = useI18n()
const props = defineProps({
  modelValue: {
    type: Array,
    required: true
  },
  correctIndex: {
    type: Number,
    required: true
  },
  eventId: {
    type: String,
    required: true
  },
  moduleId: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['update:modelValue', 'update:correctIndex'])

const optionUploaderRefs = new Map()
const setOptionUploaderRef = (idx, el) => {
  if (el) {
    optionUploaderRefs.set(idx, el)
  } else {
    optionUploaderRefs.delete(idx)
  }
}

const handleOptionPaste = (idx, event) => {
  if (event?.defaultPrevented) return
  optionUploaderRefs.get(idx)?.handleClipboardPasteEvent?.(event)
}

const imageOptions = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const updateCorrectIndex = (idx) => {
  emit('update:correctIndex', idx)
}

const addOption = () => {
  const newOption = {
    id: Date.now().toString(),
    imageId: '',
    label: ''
  }
  const newOptions = [...props.modelValue, newOption]
  emit('update:modelValue', newOptions)
}

const removeOption = (idx) => {
  const newOptions = [...props.modelValue]
  newOptions.splice(idx, 1)
  emit('update:modelValue', newOptions)
  
  if (props.correctIndex === idx) {
    emit('update:correctIndex', 0)
  } else if (props.correctIndex > idx) {
    emit('update:correctIndex', props.correctIndex - 1)
  }
}
</script>

<style scoped>
.image-options-editor {
  margin-top: 1rem;
  border-top: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  padding-top: 1rem;
  box-sizing: border-box;
  min-inline-size: 0;
}

.options-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 1rem;
}

.options-header label {
  font-weight: 700;
  color: var(--admin-text-muted, var(--app-muted, #465472));
}

.add-option-btn {
  background: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  color: #ffffff;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 999px;
  cursor: pointer;
  font-size: 0.88rem;
  font-weight: 700;
  box-shadow: var(--admin-btn-shadow, var(--app-shadow-btn));
  transition: background-color 0.15s;
}

.add-option-btn:hover {
  background: var(--admin-primary-hover, var(--app-accent-hover, #1d4ed8));
}

.image-options-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 160px), 1fr));
  gap: 1rem;
}

.image-option-card {
  border: 1.5px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  border-radius: var(--admin-radius-md, 10px);
  padding: 0.9rem;
  background: var(--admin-surface-subtle, var(--app-surface, #eef2f9));
  transition: border-color 0.15s, background-color 0.15s, box-shadow 0.15s;
  min-inline-size: 0;
  box-sizing: border-box;
}

.image-option-card.is-correct {
  border-color: var(--admin-primary-solid, var(--app-accent, #2563eb));
  background: var(--admin-option-correct-bg, var(--app-option-correct-bg, #eaf1ff));
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--admin-primary-solid, #2563eb) 36%, transparent);
}

.option-header {
  display: flex;
  align-items: center;
  margin-bottom: 0.5rem;
  gap: 0.5rem;
}

.option-number {
  font-weight: 800;
  background: var(--admin-surface, var(--app-card, #ffffff));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong, rgba(20, 33, 61, 0.24)));
  color: var(--admin-text, var(--app-ink, #14213d));
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  font-size: 0.78rem;
  flex-shrink: 0;
}

.image-option-card.is-correct .option-number {
  background: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  border-color: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  color: #ffffff;
}

.correct-radio {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  cursor: pointer;
  flex: 1;
  min-inline-size: 0;
}

.radio-label {
  font-size: 0.88rem;
  font-weight: 700;
  color: var(--admin-text, var(--app-ink, #14213d));
}

.remove-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: none;
  border: none;
  border-radius: 6px;
  color: var(--admin-text-dim, var(--app-dim, #60708f));
  cursor: pointer;
  font-size: 1.2rem;
  padding: 4px;
  line-height: 1;
  flex-shrink: 0;
}

.remove-btn:hover {
  color: var(--admin-danger, var(--app-rose-ink, #b91c1c));
}

@media (pointer: coarse) {
  .add-option-btn,
  .remove-btn {
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .correct-radio {
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .correct-radio input[type="radio"] {
    width: 20px;
    height: 20px;
  }
}
</style>
