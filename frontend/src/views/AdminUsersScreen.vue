<template>
  <AdminLayout :breadcrumbs="breadcrumbs">
    <div class="access-page">
      <main class="users-content">
        <section v-if="pendingRequests.length || requestsError" class="requests-section">
          <div class="section-head">
            <h2 class="section-title">
              {{ $t('access_request.owner_queue_title') }}
              <span v-if="pendingRequests.length" class="queue-count">{{ pendingRequests.length }}</span>
            </h2>
          </div>

          <div v-if="requestsError" class="error-msg" role="alert">
            <span>{{ requestsError }}</span>
            <button type="button" class="retry-btn" :disabled="requestsLoading" @click="loadRequests">
              {{ $t('auth.retry') }}
            </button>
          </div>

          <ul v-if="pendingRequests.length" class="requests-list">
            <li v-for="req in pendingRequests" :key="req.id" class="request-row">
              <div class="request-info">
                <div class="request-header">
                  <strong class="user-name">{{ req.userName || req.userEmail || req.userId }}</strong>
                  <span v-if="req.userName && req.userEmail && req.userEmail !== req.userName" class="user-email">{{ req.userEmail }}</span>
                  <span v-if="req.organization" class="org-pill">{{ req.organization }}</span>
                </div>
                <p class="request-message">{{ req.message }}</p>
                <span class="request-date">{{ formatRequestDate(req.createdAt) }}</span>
              </div>

              <div class="request-controls">
                <input
                  v-model="reviewNotes[req.id]"
                  type="text"
                  maxlength="500"
                  class="review-note-input"
                  :placeholder="$t('access_request.review_note_placeholder')"
                  :aria-label="$t('access_request.review_note_placeholder')"
                  :disabled="Boolean(decidingIds[req.id])"
                />
                <div class="request-buttons">
                  <button
                    type="button"
                    class="primary approve-request-btn"
                    :disabled="Boolean(decidingIds[req.id])"
                    @click="handleDecision(req, 'approved')"
                  >{{ $t('access_request.approve_admin_btn') }}</button>
                  <button
                    type="button"
                    class="danger deny-request-btn"
                    :disabled="Boolean(decidingIds[req.id])"
                    @click="handleDecision(req, 'denied')"
                  >{{ $t('access_request.deny_btn') }}</button>
                </div>
              </div>
            </li>
          </ul>
        </section>

        <h1 class="users-title">{{ $t('auth.manageUsers') }}</h1>

        <div v-if="error" class="error-msg" role="alert">
          <span>{{ error }}</span>
          <button type="button" class="retry-btn" :disabled="loading" @click="load(page)">
            {{ $t('auth.retry') }}
          </button>
        </div>

        <div v-if="loading && !users.length" class="state-card loading-state" aria-live="polite">
          <p>{{ $t('common.loading') }}</p>
        </div>

        <div v-else-if="!users.length && !error" class="state-card empty-state">
          <p class="empty-title">{{ $t('auth.noUsers') }}</p>
          <p class="empty-hint">{{ $t('auth.noUsersHint') }}</p>
        </div>

        <ul v-else-if="users.length" class="users-list" :aria-busy="isSavingAny ? 'true' : 'false'">
          <li v-for="user in users" :key="user.id" class="user-row">
            <div class="user-info">
              <strong class="user-name">{{ user.name || user.email }}</strong>
              <span v-if="user.name && user.email !== user.name" class="user-email">{{ user.email }}</span>
              <span class="user-meta">
                <span class="status-pill" :class="`status-${user.status}`">{{ statusLabel(user.status) }}</span>
                <span v-if="user.role === 'owner'" class="role-label">{{ roleLabel(user.role) }}</span>
              </span>
              <p v-if="pendingRoleChoices[user.id]" class="pending-role-hint">
                {{ $t('auth.pendingRoleHint') }}
              </p>
            </div>
            <div v-if="user.role !== 'owner'" class="user-actions">
              <select
                :id="`role-select-${user.id}`"
                class="role-select"
                :value="selectedRole(user)"
                :aria-label="$t('auth.role_selector_aria', { name: user.name || user.email })"
                :disabled="Boolean(savingIds[user.id])"
                @change="changeRole(user, $event)"
              >
                <option value="host">{{ $t('auth.roles.host') }}</option>
                <option value="admin">{{ $t('auth.roles.admin') }}</option>
              </select>
              <button
                v-if="user.status !== 'active'"
                type="button"
                class="primary approve-btn"
                :aria-label="$t('auth.approveAria', { name: user.name || user.email })"
                :disabled="Boolean(savingIds[user.id])"
                @click="changeStatus(user, 'active')"
              >{{ $t('auth.approve') }}</button>
              <button
                v-if="user.status === 'active'"
                type="button"
                class="danger disable-btn"
                :aria-label="$t('auth.disableAria', { name: user.name || user.email })"
                :disabled="Boolean(savingIds[user.id])"
                @click="changeStatus(user, 'disabled')"
              >{{ $t('auth.disable') }}</button>
            </div>
          </li>
        </ul>

        <div v-if="hasMore" class="load-more-wrap">
          <button type="button" class="load-more-btn" :disabled="loading || isSavingAny" @click="nextPage">
            {{ loading ? $t('common.loading') : $t('auth.loadMore') }}
          </button>
        </div>
      </main>
    </div>
  </AdminLayout>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  listAdminUsers,
  updateAdminUser,
  listAccessRequests,
  decideAccessRequest,
  session
} from '../session'
import { useDialog } from '../composables/useDialog'
import { useToast } from '../composables/useToast'
import AdminLayout from '../components/AdminLayout.vue'

