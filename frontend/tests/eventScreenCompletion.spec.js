import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import EventScreen from '../src/views/EventScreen.vue'

const mockRouterPush = vi.fn()

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {} }),
  useRouter: () => ({ push: mockRouterPush }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, params) => params ? `${k}:${JSON.stringify(params)}` : k, locale: { value: 'en' } }),
}))

vi.mock('../src/utils', () => ({
  API_BASE_URL: '',
  getUserId: () => 'u1',
  setUserId: vi.fn(),
  newUUID: () => 'u2',
  getUserName: () => 'Alice',
  setUserName: vi.fn(),
  getParticipantSecret: () => 'sec-1',
  setParticipantSecret: vi.fn(),
}))

let wrapper = null
const mountOpts = {
  global: {
    mocks: { $t: (k, params) => params ? `${k}:${JSON.stringify(params)}` : k, $i18n: { locale: 'en' } },
    stubs: {
      AppIcon: true,
      FormModule: {
        props: ['module'],
        emits: ['complete'],
        template: '<div class="form-module-stub" :data-id="module.id"><button class="complete-btn" @click="$emit(\'complete\', {})">Done</button></div>',
      },
    },
  },
}

function stubEventResponse(payload) {
  vi.stubGlobal('fetch', vi.fn((url) => {
    if (url.includes('/participants/join')) {
      return Promise.resolve({ ok: true, json: async () => ({ joinSecret: 'sec-1' }) })
    }
    if (url.includes('/events/e1')) {
      return Promise.resolve({ ok: true, json: async () => payload })
    }
    return Promise.resolve({ ok: false })
  }))
}

