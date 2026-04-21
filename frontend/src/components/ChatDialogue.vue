<script setup lang="ts">
import { ref, nextTick, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { usePresentationStore } from '@/stores/presentation'
import { sseService } from '@/services/sse'

const store = usePresentationStore()
const input = ref('')
const loading = ref(false)
const messagesRef = ref<HTMLElement>()
const router = useRouter()

const scrollToBottom = () => {
  nextTick(() => {
    if (messagesRef.value) messagesRef.value.scrollTop = messagesRef.value.scrollHeight
  })
}

const findCurrentAssistantIndex = (): number => {
  for (let i = store.messages.length - 1; i >= 0; i--) {
    if (store.messages[i].role === 'assistant') return i
  }
  return -1
}

const sendMessage = async () => {
  const text = input.value.trim()
  if (!text || loading.value) return

  store.messages.push({ role: 'user', content: text })
  store.messages.push({ role: 'assistant', content: '' })
  input.value = ''
  loading.value = true
  scrollToBottom()

  const lastIndex = store.messages.length - 1

  try {
    await sseService.chat(localStorage.getItem('token') || '', text, (msg) => {
      if (msg.content) {
        store.messages[lastIndex].content += msg.content
        scrollToBottom()
      }
      if (msg.done) {
        loading.value = false
        const html = store.messages[lastIndex].content
        localStorage.setItem('ppt_html', html)
        router.push('/presentation?new=true')
      }
    })
  } catch {
    store.messages.push({ role: 'assistant', content: '抱歉，请求失败了。' })
    scrollToBottom()
    loading.value = false
  }
}

const handleKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); sendMessage() }
}

onMounted(() => {
  // 如果 SSE 还在运行，保持 loading 状态并滚动到底部
  if (sseService.active) {
    loading.value = true
    scrollToBottom()
  }
})

onUnmounted(() => {
  // 不中断 SSE，让它在后台继续运行
})
</script>

<template>
  <div class="chat-dialogue">
    <div ref="messagesRef" class="messages">
      <div v-if="!store.messages.length" class="empty-state">
        <span class="empty-icon">◈</span>
        <p>输入演示主题开始生成</p>
      </div>
      <div v-for="(msg, i) in store.messages" :key="i" :class="['message', msg.role]">
        <span class="avatar">{{ msg.role === 'user' ? 'U' : 'AI' }}</span>
        <div class="content">{{ msg.content }}</div>
      </div>
      <div v-if="loading" class="message assistant">
        <span class="avatar">AI</span>
        <div class="content typing">
          <span class="dot" /><span class="dot" /><span class="dot" />
        </div>
      </div>
    </div>

    <div class="input-area">
      <el-input
        v-model="input"
        type="textarea"
        :rows="3"
        resize="none"
        placeholder="请输入演示主题..."
        :disabled="loading"
        @keydown="handleKeydown"
      />
      <button class="send-btn" :disabled="loading" @click="sendMessage">
        <span v-if="!loading">发送</span>
        <span v-else class="sending-dots"><span /><span /><span /></span>
      </button>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.chat-dialogue {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.messages {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  scrollbar-width: thin;
  scrollbar-color: rgba(0, 212, 255, 0.15) transparent;
}

.empty-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: $color-muted;
  font-size: 14px;

  .empty-icon {
    font-size: 32px;
    color: rgba(0, 212, 255, 0.2);
  }
}

.message {
  display: flex;
  gap: 12px;
  align-items: flex-start;

  &.user { flex-direction: row-reverse; }

  .avatar {
    width: 28px;
    height: 28px;
    border-radius: 4px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 11px;
    font-weight: 600;
    flex-shrink: 0;
    font-family: monospace;
  }

  &.user .avatar {
    background: rgba(77, 121, 255, 0.15);
    border: 1px solid rgba(77, 121, 255, 0.3);
    color: #4d79ff;
  }

  &.assistant .avatar {
    background: rgba(0, 212, 255, 0.1);
    border: 1px solid $color-border;
    color: $color-primary;
  }

  .content {
    max-width: 70%;
    padding: 10px 14px;
    font-size: 14px;
    line-height: 1.65;
    white-space: pre-wrap;
    word-break: break-word;
    border-radius: 4px;
  }

  &.user .content {
    background: rgba(77, 121, 255, 0.12);
    border: 1px solid rgba(77, 121, 255, 0.2);
    color: $color-text;
  }

  &.assistant .content {
    background: rgba(0, 212, 255, 0.05);
    border: 1px solid $color-border;
    color: $color-text;
  }

  .typing {
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 14px 16px;

    .dot {
      width: 5px;
      height: 5px;
      background: $color-primary;
      border-radius: 50%;
      opacity: 0.6;
      animation: blink 1.2s infinite;
      &:nth-child(2) { animation-delay: 0.2s; }
      &:nth-child(3) { animation-delay: 0.4s; }
    }
  }
}

@keyframes blink {
  0%, 80%, 100% { opacity: 0.2; }
  40% { opacity: 1; }
}

.input-area {
  padding: 12px 16px;
  border-top: 1px solid $color-border;
  display: flex;
  gap: 10px;
  align-items: flex-end;

  :deep(.el-textarea__inner) {
    background: rgba(8, 13, 26, 0.8);
    border: 1px solid $color-border;
    border-radius: 4px;
    color: $color-text;
    font-size: 14px;
    resize: none;
    box-shadow: none;

    &::placeholder { color: $color-muted; }
    &:focus { border-color: $color-primary; box-shadow: 0 0 0 1px rgba(0, 212, 255, 0.15); }
  }
}

.send-btn {
  height: 72px;
  width: 72px;
  border-radius: 4px;
  background: rgba(0, 212, 255, 0.08);
  border: 1px solid $color-border;
  color: $color-primary;
  font-size: 13px;
  cursor: pointer;
  flex-shrink: 0;
  transition: all 0.2s;
  font-family: inherit;

  &:hover:not(:disabled) {
    background: rgba(0, 212, 255, 0.15);
    border-color: $color-primary;
    box-shadow: 0 0 12px rgba(0, 212, 255, 0.15);
  }

  &:disabled { opacity: 0.4; cursor: not-allowed; }

  .sending-dots {
    display: flex;
    justify-content: center;
    gap: 3px;

    span {
      width: 4px;
      height: 4px;
      background: $color-primary;
      border-radius: 50%;
      animation: blink 1.2s infinite;
      &:nth-child(2) { animation-delay: 0.2s; }
      &:nth-child(3) { animation-delay: 0.4s; }
    }
  }
}
</style>
