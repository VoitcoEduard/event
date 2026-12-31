<template>
  <AdminLayout>
    <template #actions>
      <RouterLink to="/" class="portal-link">
        <AppIcon name="external" :size="15" aria-hidden="true" />
        <span>{{ $t('admin.public_portal_link') }}</span>
      </RouterLink>
      <button
        type="button"
        class="secondary-action-btn"
        @click="triggerImport"
      >
        <AppIcon name="upload" :size="15" aria-hidden="true" />
        <span>{{ $t('library.import') }}</span>
      </button>
      <button
        type="button"
        class="primary-action-btn"
        :aria-expanded="createPickerOpen ? 'true' : 'false'"
        @click="createPickerOpen = !createPickerOpen"
      >
        <AppIcon :name="createPickerOpen ? 'close' : 'plus'" :size="16" aria-hidden="true" />
        <span>{{ $t('games_hub.create_game_btn') }}</span>
      </button>
    </template>

    <div class="games-hub">
      <input
        ref="importInputRef"
        type="file"
        style="display: none"
        accept=".json"
        @change="handleImportFile"
      />

      <section v-if="activeGames.length > 0" class="active-games-strip" aria-live="polite">
        <div
          v-for="game in activeGames"
          :key="game.eventId"
          class="active-game-banner"
        >
          <div class="active-game-info">
            <span class="live-indicator" aria-hidden="true"></span>
            <div class="active-game-text">
              <span class="active-game-label">{{ $t('games_hub.active_game_label') }}</span>
              <strong class="active-game-name">{{ game.name }}</strong>
              <span class="active-game-pin">PIN {{ game.pin }}</span>
            </div>
          </div>
          <div class="active-game-actions">
            <RouterLink :to="game.hostUrl" class="banner-btn banner-btn--primary">
              <AppIcon name="play" :size="15" aria-hidden="true" />
              <span>{{ $t('games_hub.return_to_lobby') }}</span>
            </RouterLink>
            <button
              type="button"
              class="banner-btn banner-btn--danger"
              :disabled="endingGameId === game.eventId"
              @click="handleEndActiveGame(game)"
            >
              <AppIcon name="stop" :size="15" aria-hidden="true" />
              <span>{{ $t('games_hub.end_game_btn') }}</span>
            </button>
          </div>
        </div>
      </section>

      <section v-if="createPickerOpen" class="create-picker-card" :aria-label="$t('games_hub.choose_format_title')">
        <div class="create-picker-head">
          <div>
            <h2 class="create-picker-title">{{ $t('games_hub.choose_format_title') }}</h2>
            <p class="create-picker-desc">{{ $t('games_hub.choose_format_desc') }}</p>
          </div>
          <button
            type="button"
            class="icon-close-btn"
            :aria-label="$t('common.close')"
            @click="createPickerOpen = false"
          >
            <AppIcon name="close" :size="18" aria-hidden="true" />
          </button>
        </div>
        <div class="create-format-grid">
          <button type="button" class="format-option" @click="createNewGame('quizzes')">
            <span class="format-icon format-icon--quiz">
              <AppIcon name="quiz" :size="22" aria-hidden="true" />
            </span>
            <span class="format-body">
              <span class="format-title">{{ $t('games_hub.format_quiz_title') }}</span>
              <span class="format-desc">{{ $t('games_hub.format_quiz_desc') }}</span>
            </span>
            <AppIcon name="arrowRight" :size="16" class="format-arrow" aria-hidden="true" />
          </button>
          <button type="button" class="format-option" @click="createNewGame('wrong-pictures')">
            <span class="format-icon format-icon--wp">
              <AppIcon name="image" :size="22" aria-hidden="true" />
            </span>
            <span class="format-body">
              <span class="format-title">{{ $t('games_hub.format_wp_title') }}</span>
              <span class="format-desc">{{ $t('games_hub.format_wp_desc') }}</span>
            </span>
            <AppIcon name="arrowRight" :size="16" class="format-arrow" aria-hidden="true" />
          </button>
        </div>
      </section>

      <header class="hub-header">
        <div class="hub-header-copy">
          <p class="hub-eyebrow">{{ $t('games_hub.eyebrow') }}</p>
          <h1 class="hub-title">{{ $t('games_hub.title') }}</h1>
          <p class="hub-subtitle">{{ $t('games_hub.subtitle') }}</p>
        </div>
      </header>

      <div class="hub-toolbar">
        <div class="scope-segmented" role="tablist" :aria-label="$t('games_hub.scope_label')">
          <button
            type="button"
            role="tab"
            class="scope-tab"
            :class="{ active: scope === 'catalog' }"
            :aria-selected="scope === 'catalog' ? 'true' : 'false'"
            @click="setScope('catalog')"
          >
            <span>{{ $t('games_hub.tab_catalog') }}</span>
            <span class="tab-count">{{ catalogGames.length }}</span>
          </button>
          <button
            type="button"
            role="tab"
            class="scope-tab"
            :class="{ active: scope === 'mine' }"
            :aria-selected="scope === 'mine' ? 'true' : 'false'"
            @click="setScope('mine')"
          >
            <span>{{ $t('games_hub.tab_mine') }}</span>
            <span class="tab-count">{{ myGames.length }}</span>
          </button>
        </div>

        <div class="toolbar-controls">
          <div class="type-filters" role="group" :aria-label="$t('games_hub.type_filter_label')">
            <button
              type="button"
              class="filter-pill"
              :class="{ active: typeFilter === 'all' }"
              :aria-pressed="typeFilter === 'all' ? 'true' : 'false'"
              @click="typeFilter = 'all'"
            >
              <span>{{ $t('games_hub.filter_all') }}</span>
              <span class="filter-count">{{ scopeGames.length }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: typeFilter === 'quiz' }"
              :aria-pressed="typeFilter === 'quiz' ? 'true' : 'false'"
              @click="typeFilter = 'quiz'"
            >
              <span>{{ $t('games_hub.filter_quiz') }}</span>
              <span class="filter-count">{{ quizGameCount }}</span>
            </button>
            <button
              type="button"
              class="filter-pill"
              :class="{ active: typeFilter === 'wrong_pictures' }"
              :aria-pressed="typeFilter === 'wrong_pictures' ? 'true' : 'false'"
              @click="typeFilter = 'wrong_pictures'"
            >
              <span>{{ $t('games_hub.filter_wrong_pictures') }}</span>
              <span class="filter-count">{{ wrongPicturesGameCount }}</span>
            </button>
          </div>

          <div class="search-box">
            <AppIcon name="search" :size="16" class="search-icon" aria-hidden="true" />
            <input
              v-model="searchQuery"
              type="search"
              class="search-input"
              :placeholder="$t('games_hub.search_placeholder')"
              :aria-label="$t('games_hub.search_placeholder')"
            />
            <button
              v-if="searchQuery"
              type="button"
              class="search-clear"
              :aria-label="$t('common.clear')"
              @click="searchQuery = ''"
            >
              <AppIcon name="close" :size="14" aria-hidden="true" />
            </button>
          </div>
        </div>
      </div>

      <main class="hub-main">
        <div v-if="loading" class="state-box">
          <p>{{ $t('common.loading') }}</p>
        </div>

        <div v-else-if="loadError" class="state-box state-box--error" role="alert">
          <p>{{ loadError }}</p>
          <button type="button" class="secondary-action-btn" @click="loadAll">
            {{ $t('host.retry') }}
          </button>
        </div>

        <div v-else-if="visibleGames.length === 0" class="state-box empty-box">
          <AppIcon :name="searchQuery.trim() ? 'search' : 'quiz'" :size="44" class="empty-icon" aria-hidden="true" />
          <p class="empty-title">
            {{ searchQuery.trim()
              ? $t('games_hub.empty_search')
              : scope === 'mine'
                ? $t('games_hub.empty_mine_title')
                : $t('games_hub.empty_catalog_title') }}
          </p>
          <p class="empty-desc">
            {{ searchQuery.trim()
              ? $t('games_hub.empty_search_hint')
              : scope === 'mine'
                ? $t('games_hub.empty_mine_desc')
                : $t('games_hub.empty_catalog_desc') }}
          </p>
          <div class="empty-actions">
            <button type="button" class="primary-action-btn" @click="createPickerOpen = true">
              <AppIcon name="plus" :size="16" aria-hidden="true" />
              <span>{{ $t('games_hub.create_game_btn') }}</span>
            </button>
            <button
              v-if="scope === 'mine' && catalogGames.length > 0"
              type="button"
              class="secondary-action-btn"
              @click="setScope('catalog')"
            >
              {{ $t('games_hub.browse_catalog_btn') }}
            </button>
          </div>
        </div>

        <div v-else class="games-grid">
          <article
            v-for="tpl in visibleGames"
            :key="tpl.id"
            class="game-card"
            :data-template-id="tpl.id"
          >
            <div class="game-card-top">
              <span class="type-badge" :class="`type-badge--${tpl.moduleType}`">
                <AppIcon :name="tpl.moduleType === 'wrong_pictures' ? 'image' : 'quiz'" :size="13" aria-hidden="true" />
                <span>{{ formatTypeLabel(tpl.moduleType) }}</span>
              </span>
              <div class="card-badges">
                <span v-if="tpl.visibility === 'private'" class="meta-badge meta-badge--private">
                  {{ $t('games_hub.badge_private') }}
                </span>
                <span v-if="isAdmin && tpl.soloConfig?.enabled" class="meta-badge meta-badge--solo">
                  {{ $t('library.solo_badge') }}
                </span>
                <span class="item-count">{{ formatItemCount(tpl) }}</span>
              </div>
            </div>

            <h2 class="game-card-title">{{ tpl.name }}</h2>
            <p v-if="tpl.description" class="game-card-desc">{{ tpl.description }}</p>

            <div class="game-card-primary">
              <button
                type="button"
                class="launch-btn"
                :disabled="launchingId === tpl.id || questionCount(tpl) === 0"
                @click="handleLaunch(tpl)"
              >
                <AppIcon name="play" :size="16" aria-hidden="true" />
                <span>{{ launchingId === tpl.id ? $t('games_hub.launching') : $t('games_hub.host_game_btn') }}</span>
              </button>
            </div>

            <div class="game-card-secondary">
              <button
                type="button"
                class="card-util-btn card-preview-btn"
                :aria-label="`${$t('games_hub.preview_btn')} ${tpl.name}`"
                @click="previewTemplate = tpl"
              >
                <AppIcon name="eye" :size="15" aria-hidden="true" />
                <span>{{ $t('games_hub.preview_btn') }}</span>
              </button>

              <button
                v-if="scope === 'catalog'"
                type="button"
                class="card-util-btn card-copy-btn"
                :disabled="duplicatingId === tpl.id"
                :aria-label="`${$t('games_hub.copy_to_mine_btn')} ${tpl.name}`"
                @click="handleDuplicate(tpl)"
              >
                <AppIcon name="copy" :size="15" aria-hidden="true" />
                <span>{{ $t('games_hub.copy_to_mine_btn') }}</span>
              </button>

              <button
                v-if="isAdmin"
                type="button"
                class="card-util-btn card-add-event-btn"
                :aria-label="`${$t('library_import.add_to_event_btn')} ${tpl.name}`"
                @click="addToEventTemplate = tpl"
              >
                <AppIcon name="plus" :size="15" aria-hidden="true" />
                <span>{{ $t('library_import.add_to_event_btn') }}</span>
              </button>

              <button
                v-if="canEditTemplate(tpl)"
                type="button"
                class="card-util-btn"
                :aria-label="`${$t('admin.edit_btn')} ${tpl.name}`"
                @click="editGame(tpl)"
              >
                <AppIcon name="edit" :size="15" aria-hidden="true" />
                <span>{{ $t('admin.edit_btn') }}</span>
              </button>

              <div v-if="canEditTemplate(tpl)" class="card-overflow">
                <button
                  type="button"
                  class="card-util-btn card-overflow-btn"
                  :aria-label="`${$t('games_hub.more_actions')} ${tpl.name}`"
                  :aria-expanded="openOverflowId === tpl.id ? 'true' : 'false'"
                  :aria-haspopup="true"
                  @click="openOverflowId = openOverflowId === tpl.id ? '' : tpl.id"
                >
                  <AppIcon name="moreVertical" :size="16" aria-hidden="true" />
                </button>
                <template v-if="openOverflowId === tpl.id">
                  <button
                    type="button"
                    class="card-menu-scrim"
                    :aria-label="$t('common.close')"
                    tabindex="-1"
                    @click="openOverflowId = ''"
                  ></button>
                  <div class="card-menu" role="menu">
                    <button
                      type="button"
                      class="card-menu-item"
                      role="menuitem"
                      @click="openOverflowId = ''; exportGame(tpl)"
                    >
                      <AppIcon name="download" :size="15" aria-hidden="true" />
                      <span>{{ $t('library.actions.export_btn') }}</span>
                    </button>
                    <button
                      type="button"
                      class="card-menu-item card-menu-item--danger"
                      role="menuitem"
                      @click="openOverflowId = ''; handleDelete(tpl)"
                    >
                      <AppIcon name="trash" :size="15" aria-hidden="true" />
                      <span>{{ $t('admin.delete_btn') }}</span>
                    </button>
                  </div>
                </template>
              </div>
            </div>
          </article>
        </div>
      </main>
    </div>

    <Teleport to="body">
      <div
        v-if="previewTemplate"
        class="preview-overlay"
        @click.self="previewTemplate = null"
      >
        <div
          class="preview-dialog"
          role="dialog"
          aria-modal="true"
          :aria-label="previewTemplate.name"
        >
          <div class="preview-header">
            <div>
              <span class="type-badge" :class="`type-badge--${previewTemplate.moduleType}`">
                {{ formatTypeLabel(previewTemplate.moduleType) }}
              </span>
              <h2 class="preview-title">{{ previewTemplate.name }}</h2>
              <p v-if="previewTemplate.description" class="preview-desc">{{ previewTemplate.description }}</p>
            </div>
            <button
              type="button"
              class="icon-close-btn"
              :aria-label="$t('common.close')"
              @click="previewTemplate = null"
            >
              <AppIcon name="close" :size="18" aria-hidden="true" />
            </button>
          </div>

          <div class="preview-body">
            <p v-if="previewQuestions.length === 0" class="preview-empty">
              {{ $t('games_hub.preview_no_questions') }}
            </p>
            <ol v-else class="preview-list">
              <li v-for="(q, idx) in previewQuestions" :key="q.id || idx" class="preview-item">
                <span class="preview-num">{{ idx + 1 }}</span>
                <span class="preview-q-text">{{ q.text || $t('games_hub.preview_untitled_question') }}</span>
              </li>
            </ol>
          </div>

          <div class="preview-footer">
            <button
              v-if="isAdmin"
              type="button"
              class="secondary-action-btn"
              @click="openAddToEventFromPreview(previewTemplate)"
            >
              <AppIcon name="plus" :size="15" aria-hidden="true" />
              <span>{{ $t('library_import.add_to_event_btn') }}</span>
            </button>
            <button
              v-if="previewTemplate.visibility !== 'private'"
              type="button"
              class="secondary-action-btn"
              :disabled="duplicatingId === previewTemplate.id"
              @click="handleDuplicate(previewTemplate)"
            >
              <AppIcon name="copy" :size="15" aria-hidden="true" />
              <span>{{ $t('games_hub.copy_to_mine_btn') }}</span>
            </button>
            <button
              type="button"
              class="primary-action-btn"
              :disabled="launchingId === previewTemplate.id || previewQuestions.length === 0"
              @click="handleLaunch(previewTemplate)"
            >
              <AppIcon name="play" :size="16" aria-hidden="true" />
              <span>{{ $t('games_hub.host_game_btn') }}</span>
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <AddToEventModal
      v-if="isAdmin"
      :visible="Boolean(addToEventTemplate)"
      :template="addToEventTemplate"
      @close="addToEventTemplate = null"
    />
  </AdminLayout>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AdminLayout from '../components/AdminLayout.vue'
