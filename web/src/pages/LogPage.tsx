import { useState, type FormEvent } from 'react'
import { api, type Cigar } from '../api'
import { ErrorNote, StarInput } from '../components'
import { useLoad } from '../hooks'

const NEW_CIGAR = 'new'

/** Today's date where you are. toISOString would give the UTC date. */
function today(): string {
  const now = new Date()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${now.getFullYear()}-${month}-${day}`
}

export function LogPage() {
  const { data: saved, error: loadError } = useLoad(api.listCigars)
  const [added, setAdded] = useState<Cigar | null>(null)
  const [choice, setChoice] = useState(NEW_CIGAR)
  const [name, setName] = useState('')
  const [size, setSize] = useState('')
  const [smokedOn, setSmokedOn] = useState(today)
  const [rating, setRating] = useState(0)
  const [notes, setNotes] = useState('')
  const [wouldBuyAgain, setWouldBuyAgain] = useState(false)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const cigars: Cigar[] = [...(saved ?? []), ...(added ? [added] : [])]

  async function submit(event: FormEvent) {
    event.preventDefault()
    setSaving(true)
    setError(null)
    try {
      let cigarId = Number(choice)
      if (choice === NEW_CIGAR) {
        const cigar = await api.createCigar({ name, size })
        cigarId = cigar.id
        // Select the new cigar now. If saving the smoke fails, trying again
        // then won't try to add the same cigar twice.
        setAdded(cigar)
        setChoice(String(cigar.id))
      }
      await api.createSmoke({ cigarId, smokedOn, rating, notes, wouldBuyAgain })
      window.location.hash = '/'
    } catch (err) {
      setError((err as Error).message)
      setSaving(false)
    }
  }

  return (
    <>
      <h1>Log a smoke</h1>
      {loadError && <ErrorNote message={`Couldn't load your cigars: ${loadError}`} />}
      <form onSubmit={submit}>
        {cigars.length > 0 && (
          <label>
            Cigar
            <select value={choice} onChange={(e) => setChoice(e.target.value)}>
              <option value={NEW_CIGAR}>Add a new cigar</option>
              {cigars.map((cigar) => (
                <option key={cigar.id} value={cigar.id}>
                  {cigar.size ? `${cigar.name} (${cigar.size})` : cigar.name}
                </option>
              ))}
            </select>
          </label>
        )}
        {choice === NEW_CIGAR && (
          <div className="pair">
            <label>
              Cigar name
              <input value={name} onChange={(e) => setName(e.target.value)} required autoComplete="off" />
            </label>
            <label>
              Size (optional)
              <input
                value={size}
                onChange={(e) => setSize(e.target.value)}
                placeholder="Robusto, Toro..."
                autoComplete="off"
              />
            </label>
          </div>
        )}
        <StarInput value={rating} onChange={setRating} />
        <label>
          Date
          <input type="date" value={smokedOn} onChange={(e) => setSmokedOn(e.target.value)} required />
        </label>
        <label>
          Notes (optional)
          <textarea rows={4} value={notes} onChange={(e) => setNotes(e.target.value)} />
        </label>
        <label className="check">
          <input type="checkbox" checked={wouldBuyAgain} onChange={(e) => setWouldBuyAgain(e.target.checked)} />
          Would buy again
        </label>
        {error && <ErrorNote message={error} />}
        <button className="button" disabled={saving}>
          {saving ? 'Saving...' : 'Save'}
        </button>
      </form>
    </>
  )
}
