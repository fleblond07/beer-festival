import { inject, type InjectionKey } from 'vue'
import type { Festival, Brewery } from '@/types'

// Available only during the initial render. Later navigations use the live API.
export interface InitialData {
  missing?: boolean
  festivals?: Festival[]
  breweries?: Brewery[]
  festival?: Festival
}
export const initialData: InjectionKey<() => InitialData> = Symbol('initialData')
export const useInitialData = (): InitialData => inject(initialData, null)?.() ?? {}