import AddToEventModal from '../components/AddToEventModal.vue'
import AppIcon from '../components/AppIcon.vue'
import { API_BASE_URL, getAuthHeaders, normalizeTemplates } from '../utils'
import { sanitizeTemplateQuestions } from '../utils/templateLibrary'
import {
  duplicateTemplate,
  endQuickGame,
  launchQuickGame,
  listActiveQuickGames
} from '../services/quickGames'
import { session, isAdminOrAbove } from '../session'
import { useToast } from '../composables/useToast'
import { useDialog } from '../composables/useDialog'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const { success, error: showError } = useToast()
const { confirm: confirmDialog } = useDialog()

const PLAYABLE_TYPES = new Set(['quiz', 'wrong_pictures'])

const isAdmin = computed(() => isAdminOrAbove(session.user))
const currentUserId = computed(() => session.user?.id || '')

const templates = ref([])
const activeGames = ref([])
const loading = ref(true)
const loadError = ref('')
const scope = ref(route.query?.scope === 'mine' ? 'mine' : 'catalog')
const typeFilter = ref('all')
const searchQuery = ref('')
const createPickerOpen = ref(false)
const launchingId = ref('')
const duplicatingId = ref('')
const endingGameId = ref('')
const openOverflowId = ref('')
const previewTemplate = ref(null)
const addToEventTemplate = ref(null)

