import { useState } from 'react'
import { api, type Smoke } from './api'

/** Formats YYYY-MM-DD without letting the time zone shift it by a day. */
export function formatDate(date: string): string {
  return new Date(`${date}T00:00:00`).toLocaleDateString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
  })
}

export function Stars({ rating }: { rating: number }) {
  return (
    <span className="stars" role="img" aria-label={`${rating} out of 5 stars`}>
      {'★'.repeat(rating)}
      <span className="stars-off">{'★'.repeat(5 - rating)}</span>
    </span>
  )
}

export function StarInput({ value, onChange }: { value: number; onChange: (rating: number) => void }) {
  return (
    <fieldset className="star-input">
      <legend>Rating</legend>
      {[1, 2, 3, 4, 5].map((n) => (
        <label key={n} className={n <= value ? 'on' : undefined}>
          <input type="radio" name="rating" value={n} checked={n === value} onChange={() => onChange(n)} required />
          <span aria-hidden="true">★</span>
          <span className="visually-hidden">{n === 1 ? '1 star' : `${n} stars`}</span>
        </label>
      ))}
    </fieldset>
  )
}

export function ErrorNote({ message }: { message: string }) {
  return (
    <p className="error" role="alert">
      {message}
    </p>
  )
}

interface SmokeListProps {
  smokes: Smoke[]
  onDeleted: () => void
  showCigar?: boolean
}

export function SmokeList({ smokes, onDeleted, showCigar = false }: SmokeListProps) {
  const [error, setError] = useState<string | null>(null)

  async function remove(smoke: Smoke) {
    if (!window.confirm(`Delete the ${smoke.cigarName} from ${formatDate(smoke.smokedOn)}?`)) return
    try {
      await api.deleteSmoke(smoke.id)
      setError(null)
      onDeleted()
    } catch (err) {
      setError((err as Error).message)
    }
  }

  return (
    <>
      {error && <ErrorNote message={error} />}
      <ul className="list">
        {smokes.map((smoke) => (
          <li key={smoke.id} className="smoke">
            <div className="row">
              {showCigar ? (
                <a className="name" href={`#/cigars/${smoke.cigarId}`}>
                  {smoke.cigarName}
                  {smoke.cigarSize && <span className="size"> {smoke.cigarSize}</span>}
                </a>
              ) : (
                <time className="name" dateTime={smoke.smokedOn}>
                  {formatDate(smoke.smokedOn)}
                </time>
              )}
              <Stars rating={smoke.rating} />
            </div>
            {smoke.notes && <p className="notes">{smoke.notes}</p>}
            <div className="row meta">
              <span>
                {showCigar && <time dateTime={smoke.smokedOn}>{formatDate(smoke.smokedOn)}</time>}
                {smoke.wouldBuyAgain && <span className="again">Would buy again</span>}
              </span>
              <button
                type="button"
                className="link"
                aria-label={`Delete ${smoke.cigarName}, ${formatDate(smoke.smokedOn)}`}
                onClick={() => remove(smoke)}
              >
                Delete
              </button>
            </div>
          </li>
        ))}
      </ul>
    </>
  )
}
