<template>
  <AdminLayout :breadcrumbs="breadcrumbs">
    <div ref="screenRef" class="admin-details-screen">
      <header class="event-header">
        <div class="header-content">
          <div class="header-main">
            <div class="event-info">
              <h1 class="event-title">{{ currentEvent?.name }}</h1>
              <span
                v-if="currentEvent"
                class="event-status"
                :class="currentEvent.isActive ? 'active' : 'inactive'"
              >
                {{ currentEvent.isActive ? $t('admin.status_active') : $t('admin.status_inactive') }}
              </span>
            </div>

            <nav class="event-subnav" :aria-label="$t('event_details.nav_label')">
              <span class="nav-button subnav-tab is-current" aria-current="page">
                {{ $t('event_details.tab_modules') }}
              </span>
              <button
                type="button"
                class="nav-button screen-manager-btn"
                :disabled="!currentEvent"
                @click="goToScreenManager"
              >
                {{ $t('event_details.tab_slides') }}
              </button>
              <button
                type="button"
                class="nav-button data-btn"
                :disabled="!currentEvent"
                @click="goToDataView"
              >
                {{ $t('event_details.tab_data') }}
              </button>
              <button
                type="button"
                class="nav-button copy-link-btn"
                :disabled="!currentEvent"
                :title="$t('event_details.copy_projector_link')"
                :aria-label="$t('event_details.copy_projector_link')"
                @click="copyProjectorLink"
              >
                <AppIcon name="link" :size="16" aria-hidden="true" />
                <span class="copy-link-label">{{ $t('event_details.copy_projector_link') }}</span>
              </button>
              <button
                v-if="canManageContent"
                type="button"
                class="nav-button library-btn"
                @click="goToLibrary"
              >
                {{ $t('event_details.tab_library') }}
              </button>
            </nav>
          </div>
        </div>
      </header>

      <main class="scroll-content">
        <div v-if="!currentEvent && isLoadingEvent" class="card event-state-card">
          <p class="card-title">{{ $t('admin.loading_events') }}</p>
        </div>
        <div v-else-if="!currentEvent && eventLoadError" class="card event-state-card">
          <p class="card-title">{{ eventLoadError }}</p>
          <div class="state-actions">
            <button type="button" class="nav-button library-btn" @click="fetchEventDetails()">
              {{ $t('event_details.retry') }}
            </button>
            <button type="button" class="nav-button back-btn" @click="goBack">
              {{ $t('admin_shell.events') }}
            </button>
          </div>
        </div>

        <template v-else>
          <aside class="card event-sidebar">
            <div class="card-header overview-desktop-header">
              <div class="card-header-text">
                <h2 class="card-title">{{ $t('admin.details.overview') }}</h2>
                <p class="card-description">{{ $t('admin.details.overview_desc') }}</p>
              </div>
            </div>

            <div class="sidebar-content">
              <div class="overview-primary-strip">
                <div class="info-group pin-group">
                  <p class="label">{{ $t('admin.details.pin_code') }}</p>
                  <button
                    type="button"
                    class="pin-display"
                    :disabled="!currentEvent"
                    @click="copyPin"
                  >
                    <span class="pin-text">{{ currentEvent?.pin || currentEvent?.id }}</span>
                  </button>
                </div>

                <div class="control-group">
                  <p class="section-label">{{ $t('admin.details.controls') }}</p>
                  <button
                    type="button"
                    class="action-button"
                    :class="currentEvent?.isActive ? 'stop-button' : 'start-button'"
                    :disabled="isTogglingStatus"
                    @click="toggleStatus"
                  >
                    {{ currentEvent?.isActive ? $t('admin.details.stop_event') : $t('admin.details.start_event') }}
                  </button>
                  <p class="control-hint">
                    {{ currentEvent?.isActive
                      ? $t('admin.details.live_hint')
                      : $t('admin.details.stopped_hint') }}
                  </p>
                </div>

                <button
                  type="button"
                  class="share-drawer-toggle"
                  aria-controls="overview-collapsible"
                  :aria-expanded="shareDrawerOpen ? 'true' : 'false'"
                  @click="shareDrawerOpen = !shareDrawerOpen"
                >
                  <span>{{ $t('event_details.share_qr_toggle') }}</span>
                  <AppIcon :name="shareDrawerOpen ? 'chevronUp' : 'chevronDown'" :size="16" aria-hidden="true" />
                </button>
              </div>

              <div
                id="overview-collapsible"
                class="overview-collapsible"
                :class="{ 'is-open': shareDrawerOpen }"
              >
                <div v-if="currentEvent?.description" class="info-group">
                  <p class="label">{{ $t('admin.details.description') }}</p>
                  <p class="value">{{ currentEvent.description }}</p>
                </div>

                <div class="info-group">
                  <p class="label">{{ $t('admin.details.share_access') }}</p>
                  <div class="qr-wrapper">
                    <QRCodeVue :value="qrCodeValue" :size="104" level="H" />
                  </div>
                  <button type="button" class="copy-btn" @click="copyLink">
                    {{ $t('admin.details.copy_link') }}
                  </button>
                </div>
              </div>
            </div>
          </aside>

          <section class="card modules-card">
            <div class="card-header">
              <div>
                <h2 class="card-title">{{ $t('admin.details.modules') }}</h2>
                <p class="card-description">{{ $t('admin.details.modules_desc') }}</p>
              </div>
              <div v-if="canManageContent" class="modules-header-actions">
                <button type="button" class="import-library-button" @click="openImportModal">
                  <AppIcon name="book" :size="15" aria-hidden="true" />
                  <span>{{ $t('library_import.import_from_library_btn') }}</span>
                </button>
                <button type="button" class="add-button" @click="openModuleModal">
                  {{ $t('admin.details.add_module') }}
                </button>
              </div>
            </div>

            <div v-if="currentEvent?.modules && currentEvent.modules.length > 0" class="modules-list">
              <div v-for="(module, index) in currentEvent.modules" :key="module.id ?? index" class="module-item">
                <div class="module-info">
                  <h3 class="module-name">{{ module.name }}</h3>
                  <div class="module-badges">
                    <span class="module-type-badge">
                      <AppIcon :name="moduleTypeIcon(module.type)" :size="14" aria-hidden="true" />
                      <span>{{ moduleTypeLabel(module.type) }}</span>
                    </span>
                    <span
                      class="module-status-badge"
                      :class="{
                        'status-active': module.isActive,
                        'status-inactive': !module.isActive
                      }"
                    >
                      {{ module.isActive ? $t('admin.status_active') : $t('admin.status_inactive') }}
                    </span>
                  </div>
                </div>

                <div class="module-actions">
                  <button
                    v-if="canManageContent"
                    type="button"
                    class="module-btn config-btn"
                    @click="editModule(module)"
                  >
                    {{ $t('event_details.edit_module') }}
                  </button>
                  <button
                    v-if="isHostableModule(module.type)"
                    type="button"
                    class="module-btn host-btn"
                    @click="hostModule(module)"
                  >
                    {{ $t('event_details.host_module') }}
                  </button>
                  <button
                    type="button"
                    class="module-btn"
                    :class="module.isActive ? 'stop-button' : 'start-button'"
                    :disabled="Boolean(togglingModuleIds[module.id] || deletingModuleIds[module.id])"
                    @click="toggleModuleStatus(module)"
                  >
                    {{ module.isActive ? $t('admin.details.stop') : $t('admin.details.start') }}
                  </button>
                  <button
                    v-if="canManageContent && canSaveTemplateType(module.type)"
                    type="button"
                    class="module-btn save-library-btn"
                    :disabled="Boolean(savingTemplateIds[module.id] || deletingModuleIds[module.id])"
                    @click="saveModuleToLibrary(module)"
                  >
                    <AppIcon name="copy" :size="14" aria-hidden="true" />
                    <span>{{ $t('library_import.save_to_library_btn') }}</span>
                  </button>
                  <button
                    v-if="canManageContent"
                    type="button"
                    class="module-btn delete-btn"
                    :disabled="Boolean(togglingModuleIds[module.id] || deletingModuleIds[module.id])"
                    @click="deleteModule(module)"
                  >
                    {{ $t('admin.details.delete') }}
                  </button>
                </div>
              </div>
            </div>

            <div v-else class="empty-modules">
              <p class="empty-modules-text">{{ $t('admin.details.no_modules') }}</p>
            </div>
          </section>
        </template>
      </main>

      <AddModuleModal
        v-if="canManageContent"
        :visible="showModuleModal"
        :event-id="currentEvent?.id || routeEventId"
        @close="closeModuleModal"
        @created="handleModuleCreated"
      />

      <ImportFromLibraryModal
        v-if="canManageContent"
        :visible="showImportModal"
        :event-id="currentEvent?.id || routeEventId"
        @close="closeImportModal"
        @imported="handleTemplatesImported"
      />
    </div>
  </AdminLayout>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import QRCodeVue from 'qrcode.vue'
