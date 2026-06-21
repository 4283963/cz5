<template>
  <div class="page-container">
    <div class="page-header">
      <h2>作业记录</h2>
      <el-button type="primary" :icon="Plus" @click="openCreateDialog">
        录入作业数据
      </el-button>
    </div>

    <el-card class="filter-card">
      <el-form :inline="true" :model="filterForm">
        <el-form-item label="烘干机">
          <el-select
            v-model="filterForm.dryer_id"
            placeholder="全部"
            clearable
            style="width: 180px"
          >
            <el-option
              v-for="d in dryers"
              :key="d.id"
              :label="`${d.name} (${d.location})`"
              :value="d.id"
            />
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
          <el-button type="primary" :icon="Search" @click="fetchRecords">
            搜索
          </el-button>
          <el-button :icon="Refresh" @click="resetFilter">
            重置
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card">
      <el-table :data="records" v-loading="loading" stripe style="width: 100%">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="operation_date" label="作业日期" width="110" />
        <el-table-column label="烘干机" min-width="150">
          <template #default="{ row }">
            <div class="dryer-info">
              <span class="dryer-name">{{ row.dryer_name }}</span>
              <el-tag size="small" :type="getLocationType(row.dryer_location || '')">
                {{ row.dryer_location }}
              </el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="grain_type" label="粮食品种" width="100" />
        <el-table-column prop="input_weight" label="入机重量(吨)" width="120">
          <template #default="{ row }">
            <span class="number-text">{{ row.input_weight.toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="drying_hours" label="烘干时长(小时)" width="120">
          <template #default="{ row }">
            <span class="number-text">{{ row.drying_hours.toFixed(1) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="水分(%)" width="130">
          <template #default="{ row }">
            <div class="moisture-info">
              <span>{{ row.initial_moisture.toFixed(1) }}</span>
              <el-icon class="arrow-icon"><ArrowRight /></el-icon>
              <span>{{ row.final_moisture.toFixed(1) }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="power_consumption" label="耗电量(度)" width="110">
          <template #default="{ row }">
            <span class="number-text">{{ row.power_consumption.toFixed(1) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="quality_factor" label="品质系数" width="100">
          <template #default="{ row }">
            <el-tag
              :type="getQualityTagType(row.quality_factor)"
              size="small"
              effect="dark"
            >
              {{ row.quality_factor.toFixed(2) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="energy_grade" label="能耗等级" width="90">
          <template #default="{ row }">
            <el-tag
              :style="{ backgroundColor: getGradeColor(row.energy_grade), borderColor: getGradeColor(row.energy_grade) }"
              size="small"
              effect="dark"
            >
              {{ row.energy_grade }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link :icon="Edit" @click="openEditDialog(row)">
              编辑
            </el-button>
            <el-button type="danger" link :icon="Delete" @click="handleDelete(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loading && records.length === 0" description="暂无数据" />
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑作业记录' : '录入作业数据'"
      width="600px"
      @close="resetForm"
    >
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="烘干机" prop="dryer_id">
              <el-select v-model="form.dryer_id" placeholder="请选择烘干机" style="width: 100%">
                <el-option
                  v-for="d in dryers"
                  :key="d.id"
                  :label="`${d.name} (${d.location})`"
                  :value="d.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="所属地区">
              <div class="location-display">
                <el-tag v-if="selectedDryerLocation" :type="getLocationType(selectedDryerLocation)" effect="dark">
                  {{ selectedDryerLocation }}
                </el-tag>
                <span v-else class="text-gray">请先选择烘干机</span>
                <span v-if="selectedDryerLocation" class="location-desc">
                  {{ getLocationParamDesc(selectedDryerLocation) }}
                </span>
              </div>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="作业日期" prop="operation_date">
              <el-date-picker
                v-model="form.operation_date"
                type="date"
                placeholder="选择日期"
                value-format="YYYY-MM-DD"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="粮食品种" prop="grain_type">
              <el-select v-model="form.grain_type" placeholder="请选择" style="width: 100%">
                <el-option
                  v-for="g in GRAIN_TYPES"
                  :key="g.value"
                  :label="g.label"
                  :value="g.value"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="入机重量(吨)" prop="input_weight">
              <el-input-number
                v-model="form.input_weight"
                :min="0"
                :precision="2"
                :step="0.1"
                placeholder="请输入"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="烘干时长(小时)" prop="drying_hours">
              <el-input-number
                v-model="form.drying_hours"
                :min="0"
                :precision="1"
                :step="0.5"
                placeholder="请输入"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="耗电量(度)" prop="power_consumption">
              <el-input-number
                v-model="form.power_consumption"
                :min="0"
                :precision="1"
                :step="1"
                placeholder="请输入"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="初始水分(%)" prop="initial_moisture">
              <el-input-number
                v-model="form.initial_moisture"
                :min="0"
                :max="100"
                :precision="1"
                :step="0.1"
                placeholder="请输入"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="最终水分(%)" prop="final_moisture">
              <el-input-number
                v-model="form.final_moisture"
                :min="0"
                :max="100"
                :precision="1"
                :step="0.1"
                placeholder="请输入"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="备注" prop="notes">
          <el-input
            v-model="form.notes"
            type="textarea"
            :rows="2"
            placeholder="请输入备注信息"
          />
        </el-form-item>

        <el-alert v-if="showPreview" type="info" :closable="false" class="preview-alert">
          <template #title>
            <div class="preview-content">
              <span>
                计算地区：
                <el-tag :type="getLocationType(selectedDryerLocation)" size="small" effect="dark">
                  {{ selectedDryerLocation }}
                </el-tag>
              </span>
              <span>预计品质系数：<b>{{ previewResult.quality_factor.toFixed(2) }}</b></span>
              <span>预计能耗等级：
                <el-tag
                  :style="{ backgroundColor: getGradeColor(previewResult.energy_grade), borderColor: getGradeColor(previewResult.energy_grade) }"
                  size="small"
                  effect="dark"
                >
                  {{ previewResult.energy_grade }}
                </el-tag>
              </span>
            </div>
          </template>
        </el-alert>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          确定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search, Refresh, Edit, Delete, ArrowRight } from '@element-plus/icons-vue'
import { getDryers } from '@/api/dryer'
import { getRecords, createRecord, updateRecord, deleteRecord } from '@/api/record'
import type { OperationRecord, Dryer } from '@/types'
import { GRAIN_TYPES, getGradeColor } from '@/types'
import dayjs from 'dayjs'

const loading = ref(false)
const submitting = ref(false)
const records = ref<OperationRecord[]>([])
const dryers = ref<Dryer[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const formRef = ref<FormInstance>()
const dateRange = ref<string[]>([])

const filterForm = reactive({
  dryer_id: undefined as number | undefined
})

const form = reactive({
  dryer_id: 0,
  operation_date: dayjs().format('YYYY-MM-DD'),
  grain_type: '水稻',
  input_weight: 0,
  drying_hours: 0,
  initial_moisture: 0,
  final_moisture: 0,
  power_consumption: 0,
  notes: ''
})

const rules: FormRules = {
  dryer_id: [{ required: true, message: '请选择烘干机', trigger: 'change' }],
  operation_date: [{ required: true, message: '请选择日期', trigger: 'change' }],
  grain_type: [{ required: true, message: '请选择粮食品种', trigger: 'change' }],
  input_weight: [{ required: true, message: '请输入入机重量', trigger: 'blur' }],
  drying_hours: [{ required: true, message: '请输入烘干时长', trigger: 'blur' }],
  initial_moisture: [{ required: true, message: '请输入初始水分', trigger: 'blur' }],
  final_moisture: [{ required: true, message: '请输入最终水分', trigger: 'blur' }],
  power_consumption: [{ required: true, message: '请输入耗电量', trigger: 'blur' }]
}

const locationParams: Record<string, {
  QualityFactorBoost: number
  MoistureDiffWeight: number
  EnergyWeight: number
  HourPenalty: number
  GradeThresholdBoost: number
  Description: string
}> = {
  '南昌': {
    QualityFactorBoost: 1.15,
    MoistureDiffWeight: 1.0,
    EnergyWeight: 0.9,
    HourPenalty: 0.95,
    GradeThresholdBoost: 5.0,
    Description: '南方湿润气候，高温高湿，烘干难度大，品质系数×1.15，能耗门槛放宽5分'
  },
  '青岛': {
    QualityFactorBoost: 1.0,
    MoistureDiffWeight: 1.1,
    EnergyWeight: 1.0,
    HourPenalty: 1.0,
    GradeThresholdBoost: 0.0,
    Description: '北方沿海气候，干燥凉爽，采用标准参数计算'
  }
}

const getLocationParams = (location: string) => {
  for (const key of Object.keys(locationParams)) {
    if (location.includes(key)) return locationParams[key]
  }
  return {
    QualityFactorBoost: 1.0,
    MoistureDiffWeight: 1.0,
    EnergyWeight: 1.0,
    HourPenalty: 1.0,
    GradeThresholdBoost: 0.0,
    Description: '标准参数'
  }
}

const getLocationParamDesc = (location: string) => {
  return getLocationParams(location).Description
}

const selectedDryerLocation = computed(() => {
  const dryer = dryers.value.find(d => d.id === form.dryer_id)
  return dryer?.location || ''
})

const showPreview = computed(() => {
  return form.dryer_id > 0 &&
         form.input_weight > 0 && form.drying_hours > 0 &&
         form.initial_moisture > 0 && form.final_moisture > 0 &&
         form.power_consumption >= 0 &&
         (form.initial_moisture - form.final_moisture) > 0
})

const previewResult = computed(() => {
  if (form.input_weight <= 0 || form.drying_hours <= 0 ||
      form.initial_moisture <= 0 || form.final_moisture <= 0) {
    return { quality_factor: 0, energy_grade: '-' }
  }

  const params = getLocationParams(selectedDryerLocation.value)

  const moistureDiff = form.initial_moisture - form.final_moisture
  if (moistureDiff <= 0) {
    return { quality_factor: 0, energy_grade: '-' }
  }

  const weightedMoistureDiff = moistureDiff * params.MoistureDiffWeight
  const moistureRemoval = form.input_weight * weightedMoistureDiff / 100
  const safePower = form.power_consumption <= 0 ? 0.01 : form.power_consumption
  const energyEfficiency = moistureRemoval / (safePower * params.EnergyWeight)
  const safeInputWeight = form.input_weight < 0.0001 ? 0.0001 : form.input_weight
  const weightedHours = (form.drying_hours * params.HourPenalty) / safeInputWeight

  let qualityFactor = (weightedMoistureDiff * energyEfficiency * 10 * params.QualityFactorBoost) / (weightedHours + 0.1)
  if (!isFinite(qualityFactor) || isNaN(qualityFactor)) {
    qualityFactor = 0
  }
  qualityFactor = Math.min(100, Math.max(0, qualityFactor))

  let energyPerTon = form.power_consumption / safeInputWeight
  if (!isFinite(energyPerTon) || isNaN(energyPerTon)) {
    energyPerTon = 0
  }
  const score = qualityFactor - energyPerTon * 2
  let energyGrade = 'E'
  if (score >= 85 - params.GradeThresholdBoost) energyGrade = 'A+'
  else if (score >= 75 - params.GradeThresholdBoost) energyGrade = 'A'
  else if (score >= 65 - params.GradeThresholdBoost) energyGrade = 'B'
  else if (score >= 55 - params.GradeThresholdBoost) energyGrade = 'C'
  else if (score >= 45 - params.GradeThresholdBoost) energyGrade = 'D'
  return { quality_factor: qualityFactor, energy_grade: energyGrade }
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

const fetchDryers = async () => {
  const res = await getDryers()
  dryers.value = res.data
}

const fetchRecords = async () => {
  loading.value = true
  try {
    const params: any = {}
    if (filterForm.dryer_id) params.dryer_id = filterForm.dryer_id
    if (dateRange.value && dateRange.value.length === 2) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }
    const res = await getRecords(params)
    records.value = res.data
  } finally {
    loading.value = false
  }
}

const resetFilter = () => {
  filterForm.dryer_id = undefined
  dateRange.value = []
  fetchRecords()
}

const openCreateDialog = () => {
  isEdit.value = false
  editId.value = null
  dialogVisible.value = true
}

const openEditDialog = (row: OperationRecord) => {
  isEdit.value = true
  editId.value = row.id
  form.dryer_id = row.dryer_id
  form.operation_date = row.operation_date
  form.grain_type = row.grain_type
  form.input_weight = row.input_weight
  form.drying_hours = row.drying_hours
  form.initial_moisture = row.initial_moisture
  form.final_moisture = row.final_moisture
  form.power_consumption = row.power_consumption
  form.notes = row.notes
  dialogVisible.value = true
}

const resetForm = () => {
  formRef.value?.resetFields()
  form.dryer_id = 0
  form.operation_date = dayjs().format('YYYY-MM-DD')
  form.grain_type = '水稻'
  form.input_weight = 0
  form.drying_hours = 0
  form.initial_moisture = 0
  form.final_moisture = 0
  form.power_consumption = 0
  form.notes = ''
}

const handleSubmit = async () => {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (valid) {
      submitting.value = true
      try {
        if (isEdit.value && editId.value) {
          await updateRecord(editId.value, form)
          ElMessage.success('更新成功')
        } else {
          await createRecord(form)
          ElMessage.success('录入成功')
        }
        dialogVisible.value = false
        fetchRecords()
      } finally {
        submitting.value = false
      }
    }
  })
}

const handleDelete = (row: OperationRecord) => {
  ElMessageBox.confirm(`确定要删除这条作业记录吗？`, '提示', {
    type: 'warning',
    confirmButtonText: '确定',
    cancelButtonText: '取消'
  }).then(async () => {
    await deleteRecord(row.id)
    ElMessage.success('删除成功')
    fetchRecords()
  }).catch(() => {})
}

onMounted(() => {
  fetchDryers()
  fetchRecords()
})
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

.dryer-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.dryer-name {
  font-weight: 500;
  color: #1e293b;
}

.moisture-info {
  display: flex;
  align-items: center;
  gap: 6px;
}

.arrow-icon {
  color: #94a3b8;
  font-size: 12px;
}

.number-text {
  font-family: 'SF Mono', Monaco, monospace;
  font-weight: 500;
}

.preview-alert {
  margin-bottom: 0;
}

.preview-content {
  display: flex;
  gap: 24px;
  align-items: center;
}

.preview-content b {
  color: #2563eb;
  font-size: 16px;
}

.location-display {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.location-desc {
  font-size: 12px;
  color: #64748b;
}

.text-gray {
  color: #94a3b8;
  font-size: 13px;
}
</style>
