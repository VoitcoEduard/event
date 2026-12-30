<template>
  <div class="coordinate-picker">
    <div 
      class="image-container" 
      @click="handleImageClick"
      ref="imageContainer"
    >
      <img v-if="imageUrl" :src="imageUrl" @load="onImageLoad" crossorigin="anonymous" decoding="async" />
      <div v-else class="loading-placeholder">{{ $t('common.loading') }}</div>
      
      <div 
        v-for="(target, index) in targets" 
        :key="target.id"
        class="target-marker"
        :class="{ active: selectedTargetId === target.id }"
        :style="getTargetStyle(target)"
        @click.stop="selectTarget(target.id)"
      >
        <div class="marker-point">
           <span class="target-number">{{ index + 1 }}</span>
        </div>
      </div>

      <div
        v-for="target in targets"
        :key="'hit-' + target.id"
        class="hit-area"
        :class="{ active: selectedTargetId === target.id }"
        :style="[getTargetStyle(target), getHitAreaStyle(target)]"
      ></div>
    </div>
    
    <div class="targets-list-container">
      <div class="targets-header">
         <h4>{{ $t('quiz_config.question_editor.coordinate_picker.targets_title') }} ({{ targets.length }})</h4>
         <button type="button" class="add-btn" @click.prevent="startPlacing" :disabled="isPlacing">
            {{ isPlacing ? $t('quiz_config.question_editor.coordinate_picker.placing_hint') : $t('quiz_config.question_editor.coordinate_picker.add_target') }}
         </button>
      </div>
      
      <div v-if="targets.length === 0" class="empty-targets">
        {{ $t('quiz_config.question_editor.coordinate_picker.no_targets') }}
      </div>
      
      <div class="targets-grid">
        <div v-for="(target, index) in targets" :key="target.id" class="target-row" :class="{ selected: selectedTargetId === target.id }" @click="selectTarget(target.id)">
          <div class="target-index">{{ index + 1 }}</div>
          <div class="target-inputs">
             <input 
                type="text" 
                v-model="target.label" 
                class="target-input label-input" 
                :placeholder="$t('quiz_config.question_editor.coordinate_picker.label_placeholder')" 
                @input="emitUpdate" 
             />
             <div class="target-params">
               <span>{{ $t('quiz_config.question_editor.coordinate_picker.radius_label') }}</span>
               <input type="number" v-model.number="target.radius" class="target-input prop-input" min="1" max="50" step="0.5" @input="emitUpdate" />
               <span>%</span>
             </div>
          </div>
          <button type="button" class="remove-btn-small" @click.stop="removeTarget(target.id)" :aria-label="$t('quiz_config.question_editor.coordinate_picker.remove_target')"><AppIcon name="close" :size="14" aria-hidden="true" /></button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  imageId: {
    type: String,
    required: true
  },
  targets: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['update:targets'])

const apiUrl = import.meta.env.VITE_API_URL ?? ''
const imageUrl = computed(() => {
  if (!props.imageId) return ''
  return `${apiUrl}/media/${props.imageId}/file`
})

const imageContainer = ref(null)
const isPlacing = ref(false)
const selectedTargetId = ref(null)

const localTargets = ref([...props.targets])

watch(() => props.targets, (newVal) => {
  localTargets.value = [...newVal]
}, { deep: true })

const emitUpdate = () => {
  emit('update:targets', localTargets.value)
}

const handleImageClick = (e) => {
  if (!isPlacing.value) return
  
  const rect = imageContainer.value.getBoundingClientRect()
  const x = e.clientX - rect.left
  const y = e.clientY - rect.top
  
  const width = rect.width
  const height = rect.height
  
  const xPercent = (x / width) * 100
  const yPercent = (y / height) * 100
  
  const newTarget = {
    id: Date.now().toString(),
    label: '',
    xPercent,
    yPercent,
    radius: 5
  }
  
  localTargets.value.push(newTarget)
  isPlacing.value = false
  selectedTargetId.value = newTarget.id
  emitUpdate()
}

const startPlacing = () => {
  isPlacing.value = true
  selectedTargetId.value = null
}

const selectTarget = (id) => {
  selectedTargetId.value = id
  isPlacing.value = false
}

const removeTarget = (id) => {
  localTargets.value = localTargets.value.filter(t => t.id !== id)
  if (selectedTargetId.value === id) selectedTargetId.value = null
  emitUpdate()
}

const getTargetStyle = (target) => {
  return {
    left: `${target.xPercent}%`,
    top: `${target.yPercent}%`
  }
}

const getHitAreaStyle = (target) => {
  return {
    width: `${target.radius * 2}%`,
    aspectRatio: '1',
    transform: 'translate(-50%, -50%)',
  }
}

const onImageLoad = () => {
}
</script>

<style scoped>
.coordinate-picker {
  container: coord-picker / inline-size;
  display: flex;
  flex-direction: column;
  gap: 12px;
  background: transparent;
  border-radius: var(--admin-radius-sm, 8px);
  min-inline-size: 0;
}

.coordinate-picker,
.coordinate-picker * {
  box-sizing: border-box;
}

