import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { flushPromises, mount } from '@vue/test-utils'
import i18n from '../src/i18n.js'
import { session } from '../src/session.js'
import RequestAccessScreen from '../src/views/RequestAccessScreen.vue'
import AdminUsersScreen from '../src/views/AdminUsersScreen.vue'

const toastMock = { success: vi.fn(), error: vi.fn(), info: vi.fn() }
vi.mock('../src/composables/useToast', () => ({ useToast: () => toastMock }))

function makeRouter(initialPath = '/request-access') {
  const Dummy = defineComponent({ template: '<div />' })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/games', component: Dummy },
      { path: '/request-access', component: Dummy },
      { path: '/admin/events', component: Dummy },
      { path: '/admin/library/:tab', component: Dummy },
      { path: '/admin/solo', component: Dummy },
      { path: '/admin/users', component: Dummy },
      { path: '/login', component: Dummy },
    ],
  })
  return router.push(initialPath).then(() => router.isReady()).then(() => router)
}

const wrappers = []
function track(w) {
  wrappers.push(w)
  return w
}

beforeEach(() => {
  i18n.global.locale.value = 'en'
  session.loaded = true
  session.user = { id: 'u-host', role: 'host', status: 'active' }
  session.csrfToken = 'csrf-test'
  session.pendingAccessRequests = 0
  toastMock.success.mockClear()
  toastMock.error.mockClear()
})

afterEach(() => {
  while (wrappers.length) wrappers.pop().unmount()
  session.user = null
  session.pendingAccessRequests = 0
  vi.unstubAllGlobals()
})

describe('RequestAccessScreen', () => {
  it('lets a host submit an admin access request and then shows pending state with withdraw', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url === '/auth/access-request' && (!opts.method || opts.method === 'GET')) {
        return new Response(JSON.stringify({ request: null }), { status: 200 })
      }
      if (url === '/auth/access-request' && opts.method === 'POST') {
        const body = JSON.parse(opts.body)
        expect(opts.headers['X-CSRF-Token']).toBe('csrf-test')
        expect(body).toEqual({ organization: 'Youth Group', message: 'Hosting our autumn camp' })
        return new Response(JSON.stringify({
          request: {
            id: 'req-1',
            status: 'pending',
            organization: body.organization,
            message: body.message,
            createdAt: '2026-12-25T15:00:00Z'
          }
        }), { status: 201 })
      }
      if (url === '/auth/access-request' && opts.method === 'DELETE') {
        expect(opts.headers['X-CSRF-Token']).toBe('csrf-test')
        return new Response(null, { status: 204 })
      }
      return new Response('not found', { status: 404 })
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = await makeRouter('/request-access')
    const wrapper = track(mount(RequestAccessScreen, { global: { plugins: [i18n, router] } }))
    await flushPromises()

    expect(wrapper.find('form.request-form').exists()).toBe(true)

    await wrapper.find('#access-request-org').setValue('Youth Group')
    await wrapper.find('#access-request-message').setValue('Hosting our autumn camp')
    await wrapper.find('form.request-form').trigger('submit')
    await flushPromises()

    expect(wrapper.find('.status-card--pending').exists()).toBe(true)
    expect(wrapper.text()).toContain('Youth Group')
    expect(wrapper.text()).toContain('Hosting our autumn camp')

    await wrapper.find('.danger-btn').trigger('click')
    await flushPromises()

    expect(wrapper.find('form.request-form').exists()).toBe(true)
  })

  it('shows owner review note on a denied request and allows submitting again', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify({
      request: {
        id: 'req-denied',
        status: 'denied',
        message: 'Need admin',
        reviewNote: 'Please mention your event date',
        reviewedAt: '2026-12-25T16:00:00Z'
      }
    }), { status: 200 })))

    const router = await makeRouter('/request-access')
    const wrapper = track(mount(RequestAccessScreen, { global: { plugins: [i18n, router] } }))
    await flushPromises()

    expect(wrapper.find('.status-card--denied').exists()).toBe(true)
    expect(wrapper.text()).toContain('Please mention your event date')
    expect(wrapper.find('form.request-form').exists()).toBe(true)
  })
})

describe('AdminUsersScreen owner access-request queue', () => {
  it('lists pending access requests and promotes user to admin on approval', async () => {
    session.user = { id: 'u-owner', role: 'owner', status: 'active' }
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url === '/auth/users?page=0') {
        return new Response(JSON.stringify({
          users: [{ id: 'u-host', name: 'Alice', email: 'alice@example.com', role: 'host', status: 'active' }],
          hasMore: false
        }), { status: 200 })
      }
      if (url === '/auth/access-requests?status=pending') {
        return new Response(JSON.stringify({
          requests: [{
            id: 'req-42',
            userId: 'u-host',
            userName: 'Alice',
            userEmail: 'alice@example.com',
            status: 'pending',
            organization: 'Youth Camp',
            message: 'Need multi-module event',
            createdAt: '2026-12-25T15:00:00Z'
          }],
          pendingCount: 1
        }), { status: 200 })
      }
      if (url === '/auth/access-requests/req-42/decision' && opts.method === 'POST') {
        const body = JSON.parse(opts.body)
        expect(opts.headers['X-CSRF-Token']).toBe('csrf-test')
        expect(body).toEqual({ decision: 'approved', reviewNote: 'Welcome!' })
        return new Response(JSON.stringify({ request: { id: 'req-42', status: 'approved' } }), { status: 200 })
      }
      return new Response('not found', { status: 404 })
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = await makeRouter('/admin/users')
    const wrapper = track(mount(AdminUsersScreen, { global: { plugins: [i18n, router] } }))
    await flushPromises()

    expect(wrapper.find('.requests-section').exists()).toBe(true)
    expect(wrapper.text()).toContain('Youth Camp')
    expect(wrapper.text()).toContain('Need multi-module event')
    expect(session.pendingAccessRequests).toBe(1)

    await wrapper.find('.review-note-input').setValue('Welcome!')
    await wrapper.find('.approve-request-btn').trigger('click')
    await flushPromises()

    expect(wrapper.find('.requests-section').exists()).toBe(false)
    expect(session.pendingAccessRequests).toBe(0)
    expect(wrapper.find('#role-select-u-host').element.value).toBe('admin')
  })
})
