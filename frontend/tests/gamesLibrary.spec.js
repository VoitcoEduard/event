import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { flushPromises, mount } from '@vue/test-utils'
import i18n from '../src/i18n.js'
import { session } from '../src/session.js'
import { clearDialogQueue } from '../src/composables/useDialog.js'
import AppDialogHost from '../src/components/AppDialogHost.vue'
import GamesLibraryScreen from '../src/views/GamesLibraryScreen.vue'
import MainScreen from '../src/views/MainScreen.vue'
import QuizHostScreen from '../src/views/QuizHostScreen.vue'

const { toastMock, mockQuizWS } = vi.hoisted(() => {
  const wsHandlers = new Map()
  return {
    toastMock: { success: vi.fn(), error: vi.fn(), info: vi.fn() },
    mockQuizWS: {
      on: vi.fn((type, fn) => {
        if (!wsHandlers.has(type)) wsHandlers.set(type, [])
        wsHandlers.get(type).push(fn)
      }),
      off: vi.fn(),
      emit(type, payload) {
        ;(wsHandlers.get(type) || []).slice().forEach(fn => fn(payload))
      },
      send: vi.fn(),
      connect: vi.fn(),
      disconnect: vi.fn(),
      clearHandlers: vi.fn(() => wsHandlers.clear()),
    },
  }
})

vi.mock('../src/composables/useToast', () => ({ useToast: () => toastMock }))
vi.mock('../src/services/websocket', () => ({ quizWS: mockQuizWS }))
vi.mock('../src/services/media', () => ({ getImageUrl: id => `/media/${id}` }))
vi.mock('../src/utils/imagePreload', () => ({
  preloader: { preloadQuestions: vi.fn(), preloadQuestion: vi.fn(), clear: vi.fn() },
}))

const wrappers = []
function track(w) {
  wrappers.push(w)
  return w
}

function makeRouter(initialPath = '/games') {
  const Dummy = defineComponent({ template: '<div />' })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'main', component: Dummy },
      { path: '/play', name: 'solo-hub', component: Dummy },
      { path: '/event', name: 'event', component: Dummy },
      { path: '/login', name: 'login', component: Dummy },
      { path: '/games', name: 'games-library', component: Dummy },
      { path: '/games/new/:tab', name: 'game-new', component: Dummy },
      { path: '/games/:tab/:templateId/edit', name: 'game-edit', component: Dummy },
      { path: '/games/live/:eventId/:moduleId/host', name: 'quick-game-host', component: Dummy, meta: { quickGame: true } },
      { path: '/quiz/:eventId/:moduleId/player', name: 'quiz-player', component: Dummy },
      { path: '/wrong-pictures/:eventId/:moduleId/player', name: 'wrong-pictures-player', component: Dummy },
      { path: '/admin/events', name: 'admin-events', component: Dummy },
      { path: '/admin/library/:tab', name: 'admin-library', component: Dummy },
      { path: '/admin/solo', name: 'admin-solo', component: Dummy },
      { path: '/admin/users', name: 'admin-users', component: Dummy },
    ],
  })
  return router.push(initialPath).then(() => router.isReady()).then(() => router)
}

beforeEach(() => {
  i18n.global.locale.value = 'en'
  sessionStorage.clear()
  localStorage.clear()
  clearDialogQueue()
  session.loaded = true
  session.user = { id: 'user-1', role: 'host', status: 'active' }
  session.csrfToken = 'csrf-tok'
  toastMock.success.mockClear()
  toastMock.error.mockClear()
  mockQuizWS.send.mockClear()
  mockQuizWS.clearHandlers.mockClear()
})

