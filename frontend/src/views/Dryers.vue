<template>
  <div class="page-container">
    <div class="page-header">
      <h2>烘干机管理</h2>
      <el-button type="primary" :icon="Plus" @click="openCreateDialog">
        新增烘干机
      </el-button>
    </div>

    <el-card class="filter-card">
      <el-form :inline="true" :model="filterForm">
        <el-form-item label="地点">
          <el-input
            v-model="filterForm.location"
            placeholder="请输入地点"
            clearable
            @keyup.enter="fetchDryers"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :icon="Search" @click="fetchDryers">
            搜索
          </el-button>
          <el-button :icon="Refresh" @click="resetFilter">
            重置
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card">
      <el-table :data="dryers" v-loading="loading" stripe style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="设备名称" min-width="120" />
        <el-table-column prop="model" label="型号" min-width="120" />
        <el-table-column prop="location" label="地点" min-width="120">
          <template #default="{ row }">
            <el-tag :type="getLocationType(row.location)" size="small">
              {{ row.location }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="capacity" label="容量(吨)" width="100">
          <template #default="{ row }">
            {{ row.capacity || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">
              {{ row.status === 'active' ? '运行中' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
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
      <el-empty v-if="!loading && dryers.length === 0" description="暂无数据" />
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑烘干机' : '新增烘干机'"
      width="500px"
      @close="resetForm"
    >
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="设备名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入设备名称" />
        </el-form-item>
        <el-form-item label="型号" prop="model">
          <el-input v-model="form.model" placeholder="请输入型号" />
        </el-form-item>
        <el-form-item label="地点" prop="location">
          <el-select v-model="form.location" placeholder="请选择地点" style="width: 100%">
            <el-option label="南昌" value="南昌" />
            <el-option label="青岛" value="青岛" />
          </el-select>
        </el-form-item>
        <el-form-item label="容量(吨)" prop="capacity">
          <el-input-number v-model="form.capacity" :min="0" :precision="2" style="width: 100%" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-select v-model="form.status" style="width: 100%">
            <el-option label="运行中" value="active" />
            <el-option label="停用" value="inactive" />
          </el-select>
        </el-form-item>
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
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search, Refresh, Edit, Delete } from '@element-plus/icons-vue'
import { getDryers, createDryer, updateDryer, deleteDryer } from '@/api/dryer'
import type { Dryer } from '@/types'
import dayjs from 'dayjs'

const loading = ref(false)
const submitting = ref(false)
const dryers = ref<Dryer[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const formRef = ref<FormInstance>()

const filterForm = reactive({
  location: ''
})

const form = reactive({
  name: '',
  model: '',
  location: '南昌',
  capacity: 0,
  status: 'active'
})

const rules: FormRules = {
  name: [{ required: true, message: '请输入设备名称', trigger: 'blur' }],
  location: [{ required: true, message: '请选择地点', trigger: 'change' }]
}

const formatDate = (date: string) => dayjs(date).format('YYYY-MM-DD HH:mm:ss')

const getLocationType = (location: string) => {
  if (location.includes('南昌')) return 'primary'
  if (location.includes('青岛')) return 'success'
  return 'info'
}

const fetchDryers = async () => {
  loading.value = true
  try {
    const res = await getDryers(filterForm.location || undefined)
    dryers.value = res.data
  } finally {
    loading.value = false
  }
}

const resetFilter = () => {
  filterForm.location = ''
  fetchDryers()
}

const openCreateDialog = () => {
  isEdit.value = false
  editId.value = null
  dialogVisible.value = true
}

const openEditDialog = (row: Dryer) => {
  isEdit.value = true
  editId.value = row.id
  form.name = row.name
  form.model = row.model
  form.location = row.location
  form.capacity = row.capacity
  form.status = row.status
  dialogVisible.value = true
}

const resetForm = () => {
  formRef.value?.resetFields()
  form.name = ''
  form.model = ''
  form.location = '南昌'
  form.capacity = 0
  form.status = 'active'
}

const handleSubmit = async () => {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (valid) {
      submitting.value = true
      try {
        if (isEdit.value && editId.value) {
          await updateDryer(editId.value, form)
          ElMessage.success('更新成功')
        } else {
          await createDryer(form)
          ElMessage.success('创建成功')
        }
        dialogVisible.value = false
        fetchDryers()
      } finally {
        submitting.value = false
      }
    }
  })
}

const handleDelete = (row: Dryer) => {
  ElMessageBox.confirm(`确定要删除烘干机"${row.name}"吗？`, '提示', {
    type: 'warning',
    confirmButtonText: '确定',
    cancelButtonText: '取消'
  }).then(async () => {
    await deleteDryer(row.id)
    ElMessage.success('删除成功')
    fetchDryers()
  }).catch(() => {})
}

onMounted(fetchDryers)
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
</style>
