export interface Dryer {
  id: number
  name: string
  model: string
  location: string
  capacity: number
  status: string
  created_at: string
  updated_at: string
}

export interface OperationRecord {
  id: number
  dryer_id: number
  operation_date: string
  grain_type: string
  input_weight: number
  drying_hours: number
  initial_moisture: number
  final_moisture: number
  power_consumption: number
  quality_factor: number
  energy_grade: string
  notes: string
  created_at: string
  updated_at: string
  dryer_name?: string
  dryer_location?: string
}

export interface Statistics {
  dryer_id: number
  dryer_name: string
  dryer_location: string
  total_records: number
  total_weight: number
  total_hours: number
  total_power: number
  avg_quality_factor: number
  avg_energy_grade: string
  energy_per_ton: number
  moisture_reduction: number
}

export interface Summary {
  total_dryers: number
  total_records: number
  total_weight: number
  total_hours: number
  total_power: number
  avg_quality: number
  energy_per_ton: number
  avg_energy_grade: string
}

export interface DateRange {
  start_date: string
  end_date: string
}

export const GRAIN_TYPES = [
  { value: '水稻', label: '水稻' },
  { value: '小麦', label: '小麦' },
  { value: '玉米', label: '玉米' },
  { value: '大豆', label: '大豆' },
  { value: '高粱', label: '高粱' },
  { value: '其他', label: '其他' }
]

export const ENERGY_GRADES = ['A+', 'A', 'B', 'C', 'D', 'E']

export function getGradeColor(grade: string): string {
  switch (grade) {
    case 'A+': return '#10b981'
    case 'A': return '#34d399'
    case 'B': return '#fbbf24'
    case 'C': return '#f97316'
    case 'D': return '#ef4444'
    case 'E': return '#991b1b'
    default: return '#6b7280'
  }
}
