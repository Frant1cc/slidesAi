<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { savePresentation } from '@/api/ai'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRoute } from 'vue-router'

const route = useRoute()
const pptHtml = ref('')
const iframeRef = ref<HTMLIFrameElement>()
const isNew = ref(false)

onMounted(() => {
  pptHtml.value = localStorage.getItem('ppt_html') || ''
  isNew.value = route.query.new === 'true'
})

const fullscreen = () => iframeRef.value?.requestFullscreen()

const handleSave = async () => {
  if (!pptHtml.value) return
  try {
    const title = await ElMessageBox.prompt('请输入演示文稿标题', '保存', {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      inputValue: '我的PPT',
    })
    await savePresentation({ title: title.value || '我的PPT', html_code: pptHtml.value })
    ElMessage.success('保存成功')
  } catch {
    // user cancel, do nothing
  }
}
</script>

<template>
  <div class="presentation-page">
    <div class="reveal-wrapper">
      <button v-if="pptHtml" class="fullscreen-btn" @click="fullscreen">全屏</button>
      <button v-if="pptHtml && isNew" class="save-btn" @click="handleSave">保存</button>
      <iframe v-if="pptHtml" ref="iframeRef" :srcdoc="pptHtml" class="ppt-frame" />
      <div v-else class="empty-tip">暂无演示文稿，请先在创建页面生成</div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.presentation-page {
  height: 100%;
}
.reveal-wrapper {
  width: 100%;
  height: 100%;
  border-radius: 12px;
  overflow: hidden;
  position: relative;
}
.fullscreen-btn {
  position: absolute;
  top: 12px;
  right: 12px;
  z-index: 10;
  padding: 6px 14px;
  background: rgba(0, 212, 255, 0.1);
  border: 1px solid rgba(0, 212, 255, 0.3);
  border-radius: 4px;
  color: #00d4ff;
  font-size: 13px;
  cursor: pointer;
  &:hover { background: rgba(0, 212, 255, 0.2); }
}
.save-btn {
  position: absolute;
  top: 12px;
  right: 80px;
  z-index: 10;
  padding: 6px 14px;
  background: rgba(0, 212, 255, 0.15);
  border: 1px solid rgba(0, 212, 255, 0.4);
  border-radius: 4px;
  color: #00d4ff;
  font-size: 13px;
  cursor: pointer;
  &:hover:not(:disabled) { background: rgba(0, 212, 255, 0.25); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}
.ppt-frame {
  width: 100%;
  height: 100%;
  border: none;
}
.empty-tip {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #888;
  font-size: 14px;
  background: #1a1a2e;
  border-radius: 12px;
}
</style>