import AdminLayout from '../components/AdminLayout.vue'
import AddModuleModal from '../components/AddModuleModal.vue'
import ImportFromLibraryModal from '../components/ImportFromLibraryModal.vue'
import AppIcon from '../components/AppIcon.vue'
import { API_BASE_URL, getAuthHeaders } from '../utils'
import { IMPORTABLE_TEMPLATE_TYPES, sanitizeTemplateQuestions } from '../utils/templateHelpers'
import { session, isHostOrAbove, isAdminOrAbove } from '../session'
import { useToast } from '../composables/useToast'
import { useDialog } from '../composables/useDialog'

const MODULE_ICONS = {
  quiz: 'quiz',
  simple_quiz: 'message',
  wrong_pictures: 'image',
  form: 'form',
  teams: 'teams',
  supply_hunt: 'fire'
}

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const { success, error, info } = useToast()
const { confirm, prompt: promptDialog } = useDialog()

const screenRef = ref(null)
const currentEvent = ref(null)
const isLoadingEvent = ref(false)
const eventLoadError = ref('')
const showModuleModal = ref(false)
const showImportModal = ref(false)
const shareDrawerOpen = ref(false)
const togglingModuleIds = reactive({})
const deletingModuleIds = reactive({})
const savingTemplateIds = reactive({})

