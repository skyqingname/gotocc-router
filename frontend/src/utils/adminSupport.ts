export type AdminSupportResource =
  | 'overview'
  | 'api-keys'
  | 'usage'
  | 'channel-status'
  | 'wallet'
  | 'profile'
  | 'reseller'
  | 'affiliate'
  | 'custom'

export const selfPaths: Record<AdminSupportResource, string> = {
  overview: '/dashboard',
  'api-keys': '/keys',
  usage: '/usage',
  'channel-status': '/monitor',
  wallet: '/wallet',
  profile: '/profile',
  reseller: '/reseller',
  affiliate: '/affiliate',
  custom: '/custom/:id'
}

export function parseAdminSupportTargetId(value: unknown): number | null {
  const raw = Array.isArray(value) ? value[0] : value
  if (typeof raw !== 'string' && typeof raw !== 'number') return null
  const normalized = String(raw).trim()
  if (!/^\d+$/.test(normalized)) return null
  const userId = Number(normalized)
  return Number.isSafeInteger(userId) && userId > 0 ? userId : null
}

export function adminSupportPath(userId: number, resource: AdminSupportResource): string {
  return `/admin/support/users/${userId}/${resource}`
}

export function selfPathForSupportResource(resource: AdminSupportResource): string {
  return selfPaths[resource]
}

export function supportResourceFromPath(path: string): AdminSupportResource | null {
  const match = path.match(/^\/admin\/support\/users\/\d+\/(overview|api-keys|usage|channel-status|wallet|profile|reseller|affiliate|custom)(?:\/|$)/)
  return (match?.[1] as AdminSupportResource | undefined) ?? null
}

export function supportResourceForPersonalPath(path: string): AdminSupportResource {
  if (path === '/wallet' || path.startsWith('/wallet/')) return 'wallet'
  if (path === '/reseller' || path.startsWith('/reseller/')) return 'reseller'
  if (path === '/affiliate' || path.startsWith('/affiliate/')) return 'affiliate'
  if (path.startsWith('/custom/')) return 'custom'
  if (path === '/usage' || path.startsWith('/usage/')) return 'usage'
  if (path === '/monitor' || path.startsWith('/monitor/') || path === '/available-channels') return 'channel-status'
  if (path === '/profile' || path.startsWith('/profile/')) return 'profile'
  if (path === '/keys' || path.startsWith('/keys/')) return 'api-keys'
  return supportResourceFromPath(path) ?? 'overview'
}

export function accountSelectionDestination(
  currentPath: string,
  actorUserId: number,
  targetUserId: number
): string | null {
  const currentSupportResource = supportResourceFromPath(currentPath)
  if (targetUserId === actorUserId) {
    return currentSupportResource ? currentSupportResource === 'custom' ? '/custom/' + currentPath.split('/custom/')[1] : selfPathForSupportResource(currentSupportResource) : null
  }
  const resource = supportResourceForPersonalPath(currentPath)
  return adminSupportPath(targetUserId, resource) + (resource === 'custom' ? '/' + currentPath.split('/custom/')[1] : '')
}

// 个人页面路径换成协助视图的路径，查询串（如 ?tab=）原样带上；没有协助视图的页面返回 null。
export function supportPathForPersonalPath(userId: number, path: string): string | null {
  const [pathname, query] = path.split('?') as [string, string | undefined]
  const entry = Object.entries(selfPaths).find(([, self]) => self === pathname || (self === '/custom/:id' && pathname.startsWith('/custom/')))
  if (!entry) return null
  const resource = entry[0] as AdminSupportResource
  return adminSupportPath(userId, resource) + (resource === 'custom' ? '/' + pathname.slice('/custom/'.length) : '') + (query ? `?${query}` : '')
}

// An invalid target must never fall back to the caller's writable personal
// pages. Send the administrator to a management page instead.
export const ADMIN_SUPPORT_SAFE_LANDING = '/admin/users'

export type AdminSupportRouteDecision =
  | { kind: 'safe-landing'; path: string }
  | { kind: 'self'; path: string }
  | { kind: 'support'; userId: number }

export function resolveAdminSupportRouteDecision(input: {
  resource: AdminSupportResource
  targetUserId: number | null
  actorUserId: number
  customId?: unknown
}): AdminSupportRouteDecision {
  if (input.targetUserId === null) {
    return { kind: 'safe-landing', path: ADMIN_SUPPORT_SAFE_LANDING }
  }
  if (input.targetUserId !== input.actorUserId) {
    return { kind: 'support', userId: input.targetUserId }
  }
  if (input.resource === 'custom') {
    const customId = typeof input.customId === 'string' ? input.customId : ''
    if (!customId) return { kind: 'safe-landing', path: ADMIN_SUPPORT_SAFE_LANDING }
    return { kind: 'self', path: `/custom/${customId}` }
  }
  return { kind: 'self', path: selfPathForSupportResource(input.resource) }
}
