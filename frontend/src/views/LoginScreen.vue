<template>
  <div class="login-page">
    <div class="login-utility-strip">
      <RouterLink to="/" class="login-home-link">
        <AppIcon name="arrowLeft" :size="16" aria-hidden="true" />
        <span>{{ $t('solo.hub.home_link') }}</span>
      </RouterLink>

      <div class="login-utility-right">
        <AdminThemeToggle variant="inline" />

        <div class="language-switcher">
          <select :value="$i18n.locale" :aria-label="$t('library.language_label')" @change="changeLanguage">
            <option value="en">English</option>
            <option value="ru">Русский</option>
            <option value="ro">Română</option>
          </select>
          <AppIcon name="chevronDown" :size="14" class="utility-chevron" aria-hidden="true" />
        </div>
      </div>
    </div>
    <main class="login-card">
      <div class="login-logo">
        <img src="/brand-mark.svg" width="48" height="48" :alt="$t('admin_shell.brand')" />
      </div>
      <h1 class="login-title">{{ $t('login.title') }}</h1>
      <p class="login-subtitle">{{ mode === 'google' ? $t('auth.googleSubtitle') : $t('login.subtitle') }}</p>
      <p v-if="error" class="error-msg" role="alert">{{ error }}</p>

      <a v-if="mode === 'google'" class="login-btn" href="/auth/google/start">{{ $t('auth.googleSignIn') }}</a>
      <form v-else-if="mode === 'dev'" @submit.prevent="handleLogin" class="login-form">
        <div class="input-group">
          <label for="password">{{ $t('login.password_label') }}</label>
          <div class="password-field">
            <input
              id="password"
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              :placeholder="$t('login.password_placeholder')"
              autocomplete="current-password"
              :disabled="loading"
            />
            <button
              type="button"
              class="toggle-pw"
              @click="showPassword = !showPassword"
              :aria-label="showPassword ? $t('login.hide_password') : $t('login.show_password')"
              :aria-pressed="showPassword"
            >
              <AppIcon :name="showPassword ? 'eyeOff' : 'eye'" :size="18" aria-hidden="true" />
            </button>
          </div>
        </div>

        <div class="input-group">
          <label for="dev-role">{{ $t('login.dev_role_label') }}</label>
          <div class="role-select-wrap">
            <select id="dev-role" v-model="devRole" :disabled="loading">
              <option value="owner">{{ $t('auth.roles.owner') }}</option>
              <option value="admin">{{ $t('auth.roles.admin') }}</option>
              <option value="host">{{ $t('auth.roles.host') }}</option>
            </select>
            <AppIcon name="chevronDown" :size="16" class="role-chevron" aria-hidden="true" />
          </div>
        </div>

        <button type="submit" class="login-btn" :class="{ 'is-loading': loading }" :disabled="loading || !password">
          <span v-if="loading" class="spinner" aria-hidden="true"></span>
          <span>{{ $t('login.signin_btn') }}</span>
        </button>
      </form>
      <p v-if="!mode && !error" class="loading-msg">{{ $t('auth.loading') }}</p>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { setLocale } from '../locale.js'
import { API_BASE_URL } from '../utils/index.js'
import { safeLocalRemove, safeLocalSet } from '../utils/storage.js'
import { loadAuthMode, loadSession } from '../session.js'
import AppIcon from '../components/AppIcon.vue'
import AdminThemeToggle from '../components/AdminThemeToggle.vue'

const { t, locale } = useI18n()
const router = useRouter()
const password = ref('')
const devRole = ref('owner')
const error = ref('')
const loading = ref(false)
const showPassword = ref(false)
const mode = ref(null)

onMounted(async () => {
	safeLocalRemove('adminToken')
	if (new URLSearchParams(window.location.search).get('error') === 'disabled') error.value = t('auth.disabled')
	if (new URLSearchParams(window.location.search).get('error') === 'cancelled') error.value = t('auth.cancelled')
	try { mode.value = await loadAuthMode() } catch { error.value = t('login.errors.failed') }
})

