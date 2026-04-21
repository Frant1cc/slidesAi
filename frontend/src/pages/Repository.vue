<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getPresentations, deletePresentation } from '@/api/ai'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import type { PresentationResponse } from '@/types/ai'
import { usePresentationStore } from '@/stores/presentation'

const router = useRouter()
const store = usePresentationStore()
const loading = ref(false)

onMounted(async () => {
  if (store.presentations.length) return
  loading.value = true
  try {
    const res: any = await getPresentations()
    store.presentations = res.data || []
  } catch {
    ElMessage.error('获取列表失败')
  } finally {
    loading.value = false
  }
})

const viewPresentation = (p: PresentationResponse) => {
  localStorage.setItem('ppt_html', p.html_code)
  router.push('/presentation')
}

const handleDelete = async (p: PresentationResponse, e: Event) => {
  e.stopPropagation()
  try {
    await ElMessageBox.confirm(`确定删除 "${p.title}" 吗？`, '删除确认', {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await deletePresentation(p.id)
    store.presentations = store.presentations.filter(item => item.id !== p.id)
    ElMessage.success('删除成功')
  } catch {
    // user cancel or error
  }
}
</script>

<template>
  <div class="repository-page">
    <div v-if="loading" class="empty-tip">加载中...</div>
    <div v-else-if="!store.presentations.length" class="empty-tip">暂无演示文稿</div>
    <div v-else class="list">
      <div v-for="p in store.presentations" :key="p.id" class="item" @click="viewPresentation(p)">
        <span class="title">{{ p.title }}</span>
        <div class="right">
          <span class="date">{{ new Date(p.created_at * 1000).toLocaleDateString() }}</span>
          <button class="delete-btn" @click="handleDelete(p, $event)">删除</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.repository-page {
  height: 100%;
  display: flex;
  flex-direction: column;
}
.empty-tip {
  color: #888;
  font-size: 14px;
  text-align: center;
  margin-top: 100px;
}
.list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.item {
  padding: 16px;
  background: rgba(0, 212, 255, 0.05);
  border: 1px solid rgba(0, 212, 255, 0.15);
  border-radius: 4px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  cursor: pointer;
  &:hover { background: rgba(0, 212, 255, 0.1); }
}
.title { color: $color-text; font-size: 14px; }
.right { display: flex; align-items: center; gap: 12px; }
.date { color: $color-muted; font-size: 12px; }
.delete-btn {
  padding: 4px 10px;
  background: rgba(255, 77, 77, 0.1);
  border: 1px solid rgba(255, 77, 77, 0.3);
  border-radius: 4px;
  color: #ff4d6d;
  font-size: 12px;
  cursor: pointer;
  &:hover { background: rgba(255, 77, 77, 0.2); }
}
</style>
