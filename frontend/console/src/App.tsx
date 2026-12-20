import type { ReactNode } from 'react';
import { Navigate, Outlet, Route, Routes } from 'react-router';
import AppShell from './components/AppShell';
import { getToken } from './auth';
import Login from './pages/Login';
import ClientsList from './pages/ClientsList';
import ClientDetail, { ClientAccess, ClientBilling, ClientOverview, ClientShare } from './pages/ClientDetail';
import PricingPage from './pages/PricingPage';
import DashboardPage from './pages/DashboardPage';
import StoragePage from './pages/StoragePage';
import MailSettingsPage from './pages/MailSettingsPage';
import QuotasPage from './pages/QuotasPage';

function RequireAuth({ children }: { children: ReactNode }) {
  return getToken() ? children : <Navigate to="/login" replace />;
}

function Layout() {
  return (
    <AppShell>
      <Outlet />
    </AppShell>
  );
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
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/clients" element={<ClientsList />} />
        <Route path="/clients/new" element={<Navigate to="/clients" replace />} />
        <Route path="/clients/:id" element={<ClientDetail />}>
          <Route index element={<ClientOverview />} />
          <Route path="access" element={<ClientAccess />} />
          <Route path="billing" element={<ClientBilling />} />
          <Route path="share" element={<ClientShare />} />
        </Route>
        <Route path="/pricing" element={<PricingPage />} />
        <Route path="/storage" element={<StoragePage />} />
        <Route path="/quotas" element={<QuotasPage />} />
        <Route path="/sign-up" element={<MailSettingsPage />} />
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  );
}
