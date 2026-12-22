// These types mirror the structs in internal/store.

export interface Cigar {
  id: number
  name: string
  size: string
}

export interface CigarSummary extends Cigar {
  smokeCount: number
  avgRating: number | null
  lastSmokedOn: string | null
}

export interface CigarDetail extends CigarSummary {
  smokes: Smoke[]
}

export interface NewSmoke {
  cigarId: number
  smokedOn: string // YYYY-MM-DD
  rating: number
  notes: string
  wouldBuyAgain: boolean
}

export interface Smoke extends NewSmoke {
  id: number
  cigarName: string
  cigarSize: string
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, {
      method,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new Error("Can't reach the server. Check your connection and try again.")
  }
  if (!res.ok) {
    const data = await res.json().catch(() => null)
    throw new Error(data?.error ?? `The server returned an error (${res.status}).`)
  }
  return res.status === 204 ? (undefined as T) : res.json()
}

export const api = {
  listCigars: () => request<CigarSummary[]>('GET', '/cigars'),
  getCigar: (id: number) => request<CigarDetail>('GET', `/cigars/${id}`),
  createCigar: (cigar: Omit<Cigar, 'id'>) => request<Cigar>('POST', '/cigars', cigar),
  listSmokes: () => request<Smoke[]>('GET', '/smokes'),
  createSmoke: (smoke: NewSmoke) => request<Smoke>('POST', '/smokes', smoke),
  deleteSmoke: (id: number) => request<void>('DELETE', `/smokes/${id}`),
}
