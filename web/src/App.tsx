import { useEffect, useState } from 'preact/hooks'

import { About } from './pages/About'
import { Dashboard } from './pages/Dashboard'
import { Home } from './pages/Home'

export function App() {
  const [hash, setHash] = useState(location.hash)
  useEffect(() => {
    const onChange = () => setHash(location.hash)
    addEventListener('hashchange', onChange)
    return () => removeEventListener('hashchange', onChange)
  }, [])
  if (hash === '#dashboard') return <Dashboard onBack={() => (location.hash = '')} />
  return hash === '#sobre' ? (
    <About onBack={() => (location.hash = '')} />
  ) : (
    <Home onAbout={() => (location.hash = 'sobre')} />
  )
}