const openAddToEventFromPreview = (tpl) => {
  previewTemplate.value = null
  addToEventTemplate.value = tpl
}
const importInputRef = ref(null)

watch(
  () => route.query?.scope,
  (val) => {
    if (val === 'mine' || val === 'catalog') {
      scope.value = val
    }
  }
)

const playableTemplates = computed(() =>
  templates.value.filter(tpl => PLAYABLE_TYPES.has(tpl.moduleType))
)

const catalogGames = computed(() =>
  playableTemplates.value.filter(tpl => (tpl.visibility || 'public') === 'public')
)

const myGames = computed(() =>
  playableTemplates.value.filter(tpl => {
    const ownerId = tpl.ownerUserId || tpl.ownerUserID || ''
    return Boolean(currentUserId.value && ownerId === currentUserId.value)
  })
)

const scopeGames = computed(() => (scope.value === 'mine' ? myGames.value : catalogGames.value))

const quizGameCount = computed(() => scopeGames.value.filter(tpl => tpl.moduleType === 'quiz').length)

const wrongPicturesGameCount = computed(() => scopeGames.value.filter(tpl => tpl.moduleType === 'wrong_pictures').length)

const visibleGames = computed(() => {
  const base = scopeGames.value
  const q = searchQuery.value.trim().toLowerCase()
  return base.filter(tpl => {
    if (typeFilter.value !== 'all' && tpl.moduleType !== typeFilter.value) {
      return false
    }
    if (!q) return true
    return (
      String(tpl.name || '').toLowerCase().includes(q) ||
      String(tpl.description || '').toLowerCase().includes(q)
    )
  })
})

