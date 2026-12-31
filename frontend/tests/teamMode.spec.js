import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { ref, nextTick } from 'vue'
import en from '../src/locales/en.json'

const harness = vi.hoisted(() => ({
  state: null,
  claimRole: vi.fn(async () => {}),
  releaseRole: vi.fn(async () => {}),
  claimModuleResponder: vi.fn(async () => ({
    myTeamId: 'blue',
    isModuleResponder: true,
    moduleResponderName: 'Bob',
    teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', roleSlots: [] }],
  })),
  releaseModuleResponder: vi.fn(async () => ({
    myTeamId: 'blue',
    isModuleResponder: false,
    moduleResponderName: '',
    teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', roleSlots: [] }],
  })),
}))

vi.mock('../src/services/teamsActivity', () => ({
  teamsActivity: {
    state: vi.fn(async () => harness.state),
    claimRole: (...args) => harness.claimRole(...args),
    releaseRole: (...args) => harness.releaseRole(...args),
    claimModuleResponder: (...args) => harness.claimModuleResponder(...args),
    releaseModuleResponder: (...args) => harness.releaseModuleResponder(...args),
  },
}))

const { useTeamModeRights } = await import('../src/composables/useTeamModeRights.js')
const { default: TeamModeBanner } = await import('../src/components/TeamModeBanner.vue')
const { default: TeamModeSettings } = await import('../src/components/TeamModeSettings.vue')
const { default: MapCoordinatePicker } = await import('../src/components/MapCoordinatePicker.vue')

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

  it('requires confirmation before taking over an occupied role, and claims directly when free', async () => {
    const wrapper = mount(TeamModeBanner, {
      props: { hasTeam: true, teamName: 'Blue', teamColor: '#3B82F6', isResponder: false, responderName: 'Anna' },
      global: { plugins: [i18n()] },
    })
    expect(wrapper.text()).toContain('Blue')
    expect(wrapper.text()).toContain('Anna')
    await wrapper.find('.team-mode-claim').trigger('click')
    expect(wrapper.emitted('claim')).toBeFalsy()
    expect(wrapper.text()).toContain('Anna')

    await wrapper.find('.team-mode-cancel').trigger('click')
    expect(wrapper.emitted('claim')).toBeFalsy()

    await wrapper.find('.team-mode-claim').trigger('click')
    await wrapper.find('.team-mode-claim--confirm').trigger('click')
    expect(wrapper.emitted('claim')).toHaveLength(1)

    const freeWrapper = mount(TeamModeBanner, {
      props: { hasTeam: true, teamName: 'Blue', teamColor: '#3B82F6', isResponder: false, responderName: '' },
      global: { plugins: [i18n()] },
    })
    await freeWrapper.find('.team-mode-claim').trigger('click')
    expect(freeWrapper.emitted('claim')).toHaveLength(1)
  })

  it('shows observer notice when team mode is enabled but device has no team', () => {
    const wrapper = mount(TeamModeBanner, {
      props: { hasTeam: false, teamModeEnabled: true, rightsLoaded: true },
      global: { plugins: [i18n()] },
    })
    expect(wrapper.find('.team-mode-banner--observer').exists()).toBe(true)
  })

  it('hides the claim button for the responder and supports releasing role', async () => {
    const wrapper = mount(TeamModeBanner, {
      props: { hasTeam: true, teamName: 'Blue', isResponder: true, showRelease: true },
      global: { plugins: [i18n()] },
    })
    expect(wrapper.find('.team-mode-claim').exists()).toBe(false)
    expect(wrapper.text()).toContain('responder')
    await wrapper.find('.team-mode-release').trigger('click')
    expect(wrapper.emitted('release')).toHaveLength(1)
  })
})

