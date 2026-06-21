import request from './request'
import type { OperationRecord } from '@/types'

export interface RecordQuery {
  dryer_id?: number
  start_date?: string
  end_date?: string
}

export function getRecords(params?: RecordQuery) {
  return request.get<OperationRecord[]>('/records', { params })
}

export function getRecord(id: number) {
  return request.get<OperationRecord>(`/records/${id}`)
}

export function createRecord(data: Omit<OperationRecord, 'id' | 'quality_factor' | 'energy_grade' | 'created_at' | 'updated_at'>) {
  return request.post<OperationRecord>('/records', data)
}

export function updateRecord(id: number, data: Omit<OperationRecord, 'id' | 'quality_factor' | 'energy_grade' | 'created_at' | 'updated_at'>) {
  return request.put<OperationRecord>(`/records/${id}`, data)
}

export function deleteRecord(id: number) {
  return request.delete(`/records/${id}`)
}
