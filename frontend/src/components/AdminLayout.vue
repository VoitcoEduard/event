<template>
  <div class="admin-layout">
    <header class="admin-topbar">
      <div class="admin-topbar-inner">
        <div class="admin-topbar-start">
          <RouterLink to="/games" class="admin-brand" @click="mobileMenuOpen = false">
            <AppIcon name="quiz" :size="18" aria-hidden="true" />
            <span class="admin-brand-text">{{ $t('admin_shell.brand') }}</span>
          </RouterLink>
          <button
            type="button"
            class="admin-menu-toggle"
            :aria-expanded="mobileMenuOpen ? 'true' : 'false'"
            aria-controls="admin-shell-nav-panel"
            :aria-label="mobileMenuOpen ? $t('admin_shell.menu_close') : $t('admin_shell.menu_open')"
            @click="mobileMenuOpen = !mobileMenuOpen"
          >
            <AppIcon :name="mobileMenuOpen ? 'close' : 'menu'" :size="20" aria-hidden="true" />
          </button>
        </div>

        <div
          id="admin-shell-nav-panel"
          class="admin-topbar-collapse"
          :class="{ 'is-open': mobileMenuOpen }"
        >
          <nav class="admin-primary-nav" :aria-label="$t('admin_shell.nav_label')">
            <RouterLink
              to="/games"
              class="admin-nav-link" @click="mobileMenuOpen = false"
              :class="{ active: isGamesActive }"
              :aria-current="isGamesActive ? 'page' : undefined"
            >
              {{ $t('admin_shell.games') }}
            </RouterLink>
            <RouterLink
              :to="canManageContent ? '/admin/events' : '/request-access'"
              class="admin-nav-link admin-nav-link--pro" @click="mobileMenuOpen = false"
              :class="{ active: isEventsActive }"
              :aria-current="isEventsActive ? 'page' : undefined"
            >
              <span>{{ $t('admin_shell.events') }}</span>
              <span class="admin-pro-pill">{{ $t('admin_shell.pro_badge') }}</span>
            </RouterLink>
            <RouterLink
              v-if="canManageContent"
              to="/admin/library/quizzes"
              class="admin-nav-link" @click="mobileMenuOpen = false"
              :class="{ active: isLibraryActive }"
              :aria-current="isLibraryActive ? 'page' : undefined"
            >
              {{ $t('admin_shell.library') }}
            </RouterLink>
            <RouterLink
              v-if="canManageContent"
              to="/admin/solo"
              class="admin-nav-link" @click="mobileMenuOpen = false"
              :class="{ active: isSoloActive }"
              :aria-current="isSoloActive ? 'page' : undefined"
            >
              {{ $t('admin_shell.solo') }}
            </RouterLink>
            <RouterLink
              v-if="canManageContent"
              to="/admin/benchmark"
              class="admin-nav-link" @click="mobileMenuOpen = false"
              :class="{ active: isBenchmarkActive }"
              :aria-current="isBenchmarkActive ? 'page' : undefined"
            >
              {{ $t('admin_shell.benchmark') }}
            </RouterLink>
            <RouterLink
              v-if="isOwner(session.user)"
              to="/admin/users"
              class="admin-nav-link admin-nav-link--users" @click="mobileMenuOpen = false"
              :class="{ active: isUsersActive }"
              :aria-current="isUsersActive ? 'page' : undefined"
            >
              <span>{{ $t('admin_shell.users') }}</span>
              <span
                v-if="session.pendingAccessRequests > 0"
                class="admin-nav-count"
                :aria-label="$t('access_request.pending_badge_aria', { count: session.pendingAccessRequests })"
              >{{ session.pendingAccessRequests }}</span>
            </RouterLink>
          </nav>

          <div class="admin-utility-cluster">
            <span
              v-if="session.user?.role"
              class="admin-role-badge"
              :class="`role-${session.user.role}`"
            >{{ roleLabel(session.user.role) }}</span>
            <select
              :value="locale"
              class="admin-lang-select"
              :aria-label="$t('library.language_label')"
              @change="handleLanguageChange"
            >
              <option value="en">English</option>
              <option value="ru">Русский</option>
              <option value="ro">Română</option>
            </select>

            <AdminThemeToggle variant="inline" />

            <button
              type="button"
              class="admin-signout-btn"
              :disabled="signingOut"
              @click="handleSignOut"
            >
              <AppIcon name="logOut" :size="16" aria-hidden="true" />
              <span>{{ $t('auth.signOut') }}</span>
            </button>
          </div>
        </div>
      </div>

      <div v-if="hasSecondaryBar" class="admin-subbar" :class="{ 'is-hidden-mobile': mobileMenuOpen }">
        <div class="admin-subbar-inner">
          <nav
            v-if="breadcrumbs.length"
            class="admin-breadcrumbs"
            :aria-label="$t('admin_shell.breadcrumb_label')"
          >
            <ol class="admin-breadcrumb-list">
              <li
                v-for="(crumb, index) in breadcrumbs"
                :key="`${crumb.label}-${index}`"
                class="admin-breadcrumb-item"
              >
                <AppIcon
                  v-if="index > 0"
                  name="chevronRight"
                  :size="14"
                  class="admin-breadcrumb-sep"
                  aria-hidden="true"
                />
                <RouterLink
                  v-if="crumb.to"
                  :to="crumb.to"
                  class="admin-breadcrumb-link"
                >
                  {{ crumb.label }}
                </RouterLink>
                <span
                  v-else
                  class="admin-breadcrumb-current"
                  :aria-current="index === breadcrumbs.length - 1 ? 'page' : undefined"
                >
                  {{ crumb.label }}
                </span>
              </li>
            </ol>
          </nav>

          <div v-if="$slots.actions || showTimerPanel" class="admin-subbar-actions">
            <EventTimerFloatingPanel v-if="showTimerPanel" :event-id="timerEventId" />
            <slot name="actions" />
          </div>
        </div>
      </div>
    </header>

    <div class="admin-layout-content">
      <slot />
    </div>
  </div>
