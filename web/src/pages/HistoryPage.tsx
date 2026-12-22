import { api } from '../api'
import { ErrorNote, SmokeList } from '../components'
import { useLoad } from '../hooks'

export function HistoryPage() {
  const { data: smokes, error, reload } = useLoad(api.listSmokes)

  return (
    <>
      <h1>History</h1>
      {error && <ErrorNote message={error} />}
      {smokes?.length === 0 && (
        <p className="empty">
          Nothing logged yet. <a href="#/log">Log your first smoke</a>
        </p>
      )}
      {smokes && smokes.length > 0 && <SmokeList smokes={smokes} onDeleted={reload} showCigar />}
    </>
  )
}
