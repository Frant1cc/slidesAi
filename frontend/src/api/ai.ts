import request from './request'
import type { ChatRequest, ChatResponse, PresentationRequest } from '@/types/ai'

export const chat = (data: ChatRequest) => {
  return request.post<any, ChatResponse>('/ai/chat', data)
}

export const savePresentation = (data: PresentationRequest) => {
  return request.post<any, any>('/presentation', data)
}

export const getPresentations = () => {
  return request.get<any, any>('/presentation')
}

export const deletePresentation = (id: string) => {
  return request.delete<any, any>(`/presentation/${id}`)
}
