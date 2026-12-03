import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { flushPromises, mount } from '@vue/test-utils'
import i18n from '../src/i18n.js'
import { session } from '../src/session.js'
import { clearDialogQueue } from '../src/composables/useDialog.js'
import AppDialogHost from '../src/components/AppDialogHost.vue'
import AdminLayout from '../src/components/AdminLayout.vue'
import AdminScreen from '../src/views/AdminScreen.vue'
import AdminEventDetailsScreen from '../src/views/AdminEventDetailsScreen.vue'
import AdminUsersScreen from '../src/views/AdminUsersScreen.vue'
import LoginScreen from '../src/views/LoginScreen.vue'
import ScreenManagerScreen from '../src/views/ScreenManagerScreen.vue'
import DataLibraryScreen from '../src/views/DataLibraryScreen.vue'
import SimpleQuizHostScreen from '../src/views/SimpleQuizHostScreen.vue'
import QuizHostScreen from '../src/views/QuizHostScreen.vue'

const { mockQuizWS, mockSimpleQuizApi, toastMock } = vi.hoisted(() => {
  const wsHandlers = new Map()
  const mockQuizWS = {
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
  }
  const mockSimpleQuizApi = {
    state: vi.fn(async () => ({
      status: 'question_open',
      currentIndex: 0,
      total: 1,
      players: 1,
      answeredCount: 0,
      playerList: [{ playerId: 'pl-1', nickname: 'Ada', participantId: '' }],
      questions: [{ text: 'Q1' }],
      progress: [],
    })),
    launch: vi.fn(),
    open: vi.fn(),
    lock: vi.fn(),
    next: vi.fn(),
    reveal: vi.fn(),
    endAnswering: vi.fn(),
    publish: vi.fn(),
    updatePublished: vi.fn(),
    complete: vi.fn(),
    resume: vi.fn(),
    linkParticipant: vi.fn(),
  }
  const toastMock = { success: vi.fn(), error: vi.fn(), info: vi.fn() }
  return { mockQuizWS, mockSimpleQuizApi, toastMock }
})

vi.mock('../src/services/websocket', () => ({ quizWS: mockQuizWS }))
vi.mock('../src/services/simpleQuiz', () => ({ simpleQuizApi: mockSimpleQuizApi }))
vi.mock('../src/services/media', () => ({ getImageUrl: id => `/media/${id}`, getScreensavers: vi.fn(async () => []) }))
vi.mock('../src/composables/useToast', () => ({ useToast: () => toastMock }))
vi.mock('../src/utils', () => ({
  API_BASE_URL: '',
  getAuthHeaders: () => ({}),
  getUserId: () => 'u1',
}))

function makeRouter(initialPath = '/admin/events') {
  const Dummy = defineComponent({ template: '<div />' })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: Dummy },
      { path: '/login', component: Dummy },
      { path: '/admin', redirect: '/admin/events' },
      { path: '/admin/events', component: Dummy },
      { path: '/admin/events/:eventId', component: Dummy },
      { path: '/admin/events/:eventId/modules/:moduleId/edit', component: Dummy },
      { path: '/admin/events/:eventId/modules/:moduleId/host', component: Dummy },
      { path: '/admin/events/:eventId/projector', component: Dummy },
      { path: '/admin/events/:eventId/data', component: Dummy },
      { path: '/admin/events/:eventId/teams', component: Dummy },
      { path: '/admin/library/:tab', component: Dummy },
      { path: '/admin/solo', component: Dummy },
      { path: '/admin/users', component: Dummy },
    ],
  })
  return router.push(initialPath).then(() => router.isReady()).then(() => router)
}

const wrappers = []
function track(w) {
  wrappers.push(w)
  return w
}

function setUser(role) {
  session.loaded = true
  session.user = { id: 'u1', role, status: 'active' }
  session.csrfToken = 'csrf-123'
}