const previewQuestions = computed(() => {
  const list = previewTemplate.value?.data?.questions
  return Array.isArray(list) ? list : []
})

function setScope(nextScope) {
  scope.value = nextScope
  if (route.query?.scope !== nextScope) {
    router.replace({ path: '/games', query: { ...route.query, scope: nextScope } })
  }
}

function questionCount(tpl) {
  return Array.isArray(tpl?.data?.questions) ? tpl.data.questions.length : 0
}

function formatTypeLabel(moduleType) {
  if (moduleType === 'wrong_pictures') return t('games_hub.filter_wrong_pictures')
  return t('games_hub.filter_quiz')
}

function formatItemCount(tpl) {
  const count = questionCount(tpl)
  if (tpl.moduleType === 'wrong_pictures') {
    return t('library.meta.rounds', { count }, count)
  }
  return t('library.meta.questions', { count }, count)
}

function canEditTemplate(tpl) {
  if (isAdmin.value) return true
  const ownerId = tpl.ownerUserId || tpl.ownerUserID || ''
  return Boolean(currentUserId.value && ownerId === currentUserId.value)
}

function tabForModuleType(moduleType) {
  return moduleType === 'wrong_pictures' ? 'wrong-pictures' : 'quizzes'
}

async function loadAll() {
  loading.value = true
  loadError.value = ''
  try {
    const [tplRes, activeRes] = await Promise.allSettled([
      fetch(`${API_BASE_URL}/templates`, { credentials: 'same-origin', cache: 'no-store' }),
      listActiveQuickGames()
    ])
    if (tplRes.status !== 'fulfilled' || !tplRes.value.ok) {
      throw new Error('load_failed')
    }
    const raw = await tplRes.value.json()
    templates.value = normalizeTemplates(raw)

    if (activeRes.status === 'fulfilled') {
      activeGames.value = activeRes.value
    } else {
      activeGames.value = []
    }
  } catch {
    loadError.value = t('games_hub.load_error')
  } finally {
    loading.value = false
  }
}

