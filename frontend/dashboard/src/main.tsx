import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import '@fontsource-variable/geist'
import './kit/styles.css'
import './tokens.css'
import './dooh.css'
import { applyTheme } from './kit/theme'
import { appConfig } from './config/app.config'
import App from './App.tsx'

applyTheme(appConfig.theme)

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter basename={import.meta.env.BASE_URL.replace(/\/$/, '')}>
      <App />
    </BrowserRouter>
  </StrictMode>,
)
