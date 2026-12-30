import type { Article, ArticleInput, Category, Tag, User, LoginResponse } from './types'

const base = import.meta.env.VITE_API_BASE || '/api'
let bearer: string | null = null

export function setBearerToken(value: string | null) {
  bearer = value
}

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message)
  }
}

export const json = (input: unknown): Pick<RequestInit, 'body'> => ({
  body: JSON.stringify(input)
})

export async function api<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers)
  headers.set('Accept', 'application/json')
  if (options.body && !(options.body instanceof FormData)) {
    headers.set('Content-Type', 'application/json')
  }

  if (bearer) headers.set('Authorization', `Bearer${bearer}`)
  const response = await fetch(`${base}${path}`, { ...options, headers })

  if (response.status === 204) return undefined as T

  const body: unknown = await response.json().catch(() => null)

  if (!response.ok) {
    const msg =
      body && typeof body === 'object' && 'error' in body && typeof body.error === 'string'
        ? body.error : `HTTP ${response.status}`
        throw new ApiError(response.status, msg)
  }
  return body as T
}
