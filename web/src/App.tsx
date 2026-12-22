import { CigarPage } from './pages/CigarPage'
import { CigarsPage } from './pages/CigarsPage'
import { HistoryPage } from './pages/HistoryPage'
import { LogPage } from './pages/LogPage'
import { useRoute } from './hooks'

function Page({ route }: { route: string }) {
  if (route === '/') return <HistoryPage />
  if (route === '/cigars') return <CigarsPage />
  if (route === '/log') return <LogPage />

  const cigar = route.match(/^\/cigars\/(\d+)$/)
  if (cigar) return <CigarPage key={cigar[1]} id={Number(cigar[1])} />

  return <p className="empty">There's nothing at this address.</p>
}

export function App() {
  const route = useRoute()
  const current = (path: string) => (route === path ? 'page' : undefined)

  return (
    <>
      <header className="top">
        <nav aria-label="Main">
          <a className="brand" href="#/">
            Cigar Log
          </a>
          <a href="#/" aria-current={current('/')}>
            History
          </a>
          <a href="#/cigars" aria-current={current('/cigars')}>
            Cigars
          </a>
          <a className="button" href="#/log" aria-current={current('/log')}>
            Log a smoke
          </a>
        </nav>
      </header>
      <main>
        <Page route={route} />
      </main>
    </>
  )
}
