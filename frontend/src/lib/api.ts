const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api'

export interface Model {
  id: string
  name: string
  size: number
  description: string
  url: string
}

export interface Message {
  role: 'user' | 'assistant' | 'system'
  content: string
}

class ApiService {
  private baseUrl: string

  constructor(baseUrl: string = API_BASE_URL) {
    this.baseUrl = baseUrl
  }

  async getModels(): Promise<Model[]> {
    const response = await fetch(`${this.baseUrl}/models`)
    if (!response.ok) {
      throw new Error('Failed to fetch models')
    }
    return response.json()
  }

  async downloadModel(url: string): Promise<ArrayBuffer> {
    const response = await fetch(url)
    if (!response.ok) {
      throw new Error('Failed to download model')
    }
    return response.arrayBuffer()
  }
}

export const api = new ApiService()
