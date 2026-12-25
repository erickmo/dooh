import { SectionPage, type Section } from '../components/SectionPage';
import PricingPage from './PricingPage';
import QuotasPage from './QuotasPage';
import StoragePage from './StoragePage';
import MailSettingsPage from './MailSettingsPage';
import PaymentSettingsPage from './PaymentSettingsPage';
import WebsitePage from './WebsitePage';

// Settings. Old addresses /pricing, /quotas, /storage and /sign-up redirect here (App.tsx).
const sections: Section[] = [
  { key: 'pricing', label: 'Pricing', page: <PricingPage /> },
  { key: 'quotas', label: 'Quotas', page: <QuotasPage /> },
  { key: 'storage', label: 'Storage', page: <StoragePage /> },
  { key: 'website', label: 'Website', page: <WebsitePage /> },
  { key: 'payment', label: 'Online payment', group: 'Connection', page: <PaymentSettingsPage /> },
  { key: 'email', label: 'Email connection', group: 'Connection', page: <MailSettingsPage /> },
];

export default function SettingsPage() {
  return <SectionPage title="Settings" sections={sections} />;
}
