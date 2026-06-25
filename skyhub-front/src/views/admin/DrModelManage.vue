<template>
  <div>
    <div class="manage-top">
      <button class="add-btn" @click="showAdd">新增机型</button>
      <div class="search-wrap">
        <el-input v-model="keyword" placeholder="搜索机型..." clearable @keyup.enter="loadModels" style="width:240px" />
      </div>
    </div>
    <el-table :data="models" style="margin-top:16px">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="name" label="机型名称" min-width="140" />
      <el-table-column prop="brand" label="品牌" width="90" />
      <el-table-column prop="category" label="分类" width="80" />
      <el-table-column prop="grade" label="等级" width="70" />
      <el-table-column label="价格" width="100">
        <template #default="{ row }">{{ row.price ? '¥' + Number(row.price).toLocaleString() : '-' }}</template>
      </el-table-column>
      <el-table-column prop="max_flight_time" label="续航" width="60" />
      <el-table-column prop="weight" label="重量" width="60" />
      <el-table-column label="功能" width="140">
        <template #default="{ row }">
          <span v-if="row.gps" class="mini-tag">GPS</span>
          <span v-if="row.obstacle_avoid" class="mini-tag">避障</span>
          <span v-if="row.foldable" class="mini-tag">折叠</span>
          <span v-if="row.waterproof" class="mini-tag">防水</span>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="70">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '上架' : '下架' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="140" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="handleEdit(row)" link>编辑</el-button>
          <el-popconfirm title="确定删除？" @confirm="handleDelete(row.id)">
            <template #reference><el-button size="small" type="danger" link>删除</el-button></template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination v-if="total > pageSize" :current-page="page" :page-size="pageSize" :total="total" layout="prev, pager, next" @current-change="p => { page = p; loadModels() }" style="justify-content:center;margin-top:16px;" />

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑机型' : '新增机型'" width="640" :close-on-click-modal="false">
      <el-form label-width="80px" class="model-form">
        <div class="form-row">
          <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
          <el-form-item label="品牌"><el-input v-model="form.brand" /></el-form-item>
        </div>
        <div class="form-row">
          <el-form-item label="分类">
            <el-select v-model="form.category" style="width:100%">
              <el-option v-for="c in ['航拍机','穿越机','行业机','玩具机']" :key="c" :label="c" :value="c" />
            </el-select>
          </el-form-item>
          <el-form-item label="等级">
            <el-select v-model="form.grade" style="width:100%">
              <el-option v-for="g in ['入门','中端','专业','旗舰']" :key="g" :label="g" :value="g" />
            </el-select>
          </el-form-item>
        </div>
        <div class="form-row">
          <el-form-item label="价格"><el-input-number v-model="form.price" :min="0" :step="100" style="width:100%" /></el-form-item>
          <el-form-item label="重量(g)"><el-input-number v-model="form.weight" :min="0" style="width:100%" /></el-form-item>
        </div>
        <div class="form-row">
          <el-form-item label="续航(分)"><el-input-number v-model="form.max_flight_time" :min="0" style="width:100%" /></el-form-item>
          <el-form-item label="速度(km/h)"><el-input-number v-model="form.max_speed" :min="0" :step="0.1" style="width:100%" /></el-form-item>
        </div>
        <div class="form-row">
          <el-form-item label="遥控距离"><el-input-number v-model="form.max_range" :min="0" :step="0.1" style="width:100%" /></el-form-item>
          <el-form-item label="最大高度"><el-input-number v-model="form.max_height" :min="0" style="width:100%" /></el-form-item>
        </div>
        <el-form-item label="相机"><el-input v-model="form.camera" /></el-form-item>
        <el-form-item label="传感器"><el-input v-model="form.sensor" /></el-form-item>
        <div class="form-row">
          <el-form-item label="GPS"><el-switch v-model="form.gps" /></el-form-item>
          <el-form-item label="避障"><el-switch v-model="form.obstacle_avoid" /></el-form-item>
          <el-form-item label="折叠"><el-switch v-model="form.foldable" /></el-form-item>
          <el-form-item label="防水"><el-switch v-model="form.waterproof" /></el-form-item>
        </div>
        <el-form-item label="标签"><el-input v-model="form.tags" placeholder="逗号分隔" /></el-form-item>
        <el-form-item label="描述"><el-input v-model="form.description" type="textarea" :rows="3" resize="none" /></el-form-item>
        <div class="form-row">
          <el-form-item label="排序"><el-input-number v-model="form.sort" :min="0" style="width:100%" /></el-form-item>
          <el-form-item label="状态">
            <el-select v-model="form.status" style="width:100%">
              <el-option :label="'上架'" :value="1" />
              <el-option :label="'下架'" :value="0" />
            </el-select>
          </el-form-item>
        </div>
      </el-form>
      <template #footer>
        <button class="cancel-btn" @click="dialogVisible = false">取消</button>
        <button class="submit-btn" @click="handleSubmit">{{ isEdit ? '保存' : '创建' }}</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getDroneModels, createDroneModel, updateDroneModel, deleteDroneModel } from '@/api/droneModel'

