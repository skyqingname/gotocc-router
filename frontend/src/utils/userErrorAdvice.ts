import type { UserErrorRequest, UserErrorRequestDetail } from '@/types'
import { classifyRequestError, extractCleanText, type ErrorBlame, type ErrorKind } from '@/utils/requestErrorDiagnosis'

// 用户端失败请求的白话原因与下一步建议。归因用与管理端相同的判断
// （utils/requestErrorDiagnosis.ts），输入只用列表和详情都有的字段，同一条记录在列表和详情里结论相同；
// 文案只说用户能做什么，不出现上游账号、分组内部状态等细节。

/** 用户侧分类码（后端 MapUserErrorCategory）还原为判断所需的阶段、错误类型和归属：请求、鉴权类归用户。 */
const CATEGORY_SIGNALS: Record<string, { phase: string; type: string; owner: string }> = {
  auth: { phase: 'auth', type: '', owner: 'client' },
  service_unavailable: { phase: 'routing', type: '', owner: 'platform' },
  upstream: { phase: 'upstream', type: '', owner: 'provider' },
  internal: { phase: 'internal', type: '', owner: 'platform' },
  security_audit: { phase: 'request', type: 'content_policy_violation', owner: 'client' },
  rate_limit: { phase: 'request', type: 'rate_limit_error', owner: 'client' },
  quota: { phase: 'request', type: 'billing_error', owner: 'client' },
  invalid_request: { phase: 'request', type: 'invalid_request_error', owner: 'client' },
  cyber: { phase: 'request', type: 'cyber_policy', owner: 'client' },
  other: { phase: '', type: '', owner: '' }
}

/** 同一类原因在用户端按分类再细分时用的文案键。 */
const REFINED_BY_CATEGORY: Partial<Record<ErrorKind, Record<string, string>>> = {
  access_quota: { quota: 'quota', rate_limit: 'rate_limit', auth: 'auth' },
  invalid_request: { security_audit: 'content_policy', cyber: 'content_policy' }
}

export interface UserErrorAdvice {
  blame: ErrorBlame
  /** 文案键：consoleGuide.errorAdvice.reason.<key> 与 consoleGuide.errorAdvice.next.<key>。 */
  key: string
}

export function adviseUserError(row: UserErrorRequest | UserErrorRequestDetail): UserErrorAdvice {
  const signals = CATEGORY_SIGNALS[row.category]
  const { blame, kind } = classifyRequestError({
    primaryStatus: row.status_code,
    gatewayStatus: row.status_code > 0 ? row.status_code : null,
    upstreamStatus: null,
    phase: signals.phase,
    type: signals.type,
    owner: signals.owner,
    message: extractCleanText(row.message),
    upstreamMessage: '',
    businessLimited: false,
    routingCapacityLimited: false,
    unsupportedModelOnly: false
  })
  const refined = REFINED_BY_CATEGORY[kind]?.[row.category]
  return { blame, key: refined ? `${kind}_${refined}` : kind }
}
