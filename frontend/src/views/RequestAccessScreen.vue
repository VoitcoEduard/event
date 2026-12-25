<template>
  <AdminLayout :breadcrumbs="breadcrumbs">
    <div class="request-access-page">
      <main class="request-access-content">
        <section class="tier-hero">
          <span class="tier-badge">{{ $t('admin_shell.pro_badge') }}</span>
          <h1 class="tier-title">{{ $t('access_request.title') }}</h1>
          <p class="tier-subtitle">{{ $t('access_request.subtitle') }}</p>

          <div class="tier-comparison">
            <div class="tier-card tier-card--current">
              <div class="tier-card-head">
                <span class="tier-pill tier-pill--included">{{ $t('access_request.current_tier_badge') }}</span>
                <h2>{{ $t('access_request.host_tier_title') }}</h2>
              </div>
              <ul class="tier-list">
                <li>{{ $t('access_request.host_feature_solo') }}</li>
                <li>{{ $t('access_request.host_feature_quick_games') }}</li>
                <li>{{ $t('access_request.host_feature_templates') }}</li>
              </ul>
              <RouterLink to="/games" class="tier-secondary-link">
                <span>{{ $t('access_request.go_to_games') }}</span>
                <AppIcon name="arrowRight" :size="15" aria-hidden="true" />
              </RouterLink>
            </div>

            <div class="tier-card tier-card--pro">
              <div class="tier-card-head">
                <span class="tier-pill tier-pill--pro">{{ $t('access_request.admin_tier_badge') }}</span>
                <h2>{{ $t('access_request.admin_tier_title') }}</h2>
              </div>
              <ul class="tier-list">
                <li>{{ $t('access_request.admin_feature_events') }}</li>
                <li>{{ $t('access_request.admin_feature_stage') }}</li>
                <li>{{ $t('access_request.admin_feature_teams') }}</li>
                <li>{{ $t('access_request.admin_feature_library') }}</li>
              </ul>
            </div>
          </div>
        </section>

        <section v-if="alreadyAdmin" class="status-card status-card--approved">
          <h2>{{ $t('access_request.already_admin_title') }}</h2>
          <p>{{ $t('access_request.already_admin_desc') }}</p>
          <RouterLink to="/admin/events" class="primary-btn">
            {{ $t('access_request.open_events') }}
          </RouterLink>
        </section>

        <section v-else-if="loading" class="status-card" aria-live="polite">
          <p>{{ $t('common.loading') }}</p>
        </section>

        <template v-else>
          <div v-if="error" class="error-msg" role="alert">
            <span>{{ error }}</span>
            <button type="button" class="secondary-btn" :disabled="busy" @click="loadCurrent">
              {{ $t('auth.retry') }}
            </button>
          </div>

          <section v-if="request && request.status === 'pending'" class="status-card status-card--pending">
            <div class="status-head">
              <span class="status-pill status-pending">{{ $t('access_request.status_pending') }}</span>
              <span v-if="request.createdAt" class="status-date">{{ formatDate(request.createdAt) }}</span>
            </div>
            <h2>{{ $t('access_request.pending_title') }}</h2>
            <p class="status-desc">{{ $t('access_request.pending_desc') }}</p>

            <dl class="submitted-details">
              <div v-if="request.organization">
                <dt>{{ $t('access_request.org_label') }}</dt>
                <dd>{{ request.organization }}</dd>
              </div>
              <div>
                <dt>{{ $t('access_request.message_label') }}</dt>
                <dd class="submitted-message">{{ request.message }}</dd>
              </div>
            </dl>

            <div class="status-actions">
              <button type="button" class="primary-btn" :disabled="busy" @click="checkStatus">
                {{ $t('access_request.check_status') }}
              </button>
              <button type="button" class="danger-btn" :disabled="busy" @click="handleWithdraw">
                {{ $t('access_request.withdraw_btn') }}
              </button>
            </div>
          </section>

          <template v-else>
            <section v-if="request && request.status === 'denied'" class="status-card status-card--denied">
              <div class="status-head">
                <span class="status-pill status-denied">{{ $t('access_request.status_denied') }}</span>
                <span v-if="request.reviewedAt" class="status-date">{{ formatDate(request.reviewedAt) }}</span>
              </div>
              <h2>{{ $t('access_request.denied_title') }}</h2>
              <p v-if="request.reviewNote" class="review-note">
                <strong>{{ $t('access_request.review_note_label') }}:</strong> {{ request.reviewNote }}
              </p>
              <p class="status-desc">{{ $t('access_request.denied_desc') }}</p>
            </section>

            <form class="request-form" novalidate @submit.prevent="handleSubmit">
              <h2 class="form-title">{{ $t('access_request.form_title') }}</h2>
              <p class="form-desc">{{ $t('access_request.form_desc') }}</p>

              <div class="field-group">
                <label for="access-request-org">{{ $t('access_request.org_label') }}</label>
                <input
                  id="access-request-org"
                  v-model="organization"
                  type="text"
                  maxlength="200"
                  :placeholder="$t('access_request.org_placeholder')"
                  :disabled="busy"
                />
              </div>

              <div class="field-group">
                <label for="access-request-message">
                  {{ $t('access_request.message_label') }}
                  <span class="required-mark" aria-hidden="true">*</span>
                </label>
                <textarea
                  id="access-request-message"
                  v-model="message"
                  rows="4"
                  maxlength="1000"
                  :placeholder="$t('access_request.message_placeholder')"
                  :aria-invalid="messageError ? 'true' : undefined"
                  :disabled="busy"
                  @input="messageError = ''"
                ></textarea>
                <div class="field-meta">
                  <span v-if="messageError" class="field-error" role="alert">{{ messageError }}</span>
                  <span class="char-count">{{ message.trim().length }} / 1000</span>
                </div>
              </div>

              <div class="form-actions">
                <button type="submit" class="primary-btn" :disabled="busy">
                  {{ busy ? $t('access_request.submitting') : $t('access_request.submit_btn') }}
                </button>
              </div>
            </form>
          </template>
        </template>
      </main>
    </div>
  </AdminLayout>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AdminLayout from '../components/AdminLayout.vue'
