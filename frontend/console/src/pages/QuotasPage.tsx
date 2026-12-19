import Breadcrumbs from '../components/Breadcrumbs'
import { PageHeader } from '../components/ui'
import FreeScreensCard from './FreeScreensCard'
import StorageCard from './StorageCard'

// Quotas: how many screens a new client may have, and the free storage and storage packs for every client.
export default function QuotasPage() {
  return (
    <>
      <Breadcrumbs items={[{ label: 'Quotas' }]} />
      <PageHeader title="Quotas" subtitle="Free screens and storage for new clients, and the storage packs clients can buy" />
      <div className="row">
        <FreeScreensCard />
        <StorageCard />
      </div>
    </>
  )
}
