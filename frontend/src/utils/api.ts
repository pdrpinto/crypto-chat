import { ApiResponse, CreateRoomRequest, JoinRoomRequest, JoinQueueRequest } from '../types'

const API_BASE_URL = '/api'

class ApiClient {
  private async request<T>(endpoint: string, options: RequestInit = {}): Promise<ApiResponse<T>> {
    try {
      const response = await fetch(`${API_BASE_URL}${endpoint}`, {
        headers: {
          'Content-Type': 'application/json',
          ...options.headers,
        },
        ...options,
      })

      const data = await response.json()
      
      if (!response.ok) {
        return {
          success: false,
          error: data.error || `HTTP ${response.status}: ${response.statusText}`,
        }
      }

      return {
        success: true,
        data,
      }
    } catch (error) {
      console.error('API request failed:', error)
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Erro de conexão',
      }
    }
  }

  async createRoom(request: CreateRoomRequest) {
    return this.request('/rooms', {
      method: 'POST',
      body: JSON.stringify(request),
    })
  }

  async joinRoom(request: JoinRoomRequest) {
    return this.request(`/rooms/${request.roomId}/join`, {
      method: 'POST',
      body: JSON.stringify({ username: request.username }),
    })
  }

  async joinQueue(request: JoinQueueRequest) {
    return this.request('/queue/join', {
      method: 'POST',
      body: JSON.stringify(request),
    })
  }

  async getRoomInfo(roomId: string) {
    return this.request(`/rooms/${roomId}`)
  }

  async leaveRoom(roomId: string, userId: string) {
    return this.request(`/rooms/${roomId}/leave`, {
      method: 'POST',
      body: JSON.stringify({ userId }),
    })
  }
}

export const apiClient = new ApiClient()

