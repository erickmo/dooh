import { useEffect, useState, type ReactNode } from 'react'
import { Navigate, Outlet, Route, Routes, useLocation, useParams } from 'react-router'
import AppShell from './components/AppShell'
import { getToken, loginPath } from './auth'
import { api } from './api'
import { setDisplayZone } from './format'
import Login from './pages/Login'
import Register from './pages/Register'
import BillingPage from './pages/Billing'
import Verify from './pages/Verify'
import Forgot from './pages/Forgot'
import Reset from './pages/Reset'
import TimeZone, { type TimeZoneSettings } from './pages/TimeZone'
import DashboardPage from './pages/DashboardPage'
import GroupsPage from './pages/GroupsPage'
import GroupDetail from './pages/GroupDetail'
import ScreensList from './pages/ScreensList'
import ScreenDetail from './pages/ScreenDetail'
import TemplatesList from './pages/TemplatesList'
import ApiAccess from './pages/ApiAccess'
import Password from './pages/Password'
import TeamPage from './pages/TeamPage'
import { t } from './i18n'

function RequireAuth({ children }: { children: ReactNode }) {
  const { pathname, search } = useLocation()
  return getToken() ? children : <Navigate to={loginPath(pathname + search)} replace />
}

// The signed-in pages wait for the client's saved time zone first, so every time on screen uses it.
// If the zone cannot be loaded, the pages still open and show times in the browser's zone.
function Layout() {
  const [zoneReady, setZoneReady] = useState(false)
  useEffect(() => {
    let current = true
    // Clear the zone first, so a failed load never shows the previous client's zone.
    setDisplayZone(undefined)
    api<TimeZoneSettings>('GET', '/admin/time-zone')
      .then((v) => {
        if (current) setDisplayZone(v.time_zone)
      })
      .catch(() => {})
      .finally(() => {
        if (current) setZoneReady(true)
      })
    return () => {
      current = false
    }
  }, [])
  return <AppShell>{zoneReady ? <Outlet /> : <p className="muted">{t('Loading…')}</p>}</AppShell>
}

// The showing report was a page of its own; it is a tab of the group page now.
function ReportMoved() {
  return <Navigate to={`/groups/${useParams().id}?tab=report`} replace />
}

// New and edit are dialogs on the list and detail pages. Their old page addresses go back to the list.
// Unknown addresses (including the removed connection pages) fall through to /dashboard.
export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route path="/register" element={<Register />} />
      <Route path="/verify" element={<Verify />} />
      <Route path="/forgot" element={<Forgot />} />
      <Route path="/reset" element={<Reset />} />
      <Route
        element={
          <RequireAuth>
            <Layout />
          </RequireAuth>
        }
      >
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/groups" element={<GroupsPage />}>
          <Route path=":id" element={<GroupDetail />} />
        </Route>
        <Route path="/groups/:id/report" element={<ReportMoved />} />
        <Route path="/screens" element={<ScreensList />} />
        <Route path="/screens/new" element={<Navigate to="/screens" replace />} />
        <Route path="/screens/:id" element={<ScreenDetail />} />
        <Route path="/screens/:id/edit" element={<Navigate to="/screens" replace />} />
        <Route path="/stations/*" element={<Navigate to="/screens" replace />} />
        <Route path="/templates" element={<TemplatesList />} />
        <Route path="/designs" element={<Navigate to="/templates" replace />} />
        <Route path="/api-access" element={<ApiAccess />} />
        <Route path="/password" element={<Password />} />
        <Route path="/time-zone" element={<TimeZone />} />
        <Route path="/billing" element={<BillingPage />} />
        <Route path="/team" element={<TeamPage />} />
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  )
}
