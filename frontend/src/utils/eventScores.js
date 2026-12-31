export const isGame = module => ['quiz', 'wrong_pictures', 'simple_quiz', 'supply_hunt'].includes(module.type)
export const isEditableGameScore = module => ['quiz', 'wrong_pictures', 'supply_hunt'].includes(module?.type)
export const manualTarget = module => module?.data?.manualScoreTarget || 'both'
export const allowsManual = (module, target) => ['both', target].includes(manualTarget(module))
export const manualID = (eventId, moduleId, target, id) => `manual:${JSON.stringify([eventId, moduleId, target, id])}`

export function scoreRows(event, participants, teams, scores, target, moduleId = 'unified') {
  const activityTeams = (scores.teams || []).filter(team => moduleId === 'unified' || team.moduleId === moduleId)
  const teamById = new Map((teams || []).map(team => [team.id, team]))
  const peopleMeta = new Map()
  for (const item of scores.participants || []) {
    const prev = peopleMeta.get(item.id) || {}
    peopleMeta.set(item.id, {
      ...prev,
      ...item,
      teamId: item.teamId || prev.teamId || '',
      teamName: item.teamName || prev.teamName || '',
      teamColor: item.teamColor || prev.teamColor || '',
    })
  }
  for (const item of participants || []) {
    const prev = peopleMeta.get(item.id) || {}
    const fallbackTeam = item.teamId ? teamById.get(item.teamId) : null
    peopleMeta.set(item.id, {
      ...prev,
      ...item,
      displayName: item.displayName || prev.displayName || '',
      status: item.status || prev.status || 'joined',
      teamId: prev.teamId || item.teamId || '',
      teamName: prev.teamName || fallbackTeam?.name || '',
      teamColor: prev.teamColor || fallbackTeam?.color || '',
    })
  }
  const rows = new Map((target === 'players' ? [...peopleMeta.values()] : [...teams, ...activityTeams]).map(item => [item.id, {
    id: item.id,
    name: item.displayName || item.name || item.id,
    registered: true,
    status: item.status || 'joined',
    teamId: item.teamId || '',
    teamName: item.teamName || '',
    teamColor: item.teamColor || '',
    game: {},
    manual: {},
    awards: {},
    total: 0
  }]))
  const modules = new Set((event.modules || []).filter(m => moduleId === 'unified' || m.id === moduleId).map(m => m.id))
  if (target === 'players') for (const game of scores.games || []) {
    if (!modules.has(game.moduleId)) continue
    for (const player of game.players || []) {
      if (!rows.has(player.id)) rows.set(player.id, { id: player.id, name: player.nickname || player.id, registered: false, status: 'joined', teamId: '', teamName: '', teamColor: '', game: {}, manual: {}, awards: {}, total: 0 })
      rows.get(player.id).game[game.moduleId] = player.score
      rows.get(player.id).total += player.score
    }
  }
  for (const entry of scores.entries || []) {
    if (!modules.has(entry.moduleId)) continue
    const row = rows.get(target === 'players' ? entry.participantId : entry.teamId)
    if (!row) continue
    row.total += entry.points
    if (entry.id?.startsWith('teams:')) row.awards[entry.moduleId] = (row.awards[entry.moduleId] || 0) + entry.points
    if (entry.id === manualID(event.id, entry.moduleId, target, row.id)) row.manual[entry.moduleId] = entry.points
  }
  return [...rows.values()].sort((a, b) => a.name.localeCompare(b.name))
}

export function parsePoints(value, integer = false) {
  if (String(value).trim() === '') {
    throw Object.assign(new Error('Enter points; use 0 to clear a contribution.'), { code: 'points_required' })
  }
  const points = Number(value)
  if (!Number.isFinite(points) || (integer && !Number.isSafeInteger(points))) {
    if (integer && Number.isFinite(points)) {
      throw Object.assign(new Error('Game scores must be whole numbers.'), { code: 'points_integer' })
    }
    throw Object.assign(new Error('Enter a valid number of points.'), { code: 'points_invalid' })
  }
  return points
}
