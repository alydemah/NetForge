import axios, { type AxiosInstance, type AxiosRequestConfig } from 'axios'

export class ApiClient {
  private http: AxiosInstance

  constructor(baseURL: string, config?: AxiosRequestConfig) {
    this.http = axios.create({
      baseURL,
      timeout: 15000,
      headers: {
        'Content-Type': 'application/json',
      },
      ...config,
    })
  }

  async get<T>(path: string, params?: Record<string, unknown>): Promise<T> {
    const response = await this.http.get<T>(path, { params })
    return response.data
  }

  async post<T>(path: string, data?: unknown): Promise<T> {
    const response = await this.http.post<T>(path, data)
    return response.data
  }

  async put<T>(path: string, data?: unknown): Promise<T> {
    const response = await this.http.put<T>(path, data)
    return response.data
  }

  async delete<T>(path: string): Promise<T> {
    const response = await this.http.delete<T>(path)
    return response.data
  }

  getAxiosInstance(): AxiosInstance {
    return this.http
  }
}
