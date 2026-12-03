import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

vi.mock('../src/router/index.js', () => ({
  default: { push: vi.fn(), replace: vi.fn(), resolve: vi.fn(() => ({ fullPath: '/admin/events', matched: [] })) },
  routes: [],
  sanitizeAdminReturnTo: vi.fn((v) => v)
}))

import i18n from '../src/i18n.js'
import { session } from '../src/session.js'
import { clearDialogQueue, resolveActiveDialog } from '../src/composables/useDialog.js'
import {
  adminDeleteSoloLeaderboardEntry,
  adminListSoloGames,
  adminResetSoloLeaderboard,
  adminUpdateSoloGame,
  clearSoloPlayer,
  createSoloPlayer,
  ensureSoloPlayer,
  getSoloPlayer,
  getStoredSoloPlayer,
  startSoloRun
} from '../src/services/soloGames.js'
import MainScreen from '../src/views/MainScreen.vue'
import SoloGamesHubScreen from '../src/views/SoloGamesHubScreen.vue'
import SoloGamePlayScreen from '../src/views/SoloGamePlayScreen.vue'
import AdminTemplateEditorScreen from '../src/views/AdminTemplateEditorScreen.vue'
import AdminSoloGamesScreen from '../src/views/AdminSoloGamesScreen.vue'

const wrappers = []

function track(wrapper) {
  wrappers.push(wrapper)
  return wrapper
}

function makeRouter(initialPath = '/', extraRoutes = []) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'main', component: MainScreen },
      { path: '/play', name: 'solo-hub', component: SoloGamesHubScreen },
      { path: '/play/:slug', name: 'solo-play', component: { template: '<div />' } },
      { path: '/admin/events', name: 'admin-events', component: { template: '<div />' } },
      { path: '/admin/library/:tab', name: 'admin-library', component: { template: '<div />' } },
      { path: '/admin/library/:tab/new', name: 'admin-template-new', component: AdminTemplateEditorScreen },
      { path: '/admin/library/:tab/:templateId/edit', name: 'admin-template-edit', component: AdminTemplateEditorScreen },
      { path: '/admin/solo', name: 'admin-solo', component: AdminSoloGamesScreen },
      ...extraRoutes
    ]
  })
  router.push(initialPath)
  return router
}

function jsonResponse(data, status = 200) {
  return new Response(status === 204 ? null : JSON.stringify(data), {
    status,
    headers: status === 204 ? {} : { 'Content-Type': 'application/json' }
  })
}

beforeEach(() => {
  clearSoloPlayer()
  clearDialogQueue()
  session.user = { id: 'admin-1', role: 'owner', status: 'active' }
  session.csrfToken = 'csrf-secret'
  i18n.global.locale.value = 'en'
})

