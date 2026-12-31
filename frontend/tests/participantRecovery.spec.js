import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import i18n from '../src/i18n.js'
import { session } from '../src/session.js'
import {
  getUserId,
  setUserId,
  getParticipantSecret,
  setParticipantSecret,
  getUserName,
  setUserName,
  applyRestoredIdentity,
} from '../src/utils'
import DataLibraryScreen from '../src/views/DataLibraryScreen.vue'
import MainScreen from '../src/views/MainScreen.vue'
import EventScreen from '../src/views/EventScreen.vue'

const mockRoute = reactive({ params: {}, query: {} })
const mockRouter = { push: vi.fn(), replace: vi.fn() }

vi.mock('vue-router', () => ({
  useRoute: () => mockRoute,
  useRouter: () => mockRouter,
  onBeforeRouteLeave: vi.fn(),
  onBeforeRouteUpdate: vi.fn(),
  RouterLink: { template: '<a><slot /></a>' },
}))

let wrapper = null

beforeEach(() => {
  localStorage.clear()
  sessionStorage.clear()
  i18n.global.locale.value = 'en'
  session.user = { id: 'admin-1', role: 'admin', status: 'active' }
  mockRoute.params = {}
  mockRoute.query = {}
  mockRouter.push.mockClear()
  mockRouter.replace.mockClear()
  window.history.replaceState({}, '', '/')
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  session.user = null
  vi.unstubAllGlobals()
  localStorage.clear()
  sessionStorage.clear()
})

describe('Persistent player identity in localStorage and ?tabSession=1 isolation', () => {
  it('survives sessionStorage clear and migrates cleanly on applyRestoredIdentity', () => {
    setUserId('orig-user-1')
    setParticipantSecret('evt-1', 'secret-1')
    setUserName('Ivan')
    localStorage.setItem('sq-identity:evt-1:mod-1', JSON.stringify({ playerId: 'sq1', secret: 's' }))

    // Simulate mobile browser opening a new tab (sessionStorage wiped)
    sessionStorage.clear()

    expect(getUserId()).toBe('orig-user-1')
    expect(getParticipantSecret('evt-1')).toBe('secret-1')
    expect(getUserName()).toBe('Ivan')

    applyRestoredIdentity({
      eventId: 'evt-1',
      userId: 'restored-user-2',
      joinSecret: 'secret-2',
      displayName: 'Ivan Original',
    })

    expect(getUserId()).toBe('restored-user-2')
    expect(getParticipantSecret('evt-1')).toBe('secret-2')
    expect(getUserName()).toBe('Ivan Original')
    expect(localStorage.getItem('sq-identity:evt-1:mod-1')).toBeNull()
  })

  it('keeps ?tabSession=1 isolated after navigating to routes with empty query string', () => {
    localStorage.setItem('userId', 'main-tab-user')
    localStorage.setItem('sq-identity:evt-1:mod-1', JSON.stringify({ playerId: 'main-sq' }))

    window.history.replaceState({}, '', '/?tabSession=1')
    setUserId('test-tab-user')
    expect(localStorage.getItem('userId')).toBe('main-tab-user')
    expect(sessionStorage.getItem('tabSession')).toBe('1')

    // Navigate to a route without query parameters (e.g. /teams/evt-1/mod-1/player)
    window.history.replaceState({}, '', '/teams/evt-1/mod-1/player')
    expect(getUserId()).toBe('test-tab-user')

    applyRestoredIdentity({
      eventId: 'evt-1',
      userId: 'test-tab-restored',
      joinSecret: 'tab-sec',
      displayName: 'Tester',
    })
    expect(getUserId()).toBe('test-tab-restored')
    expect(localStorage.getItem('userId')).toBe('main-tab-user')
    expect(localStorage.getItem('sq-identity:evt-1:mod-1')).not.toBeNull()
  })
})