import AppIcon from '../components/AppIcon.vue'
import { useToast } from '../composables/useToast'
import {
  session,
  isAdminOrAbove,
  loadSession,
  getMyAccessRequest,
  submitAccessRequest,
  withdrawAccessRequest
} from '../session.js'

const { t, locale } = useI18n()
const router = useRouter()
const { success } = useToast()

const request = ref(null)
const loading = ref(true)
const busy = ref(false)
const error = ref('')
const organization = ref('')
const message = ref('')
const messageError = ref('')

const alreadyAdmin = computed(() => isAdminOrAbove(session.user))

const breadcrumbs = computed(() => [
  { label: t('access_request.breadcrumb') }
])

function formatDate(iso) {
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

async function loadCurrent() {
  if (alreadyAdmin.value) {
    loading.value = false
    return
  }
  error.value = ''
  loading.value = true
  try {
    request.value = await getMyAccessRequest()
  } catch {
    error.value = t('auth.unavailable')
  } finally {
    loading.value = false
  }
}

async function handleSubmit() {
  const trimmedMsg = message.value.trim()
  if (!trimmedMsg) {
    messageError.value = t('access_request.message_required')
    return
  }
  busy.value = true
  error.value = ''
  try {
    request.value = await submitAccessRequest({
      organization: organization.value.trim(),
      message: trimmedMsg
    })
    organization.value = ''
    message.value = ''
    success(t('access_request.submitted_toast'))
  } catch (err) {
    if (err?.status === 429) {
      error.value = t('access_request.rate_limited')
    } else if (err?.status === 409) {
      await loadCurrent()
    } else {
      error.value = t('auth.unavailable')
    }
  } finally {
    busy.value = false
  }
}

async function handleWithdraw() {
  busy.value = true
  error.value = ''
  try {
    await withdrawAccessRequest()
    request.value = null
    success(t('access_request.withdrawn_toast'))
  } catch {
    error.value = t('auth.unavailable')
  } finally {
    busy.value = false
  }
}

async function checkStatus() {
  busy.value = true
  error.value = ''
  try {
    const user = await loadSession(true)
    if (isAdminOrAbove(user)) {
      success(t('access_request.approved_toast'))
      await router.push('/admin/events')
      return
    }
    request.value = await getMyAccessRequest()
  } catch {
    error.value = t('auth.unavailable')
  } finally {
    busy.value = false
  }
}

onMounted(loadCurrent)
</script>

<style scoped>
.request-access-page {
  min-height: 100%;
  padding: 24px max(16px, env(safe-area-inset-right, 0px)) max(64px, calc(48px + env(safe-area-inset-bottom, 0px))) max(16px, env(safe-area-inset-left, 0px));
  box-sizing: border-box;
  background: var(--admin-bg, #f5f6f8);
  color: var(--admin-text, #101828);
}

.request-access-content {
  width: 100%;
  max-width: 920px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.tier-hero {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.tier-badge {
  align-self: flex-start;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--admin-primary-soft, #e8f2ff);
  color: var(--admin-primary, #0969da);
  border: 1px solid color-mix(in srgb, var(--admin-primary, #0969da) 30%, transparent);
}

.tier-title {
  margin: 0;
  font-size: clamp(1.4rem, 1.1rem + 1.3vw, 1.85rem);
  font-weight: 800;
  line-height: 1.2;
}

.tier-subtitle {
  margin: 0;
  color: var(--admin-text-muted, #475467);
  font-size: 0.98rem;
  line-height: 1.5;
  max-width: 68ch;
}

.tier-comparison {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  margin-top: 6px;
}

.tier-card {
  padding: 18px;
  border-radius: 14px;
  border: 1px solid var(--admin-border, #dde1e7);
  background: var(--admin-surface, #ffffff);
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.tier-card--pro {
  border-color: color-mix(in srgb, var(--admin-primary, #0969da) 35%, var(--admin-border, #dde1e7));
}

.tier-card-head {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.tier-card-head h2 {
  margin: 0;
  font-size: 1.05rem;
  font-weight: 750;
}

.tier-pill {
  align-self: flex-start;
  font-size: 11px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 999px;
}

.tier-pill--included {
  background: var(--admin-success-soft, #dcfce7);
  color: var(--admin-success, #166534);
}

.tier-pill--pro {
  background: var(--admin-primary-soft, #e8f2ff);
  color: var(--admin-primary, #0969da);
}

.tier-list {
  margin: 0;
  padding-left: 18px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  color: var(--admin-text-muted, #475467);
  font-size: 0.92rem;
  line-height: 1.45;
}

.tier-secondary-link {
  margin-top: auto;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--admin-primary, #0969da);
  font-size: 0.9rem;
  font-weight: 700;
  text-decoration: none;
}

.tier-secondary-link:hover {
  text-decoration: underline;
}

.status-card,
.request-form {
  padding: 22px;
  border-radius: 14px;
  border: 1px solid var(--admin-border, #dde1e7);
  background: var(--admin-surface, #ffffff);
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.status-card--pending {
  border-color: color-mix(in srgb, var(--admin-warning, #b45309) 40%, var(--admin-border, #dde1e7));
}

.status-card--denied {
  border-color: color-mix(in srgb, var(--admin-danger, #dc2626) 35%, var(--admin-border, #dde1e7));
}

.status-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 0.8rem;
  font-weight: 700;
}

.status-pending {
  background: var(--admin-warning-soft, #fef3c7);
  color: var(--admin-warning, #92400e);
}

.status-denied {
  background: var(--admin-danger-soft, rgba(248, 113, 113, 0.14));
  color: var(--admin-danger, #dc2626);
}

.status-date {
  font-size: 0.82rem;
  color: var(--admin-text-muted, #667085);
}

.status-card h2,
.form-title {
  margin: 0;
  font-size: 1.15rem;
  font-weight: 750;
}

.status-desc,
.form-desc {
  margin: 0;
  color: var(--admin-text-muted, #475467);
  font-size: 0.94rem;
  line-height: 1.5;
}

.review-note {
  margin: 0;
  padding: 10px 14px;
  border-radius: 10px;
  background: var(--admin-surface-subtle, #f8f9fb);
  border: 1px solid var(--admin-border, #dde1e7);
  font-size: 0.92rem;
  line-height: 1.45;
}

.submitted-details {
  margin: 0;
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--admin-surface-subtle, #f8f9fb);
  border: 1px solid var(--admin-border, #dde1e7);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.submitted-details dt {
  font-size: 0.78rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--admin-text-muted, #667085);
  margin-bottom: 2px;
}

.submitted-details dd {
  margin: 0;
  font-size: 0.94rem;
  line-height: 1.45;
}

.submitted-message {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.field-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-group label {
  font-size: 0.85rem;
  font-weight: 700;
  color: var(--admin-text, #101828);
}

.required-mark {
  color: var(--admin-danger, #dc2626);
}

.field-group input,
.field-group textarea {
  width: 100%;
  box-sizing: border-box;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--admin-border-strong, #c8ced8);
  background: var(--admin-surface-subtle, #f8f9fb);
  color: var(--admin-text, #101828);
  font: inherit;
  font-size: 0.95rem;
}

.field-group textarea {
  resize: vertical;
  min-height: 108px;
}

.field-group input:focus,
.field-group textarea:focus {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 1px;
}

.field-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  font-size: 0.82rem;
}

.field-error {
  color: var(--admin-danger, #dc2626);
  font-weight: 600;
}

.char-count {
  margin-left: auto;
  color: var(--admin-text-muted, #667085);
}

.status-actions,
.form-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.primary-btn,
.secondary-btn,
.danger-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-block-size: 42px;
  padding: 10px 18px;
  border-radius: 10px;
  font: inherit;
  font-size: 0.94rem;
  font-weight: 700;
  text-decoration: none;
  cursor: pointer;
  border: 1px solid transparent;
}

.primary-btn {
  background: var(--admin-primary-solid, #0969da);
  color: #ffffff;
}

.primary-btn:hover:not(:disabled) {
  background: var(--admin-primary-hover, #1d4ed8);
}

.secondary-btn {
  background: var(--admin-surface-subtle, #f8f9fb);
  border-color: var(--admin-border-strong, #c8ced8);
  color: var(--admin-text, #101828);
}

.danger-btn {
  background: var(--admin-danger-soft, rgba(248, 113, 113, 0.14));
  border-color: color-mix(in srgb, var(--admin-danger, #dc2626) 35%, transparent);
  color: var(--admin-danger, #dc2626);
}

button:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.error-msg {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 12px 16px;
  border-radius: 10px;
  background: var(--admin-danger-soft, rgba(248, 113, 113, 0.14));
  border: 1px solid color-mix(in srgb, var(--admin-danger, #dc2626) 35%, transparent);
  color: var(--admin-danger, #dc2626);
  font-size: 0.92rem;
}

@media (max-width: 720px) {
  .tier-comparison {
    grid-template-columns: 1fr;
  }
}
</style>
