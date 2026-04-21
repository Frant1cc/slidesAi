export interface ChatMessage {
  role: 'user' | 'assistant' | 'system'
  content: string
}

export interface ChatRequest {
  promptKey?: string
  systemPrompt?: string
  messages: ChatMessage[]
}

export interface ChatResponse {
  reply: string
}

export interface PresentationRequest {
  title: string
  html_code: string
}

export interface PresentationResponse {
  id: string
  user_id: string
  title: string
  html_code: string
  created_at: number
}