describe('MainScreen participant recovery (QR token and short code)', () => {
  it('auto-redeems ?restore=token on mount, scrubs token from URL, and does not store PIN in lastEvent', async () => {
    window.history.replaceState({}, '', '/?restore=tok-abc')
    const fetchMock = vi.fn((url, opts = {}) => {
      if (url.endsWith('/events/recovery/redeem') && opts.method === 'POST') {
        expect(JSON.parse(opts.body)).toEqual({ token: 'tok-abc', code: '', eventId: '' })
        return Promise.resolve({
          ok: true,
          status: 200,
          json: async () => ({
            event: { id: 'evt-9', name: 'Live Night', pin: '123456' },
            participant: { id: 'orig-p9', displayName: 'Elena', joinSecret: 'sec-99' },
          }),
        })
      }
      return Promise.resolve({ ok: false, status: 404, text: async () => 'Not found' })
    })
    vi.stubGlobal('fetch', fetchMock)

    wrapper = mount(MainScreen, {
      global: {
        plugins: [i18n],
        stubs: { AppIcon: true, AdminThemeToggle: true, RouterLink: { template: '<a><slot /></a>' } },
      },
    })
    await flushPromises()

    expect(window.location.search).toBe('')
    expect(JSON.parse(localStorage.getItem('lastEvent'))).toEqual({ id: 'evt-9', name: 'Live Night' })
    expect(getUserId()).toBe('orig-p9')
    expect(getParticipantSecret('evt-9')).toBe('sec-99')
    expect(getUserName()).toBe('Elena')
    expect(mockRouter.push).toHaveBeenCalledWith({
      path: '/event',
      query: { eventId: 'evt-9', restored: '1' },
    })
  })

  it('requires exact 6-char recovery code and redeems valid code', async () => {
    const fetchMock = vi.fn((url, opts = {}) => {
      if (url.endsWith('/events/recovery/redeem') && opts.method === 'POST') {
        expect(JSON.parse(opts.body)).toEqual({ token: '', code: 'K7M9P2', eventId: '' })
        return Promise.resolve({
          ok: true,
          status: 200,
          json: async () => ({
            event: { id: 'evt-2', name: 'Youth Night', pin: '654321' },
            participant: { id: 'orig-p2', displayName: 'Alex', joinSecret: 'sec-22' },
          }),
        })
      }
      return Promise.resolve({ ok: false, status: 404, text: async () => 'Not found' })
    })
    vi.stubGlobal('fetch', fetchMock)

    wrapper = mount(MainScreen, {
      global: {
        plugins: [i18n],
        stubs: { AppIcon: true, AdminThemeToggle: true, RouterLink: { template: '<a><slot /></a>' } },
      },
    })
    await flushPromises()

    await wrapper.find('.restore-toggle-btn').trigger('click')
    // 7-char code must keep submit disabled
    await wrapper.find('.restore-input').setValue('K7M9P2X')
    expect(wrapper.find('.restore-submit-btn').attributes('disabled')).toBeDefined()

    await wrapper.find('.restore-input').setValue('k7m-9p2')
    expect(wrapper.find('.restore-submit-btn').attributes('disabled')).toBeUndefined()
    await wrapper.find('.restore-panel').trigger('submit')
    await flushPromises()

    expect(getUserId()).toBe('orig-p2')
    expect(getParticipantSecret('evt-2')).toBe('sec-22')
    expect(mockRouter.push).toHaveBeenCalledWith({
      path: '/event',
      query: { eventId: 'evt-2', restored: '1' },
    })
  })
})

