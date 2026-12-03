import test from 'node:test'
import assert from 'node:assert/strict'
import { session, loadSession, loadAuthMode, signOut, listAdminUsers, setAdminStatus, updateAdminUser, ROLE_RANK, hasMinRole, isHostOrAbove, isAdminOrAbove, isOwner } from '../src/session.js'

test('role helpers enforce the owner > admin > host hierarchy', () => {
  assert.deepEqual(ROLE_RANK, { host: 1, admin: 2, owner: 3 })

  assert.equal(hasMinRole('owner', 'host'), true)
  assert.equal(hasMinRole('owner', 'admin'), true)
  assert.equal(hasMinRole('owner', 'owner'), true)
  assert.equal(hasMinRole('admin', 'host'), true)
  assert.equal(hasMinRole('admin', 'admin'), true)
  assert.equal(hasMinRole('admin', 'owner'), false)
  assert.equal(hasMinRole('host', 'host'), true)
  assert.equal(hasMinRole('host', 'admin'), false)
  assert.equal(hasMinRole('host', 'owner'), false)

  // Unknown roles and unknown requirements never pass.
  assert.equal(hasMinRole('member', 'host'), false)
  assert.equal(hasMinRole('', 'host'), false)
  assert.equal(hasMinRole('owner', 'superuser'), false)
  assert.equal(hasMinRole('owner', ''), false)

  // Users may be passed directly.
  assert.equal(hasMinRole({ role: 'admin' }, 'host'), true)
  assert.equal(hasMinRole({ role: 'admin' }, 'owner'), false)
  assert.equal(hasMinRole(null, 'host'), false)
  assert.equal(hasMinRole({ }, 'host'), false)

  assert.equal(isHostOrAbove({ role: 'host' }), true)
  assert.equal(isHostOrAbove({ role: 'owner' }), true)
  assert.equal(isHostOrAbove({ role: 'member' }), false)
  assert.equal(isAdminOrAbove({ role: 'host' }), false)
  assert.equal(isAdminOrAbove({ role: 'admin' }), true)
  assert.equal(isAdminOrAbove({ role: 'owner' }), true)
  assert.equal(isOwner({ role: 'admin' }), false)
  assert.equal(isOwner({ role: 'owner' }), true)
  assert.equal(isOwner(null), false)
})

test('updateAdminUser sends status and/or role with the session CSRF token', async () => {
  const original = global.fetch
  const calls = []
  session.csrfToken = 'role-csrf'
  global.fetch = async (url, options) => {
    calls.push({ url, options })
    if (JSON.parse(options.body).status === 'nope') {
      return new Response('Invalid status', { status: 400 })
    }
    return new Response(null, { status: 204 })
  }
  try {
    await updateAdminUser('user-3', { status: 'active', role: 'admin' })
    await setAdminStatus('user-3', 'disabled')
    await updateAdminUser('user-4', { role: 'host' })

    assert.equal(calls.length, 3)
    assert.equal(calls[0].url, '/auth/users/user-3')
    assert.equal(calls[0].options.method, 'PATCH')
    assert.equal(calls[0].options.headers['X-CSRF-Token'], 'role-csrf')
    assert.deepEqual(JSON.parse(calls[0].options.body), { status: 'active', role: 'admin' })
    assert.deepEqual(JSON.parse(calls[1].options.body), { status: 'disabled' })
    assert.deepEqual(JSON.parse(calls[2].options.body), { role: 'host' })

    await assert.rejects(updateAdminUser('user-3', { status: 'nope' }), /User update failed/)
  } finally {
    global.fetch = original
    calls.length = 0
  }
})

test('restores the server session and CSRF token', async () => {
  session.loaded = false
  const original = global.fetch
  global.fetch = async (url) => {
    assert.equal(url, '/auth/me')
    return new Response(JSON.stringify({ user: { id: 'user-1', role: 'owner', status: 'active' }, csrfToken: 'csrf-1', expiresAt: '2030-01-01T00:00:00Z' }), { status: 200 })
  }
  try {
    const user = await loadSession(true)
    assert.equal(user.role, 'owner')
    assert.equal(session.csrfToken, 'csrf-1')
  } finally { global.fetch = original }
})