afterEach(() => {
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
  clearSoloPlayer()
  clearDialogQueue()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('soloGames service', () => {
  it('stores player credentials, sends headers, and resets on 401', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url === '/solo/players' && opts.method === 'POST') {
        return jsonResponse({
          id: 'p-1',
          displayName: 'Alex',
          playerToken: 'tok-123'
        }, 201)
      }
      if (url === '/solo/games/geo-quiz/runs' && opts.method === 'POST') {
        expect(opts.headers['X-Solo-Player-ID']).toBe('p-1')
        expect(opts.headers['X-Solo-Player-Token']).toBe('tok-123')
        return jsonResponse({ runId: 'r-1', runToken: 'rt-1' }, 201)
      }
      if (url === '/solo/players/me') {
        return jsonResponse({ message: 'unauthorized' }, 401)
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const created = await createSoloPlayer('Alex')
    expect(created.id).toBe('p-1')
    expect(getStoredSoloPlayer()).toEqual({ id: 'p-1', displayName: 'Alex', playerToken: 'tok-123' })

    const run = await startSoloRun('geo-quiz')
    expect(run.runId).toBe('r-1')

    const me = await getSoloPlayer()
    expect(me).toBeNull()
    expect(getStoredSoloPlayer()).toBeNull()
  })

  it('falls back to in-memory credentials when localStorage throws', async () => {
    vi.stubGlobal('localStorage', {
      getItem: () => { throw new Error('blocked') },
      setItem: () => { throw new Error('blocked') },
      removeItem: () => { throw new Error('blocked') }
    })
    vi.stubGlobal('fetch', vi.fn(async () => jsonResponse({
      id: 'p-mem',
      displayName: 'MemUser',
      playerToken: 'tok-mem'
    }, 201)))

    await createSoloPlayer('MemUser')
    expect(getStoredSoloPlayer()).toEqual({
      id: 'p-mem',
      displayName: 'MemUser',
      playerToken: 'tok-mem'
    })
  })

  it('sends CSRF and same-origin credentials for admin endpoints', async () => {
    const fetchMock = vi.fn(async (_url, opts) => {
      expect(opts.credentials).toBe('same-origin')
      expect(opts.headers['X-CSRF-Token']).toBe('csrf-secret')
      return jsonResponse([], 200)
    })
    vi.stubGlobal('fetch', fetchMock)

    await adminListSoloGames()
    await adminUpdateSoloGame('g-1', { isPublished: true })
    await adminResetSoloLeaderboard('g-1')
    await adminDeleteSoloLeaderboardEntry('g-1', 'p-1')
    expect(fetchMock).toHaveBeenCalledTimes(4)
  })
})

describe('MainScreen solo CTA', () => {
  it('renders Play Solo Games CTA linking to /play', async () => {
    const router = makeRouter('/')
    await router.isReady()

    const wrapper = track(mount(MainScreen, {
      global: { plugins: [router, i18n] }
    }))

    const link = wrapper.find('a.solo-cta')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toBe('/play')
    expect(link.text()).toContain('Play Solo Games')
  })
})

describe('SoloGamesHubScreen', () => {
  const sampleGames = [
    {
      id: 'g-1',
      slug: 'world-quiz',
      gameType: 'quiz',
      title: 'World Capitals',
      description: 'Test your geography',
      leaderboardEnabled: true,
      questionCount: 10
    },
    {
      id: 'g-2',
      slug: 'spot-error',
      gameType: 'wrong_pictures',
      title: 'Spot the Mistake',
      description: 'Find hidden differences',
      leaderboardEnabled: true,
      questionCount: 5
    }
  ]

  it('filters games, sets nickname via modal, and opens leaderboard', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url === '/solo/games') return jsonResponse(sampleGames)
      if (url === '/solo/players' && opts.method === 'POST') {
        return jsonResponse({ id: 'p-7', displayName: 'Elena', playerToken: 'tok-7' }, 201)
      }
      if (url.startsWith('/solo/games/world-quiz/leaderboard')) {
        return jsonResponse({
          entries: [
            {
              rank: 1,
              playerId: 'p-7',
              displayName: 'Elena',
              primaryValue: 950,
              secondaryValue: 12400,
              stats: { correctCount: 9, totalQuestions: 10, totalTimeMs: 12400 }
            }
          ],
          callerEntry: {
            rank: 1,
            playerId: 'p-7',
            displayName: 'Elena',
            primaryValue: 950
          },
          total: 1,
          limit: 25,
          offset: 0
        })
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter('/play')
    await router.isReady()
    const wrapper = track(mount(SoloGamesHubScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    expect(wrapper.findAll('.game-card')).toHaveLength(2)

    await wrapper.findAll('.filter-chip')[2].trigger('click')
    expect(wrapper.findAll('.game-card')).toHaveLength(1)
    expect(wrapper.text()).toContain('Spot the Mistake')

    await wrapper.findAll('.filter-chip')[0].trigger('click')
    await wrapper.find('.search-input').setValue('capitals')
    expect(wrapper.findAll('.game-card')).toHaveLength(1)
    expect(wrapper.text()).toContain('World Capitals')

    await wrapper.find('[data-testid="solo-nickname-pill"]').trigger('click')
    await flushPromises()
    const modalInput = document.body.querySelector('#solo-nickname-input')
    expect(modalInput).not.toBeNull()
    modalInput.value = 'Elena'
    modalInput.dispatchEvent(new Event('input'))
    document.body.querySelector('.solo-modal-form').dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()

    expect(wrapper.find('[data-testid="solo-nickname-pill"]').text()).toContain('Elena')

    await wrapper.find('.game-card .leaderboard-btn').trigger('click')
    await flushPromises()
    const yourRank = document.body.querySelector('[data-testid="solo-your-rank"]')
    expect(yourRank).not.toBeNull()
    expect(yourRank.textContent).toContain('#1')
    expect(yourRank.textContent).toContain('950')
  })

  it('renders dynamic kind=builtin cards and switches leaderboard board tabs', async () => {
    const fetchMock = vi.fn(async (url) => {
      if (url === '/solo/games') {
        return jsonResponse([
          {
            id: 'b-slip',
            slug: 'scripture-slip',
            kind: 'builtin',
            title: 'Scripture Slip',
            gameType: 'builtin',
            questionCount: 2001,
            isPublished: true,
            leaderboardEnabled: true
          }
        ])
      }
      if (url.startsWith('/solo/games/scripture-slip/leaderboard')) {
        const isClassic = url.includes('board=classic')
        return jsonResponse({
          entries: [
            {
              rank: 1,
              playerId: isClassic ? 'p-c' : 'p-e',
              displayName: isClassic ? 'ClassicAce' : 'EndlessAce',
              primaryValue: isClassic ? 1200 : 3400
            }
          ],
          total: 1
        })
      }
      throw new Error(`Unexpected fetch: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter('/play')
    await router.isReady()
    const wrapper = track(mount(SoloGamesHubScreen, { global: { plugins: [router, i18n] } }))
    await flushPromises()

    expect(wrapper.find('[data-testid="builtin-scripture-slip-card"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="builtin-scripture-slip-card"]').text()).toContain('2000')
    expect(wrapper.find('[data-testid="builtin-scripture-slip-card"]').text()).not.toContain('2001')

    await wrapper.find('[data-testid="builtin-scripture-slip-leaderboard"]').trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('EndlessAce')

    const tabs = document.body.querySelectorAll('[role="tab"]')
    expect(tabs.length).toBe(2)
    tabs[1].click()
    await flushPromises()
    expect(document.body.textContent).toContain('ClassicAce')
  })
})

describe('AdminTemplateEditorScreen soloConfig', () => {
  it('marks form dirty and sends soloConfig in save payload', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url === '/templates' && (!opts.method || opts.method === 'GET')) {
        return jsonResponse([
          {
            id: 'tpl-1',
            name: 'History Quiz',
            description: 'Desc',
            moduleType: 'quiz',
            data: {
              questions: [
                { id: 'q-1', type: 'true_false', text: 'Sample?', answers: ['True', 'False'], correctIndex: 0, scoringConfig: { maxPoints: 100 } }
              ]
            },
            soloConfig: {
              enabled: false,
              leaderboardEnabled: true,
              useQuestionTimers: true,
              showCorrectAnswer: true,
              shuffleQuestions: false
            }
          }
        ])
      }
      if (url === '/templates/tpl-1' && opts.method === 'PUT') {
        return jsonResponse({ id: 'tpl-1' })
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter('/admin/library/quizzes/tpl-1/edit')
    await router.isReady()
    const wrapper = track(mount(AdminTemplateEditorScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    expect(wrapper.find('[data-testid="template-solo-mode-card"]').exists()).toBe(true)
    expect(wrapper.find('.unsaved-pill').exists()).toBe(false)

    await wrapper.find('[data-testid="solo-enabled-checkbox"]').setValue(true)
    expect(wrapper.find('.unsaved-pill').exists()).toBe(true)

    await wrapper.find('.save-btn').trigger('click')
    await flushPromises()

    const putCall = fetchMock.mock.calls.find(([, opts]) => opts?.method === 'PUT')
    expect(putCall).toBeTruthy()
    const body = JSON.parse(putCall[1].body)
    expect(body.soloConfig).toEqual({
      enabled: true,
      leaderboardEnabled: true,
      useQuestionTimers: true,
      showCorrectAnswer: true,
      shuffleQuestions: false
    })
  })
})

describe('AdminSoloGamesScreen', () => {
  it('lists games, toggles publish, deletes entry and resets leaderboard', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url === '/solo/admin/games') {
        return jsonResponse([
          {
            id: 'g-1',
            slug: 'history-quiz',
            gameType: 'quiz',
            templateId: 'tpl-1',
            title: 'History Quiz',
            description: 'Past events',
            isPublished: false,
            leaderboardEnabled: true,
            questionCount: 4
          }
        ])
      }
      if (url === '/solo/admin/games/g-1' && opts.method === 'PUT') {
        return jsonResponse({
          id: 'g-1',
          isPublished: true
        })
      }
      if (url.startsWith('/solo/admin/games/g-1/leaderboard')) {
        return jsonResponse({
          entries: [
            { rank: 1, playerId: 'p-1', displayName: 'Alex', primaryValue: 400 }
          ],
          total: 1
        })
      }
      if (url === '/solo/admin/games/g-1/leaderboard/p-1' && opts.method === 'DELETE') {
        return jsonResponse(null, 204)
      }
      if (url === '/solo/admin/games/g-1/leaderboard' && opts.method === 'DELETE') {
        return jsonResponse(null, 204)
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter('/admin/solo')
    await router.isReady()
    const wrapper = track(mount(AdminSoloGamesScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    expect(wrapper.text()).toContain('History Quiz')

    const checkboxes = wrapper.findAll('.admin-solo-checkbox')
    await checkboxes[0].trigger('change')
    await flushPromises()
    expect(wrapper.find('.admin-solo-status').text()).toBe('Published')

    await wrapper.find('.admin-solo-btn-primary').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="admin-solo-inspector"]').text()).toContain('Alex')

    await wrapper.find('.admin-solo-btn-sm').trigger('click')
    resolveActiveDialog(true)
    await flushPromises()
    expect(wrapper.find('[data-testid="admin-solo-inspector"]').text()).not.toContain('Alex')
  })

  it('ensureSoloPlayer propagates 401 from updateSoloPlayerName without silently creating a new player', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url === '/solo/players' && opts.method === 'POST') {
        const body = JSON.parse(opts.body)
        return jsonResponse({ id: 'p-1', displayName: body.displayName, playerToken: 'tok-1' }, 201)
      }
      if (url === '/solo/players/me' && opts.method === 'PATCH') {
        return jsonResponse({ message: 'unauthorized' }, 401)
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    await createSoloPlayer('Alex')
    await expect(ensureSoloPlayer('NewAlex')).rejects.toMatchObject({ status: 401 })

    const postCalls = fetchMock.mock.calls.filter(([url, opts]) => url === '/solo/players' && opts?.method === 'POST')
    expect(postCalls).toHaveLength(1)
  })

  it('SoloGamePlayScreen ignores stale loadGameAndState and fetchLeaderboard responses on fast slug changes', async () => {
    let resolveGameA
    let resolveLbB
    let resolveLbA

    const fetchMock = vi.fn((url) => {
      if (url === '/solo/games/game-a') {
        return new Promise((resolve) => { resolveGameA = resolve })
      }
      if (url === '/solo/games/game-b') {
        return jsonResponse({
          id: 'gb',
          slug: 'game-b',
          gameType: 'quiz',
          title: 'Game B Title',
          leaderboardEnabled: true,
          questionCount: 5
        })
      }
      if (url.startsWith('/solo/games/game-a/leaderboard')) {
        return new Promise((resolve) => { resolveLbA = resolve })
      }
      if (url.startsWith('/solo/games/game-b/leaderboard')) {
        return new Promise((resolve) => { resolveLbB = resolve })
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter('/play/game-a', [
      { path: '/play/:slug', name: 'solo-play', component: SoloGamePlayScreen }
    ])
    await router.isReady()

    const wrapper = track(mount(SoloGamePlayScreen, {
      global: { plugins: [router, i18n] }
    }))

    // Navigate to game-b before game-a resolves
    await router.push('/play/game-b')
    await flushPromises()

    // Resolve game-b leaderboard so game-b finishes loading
    resolveLbB(jsonResponse({
      entries: [{ rank: 1, playerId: 'pb-1', displayName: 'PlayerB', primaryValue: 900 }],
      total: 1
    }))
    await flushPromises()
    expect(wrapper.text()).toContain('Game B Title')
    expect(wrapper.text()).toContain('PlayerB')

    // Now stale game-a resolves; it must NOT overwrite Game B Title
    resolveGameA(jsonResponse({
      id: 'ga',
      slug: 'game-a',
      gameType: 'quiz',
      title: 'Game A Stale Title',
      leaderboardEnabled: true,
      questionCount: 5
    }))
    await flushPromises()

    expect(wrapper.text()).toContain('Game B Title')
    expect(wrapper.text()).not.toContain('Game A Stale Title')
    expect(wrapper.text()).toContain('PlayerB')
    expect(resolveLbA).toBeUndefined()
  })
})
