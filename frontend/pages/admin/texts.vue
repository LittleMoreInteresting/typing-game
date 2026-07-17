<template>
  <div>
    <AppHeader />
    <main class="max-w-5xl mx-auto p-4 md:p-8">
      <div class="flex items-center justify-between mb-6">
        <div>
          <h1 class="text-2xl font-extrabold text-gray-800">Text Management</h1>
          <p class="text-gray-400 text-sm mt-1">Manage typing texts</p>
        </div>
        <el-button type="primary" @click="openCreateDialog">Add Text</el-button>
      </div>

      <!-- Text List -->
      <div class="bg-white rounded-3xl shadow-lg shadow-gray-100 border border-gray-100 overflow-hidden">
        <el-table :data="texts" v-loading="loading" style="width: 100%">
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column label="Content" min-width="200">
            <template #default="{ row }">
              <span class="text-sm text-gray-600 line-clamp-2">{{ row.content }}</span>
            </template>
          </el-table-column>
          <el-table-column label="Difficulty" width="120">
            <template #default="{ row }">
              <el-tag :type="difficultyTagType(row.difficulty)" size="small">{{ row.difficulty }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="Tags" width="200">
            <template #default="{ row }">
              <el-tag v-for="tag in row.tags" :key="tag" size="small" class="mr-1 mb-1">{{ tag }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="Actions" width="200" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="openEditDialog(row)">Edit</el-button>
              <el-button size="small" type="warning" @click="setDaily(row)">Daily</el-button>
              <el-button size="small" type="danger" @click="deleteText(row)">Delete</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="flex items-center justify-between px-6 py-4 border-t border-gray-100">
          <span class="text-sm text-gray-400">Total: {{ total }}</span>
          <el-pagination
            v-model:current-page="page"
            :page-size="pageSize"
            :total="total"
            layout="prev, pager, next"
            @current-change="fetchTexts"
          />
        </div>
      </div>

      <!-- Create/Edit Dialog -->
      <el-dialog v-model="dialogVisible" :title="editingId ? 'Edit Text' : 'Add Text'" width="600px">
        <el-form :model="form" label-width="100px">
          <el-form-item label="Content">
            <el-input v-model="form.content" type="textarea" :rows="4" placeholder="Enter the typing text..." />
          </el-form-item>
          <el-form-item label="Difficulty">
            <el-select v-model="form.difficulty" placeholder="Select difficulty">
              <el-option label="Easy" value="easy" />
              <el-option label="Medium" value="medium" />
              <el-option label="Hard" value="hard" />
            </el-select>
          </el-form-item>
          <el-form-item label="Tags">
            <el-select v-model="form.tags" multiple filterable allow-create placeholder="Add tags">
              <el-option v-for="t in ['basic', 'science', 'technology', 'history', 'story']" :key="t" :label="t" :value="t" />
            </el-select>
          </el-form-item>
          <el-form-item label="Status">
            <el-select v-model="form.status">
              <el-option label="Active" value="active" />
              <el-option label="Inactive" value="inactive" />
            </el-select>
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="dialogVisible = false">Cancel</el-button>
          <el-button type="primary" @click="saveText" :loading="saving">{{ editingId ? 'Update' : 'Create' }}</el-button>
        </template>
      </el-dialog>
    </main>
  </div>
</template>

<script setup lang="ts">
import type { TextItem, PaginatedResponse } from '~/types'

definePageMeta({ middleware: 'admin' })

const apiBase = useRuntimeConfig().public.apiBase
const authStore = useAuthStore()

const texts = ref<TextItem[]>([])
const loading = ref(true)
const total = ref(0)
const page = ref(1)
const pageSize = 20

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const saving = ref(false)

const form = reactive({
  content: '',
  difficulty: 'easy',
  tags: [] as string[],
  status: 'active'
})

function difficultyTagType(d: string) {
  if (d === 'easy') return 'success'
  if (d === 'medium') return 'warning'
  return 'danger'
}

async function fetchTexts() {
  if (!authStore.getToken()) {
    navigateTo('/login')
    return
  }
  loading.value = true
  try {
    const res = await $fetch<PaginatedResponse<TextItem>>(`${apiBase}/texts`, {
      params: { page: page.value, page_size: pageSize },
      headers: authStore.getAuthHeaders()
    })
    texts.value = res.items || []
    total.value = res.total || 0
  } catch {
    texts.value = []
  } finally {
    loading.value = false
  }
}

function openCreateDialog() {
  editingId.value = null
  form.content = ''
  form.difficulty = 'easy'
  form.tags = []
  form.status = 'active'
  dialogVisible.value = true
}

function openEditDialog(row: TextItem) {
  editingId.value = row.id
  form.content = row.content
  form.difficulty = row.difficulty
  form.tags = [...row.tags]
  form.status = row.status
  dialogVisible.value = true
}

async function saveText() {
  if (!form.content.trim()) return
  saving.value = true
  try {
    if (editingId.value) {
      await $fetch(`${apiBase}/texts/${editingId.value}`, {
        method: 'PUT',
        headers: authStore.getAuthHeaders(),
        body: { ...form }
      })
    } else {
      await $fetch(`${apiBase}/texts`, {
        method: 'POST',
        headers: authStore.getAuthHeaders(),
        body: { ...form }
      })
    }
    dialogVisible.value = false
    fetchTexts()
  } catch (e: any) {
    ElMessage.error(e?.data?.error || 'Failed to save text')
  } finally {
    saving.value = false
  }
}

async function deleteText(row: TextItem) {
  try {
    await ElMessageBox.confirm(`Delete this text?`, 'Confirm', { type: 'warning' })
    await $fetch(`${apiBase}/texts/${row.id}`, {
      method: 'DELETE',
      headers: authStore.getAuthHeaders()
    })
    fetchTexts()
  } catch {}
}

async function setDaily(row: TextItem) {
  try {
    await $fetch(`${apiBase}/texts/${row.id}/daily`, {
      method: 'POST',
      params: { difficulty: row.difficulty },
      headers: authStore.getAuthHeaders()
    })
    ElMessage.success('Set as daily text')
  } catch (e: any) {
    ElMessage.error(e?.data?.error || 'Failed to set daily text')
  }
}

onMounted(() => {
  authStore.getToken()
  fetchTexts()
})
</script>
