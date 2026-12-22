import { api } from '../api'
import { ErrorNote, formatDate } from '../components'
import { useLoad } from '../hooks'

export function CigarsPage() {
  const { data: cigars, error } = useLoad(api.listCigars)

  return (
    <>
      <h1>Cigars</h1>
      {error && <ErrorNote message={error} />}
      {cigars?.length === 0 && (
        <p className="empty">
          No cigars yet. They're added when you <a href="#/log">log a smoke</a>.
        </p>
      )}
      {cigars && cigars.length > 0 && (
        <ul className="list">
          {cigars.map((cigar) => (
            <li key={cigar.id}>
              <a className="cigar" href={`#/cigars/${cigar.id}`}>
                <span className="row">
                  <span className="name">
                    {cigar.name}
                    {cigar.size && <span className="size"> {cigar.size}</span>}
                  </span>
                  {cigar.avgRating !== null && (
                    <span className="average">
                      <span aria-hidden="true">★ </span>
                      {cigar.avgRating.toFixed(1)}
                      <span className="visually-hidden"> average rating</span>
                    </span>
                  )}
                </span>
                <span className="meta">
                  {cigar.lastSmokedOn
                    ? `Smoked ${cigar.smokeCount === 1 ? 'once' : `${cigar.smokeCount} times`}, last on ${formatDate(cigar.lastSmokedOn)}`
                    : 'Not smoked yet'}
                </span>
              </a>
            </li>
          ))}
        </ul>
      )}
    </>
  )
}