// Hosts toggle module active state without the admin-only destructive quiz
// resets; module configuration stays with admins and owners.
const canManageContent = computed(() => isHostOrAbove(session.user))

let eventFetchSeq = 0

const routeEventId = computed(() => {
  const raw = route.params?.eventId ?? route.params?.id ?? route.query?.eventId
  if (Array.isArray(raw)) return raw[0] ? String(raw[0]) : ''
  return raw ? String(raw) : ''
})

const breadcrumbs = computed(() => [
  { label: t('admin_shell.events'), to: '/admin/events' },
  { label: currentEvent.value?.name || t('event_details.event_fallback') }
])

const readStoredEventForId = (targetId) => {
  if (!targetId) return null
  try {
    const raw = sessionStorage.getItem('currentEvent')
    if (!raw) return null
    const parsed = JSON.parse(raw)
    if (parsed && parsed.id != null && String(parsed.id) === String(targetId)) {
      return parsed
    }
  } catch {
  }
  return null
}

const writeStoredEvent = (eventData) => {
  try {
    if (eventData) {
      sessionStorage.setItem('currentEvent', JSON.stringify(eventData))
    } else {
      sessionStorage.removeItem('currentEvent')
    }
  } catch {
  }
}

currentEvent.value = readStoredEventForId(routeEventId.value)

const qrCodeValue = computed(() => (
  currentEvent.value
    ? `${window.location.origin}/?pin=${currentEvent.value.pin || currentEvent.value.id}`
    : ''
))

const moduleTypeIcon = (type) => MODULE_ICONS[type] || 'sliders'

const moduleTypeLabel = (type) => {
  if (type && Object.prototype.hasOwnProperty.call(MODULE_ICONS, type)) {
    return t(`event_details.module_types.${type}`)
  }
  return type || ''
}

const isHostableModule = (type) => (
  type === 'quiz' || type === 'wrong_pictures' || type === 'simple_quiz' || type === 'teams' || type === 'supply_hunt'
)

const isTemplateCapableModule = (type) => IMPORTABLE_TEMPLATE_TYPES.has(type)
const canSaveTemplateType = (type) => (
  isTemplateCapableModule(type) && (type !== 'simple_quiz' || isAdminOrAbove(session.user))
)

const fetchEventDetails = async (targetId = routeEventId.value) => {
  const seq = ++eventFetchSeq
  const eventId = targetId ? String(targetId) : ''
  if (!eventId) {
    currentEvent.value = null
    eventLoadError.value = t('event_details.not_found')
    isLoadingEvent.value = false
    return
  }

  isLoadingEvent.value = true
  eventLoadError.value = ''

  try {
    const response = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(eventId)}`)
    if (seq !== eventFetchSeq) return
    if (response.ok) {
      const data = await response.json()
      if (seq !== eventFetchSeq) return
      currentEvent.value = data
      writeStoredEvent(data)
      eventLoadError.value = ''
    } else if (response.status === 404) {
      currentEvent.value = null
      writeStoredEvent(null)
      eventLoadError.value = t('event_details.not_found')
    } else {
      eventLoadError.value = t('event_details.load_failed')
      error(eventLoadError.value)
    }
  } catch (err) {
    if (seq !== eventFetchSeq) return
    console.error('Error fetching event details:', err)
    eventLoadError.value = t('event_details.load_failed')
    error(eventLoadError.value)
  } finally {
    if (seq === eventFetchSeq) {
      isLoadingEvent.value = false
    }
  }
}

watch(routeEventId, (newId, oldId) => {
  if (newId === oldId) return
  showModuleModal.value = false
  shareDrawerOpen.value = false
  eventLoadError.value = ''
  currentEvent.value = readStoredEventForId(newId)
  fetchEventDetails(newId)
})

onMounted(() => {
  fetchEventDetails(routeEventId.value)
})

const openModuleModal = () => {
  showModuleModal.value = true
}

const closeModuleModal = () => {
  showModuleModal.value = false
}

const handleModuleCreated = () => {
  fetchEventDetails()
}

const isTogglingStatus = ref(false)
const toggleStatus = async () => {
  if (!currentEvent.value?.id || isTogglingStatus.value) return
  const targetEventId = String(currentEvent.value.id)
  const seq = eventFetchSeq
  const nextActive = !currentEvent.value.isActive
  isTogglingStatus.value = true
  try {
    const response = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(targetEventId)}/status`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
      body: JSON.stringify({ isActive: nextActive })
    })

    if (seq !== eventFetchSeq || String(currentEvent.value?.id || '') !== targetEventId) return
    if (response.ok) {
      currentEvent.value.isActive = nextActive
      writeStoredEvent(currentEvent.value)
      success(t(nextActive ? 'event_details.toast_event_started' : 'event_details.toast_event_stopped'))
    } else {
      error(t('event_details.toast_status_failed'))
    }
  } catch (err) {
    console.error('Error updating status:', err)
    error(t('event_details.toast_status_failed'))
  } finally {
    isTogglingStatus.value = false
  }
}