function createNewGame(tab) {
  createPickerOpen.value = false
  router.push(`/games/new/${tab}`)
}

function editGame(tpl) {
  router.push(`/games/${tabForModuleType(tpl.moduleType)}/${encodeURIComponent(tpl.id)}/edit`)
}

async function handleLaunch(tpl) {
  if (!tpl?.id || launchingId.value) return
  if (questionCount(tpl) === 0) {
    showError(t('games_hub.empty_questions_error'))
    return
  }
  launchingId.value = tpl.id
  try {
    const launched = await launchQuickGame(tpl.id)
    previewTemplate.value = null
    await router.push(launched.hostUrl || `/games/live/${launched.eventId}/${launched.moduleId}/host`)
  } catch (err) {
    showError(err?.code === 'service_busy' || err?.status === 503
      ? t('common.service_busy')
      : t('games_hub.launch_error'))
  } finally {
    launchingId.value = ''
  }
}

async function handleDuplicate(tpl) {
  if (!tpl?.id || duplicatingId.value) return
  duplicatingId.value = tpl.id
  try {
    const copyName = `${tpl.name} (${t('games_hub.copy_suffix')})`
    const created = await duplicateTemplate(tpl.id, copyName)
    templates.value = [created, ...templates.value]
    previewTemplate.value = null
    success(t('games_hub.duplicated_toast'))
    setScope('mine')
  } catch {
    showError(t('games_hub.duplicate_error'))
  } finally {
    duplicatingId.value = ''
  }
}

