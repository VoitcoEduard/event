import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { flushPromises, mount } from '@vue/test-utils'
import i18n from '../src/i18n.js'
import { clearDialogQueue } from '../src/composables/useDialog.js'
import { session } from '../src/session.js'
import AppDialogHost from '../src/components/AppDialogHost.vue'
import Toast from '../src/components/Toast.vue'
import AdminScreen from '../src/views/AdminScreen.vue'
import AdminEventDetailsScreen from '../src/views/AdminEventDetailsScreen.vue'
import QuizLibraryScreen from '../src/views/QuizLibraryScreen.vue'
import GamesLibraryScreen from '../src/views/GamesLibraryScreen.vue'

function makeRouter(initialPath = '/admin/events') {
  const Dummy = defineComponent({ template: '<div />' })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: Dummy },
      { path: '/login', component: Dummy },
      { path: '/games', name: 'games-library', component: Dummy },
      { path: '/games/new/:tab', component: Dummy },
      { path: '/games/:tab/:templateId/edit', component: Dummy },
      { path: '/admin/events', name: 'admin-events', component: Dummy },
      { path: '/admin/events/:eventId', name: 'admin-event-details', component: Dummy },
      { path: '/admin/events/:eventId/modules/:moduleId/edit', component: Dummy },
      { path: '/admin/events/:eventId/modules/:moduleId/host', component: Dummy },
      { path: '/admin/events/:eventId/projector', component: Dummy },
      { path: '/admin/events/:eventId/data', component: Dummy },
      { path: '/admin/library/:tab', name: 'admin-library', component: Dummy },
      { path: '/admin/library/:tab/new', component: Dummy },
      { path: '/admin/library/:tab/:templateId/edit', component: Dummy },
      { path: '/admin/users', component: Dummy }
    ]
  })
  return router.push(initialPath).then(() => router.isReady()).then(() => router)
}

const wrappers = []
function track(wrapper) {
  wrappers.push(wrapper)
  return wrapper
}

const SAMPLE_TEMPLATES = [
  {
    id: 'tpl-q1',
    name: 'Bible Trivia',
    description: 'Warmup quiz',
    moduleType: 'quiz',
    visibility: 'public',
    data: { questions: [{ id: 'q1', text: 'Question 1' }, { id: 'q2', text: 'Question 2' }] }
  },
  {
    id: 'tpl-wp1',
    name: 'Find Mistakes',
    description: 'Visual puzzle',
    moduleType: 'wrong_pictures',
    visibility: 'public',
    data: { questions: [{ id: 'r1', text: 'Round 1' }] }
  },
  {
    id: 'tpl-f1',
    name: 'Feedback Survey',
    description: 'Post-event form',
    moduleType: 'form',
    visibility: 'public',
    data: { timeline: [{ id: 's1', type: 'field' }] }
  }
]

beforeEach(() => {
  i18n.global.locale.value = 'en'
  sessionStorage.clear()
  clearDialogQueue()
  session.loaded = true
  session.user = { id: 'admin-1', role: 'admin', status: 'active' }
  session.csrfToken = 'csrf-123'
  vi.restoreAllMocks()
})

afterEach(() => {
  clearDialogQueue()
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
  document.body.innerHTML = ''
  vi.unstubAllGlobals()
})

