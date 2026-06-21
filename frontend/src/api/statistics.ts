import request from './request'
import type { Statistics, Summary } from '@/types'

export interface StatsQuery {
  start_date?: string
  end_date?: string
  location?: string
}

export function getStatistics(params?: StatsQuery) {
  return request.get<Statistics[]>('/statistics', { params })
}

export function getSummary(params?: Omit<StatsQuery, 'location'>) {
  return request.get<Summary>('/statistics/summary', { params })
}
