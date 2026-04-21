import { usePresentationStore } from '@/stores/presentation'

export interface SSEMessage {
  content: string
  done: boolean
}

type SSECallback = (msg: SSEMessage) => void

class SSEService {
  private controller: ReadableStreamDefaultReader<Uint8Array> | null = null
  private abortController: AbortController | null = null
  private isActive = false

  get active(): boolean {
    return this.isActive
  }

  async chat(token: string, text: string, onMessage: SSECallback): Promise<void> {
    this.abortController = new AbortController()
    this.isActive = true

    const response = await fetch('/api/ai/chat', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify({ promptKey: 'ppt', messages: [{ role: 'user', content: text }] }),
      signal: this.abortController.signal,
    })

    if (!response.ok) {
      this.isActive = false
      throw new Error('请求失败')
    }

    const reader = response.body?.getReader()
    if (!reader) {
      this.isActive = false
      throw new Error('无法读取响应流')
    }

    this.controller = reader
    const decoder = new TextDecoder()
    let buffer = ''

    while (true) {
      const { done, value } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })
      const lines = buffer.split('\n')
      buffer = lines.pop() || ''
      for (const line of lines) {
        if (line.startsWith('data:')) {
          try {
            const json: SSEMessage = JSON.parse(line.slice(5))
            onMessage(json)
          } catch {}
        }
      }
    }

    this.isActive = false
  }

  abort(): void {
    this.controller?.cancel()
    this.abortController?.abort()
    this.controller = null
    this.abortController = null
    this.isActive = false
  }
}

export const sseService = new SSEService()