describe('EventScreen automatic relink, retry backoff, and rotated-secret 409 recovery', () => {
  it('claims pending relink hint, switches local identity, and refetches event', async () => {
    setUserId('new-dup-id')
    setParticipantSecret('evt-5', 'dup-secret')
    setUserName('Guest')
    sessionStorage.setItem('currentEvent', JSON.stringify({ id: 'evt-5', name: 'Big Event' }))

    let eventPolls = 0
    const fetchMock = vi.fn((url, opts = {}) => {
      if (url.endsWith('/events/evt-5/participants/join')) {
        return Promise.resolve({
          ok: true,
          status: 201,
          json: async () => ({ id: 'new-dup-id', displayName: 'Guest', joinSecret: 'dup-secret' }),
        })
      }
      if (url.includes('/events/evt-5?userId=new-dup-id')) {
        eventPolls++
        return Promise.resolve({
          ok: true,
          status: 200,
          json: async () => ({
            id: 'evt-5',
            name: 'Big Event',
            modules: [],
            participantStatus: {
              displayName: 'Guest',
              totalPoints: 0,
              relink: {
                relinkId: 'rel-5',
                targetDisplayName: 'Dmitry',
              },
            },
          }),
        })
      }
      if (url.endsWith('/events/evt-5/participants/relink/claim') && opts.method === 'POST') {
        expect(JSON.parse(opts.body)).toEqual({
          fromUserId: 'new-dup-id',
          fromSecret: 'dup-secret',
          relinkId: 'rel-5',
        })
        return Promise.resolve({
          ok: true,
          status: 200,
          json: async () => ({
            eventId: 'evt-5',
            participant: { id: 'orig-id-5', displayName: 'Dmitry', joinSecret: 'rotated-secret-5' },
          }),
        })
      }
      if (url.includes('/events/evt-5?userId=orig-id-5')) {
        return Promise.resolve({
          ok: true,
          status: 200,
          json: async () => ({
            id: 'evt-5',
            name: 'Big Event',
            modules: [],
            participantStatus: {
              displayName: 'Dmitry',
              totalPoints: 450,
              team: { id: 't1', name: 'Blue', color: '#3B82F6', score: 900, members: ['Dmitry'] },
            },
          }),
        })
      }
      return Promise.resolve({ ok: false, status: 404, text: async () => 'Not found' })
    })
    vi.stubGlobal('fetch', fetchMock)

    wrapper = mount(EventScreen, {
      global: {
        plugins: [i18n],
        stubs: { AppIcon: true, FormModule: true },
      },
    })
    await flushPromises()

    expect(eventPolls).toBeGreaterThanOrEqual(1)
    expect(getUserId()).toBe('orig-id-5')
    expect(getParticipantSecret('evt-5')).toBe('rotated-secret-5')
    expect(getUserName()).toBe('Dmitry')
    expect(wrapper.text()).toContain('Dmitry')
    expect(wrapper.text()).toContain('Blue')
    expect(wrapper.find('.recovery-notice').exists()).toBe(true)
  })

  it('recovers gracefully when old device has a rotated/stale secret (409 on join)', async () => {
    setUserId('rotated-old-id')
    setParticipantSecret('evt-6', 'stale-old-secret')
    setUserName('Maria')
    sessionStorage.setItem('currentEvent', JSON.stringify({ id: 'evt-6', name: 'Event 6' }))

    let joinCalls = 0
    vi.stubGlobal('fetch', vi.fn((url, opts = {}) => {
      if (url.endsWith('/events/evt-6/participants/join')) {
        joinCalls++
        const body = JSON.parse(opts.body)
        if (body.userId === 'rotated-old-id') {
          return Promise.resolve({ ok: false, status: 409, text: async () => 'Conflict' })
        }
        return Promise.resolve({
          ok: true,
          status: 201,
          json: async () => ({ id: body.userId, displayName: 'Maria', joinSecret: 'fresh-secret-6' }),
        })
      }
      if (url.includes('/events/evt-6?userId=')) {
        return Promise.resolve({
          ok: true,
          status: 200,
          json: async () => ({ id: 'evt-6', name: 'Event 6', modules: [], participantStatus: { displayName: 'Maria', totalPoints: 0 } }),
        })
      }
      return Promise.resolve({ ok: false, status: 404, text: async () => 'Not found' })
    }))

    wrapper = mount(EventScreen, {
      global: {
        plugins: [i18n],
        stubs: { AppIcon: true, FormModule: true },
      },
    })
    await flushPromises()

    expect(joinCalls).toBe(2)
    expect(getUserId()).not.toBe('rotated-old-id')
    expect(getParticipantSecret('evt-6')).toBe('fresh-secret-6')
    expect(wrapper.find('.registration-notice').exists()).toBe(true)
  })
})

