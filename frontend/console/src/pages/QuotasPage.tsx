import Breadcrumbs from '../components/Breadcrumbs';
import { PageHeader } from '../kit';
import FreeScreensCard from './FreeScreensCard';
import StorageCard from './StorageCard';

// Quotas: how many screens a new client may have, and the free storage and storage packs for every client.
export default function QuotasPage() {
  return (
    <div className="ui3-page">
      <Breadcrumbs items={[{ label: 'Quotas' }]} />
      <PageHeader title="Quotas" subtitle="Free screens and storage for new clients, and the storage packs clients can buy" />
      <div className="grid items-start gap-5 lg:grid-cols-2">
        <FreeScreensCard />
        <StorageCard />
      </div>
    </div>
  );
}