const copyText = async (text, successMsg) => {
  if (!text) return
  try {
    if (!navigator.clipboard?.writeText) {
      throw new Error('Clipboard unavailable')
    }
    await navigator.clipboard.writeText(text)
    success(successMsg)
  } catch {
    error(t('event_details.toast_copy_failed'))
  }
}

const copyPin = () => {
  if (!currentEvent.value) return
  const pin = String(currentEvent.value.pin || currentEvent.value.id || '')
  void copyText(pin, t('admin.details.toast.pin_copied'))
}

const copyLink = () => {
  if (!currentEvent.value) return
  const link = `${window.location.origin}/?pin=${currentEvent.value.pin || currentEvent.value.id}`
  void copyText(link, t('admin.details.toast.event_link_copied'))
}

const editModule = (module) => {
  if (!currentEvent.value?.id || !module?.id) return
  router.push(`/admin/events/${encodeURIComponent(currentEvent.value.id)}/modules/${encodeURIComponent(module.id)}/edit`)
}

const hostModule = (module) => {
  if (!currentEvent.value?.id || !module?.id) return
  const eventId = encodeURIComponent(currentEvent.value.id)
  const moduleId = encodeURIComponent(module.id)
  if (module.type === 'teams') {
    router.push(`/admin/events/${eventId}/teams?moduleId=${moduleId}`)
    return
  }
  router.push(`/admin/events/${eventId}/modules/${moduleId}/host`)
}

const toggleModuleStatus = async (module) => {
  if (!currentEvent.value?.id || !module?.id) return
  if (togglingModuleIds[module.id] || deletingModuleIds[module.id]) return
  togglingModuleIds[module.id] = true
  const targetEventId = String(currentEvent.value.id)
  const seq = eventFetchSeq
  const eId = encodeURIComponent(targetEventId)
  const mId = encodeURIComponent(module.id)

  try {
    // Deactivating a live quiz module normally resets its results first. That
    // reset is admin-only, so hosts just flip the active flag.
    if (canManageContent.value && module.isActive && (module.type === 'quiz' || module.type === 'wrong_pictures' || module.type === 'simple_quiz' || module.type === 'supply_hunt')) {
      try {
        const resetPath = module.type === 'simple_quiz'
          ? `${API_BASE_URL}/events/${eId}/modules/${mId}/simple-quiz/reset`
          : `${API_BASE_URL}/events/${eId}/modules/${mId}/quiz/reset`
        const resetRes = await fetch(resetPath, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', ...getAuthHeaders() }
        })
        if (!resetRes.ok) {
          const msg = (await resetRes.text().catch(() => '')).trim()
          error(msg || t('event_details.toast_module_status_failed'))
          return
        }
      } catch (err) {
        console.error('Error resetting quiz session:', err)
        error(t('event_details.toast_module_status_failed'))
        return
      }
    }

    try {
      const nextActive = !module.isActive
      const response = await fetch(`${API_BASE_URL}/events/${eId}/modules/${mId}/status`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
        body: JSON.stringify({ isActive: nextActive })
      })

      if (response.ok) {
        let launchWarning = ''
        if (nextActive && module.type === 'simple_quiz' && isAdminOrAbove(session.user)) {
          try {
            const launchRes = await fetch(`${API_BASE_URL}/events/${eId}/modules/${mId}/simple-quiz/launch`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json', ...getAuthHeaders() }
            })
            if (!launchRes.ok && launchRes.status !== 409) {
              const msg = (await launchRes.text().catch(() => '')).trim()
              launchWarning = msg || t('event_details.toast_module_status_failed')
            }
          } catch (err) {
            console.warn('Auto-launch simple quiz skipped:', err)
            launchWarning = t('event_details.toast_module_status_failed')
          }
        }
        if (seq === eventFetchSeq && String(currentEvent.value?.id || '') === targetEventId) {
          await fetchEventDetails()
        }
        if (launchWarning) {
          error(launchWarning)
        } else {
          success(t(nextActive ? 'event_details.toast_module_started' : 'event_details.toast_module_stopped'))
        }
      } else {
        error(t('event_details.toast_module_status_failed'))
      }
    } catch (err) {
      console.error('Error updating module status:', err)
      error(t('event_details.toast_module_status_failed'))
    }
  } finally {
    togglingModuleIds[module.id] = false
  }
}

