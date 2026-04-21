import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { PresentationResponse } from '@/types/ai'

interface Message {
  role: 'user' | 'assistant'
  content: string
}

export const usePresentationStore = defineStore('presentation', () => {
  const presentations = ref<PresentationResponse[]>([])
  const messages = ref<Message[]>([])
  return { presentations, messages }
})
