import { useEffect, useState } from 'preact/hooks'

import { About } from './pages/About'
import { Home } from './pages/Home'

export function App() {
  const [hash, setHash] = useState(location.hash)
  useEffect(() => {
    const onChange = () => setHash(location.hash)
    addEventListener('hashchange', onChange)
    return () => removeEventListener('hashchange', onChange)
  }, [])
  return hash === '#sobre' ? (
    <About onBack={() => (location.hash = '')} />
  ) : (
    <Home onAbout={() => (location.hash = 'sobre')} />
  )
}
