import type { ReactNode } from 'react'
import { Navigate, Outlet, Route, Routes } from 'react-router'
import AppShell from './components/AppShell'
import { getToken } from './auth'
import Login from './pages/Login'
import StationsList from './pages/StationsList'
import StationDetail from './pages/StationDetail'
import { StationEditPage, StationNewPage } from './pages/StationForm'
import ConnectionsList from './pages/ConnectionsList'
import ConnectionDetail from './pages/ConnectionDetail'
import { ConnectionEditPage, ConnectionNewPage } from './pages/ConnectionForm'
import DesignsList from './pages/DesignsList'
import Password from './pages/Password'

function RequireAuth({ children }: { children: ReactNode }) {
  return getToken() ? children : <Navigate to="/login" replace />
}

function Layout() {
  return (
    <AppShell>
      <Outlet />
    </AppShell>
  )
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route
        element={
          <RequireAuth>
            <Layout />
          </RequireAuth>
        }
      >
        <Route index element={<Navigate to="/stations" replace />} />
        <Route path="/stations" element={<StationsList />} />
        <Route path="/stations/new" element={<StationNewPage />} />
        <Route path="/stations/:id" element={<StationDetail />} />
        <Route path="/stations/:id/edit" element={<StationEditPage />} />
        <Route path="/connections" element={<ConnectionsList />} />
        <Route path="/connections/new" element={<ConnectionNewPage />} />
        <Route path="/connections/:id" element={<ConnectionDetail />} />
        <Route path="/connections/:id/edit" element={<ConnectionEditPage />} />
        <Route path="/designs" element={<DesignsList />} />
        <Route path="/password" element={<Password />} />
      </Route>
      <Route path="*" element={<Navigate to="/stations" replace />} />
    </Routes>
  )
}
