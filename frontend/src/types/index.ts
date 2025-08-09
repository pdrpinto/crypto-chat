// Tipos para o sistema de chat

export type AppState = 'main' | 'joining-room' | 'creating-room' | 'joining-queue' | 'in-chat'

export interface UserAction {
  type: AppState
  roomId?: string
}

export interface User {
  id: string
  username: string
  isTemporary: boolean
}

export interface Room {
  id: string
  name?: string
  participants: User[]
  maxParticipants: number
  isPrivate: boolean
  createdAt: string
}

export interface ChatMessage {
  id: string
  userId: string
  username: string
  content: string
  timestamp: string
  isEncrypted: boolean
}

export interface WebSocketMessage {
  type: 'join-room' | 'leave-room' | 'chat-message' | 'user-joined' | 'user-left' | 'room-created' | 'queue-joined' | 'match-found'
  payload: any
  timestamp: string
}

export interface ApiResponse<T = any> {
  success: boolean
  data?: T
  error?: string
  message?: string
}

export interface CreateRoomRequest {
  username: string
  isPrivate: boolean
  maxParticipants?: number
}

export interface JoinRoomRequest {
  roomId: string
  username: string
}

export interface JoinQueueRequest {
  username: string
}

