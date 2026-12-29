import { inject, type ComputedRef, type InjectionKey, type Ref } from 'vue'
import type { AnnualData, AnnualReport } from '@/api/annualReport'
import type { AnnualAudio } from './annualAudio'

export type ChapterId = 'cover' | 'welcome' | 'quiz' | 'compute' | 'sundial' | 'journey' | 'models' | 'persona' | 'poster'

export interface AnnualContext {
  report: Ref<AnnualReport | null>
  data: ComputedRef<AnnualData>
  years: Ref<number[]>
  refreshing: Ref<boolean>
  skyHour: Ref<number>
  audio: AnnualAudio
  next: () => void
  goTo: (chapter: ChapterId) => void
  selectYear: (year: number) => void
  refresh: () => void
}

export const annualContextKey: InjectionKey<AnnualContext> = Symbol('gotocc-annual-report')

export function useAnnual(): AnnualContext {
  const value = inject(annualContextKey)
  if (!value) throw new Error('AnnualContext is not provided')
  return value
}
