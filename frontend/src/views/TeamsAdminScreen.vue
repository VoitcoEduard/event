<template>
  <AdminLayout :breadcrumbs="breadcrumbs">
    <div class="teams-admin-wrapper">
      <div class="teams-admin-header">
        <div class="teams-admin-nav-content">
          <div class="teams-admin-context">
            <span v-if="eventName">{{ eventName }}</span>
            <h1>{{ selected?.name || $t('teams_module.teams') }}</h1>
          </div>
          <label v-if="teamModules.length > 1" class="teams-admin-picker">
            <span>{{ $t('teams_module.activity') }}</span>
            <select v-model="selectedId">
              <option value="">{{ $t('teams_module.select_activity') }}</option>
              <option v-for="module in teamModules" :key="module.id" :value="module.id">{{ module.name }}</option>
            </select>
          </label>
        </div>
      </div>

      <div class="teams-admin-body">
        <div v-if="error" class="teams-error teams-page-message" role="alert">
          <p>{{ error }}</p>
          <button type="button" class="teams-retry-btn" @click="loadEventTeams(eventId)">
            {{ $t('common.retry') }}
          </button>
        </div>
        <p v-else-if="loading" class="teams-picker-message" role="status" aria-live="polite">{{ $t('teams_module.loading') }}</p>
        <TeamsActivityAdmin v-else-if="selected" :key="selected.id" :event-id="eventId" :module="selected" :modules="modules" />
        <div v-else-if="teamModules.length === 0" class="teams-picker-message teams-empty-state">
          <div class="teams-empty-icon" aria-hidden="true">
            <AppIcon name="teams" :size="28" />
          </div>
          <h2>{{ $t('teams_module.no_activities') }}</h2>
          <p>{{ $t('teams_module.no_activities_hint') }}</p>
          <router-link
            :to="eventId ? `/admin/events/${encodeURIComponent(eventId)}` : '/admin/events'"
            class="teams-back-btn"
          >
            <AppIcon name="arrowLeft" :size="16" />
            <span>{{ eventId ? $t('teams_module.back_event') : $t('admin_shell.events') }}</span>
          </router-link>
        </div>
        <p v-else class="teams-picker-message">{{ $t('teams_module.select_activity') }}</p>
      </div>
    </div>
  </AdminLayout>
</template>

