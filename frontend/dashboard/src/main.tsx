import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider, createBrowserRouter } from 'react-router'
import '@fontsource-variable/plus-jakarta-sans'
import './kit/styles.css'
import './tokens.css'
import './dooh.css'
import { applyTheme } from './kit/theme'
import { appConfig } from './config/app.config'
import App from './App.tsx'

applyTheme(appConfig)

// A data router, so an open dialog can hold browser Back (see kit/Dialog.tsx). Addresses are unchanged.
const router = createBrowserRouter([{ path: '*', element: <App /> }], {
  basename: import.meta.env.BASE_URL.replace(/\/$/, '') || '/',
})

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>,
)