const { t, locale } = useI18n()
const { confirm: confirmDialog } = useDialog()
const { success } = useToast()
const users = ref([])
const page = ref(0)
const hasMore = ref(false)
const error = ref('')
const savingIds = reactive({})
const loading = ref(true)
// Pending users keep their chosen role locally until they are approved.
const pendingRoleChoices = ref({})

const accessRequests = ref([])
const requestsLoading = ref(false)
const requestsError = ref('')
const decidingIds = reactive({})
const reviewNotes = reactive({})

const pendingRequests = computed(() => accessRequests.value.filter(r => r.status === 'pending'))

const isSavingAny = computed(() => Object.values(savingIds).some(Boolean))

const breadcrumbs = computed(() => [
  { label: t('admin_shell.users') }
])

const roleLabel = (role) => {
  if (!role) return ''
  const key = `auth.roles.${role}`
  const translated = t(key)
  return translated === key ? role : translated
}

const statusLabel = (status) => {
  if (!status) return ''
  const key = `auth.statuses.${status}`
  const translated = t(key)
  return translated === key ? status : translated
}

const selectedRole = (user) => pendingRoleChoices.value[user.id] || user.role || 'host'

async function load(targetPage = page.value) {
  error.value = ''
  loading.value = true
  try {
    const result = await listAdminUsers(targetPage)
    const list = Array.isArray(result?.users) ? result.users : []
    if (targetPage === 0) {
      users.value = list
    } else {
      const seen = new Set(users.value.map(u => u.id))
      users.value = [...users.value, ...list.filter(u => !seen.has(u.id))]
    }
    hasMore.value = Boolean(result?.hasMore)
    page.value = targetPage
  } catch {
    error.value = t('auth.unavailable')
  } finally {
    loading.value = false
  }
}

async function nextPage() {
  if (loading.value) return
  await load(page.value + 1)
}

function changeRole(user, event) {
  if (user.role === 'owner') return
  const role = event.target.value
  // Pending users are not active yet: remember the choice and send it with
  // the approval. Picking the original role again clears a stale choice.
  if (user.status === 'pending') {
    const next = { ...pendingRoleChoices.value }
    if (role === user.role) {
      delete next[user.id]
    } else {
      next[user.id] = role
    }
    pendingRoleChoices.value = next
    return
  }
  if (role === user.role) return
  void applyRole(user, role, event)
}

async function applyRole(user, role, event) {
  savingIds[user.id] = true
  error.value = ''
  try {
    await updateAdminUser(user.id, { role })
    user.role = role
    success(t('auth.updatedToast'))
  } catch {
    error.value = t('auth.unavailable')
    // user.role did not change, so the select binding never re-renders;
    // restore the DOM value to the user's actual role.
    if (event?.target) event.target.value = user.role
  } finally {
    savingIds[user.id] = false
  }
}

async function changeStatus(user, status) {
  if (status === 'disabled') {
    const confirmed = await confirmDialog({
      title: t('auth.disableConfirmTitle'),
      message: t('auth.disableConfirmMessage', { name: user.name || user.email }),
      confirmLabel: t('auth.disable'),
      cancelLabel: t('common.cancel'),
      destructive: true
    })
    if (!confirmed) return
  }

  savingIds[user.id] = true
  error.value = ''
  try {
    const payload = { status }
    const chosenRole = pendingRoleChoices.value[user.id]
    if (status === 'active' && user.status === 'pending' && chosenRole && chosenRole !== user.role) {
      payload.role = chosenRole
    }
    await updateAdminUser(user.id, payload)
    user.status = status
    if (payload.role) user.role = payload.role
    delete pendingRoleChoices.value[user.id]
    success(t('auth.updatedToast'))
  } catch {
    error.value = t('auth.unavailable')
  } finally {
    savingIds[user.id] = false
  }
}

