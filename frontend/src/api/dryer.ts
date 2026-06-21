import request from './request'
import type { Dryer } from '@/types'

export function getDryers(location?: string) {
  return request.get<Dryer[]>('/dryers', {
    params: { location }
  })
}

export function getDryer(id: number) {
  return request.get<Dryer>(`/dryers/${id}`)
}

export function createDryer(data: Omit<Dryer, 'id' | 'created_at' | 'updated_at'>) {
  return request.post<Dryer>('/dryers', data)
}

export function updateDryer(id: number, data: Omit<Dryer, 'id' | 'created_at' | 'updated_at'>) {
  return request.put<Dryer>(`/dryers/${id}`, data)
}

export function deleteDryer(id: number) {
  return request.delete(`/dryers/${id}`)
}