const deleteModule = async (module) => {
  if (!currentEvent.value?.id || !module?.id) return
  if (deletingModuleIds[module.id] || togglingModuleIds[module.id]) return
  const confirmed = await confirm({
    title: t('event_details.delete_module_title'),
    message: t('event_details.delete_module_confirm', { name: module.name }),
    confirmLabel: t('admin.details.delete'),
    cancelLabel: t('common.cancel'),
    destructive: true
  })
  if (!confirmed) return

  deletingModuleIds[module.id] = true
  try {
    const response = await fetch(`${API_BASE_URL}/events/${encodeURIComponent(currentEvent.value.id)}/modules/${encodeURIComponent(module.id)}`, {
      method: 'DELETE',
      headers: { ...getAuthHeaders() }
    })

    if (response.ok) {
      success(t('event_details.toast_module_deleted'))
      await fetchEventDetails()
    } else {
      error((await response.text()).trim() || t('event_details.toast_module_delete_failed'))
    }
  } catch (err) {
    console.error('Error deleting module:', err)
    error(t('event_details.toast_module_delete_failed'))
  } finally {
    deletingModuleIds[module.id] = false
  }
}

const openImportModal = () => {
  showImportModal.value = true
}

const closeImportModal = () => {
  showImportModal.value = false
}

const handleTemplatesImported = async () => {
  await fetchEventDetails()
}

const saveModuleToLibrary = async (module) => {
  const eventId = currentEvent.value?.id || routeEventId.value
  if (!eventId || !module?.id || !isTemplateCapableModule(module.type)) return
  if (savingTemplateIds[module.id]) return

  const rawName = await promptDialog({
    title: t('quiz_config.save_template'),
    label: t('module_editor.template_name_label'),
    placeholder: t('library.actions.template_name_placeholder'),
    defaultValue: (module.name || '').trim(),
    confirmLabel: t('library.actions.save_btn'),
    cancelLabel: t('common.cancel')
  })
  if (rawName === null) return

  const templateName = rawName.trim()
  if (!templateName) {
    info(t('module_editor.template_name_required'))
    return
  }

  savingTemplateIds[module.id] = true
  try {
    let sourceData = module.data && typeof module.data === 'object' ? module.data : null
    const hasPayload = module.type === 'form'
      ? Array.isArray(sourceData?.timeline)
      : Array.isArray(sourceData?.questions)

    if (!hasPayload) {
      const modRes = await fetch(
        `${API_BASE_URL}/events/${encodeURIComponent(eventId)}/modules/${encodeURIComponent(module.id)}`
      )
      if (!modRes.ok) {
        error(t('quiz_config.save_failed'))
        return
      }
      const fullModule = await modRes.json()
      sourceData = fullModule?.data && typeof fullModule.data === 'object' ? fullModule.data : {}
    }

    const dataPayload = module.type === 'form'
      ? { timeline: Array.isArray(sourceData?.timeline) ? JSON.parse(JSON.stringify(sourceData.timeline)) : [] }
      : module.type === 'simple_quiz'
        ? {
            questions: sanitizeTemplateQuestions(module.type, sourceData?.questions || []),
            allowReveal: Boolean(sourceData?.allowAnswerReveal ?? sourceData?.allowReveal),
            audioOutput: sourceData?.audioOutput || 'projector',
            autoPlayAudio: Boolean(sourceData?.autoPlayAudio),
            autoAdvance: Boolean(sourceData?.autoAdvance),
            aiJudgeEnabled: Boolean(sourceData?.aiJudgeEnabled),
            aiJudgeMode: sourceData?.aiJudgeMode === 'gemini' ? 'gemini' : 'decision'
          }
        : { questions: sanitizeTemplateQuestions(module.type, sourceData?.questions || []) }

    const res = await fetch(`${API_BASE_URL}/templates`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
      body: JSON.stringify({
        name: templateName,
        description: t('library_import.saved_from_event_desc', { event: currentEvent.value?.name || eventId }),
        moduleType: module.type,
        data: dataPayload
      })
    })
    if (res.ok) {
      success(t('quiz_config.saved_template'))
    } else {
      error(t('quiz_config.save_failed'))
    }
  } catch {
    error(t('quiz_config.save_failed'))
  } finally {
    savingTemplateIds[module.id] = false
  }
}

const goBack = () => {
  router.push('/admin/events')
}