const models = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const keyword = ref('')
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(null)

const defaultForm = { name: '', brand: '', category: '航拍机', grade: '入门', price: 0, weight: 0, max_flight_time: 0, max_speed: 0, max_range: 0, max_height: 0, camera: '', sensor: '', gps: false, obstacle_avoid: false, foldable: false, waterproof: false, tags: '', description: '', sort: 0, status: 1 }
const form = reactive({ ...defaultForm })

async function loadModels() {
  const params = { page: page.value, page_size: pageSize }
  if (keyword.value) params.keyword = keyword.value
  const res = await getDroneModels(params)
  models.value = res.data?.list || []
  total.value = res.data?.total || 0
}

function showAdd() {
  isEdit.value = false; editId.value = null
  Object.assign(form, defaultForm)
  dialogVisible.value = true
}

function handleEdit(row) {
  isEdit.value = true; editId.value = row.id
  Object.assign(form, { name: row.name, brand: row.brand, category: row.category, grade: row.grade, price: row.price, weight: row.weight, max_flight_time: row.max_flight_time, max_speed: row.max_speed, max_range: row.max_range, max_height: row.max_height, camera: row.camera, sensor: row.sensor, gps: row.gps, obstacle_avoid: row.obstacle_avoid, foldable: row.foldable, waterproof: row.waterproof, tags: row.tags, description: row.description, sort: row.sort, status: row.status })
  dialogVisible.value = true
}

async function handleSubmit() {
  if (isEdit.value) { await updateDroneModel(editId.value, form) }
  else { await createDroneModel(form) }
  ElMessage.success('操作成功'); dialogVisible.value = false; loadModels()
}

async function handleDelete(id) {
  await deleteDroneModel(id)
  ElMessage.success('删除成功'); loadModels()
}

onMounted(loadModels)
</script>

<style scoped lang="scss">
.manage-top { display: flex; align-items: center; justify-content: space-between; }
.add-btn {
  padding: 9px 20px;
  background: $primary-color;
  color: #fff;
  border: none;
  border-radius: $radius-sm;
  font-size: 14px;
  cursor: pointer;
  transition: background $transition;
  &:hover { background: $primary-dark; }
}
.mini-tag {
  font-size: 11px;
  padding: 1px 5px;
  background: #e6ffea;
  color: $success-color;
  border-radius: $radius-xs;
  margin-right: 3px;
}
.model-form { max-height: 60vh; overflow-y: auto; }
.form-row { display: flex; gap: 16px; .el-form-item { flex: 1; } }
.cancel-btn, .submit-btn {
  padding: 8px 20px;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  font-size: 14px;
  cursor: pointer;
  transition: all $transition;
  background: #fff;
  color: $text-secondary;
  &:hover { border-color: $text-muted; color: $text-primary; }
}
.submit-btn { background: $primary-color; color: #fff; border-color: $primary-color; margin-left: 10px; &:hover { background: $primary-dark; } }
</style>