describe('DataLibraryScreen admin recovery and relink UI', () => {
  it('generates QR/code modal without embedding PIN, hides recovery on merged rows, and links devices', async () => {
    mockRoute.query = { eventId: 'evt-1' }
    const eventData = { id: 'evt-1', name: 'Community Event', pin: '778899', modules: [] }
    let participantsData = [
      { id: 'orig-1', displayName: 'Ivan', status: 'joined' },
      { id: 'dup-2', displayName: 'Ivan (phone)', status: 'joined' },
    ]
    const scoresData = {
      participants: [
        { id: 'orig-1', displayName: 'Ivan', teamId: 'team-blue', teamName: 'Blue', teamColor: '#3B82F6' },
      ],
      teams: [{ id: 'team-blue', name: 'Blue', moduleId: 'm1' }],
      games: [],
      entries: [
        { id: 'teams:1:orig-1', eventId: 'evt-1', moduleId: 'm1', participantId: 'orig-1', points: 250 },
      ],
    }

    const fetchCalls = []
    vi.stubGlobal('fetch', vi.fn((url, opts = {}) => {
      fetchCalls.push({ url, method: opts.method || 'GET', body: opts.body })
      if (url.endsWith('/events/evt-1')) return Promise.resolve({ ok: true, status: 200, json: async () => eventData })
      if (url.endsWith('/events/evt-1/participants')) return Promise.resolve({ ok: true, status: 200, json: async () => participantsData })
      if (url.endsWith('/events/evt-1/teams')) return Promise.resolve({ ok: true, status: 200, json: async () => [] })
      if (url.endsWith('/events/evt-1/scores')) return Promise.resolve({ ok: true, status: 200, json: async () => scoresData })
      if (url.endsWith('/events/evt-1/participants/orig-1/recovery') && opts.method === 'POST') {
        return Promise.resolve({
          ok: true,
          status: 201,
          json: async () => ({
            id: 'rt-1',
            eventId: 'evt-1',
            eventPin: '778899',
            participantId: 'orig-1',
            displayName: 'Ivan',
            code: 'K7M9P2',
            token: 'tok-xyz',
            expiresAt: new Date(Date.now() + 900_000).toISOString(),
          }),
        })
      }
      if (url.endsWith('/events/evt-1/participants/relink') && opts.method === 'POST') {
        participantsData = [
          { id: 'orig-1', displayName: 'Ivan', status: 'joined' },
          { id: 'dup-2', displayName: 'Ivan (phone)', status: 'merged' },
        ]
        return Promise.resolve({
          ok: true,
          status: 200,
          json: async () => ({
            relinkId: 'rel-1',
            eventId: 'evt-1',
            fromParticipantId: 'dup-2',
            toParticipantId: 'orig-1',
            targetDisplayName: 'Ivan',
          }),
        })
      }
      return Promise.resolve({ ok: false, status: 404, text: async () => 'Not found' })
    }))

    wrapper = mount(DataLibraryScreen, {
      global: {
        plugins: [i18n],
        stubs: {
          AppIcon: true,
          QRCodeVue: { template: '<div class="qr-stub" :data-value="value"></div>', props: ['value'] },
          'router-link': true,
          AdminLayout: { template: '<div><slot name="actions" /><slot /></div>' },
        },
      },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Blue')

    // Click QR / Code on first row (orig-1)
    const rows = wrapper.findAll('tbody tr')
    expect(rows.length).toBe(2)
    await rows[0].findAll('.recovery-action-btn')[0].trigger('click')
    await flushPromises()

    expect(wrapper.find('.recovery-code-value').text()).toBe('K7M-9P2')
    const qrValue = wrapper.find('.qr-stub').attributes('data-value')
    expect(qrValue).toContain('restore=tok-xyz')
    expect(qrValue).not.toContain('pin=')
    await wrapper.find('.modal-close-btn').trigger('click')

    // Click Link on second row (dup-2) and link to orig-1
    await wrapper.findAll('tbody tr')[1].findAll('.recovery-action-btn')[1].trigger('click')
    await flushPromises()

    const candidateRadio = wrapper.find('input[name="relink-target"][value="orig-1"]')
    expect(candidateRadio.exists()).toBe(true)
    await candidateRadio.setValue(true)
    await wrapper.find('form.recovery-modal--relink').trigger('submit')
    await flushPromises()

    const relinkCall = fetchCalls.find(c => c.url.endsWith('/participants/relink'))
    expect(relinkCall).toBeTruthy()
    expect(JSON.parse(relinkCall.body)).toEqual({
      fromParticipantId: 'dup-2',
      toParticipantId: 'orig-1',
    })
    // Zero-point merged duplicate is hidden by default and toggle shows count=1
    expect(wrapper.findAll('tbody tr').length).toBe(1)
    await wrapper.find('.merged-toggle input[type="checkbox"]').setValue(true)
    await flushPromises()
    expect(wrapper.findAll('tbody tr').length).toBe(2)
    // Merged row must not expose QR/Code or Link buttons
    expect(wrapper.findAll('tbody tr')[1].findAll('.recovery-action-btn').length).toBe(0)
  })
})