describe('per-module responder & TeamModeSettings without source roles', () => {
  beforeEach(() => {
    harness.claimModuleResponder.mockClear()
    harness.releaseModuleResponder.mockClear()
    vi.useFakeTimers()
  })

  it('claims and releases per-module responder when roleId is empty', async () => {
    harness.state = {
      myTeamId: 'blue',
      isModuleResponder: false,
      moduleResponderName: 'Anna',
      teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', roleSlots: [] }],
    }
    const rights = useTeamModeRights('e1', ref('relay'), ref(''), ref('hunt-1'))
    await flushPromises()
    expect(rights.hasTeam.value).toBe(true)
    expect(rights.isResponder.value).toBe(false)
    expect(rights.responderName.value).toBe('Anna')

    await rights.claim()
    expect(harness.claimModuleResponder).toHaveBeenCalledWith('e1', 'relay', 'hunt-1')
    expect(rights.isResponder.value).toBe(true)

    await rights.release()
    expect(harness.releaseModuleResponder).toHaveBeenCalledWith('e1', 'relay', 'hunt-1')
    expect(rights.isResponder.value).toBe(false)
    vi.useRealTimers()
  })

  it('allows enabling team mode even when source Teams module has no roles (defaults to team_responder)', async () => {
    const wrapper = mount(TeamModeSettings, {
      props: {
        modelValue: { sourceModuleId: '', roleId: '' },
        sources: [{ id: 'teams-1', name: 'Teams', data: {} }],
      },
      global: { plugins: [i18n()] },
    })
    await wrapper.find('input[type="checkbox"]').setValue(true)
    expect(wrapper.emitted('update:modelValue')?.[0]?.[0]).toEqual({ sourceModuleId: 'teams-1', roleId: 'team_responder' })
    vi.useRealTimers()
  })

  it('resolves and claims the standard default team_responder role', async () => {
    harness.state = {
      myTeamId: 'blue',
      isDefaultResponder: false,
      defaultResponderName: 'Anna',
      teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', roleSlots: [] }],
    }
    harness.claimRole.mockResolvedValueOnce({
      myTeamId: 'blue',
      isDefaultResponder: true,
      defaultResponderName: 'Bob',
      teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', roleSlots: [] }],
    })
    const rights = useTeamModeRights('e1', ref('relay'), ref('team_responder'), ref('quiz-1'))
    await flushPromises()
    expect(rights.hasTeam.value).toBe(true)
    expect(rights.isResponder.value).toBe(false)
    expect(rights.responderName.value).toBe('Anna')

    await rights.claim()
    expect(harness.claimRole).toHaveBeenCalledWith('e1', 'relay', 'team_responder')
    expect(rights.isResponder.value).toBe(true)
    vi.useRealTimers()
  })

  it('prevents stale in-flight poll from reverting a newer claim and surfaces claim errors', async () => {
    const { teamsActivity } = await import('../src/services/teamsActivity')
    let resolveStalePoll
    teamsActivity.state.mockImplementationOnce(() => new Promise((resolve) => {
      resolveStalePoll = resolve
    }))

    const rights = useTeamModeRights('e1', ref('relay'), ref(''), ref('hunt-1'))
    expect(rights.rightsLoaded.value).toBe(false)

    await rights.claim()
    expect(rights.isResponder.value).toBe(true)
    expect(rights.rightsLoaded.value).toBe(true)

    // Now the older in-flight poll resolves with isModuleResponder: false.
    resolveStalePoll({
      myTeamId: 'blue',
      isModuleResponder: false,
      moduleResponderName: 'Anna',
      teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', roleSlots: [] }],
    })
    await flushPromises()
    expect(rights.isResponder.value).toBe(true)

    harness.claimModuleResponder.mockRejectedValueOnce(new Error('Conflict'))
    const ok = await rights.claim()
    expect(ok).toBe(false)
    expect(rights.actionError.value).toBe('Conflict')
    vi.useRealTimers()
  })

  it('applies live server-pushed teamContext without waiting for HTTP poll', () => {
    const rights = useTeamModeRights('e1', ref('relay'), ref('team_responder'), ref('wp-1'))
    rights.applyServerContext({
      enabled: true,
      inTeam: true,
      teamId: 'blue',
      teamName: 'Blue Team',
      teamColor: '#3B82F6',
      canAnswer: false,
      responderName: 'Anna',
    })
    expect(rights.rightsLoaded.value).toBe(true)
    expect(rights.hasTeam.value).toBe(true)
    expect(rights.teamName.value).toBe('Blue Team')
    expect(rights.isResponder.value).toBe(false)
    expect(rights.responderName.value).toBe('Anna')

    rights.applyServerContext({
      enabled: true,
      inTeam: true,
      teamId: 'blue',
      teamName: 'Blue Team',
      teamColor: '#3B82F6',
      canAnswer: true,
      responderName: 'Bob',
    })
    expect(rights.isResponder.value).toBe(true)
    expect(rights.responderName.value).toBe('')
    vi.useRealTimers()
  })
})

describe('MapCoordinatePicker viewOnly mode for team observers', () => {
  it('keeps zoom buttons interactive while hiding pin placement and target controls', async () => {
    const wrapper = mount(MapCoordinatePicker, {
      props: {
        imageUrl: '/media/test/file',
        maxTargets: 3,
        showTargetCount: true,
        viewOnly: true,
      },
      global: { plugins: [i18n()] },
    })

    expect(wrapper.find('.enter-placement-btn').exists()).toBe(false)
    expect(wrapper.find('.target-counter').exists()).toBe(false)
    expect(wrapper.find('.interaction-hint').exists()).toBe(false)

    const zoomButtons = wrapper.findAll('.zoom-controls button')
    expect(zoomButtons.length).toBeGreaterThanOrEqual(3)
    expect(zoomButtons[0].classes()).toContain('active')
    await zoomButtons[1].trigger('click')
    expect(zoomButtons[1].classes()).toContain('active')
    expect(wrapper.find('.image-transform-layer').attributes('style')).toContain('scale(5)')

    // Switching to the next question's image resets zoom back to 1x.
    await wrapper.setProps({ imageUrl: '/media/test-2/file' })
    expect(zoomButtons[0].classes()).toContain('active')
    expect(wrapper.find('.image-transform-layer').attributes('style')).toContain('scale(1)')
  })
})
