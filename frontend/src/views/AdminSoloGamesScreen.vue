<template>
  <AdminLayout :breadcrumbs="breadcrumbs">
    <div class="admin-solo-page">
      <header class="admin-solo-header">
        <div>
          <p class="admin-solo-eyebrow">{{ $t('admin_shell.solo') }}</p>
          <h1 class="admin-solo-title">{{ $t('admin_solo.title') }}</h1>
          <p class="admin-solo-subtitle">{{ $t('admin_solo.subtitle') }}</p>
        </div>
        <RouterLink to="/play" class="admin-solo-hub-link" target="_blank" rel="noopener">
          <AppIcon name="external" :size="16" aria-hidden="true" />
          <span>{{ $t('admin_solo.open_hub') }}</span>
        </RouterLink>
      </header>

      <div v-if="loading" class="admin-solo-state">
        <p>{{ $t('common.loading') }}</p>
      </div>

      <div v-else-if="loadError" class="admin-solo-state">
        <p class="admin-solo-error" role="alert">{{ loadError }}</p>
        <button type="button" class="admin-solo-btn" @click="loadGames">
          {{ $t('admin_solo.retry') }}
        </button>
      </div>

      <div v-else-if="games.length === 0" class="admin-solo-state">
        <AppIcon name="quiz" :size="36" aria-hidden="true" />
        <p>{{ $t('admin_solo.empty') }}</p>
      </div>

      <div v-else class="admin-solo-grid">
        <article
          v-for="game in games"
          :key="game.id"
          class="admin-solo-card"
          :class="{ 'is-inspected': inspectedGame?.id === game.id }"
        >
          <div class="admin-solo-card-head">
            <div class="admin-solo-badges">
              <span class="admin-solo-badge" :class="{ 'is-builtin': game.kind === 'builtin' }">
                {{ game.kind === 'builtin' ? $t('admin_solo.type_builtin') : (game.gameType === 'wrong_pictures' ? $t('solo.types.wrong_pictures') : $t('solo.types.quiz')) }}
              </span>
              <span
                class="admin-solo-status"
                :class="{ 'is-published': game.isPublished }"
              >
                {{ game.isPublished ? $t('admin_solo.status_published') : $t('admin_solo.status_draft') }}
              </span>
            </div>
            <span class="admin-solo-count">
              {{ $t('solo.hub.questions_count', { count: game.questionCount || 0 }, game.questionCount || 0) }}
            </span>
          </div>

          <h2 class="admin-solo-game-title">{{ soloGameDisplay(game, $t).title }}</h2>
          <p class="admin-solo-game-slug">/play/{{ game.slug }}</p>
          <p class="admin-solo-game-desc">{{ soloGameDisplay(game, $t).description || $t('solo.hub.no_description') }}</p>

          <div class="admin-solo-toggles">
            <label class="admin-solo-toggle">
              <input
                type="checkbox"
                class="admin-solo-checkbox"
                :checked="Boolean(game.isPublished)"
                :disabled="Boolean(savingIds[game.id])"
                @change="togglePublished(game, $event)"
              />
              <span>{{ $t('admin_solo.publish_toggle') }}</span>
            </label>

            <label class="admin-solo-toggle">
              <input
                type="checkbox"
                class="admin-solo-checkbox"
                :checked="Boolean(game.leaderboardEnabled)"
                :disabled="Boolean(savingIds[game.id])"
                @change="toggleLeaderboard(game, $event)"
              />
              <span>{{ $t('admin_solo.leaderboard_toggle') }}</span>
            </label>
          </div>

          <div class="admin-solo-actions">
            <button
              type="button"
              class="admin-solo-btn admin-solo-btn-primary"
              :aria-pressed="inspectedGame?.id === game.id ? 'true' : 'false'"
              @click="openInspector(game)"
            >
              <AppIcon name="trophy" :size="15" aria-hidden="true" />
              <span>{{ $t('admin_solo.inspect_leaderboard') }}</span>
            </button>

            <RouterLink
              v-if="game.templateId"
              :to="templateEditLocation(game)"
              class="admin-solo-btn"
            >
              <AppIcon name="edit" :size="15" aria-hidden="true" />
              <span>{{ $t('admin_solo.edit_template') }}</span>
            </RouterLink>
          </div>
        </article>
      </div>

      <section
        v-if="inspectedGame"
        ref="inspectorRef"
        class="admin-solo-inspector"
        data-testid="admin-solo-inspector"
        tabindex="-1"
      >
        <div class="admin-solo-inspector-head">
          <div>
            <p class="admin-solo-eyebrow">{{ $t('admin_solo.leaderboard_inspector') }}</p>
            <h2 class="admin-solo-inspector-title">{{ soloGameDisplay(inspectedGame, $t).title }}</h2>
          </div>

          <div class="admin-solo-inspector-actions">
            <button
              type="button"
              class="admin-solo-btn admin-solo-btn-danger"
              :disabled="lbBusy || lbEntries.length === 0"
              @click="handleResetLeaderboard"
            >
              <AppIcon name="trash" :size="15" aria-hidden="true" />
              <span>{{ $t('admin_solo.reset_leaderboard') }}</span>
            </button>
            <button
              type="button"
              class="admin-solo-btn"
              :aria-label="$t('common.close')"
              @click="closeInspector"
            >
              <AppIcon name="close" :size="15" aria-hidden="true" />
              <span>{{ $t('common.close') }}</span>
            </button>
          </div>
        </div>

        <div
          v-if="inspectorBoards.length > 1"
          class="admin-solo-board-tabs"
          role="tablist"
          :aria-label="$t('solo.leaderboard.boards.tabs_label')"
        >
          <button
            v-for="board in inspectorBoards"
            :key="board"
            type="button"
            role="tab"
            class="admin-solo-board-tab"
            :class="{ 'is-active': activeBoard === board }"
            :aria-selected="activeBoard === board ? 'true' : 'false'"
            @click="switchBoard(board)"
          >
            {{ $t(`solo.leaderboard.boards.${board}`) }}
          </button>
        </div>

        <div v-if="lbLoading" class="admin-solo-state">
          <p>{{ $t('common.loading') }}</p>
        </div>

        <div v-else-if="lbEntries.length === 0" class="admin-solo-state">
          <p>{{ $t('solo.leaderboard.empty') }}</p>
        </div>

        <div v-else class="admin-solo-table-wrap">
          <table class="admin-solo-table">
            <thead>
              <tr>
                <th class="admin-solo-th">{{ $t('solo.leaderboard.col_rank') }}</th>
                <th class="admin-solo-th">{{ $t('solo.leaderboard.col_player') }}</th>
                <th class="admin-solo-th">{{ $t('solo.leaderboard.col_score') }}</th>
                <th class="admin-solo-th">{{ $t('admin_solo.col_actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="entry in lbEntries" :key="entry.playerId" class="admin-solo-tr">
                <td class="admin-solo-td">#{{ entry.rank }}</td>
                <td class="admin-solo-td">{{ entry.displayName }}</td>
                <td class="admin-solo-td">{{ entry.primaryValue }}</td>
                <td class="admin-solo-td">
                  <button
                    type="button"
                    class="admin-solo-btn admin-solo-btn-danger admin-solo-btn-sm"
                    :disabled="lbBusy"
                    @click="handleDeleteEntry(entry)"
                  >
                    <AppIcon name="trash" :size="14" aria-hidden="true" />
                    <span>{{ $t('admin.delete_btn') }}</span>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>
  </AdminLayout>
</template>

<script setup>
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AdminLayout from '../components/AdminLayout.vue'
import AppIcon from '../components/AppIcon.vue'
import {
  adminDeleteSoloLeaderboardEntry,
  adminGetSoloLeaderboard,
  adminListSoloGames,
  adminResetSoloLeaderboard,
  adminUpdateSoloGame
} from '../services/soloGames'
import { useDialog } from '../composables/useDialog'
import { soloGameDisplay } from '../utils/builtinSoloGames'
import { useToast } from '../composables/useToast'

const { t } = useI18n()
const { confirm: confirmDialog } = useDialog()
const { success, error } = useToast()

const games = ref([])
const loading = ref(true)
const loadError = ref('')
const savingIds = reactive({})

const inspectedGame = ref(null)
const inspectorRef = ref(null)
const activeBoard = ref('standard')
const inspectedBoardsOverride = ref([])
const lbEntries = ref([])
const lbLoading = ref(false)
const lbBusy = ref(false)
let lbRequestSeq = 0

function resolveBoardsForGame(game) {
  if (Array.isArray(game?.config?.boards) && game.config.boards.length > 0) {
    return game.config.boards
  }
  const slug = game?.slug
  if (slug === 'scripture-slip') return ['endless', 'classic']
  if (slug === 'bible-books-order') return ['all', 'ot', 'nt']
  if (game?.kind === 'template') return ['default']
  return ['standard']
}

const inspectorBoards = computed(() => {
  if (inspectedBoardsOverride.value.length > 0) {
    return inspectedBoardsOverride.value
  }
  return resolveBoardsForGame(inspectedGame.value)
})

const breadcrumbs = computed(() => [
  { label: t('admin_shell.solo') }
])

function templateEditLocation(game) {
  const tab = game.gameType === 'wrong_pictures' ? 'wrong-pictures' : 'quizzes'
  return {
    path: `/admin/library/${tab}/${game.templateId}/edit`,
    query: { returnTo: '/admin/solo' }
  }
}

async function loadGames() {
  loading.value = true
  loadError.value = ''
  try {
    const data = await adminListSoloGames()
    games.value = Array.isArray(data) ? data : []
  } catch (err) {
    loadError.value = err?.message || t('admin_solo.load_failed')
  } finally {
    loading.value = false
  }
}

async function updateGameFlags(game, patch) {
  if (savingIds[game.id]) return false
  savingIds[game.id] = true
  try {
    const updated = await adminUpdateSoloGame(game.id, patch)
    games.value = games.value.map(item => (item.id === game.id ? { ...item, ...updated } : item))
    if (inspectedGame.value?.id === game.id) {
      inspectedGame.value = { ...inspectedGame.value, ...updated }
    }
    success(t('admin_solo.updated_toast'))
    return true
  } catch (err) {
    error(err?.message || t('admin_solo.update_failed'))
    return false
  } finally {
    savingIds[game.id] = false
  }
}

async function togglePublished(game, event) {
  const ok = await updateGameFlags(game, { isPublished: !game.isPublished })
  if (!ok && event?.target) {
    event.target.checked = Boolean(game.isPublished)
  }
}

async function toggleLeaderboard(game, event) {
  const ok = await updateGameFlags(game, { leaderboardEnabled: !game.leaderboardEnabled })
  if (!ok && event?.target) {
    event.target.checked = Boolean(game.leaderboardEnabled)
  }
}

async function openInspector(game) {
  inspectedGame.value = game
  inspectedBoardsOverride.value = []
  const boards = resolveBoardsForGame(game)
  activeBoard.value = boards[0]
  nextTick(() => {
    inspectorRef.value?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
  })
  await fetchInspectorLeaderboard()
}

async function switchBoard(board) {
  if (board === activeBoard.value) return
  activeBoard.value = board
  await fetchInspectorLeaderboard()
}

async function fetchInspectorLeaderboard() {
  if (!inspectedGame.value) return
  const seq = ++lbRequestSeq
  lbLoading.value = true
  lbEntries.value = []
  try {
    const data = await adminGetSoloLeaderboard(inspectedGame.value.id, {
      board: activeBoard.value,
      limit: 50,
      offset: 0
    })
    if (seq !== lbRequestSeq) return
    if (Array.isArray(data?.boards) && data.boards.length > 0) {
      inspectedBoardsOverride.value = data.boards
    }
    lbEntries.value = Array.isArray(data?.entries) ? data.entries : []
  } catch (err) {
    if (seq !== lbRequestSeq) return
    error(err?.message || t('admin_solo.leaderboard_load_failed'))
  } finally {
    if (seq === lbRequestSeq) {
      lbLoading.value = false
    }
  }
}

function closeInspector() {
  lbRequestSeq++
  inspectedGame.value = null
  inspectedBoardsOverride.value = []
  lbEntries.value = []
}

async function handleDeleteEntry(entry) {
  if (!inspectedGame.value) return
  const confirmed = await confirmDialog({
    title: t('admin_solo.delete_entry_title'),
    message: t('admin_solo.delete_entry_confirm', { name: entry.displayName }),
    confirmLabel: t('admin.delete_btn'),
    cancelLabel: t('common.cancel'),
    destructive: true
  })
  if (!confirmed) return

  lbBusy.value = true
  try {
    await adminDeleteSoloLeaderboardEntry(inspectedGame.value.id, entry.playerId, activeBoard.value)
    lbEntries.value = lbEntries.value
      .filter(item => item.playerId !== entry.playerId)
      .map((item, idx) => ({ ...item, rank: idx + 1 }))
    success(t('admin_solo.entry_deleted_toast'))
  } catch (err) {
    error(err?.message || t('admin_solo.delete_failed'))
  } finally {
    lbBusy.value = false
  }
}

async function handleResetLeaderboard() {
  if (!inspectedGame.value) return
  const confirmed = await confirmDialog({
    title: t('admin_solo.reset_title'),
    message: t('admin_solo.reset_confirm', { title: soloGameDisplay(inspectedGame.value, t).title }),
    confirmLabel: t('admin_solo.reset_leaderboard'),
    cancelLabel: t('common.cancel'),
    destructive: true
  })
  if (!confirmed) return

  lbBusy.value = true
  try {
    await adminResetSoloLeaderboard(inspectedGame.value.id, activeBoard.value)
    lbEntries.value = []
    success(t('admin_solo.reset_toast'))
  } catch (err) {
    error(err?.message || t('admin_solo.reset_failed'))
  } finally {
    lbBusy.value = false
  }
}

onMounted(() => {
  loadGames()
})
</script>

<style scoped>
.admin-solo-page {
  max-width: 1120px;
  margin: 0 auto;
  padding: 24px clamp(16px, 3vw, 32px) 64px;
  display: flex;
  flex-direction: column;
  gap: 20px;
  color: var(--admin-text, #101828);
}

.admin-solo-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.admin-solo-eyebrow {
  margin: 0 0 4px;
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--admin-text-dim, #667085);
}

.admin-solo-title {
  margin: 0 0 6px;
  font-size: clamp(1.35rem, 1.1rem + 1vw, 1.75rem);
  font-weight: 800;
  color: var(--admin-text, #101828);
}

.admin-solo-subtitle {
  margin: 0;
  font-size: 14px;
  color: var(--admin-text-muted, #475467);
}

.admin-solo-hub-link {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 40px;
  padding: 8px 14px;
  border-radius: 10px;
  border: 1px solid var(--admin-border-strong, #d0d5dd);
  background: var(--admin-surface, #ffffff);
  color: var(--admin-text, #101828);
  text-decoration: none;
  font-size: 13.5px;
  font-weight: 600;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.admin-solo-hub-link:hover {
  background: var(--admin-surface-hover, #e3eaf7);
}

.admin-solo-hub-link:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.admin-solo-state {
  background: var(--admin-surface, #ffffff);
  border: 1px solid var(--admin-border, #dde1e7);
  border-radius: 14px;
  padding: 36px 20px;
  text-align: center;
  color: var(--admin-text-muted, #475467);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}

.admin-solo-error {
  color: var(--admin-danger, #d92d20);
  margin: 0;
}

.admin-solo-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr));
  gap: 16px;
}

.admin-solo-card {
  background: var(--admin-surface, #ffffff);
  border: 1px solid var(--admin-border, #dde1e7);
  border-radius: 14px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.admin-solo-card.is-inspected {
  border-color: var(--admin-primary-border, rgba(37, 99, 235, 0.36));
  box-shadow: 0 0 0 2px var(--admin-primary-soft, #eef4ff);
}

.admin-solo-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.admin-solo-badges {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.admin-solo-badge,
.admin-solo-status {
  padding: 3px 9px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 700;
}

.admin-solo-badge {
  background: var(--admin-primary-soft, rgba(9, 105, 218, 0.12));
  color: var(--admin-primary, #0969da);
}

.admin-solo-status {
  background: var(--admin-surface-subtle, #eef2f9);
  color: var(--admin-text-muted, #465472);
}

.admin-solo-status.is-published {
  background: var(--admin-success-soft, #dcfce7);
  color: var(--admin-success, #15803d);
}

.admin-solo-count {
  font-size: 12px;
  font-weight: 600;
  color: var(--admin-text-dim, #667085);
}

.admin-solo-game-title {
  margin: 0;
  font-size: 17px;
  font-weight: 700;
  color: var(--admin-text, #101828);
}

.admin-solo-game-slug {
  margin: 0;
  font-size: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--admin-text-dim, #667085);
}

.admin-solo-game-desc {
  margin: 0;
  font-size: 13.5px;
  color: var(--admin-text-muted, #475467);
  flex: 1;
}

.admin-solo-toggles {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 0;
  border-top: 1px solid var(--admin-border, #dde1e7);
  border-bottom: 1px solid var(--admin-border, #dde1e7);
}

.admin-solo-toggle {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 32px;
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
}

.admin-solo-checkbox {
  width: 16px;
  height: 16px;
  accent-color: var(--admin-primary-solid, #0969da);
  cursor: pointer;
}

.admin-solo-checkbox:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.admin-solo-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.admin-solo-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 40px;
  padding: 7px 12px;
  border-radius: 9px;
  border: 1px solid var(--admin-border-strong, #d0d5dd);
  background: var(--admin-surface, #ffffff);
  color: var(--admin-text, #101828);
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.admin-solo-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, #e3eaf7);
}

.admin-solo-btn:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.admin-solo-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.admin-solo-btn-primary {
  border-color: var(--admin-primary-solid, #0969da);
  background: var(--admin-primary-solid, #0969da);
  color: #ffffff;
}

.admin-solo-btn-primary:hover:not(:disabled) {
  border-color: var(--admin-primary-hover, #1d4ed8);
  background: var(--admin-primary-hover, #1d4ed8);
}

.admin-solo-btn-danger {
  background: var(--admin-danger-soft, #fee2e2);
  border-color: color-mix(in srgb, var(--admin-danger, #b91c1c) 35%, transparent);
  color: var(--admin-danger, #b91c1c);
}

.admin-solo-btn-danger:hover:not(:disabled) {
  border-color: var(--admin-danger, #b91c1c);
  background: color-mix(in srgb, var(--admin-danger-soft, #fee2e2) 80%, var(--admin-danger, #b91c1c) 12%);
}

.admin-solo-btn-sm {
  min-height: 32px;
  padding: 4px 10px;
  font-size: 12px;
}

.admin-solo-inspector {
  background: var(--admin-surface, #ffffff);
  border: 1px solid var(--admin-border, #dde1e7);
  border-radius: 14px;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.admin-solo-inspector-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.admin-solo-inspector-title {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
}

.admin-solo-inspector-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.admin-solo-table-wrap {
  overflow-x: auto;
}

.admin-solo-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13.5px;
}

.admin-solo-th,
.admin-solo-td {
  text-align: left;
  padding: 10px 12px;
  border-bottom: 1px solid var(--admin-border, #dde1e7);
}

.admin-solo-th {
  font-size: 11.5px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--admin-text-dim, #667085);
}

.admin-solo-badge.is-builtin {
  background: var(--app-violet-bg, rgba(99, 102, 241, 0.14));
  color: var(--app-violet-ink, #5b21b6);
  border: 1px solid color-mix(in srgb, var(--app-violet-ink, #5b21b6) 24%, transparent);
}

.admin-solo-board-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 14px;
}

.admin-solo-board-tab {
  min-height: 36px;
  padding: 6px 12px;
  border-radius: 999px;
  border: 1px solid var(--admin-border, #dde1e7);
  background: var(--admin-surface, #ffffff);
  color: var(--admin-text-dim, #475467);
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.admin-solo-board-tab:hover {
  background: var(--admin-surface-hover, #e3eaf7);
}

.admin-solo-board-tab:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.admin-solo-board-tab.is-active {
  background: var(--admin-primary-soft, #eef4ff);
  border-color: var(--admin-primary-border, rgba(37, 99, 235, 0.36));
  color: var(--admin-primary, #2563eb);
}

@media (max-width: 640px) {
  .admin-solo-toggle {
    min-height: 40px;
  }
}
</style>
