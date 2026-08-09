import axios, { AxiosError, type AxiosInstance } from 'axios'
import { ApiError } from './errors'

export const API_BASE_URL = import.meta.env.PUBLIC_API_BASE_URL ?? '/api/v1'

let accessToken: string | null = null

export function setAccessToken(token: string | null): void {
  accessToken = token
}

export const api: AxiosInstance = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10_000,
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.request.use((config) => {
  if (accessToken) {
    config.headers.Authorization = `Bearer ${accessToken}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    const data = error.response?.data as {
      error?: { code?: string; message?: string; details?: Record<string, string> }
    } | undefined
    throw new ApiError(
      data?.error?.code ?? 'UNKNOWN',
      data?.error?.message ?? error.message ?? 'Network error',
      data?.error?.details,
      error.response?.status,
    )
  },
)