.image-container {
  position: relative;
  width: 100%;
  max-width: 100%;
  border-radius: var(--admin-radius-sm, 8px);
  overflow: hidden;
  cursor: crosshair;
  touch-action: manipulation;
  background: var(--admin-surface-subtle, var(--app-surface, #eef2f9));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong, rgba(20, 33, 61, 0.24)));
}

.image-container img {
  width: 100%;
  height: auto;
  display: block;
}

.targets-list-container {
  background: var(--admin-surface, var(--app-card, #ffffff));
  border-radius: var(--admin-radius-md, 10px);
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  padding: 12px;
  min-inline-size: 0;
}

.targets-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}

.targets-header h4 {
  margin: 0;
  color: var(--admin-text, var(--app-ink, #14213d));
  font-size: 13px;
  font-weight: 800;
}

.add-btn {
  background: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  color: #ffffff;
  border: none;
  padding: 6px 14px;
  border-radius: 999px;
  cursor: pointer;
  font-weight: 700;
  font-size: 12px;
  transition: background-color 0.15s;
}

.add-btn:hover:not(:disabled) {
  background: var(--admin-primary-hover, var(--app-accent-hover, #1d4ed8));
}

.add-btn:disabled {
  background: var(--admin-surface-subtle, var(--app-surface, #eef2f9));
  color: var(--admin-text-dim, var(--app-dim, #60708f));
}

.empty-targets {
  text-align: center;
  padding: 16px;
  color: var(--admin-text-muted, var(--app-muted, #465472));
  font-size: 13px;
}

.targets-grid {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.target-row {
  display: flex;
  align-items: center;
  background: var(--admin-surface-subtle, var(--app-surface, #eef2f9));
  padding: 6px 10px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  gap: 10px;
  cursor: pointer;
  transition: border-color 0.15s, background-color 0.15s;
}

.target-row:hover {
  border-color: var(--admin-border-strong, var(--app-border-strong, rgba(20, 33, 61, 0.24)));
}

.target-row.selected {
  border-color: var(--admin-primary-solid, var(--app-accent, #2563eb));
  background: var(--admin-primary-soft, var(--app-accent-soft, #e3ecff));
}

.target-index {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: var(--admin-surface-hover, var(--app-surface-hover, #e3eaf7));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong, rgba(20, 33, 61, 0.24)));
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 800;
  color: var(--admin-text, var(--app-ink, #14213d));
  flex-shrink: 0;
}

.target-row.selected .target-index {
  background: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  border-color: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  color: #ffffff;
}

.target-inputs {
  flex: 1;
  min-inline-size: 0;
  display: flex;
  gap: 8px;
  align-items: center;
}

.target-input {
  background: var(--admin-surface, var(--app-card, #ffffff));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong, rgba(20, 33, 61, 0.24)));
  color: var(--admin-text, var(--app-ink, #14213d));
  padding: 5px 8px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 600;
  min-inline-size: 0;
  box-sizing: border-box;
}

.label-input {
  flex: 1;
  min-width: 0;
}

.target-params {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: var(--admin-text-muted, var(--app-muted, #465472));
  flex-shrink: 0;
}

.prop-input {
  width: 50px;
  text-align: center;
}

.remove-btn-small {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: none;
  border: none;
  border-radius: 6px;
  color: var(--admin-text-dim, var(--app-dim, #60708f));
  cursor: pointer;
  font-size: 14px;
  padding: 4px;
  transition: color 0.15s;
}

.remove-btn-small:hover {
  color: var(--admin-danger, var(--app-rose-ink, #b91c1c));
}

.target-marker {
  position: absolute;
  pointer-events: auto;
  cursor: pointer;
  z-index: 10;
}

.marker-point {
  position: absolute;
  transform: translate(-50%, -50%);
  width: 22px;
  height: 22px;
  background: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  border: 2px solid #ffffff;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 2;
  box-shadow: 0 2px 6px rgba(20, 33, 61, 0.35);
  transition: transform 0.2s, background 0.2s;
}

.target-marker.active .marker-point {
  background: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  transform: translate(-50%, -50%) scale(1.1);
}

.target-number {
  color: #ffffff;
  font-size: 10px;
  font-weight: 800;
}

.hit-area {
  position: absolute;
  border: 1.5px dashed var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  border-radius: 50%;
  background: color-mix(in srgb, var(--admin-primary-solid, #2563eb) 14%, transparent);
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.55);
  z-index: 1;
  pointer-events: none;
  transform: translate(-50%, -50%);
}

.hit-area.active {
  border-color: var(--admin-primary-solid, var(--app-accent-solid, #2563eb));
  border-style: solid;
  background: color-mix(in srgb, var(--admin-primary-solid, #2563eb) 22%, transparent);
  z-index: 2;
}

.loading-placeholder {
  width: 100%;
  height: 150px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--admin-text-muted, var(--app-muted, #465472));
  font-size: 13px;
  font-weight: 600;
}

@container coord-picker (inline-size <= 520px) {
  .target-row {
    padding: 8px 10px;
    gap: 8px;
  }

  .target-inputs {
    flex-direction: column;
    align-items: stretch;
    gap: 6px;
  }

  .label-input {
    width: 100%;
    flex: none;
  }

  .target-params {
    width: 100%;
  }
}

@media (pointer: coarse) {
  .add-btn {
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .target-input {
    min-block-size: 44px;
    font-size: 16px;
  }

  .prop-input {
    width: 72px;
  }

  .target-marker::after {
    content: "";
    position: absolute;
    top: 0;
    left: 0;
    width: 44px;
    height: 44px;
    transform: translate(-50%, -50%);
  }

  .remove-btn-small {
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .remove-btn-small::after {
    content: "";
    position: absolute;
    top: 50%;
    left: 50%;
    width: 44px;
    height: 44px;
    transform: translate(-50%, -50%);
  }
}
</style>