async function handleDelete(tpl) {
  const confirmed = await confirmDialog({
    title: t('library.actions.delete_title'),
    message: t('library.actions.delete_confirm', { name: tpl.name }),
    confirmLabel: t('admin.delete_btn'),
    cancelLabel: t('admin.cancel_btn'),
    destructive: true
  })
  if (!confirmed) return
  try {
    const res = await fetch(`${API_BASE_URL}/templates/${encodeURIComponent(tpl.id)}`, {
      method: 'DELETE',
      credentials: 'same-origin',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    templates.value = templates.value.filter(item => item.id !== tpl.id)
    success(t('library.toast.template_deleted'))
  } catch {
    showError(t('library.toast.template_delete_failed'))
  }
}

async function handleEndActiveGame(game) {
  const confirmed = await confirmDialog({
    title: t('games_hub.end_game_confirm_title'),
    message: t('games_hub.end_game_confirm_msg', { name: game.name, pin: game.pin }),
    confirmLabel: t('games_hub.end_game_btn'),
    cancelLabel: t('admin.cancel_btn'),
    destructive: true
  })
  if (!confirmed) return
  endingGameId.value = game.eventId
  try {
    await endQuickGame(game.eventId)
    activeGames.value = activeGames.value.filter(item => item.eventId !== game.eventId)
    success(t('games_hub.ended_toast'))
  } catch {
    showError(t('games_hub.end_error'))
  } finally {
    endingGameId.value = ''
  }
}

function exportGame(tpl) {
  const payload = {
    name: tpl.name,
    description: tpl.description,
    moduleType: tpl.moduleType,
    data: tpl.data
  }
  const blob = new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `${String(tpl.name || 'game').replace(/[^a-z0-9а-яё_-]/gi, '_').toLowerCase()}.json`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}

function triggerImport() {
  importInputRef.value?.click?.()
}

async function handleImportFile(event) {
  const file = event.target?.files?.[0]
  if (!file) return
  try {
    const text = await file.text()
    const parsed = JSON.parse(text)
    const moduleType = parsed?.moduleType === 'wrong_pictures' ? 'wrong_pictures' : 'quiz'
    const rawQuestions = Array.isArray(parsed?.data?.questions)
      ? parsed.data.questions
      : (Array.isArray(parsed?.questions) ? parsed.questions : [])
    const name = String(parsed?.name || file.name.replace(/\.json$/i, '')).trim() || t('games_hub.imported_default_name')
    const payload = {
      name,
      description: String(parsed?.description || ''),
      moduleType,
      visibility: 'private',
      data: {
        questions: sanitizeTemplateQuestions(moduleType, rawQuestions)
      }
    }
    const res = await fetch(`${API_BASE_URL}/templates`, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
      body: JSON.stringify(payload)
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const created = await res.json()
    templates.value = [created, ...templates.value]
    success(t('library.toast.template_imported'))
    setScope('mine')
  } catch {
    showError(t('library.toast.template_import_failed'))
  } finally {
    if (event.target) event.target.value = ''
  }
}

onMounted(() => {
  loadAll()
})
</script>

<style scoped>
.games-hub {
  max-width: 1180px;
  margin: 0 auto;
  padding: clamp(18px, 3vw, 28px) clamp(16px, 3vw, 32px) 48px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.portal-link,
.secondary-action-btn,
.primary-action-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  min-height: 38px;
  padding: 7px 16px;
  border-radius: 999px;
  font: inherit;
  font-size: 13.5px;
  font-weight: 700;
  text-decoration: none;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color 0.16s, border-color 0.16s, transform 0.14s, box-shadow 0.16s;
}

.portal-link,
.secondary-action-btn {
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  border: 1.5px solid var(--admin-border-strong, var(--app-border-strong));
}

.portal-link:hover,
.secondary-action-btn:hover {
  background: var(--admin-surface-hover, var(--app-surface-hover));
  border-color: var(--admin-primary-border, var(--app-accent-border));
}

.primary-action-btn {
  background: var(--admin-primary-solid, var(--app-accent));
  color: #ffffff;
  border: 1px solid var(--admin-primary-solid, var(--app-accent));
  box-shadow: var(--app-shadow-btn);
}

.primary-action-btn:hover:not(:disabled) {
  background: var(--admin-primary-hover, var(--app-accent-hover));
  transform: translateY(-1px);
}

.primary-action-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.active-games-strip {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.active-game-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px 16px;
  padding: 12px 16px;
  border-radius: 10px;
  background: var(--app-live-bg);
  border: 1px solid var(--app-live-border);
}

.active-game-info {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.live-indicator {
  width: 10px;
  height: 10px;
  border-radius: 999px;
  background: var(--admin-success, #15803d);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--admin-success, #15803d) 24%, transparent);
  flex-shrink: 0;
}

.active-game-text {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 10px;
}

.active-game-label {
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--admin-success, #15803d);
}

.active-game-name {
  font-size: 14.5px;
  color: var(--admin-text, #101828);
}

.active-game-pin {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 13px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--admin-surface, #ffffff);
  border: 1px solid var(--admin-border, #dde1e7);
  color: var(--admin-text, #101828);
}

.active-game-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.banner-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  padding: 6px 14px;
  border-radius: 999px;
  font: inherit;
  font-size: 13px;
  font-weight: 700;
  text-decoration: none;
  cursor: pointer;
  border: 1px solid transparent;
}

.banner-btn--primary {
  background: var(--admin-primary-solid, var(--app-accent));
  color: #ffffff;
  box-shadow: var(--app-shadow-btn);
}

.banner-btn--danger {
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-danger, var(--app-rose-ink));
  border-color: var(--admin-border-strong, var(--app-border-strong));
}

.create-picker-card {
  background: var(--admin-surface, var(--app-card));
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: 10px;
  padding: 18px 20px;
  box-shadow: var(--admin-shadow, var(--app-shadow-soft));
}

.create-picker-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.create-picker-title {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  color: var(--admin-text, #101828);
}

.create-picker-desc {
  margin: 4px 0 0;
  font-size: 13.5px;
  color: var(--admin-text-muted, #475467);
}

.icon-close-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 36px;
  min-height: 36px;
  border: 1px solid var(--admin-border, #dde1e7);
  border-radius: 8px;
  background: var(--admin-surface, #ffffff);
  color: var(--admin-text-muted, #475467);
  cursor: pointer;
}

.create-format-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.format-option {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 16px;
  border-radius: 10px;
  border: 1px solid var(--admin-border, var(--app-border));
  background: var(--admin-surface-subtle, var(--app-surface));
  color: var(--admin-text, var(--app-ink));
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s, background-color 0.15s, transform 0.12s;
}

.format-option:hover {
  border-color: var(--admin-primary, var(--app-accent));
  background: var(--admin-primary-soft, var(--app-accent-soft));
  transform: translateY(-1px);
}

.format-icon {
  width: 42px;
  height: 42px;
  border-radius: 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.format-icon--quiz {
  background: var(--admin-primary-soft, #e8f2ff);
  color: var(--admin-primary, #0969da);
}

.format-icon--wp {
  background: var(--admin-warning-soft, #fef3c7);
  color: var(--admin-warning, #b45309);
}

.format-body {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex: 1;
  min-width: 0;
}

.format-title {
  font-size: 14.5px;
  font-weight: 700;
}

.format-desc {
  font-size: 12.5px;
  color: var(--admin-text-muted, #475467);
  line-height: 1.4;
}

.format-arrow {
  color: var(--admin-text-dim, #667085);
  flex-shrink: 0;
}

.hub-header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
}

.hub-eyebrow {
  margin: 0 0 4px;
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--admin-primary, #0969da);
}

.hub-title {
  margin: 0;
  font-size: clamp(1.5rem, 1.2rem + 1.2vw, 2rem);
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--admin-text, #101828);
}

.hub-subtitle {
  margin: 6px 0 0;
  font-size: 14.5px;
  color: var(--admin-text-muted, #475467);
}

.hub-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px 16px;
}

.scope-segmented {
  display: inline-flex;
  padding: 4px;
  border-radius: 999px;
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border, var(--app-border));
  gap: 4px;
}

.scope-tab {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 36px;
  padding: 6px 14px;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: var(--admin-text-muted, var(--app-muted));
  font: inherit;
  font-size: 13.5px;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 0.15s, color 0.15s, box-shadow 0.15s;
}

.scope-tab.active {
  background: var(--app-seg-active, var(--admin-surface));
  color: var(--admin-text, var(--app-ink));
  box-shadow: var(--app-seg-shadow);
}

.tab-count {
  font-size: 12px;
  font-weight: 700;
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--admin-surface-subtle, #f8f9fb);
  border: 1px solid var(--admin-border, #dde1e7);
  color: var(--admin-text-muted, #475467);
}

.scope-tab.active .tab-count {
  background: var(--admin-primary-soft, #eef4ff);
  color: var(--admin-primary, #2563eb);
  border-color: color-mix(in srgb, var(--admin-primary, #2563eb) 30%, var(--admin-border, #dde1e7));
}

.toolbar-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.type-filters {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.filter-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 36px;
  padding: 6px 13px;
  border-radius: 999px;
  border: 1.5px solid var(--admin-border-strong, #dde1e7);
  background: var(--admin-surface, #ffffff);
  color: var(--admin-text-muted, #475467);
  font: inherit;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  transition: border-color 0.15s, color 0.15s, background-color 0.15s;
}

.filter-count {
  font-size: 11.5px;
  font-weight: 700;
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--admin-surface-subtle, #eef2f9);
  border: 1px solid var(--admin-border, #dde1e7);
  color: var(--admin-text-muted, #475467);
}

.filter-pill.active .filter-count {
  background: var(--admin-surface, #ffffff);
  color: var(--admin-primary, #0969da);
  border-color: color-mix(in srgb, var(--admin-primary, #0969da) 30%, var(--admin-border, #dde1e7));
}

.filter-pill:hover {
  color: var(--admin-text, #101828);
  border-color: var(--admin-primary-border, #93b4f8);
  background: var(--admin-surface-hover, #e3eaf7);
}

.filter-pill.active {
  border-color: var(--admin-primary-border, #0969da);
  background: var(--admin-primary-soft, #e8f2ff);
  color: var(--admin-primary, #0969da);
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
}

.search-icon {
  position: absolute;
  left: 12px;
  color: var(--admin-text-dim, #667085);
  pointer-events: none;
}

.search-input {
  min-height: 38px;
  width: 240px;
  padding: 7px 38px 7px 36px;
  border-radius: 999px;
  border: 1.5px solid var(--admin-border-strong, #c8ced8);
  background: var(--admin-surface-subtle, #eef2f9);
  color: var(--admin-text, #101828);
  font: inherit;
  font-size: 13.5px;
  font-weight: 600;
}

.search-input:focus {
  outline: none;
  background: var(--admin-input-focus, #ffffff);
  border-color: var(--admin-primary-solid, #2563eb);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--admin-primary-solid, #2563eb) 16%, transparent);
}

.search-clear {
  position: absolute;
  right: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: var(--admin-text-dim, #667085);
  cursor: pointer;
}

.search-clear:hover {
  background: var(--admin-surface-hover, #e3eaf7);
  color: var(--admin-text, #101828);
}

.games-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}

.game-card {
  background: var(--admin-surface, var(--app-card));
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: 10px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  box-shadow: var(--admin-shadow, var(--app-shadow-soft));
  transition: border-color 0.15s, transform 0.15s, box-shadow 0.15s;
}

.game-card:hover {
  border-color: var(--app-accent-border);
  transform: translateY(-2px);
  box-shadow: var(--app-shadow-lift);
}

.game-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.type-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  font-weight: 700;
  padding: 3px 9px;
  border-radius: 999px;
  background: var(--admin-primary-soft, #e8f2ff);
  color: var(--admin-primary, #0969da);
}

.type-badge--wrong_pictures {
  background: var(--admin-warning-soft, #fef3c7);
  color: var(--admin-warning, #b45309);
}

.card-badges {
  display: flex;
  align-items: center;
  gap: 6px;
}

.meta-badge {
  font-size: 11px;
  font-weight: 700;
  padding: 2px 7px;
  border-radius: 999px;
}

.meta-badge--private {
  background: var(--admin-success-soft, #dcfce7);
  color: var(--admin-success, #166534);
}

.meta-badge--solo {
  background: var(--admin-surface-subtle, #f8f9fb);
  border: 1px solid var(--admin-border, #dde1e7);
  color: var(--admin-text-muted, #475467);
}

.item-count {
  font-size: 12.5px;
  font-weight: 700;
  color: var(--admin-text-muted, #475467);
}

.game-card-title {
  margin: 0;
  font-size: 16.5px;
  font-weight: 750;
  line-height: 1.3;
  color: var(--admin-text, #101828);
  overflow-wrap: anywhere;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
}

.game-card-desc {
  margin: 0;
  font-size: 13.5px;
  color: var(--admin-text-muted, #475467);
  line-height: 1.45;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  overflow-wrap: anywhere;
}

.game-card-primary {
  margin-top: auto;
  padding-top: 6px;
}

.launch-btn {
  width: 100%;
  min-height: 42px;
  padding: 9px 16px;
  border: none;
  border-radius: 999px;
  background: var(--admin-primary-solid, var(--app-accent));
  color: #ffffff;
  font: inherit;
  font-size: 14px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  cursor: pointer;
  box-shadow: var(--app-shadow-btn);
  transition: background-color 0.15s, transform 0.12s;
}

.launch-btn:hover:not(:disabled) {
  background: var(--admin-primary-hover, var(--app-accent-hover));
  transform: translateY(-1px);
}

.launch-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.game-card-secondary {
  display: flex;
  align-items: stretch;
  gap: 6px;
  flex-wrap: wrap;
}

.card-util-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  min-height: 36px;
  padding: 5px 6px;
  border-radius: 10px;
  border: 1px solid var(--admin-border-strong, #c8ced8);
  background: var(--admin-surface-subtle, #eef2f9);
  color: var(--admin-text, #14213d);
  font: inherit;
  font-size: 12px;
  font-weight: 700;
  line-height: 1.25;
  text-align: center;
  cursor: pointer;
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  transition: background-color 0.15s, border-color 0.15s, color 0.15s;
}

.card-util-btn span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.card-util-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, #e3eaf7);
  border-color: var(--admin-primary-border, rgba(37, 99, 235, 0.36));
  color: var(--admin-text, #101828);
}

.card-overflow {
  position: relative;
  display: flex;
  flex: 0 0 36px;
  min-width: 0;
}

.card-overflow-btn {
  width: 100%;
}

.card-menu-scrim {
  position: fixed;
  inset: 0;
  z-index: 40;
  border: none;
  background: transparent;
  cursor: default;
}

.card-menu {
  position: absolute;
  right: 0;
  top: calc(100% + 6px);
  z-index: 50;
  display: flex;
  flex-direction: column;
  min-width: 180px;
  padding: 4px;
  border-radius: 10px;
  border: 1px solid var(--admin-border, var(--app-border));
  background: var(--admin-surface, var(--app-card));
  box-shadow: var(--app-shadow-lift);
}

.card-menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 38px;
  padding: 7px 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--admin-text, var(--app-ink));
  font: inherit;
  font-size: 13px;
  font-weight: 700;
  text-align: left;
  cursor: pointer;
  white-space: nowrap;
}

.card-menu-item:hover {
  background: var(--admin-surface-hover, var(--app-surface-hover));
}

.card-menu-item--danger {
  color: var(--admin-danger, #b42318);
}

.state-box {
  background: var(--admin-surface, var(--app-card));
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: 10px;
  padding: 40px 24px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  color: var(--admin-text-muted, var(--app-muted));
}

.empty-icon {
  color: var(--admin-text-dim, #667085);
}

.empty-title {
  margin: 0;
  font-size: 17px;
  font-weight: 700;
  color: var(--admin-text, #101828);
}

.empty-desc {
  margin: 0;
  max-width: 420px;
  font-size: 14px;
}

.empty-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  justify-content: center;
  margin-top: 8px;
}

.preview-overlay {
  position: fixed;
  inset: 0;
  z-index: 900;
  background: rgba(15, 23, 42, 0.56);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.preview-dialog {
  width: 100%;
  max-width: 560px;
  max-height: 82vh;
  display: flex;
  flex-direction: column;
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: 10px;
  box-shadow: var(--app-shadow-lift);
  overflow: hidden;
}

.preview-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 20px;
  border-bottom: 1px solid var(--admin-border, #dde1e7);
}

.preview-title {
  margin: 8px 0 0;
  font-size: 18px;
  font-weight: 750;
}

.preview-desc {
  margin: 4px 0 0;
  font-size: 13.5px;
  color: var(--admin-text-muted, #475467);
}

.preview-body {
  padding: 16px 20px;
  overflow-y: auto;
  flex: 1;
}

.preview-empty {
  margin: 0;
  color: var(--admin-text-muted, #475467);
  text-align: center;
  padding: 20px 0;
}

.preview-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.preview-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--admin-surface-subtle, #f8f9fb);
  border: 1px solid var(--admin-border, #dde1e7);
  font-size: 13.5px;
}

.preview-num {
  width: 24px;
  height: 24px;
  border-radius: 999px;
  background: var(--admin-primary-soft, #e8f2ff);
  color: var(--admin-primary, #0969da);
  font-size: 12px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.preview-q-text {
  flex: 1;
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.preview-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  padding: 14px 20px;
  border-top: 1px solid var(--admin-border, #dde1e7);
  background: var(--admin-surface-subtle, #f8f9fb);
}

@media (max-width: 768px) {
  .create-format-grid {
    grid-template-columns: 1fr;
  }

  .hub-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .scope-segmented {
    width: 100%;
  }

  .scope-tab {
    flex: 1;
    justify-content: center;
    min-height: 44px;
  }

  .filter-pill {
    min-height: 44px;
  }

  .search-input {
    width: 100%;
    min-height: 44px;
  }

  .search-box {
    width: 100%;
  }

  .portal-link,
  .secondary-action-btn,
  .primary-action-btn {
    min-height: 44px;
  }

  .primary-action-btn {
    order: -1;
    flex: 1 1 100%;
  }

  .portal-link,
  .secondary-action-btn {
    flex: 1 1 0;
    min-width: 0;
  }

  .scope-tab {
    font-size: 12.5px;
    padding: 6px 10px;
    gap: 6px;
    white-space: nowrap;
  }

  .launch-btn,
  .card-util-btn {
    min-height: 44px;
  }

  .game-card-secondary {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .card-util-btn {
    flex: 1 1 0;
  }

  .card-util-btn.card-preview-btn,
  .card-util-btn.card-copy-btn {
    flex: 1 1 calc(50% - 3px);
    white-space: normal;
  }

  .card-overflow {
    flex: 0 0 44px;
  }
}

@media (pointer: coarse) {
  .portal-link,
  .secondary-action-btn,
  .primary-action-btn,
  .scope-tab,
  .filter-pill,
  .launch-btn,
  .card-util-btn,
  .banner-btn {
    min-height: 44px;
  }
}
</style>
