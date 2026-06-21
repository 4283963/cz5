<template>
  <div class="page-container">
    <div class="page-header">
      <h2>数据统计</h2>
    </div>

    <el-card class="filter-card">
      <el-form :inline="true" :model="filterForm">
        <el-form-item label="地点">
          <el-select
            v-model="filterForm.location"
            placeholder="全部地点"
            clearable
            style="width: 150px"
          >
            <el-option label="南昌" value="南昌" />
            <el-option label="青岛" value="青岛" />
          </el-select>
        </el-form-item>
        <el-form-item label="日期范围">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :icon="Search" @click="fetchData">
            查询
          </el-button>
          <el-button :icon="Refresh" @click="resetFilter">
            重置
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-row :gutter="16" class="stats-cards">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background: #dbeafe">
              <el-icon :size="24" color="#2563eb"><Cpu /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-label">烘干机数量</div>
              <div class="stat-value">{{ summary.total_dryers || 0 }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background: #dcfce7">
              <el-icon :size="24" color="#16a34a"><Scale /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-label">总处理量(吨)</div>
              <div class="stat-value">{{ (summary.total_weight || 0).toFixed(2) }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background: #fef3c7">
              <el-icon :size="24" color="#d97706"><Lightning /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-label">总耗电量(度)</div>
              <div class="stat-value">{{ (summary.total_power || 0).toFixed(1) }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background: #fce7f3">
              <el-icon :size="24" color="#db2777"><Medal /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-label">平均能耗等级</div>
              <div class="stat-value grade-value">
                <el-tag
                  :style="{ backgroundColor: getGradeColor(summary.avg_energy_grade || '-'), borderColor: getGradeColor(summary.avg_energy_grade || '-') }"
                  size="large"
                  effect="dark"
                >
                  {{ summary.avg_energy_grade || '-' }}
                </el-tag>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" class="stats-cards">
      <el-col :span="6">
        <el-card class="stat-card stat-card-mini">
          <div class="stat-content">
            <div class="stat-icon" style="background: #f3e8ff">
              <el-icon :size="22" color="#9333ea"><Document /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-label">作业记录数</div>
              <div class="stat-value stat-value-mini">{{ summary.total_records || 0 }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card stat-card-mini">
          <div class="stat-content">
            <div class="stat-icon" style="background: #ffedd5">
              <el-icon :size="22" color="#ea580c"><Clock /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-label">总烘干时长(小时)</div>
              <div class="stat-value stat-value-mini">{{ (summary.total_hours || 0).toFixed(1) }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card stat-card-mini">
          <div class="stat-content">
            <div class="stat-icon" style="background: #e0f2fe">
              <el-icon :size="22" color="#0284c7"><TrendCharts /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-label">平均品质系数</div>
              <div class="stat-value stat-value-mini">{{ (summary.avg_quality || 0).toFixed(2) }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card stat-card-mini">
          <div class="stat-content">
            <div class="stat-icon" style="background: #ccfbf1">
              <el-icon :size="22" color="#0d9488"><Money /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-label">吨耗电(度/吨)</div>
              <div class="stat-value stat-value-mini">{{ (summary.energy_per_ton || 0).toFixed(2) }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="table-card">
      <template #header>
        <div class="table-header">
          <span>各烘干机统计明细</span>
          <el-button type="primary" :icon="Download" @click="exportData">
            导出数据
          </el-button>
        </div>
      </template>
      <el-table :data="statistics" v-loading="loading" stripe style="width: 100%">
        <el-table-column prop="dryer_id" label="ID" width="60" />
        <el-table-column prop="dryer_name" label="设备名称" min-width="130">
          <template #default="{ row }">
            <div class="dryer-cell">
              <span class="dryer-name">{{ row.dryer_name }}</span>
              <el-tag size="small" :type="getLocationType(row.dryer_location)">
                {{ row.dryer_location }}
              </el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="total_records" label="作业次数" width="90" align="center" />
        <el-table-column prop="total_weight" label="总处理量(吨)" width="120" align="right">
          <template #default="{ row }">
            <span class="number-text">{{ row.total_weight.toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="total_hours" label="总时长(小时)" width="120" align="right">
          <template #default="{ row }">
            <span class="number-text">{{ row.total_hours.toFixed(1) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="total_power" label="总耗电(度)" width="120" align="right">
          <template #default="{ row }">
            <span class="number-text">{{ row.total_power.toFixed(1) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="moisture_reduction" label="平均降水(%)" width="110" align="right">
          <template #default="{ row }">
            <span class="number-text">{{ row.moisture_reduction.toFixed(1) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="energy_per_ton" label="吨耗电(度)" width="110" align="right">
          <template #default="{ row }">
            <span class="number-text">{{ row.energy_per_ton.toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="avg_quality_factor" label="平均品质系数" width="130" align="center">
          <template #default="{ row }">
            <el-tag
              v-if="row.total_records > 0"
              :type="getQualityTagType(row.avg_quality_factor)"
              size="small"
              effect="dark"
            >
              {{ row.avg_quality_factor.toFixed(2) }}
            </el-tag>
            <span v-else class="text-gray">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="avg_energy_grade" label="能耗等级" width="100" align="center">
          <template #default="{ row }">
            <el-tag
              v-if="row.total_records > 0"
              :style="{ backgroundColor: getGradeColor(row.avg_energy_grade), borderColor: getGradeColor(row.avg_energy_grade) }"
              size="small"
              effect="dark"
            >
              {{ row.avg_energy_grade }}
            </el-tag>
            <span v-else class="text-gray">-</span>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loading && statistics.length === 0" description="暂无统计数据" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, Refresh, Download, Cpu, Scale, Lightning, Medal, Document, Clock, TrendCharts, Money } from '@element-plus/icons-vue'
import { getStatistics, getSummary } from '@/api/statistics'
import type { Statistics, Summary } from '@/types'
import { getGradeColor } from '@/types'

const loading = ref(false)
const statistics = ref<Statistics[]>([])
const summary = ref<Summary>({
  total_dryers: 0,
  total_records: 0,
  total_weight: 0,
  total_hours: 0,
  total_power: 0,
  avg_quality: 0,
  energy_per_ton: 0,
  avg_energy_grade: '-'
})
const dateRange = ref<string[]>([])

const filterForm = reactive({
  location: ''
})

const getLocationType = (location: string) => {
  if (location.includes('南昌')) return 'primary'
  if (location.includes('青岛')) return 'success'
  return 'info'
}

const getQualityTagType = (factor: number) => {
  if (factor >= 80) return 'success'
  if (factor >= 60) return 'warning'
  return 'danger'
}

const fetchData = async () => {
  loading.value = true
  try {
    const params: any = {}
    if (filterForm.location) params.location = filterForm.location
    if (dateRange.value && dateRange.value.length === 2) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }

    const [statsRes, summaryRes] = await Promise.all([
      getStatistics(params),
      getSummary(params)
    ])

    statistics.value = statsRes.data
    summary.value = summaryRes.data
  } finally {
    loading.value = false
  }
}

const resetFilter = () => {
  filterForm.location = ''
  dateRange.value = []
  fetchData()
}

const exportData = () => {
  if (statistics.value.length === 0) {
    ElMessage.warning('暂无数据可导出')
    return
  }

  const headers = ['ID', '设备名称', '地点', '作业次数', '总处理量(吨)', '总时长(小时)', '总耗电(度)', '平均降水(%)', '吨耗电(度)', '平均品质系数', '能耗等级']
  const rows = statistics.value.map(s => [
    s.dryer_id,
    s.dryer_name,
    s.dryer_location,
    s.total_records,
    s.total_weight.toFixed(2),
    s.total_hours.toFixed(1),
    s.total_power.toFixed(1),
    s.moisture_reduction.toFixed(1),
    s.energy_per_ton.toFixed(2),
    s.avg_quality_factor.toFixed(2),
    s.avg_energy_grade
  ])

  const csvContent = [headers.join(','), ...rows.map(r => r.join(','))].join('\n')
  const blob = new Blob(['\ufeff' + csvContent], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `烘干机统计数据_${new Date().toISOString().split('T')[0]}.csv`
  link.click()
  URL.revokeObjectURL(url)
  ElMessage.success('导出成功')
}

onMounted(fetchData)
</script>

<style scoped>
.page-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.page-header h2 {
  margin: 0;
  font-size: 20px;
  color: #1e293b;
}

.filter-card,
.table-card {
  border: none;
  border-radius: 8px;
}

.stats-cards {
  margin-bottom: 0;
}

.stat-card {
  border: none;
  border-radius: 8px;
}

.stat-card :deep(.el-card__body) {
  padding: 20px;
}

.stat-card-mini :deep(.el-card__body) {
  padding: 16px 20px;
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-icon {
  width: 52px;
  height: 52px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.stat-info {
  flex: 1;
  min-width: 0;
}

.stat-label {
  font-size: 13px;
  color: #64748b;
  margin-bottom: 4px;
}

.stat-value {
  font-size: 26px;
  font-weight: 600;
  color: #1e293b;
  font-family: 'SF Mono', Monaco, monospace;
}

.stat-value-mini {
  font-size: 22px;
}

.grade-value {
  font-size: 20px;
}

.table-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 600;
}

.dryer-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.dryer-name {
  font-weight: 500;
  color: #1e293b;
}

.number-text {
  font-family: 'SF Mono', Monaco, monospace;
  font-weight: 500;
}

.text-gray {
  color: #94a3b8;
}
</style>