<script setup>
import { ref, computed, watch, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { API_BASE_URL } from '../utils'
import AdminLayout from '../components/AdminLayout.vue'
import AppIcon from '../components/AppIcon.vue'
import TeamsActivityAdmin from '../components/TeamsActivityAdmin.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

function normalizeQueryParam(raw) {
  if (Array.isArray(raw)) return raw[0] ? String(raw[0]) : ''
  return raw ? String(raw) : ''
}

const eventId = computed(() => {
  return normalizeQueryParam(route.params?.eventId ?? route.params?.id ?? route.query?.eventId)
})

const modules = ref([])
const eventName = ref('')
const error = ref('')
const loading = ref(false)
const selectedId = ref(normalizeQueryParam(route.query.moduleId))

const teamModules = computed(() => modules.value.filter(module => module.type === 'teams'))
const selected = computed(() => teamModules.value.find(module => module.id === selectedId.value))

const breadcrumbs = computed(() => [
  { label: t('admin_shell.events'), to: '/admin/events' },
  {
    label: eventName.value || t('event_details.event_fallback'),
    to: eventId.value ? `/admin/events/${encodeURIComponent(eventId.value)}` : '/admin/events'
  },
  { label: t('teams_module.teams') }
])

watch(() => route.query.moduleId, value => {
  const normalized = normalizeQueryParam(value)
  if (normalized !== selectedId.value) {
    selectedId.value = normalized
  }
})

watch(selectedId, value => {
  if (normalizeQueryParam(route.query.moduleId) !== value) {
    router.replace({ query: { ...route.query, moduleId: value || undefined } })
  }
})

let activeController = null
let loadGeneration = 0

onBeforeUnmount(() => {
  if (activeController) activeController.abort()
})

async function loadEventTeams(id) {
  if (!id) return
  if (activeController) activeController.abort()
  const controller = new AbortController()
  activeController = controller
  const generation = ++loadGeneration

  loading.value = true
  error.value = ''
  try {
    const response = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(id)}`, {
      credentials: 'include',
      signal: controller.signal
    })
    if (!response.ok) {
      const body = await response.text().catch(() => '')
      console.error('Failed to load event teams:', response.status, body)
      throw new Error(t('teams_module.load_failed'))
    }
    const event = await response.json()
    if (generation !== loadGeneration) return
    eventName.value = event.name || ''
    modules.value = event.modules || []

    const available = teamModules.value
    if (selectedId.value && !available.some(module => module.id === selectedId.value)) {
      selectedId.value = ''
    }
    if (!selectedId.value && available.length === 1) {
      selectedId.value = available[0].id
    }
  } catch (err) {
    if (err?.name === 'AbortError' || generation !== loadGeneration) return
    console.error('Failed to load event teams:', err)
    error.value = t('teams_module.load_failed')
  } finally {
    if (generation === loadGeneration) {
      loading.value = false
    }
  }
}

watch(eventId, (id, oldId) => {
  if (oldId && id !== oldId) {
    modules.value = []
    eventName.value = ''
    selectedId.value = ''
  }
  loadEventTeams(id)
}, { immediate: true })
</script>

<style scoped>
.teams-admin-wrapper {
  background: var(--admin-bg, #121212);
  min-height: 100%;
  color: var(--admin-text, #fff);
  box-sizing: border-box;
}

.teams-admin-wrapper * {
  box-sizing: border-box;
}

.teams-admin-header {
  padding: 18px 0;
  background: var(--admin-surface, #1e1e1e);
  border-bottom: 1px solid var(--admin-border, #333);
}

.teams-admin-nav-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  max-width: 1180px;
  margin: 0 auto;
  padding: 0 32px;
}

.teams-admin-context {
  display: flex;
  flex-direction: column;
  min-width: 0;
  overflow-wrap: break-word;
}

.teams-admin-context span {
  color: var(--admin-text-muted, #9ca3af);
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.8px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.teams-admin-context h1 {
  font-size: clamp(20px, 4.5vw, 26px);
  line-height: 1.2;
  margin: 0;
  overflow-wrap: break-word;
  word-break: break-word;
}

.teams-admin-picker {
  display: flex;
  align-items: center;
  gap: 12px;
  color: var(--admin-text-muted, #9ca3af);
  font-size: 12px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.6px;
  min-width: 0;
}

.teams-admin-picker span {
  overflow-wrap: break-word;
}

.teams-admin-picker select {
  min-width: 220px;
  max-width: 360px;
  min-height: 44px;
  background: var(--admin-surface, #252525);
  border: 1px solid var(--admin-border-strong, #444);
  color: var(--admin-text, #fff);
  border-radius: 8px;
  padding: 10px 36px 10px 12px;
  font-family: inherit;
  font-size: 14px;
  font-weight: 500;
  text-transform: none;
  letter-spacing: normal;
}

.teams-admin-body {
  max-width: 1180px;
  margin: 0 auto;
  padding: 28px 32px;
}

.teams-page-message,
.teams-picker-message {
  margin: 0;
  padding: 20px 24px;
}

.teams-error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  background: var(--admin-danger-soft, rgba(220, 38, 38, 0.14));
  border: 1px solid var(--admin-danger-border, rgba(220, 38, 38, 0.4));
  color: var(--admin-danger, #fca5a5);
  border-radius: 12px;
}

.teams-error p {
  margin: 0;
  font-size: 14px;
  font-weight: 500;
}

.teams-retry-btn {
  min-height: 36px;
  padding: 0 14px;
  border-radius: 8px;
  border: 1px solid var(--admin-danger-border, rgba(220, 38, 38, 0.4));
  background: transparent;
  color: inherit;
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.teams-picker-message {
  color: var(--admin-text-muted, #9ca3af);
  background: var(--admin-surface, #1e1e1e);
  border: 1px solid var(--admin-border, #333);
  border-radius: 12px;
  line-height: 1.5;
}

.teams-empty-state {
  max-width: 540px;
  margin: 20px auto;
  padding: 36px 28px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 12px;
}

.teams-empty-icon {
  width: 56px;
  height: 56px;
  border-radius: 14px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.06));
  border: 1px solid var(--admin-border, #333);
  color: var(--admin-primary, #5d8cf7);
  margin-bottom: 4px;
}

.teams-empty-state h2 {
  margin: 0;
  color: var(--admin-text, #fff);
  font-size: 17px;
  font-weight: 600;
  line-height: 1.35;
}

.teams-empty-state p {
  margin: 0;
  max-width: 420px;
  color: var(--admin-text-muted, #9ca3af);
  font-size: 14px;
  line-height: 1.5;
}

.teams-back-btn {
  margin-top: 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 40px;
  padding: 0 18px;
  border-radius: 8px;
  background: var(--admin-surface-subtle, rgba(255, 255, 255, 0.08));
  border: 1px solid var(--admin-border-strong, #444);
  color: var(--admin-text, #fff);
  text-decoration: none;
  font-size: 14px;
  font-weight: 600;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.teams-back-btn:hover {
  background: var(--admin-surface-hover, rgba(255, 255, 255, 0.12));
  border-color: var(--admin-primary, #5d8cf7);
}

.teams-admin-picker select:focus-visible,
.teams-back-btn:focus-visible,
.teams-retry-btn:focus-visible {
  outline: 2px solid var(--admin-primary, #5d8cf7);
  outline-offset: 2px;
}

@media (max-width: 760px) {
  .teams-admin-header {
    padding: 14px 0;
  }

  .teams-admin-nav-content {
    padding: 0 16px;
  }

  .teams-admin-nav-content,
  .teams-admin-picker {
    align-items: stretch;
    flex-direction: column;
    gap: 12px;
  }

  .teams-admin-context span {
    white-space: normal;
    overflow: visible;
    text-overflow: clip;
  }

  .teams-admin-picker {
    gap: 6px;
  }

  .teams-admin-picker select {
    min-width: 0;
    max-width: none;
    width: 100%;
    font-size: 16px;
  }

  .teams-admin-body {
    padding: 16px max(16px, env(safe-area-inset-right, 0px)) calc(64px + env(safe-area-inset-bottom, 0px)) max(16px, env(safe-area-inset-left, 0px));
  }

  .teams-page-message,
  .teams-picker-message {
    margin: 0;
    padding: 16px;
  }

  .teams-empty-state {
    margin: 8px auto;
    padding: 28px 20px;
  }

  .teams-error {
    flex-direction: column;
    align-items: stretch;
  }

  .teams-back-btn {
    width: 100%;
    min-height: 44px;
  }
}
</style>