</template>

<script setup>
import { computed, ref, useSlots, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { setLocale } from '../locale.js'
import AppIcon from './AppIcon.vue'
import AdminThemeToggle from './AdminThemeToggle.vue'
import EventTimerFloatingPanel from './EventTimerFloatingPanel.vue'
import { session, signOut, isAdminOrAbove, isOwner } from '../session.js'
import { safeLocalSet } from '../utils/storage.js'
import {
  confirmActiveUnsavedChanges,
  runBypassingUnsavedGuard
} from '../composables/useUnsavedChanges.js'

const props = defineProps({
  breadcrumbs: {
    type: Array,
    default: () => []
  }
})

const slots = useSlots()
const route = useRoute()
const router = useRouter()
const { locale, t } = useI18n()

const mobileMenuOpen = ref(false)
const signingOut = ref(false)

const currentPath = computed(() => route?.path || '')

const isGamesActive = computed(() => {
  const path = currentPath.value
  return path === '/games' || path.startsWith('/games/')
})

const isEventsActive = computed(() => {
  const path = currentPath.value
  return path === '/admin' || path.startsWith('/admin/events') || path.startsWith('/admin/event/') || path === '/request-access'
})

const isLibraryActive = computed(() => {
  const path = currentPath.value
  return path.startsWith('/admin/library') || path.startsWith('/quiz/library') || path.startsWith('/data/library')
})

const isSoloActive = computed(() => currentPath.value.startsWith('/admin/solo'))

const isBenchmarkActive = computed(() => currentPath.value.startsWith('/admin/benchmark'))

const isUsersActive = computed(() => currentPath.value.startsWith('/admin/users'))

// Library and Solo manage global content; hosts only operate live events.
const canManageContent = computed(() => isAdminOrAbove(session.user))

const roleLabel = (role) => {
  const key = `auth.roles.${role}`
  const translated = t(key)
  return translated === key ? role : translated
}

const TIMER_PANEL_ROUTES = new Set(['admin-event-details', 'admin-screen-manager'])
const timerEventId = computed(() => String(route?.params?.eventId || ''))
const showTimerPanel = computed(() => TIMER_PANEL_ROUTES.has(route?.name) && Boolean(timerEventId.value))

const hasSecondaryBar = computed(() => props.breadcrumbs.length > 0 || Boolean(slots.actions) || showTimerPanel.value)

watch(
  () => route?.fullPath,
  () => {
    mobileMenuOpen.value = false
  }
)

function handleLanguageChange(event) {
  setLocale(event?.target?.value || locale.value)
}

async function handleSignOut() {
  if (signingOut.value) return
  signingOut.value = true
  try {
    const allowed = await confirmActiveUnsavedChanges()
    if (!allowed) return
    await signOut()
    await runBypassingUnsavedGuard(() => router.push('/login'))
  } catch {
  } finally {
    signingOut.value = false
  }
}
</script>

<style scoped>
.admin-layout {
  min-height: 100vh;
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
  background: var(--admin-bg, #f5f6f8);
  color: var(--admin-text, #101828);
}

.admin-topbar {
  position: sticky;
  top: 0;
  z-index: 400;
  background: var(--admin-surface, #ffffff);
  border-bottom: 1px solid var(--admin-border, #dde1e7);
  padding-top: env(safe-area-inset-top, 0px);
}

.admin-topbar-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 60px;
  padding: 8px clamp(16px, 3vw, 32px);
  box-sizing: border-box;
  max-width: 1280px;
  width: 100%;
  margin: 0 auto;
}

.admin-topbar-start {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-shrink: 0;
}

.admin-brand {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 40px;
  padding: 4px 8px 4px 2px;
  color: var(--admin-text, var(--app-ink));
  font-size: 16.5px;
  font-weight: 800;
  letter-spacing: -0.03em;
  text-decoration: none;
  border-radius: 8px;
}

.admin-brand:hover {
  color: var(--admin-primary, #0969da);
}

.admin-menu-toggle {
  display: none;
  align-items: center;
  justify-content: center;
  min-width: 44px;
  min-height: 44px;
  padding: 0;
  border: 1px solid var(--admin-border-strong, #c8ced8);
  border-radius: 8px;
  background: var(--admin-surface, #ffffff);
  color: var(--admin-text, #101828);
  cursor: pointer;
}

.admin-topbar-collapse {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex: 1;
  min-width: 0;
}

.admin-primary-nav {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
  min-width: 0;
}

.admin-nav-link {
  display: inline-flex;
  align-items: center;
  min-height: 36px;
  padding: 6px 10px;
  border-radius: 8px;
  color: var(--admin-text-muted, var(--app-muted));
  font-size: 13.5px;
  font-weight: 700;
  text-decoration: none;
  white-space: nowrap;
  transition: background-color 0.15s, color 0.15s;
}

.admin-nav-link:hover {
  background: var(--admin-surface-hover, #eef2f7);
  color: var(--admin-text, #101828);
}

.admin-nav-link.active {
  background: var(--admin-primary-soft, #e8f2ff);
  color: var(--admin-primary, #0969da);
}

.admin-nav-link--pro,
.admin-nav-link--users {
  gap: 6px;
}

.admin-nav-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--admin-warning, #b45309);
  color: #ffffff;
  font-size: 11px;
  font-weight: 800;
  line-height: 1;
}

.admin-pro-pill {
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.03em;
  text-transform: uppercase;
  padding: 1px 6px;
  border-radius: 999px;
  border: 1px solid var(--admin-border-strong, #c8ced8);
  background: var(--admin-surface-subtle, #f8f9fb);
  color: var(--admin-text-dim, #667085);
  line-height: 1.4;
}

.admin-nav-link.active .admin-pro-pill {
  border-color: color-mix(in srgb, var(--admin-primary, #0969da) 35%, transparent);
  background: var(--admin-surface, #ffffff);
  color: var(--admin-primary, #0969da);
}

.admin-utility-cluster {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.admin-role-badge {
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  padding: 3px 10px;
  cursor: default;
  border-radius: 999px;
  border: 1px solid var(--admin-border, #dde1e7);
  background: var(--admin-surface-subtle, #f8f9fb);
  color: var(--admin-text-muted, #475467);
  font-size: 12px;
  font-weight: 650;
  letter-spacing: 0.02em;
  text-transform: capitalize;
  white-space: nowrap;
}

.admin-role-badge.role-owner {
  border-color: color-mix(in srgb, var(--admin-warning, #b45309) 35%, var(--admin-border, #dde1e7));
  background: var(--admin-warning-soft, #fef3c7);
  color: var(--admin-warning, #92400e);
}

.admin-role-badge.role-admin {
  border-color: color-mix(in srgb, var(--admin-primary, #0969da) 30%, var(--admin-border, #dde1e7));
  background: var(--admin-primary-soft, #e8f2ff);
  color: var(--admin-primary, #0969da);
}

.admin-role-badge.role-host {
  border-color: color-mix(in srgb, var(--admin-success, #15803d) 30%, var(--admin-border, #dde1e7));
  background: var(--admin-success-soft, #dcfce7);
  color: var(--admin-success, #166534);
}

.admin-lang-select {
  min-height: 36px;
  padding: 6px 32px 6px 12px;
  border: 1.5px solid var(--admin-border-strong, #c8ced8);
  border-radius: 999px;
  background-color: var(--admin-surface-subtle, #eef2f9);
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 24 24' fill='none' stroke='%2360708f' stroke-width='2.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 12px center;
  appearance: none;
  color: var(--admin-text, #101828);
  font: inherit;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
}

.admin-signout-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 36px;
  padding: 6px 14px;
  border: 1.5px solid var(--admin-border-strong, #c8ced8);
  border-radius: 999px;
  background: var(--admin-surface-subtle, #eef2f9);
  color: var(--admin-text, #101828);
  font: inherit;
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
  transition: background-color 0.15s, border-color 0.15s;
}

.admin-signout-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, #eef2f7);
  border-color: var(--admin-primary-border, rgba(37, 99, 235, 0.36));
}

.admin-signout-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.admin-subbar {
  background: var(--admin-surface-subtle, #f8f9fb);
  border-top: 1px solid var(--admin-border, #dde1e7);
}

.admin-subbar-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 16px;
  min-height: 46px;
  padding: 8px clamp(16px, 3vw, 32px);
  box-sizing: border-box;
  max-width: 1280px;
  width: 100%;
  margin: 0 auto;
}

.admin-breadcrumbs {
  min-width: 0;
}

.admin-breadcrumb-list {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  list-style: none;
  margin: 0;
  padding: 0;
}

.admin-breadcrumb-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  font-size: 13px;
}

.admin-breadcrumb-sep {
  color: var(--admin-text-dim, #667085);
}

.admin-breadcrumb-link {
  color: var(--admin-primary, #0969da);
  font-weight: 600;
  text-decoration: none;
  border-radius: 6px;
  padding: 2px 4px;
}

.admin-breadcrumb-link:hover {
  background: var(--admin-surface-hover, #eef2f7);
  text-decoration: underline;
}

.admin-breadcrumb-current {
  color: var(--admin-text, #101828);
  font-weight: 600;
  overflow-wrap: anywhere;
}

.admin-subbar-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-left: auto;
}

.admin-layout-content {
  flex: 1;
  min-width: 0;
}

@media (max-width: 768px) {
  .admin-topbar-inner {
    flex-direction: column;
    align-items: stretch;
    gap: 0;
    padding: 6px max(12px, env(safe-area-inset-right, 0px)) 6px max(12px, env(safe-area-inset-left, 0px));
  }

  .admin-topbar-start {
    width: 100%;
    min-height: 48px;
  }

  .admin-brand {
    min-height: 44px;
  }

  .admin-menu-toggle {
    display: inline-flex;
  }

  .admin-topbar-collapse {
    display: none;
    flex-direction: column;
    align-items: stretch;
    gap: 12px;
    padding: 10px 0 8px;
    border-top: 1px solid var(--admin-border, #dde1e7);
  }

  .admin-topbar-collapse.is-open {
    display: flex;
    position: fixed;
    top: calc(60px + env(safe-area-inset-top, 0px));
    left: 0;
    right: 0;
    z-index: 410;
    max-height: calc(100dvh - 60px - env(safe-area-inset-top, 0px));
    overflow-y: auto;
    padding: 10px max(12px, env(safe-area-inset-right, 0px)) 14px max(12px, env(safe-area-inset-left, 0px));
    background: var(--admin-surface, #ffffff);
    box-shadow: 0 16px 32px -16px rgba(20, 33, 61, 0.28);
  }

  .admin-subbar.is-hidden-mobile {
    display: none;
  }

  .admin-primary-nav {
    flex-direction: column;
    align-items: stretch;
    gap: 4px;
  }

  .admin-nav-link {
    min-height: 44px;
    padding: 10px 12px;
  }

  .admin-utility-cluster {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
    padding-top: 8px;
    border-top: 1px solid var(--admin-border, #dde1e7);
  }

  .admin-lang-select,
  .admin-signout-btn {
    min-height: 44px;
    width: 100%;
  }

  .admin-role-badge {
    justify-content: center;
    align-self: flex-start;
    width: auto;
  }

  .admin-utility-cluster :deep(.admin-theme-control) {
    width: 100%;
  }

  .admin-utility-cluster :deep(.admin-theme-option) {
    flex: 1;
    min-height: 44px;
  }

  .admin-subbar-inner {
    padding: 8px max(12px, env(safe-area-inset-right, 0px)) 8px max(12px, env(safe-area-inset-left, 0px));
  }

  .admin-breadcrumb-link {
    min-height: 44px;
    display: inline-flex;
    align-items: center;
  }

  .admin-subbar-actions {
    width: 100%;
    margin-left: 0;
  }
}

@media (pointer: coarse) {
  .admin-nav-link,
  .admin-lang-select,
  .admin-signout-btn,
  .admin-brand,
  .admin-breadcrumb-link {
    min-height: 44px;
  }

  .admin-breadcrumb-link {
    display: inline-flex;
    align-items: center;
  }

  .admin-utility-cluster :deep(.admin-theme-option) {
    min-height: 44px;
  }
}
</style>