const changeLanguage = (event) => {
  setLocale(event?.target?.value || locale.value)
}

async function handleLogin() {
  error.value = ''
  loading.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/auth/dev/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ password: password.value, role: devRole.value })
    })
    if (!res.ok) {
      error.value = t('login.errors.incorrect')
      return
    }
		await loadSession(true)
    router.push('/games')
  } catch (e) {
    error.value = t('login.errors.failed')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: max(72px, calc(60px + env(safe-area-inset-top, 0px)))
           max(16px, env(safe-area-inset-right, 0px))
           max(84px, calc(76px + env(safe-area-inset-bottom, 0px)))
           max(16px, env(safe-area-inset-left, 0px));
  box-sizing: border-box;
  background: var(--app-hero-bg);
  font-family: var(--app-font);
  position: relative;
}

.login-utility-strip {
  position: absolute;
  top: max(16px, env(safe-area-inset-top, 0px));
  right: max(16px, env(safe-area-inset-right, 0px));
  left: max(16px, env(safe-area-inset-left, 0px));
  max-width: 1040px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.login-home-link {
  height: 36px;
  padding: 0 12px;
  border-radius: 10px;
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  text-decoration: none;
  font-size: 13px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
  transition: border-color 0.16s, background-color 0.16s;
}

.login-home-link:hover {
  border-color: var(--app-accent-border);
  background: var(--admin-surface-subtle, var(--app-surface));
}

.login-utility-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.login-utility-right :deep(.admin-theme-control) {
  height: 36px;
  padding: 3px;
  border-radius: 10px;
  border-color: var(--admin-border-strong, var(--app-border-strong));
}

.login-utility-right :deep(.admin-theme-option) {
  height: 28px;
  min-height: 0;
  padding: 0 10px;
  border-radius: 7px;
  font-size: 13px;
}

.language-switcher {
  position: relative;
  display: inline-flex;
  align-items: center;
}

.language-switcher select {
  appearance: none;
  -webkit-appearance: none;
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  height: 36px;
  padding: 0 28px 0 12px;
  border-radius: 10px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  outline: none;
  transition: border-color 0.16s;
}

.utility-chevron {
  position: absolute;
  right: 9px;
  color: var(--admin-text-muted, var(--app-muted));
  pointer-events: none;
}

.language-switcher select:hover,
.language-switcher select:focus-visible,
.login-home-link:focus-visible {
  border-color: var(--app-accent);
  outline: 2px solid color-mix(in srgb, var(--app-accent) 45%, transparent);
  outline-offset: 2px;
}

.login-card {
  background: var(--admin-surface, var(--app-card));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: 10px;
  padding: clamp(24px, 6vw, 40px) clamp(20px, 5vw, 32px);
  width: 100%;
  max-width: 400px;
  box-sizing: border-box;
  box-shadow: var(--app-shadow-lift);
  animation: fadeUp 0.3s ease;
}

@keyframes fadeUp {
  from { opacity: 0; transform: translateY(20px); }
  to   { opacity: 1; transform: translateY(0); }
}

.login-logo {
  display: flex;
  justify-content: center;
  margin-bottom: 24px;
}

.login-title {
  color: var(--admin-text, var(--app-ink));
  font-size: 1.6rem;
  font-weight: 800;
  text-align: center;
  margin: 0 0 8px;
  letter-spacing: -0.025em;
  text-wrap: balance;
}

.login-subtitle {
  color: var(--admin-text-muted, var(--app-muted));
  text-align: center;
  font-size: 0.92rem;
  margin: 0 0 26px;
  line-height: 1.45;
  text-wrap: pretty;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.input-group {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.input-group label {
  color: var(--admin-text-muted, var(--app-muted));
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.password-field,
.role-select-wrap {
  position: relative;
  width: 100%;
}

.input-group input,
.input-group select {
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: 10px;
  color: var(--admin-text, var(--app-ink));
  font-size: 0.98rem;
  height: 48px;
  outline: none;
  transition: border-color 0.18s, background-color 0.18s, box-shadow 0.18s;
  width: 100%;
  box-sizing: border-box;
}

.input-group input {
  padding: 0 46px 0 14px;
}

.input-group select {
  appearance: none;
  -webkit-appearance: none;
  padding: 0 40px 0 14px;
  cursor: pointer;
}

.role-chevron {
  position: absolute;
  right: 14px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--admin-text-muted, var(--app-muted));
  pointer-events: none;
}

.input-group input:focus,
.input-group select:focus {
  border-color: var(--app-accent);
  background: var(--app-input-focus);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 20%, transparent);
}

.input-group input::placeholder {
  color: var(--app-placeholder);
}

.input-group select:disabled,
.input-group input:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.toggle-pw {
  position: absolute;
  right: 5px;
  top: 50%;
  transform: translateY(-50%);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 38px;
  height: 38px;
  background: transparent;
  border: none;
  border-radius: 8px;
  color: var(--admin-text-muted, var(--app-muted));
  cursor: pointer;
  padding: 0;
  line-height: 1;
  transition: color 0.16s, background-color 0.16s;
}

.toggle-pw:hover {
  color: var(--admin-text, var(--app-ink));
}

.toggle-pw:focus-visible {
  outline: 2px solid var(--app-accent);
  outline-offset: 1px;
}

:global(html[data-admin-appearance="true"] .login-page .toggle-pw) {
  background: transparent !important;
  border-color: transparent !important;
  color: var(--admin-text-muted) !important;
}

:global(html[data-admin-appearance="true"] .login-page .toggle-pw:hover) {
  color: var(--admin-text) !important;
}

.error-msg,
:global(html[data-admin-appearance="true"] .login-page p.error-msg) {
  color: var(--admin-danger, #f87171);
  font-size: 0.85rem;
  line-height: 1.4;
  margin: 0 0 16px;
  padding: 10px 14px;
  background: var(--admin-danger-soft, rgba(248, 113, 113, 0.1));
  border: 1px solid color-mix(in srgb, var(--admin-danger, #f87171) 30%, transparent);
  border-radius: 8px;
}

.loading-msg {
  text-align: center;
  margin: 0;
  font-size: 0.95rem;
}

.login-btn {
  width: 100%;
  height: 48px;
  box-sizing: border-box;
  background: #2563eb;
  border: 1px solid transparent;
  border-radius: 10px;
  color: #ffffff;
  text-decoration: none;
  text-align: center;
  justify-content: center;
  cursor: pointer;
  font-size: 1rem;
  font-weight: 700;
  padding: 0 16px;
  transition: background-color 0.16s, transform 0.15s, border-color 0.16s, color 0.16s;
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
}

.login-btn:hover:not(:disabled) {
  background: #1d4ed8;
  transform: translateY(-1px);
}

.login-btn:focus-visible {
  outline: 2px solid var(--app-accent);
  outline-offset: 2px;
}

.login-btn:disabled:not(.is-loading) {
  background: var(--admin-surface-subtle, var(--app-surface));
  border-color: var(--admin-border-strong, var(--app-border-strong));
  color: var(--admin-text-muted, var(--app-muted));
  cursor: not-allowed;
}

.login-btn.is-loading {
  opacity: 0.88;
  cursor: wait;
}

.spinner {
  width: 18px;
  height: 18px;
  border: 2px solid rgba(255,255,255,0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
  display: inline-block;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 768px), (pointer: coarse) {
  .login-page {
    padding-top: max(68px, calc(56px + env(safe-area-inset-top, 0px)));
    padding-bottom: max(32px, env(safe-area-inset-bottom, 0px));
  }

  .login-utility-right :deep(.admin-theme-option) {
    min-block-size: 0;
    height: 28px;
    padding: 0 8px;
  }

  .login-utility-right :deep(.admin-theme-option span) {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    white-space: nowrap;
  }

  .toggle-pw {
    width: 40px;
    height: 40px;
    right: 4px;
  }
}
</style>