afterEach(() => {
  clearDialogQueue()
  while (wrappers.length) wrappers.pop().unmount()
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

describe('GamesLibraryScreen', () => {
  const templatesFixture = [
    {
      id: 'tpl-pub',
      name: 'Paul Journeys',
      description: 'Public quiz',
      moduleType: 'quiz',
      visibility: 'public',
      ownerUserId: '',
      data: { questions: [{ id: 'q1', text: 'Where did Paul sail?' }] },
    },
    {
      id: 'tpl-wp',
      name: 'Spot the Mistake',
      description: 'Visual puzzle',
      moduleType: 'wrong_pictures',
      visibility: 'public',
      ownerUserId: '',
      data: { questions: [{ id: 'r1', text: 'Find 2 mistakes' }] },
    },
    {
      id: 'tpl-mine',
      name: 'Friday Youth Quiz',
      description: 'My private quiz',
      moduleType: 'quiz',
      visibility: 'private',
      ownerUserId: 'user-1',
      data: { questions: [{ id: 'q2', text: 'Question 1' }] },
    },
    {
      id: 'tpl-form',
      name: 'Registration Form',
      description: 'Should not appear in playable Games Hub',
      moduleType: 'form',
      visibility: 'public',
      data: { timeline: [] },
    },
  ]

  const activeGamesFixture = [
    {
      eventId: 'evt-live-1',
      moduleId: 'mod-live-1',
      moduleType: 'quiz',
      name: 'Live Trivia',
      pin: '554433',
      hostUrl: '/games/live/evt-live-1/mod-live-1/host',
    },
  ]

  it('shows playable catalog & personal games, active banner, and launches a quick game in 1 click', async () => {
    const router = await makeRouter('/games')
    const fetchMock = vi.fn((url, options = {}) => {
      if (url === '/templates') {
        return Promise.resolve({ ok: true, json: async () => templatesFixture })
      }
      if (url === '/quick-games/active') {
        return Promise.resolve({ ok: true, json: async () => activeGamesFixture })
      }
      if (url === '/quick-games/tpl-pub/launch' && options.method === 'POST') {
        return Promise.resolve({
          ok: true,
          status: 201,
          json: async () => ({
            eventId: 'evt-99',
            moduleId: 'mod-99',
            pin: '998877',
            hostUrl: '/games/live/evt-99/mod-99/host',
          }),
        })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = track(mount(GamesLibraryScreen, {
      global: { plugins: [i18n, router], stubs: { AppIcon: true } },
    }))
    await flushPromises()

    // Active game banner renders PIN and Return to Lobby link.
    expect(wrapper.find('.active-game-banner').exists()).toBe(true)
    expect(wrapper.find('.active-game-pin').text()).toContain('554433')
    expect(wrapper.find('.banner-btn--primary').attributes('href')).toBe('/games/live/evt-live-1/mod-live-1/host')

    // Catalog excludes non-playable form templates.
    const catalogTitles = wrapper.findAll('.game-card-title').map(el => el.text())
    expect(catalogTitles).toEqual(['Paul Journeys', 'Spot the Mistake'])

    // Regular user cannot delete public catalog templates.
    expect(wrapper.find('.card-util-btn--danger').exists()).toBe(false)

    // Clicking Host Game launches and routes directly to quick game host screen.
    await wrapper.find('[data-template-id="tpl-pub"] .launch-btn').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/games/live/evt-99/mod-99/host')
  })

  it('duplicates a public template into My Games and shows edit/delete controls on owned games', async () => {
    const router = await makeRouter('/games')
    const fetchMock = vi.fn((url, options = {}) => {
      if (url === '/templates') {
        return Promise.resolve({ ok: true, json: async () => templatesFixture })
      }
      if (url === '/quick-games/active') {
        return Promise.resolve({ ok: true, json: async () => [] })
      }
      if (url === '/templates/tpl-pub/duplicate' && options.method === 'POST') {
        return Promise.resolve({
          ok: true,
          status: 201,
          json: async () => ({
            id: 'tpl-copy-1',
            name: 'Paul Journeys (Copy)',
            description: 'Public quiz',
            moduleType: 'quiz',
            visibility: 'private',
            ownerUserId: 'user-1',
            data: { questions: [{ id: 'q1', text: 'Where did Paul sail?' }] },
          }),
        })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = track(mount(GamesLibraryScreen, {
      global: { plugins: [i18n, router], stubs: { AppIcon: true } },
    }))
    await flushPromises()

    // Copy public game -> switches to My Games and shows copied + existing owned game.
    const copyBtn = wrapper.find('[data-template-id="tpl-pub"] button[aria-label*="Copy"]')
    await copyBtn.trigger('click')
    await flushPromises()

    expect(toastMock.success).toHaveBeenCalled()
    const myTitles = wrapper.findAll('.game-card-title').map(el => el.text())
    expect(myTitles).toContain('Paul Journeys (Copy)')
    expect(myTitles).toContain('Friday Youth Quiz')
    expect(wrapper.findAll('.card-overflow-btn').length).toBe(2)
  })

  it('keeps other users private templates out of Admin Mine tab and uses destructive alertdialog confirmations', async () => {
    session.user = { id: 'admin-1', role: 'admin', status: 'active' }
    const router = await makeRouter('/games?scope=mine')
    const mixedTemplates = [
      ...templatesFixture,
      {
        id: 'tpl-admin-mine',
        name: 'Admin Personal Quiz',
        description: 'Owned by admin',
        moduleType: 'quiz',
        visibility: 'private',
        ownerUserId: 'admin-1',
        data: { questions: [{ id: 'qa', text: 'Q1' }] },
      },
    ]
    vi.stubGlobal('fetch', vi.fn((url) => {
      if (url === '/templates') return Promise.resolve({ ok: true, json: async () => mixedTemplates })
      if (url === '/quick-games/active') return Promise.resolve({ ok: true, json: async () => activeGamesFixture })
      return Promise.resolve({ ok: true, json: async () => ({}) })
    }))

    track(mount(AppDialogHost, { attachTo: document.body, global: { plugins: [i18n] } }))
    const wrapper = track(mount(GamesLibraryScreen, {
      attachTo: document.body,
      global: { plugins: [i18n, router], stubs: { AppIcon: true } },
    }))
    await flushPromises()

    // Admin's Mine tab shows only admin-1's games, not user-1's private game.
    const myTitles = wrapper.findAll('.game-card-title').map(el => el.text())
    expect(myTitles).toEqual(['Admin Personal Quiz'])

    // End game button opens a destructive alertdialog with proper button label.
    await wrapper.find('.banner-btn--danger').trigger('click')
    await flushPromises()
    const alertDialog = document.body.querySelector('[role="alertdialog"]')
    expect(alertDialog).toBeTruthy()
    expect(alertDialog.textContent).toContain('End')
  })
})

describe('MainScreen quick-game direct player join & Host CTA', () => {
  it('routes directly to QuizPlayerScreen when connecting with a quick_game PIN', async () => {
    const router = await makeRouter('/')
    const fetchMock = vi.fn((url, options = {}) => {
      if (url.endsWith('/events/connect') && options.method === 'POST') {
        return Promise.resolve({
          ok: true,
          json: async () => ({
            id: 'evt-q1',
            pin: '123456',
            kind: 'quick_game',
            isActive: true,
            modules: [{ id: 'mod-q1', type: 'quiz', isActive: true }],
          }),
        })
      }
      if (url.includes('/participants/join') && options.method === 'POST') {
        return Promise.resolve({
          ok: true,
          json: async () => ({ id: 'player-1', joinSecret: 'sec-123' }),
        })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = track(mount(MainScreen, {
      global: { plugins: [i18n, router], stubs: { AppIcon: true } },
    }))

    expect(wrapper.find('a.host-cta').attributes('href')).toBe('/games')

    await wrapper.find('input.input').setValue('123456')
    await wrapper.find('button.connect-button').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.path).toBe('/quiz/evt-q1/mod-q1/player')
    expect(router.currentRoute.value.query.quick).toBe('1')
  })
})

describe('QuizHostScreen quick-game mode', () => {
  it('links back to /games and ends the quick game cleanly on finish', async () => {
    const router = await makeRouter('/games/live/evt-qg/mod-qg/host')
    const fetchMock = vi.fn((url, options = {}) => {
      if (url === '/events/evt-qg') {
        return Promise.resolve({
          ok: true,
          json: async () => ({
            id: 'evt-qg',
            pin: '445566',
            kind: 'quick_game',
            modules: [{ id: 'mod-qg', data: { questions: [{ text: 'Q1', type: 'classic', answers: ['A', 'B'], correctIndex: 0 }] } }],
          }),
        })
      }
      if (url === '/quick-games/evt-qg/end' && options.method === 'POST') {
        return Promise.resolve({ ok: true, json: async () => ({ message: 'Quick game ended' }) })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = track(mount(QuizHostScreen, {
      props: { isQuickGame: true, moduleName: 'Quick Trivia' },
      global: { plugins: [i18n, router], stubs: { AppIcon: true, WrongPictureTargetCrop: true, QRCodeVue: true } },
    }))
    await flushPromises()

    expect(wrapper.find('.host-back-link').attributes('href')).toBe('/games')
    expect(wrapper.find('.copy-join-link-btn').exists()).toBe(true)

    mockQuizWS.emit('cmd:state', { state: 'finished', currentIndex: 0 })
    await flushPromises()

    const buttons = wrapper.findAll('.final-container .control-btn')
    expect(buttons.length).toBe(2)

    // Play Again sends host:reset_quiz.
    await buttons[0].trigger('click')
    expect(mockQuizWS.send).toHaveBeenCalledWith('host:reset_quiz', { moduleId: 'mod-qg' })

    // Finish & Back to Games ends the quick game and navigates to /games.
    await buttons[1].trigger('click')
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledWith('/quick-games/evt-qg/end', expect.objectContaining({ method: 'POST' }))
    expect(router.currentRoute.value.path).toBe('/games')
  })

  it('hides QR and disables copy-join-link when event load fails without falling back to UUID', async () => {
    const router = await makeRouter('/games/live/evt-qg-fail/mod-qg/host')
    vi.stubGlobal('fetch', vi.fn(() => Promise.resolve({ ok: false, status: 500 })))

    const wrapper = track(mount(QuizHostScreen, {
      props: { isQuickGame: true, moduleName: 'Quick Trivia' },
      global: { plugins: [i18n, router], stubs: { AppIcon: true, WrongPictureTargetCrop: true, QRCodeVue: true } },
    }))
    await flushPromises()

    expect(toastMock.error).toHaveBeenCalled()
    expect(wrapper.find('.qr-container').exists()).toBe(false)
    expect(wrapper.find('.copy-join-link-btn').attributes('disabled')).toBeDefined()
  })

  it('shows an error toast and stays on host screen when ending quick game fails', async () => {
    const router = await makeRouter('/games/live/evt-qg-end-fail/mod-qg/host')
    vi.stubGlobal('fetch', vi.fn((url, options = {}) => {
      if (url === '/events/evt-qg-end-fail') {
        return Promise.resolve({
          ok: true,
          json: async () => ({
            id: 'evt-qg-end-fail',
            pin: '445566',
            kind: 'quick_game',
            modules: [{ id: 'mod-qg', data: { questions: [{ text: 'Q1', type: 'classic', answers: ['A', 'B'], correctIndex: 0 }] } }],
          }),
        })
      }
      if (url === '/quick-games/evt-qg-end-fail/end' && options.method === 'POST') {
        return Promise.resolve({ ok: false, status: 403 })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    }))

    const wrapper = track(mount(QuizHostScreen, {
      props: { isQuickGame: true, moduleName: 'Quick Trivia' },
      global: { plugins: [i18n, router], stubs: { AppIcon: true, WrongPictureTargetCrop: true, QRCodeVue: true } },
    }))
    await flushPromises()

    mockQuizWS.emit('cmd:state', { state: 'finished', currentIndex: 0 })
    await flushPromises()

    toastMock.error.mockClear()
    const buttons = wrapper.findAll('.final-container .control-btn')
    await buttons[1].trigger('click')
    await flushPromises()

    expect(toastMock.error).toHaveBeenCalled()
    expect(router.currentRoute.value.path).toBe('/games/live/evt-qg-end-fail/mod-qg/host')
  })
})
