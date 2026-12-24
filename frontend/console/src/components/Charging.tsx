import { count, dayOf, rupiah } from '../format';
import { DetailList, StatusBadge, type DetailItem } from '../kit';

// How a client is charged, as GET /console/clients/{id}/billing gives it. The client page and its Billing section show the
// same rows from here.
export type Billing = {
  billed: boolean;
  balance: number;
  screens: number;
  free_screens: number;
  billable_screens: number;
  unused: number; // bought places that no screen uses yet
  off: number;
  price_per_month: number;
  next_end: string | null;
  default_free_screens: number;
  client_free_screens: number;
  default_free_storage_mb: number;
  client_free_storage_mb: number;
  storage_extra_mb: number;
  storage_until: string | null;
  upcoming: { kind: string; amount: number; date: string }[];
  upcoming_total: number;
};

// The one word for a client's charging, for lists. Off while it uses more than its free screens means money is left out.
export function ChargingBadge({ billed, off, billable }: { billed: boolean; off: number; billable: number }) {
  if (!billed) return <StatusBadge label="Off" tone={billable > 0 ? 'warning' : 'neutral'} />;
  if (off > 0) return <StatusBadge label={`${count(off, 'screen', 'screens')} unpaid`} tone="danger" />;
  if (billable > 0) return <StatusBadge label="Paid" tone="success" />;
  return <StatusBadge label="Free plan" tone="neutral" />;
}

export function ChargingList({ b, look }: { b: Billing; look?: 'grid' | 'rows' }) {
  const next = b.upcoming[0];
  const items: (DetailItem | false)[] = [
    { label: 'Charging', value: <StatusBadge label={b.billed ? 'On' : 'Off'} tone={b.billed ? 'success' : b.billable_screens > 0 ? 'warning' : 'neutral'} /> },
    { label: 'Wallet balance', value: rupiah(b.balance), strong: true },
    { label: 'Free screens in use', value: `${b.free_screens} of ${b.default_free_screens + b.client_free_screens}`, strong: true },
    { label: b.billed ? 'Screens to pay for' : 'Screens above the free ones', value: b.billable_screens },
    b.billed && { label: 'Screens off, not paid', value: b.off },
    { label: 'Price per screen a month', value: b.price_per_month ? rupiah(b.price_per_month) : b.billable_screens ? 'No price set' : '—', strong: b.price_per_month > 0 },
    b.billed && { label: 'All its screens, a month', value: rupiah(b.price_per_month * b.billable_screens), strong: true },
    b.storage_extra_mb > 0 && { label: 'Storage bought', value: `${b.storage_extra_mb} MB until ${dayOf(b.storage_until)}` },
    { label: 'First paid month ends', value: dayOf(b.next_end) },
    { label: 'Due in the next 30 days', value: next ? `${rupiah(b.upcoming_total)}, first on ${dayOf(next.date)}` : 'Nothing', strong: !!next },
  ];
  return <DetailList look={look} items={items} />;
}