beforeEach(() => {
  vi.useFakeTimers()
  mockRouterPush.mockClear()
  sessionStorage.setItem('currentEvent', JSON.stringify({ id: 'e1' }))
  stubEventResponse({
    id: 'e1',
    name: 'Demo Event',
    modules: [
      { id: 'f1', name: 'Form 1', type: 'form', isActive: true, data: {} },
      { id: 'f2', name: 'Form 2', type: 'form', isActive: true, data: {} },
    ],
  })
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  sessionStorage.clear()
  localStorage.clear()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('EventScreen module completion timer (Bug #10)', () => {
  it('clears pending completionTimer when navigating back and opening another module', async () => {
    wrapper = mount(EventScreen, mountOpts)
    await flushPromises()

    const cards = wrapper.findAll('.module-card')
    expect(cards).toHaveLength(2)

    await cards[0].trigger('click')
    await flushPromises()
    expect(wrapper.find('.form-module-stub').attributes('data-id')).toBe('f1')

    await wrapper.find('.complete-btn').trigger('click')
    await flushPromises()

    await wrapper.find('.back-link').trigger('click')
    await flushPromises()
    await wrapper.findAll('.module-card')[1].trigger('click')
    await flushPromises()
    expect(wrapper.find('.form-module-stub').attributes('data-id')).toBe('f2')

    await vi.advanceTimersByTimeAsync(2500)
    await flushPromises()
    expect(wrapper.find('.form-module-stub').exists()).toBe(true)
    expect(wrapper.find('.form-module-stub').attributes('data-id')).toBe('f2')
  })

  it('does not expose a legacy user theme selector or theme classes on EventScreen', async () => {
    localStorage.setItem('userTheme', 'material')
    wrapper = mount(EventScreen, mountOpts)
    await flushPromises()

    expect(wrapper.find('.theme-toggle').exists()).toBe(false)
    expect(wrapper.find('.event-screen').classes()).toEqual(['event-screen'])
  })
})

describe('EventScreen Opus scoreboard and team tab', () => {
  it('hides team scoreboard half and segmented tabs when participant has no team', async () => {
    stubEventResponse({
      id: 'e1',
      name: 'Solo Event',
      participantStatus: { displayName: 'Alice', totalPoints: 80 },
      modules: [{ id: 'q1', name: 'Quiz 1', type: 'quiz', isActive: true, data: {} }],
    })
    wrapper = mount(EventScreen, mountOpts)
    await flushPromises()

    expect(wrapper.find('.scoreboard').classes()).toContain('scoreboard--solo')
    expect(wrapper.find('.score-cell--team').exists()).toBe(false)
    expect(wrapper.find('.segmented-tabs').exists()).toBe(false)
    expect(wrapper.find('.solo-head').exists()).toBe(true)
    expect(wrapper.find('#event-panel-team').exists()).toBe(false)
  })

  it('switches to My team tab with active team details and opens active teams module', async () => {
    stubEventResponse({
      id: 'e1',
      name: 'Youth Night',
      participantStatus: {
        displayName: 'Alice',
        totalPoints: 120,
        team: {
          id: 'blue',
          name: 'Blue',
          color: '#3B82F6',
          score: 145,
          moduleId: 't2',
          moduleName: 'Team Final',
          moduleActive: true,
          members: ['Alice', 'Max', 'Alice'],
          myMemberIndex: 2,
        },
      },
      modules: [
        { id: 'q1', name: 'Round 2 Quiz', type: 'quiz', isActive: true, data: {} },
        { id: 't2', name: 'Team Final', type: 'teams', isActive: true, data: {} },
      ],
    })
    wrapper = mount(EventScreen, mountOpts)
    await flushPromises()

    expect(wrapper.find('.segmented-tabs').exists()).toBe(true)
    expect(wrapper.find('#event-tab-activities').attributes('aria-selected')).toBe('true')

    await wrapper.find('.score-cell--team').trigger('click')
    await flushPromises()

    expect(wrapper.find('#event-tab-team').attributes('aria-selected')).toBe('true')
    expect(wrapper.find('.team-name').text()).toBe('Blue')
    expect(wrapper.find('.team-band-score .score-value').text()).toBe('145')
    expect(wrapper.find('.team-source').text()).toContain('Team Final')

    const rows = wrapper.findAll('.team-roster li')
    expect(rows).toHaveLength(3)
    expect(rows[0].classes()).not.toContain('is-me')
    expect(rows[2].classes()).toContain('is-me')
    expect(rows[2].find('.you-badge').exists()).toBe(true)

    await wrapper.find('.open-team-btn').trigger('click')
    expect(mockRouterPush).toHaveBeenCalledWith('/teams/e1/t2/player')
  })

  it('keeps finished team tab visible without Open activity button and resets if team disappears', async () => {
    let payload = {
      id: 'e1',
      name: 'Youth Night',
      participantStatus: {
        displayName: 'Alice',
        totalPoints: 120,
        team: {
          id: 'blue',
          name: 'Blue',
          color: '#3B82F6',
          score: 145,
          moduleId: 't1',
          moduleName: 'Relay',
          moduleActive: false,
          members: ['Alice', 'Bob'],
          myMemberIndex: 0,
        },
      },
      modules: [],
    }
    vi.stubGlobal('fetch', vi.fn((url) => {
      if (url.includes('/participants/join')) {
        return Promise.resolve({ ok: true, json: async () => ({ joinSecret: 'sec-1' }) })
      }
      if (url.includes('/events/e1')) {
        return Promise.resolve({ ok: true, json: async () => payload })
      }
      return Promise.resolve({ ok: false })
    }))

    wrapper = mount(EventScreen, mountOpts)
    await flushPromises()

    await wrapper.find('#event-tab-team').trigger('click')
    await flushPromises()

    expect(wrapper.find('.status-pill').classes()).toContain('is-off')
    expect(wrapper.find('.open-team-btn').exists()).toBe(false)
    expect(wrapper.find('.team-done-note').exists()).toBe(true)

    payload = {
      id: 'e1',
      name: 'Youth Night',
      participantStatus: { displayName: 'Alice', totalPoints: 120 },
      modules: [],
    }
    await vi.advanceTimersByTimeAsync(3100)
    await flushPromises()

    expect(wrapper.find('#event-panel-team').exists()).toBe(false)
    expect(wrapper.find('.waiting-state').exists()).toBe(true)
  })

  it('opens and cancels leave confirmation sheet before navigating away', async () => {
    stubEventResponse({
      id: 'e1',
      name: 'Youth Night',
      participantStatus: { displayName: 'Alice', totalPoints: 20 },
      modules: [],
    })
    wrapper = mount(EventScreen, { ...mountOpts, attachTo: document.body })
    await flushPromises()

    const leaveBtn = wrapper.find('.leave-icon-btn')
    await leaveBtn.trigger('click')
    expect(wrapper.find('.leave-sheet').exists()).toBe(true)

    await wrapper.find('.sheet-btn-ghost').trigger('click')
    await flushPromises()
    expect(wrapper.find('.leave-sheet').exists()).toBe(false)
    expect(document.activeElement).toBe(leaveBtn.element)
    expect(mockRouterPush).not.toHaveBeenCalled()

    await leaveBtn.trigger('click')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(wrapper.find('.leave-sheet').exists()).toBe(false)
    expect(document.activeElement).toBe(leaveBtn.element)

    await leaveBtn.trigger('click')
    await wrapper.find('.leave-scrim').trigger('click')
    await flushPromises()
    expect(wrapper.find('.leave-sheet').exists()).toBe(false)

    await leaveBtn.trigger('click')
    await wrapper.find('.sheet-btn-danger').trigger('click')
    expect(mockRouterPush).toHaveBeenCalledWith('/')
  })

  it('supports arrow-key tab navigation, root team color fallback, myMemberIndex 0, absent index, emoji initial, and decimal/negative points', async () => {
    stubEventResponse({
      id: 'e1',
      name: 'Youth Night',
      participantStatus: {
        displayName: 'Alice',
        totalPoints: -2.5,
        team: {
          id: 't1',
          name: 'Red',
          color: 'not-a-hex',
          score: 12.25,
          moduleId: 't1',
          moduleName: 'Relay',
          moduleActive: true,
          members: ['🔥Anna', 'Bob'],
          myMemberIndex: 0,
        },
      },
      modules: [{ id: 't1', name: 'Relay', type: 'teams', isActive: true, data: {} }],
    })
    wrapper = mount(EventScreen, { ...mountOpts, attachTo: document.body })
    await flushPromises()

    expect(wrapper.find('.event-screen').attributes('style')).toContain('--team-color: #3B82F6')
    expect(wrapper.find('.score-cell--me .score-value').text()).toBe('-2.5')
    expect(wrapper.find('.score-cell--team .score-value').text()).toBe('12.25')

    await wrapper.find('.segmented-tabs').trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(wrapper.find('#event-tab-team').attributes('aria-selected')).toBe('true')
    const rows = wrapper.findAll('.team-roster li')
    expect(rows[0].classes()).toContain('is-me')
    expect(rows[0].find('.you-badge').exists()).toBe(true)
    expect(rows[0].find('.member-avatar').text()).toBe('🔥')
    expect(rows[1].classes()).not.toContain('is-me')

    await wrapper.find('.segmented-tabs').trigger('keydown', { key: 'ArrowLeft' })
    await flushPromises()
    expect(wrapper.find('#event-tab-activities').attributes('aria-selected')).toBe('true')

    wrapper.unmount()
    stubEventResponse({
      id: 'e1',
      name: 'Youth Night',
      participantStatus: {
        displayName: 'Alice',
        totalPoints: 0,
        team: {
          id: 't2',
          name: 'Green',
          color: '#22C55E',
          score: 0,
          moduleId: 't2',
          moduleName: 'Relay',
          moduleActive: false,
          members: ['Anna', 'Bob'],
        },
      },
      modules: [],
    })
    wrapper = mount(EventScreen, mountOpts)
    await flushPromises()
    expect(wrapper.find('.event-screen').attributes('style')).toContain('--team-color: #22C55E')
    await wrapper.find('#event-tab-team').trigger('click')
    expect(wrapper.findAll('.you-badge')).toHaveLength(0)
  })
})