const goToLibrary = () => {
  const id = currentEvent.value?.id || routeEventId.value
  if (id) {
    router.push(`/admin/library/quizzes?returnTo=${encodeURIComponent(`/admin/events/${id}`)}`)
    return
  }
  router.push('/admin/library/quizzes')
}

const goToDataView = () => {
  if (!currentEvent.value?.id) return
  router.push(`/admin/events/${encodeURIComponent(currentEvent.value.id)}/data`)
}

const goToScreenManager = () => {
  if (!currentEvent.value?.id) return
  router.push(`/admin/events/${encodeURIComponent(currentEvent.value.id)}/projector`)
}

const copyProjectorLink = () => {
  if (!currentEvent.value?.id) return
  const fullUrl = `${window.location.origin}/projector/${currentEvent.value.id}`
  void copyText(fullUrl, t('quiz.host.toast.link_copied'))
}
</script>

<style scoped>
.admin-details-screen {
  min-height: 100%;
  background-color: var(--admin-bg, #121212);
  scroll-padding-bottom: calc(84px + env(safe-area-inset-bottom, 0px));
}

.admin-details-screen,
.admin-details-screen * {
  box-sizing: border-box;
}

.event-header {
  padding: 18px clamp(16px, 3vw, 40px);
  background-color: var(--admin-surface, #1E1E1E);
  border-bottom: 1px solid var(--admin-border, #333);
}

.header-content {
  max-width: 1560px;
  margin: 0 auto;
}

.header-main {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px 20px;
}

.event-info {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  flex: 1 1 260px;
  min-inline-size: 0;
}

.event-title {
  font-size: clamp(1.35rem, 1rem + 1.8vw, 1.85rem);
  font-weight: 700;
  color: var(--admin-text, #ffffff);
  margin: 0;
  line-height: 1.2;
  text-wrap: balance;
  overflow-wrap: break-word;
  min-inline-size: 0;
}

.event-status {
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.4px;
  flex-shrink: 0;
}

.event-status.active {
  background-color: var(--admin-success-soft);
  color: var(--admin-success);
  border: 1px solid color-mix(in srgb, var(--admin-success) 32%, transparent);
}

.event-status.inactive {
  background-color: var(--admin-danger-soft);
  color: var(--admin-danger);
  border: 1px solid color-mix(in srgb, var(--admin-danger) 32%, transparent);
}

.event-subnav {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.nav-button {
  padding: 8px 14px;
  min-block-size: 40px;
  border: 1px solid var(--admin-border-strong, #444);
  background: var(--admin-surface, #1E1E1E);
  color: var(--admin-text, #ffffff);
  border-radius: 8px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  text-decoration: none;
  white-space: nowrap;
}

.nav-button:hover:not(:disabled):not(.is-current) {
  background: var(--admin-surface-hover, #2b2f36);
}

.nav-button:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.subnav-tab.is-current {
  background: var(--admin-primary-soft, #162e4d);
  border-color: var(--admin-primary, #75b7ff);
  color: var(--admin-primary, #75b7ff);
  cursor: default;
}

.copy-link-label {
  display: inline;
}

.scroll-content {
  padding: 24px clamp(16px, 3vw, 24px) 64px;
  display: grid;
  grid-template-columns: minmax(290px, 1fr) minmax(380px, 2.5fr);
  gap: 24px;
  max-width: 1600px;
  margin: 0 auto;
  align-items: start;
}

.event-state-card {
  grid-column: 1 / -1;
  display: flex;
  flex-direction: column;
  gap: 14px;
  align-items: flex-start;
}

.state-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.card {
  background-color: var(--admin-surface);
  border-radius: var(--admin-radius-md);
  padding: 24px;
  border: 1px solid var(--admin-border);
  box-shadow: var(--admin-shadow);
  min-inline-size: 0;
}

.event-sidebar {
  display: flex;
  flex-direction: column;
  gap: 18px;
  min-inline-size: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 12px;
}

.card-header-text {
  min-inline-size: 0;
  flex: 1;
}

.status-badge {
  padding: 4px 12px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.4px;
  border: 1px solid transparent;
  flex-shrink: 0;
}

.status-badge.active {
  background-color: var(--admin-success-soft);
  color: var(--admin-success);
  border-color: color-mix(in srgb, var(--admin-success) 32%, transparent);
}

.status-badge.inactive {
  background-color: var(--admin-danger-soft);
  color: var(--admin-danger);
  border-color: color-mix(in srgb, var(--admin-danger) 32%, transparent);
}

.card-title {
  font-size: 18px;
  font-weight: 700;
  color: var(--admin-text, #ffffff);
  margin: 0 0 4px;
}

.card-description {
  font-size: 13px;
  color: var(--admin-text-muted, #888);
  margin: 0;
}

.sidebar-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-inline-size: 0;
}

.overview-primary-strip {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.overview-collapsible {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.share-drawer-toggle {
  display: none;
}

.info-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-inline-size: 0;
}

.label {
  font-size: 11px;
  color: var(--admin-text-muted, #888);
  text-transform: uppercase;
  font-weight: 600;
  letter-spacing: 0.5px;
  margin: 0;
}

.value {
  font-size: 15px;
  color: var(--admin-text, #FFF);
  overflow-wrap: break-word;
  margin: 0;
  min-inline-size: 0;
}

.pin-display {
  width: 100%;
  background-color: var(--admin-surface-subtle, #000);
  padding: 10px 12px;
  border-radius: 8px;
  text-align: center;
  border: 1px solid var(--admin-border, #333);
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.pin-display:hover:not(:disabled) {
  background-color: var(--admin-surface-hover, #2b2f36);
  border-color: var(--admin-border-strong, #555);
}

.pin-display:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.pin-text {
  font-size: clamp(1.25rem, 0.9rem + 2vw, 1.75rem);
  color: var(--admin-text, #FFF);
  font-weight: bold;
  letter-spacing: clamp(2px, 0.6vw, 4px);
  font-family: monospace;
  overflow-wrap: anywhere;
}

.qr-wrapper {
  background: white;
  padding: 10px;
  border: 1px solid var(--admin-border, #dde1e7);
  border-radius: 12px;
  align-self: center;
  max-width: 100%;
  display: inline-flex;
  justify-content: center;
}

.copy-btn {
  margin-top: 4px;
  background-color: var(--admin-surface-subtle, #333);
  padding: 10px 16px;
  border-radius: 8px;
  width: 100%;
  min-block-size: 42px;
  color: var(--admin-text, #FFF);
  font-weight: 600;
  font-size: 13px;
  border: 1px solid var(--admin-border-strong, #444);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.copy-btn:hover {
  background-color: var(--admin-surface-hover, #3d424b);
}

.copy-btn:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.control-group {
  padding-top: 14px;
  border-top: 1px solid var(--admin-border, #2C2C2C);
}

.section-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--admin-text-muted, #888);
  margin: 0 0 8px;
  text-transform: uppercase;
  letter-spacing: 0.8px;
}

.action-button {
  padding: 10px 16px;
  border-radius: 8px;
  width: 100%;
  min-block-size: 42px;
  font-weight: 700;
  font-size: 14px;
  color: #FFF;
  border: none;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: opacity 0.15s ease, filter 0.15s ease;
}

.action-button:hover:not(:disabled) {
  filter: brightness(0.94);
}

.action-button:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.start-button {
  background-color: var(--admin-success-solid, #15803d);
}

.stop-button {
  background-color: var(--admin-danger-solid, #b91c1c);
}

.control-hint {
  font-size: 12px;
  color: var(--admin-text-muted, #888);
  margin: 8px 0 0;
  text-align: center;
}

.modules-card {
  min-height: 360px;
  min-inline-size: 0;
}

.modules-card .card-header {
  align-items: center;
}

.modules-header-actions {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.import-library-button {
  background-color: var(--admin-surface-subtle, #252528);
  padding: 9px 14px;
  border-radius: 8px;
  border: 1px solid var(--admin-border-strong, #4b4b50);
  color: var(--admin-text, #FFF);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  min-block-size: 40px;
  white-space: nowrap;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.import-library-button:hover {
  background-color: var(--admin-surface-hover, #34343a);
  border-color: var(--admin-primary, #75b7ff);
}

.import-library-button:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.save-library-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  background-color: var(--admin-surface-subtle, #252528);
  color: var(--admin-text, #FFF);
  border: 1px solid var(--admin-border-strong, #4b4b50);
}

.save-library-btn:hover:not(:disabled) {
  background-color: var(--admin-surface-hover, #34343a);
}

.add-button {
  background-color: var(--admin-primary-solid, #2563eb);
  padding: 9px 16px;
  border-radius: 8px;
  border: none;
  color: #FFF;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  min-block-size: 40px;
  white-space: nowrap;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background-color 0.15s ease;
}

.add-button:hover {
  background-color: var(--admin-primary-hover, #1d4ed8);
}

.add-button:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.modules-list {
  margin-top: 16px;
}

.module-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 16px;
  background-color: var(--admin-surface-subtle, #2C2C2E);
  border: 1px solid var(--admin-border, #3c3c40);
  border-radius: 12px;
  margin-bottom: 12px;
  min-inline-size: 0;
}

.module-info {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  min-inline-size: 0;
}

.module-name {
  font-size: 16px;
  font-weight: 600;
  color: var(--admin-text, #FFF);
  margin: 0;
  overflow-wrap: break-word;
  min-inline-size: 0;
}

.module-badges {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.module-type-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 9px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 600;
  background: var(--admin-surface, #1E1E1E);
  border: 1px solid var(--admin-border, #3c3c40);
  color: var(--admin-text-muted, #c5c5ca);
}

.module-status-badge {
  display: inline-block;
  padding: 3px 8px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 700;
}

.module-status-badge.status-active {
  background-color: var(--admin-success-soft, #dcfce7);
  color: var(--admin-success, #15803d);
}

.module-status-badge.status-inactive {
  background-color: var(--admin-surface, #ffffff);
  border: 1px solid var(--admin-border, #dde1e7);
  color: var(--admin-text-muted, #465472);
}

.module-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.module-btn {
  padding: 8px 13px;
  border-radius: 8px;
  border: 1px solid transparent;
  font-size: 13px;
  font-weight: 600;
  min-block-size: 38px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background-color 0.15s ease, border-color 0.15s ease, filter 0.15s ease;
}

.module-btn:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.module-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.module-btn.config-btn {
  background-color: var(--admin-surface, #333);
  border-color: var(--admin-border-strong, #444);
  color: var(--admin-text, #FFF);
}

.module-btn.config-btn:hover:not(:disabled) {
  background-color: var(--admin-surface-hover, #3d424b);
}

.module-btn.host-btn {
  background-color: var(--admin-primary-soft, #eef4ff);
  border-color: var(--admin-primary-border, rgba(37, 99, 235, 0.36));
  color: var(--admin-primary, #2563eb);
}

.module-btn.host-btn:hover:not(:disabled) {
  filter: brightness(0.96);
}

.module-btn.start-button {
  background-color: var(--admin-success-solid, #15803d);
  color: #FFF;
}

.module-btn.start-button:hover:not(:disabled) {
  filter: brightness(0.94);
}

.module-btn.stop-button {
  background-color: var(--admin-danger-solid, #b91c1c);
  color: #FFF;
}

.module-btn.stop-button:hover:not(:disabled) {
  filter: brightness(0.94);
}

.module-btn.delete-btn {
  background-color: var(--admin-danger-soft, #fee2e2);
  color: var(--admin-danger, #b91c1c);
  border: 1px solid color-mix(in srgb, var(--admin-danger, #b91c1c) 35%, transparent);
}

.module-btn.delete-btn:hover:not(:disabled) {
  border-color: var(--admin-danger, #b91c1c);
}

.empty-modules {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 16px;
  text-align: center;
}

.empty-modules-text {
  color: var(--admin-text-muted, #666);
  font-size: 14px;
  margin: 0;
}

@media (max-width: 960px) {
  .scroll-content {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .event-header {
    padding: 14px 16px;
  }

  .event-subnav {
    width: 100%;
  }

  .event-subnav > * {
    flex: 1 1 auto;
    min-block-size: 44px;
  }

  .scroll-content {
    padding: 16px 12px 64px;
    gap: 16px;
  }

  .event-sidebar {
    padding: 14px 16px;
    gap: 12px;
  }

  .overview-desktop-header {
    display: none;
  }

  .overview-primary-strip {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: 10px;
  }

  .pin-group {
    gap: 2px;
  }

  .pin-group .label {
    font-size: 10px;
  }

  .pin-display {
    padding: 6px 10px;
  }

  .pin-text {
    font-size: 16px;
    letter-spacing: 2px;
  }

  .control-group {
    padding-top: 0;
    border-top: none;
  }

  .section-label,
  .control-hint {
    display: none;
  }

  .action-button {
    min-block-size: 44px;
    padding: 8px 12px;
    font-size: 13px;
  }

  .share-drawer-toggle {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    min-block-size: 44px;
    padding: 8px 12px;
    border: 1px solid var(--admin-border-strong, #444);
    border-radius: 8px;
    background: var(--admin-surface-subtle, #252528);
    color: var(--admin-text, #ffffff);
    font: inherit;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    white-space: nowrap;
  }

  .overview-collapsible {
    display: none;
    padding-top: 14px;
    border-top: 1px solid var(--admin-border, #333);
  }

  .overview-collapsible.is-open {
    display: flex;
  }

  .modules-card {
    padding: 18px 16px;
    min-height: 0;
  }

  .add-button {
    min-block-size: 44px;
  }

  .module-item {
    flex-direction: column;
    align-items: stretch;
  }

  .module-actions {
    width: 100%;
  }

  .module-btn {
    flex: 1 1 auto;
    min-block-size: 44px;
  }
}

@media (max-width: 520px) {
  .overview-primary-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .pin-group {
    grid-column: 1 / -1;
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
  }

  .pin-display {
    width: auto;
  }

  .module-btn {
    flex: 1 1 calc(50% - 4px);
  }
}

@media (pointer: coarse) {
  .nav-button,
  .add-button,
  .module-btn,
  .copy-btn,
  .action-button,
  .share-drawer-toggle {
    min-block-size: 44px;
  }
}
</style>