test('expired sessions clear local state and logout sends CSRF', async () => {
  const original = global.fetch
  global.fetch = async () => new Response('', { status: 401 })
  try {
    assert.equal(await loadSession(true), null)
    assert.equal(session.csrfToken, '')
  } finally { global.fetch = original }

  session.csrfToken = 'logout-csrf'
  session.user = { id: 'user-1' }
  global.fetch = async (url, options) => {
    assert.equal(url, '/auth/logout')
    assert.equal(options.headers['X-CSRF-Token'], 'logout-csrf')
    return new Response(null, { status: 204 })
  }
  try {
    await signOut()
    assert.equal(session.user, null)
    assert.equal(session.csrfToken, '')
  } finally { global.fetch = original }
})

test('login mode is loaded from backend configuration', async () => {
  session.mode = null
  const original = global.fetch
  global.fetch = async (url) => {
    assert.equal(url, '/auth/config')
    return new Response(JSON.stringify({ mode: 'google' }), { status: 200 })
  }
  try { assert.equal(await loadAuthMode(), 'google') }
  finally { global.fetch = original }
})

test('invalid auth configuration fails without caching a mode and can be retried', async () => {
  session.mode = null
  const original = global.fetch
  try {
    for (const data of [{ message: 'Hello from Go Backend!' }, { mode: 'unknown' }, null]) {
      global.fetch = async () => new Response(JSON.stringify(data), { status: 200 })
      await assert.rejects(loadAuthMode(), /Authentication configuration unavailable/)
      assert.equal(session.mode, null)
    }
    global.fetch = async () => new Response(JSON.stringify({ mode: 'dev' }), { status: 200 })
    assert.equal(await loadAuthMode(), 'dev')
  } finally {
    global.fetch = original
    session.mode = null
  }
})

test('pending account becomes active after owner approval', async () => {
  const original = global.fetch
  let status = 'pending'
  global.fetch = async () => new Response(JSON.stringify({ user: { id: 'user-2', role: 'admin', status }, csrfToken: 'csrf-2' }), { status: 200 })
  try {
    assert.equal((await loadSession(true)).status, 'pending')
    status = 'active'
    assert.equal((await loadSession(true)).status, 'active')
    assert.equal(session.user.id, 'user-2')
  } finally { global.fetch = original }
})

test('transient session failures remain retryable', async () => {
  const original = global.fetch
  session.loaded = false
  let calls = 0
  global.fetch = async () => {
    calls++
    if (calls === 1) return new Response('unavailable', { status: 503 })
    return new Response(JSON.stringify({ user: { id: 'restored', status: 'active' }, csrfToken: 'csrf' }), { status: 200 })
  }
  try {
    await assert.rejects(loadSession(true), /Session unavailable/)
    assert.equal(session.loaded, false)
    assert.equal((await loadSession()).id, 'restored')
    assert.equal(calls, 2)
  } finally { global.fetch = original }
})

test('a stale load cannot restore a signed-out session', async () => {
  const original = global.fetch
  let resolveLoad
  global.fetch = (url) => url === '/auth/logout'
    ? Promise.resolve(new Response(null, { status: 204 }))
    : new Promise(resolve => { resolveLoad = resolve })
  try {
    const pending = loadSession(true)
    await signOut()
    resolveLoad(new Response(JSON.stringify({ user: { id: 'stale' } }), { status: 200 }))
    await pending
    assert.equal(session.user, null)
  } finally { global.fetch = original }
})

test('owner management uses session CSRF and updates only the selected user', async () => {
  const original = global.fetch
  session.csrfToken = 'owner-csrf'
  global.fetch = async (url, options) => {
    if (url === '/auth/users?page=0') {
      assert.equal(options.cache, 'no-store')
      return new Response(JSON.stringify({ users: [{ id: 'user-2', status: 'pending' }], hasMore: false }), { status: 200 })
    }
    assert.equal(url, '/auth/users/user-2')
    assert.equal(options.method, 'PATCH')
    assert.equal(options.headers['X-CSRF-Token'], 'owner-csrf')
    assert.deepEqual(JSON.parse(options.body), { status: 'active' })
    return new Response(null, { status: 204 })
  }
  try {
    const result = await listAdminUsers()
    assert.equal(result.users[0].status, 'pending')
    await setAdminStatus(result.users[0].id, 'active')
  } finally { global.fetch = original }
})