beforeEach(() => {
  i18n.global.locale.value = 'en'
  sessionStorage.clear()
  localStorage.clear()
  clearDialogQueue()
  setUser('admin')
  session.mode = null
  mockQuizWS.send.mockClear()
  mockQuizWS.clearHandlers.mockClear()
  mockSimpleQuizApi.state.mockClear()
  toastMock.success.mockClear()
  toastMock.error.mockClear()
})

afterEach(() => {
  clearDialogQueue()
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
  session.user = null
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('AdminLayout role gating', () => {
  it('shows only Events to a host plus the host badge', async () => {
    setUser('host')
    const router = await makeRouter('/admin/events')
    const wrapper = track(mount(AdminLayout, { global: { plugins: [i18n, router] } }))

    expect(wrapper.findAll('.admin-nav-link').map(l => l.attributes('href'))).toEqual(['/admin/events'])
    const badge = wrapper.find('.admin-role-badge')
    expect(badge.exists()).toBe(true)
    expect(badge.classes()).toContain('role-host')
    expect(badge.text()).toBe('Host')
  })

  it('shows Events, Library, and Solo to an admin plus the admin badge', async () => {
    setUser('admin')
    const router = await makeRouter('/admin/events')
    const wrapper = track(mount(AdminLayout, { global: { plugins: [i18n, router] } }))

    expect(wrapper.findAll('.admin-nav-link').map(l => l.attributes('href'))).toEqual([
      '/admin/events',
      '/admin/library/quizzes',
      '/admin/solo',
    ])
    const badge = wrapper.find('.admin-role-badge')
    expect(badge.classes()).toContain('role-admin')
    expect(badge.text()).toBe('Admin')
  })

  it('shows all tabs to an owner plus the owner badge', async () => {
    setUser('owner')
    const router = await makeRouter('/admin/events')
    const wrapper = track(mount(AdminLayout, { global: { plugins: [i18n, router] } }))

    expect(wrapper.findAll('.admin-nav-link').map(l => l.attributes('href'))).toEqual([
      '/admin/events',
      '/admin/library/quizzes',
      '/admin/solo',
      '/admin/users',
    ])
    const badge = wrapper.find('.admin-role-badge')
    expect(badge.classes()).toContain('role-owner')
    expect(badge.text()).toBe('Owner')
  })
})

describe('AdminUsersScreen role management', () => {
  const mountUsers = async (users) => {
    const router = await makeRouter('/admin/users')
    const fetchMock = vi.fn((url, options = {}) => {
      if (url === '/auth/users?page=0') {
        return Promise.resolve({ ok: true, json: async () => ({ users, hasMore: false }) })
      }
      if (url.startsWith('/auth/users/') && options.method === 'PATCH') {
        return Promise.resolve({ ok: true, status: 204 })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = track(mount(AdminUsersScreen, { global: { plugins: [i18n, router] } }))
    await flushPromises()
    return { wrapper, fetchMock }
  }

  it('sends the chosen role together with the approval for pending users', async () => {
    setUser('owner')
    const pending = { id: 'user-9', email: 'new@example.test', name: 'New Person', role: 'host', status: 'pending' }
    const { wrapper, fetchMock } = await mountUsers([pending])

    const select = wrapper.find('select.role-select')
    expect(select.exists()).toBe(true)
    expect(select.element.value).toBe('host')

    await select.setValue('admin')
    // The pending choice is local until approval: no request yet.
    expect(fetchMock.mock.calls.filter(([u, o]) => o?.method === 'PATCH')).toHaveLength(0)

    await wrapper.find('.approve-btn').trigger('click')
    await flushPromises()
    const patch = fetchMock.mock.calls.find(([u, o]) => o?.method === 'PATCH')
    expect(patch).toBeTruthy()
    expect(JSON.parse(patch[1].body)).toEqual({ status: 'active', role: 'admin' })
    expect(pending.status).toBe('active')
    expect(pending.role).toBe('admin')
  })

  it('clears a stale pending role choice when the original role is picked again', async () => {
    setUser('owner')
    const pending = { id: 'user-10', email: 'flip@example.test', name: 'Flip Person', role: 'host', status: 'pending' }
    const { wrapper, fetchMock } = await mountUsers([pending])

    const select = wrapper.find('select.role-select')
    await select.setValue('admin')
    await select.setValue('host')
    await wrapper.find('.approve-btn').trigger('click')
    await flushPromises()

    const patch = fetchMock.mock.calls.find(([u, o]) => o?.method === 'PATCH')
    expect(JSON.parse(patch[1].body)).toEqual({ status: 'active' })
    expect(pending.role).toBe('host')
  })

  it('switches the role immediately for active users and shows errors on failure', async () => {
    setUser('owner')
    const active = { id: 'user-8', email: 'active@example.test', name: 'Active Person', role: 'host', status: 'active' }
    const { wrapper, fetchMock } = await mountUsers([active])
    const select = wrapper.find('select.role-select')

    await select.setValue('admin')
    await flushPromises()

    const patch = fetchMock.mock.calls.find(([u, o]) => o?.method === 'PATCH')
    expect(JSON.parse(patch[1].body)).toEqual({ role: 'admin' })
    expect(active.role).toBe('admin')

    // A failing switch surfaces the localized error, keeps the old role, and
    // restores the select's DOM value.
    fetchMock.mockImplementation((url, options = {}) => {
      if (options.method === 'PATCH') return Promise.resolve({ ok: false, status: 503 })
      return Promise.resolve({ ok: true, json: async () => ({ users: [active], hasMore: false }) })
    })
    await select.setValue('host')
    await flushPromises()
    expect(wrapper.find('.error-msg').exists()).toBe(true)
    expect(active.role).toBe('admin')
    expect(select.element.value).toBe('admin')
  })

  it('leaves owner rows without role or status controls', async () => {
    setUser('owner')
    const owner = { id: 'user-1', email: 'owner@example.test', name: 'Owner Person', role: 'owner', status: 'active' }
    const { wrapper } = await mountUsers([owner])

    expect(wrapper.find('select.role-select').exists()).toBe(false)
    expect(wrapper.find('.approve-btn').exists()).toBe(false)
    expect(wrapper.find('.disable-btn').exists()).toBe(false)
    expect(wrapper.find('.role-label').text()).toBe('Owner')
  })
})

describe('LoginScreen dev role picker', () => {
  it('submits the selected dev role with the password', async () => {
    const router = await makeRouter('/login')
    const calls = []
    vi.stubGlobal('fetch', vi.fn((url, options = {}) => {
      calls.push({ url, options })
      if (url === '/auth/config') {
        return Promise.resolve({ ok: true, json: async () => ({ mode: 'dev' }) })
      }
      if (url === '/auth/dev/login') {
        return Promise.resolve({ ok: true, json: async () => ({ user: { id: 'dev-1', role: options.body ? JSON.parse(options.body).role : 'owner' } }) })
      }
      if (url === '/auth/me') {
        return Promise.resolve({ ok: true, json: async () => ({ user: { id: 'dev-1', role: 'host', status: 'active' }, csrfToken: 'c' }) })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    }))

    const wrapper = track(mount(LoginScreen, { global: { plugins: [i18n, router] } }))
    await flushPromises()

    expect(wrapper.find('#dev-role').exists()).toBe(true)
    expect(wrapper.find('#dev-role').element.value).toBe('owner')

    await wrapper.find('#password').setValue('secret')
    await wrapper.find('#dev-role').setValue('host')
    await wrapper.find('form.login-form').trigger('submit.prevent')
    await flushPromises()

    const login = calls.find(c => c.url === '/auth/dev/login')
    expect(JSON.parse(login.options.body)).toEqual({ password: 'secret', role: 'host' })
  })

  it('hides the role picker in google mode', async () => {
    const router = await makeRouter('/login')
    vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, json: async () => ({ mode: 'google' }) })))

    const wrapper = track(mount(LoginScreen, { global: { plugins: [i18n, router] } }))
    await flushPromises()

    expect(wrapper.find('#dev-role').exists()).toBe(false)
    expect(wrapper.find('a.login-btn').exists()).toBe(true)
  })
})

describe('AdminScreen host gating', () => {
  it('hides event creation and per-card edit/delete from a host', async () => {
    setUser('host')
    const router = await makeRouter('/admin/events')
    vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, json: async () => ([{ id: 'evt-1', name: 'Gala', isActive: true }]) })))

    const wrapper = track(mount(AdminScreen, { global: { plugins: [i18n, router], stubs: { AppIcon: true } } }))
    await flushPromises()

    expect(wrapper.find('.create-toggle-btn').exists()).toBe(false)
    expect(wrapper.find('.form-card').exists()).toBe(false)
    expect(wrapper.find('.edit-action').exists()).toBe(false)
    expect(wrapper.find('.delete-action').exists()).toBe(false)
    expect(wrapper.find('.view-action').exists()).toBe(true)
  })

  it('keeps event management for an admin', async () => {
    setUser('admin')
    const router = await makeRouter('/admin/events')
    vi.stubGlobal('fetch', vi.fn(async () => ({ ok: true, json: async () => ([{ id: 'evt-1', name: 'Gala', isActive: true }]) })))

    const wrapper = track(mount(AdminScreen, { global: { plugins: [i18n, router], stubs: { AppIcon: true } } }))
    await flushPromises()

    expect(wrapper.find('.create-toggle-btn').exists()).toBe(true)
    expect(wrapper.find('.edit-action').exists()).toBe(true)
    expect(wrapper.find('.delete-action').exists()).toBe(true)
  })
})