function formatRequestDate(iso) {
  if (!iso) return ''
  try {
    return new Intl.DateTimeFormat(locale.value || 'en', {
      dateStyle: 'medium',
      timeStyle: 'short'
    }).format(new Date(iso))
  } catch {
    return iso
  }
}

async function loadRequests() {
  requestsError.value = ''
  requestsLoading.value = true
  try {
    const result = await listAccessRequests('pending')
    accessRequests.value = Array.isArray(result?.requests) ? result.requests : []
  } catch {
    requestsError.value = t('auth.unavailable')
  } finally {
    requestsLoading.value = false
  }
}

async function handleDecision(req, decision) {
  decidingIds[req.id] = true
  requestsError.value = ''
  try {
    await decideAccessRequest(req.id, {
      decision,
      reviewNote: (reviewNotes[req.id] || '').trim()
    })
    accessRequests.value = accessRequests.value.filter(item => item.id !== req.id)
    delete reviewNotes[req.id]
    session.pendingAccessRequests = Math.max(0, accessRequests.value.filter(item => item.status === 'pending').length)
    if (decision === 'approved') {
      const targetUser = users.value.find(u => u.id === req.userId)
      if (targetUser && targetUser.role === 'host') {
        targetUser.role = 'admin'
      }
      success(t('access_request.approved_owner_toast'))
    } else {
      success(t('access_request.denied_owner_toast'))
    }
  } catch {
    requestsError.value = t('auth.unavailable')
  } finally {
    decidingIds[req.id] = false
  }
}

onMounted(() => {
  load()
  loadRequests()
})
</script>

