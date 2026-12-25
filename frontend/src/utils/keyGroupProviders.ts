import type { GroupPlatform } from '@/types'

/** 建密钥时用户要回答的唯一问题：用哪家的模型。只列有可用分组的。 */
export type KeyGroupProvider = 'openai' | 'anthropic' | 'gemini' | 'grok' | 'domestic' | 'video' | 'other'

export const KEY_GROUP_PROVIDERS = ['openai', 'anthropic', 'gemini', 'grok', 'domestic', 'video', 'other'] as const

// Classify by the configured upstream platform, never by a group's display name.
const PROVIDER_BY_PLATFORM: Record<GroupPlatform, KeyGroupProvider> = {
  anthropic: 'anthropic',
  openai: 'openai',
  gemini: 'gemini',
  grok: 'grok',
  kimi: 'domestic',
  zhipu: 'domestic',
  deepseek: 'domestic',
  minimax: 'domestic',
  stepfun: 'domestic',
  video: 'video',
  antigravity: 'other',
  composite: 'other',
  opencode_go: 'other',
  typesafe: 'other',
  command_code: 'other',
  cline: 'other',
  ollama_cloud: 'other'
}

export function getKeyGroupProvider(platform: GroupPlatform): KeyGroupProvider {
  return PROVIDER_BY_PLATFORM[platform] ?? 'other'
}

// Collections use representative provider marks rather than an invented brand logo.
export const KEY_GROUP_PROVIDER_ICONS: Record<KeyGroupProvider, GroupPlatform[]> = {
  openai: ['openai'],
  anthropic: ['anthropic'],
  gemini: ['gemini'],
  grok: ['grok'],
  domestic: ['deepseek', 'kimi'],
  video: ['video'],
  other: ['antigravity', 'opencode_go']
}