describe('AdminEventDetailsScreen host gating', () => {
  const eventPayload = {
    id: 'evt-1',
    name: 'Annual Gala',
    pin: '445566',
    isActive: true,
    modules: [
      { id: 'm-1', name: 'Pub Quiz', type: 'quiz', isActive: true },
    ],
  }

  const mountDetails = async (role) => {
    setUser(role)
    const router = await makeRouter('/admin/events/evt-1')
    const fetchMock = vi.fn((url, options = {}) => {
      if (url === '/events/evt-1' && (!options.method || options.method === 'GET')) {
        return Promise.resolve({ ok: true, json: async () => ({ ...eventPayload, modules: eventPayload.modules.map(m => ({ ...m })) }) })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)
    track(mount(AppDialogHost, { attachTo: document.body, global: { plugins: [i18n] } }))
    const wrapper = track(mount(AdminEventDetailsScreen, {
      attachTo: document.body,
      global: {
        plugins: [i18n, router],
        stubs: {
          QRCodeVue: true,
          AddModuleModal: defineComponent({ template: '<div class="add-module-modal-stub" />' }),
        },
      },
    }))
    await flushPromises()
    return { wrapper, fetchMock }
  }

  it('hides library, module configuration, and destruction from a host', async () => {
    const { wrapper } = await mountDetails('host')

    expect(wrapper.find('.event-subnav .library-btn').exists()).toBe(false)
    expect(wrapper.find('.add-button').exists()).toBe(false)
    expect(wrapper.find('.add-module-modal-stub').exists()).toBe(false)
    expect(wrapper.find('.config-btn').exists()).toBe(false)
    expect(wrapper.find('.delete-btn').exists()).toBe(false)
    // Live hosting stays available.
    expect(wrapper.find('.host-btn').exists()).toBe(true)
  })

  it('keeps the full editor chrome for an admin', async () => {
    const { wrapper } = await mountDetails('admin')

    expect(wrapper.find('.event-subnav .library-btn').exists()).toBe(true)
    expect(wrapper.find('.add-button').exists()).toBe(true)
    expect(wrapper.find('.config-btn').exists()).toBe(true)
    expect(wrapper.find('.delete-btn').exists()).toBe(true)
  })

  it('lets a host stop an active quiz module without the destructive reset', async () => {
    const { wrapper, fetchMock } = await mountDetails('host')

    await wrapper.find('.module-actions .stop-button').trigger('click')
    await flushPromises()

    const resetCall = fetchMock.mock.calls.find(([u, o]) => o?.method === 'POST' && (u.includes('/quiz/reset') || u.includes('/simple-quiz/reset')))
    expect(resetCall).toBeUndefined()
    const statusCall = fetchMock.mock.calls.find(([u, o]) => o?.method === 'PUT' && u === '/events/evt-1/modules/m-1/status')
    expect(statusCall).toBeTruthy()
    expect(JSON.parse(statusCall[1].body)).toEqual({ isActive: false })
  })

  it('resets the quiz session before an admin deactivates the module', async () => {
    const { wrapper, fetchMock } = await mountDetails('admin')

    await wrapper.find('.module-actions .stop-button').trigger('click')
    await flushPromises()

    const resetCall = fetchMock.mock.calls.find(([u, o]) => o?.method === 'POST' && u === '/events/evt-1/modules/m-1/quiz/reset')
    expect(resetCall).toBeTruthy()
    const statusCall = fetchMock.mock.calls.find(([u, o]) => o?.method === 'PUT' && u === '/events/evt-1/modules/m-1/status')
    expect(statusCall).toBeTruthy()
  })
})

describe('ScreenManagerScreen host gating', () => {
  const slidesPayload = [{
    id: 's-1',
    type: 'welcome',
    name: 'Welcome',
    backgroundColor: '#000000',
    elements: [{ id: 'e-1', type: 'text', x: 10, y: 10, width: 40, height: 10, content: 'Hi', fontSize: 40, color: '#fff' }],
  }]

  const mountScreenManager = async (role) => {
    setUser(role)
    const router = await makeRouter('/admin/events/evt-1/projector')
    const fetchMock = vi.fn((url, options = {}) => {
      if (url === '/events/evt-1' && (!options.method || options.method === 'GET')) {
        return Promise.resolve({ ok: true, json: async () => ({ id: 'evt-1', name: 'Gala', pin: '112233' }) })
      }
      if (url === '/events/evt-1/slides' && (!options.method || options.method === 'GET')) {
        return Promise.resolve({ ok: true, json: async () => slidesPayload })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)
    const wrapper = track(mount(ScreenManagerScreen, {
      global: { plugins: [i18n, router], stubs: { QRCodeVue: true, AppIcon: true } },
    }))
    await flushPromises()
    return { wrapper, fetchMock }
  }

  it('hides editing UI from a host and pushes screen-state without saving slides', async () => {
    const { wrapper, fetchMock } = await mountScreenManager('host')

    expect(wrapper.find('.save-btn').exists()).toBe(false)
    expect(wrapper.find('.add-slide-btn').exists()).toBe(false)
    expect(wrapper.find('.delete-slide').exists()).toBe(false)
    expect(wrapper.find('#panel-properties').exists()).toBe(false)
    expect(wrapper.find('#tab-properties').exists()).toBe(false)
    // Hosts have a single mobile panel, so the tablist disappears entirely.
    expect(wrapper.find('.mobile-panel-tabs').exists()).toBe(false)
    expect(wrapper.find('.push-btn').exists()).toBe(true)

    await wrapper.find('.push-btn').trigger('click')
    await flushPromises()

    expect(fetchMock.mock.calls.some(([u, o]) => o?.method === 'PUT' && u === '/events/evt-1/slides')).toBe(false)
    const pushCall = fetchMock.mock.calls.find(([u, o]) => o?.method === 'PUT' && u === '/events/evt-1/screen-state')
    expect(pushCall).toBeTruthy()
    expect(JSON.parse(pushCall[1].body).activeSlide.id).toBe('s-1')
  })

  it('saves slides before pushing for an admin', async () => {
    const { wrapper, fetchMock } = await mountScreenManager('admin')

    expect(wrapper.find('.save-btn').exists()).toBe(true)
    expect(wrapper.find('#panel-properties').exists()).toBe(true)

    await wrapper.find('.push-btn').trigger('click')
    await flushPromises()

    expect(fetchMock.mock.calls.some(([u, o]) => o?.method === 'PUT' && u === '/events/evt-1/slides')).toBe(true)
    expect(fetchMock.mock.calls.some(([u, o]) => o?.method === 'PUT' && u === '/events/evt-1/screen-state')).toBe(true)
  })
})

describe('DataLibraryScreen read-only host mode', () => {
  const mountDataLibrary = async (role) => {
    setUser(role)
    const router = await makeRouter('/admin/events/evt-1/data')
    const participants = [{ id: 'p1', displayName: 'Alice', registered: true }]
    const eventPayload = {
      id: 'evt-1',
      name: 'Quiz Event',
      modules: [
        // Manual points restricted to teams, so the players tab shows the
        // manual-disabled hint to users who can edit scores.
        { id: 'mod-q', name: 'Classic Quiz', type: 'quiz', data: { manualScoreTarget: 'teams' } },
      ],
    }
    const scores = {
      participants: [{ id: 'p1', displayName: 'Alice', registered: true }],
      teams: [],
      games: [
        { moduleId: 'mod-q', players: [{ id: 'p1', nickname: 'Alice', score: 50 }] },
      ],
      entries: [],
    }
    vi.stubGlobal('fetch', vi.fn((url) => {
      if (url === '/events/evt-1') return Promise.resolve({ ok: true, json: async () => eventPayload })
      if (url === '/events/evt-1/participants') return Promise.resolve({ ok: true, json: async () => participants })
      if (url === '/events/evt-1/teams') return Promise.resolve({ ok: true, json: async () => [] })
      if (url === '/events/evt-1/scores') return Promise.resolve({ ok: true, json: async () => scores })
      return Promise.resolve({ ok: true, json: async () => ({ responses: [] }) })
    }))
    const wrapper = track(mount(DataLibraryScreen, {
      global: { plugins: [i18n, router], stubs: { AppIcon: true } },
    }))
    await flushPromises()
    // Select the quiz module tab so manual points become relevant.
    const tab = wrapper.findAll('.data-tabs button').find(b => b.text() === 'Classic Quiz')
    await tab.trigger('click')
    await flushPromises()
    return wrapper
  }

  it('renders static values without editing controls for a host', async () => {
    const wrapper = await mountDataLibrary('host')

    expect(wrapper.find('th.actions-cell').exists()).toBe(false)
    expect(wrapper.find('td.actions-cell').exists()).toBe(false)
    // Neither the edit hint nor the manual-disabled hint shows for hosts.
    expect(wrapper.find('.sheet-hint').exists()).toBe(false)
    expect(wrapper.findAll('input').length).toBe(0)
    // The score row itself is visible as plain text.
    expect(wrapper.find('tbody').text()).toContain('Alice')
  })

  it('keeps the editing spreadsheet and manual-disabled hint for an admin', async () => {
    const wrapper = await mountDataLibrary('admin')

    expect(wrapper.find('th.actions-cell').exists()).toBe(true)
    expect(wrapper.find('.sheet-hint').exists()).toBe(true)
    expect(wrapper.find('.sheet-hint').text()).toContain('Manual entry for Players is disabled')
    expect(wrapper.findAll('input').length).toBeGreaterThan(0)
  })
})

describe('SimpleQuizHostScreen host gating', () => {
  const lobbyState = {
    status: 'lobby', currentIndex: 0, total: 1, players: 0, answeredCount: 0,
    playerList: [], questions: [{ text: 'Q1' }], progress: [],
  }
  const questionState = {
    status: 'question_open', currentIndex: 0, total: 1, players: 1, answeredCount: 0,
    playerList: [{ playerId: 'pl-1', nickname: 'Ada', participantId: '' }],
    questions: [{ text: 'Q1' }], progress: [],
  }

  const mountSimpleHost = async (role, state) => {
    setUser(role)
    mockSimpleQuizApi.state.mockReset()
    mockSimpleQuizApi.state.mockResolvedValue(state)
    const router = await makeRouter('/admin/events/evt-1/modules/mod-sq/host')
    vi.stubGlobal('fetch', vi.fn((url) => {
      if (url === '/events/evt-1') return Promise.resolve({ ok: true, json: async () => ({ id: 'evt-1', pin: '654321', data: {} }) })
      if (url === '/events/evt-1/participants') {
        return Promise.resolve({ ok: true, json: async () => ([{ id: 'p1', displayName: 'Alice' }]) })
      }
      if (url === '/events/evt-1/modules/mod-sq') {
        return Promise.resolve({ ok: true, json: async () => ({ id: 'mod-sq', type: 'simple_quiz', data: { judgeToken: 'jt-1' } }) })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    }))
    const wrapper = track(mount(SimpleQuizHostScreen, {
      global: { plugins: [i18n, router], stubs: { AppIcon: true } },
    }))
    await flushPromises()
    return wrapper
  }

  it('hides the Event Identities card from a host but keeps the judge link', async () => {
    const wrapper = await mountSimpleHost('host', lobbyState)

    // Lobby: the judge link stays available to hosts.
    const judgeLink = wrapper.findAll('.copy-link-btn').find(b => b.text() === 'Copy judge link')
    expect(judgeLink?.exists()).toBe(true)

    // Question view: no participant-linking card for hosts.
    mockSimpleQuizApi.state.mockResolvedValue(questionState)
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    const headings = wrapper.findAll('.grading-card h4').map(h => h.text())
    expect(headings).not.toContain('Event identities')
    expect(wrapper.find('.grading-card select').exists()).toBe(false)
  })

  it('shows the Event Identities card to an admin', async () => {
    const wrapper = await mountSimpleHost('admin', questionState)

    const headings = wrapper.findAll('.grading-card h4').map(h => h.text())
    expect(headings).toContain('Event identities')
    expect(wrapper.find('.grading-card select').exists()).toBe(true)
  })
})

describe('QuizHostScreen exit gating', () => {
  const mountQuizHost = async (role) => {
    setUser(role)
    const router = await makeRouter('/admin/events/evt-1/modules/m-1/host')
    vi.stubGlobal('fetch', vi.fn(() => Promise.resolve({
      ok: true,
      json: async () => ({
        pin: '654321',
        modules: [{ id: 'm-1', data: { questions: [{ text: 'Q1', type: 'classic', answers: ['A', 'B'], correctIndex: 0 }] } }],
      }),
    })))
    const wrapper = track(mount(QuizHostScreen, {
      global: { plugins: [i18n, router], stubs: { AppIcon: true, WrongPictureTargetCrop: true } },
    }))
    await flushPromises()
    mockQuizWS.emit('cmd:state', { state: 'finished', currentIndex: 0 })
    await flushPromises()
    return wrapper
  }

  it('lets a host exit the podium without sending the destructive reset', async () => {
    const wrapper = await mountQuizHost('host')

    await wrapper.find('.final-container .control-btn').trigger('click')
    await flushPromises()

    expect(mockQuizWS.send).not.toHaveBeenCalledWith('host:reset_quiz', expect.anything())
  })

  it('resets the quiz when an admin exits the podium', async () => {
    vi.useFakeTimers()
    const wrapper = await mountQuizHost('admin')

    await wrapper.find('.final-container .control-btn').trigger('click')
    await vi.advanceTimersByTimeAsync(400)

    expect(mockQuizWS.send).toHaveBeenCalledWith('host:reset_quiz', { moduleId: 'm-1' })
  })
})