<style scoped>
.access-page {
  container: users-page / inline-size;
  min-height: 100%;
  padding: 24px max(16px, env(safe-area-inset-right, 0px)) max(64px, calc(48px + env(safe-area-inset-bottom, 0px))) max(16px, env(safe-area-inset-left, 0px));
  box-sizing: border-box;
  background: var(--admin-bg, #121212);
  color: var(--admin-text, white);
}

.access-page,
.access-page * {
  box-sizing: border-box;
}

.users-content {
  width: 100%;
  max-width: 1180px;
  margin: 0 auto;
}

.users-title {
  margin: 0 0 20px;
  font-size: clamp(1.35rem, 1.1rem + 1.2vw, 1.75rem);
  font-weight: 700;
  line-height: 1.2;
  text-wrap: balance;
}

.requests-section {
  margin-bottom: 28px;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.section-title {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.queue-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 22px;
  height: 22px;
  padding: 0 7px;
  border-radius: 999px;
  background: var(--admin-warning, #b45309);
  color: #ffffff;
  font-size: 0.78rem;
  font-weight: 800;
}

.requests-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.request-row {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
  border: 1px solid color-mix(in srgb, var(--admin-warning, #b45309) 35%, var(--admin-border, #333));
  border-radius: 12px;
  background: var(--admin-surface, #1E1E1E);
}

.request-info {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.request-header {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.org-pill {
  font-size: 0.78rem;
  font-weight: 650;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--admin-primary-soft, #e8f2ff);
  color: var(--admin-primary, #0969da);
}

.request-message {
  margin: 0;
  font-size: 0.94rem;
  line-height: 1.45;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.request-date {
  font-size: 0.8rem;
  color: var(--admin-text-muted, #c5c5ca);
}

.request-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.review-note-input {
  flex: 1 1 240px;
  min-block-size: 40px;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px solid var(--admin-border-strong, #4b4b50);
  background: var(--admin-surface-subtle, #252528);
  color: var(--admin-text, #f5f5f7);
  font: inherit;
  font-size: 0.9rem;
}

.request-buttons {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.error-msg,
:global(html[data-admin-appearance="true"] .access-page div.error-msg) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin: 0 0 16px;
  padding: 12px 16px;
  border-radius: 10px;
  font-size: 0.95rem;
  line-height: 1.4;
  background: var(--admin-danger-soft, rgba(248, 113, 113, 0.14));
  border: 1px solid color-mix(in srgb, var(--admin-danger, #f87171) 35%, var(--admin-border, #333));
  color: var(--admin-danger, #f87171);
}

.retry-btn {
  min-block-size: 36px;
  padding: 6px 12px;
}

.state-card {
  padding: 28px 20px;
  border-radius: 14px;
  border: 1px solid var(--admin-border, #333);
  background: var(--admin-surface, #1E1E1E);
  box-shadow: var(--admin-shadow, 0 2px 8px rgba(0, 0, 0, 0.28));
  text-align: center;
}

.state-card p {
  margin: 0;
  color: var(--admin-text-muted, #c5c5ca);
  text-wrap: pretty;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.state-card .empty-title {
  font-size: 1rem;
  font-weight: 700;
  color: var(--admin-text, #f5f5f7);
}

.state-card .empty-hint {
  max-width: 460px;
  font-size: 0.9rem;
}

.users-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.user-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px;
  padding: 16px;
  border: 1px solid var(--admin-border, #333);
  border-radius: 12px;
  background: var(--admin-surface, #1E1E1E);
}

.user-info {
  min-inline-size: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.user-name {
  font-size: 1rem;
  font-weight: 650;
  line-height: 1.3;
  overflow-wrap: break-word;
}

.user-email {
  font-size: 0.9rem;
  color: var(--admin-text-muted, #c5c5ca);
  overflow-wrap: break-word;
}

.user-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
  font-size: 0.8rem;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 999px;
  font-weight: 650;
  text-transform: capitalize;
  background: var(--admin-surface-subtle, #252528);
  color: var(--admin-text-muted, #c5c5ca);
}

.status-pill.status-active {
  background: var(--admin-success-soft, #173624);
  color: var(--admin-success, #4bd176);
}

.status-pill.status-pending {
  background: var(--admin-warning-soft, #3d3018);
  color: var(--admin-warning, #ffc15c);
}

.status-pill.status-disabled {
  background: var(--admin-danger-soft, #3b2020);
  color: var(--admin-danger, #ff6961);
}

.role-label {
  color: var(--admin-text-muted, #c5c5ca);
  font-weight: 500;
  text-transform: capitalize;
}

.pending-role-hint {
  margin: 6px 0 0;
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--admin-warning, #ffc15c);
}

.user-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.role-select {
  min-block-size: 40px;
  padding: 8px 10px;
  border-radius: 8px;
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
  border: 1px solid var(--admin-border-strong, #4b4b50);
  background: var(--admin-surface, #252528);
  color: var(--admin-text, #f5f5f7);
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.role-select:hover:not(:disabled) {
  background: var(--admin-surface-hover, #31353d);
}

.role-select:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

.role-select:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

button {
  min-block-size: 40px;
  padding: 10px 16px;
  border-radius: 8px;
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
  border: 1px solid var(--admin-border-strong, #4b4b50);
  background: var(--admin-surface, #252528);
  color: var(--admin-text, #f5f5f7);
  transition: background-color 0.2s, border-color 0.2s, opacity 0.2s;
}

button:hover:not(:disabled) {
  background: var(--admin-surface-hover, #31353d);
}

button:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}

button.primary {
  background: var(--admin-primary-solid, #0969da);
  border-color: var(--admin-primary-solid, #0969da);
  color: #ffffff;
}

button.primary:hover:not(:disabled) {
  background: var(--admin-primary-hover, #1d4ed8);
  border-color: var(--admin-primary-hover, #1d4ed8);
}

button.danger,
:global(html[data-admin-appearance="true"] .access-page button.danger) {
  background: var(--admin-danger-soft, rgba(248, 113, 113, 0.14)) !important;
  border-color: color-mix(in srgb, var(--admin-danger, #f87171) 35%, var(--admin-border, #333)) !important;
  color: var(--admin-danger, #f87171) !important;
}

button.danger:hover:not(:disabled),
:global(html[data-admin-appearance="true"] .access-page button.danger:hover:not(:disabled)) {
  border-color: var(--admin-danger, #f87171) !important;
  background: color-mix(in srgb, var(--admin-danger-soft, rgba(248, 113, 113, 0.14)) 80%, var(--admin-danger, #f87171) 12%) !important;
}

button:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.load-more-wrap {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}

@container users-page (inline-size <= 520px) {
  .user-row {
    flex-direction: column;
    align-items: stretch;
    gap: 12px;
  }

  .user-actions {
    flex-direction: column;
    align-items: stretch;
    width: 100%;
  }

  .user-actions button,
  .user-actions .role-select,
  .load-more-btn {
    width: 100%;
    min-block-size: 44px;
    margin-left: 0;
  }
}

@media (pointer: coarse) {
  .user-actions button,
  .user-actions .role-select,
  .load-more-btn {
    min-block-size: 44px;
    min-inline-size: 44px;
  }
}
</style>
