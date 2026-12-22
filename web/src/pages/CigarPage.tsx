import { useCallback } from 'react'
import { api } from '../api'
import { ErrorNote, SmokeList } from '../components'
import { useLoad } from '../hooks'

export function CigarPage({ id }: { id: number }) {
  const { data: cigar, error, reload } = useLoad(useCallback(() => api.getCigar(id), [id]))

  if (error) return <ErrorNote message={error} />
  if (!cigar) return null

  const again = cigar.smokes.filter((smoke) => smoke.wouldBuyAgain).length

  return (
    <>
      <h1>{cigar.name}</h1>
      {cigar.size && <p className="subtitle">{cigar.size}</p>}
      {cigar.avgRating === null ? (
        <p className="empty">
          Not smoked yet. <a href="#/log">Log a smoke</a>
        </p>
      ) : (
        <>
          <dl className="figures">
            <div>
              <dt>Average rating</dt>
              <dd>{cigar.avgRating.toFixed(1)}</dd>
            </div>
            <div>
              <dt>Times smoked</dt>
              <dd>{cigar.smokeCount}</dd>
            </div>
            <div>
              <dt>Would buy again</dt>
              <dd>
                {again} of {cigar.smokeCount}
              </dd>
            </div>
          </dl>
          <SmokeList smokes={cigar.smokes} onDeleted={reload} />
        </>
      )}
    </>
  )
}
