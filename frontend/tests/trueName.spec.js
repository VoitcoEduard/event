import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

import i18n from '../src/i18n.js'
import TrueNameScreen from '../src/views/TrueNameScreen.vue'

const wrappers = []

function track(wrapper) {
  wrappers.push(wrapper)
  return wrapper
}

function makeRouter(initialPath = '/play/true-name') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/play', name: 'solo-hub', component: { template: '<div />' } },
      { path: '/play/true-name', name: 'bible-true-name', component: TrueNameScreen }
    ]
  })
  router.push(initialPath)
  return router
}

function jsonResponse(data, status = 200) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json' }
  })
}

const SAMPLE_META = {
  lang: 'en',
  translation: 'KJV',
  topic: 'people',
  totalItems: 60,
  counts: { easy: 20, medium: 20, hard: 20 },
  topics: ['people', 'other'],
  topicCounts: {
    people: { totalItems: 60, counts: { easy: 20, medium: 20, hard: 20 } },
    other: { totalItems: 36, counts: { easy: 12, medium: 12, hard: 12 } }
  },
  modes: ['ladder', 'random', 'easy', 'medium', 'hard']
}

beforeEach(() => {
  i18n.global.locale.value = 'en'
})

afterEach(() => {
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('TrueNameScreen topic sections', () => {
  it('defaults to People section (60) and updates counts immediately when switching to Places & Other (36)', async () => {
    const fetchMock = vi.fn(async (url) => {
      if (url.startsWith('/solo/builtin/true-name/meta')) return jsonResponse(SAMPLE_META)
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(TrueNameScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    const peopleBtn = wrapper.find('[data-testid="true-name-topic-people"]')
    const otherBtn = wrapper.find('[data-testid="true-name-topic-other"]')

    expect(peopleBtn.exists()).toBe(true)
    expect(otherBtn.exists()).toBe(true)
    expect(peopleBtn.attributes('aria-pressed')).toBe('true')
    expect(otherBtn.attributes('aria-pressed')).toBe('false')
    expect(peopleBtn.text()).toContain('60')
    expect(otherBtn.text()).toContain('36')

    expect(wrapper.find('.sg-meta-count').text()).toContain('60')
    expect(wrapper.findAll('.sg-meta-count')).toHaveLength(1)
    expect(wrapper.find('[data-testid="true-name-mode-easy"]').text()).toContain('20')

    const metaCallsBefore = fetchMock.mock.calls.filter(([u]) => String(u).includes('/meta')).length

    await otherBtn.trigger('click')
    expect(peopleBtn.attributes('aria-pressed')).toBe('false')
    expect(otherBtn.attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('.sg-meta-count').text()).toContain('36')
    expect(wrapper.find('[data-testid="true-name-mode-easy"]').text()).toContain('12')

    const metaCallsAfter = fetchMock.mock.calls.filter(([u]) => String(u).includes('/meta')).length
    expect(metaCallsAfter).toBe(metaCallsBefore)
  })

  it('starts a default People session without category badge and uses people prompt', async () => {
    const fetchMock = vi.fn(async (url, opts) => {
      if (url.startsWith('/solo/builtin/true-name/meta')) return jsonResponse(SAMPLE_META)
      if (url === '/solo/builtin/true-name/sessions' && opts?.method === 'POST') {
        const body = JSON.parse(opts.body)
        expect(body).toEqual({ lang: 'en', mode: 'ladder', topic: 'people' })
        return jsonResponse({
          sessionId: 'sess-1',
          sessionToken: 'tok-1',
          lang: 'en',
          translation: 'KJV',
          topic: 'people',
          mode: 'ladder',
          totalRounds: 12,
          round: {
            roundIndex: 0,
            totalRounds: 12,
            name: 'Mephibosheth',
            difficulty: 'easy',
            category: 'person'
          }
        }, 201)
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(TrueNameScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="true-name-start-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="true-name-playing"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="true-name-display"]').text()).toBe('Mephibosheth')
    expect(wrapper.find('[data-testid="true-name-prompt-label"]').text()).toBe("Is this a real biblical person's name?")
    expect(wrapper.find('[data-testid="true-name-category-badge"]').exists()).toBe(false)
  })

  it('starts an Other session with category badge and places/terms prompt', async () => {
    const fetchMock = vi.fn(async (url, opts) => {
      if (url.startsWith('/solo/builtin/true-name/meta')) return jsonResponse(SAMPLE_META)
      if (url === '/solo/builtin/true-name/sessions' && opts?.method === 'POST') {
        const body = JSON.parse(opts.body)
        expect(body).toEqual({ lang: 'en', mode: 'ladder', topic: 'other' })
        return jsonResponse({
          sessionId: 'sess-2',
          sessionToken: 'tok-2',
          lang: 'en',
          translation: 'KJV',
          topic: 'other',
          mode: 'ladder',
          totalRounds: 12,
          round: {
            roundIndex: 0,
            totalRounds: 12,
            name: 'Gethsemane',
            difficulty: 'easy',
            category: 'place'
          }
        }, 201)
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(TrueNameScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="true-name-topic-other"]').trigger('click')
    await wrapper.find('[data-testid="true-name-start-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="true-name-playing"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="true-name-display"]').text()).toBe('Gethsemane')
    expect(wrapper.find('[data-testid="true-name-prompt-label"]').text()).toBe('Is this a real biblical place or term?')
    expect(wrapper.find('[data-testid="true-name-category-badge"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="true-name-category-badge"]').text()).toBe('Place')
  })
})
