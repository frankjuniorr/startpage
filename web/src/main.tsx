import '@fontsource/ibm-plex-mono/500.css'
import '@fontsource/ibm-plex-sans/400.css'
import '@fontsource/ibm-plex-sans/500.css'
import '@fontsource/michroma/400.css'
import { render } from 'preact'

import { App } from './App'
import './styles.css'

render(<App />, document.getElementById('app')!)