describe('Library preset import & creation flows', () => {
  it('AdminScreen lets admins select multiple library templates when creating a new event', async () => {
    const router = await makeRouter('/admin/events')
    const fetchMock = vi.fn((url, opts = {}) => {
      if (url === '/events' && (!opts.method || opts.method === 'GET')) {
        return Promise.resolve({ ok: true, json: async () => [] })
      }
      if (url === '/templates') {
        return Promise.resolve({ ok: true, json: async () => SAMPLE_TEMPLATES })
      }
      if (url === '/events' && opts.method === 'POST') {
        return Promise.resolve({ ok: true, json: async () => ({ id: 'ev-new', name: 'Camp Night' }) })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = track(mount(AdminScreen, {
      attachTo: document.body,
      global: { plugins: [i18n, router] }
    }))
    await flushPromises()

    await wrapper.find('.create-toggle-btn').trigger('click')
    await flushPromises()

    expect(wrapper.findAll('.picker-item').length).toBe(3)

    await wrapper.find('[data-template-id="tpl-q1"]').trigger('click')
    await wrapper.find('[data-template-id="tpl-wp1"]').trigger('click')
    expect(wrapper.find('.library-import-badge').text()).toContain('2')

    await wrapper.find('#admin-event-name').setValue('Camp Night')
    await wrapper.find('form.form-card').trigger('submit')
    await flushPromises()

    const postCall = fetchMock.mock.calls.find(([u, o]) => u === '/events' && o?.method === 'POST')
    expect(postCall).toBeTruthy()
    const payload = JSON.parse(postCall[1].body)
    expect(payload.name).toBe('Camp Night')
    expect(payload.templateIds).toEqual(['tpl-q1', 'tpl-wp1'])
  })

  it('AdminEventDetailsScreen imports multiple templates from library and saves an existing module as a library preset', async () => {
    const router = await makeRouter('/admin/events/ev-1')
    const eventObj = {
      id: 'ev-1',
      name: 'Youth Evening',
      pin: '123456',
      isActive: false,
      modules: [
        {
          id: 'mod-1',
          type: 'quiz',
          name: 'Opening Quiz',
          isActive: false,
          data: { questions: [{ id: 'q1', text: 'Who built the ark?', type: 'classic' }] }
        }
      ]
    }
    const fetchMock = vi.fn((url, opts = {}) => {
      if (url === '/events/ev-1' && (!opts.method || opts.method === 'GET')) {
        return Promise.resolve({ ok: true, json: async () => eventObj })
      }
      if (url === '/templates' && (!opts.method || opts.method === 'GET')) {
        return Promise.resolve({ ok: true, json: async () => SAMPLE_TEMPLATES })
      }
      if (url === '/events/ev-1/modules/import-templates' && opts.method === 'POST') {
        return Promise.resolve({
          ok: true,
          json: async () => ({ modules: [{ id: 'mod-2', name: 'Bible Trivia' }, { id: 'mod-3', name: 'Feedback Survey' }] })
        })
      }
      if (url === '/templates' && opts.method === 'POST') {
        return Promise.resolve({ ok: true, json: async () => ({ id: 'tpl-saved', name: 'Saved Opening Quiz' }) })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)

    track(mount(AppDialogHost, { attachTo: document.body, global: { plugins: [i18n] } }))
    track(mount(Toast, { attachTo: document.body, global: { plugins: [i18n] } }))
    const wrapper = track(mount(AdminEventDetailsScreen, {
      attachTo: document.body,
      global: { plugins: [i18n, router] }
    }))
    await flushPromises()

    // 1. Open Import from Library modal and import two templates
    await wrapper.find('.import-library-button').trigger('click')
    await flushPromises()

    const qItem = document.body.querySelector('.import-library-dialog [data-template-id="tpl-q1"]')
    const fItem = document.body.querySelector('.import-library-dialog [data-template-id="tpl-f1"]')
    expect(qItem).toBeTruthy()
    expect(fItem).toBeTruthy()
    qItem.click()
    await flushPromises()
    fItem.click()
    await flushPromises()

    const submitBtn = document.body.querySelector('.import-library-dialog .import-submit-btn')
    expect(submitBtn.disabled).toBe(false)
    submitBtn.click()
    await flushPromises()

    const importCall = fetchMock.mock.calls.find(([u, o]) => u === '/events/ev-1/modules/import-templates' && o?.method === 'POST')
    expect(importCall).toBeTruthy()
    expect(JSON.parse(importCall[1].body)).toEqual({ templateIds: ['tpl-q1', 'tpl-f1'] })

    // 2. Save existing quiz module to library as a preset
    await wrapper.find('.save-library-btn').trigger('click')
    await flushPromises()

    const promptInput = document.body.querySelector('.app-dialog-input')
    expect(promptInput).toBeTruthy()
    promptInput.value = 'Saved Opening Quiz'
    promptInput.dispatchEvent(new Event('input'))
    document.body.querySelector('.app-dialog-btn--primary').click()
    await flushPromises()

    const saveTplCall = fetchMock.mock.calls.find(([u, o]) => u === '/templates' && o?.method === 'POST')
    expect(saveTplCall).toBeTruthy()
    const savedBody = JSON.parse(saveTplCall[1].body)
    expect(savedBody.name).toBe('Saved Opening Quiz')
    expect(savedBody.moduleType).toBe('quiz')
    expect(savedBody.data.questions).toHaveLength(1)
  })

  it('QuizLibraryScreen adds a library template directly into an existing event', async () => {
    const router = await makeRouter('/admin/library/quizzes')
    const fetchMock = vi.fn((url, opts = {}) => {
      if (url === '/templates') {
        return Promise.resolve({ ok: true, json: async () => SAMPLE_TEMPLATES })
      }
      if (url === '/events' && (!opts.method || opts.method === 'GET')) {
        return Promise.resolve({
          ok: true,
          json: async () => [
            { id: 'ev-10', name: 'Friday Night', pin: '654321', isActive: true, modules: [{ id: 'w1' }] }
          ]
        })
      }
      if (url === '/events/ev-10/modules/import-templates' && opts.method === 'POST') {
        return Promise.resolve({ ok: true, json: async () => ({ modules: [{ id: 'm-new', name: 'Round 1 Trivia' }] }) })
      }
      return Promise.resolve({ ok: true, json: async () => [] })
    })
    vi.stubGlobal('fetch', fetchMock)

    track(mount(Toast, { attachTo: document.body, global: { plugins: [i18n] } }))
    const wrapper = track(mount(QuizLibraryScreen, {
      attachTo: document.body,
      global: { plugins: [i18n, router] }
    }))
    await flushPromises()

    await wrapper.find('.add-event-btn').trigger('click')
    await flushPromises()

    const nameInput = document.body.querySelector('#add-to-event-module-name')
    expect(nameInput.value).toBe('Bible Trivia')
    nameInput.value = 'Round 1 Trivia'
    nameInput.dispatchEvent(new Event('input'))

    const eventOption = document.body.querySelector('.add-to-event-dialog [data-event-id="ev-10"]')
    expect(eventOption).toBeTruthy()
    eventOption.click()
    await flushPromises()

    document.body.querySelector('.add-to-event-dialog .submit-btn').click()
    await flushPromises()

    const importCall = fetchMock.mock.calls.find(([u, o]) => u === '/events/ev-10/modules/import-templates' && o?.method === 'POST')
    expect(importCall).toBeTruthy()
    expect(JSON.parse(importCall[1].body)).toEqual({
      templateIds: ['tpl-q1'],
      name: 'Round 1 Trivia'
    })
  })

  it('GamesLibraryScreen shows Add to Event for admins and hides it for non-admin hosts', async () => {
    const router = await makeRouter('/games')
    const fetchMock = vi.fn((url) => {
      if (url === '/templates') {
        return Promise.resolve({ ok: true, json: async () => SAMPLE_TEMPLATES })
      }
      if (url === '/quick-games/active') {
        return Promise.resolve({ ok: true, json: async () => [] })
      }
      if (url === '/events') {
        return Promise.resolve({ ok: true, json: async () => [] })
      }
      return Promise.resolve({ ok: true, json: async () => ({}) })
    })
    vi.stubGlobal('fetch', fetchMock)

    const adminWrapper = track(mount(GamesLibraryScreen, {
      attachTo: document.body,
      global: { plugins: [i18n, router] }
    }))
    await flushPromises()
    expect(adminWrapper.find('.card-add-event-btn').exists()).toBe(true)

    session.user = { id: 'host-1', role: 'host', status: 'active' }
    const hostWrapper = track(mount(GamesLibraryScreen, {
      attachTo: document.body,
      global: { plugins: [i18n, router] }
    }))
    await flushPromises()
    expect(hostWrapper.find('.card-add-event-btn').exists()).toBe(false)
  })
})
