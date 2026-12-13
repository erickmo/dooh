import type { ReactNode } from 'react'
import { Navigate, Outlet, Route, Routes } from 'react-router'
import AppShell from './components/AppShell'
import { getToken } from './auth'
import Login from './pages/Login'
import DashboardPage from './pages/DashboardPage'
import GroupsList from './pages/GroupsList'
import GroupDetail from './pages/GroupDetail'
import StationsList from './pages/StationsList'
import StationDetail from './pages/StationDetail'
import TemplatesList from './pages/TemplatesList'
import ApiAccess from './pages/ApiAccess'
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

// New and edit are dialogs on the list and detail pages. Their old page addresses go back to the list.
// Unknown addresses (including the removed connection pages) fall through to /dashboard.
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
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/groups" element={<GroupsList />} />
        <Route path="/groups/:id" element={<GroupDetail />} />
        <Route path="/stations" element={<StationsList />} />
        <Route path="/stations/new" element={<Navigate to="/stations" replace />} />
        <Route path="/stations/:id" element={<StationDetail />} />
        <Route path="/stations/:id/edit" element={<Navigate to="/stations" replace />} />
        <Route path="/templates" element={<TemplatesList />} />
        <Route path="/designs" element={<Navigate to="/templates" replace />} />
        <Route path="/api-access" element={<ApiAccess />} />
        <Route path="/password" element={<Password />} />
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  )
}
