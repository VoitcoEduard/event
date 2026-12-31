import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { ref, nextTick } from 'vue'
import en from '../src/locales/en.json'

const harness = vi.hoisted(() => ({
  state: null,
  claimRole: vi.fn(async () => {}),
}))

vi.mock('../src/services/teamsActivity', () => ({
  teamsActivity: {
    state: vi.fn(async () => harness.state),
    claimRole: (...args) => harness.claimRole(...args),
  },
}))

const { useTeamModeRights } = await import('../src/composables/useTeamModeRights.js')
const { default: TeamModeBanner } = await import('../src/components/TeamModeBanner.vue')

function i18n() {
  return createI18n({ legacy: false, locale: 'en', messages: { en } })
}

function teamsState(myRoleId) {
  return {
    myTeamId: 'blue',
    myRoleId,
    teams: [{
      id: 'blue', name: 'Blue', color: '#3B82F6',
      roleSlots: [{ roleId: 'responder', holderName: myRoleId === 'responder' ? '' : 'Anna' }],
    }],
  }
}

describe('useTeamModeRights', () => {
  beforeEach(() => {
    harness.claimRole.mockClear()
    vi.useFakeTimers()
  })

  it('derives responder and member rights from the source activity', async () => {
    harness.state = teamsState('responder')
    const rights = useTeamModeRights('e1', ref('relay'), ref('responder'))
    await flushPromises()
    expect(rights.hasTeam.value).toBe(true)
    expect(rights.teamName.value).toBe('Blue')
    expect(rights.isResponder.value).toBe(true)

    harness.state = teamsState('')
    await rights.refresh()
    expect(rights.isResponder.value).toBe(false)
    expect(rights.responderName.value).toBe('Anna')

    await rights.claim()
    expect(harness.claimRole).toHaveBeenCalledWith('e1', 'relay', 'responder')
    vi.useRealTimers()
  })

  it('stays disabled without a source module', async () => {
    harness.state = teamsState('responder')
    const rights = useTeamModeRights('e1', ref(''), ref('responder'))
    await flushPromises()
    expect(rights.hasTeam.value).toBe(false)
    await nextTick()
    vi.useRealTimers()
  })
})

describe('TeamModeBanner', () => {
  it('renders nothing without a team', () => {
    const wrapper = mount(TeamModeBanner, { props: { hasTeam: false }, global: { plugins: [i18n()] } })
    expect(wrapper.find('.team-mode-banner').exists()).toBe(false)
  })

  it('shows responder status and claim button for members', async () => {
    const wrapper = mount(TeamModeBanner, {
      props: { hasTeam: true, teamName: 'Blue', teamColor: '#3B82F6', isResponder: false, responderName: 'Anna' },
      global: { plugins: [i18n()] },
    })
    expect(wrapper.text()).toContain('Blue')
    expect(wrapper.text()).toContain('Anna')
    await wrapper.find('.team-mode-claim').trigger('click')
    expect(wrapper.emitted('claim')).toBeTruthy()
  })

  it('hides the claim button for the responder', () => {
    const wrapper = mount(TeamModeBanner, {
      props: { hasTeam: true, teamName: 'Blue', isResponder: true },
      global: { plugins: [i18n()] },
    })
    expect(wrapper.find('.team-mode-claim').exists()).toBe(false)
    expect(wrapper.text()).toContain('responder')
  })
})
