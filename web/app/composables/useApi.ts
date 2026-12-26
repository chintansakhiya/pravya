import { FetchError } from 'ofetch'

type Method = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'

/** Calls the Go API and returns its data. Failures throw an Error with a message fit to show. */
export async function api<T>(path: string, method: Method = 'GET', body?: object): Promise<T> {
  try {
    const res = await $fetch<{ data: T }>(`/api/v1${path}`, { method, body, retry: 0 })
    return res.data
  }
  catch (err) {
    const reply = err instanceof FetchError ? err.data : null
    if (reply?.status === 'fail' && typeof reply.data === 'string') {
      throw new Error(sentence(reply.data))
    }
    if (reply?.status === 'error') {
      throw new Error('The server could not finish this. Try again.')
    }
    throw new Error('Can\'t reach the API. Check that the Go server is running.')
  }
}

function sentence(text: string): string {
  const first = text.charAt(0).toUpperCase() + text.slice(1)
  return /[.!?]$/.test(first) ? first : `${first}.`
}

export function errorText(err: unknown): string {
  return err instanceof Error ? err.message : 'Something went wrong. Try again.'
}
