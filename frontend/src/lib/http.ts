const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v1'

export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

export async function apiFetch<T>(
  path: string,
  init?: RequestInit,
): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers || {}),
    },
    ...init,
  })

  if (!response.ok) {
    const errorPayload = (await response.json().catch(() => null)) as {
      error?: string
    } | null

    throw new ApiError(
      errorPayload?.error || `Request failed with status ${response.status}`,
      response.status,
    )
  }

  return (await response.json()) as T
}
