import { createRouter, createWebHistory } from 'vue-router'
import MainScreen from '../views/MainScreen.vue'
import EventScreen from '../views/EventScreen.vue'
import AdminScreen from '../views/AdminScreen.vue'
import AdminEventDetailsScreen from '../views/AdminEventDetailsScreen.vue'
import DataLibraryScreen from '../views/DataLibraryScreen.vue'
import LoginScreen from '../views/LoginScreen.vue'

import QuizPlayerScreen from '../views/QuizPlayerScreen.vue'
import ProjectorView from '../views/ProjectorView.vue'
import ScreenManagerScreen from '../views/ScreenManagerScreen.vue'

import TeamsAdminScreen from '../views/TeamsAdminScreen.vue'
import TeamsPlayerScreen from '../views/TeamsPlayerScreen.vue'

import { loadSession, session, hasMinRole } from '../session.js'

const returnKey = 'adminReturnPath'

export const routes = [
  { path: '/', name: 'main', component: MainScreen },
  { path: '/play', name: 'solo-hub', component: () => import('../views/SoloGamesHubScreen.vue') },
  { path: '/play/bible-books-order', name: 'bible-books-order', component: () => import('../views/BibleBooksOrderScreen.vue') },
  { path: '/play/odd-one-out', name: 'bible-odd-one-out', component: () => import('../views/OddOneOutScreen.vue') },
  { path: '/play/true-name', name: 'bible-true-name', component: () => import('../views/TrueNameScreen.vue') },
  { path: '/play/continue-verse', name: 'bible-continue-verse', component: () => import('../views/ContinueVerseScreen.vue') },
  { path: '/play/scripture-slip', name: 'scripture-slip', component: () => import('../views/ScriptureSlipScreen.vue') },
  { path: '/play/:slug', name: 'solo-play', component: () => import('../views/SoloGamePlayScreen.vue') },
  { path: '/event', name: 'event', component: EventScreen },
  { path: '/login', name: 'login', component: LoginScreen, meta: { adminAppearance: true } },
  { path: '/pending', name: 'pending', component: () => import('../views/PendingAccessScreen.vue'), meta: { adminAppearance: true } },
  { path: '/quiz/:eventId/:moduleId/player', name: 'quiz-player', component: QuizPlayerScreen },
  { path: '/supply-hunt/:eventId/:moduleId/player', name: 'supply-hunt-player', component: () => import('../views/SupplyHuntPlayerScreen.vue') },
  { path: '/wrong-pictures/:eventId/:moduleId/player', name: 'wrong-pictures-player', component: QuizPlayerScreen },
  { path: '/simple-quiz/:eventId/:moduleId/player', name: 'simple-quiz-player', component: () => import('../views/SimpleQuizPlayerScreen.vue') },
  { path: '/simple-quiz/:eventId/:moduleId/judge', name: 'simple-quiz-judge', component: () => import('../views/SimpleQuizJudgeScreen.vue'), meta: { adminAppearance: true } },
  { path: '/projector/:eventId', name: 'projector', component: ProjectorView },
  { path: '/teams/:eventId/:moduleId/player', name: 'teams-player', component: TeamsPlayerScreen },

  // Primary Quick Games workspace (default landing for authenticated users)
  { path: '/games', name: 'games-library', component: () => import('../views/GamesLibraryScreen.vue'), meta: { requiresAuth: true, minRole: 'host', adminAppearance: true } },
  { path: '/games/new/:tab', name: 'game-new', component: () => import('../views/AdminTemplateEditorScreen.vue'), meta: { requiresAuth: true, minRole: 'host', adminAppearance: true, gamesContext: true } },
  { path: '/games/:tab/:templateId/edit', name: 'game-edit', component: () => import('../views/AdminTemplateEditorScreen.vue'), meta: { requiresAuth: true, minRole: 'host', adminAppearance: true, gamesContext: true } },
  { path: '/games/live/:eventId/:moduleId/host', name: 'quick-game-host', component: () => import('../views/AdminModuleHostScreen.vue'), meta: { requiresAuth: true, minRole: 'host', adminAppearance: true, quickGame: true } },
  { path: '/request-access', name: 'request-access', component: () => import('../views/RequestAccessScreen.vue'), meta: { requiresAuth: true, minRole: 'host', adminAppearance: true } },

  // Pro Events workspace & staff admin routes (Admin+ only)
  { path: '/admin/events', name: 'admin-events', component: AdminScreen, meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/events/:eventId', name: 'admin-event-details', component: AdminEventDetailsScreen, meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/events/:eventId/modules/:moduleId/edit', name: 'admin-module-editor', component: () => import('../views/AdminModuleEditorScreen.vue'), meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/events/:eventId/modules/:moduleId/host', name: 'admin-module-host', component: () => import('../views/AdminModuleHostScreen.vue'), meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/events/:eventId/projector', name: 'admin-screen-manager', component: ScreenManagerScreen, meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/events/:eventId/teams', name: 'teams-admin', component: TeamsAdminScreen, meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/events/:eventId/data', name: 'data-library', component: DataLibraryScreen, meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/library/:tab', name: 'admin-library', component: () => import('../views/QuizLibraryScreen.vue'), meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/library/:tab/new', name: 'admin-template-new', component: () => import('../views/AdminTemplateEditorScreen.vue'), meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/library/:tab/:templateId/edit', name: 'admin-template-edit', component: () => import('../views/AdminTemplateEditorScreen.vue'), meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/solo', name: 'admin-solo', component: () => import('../views/AdminSoloGamesScreen.vue'), meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/benchmark', name: 'admin-benchmark', component: () => import('../views/AdminBenchmarkScreen.vue'), meta: { requiresAuth: true, minRole: 'admin', adminAppearance: true } },
  { path: '/admin/users', name: 'admin-users', component: () => import('../views/AdminUsersScreen.vue'), meta: { requiresAuth: true, minRole: 'owner', adminAppearance: true } },

  { path: '/admin', redirect: to => ({ name: 'admin-events', query: to.query, hash: to.hash }) },
  { path: '/admin/library', redirect: to => ({ name: 'admin-library', params: { tab: 'quizzes' }, query: to.query, hash: to.hash }) }
]

const hasUnsafePathChars = (value) => (
  !value ||
  !value.startsWith('/') ||
  value.startsWith('//') ||
  value.includes('\\') ||
  /[\u0000-\u001f\u007f]/.test(value)
)

const isWorkspacePath = (pathname) => (
  pathname === '/admin' ||
  pathname.startsWith('/admin/') ||
  pathname === '/games' ||
  pathname.startsWith('/games/')
)

const recordMinRole = (record) => record?.meta?.minRole || null

const resolveFollowingRedirects = (rawPath, targetRouter) => {
  let resolved = targetRouter.resolve(rawPath)
  for (let depth = 0; depth < 5; depth++) {
    const lastRecord = resolved.matched[resolved.matched.length - 1]
    if (!lastRecord?.redirect) break
    const nextLocation = typeof lastRecord.redirect === 'function'
      ? lastRecord.redirect(resolved)
      : lastRecord.redirect
    resolved = targetRouter.resolve(nextLocation)
  }
  return resolved
}

export function sanitizeAdminReturnTo(raw, targetRouter = router) {
  if (typeof raw !== 'string') return null
  const trimmed = raw.trim()
  if (hasUnsafePathChars(trimmed) || !isWorkspacePath(trimmed)) return null

  try {
    const parsed = new URL(trimmed, 'http://localhost')
    if (parsed.origin !== 'http://localhost' || !isWorkspacePath(parsed.pathname)) return null
    const candidate = `${parsed.pathname}${parsed.search}${parsed.hash}`
    const resolved = resolveFollowingRedirects(candidate, targetRouter)
    if (!resolved.matched.some(record => record.meta.requiresAuth || record.meta.minRole)) {
      return null
    }
    if (resolved.matched.some(record => !hasMinRole(session.user, recordMinRole(record) || 'host'))) {
      return null
    }
    return resolved.fullPath
  } catch {
    return null
  }
}

const rememberReturnPath = (to) => {
  if (to.name !== 'pending' && to.name !== 'login') {
    try { sessionStorage.setItem(returnKey, to.fullPath) } catch {  }
  }
}

const takeReturnPath = (targetRouter = router) => {
  try {
    const path = sessionStorage.getItem(returnKey)
    sessionStorage.removeItem(returnKey)
    if (hasUnsafePathChars(path)) return null
    const destination = resolveFollowingRedirects(path, targetRouter)
    if (destination.matched.some(record => !hasMinRole(session.user, recordMinRole(record) || 'host'))) return null
    return destination.matched.some(record => record.meta.requiresAuth || record.meta.minRole)
      ? destination.fullPath
      : null
  } catch {
    return null
  }
}

export function attachAdminGuards(targetRouter) {
  targetRouter.beforeEach(async (to) => {
    const requiredRole = to.meta.minRole || null
    if (!to.meta.requiresAuth && !requiredRole && to.name !== 'pending') return true

    try {
      await loadSession(true)
    } catch {
      rememberReturnPath(to)
      return { name: 'login' }
    }

    if (!session.user) {
      rememberReturnPath(to)
      return { name: 'login' }
    }
    if (session.user.status === 'pending') {
      return to.name === 'pending' ? true : { name: 'pending' }
    }
    if (session.user.status !== 'active') {
      return { name: 'login', query: { error: 'disabled' } }
    }
    if (requiredRole && !hasMinRole(session.user, requiredRole)) {
      // An active user without even host access cannot enter the workspace
      // at all; redirecting would loop, so send them to login.
      if (!hasMinRole(session.user, 'host')) {
        return { name: 'login' }
      }
      if (requiredRole === 'admin' && (to.path === '/admin' || to.path.startsWith('/admin/events'))) {
        return { name: 'request-access' }
      }
      return { name: 'games-library' }
    }

    if (to.name === 'games-library' || to.name === 'admin-events' || to.name === 'pending') {
      const destination = takeReturnPath(targetRouter)
      if (destination && destination !== to.fullPath) return destination
    }
    if (to.name === 'pending') return { name: 'games-library' }

    if ((to.path.startsWith('/admin/library') || to.path.startsWith('/games')) && Object.prototype.hasOwnProperty.call(to.query, 'returnTo')) {
      const rawReturnTo = Array.isArray(to.query.returnTo) ? to.query.returnTo[0] : to.query.returnTo
      const validReturnTo = sanitizeAdminReturnTo(rawReturnTo, targetRouter)
      if (!validReturnTo) {
        const { returnTo: _invalid, ...restQuery } = to.query
        return { path: to.path, query: restQuery, hash: to.hash, replace: true }
      }
      if (validReturnTo !== rawReturnTo) {
        return { path: to.path, query: { ...to.query, returnTo: validReturnTo }, hash: to.hash, replace: true }
      }
    }

    return true
  })

  return targetRouter
}

export function createAppRouter(history = createWebHistory()) {
  const instance = createRouter({ history, routes })
  return attachAdminGuards(instance)
}

const router = createAppRouter()

export default router
