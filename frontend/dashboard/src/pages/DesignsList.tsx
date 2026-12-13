import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { Card, PageHeader } from '../components/ui'
import { useLoad } from '../data/useLoad'
import { count } from '../format'
import type { Design } from '../types'

// Read only: designs are files on the server. One card per design, no row click, no actions.
export default function DesignsList() {
  const designs = useLoad<Design[]>('/admin/designs')

  return (
    <>
      <Breadcrumbs items={[{ label: 'Designs' }]} />
      <PageHeader title="Designs" subtitle={designs.data && count(designs.data.length, 'design', 'designs')} />
      <LoadMessage state={designs} failText="Could not load designs." />
      {designs.data?.length === 0 && <p className="muted">No designs found.</p>}
      <div className="design-cards">
        {designs.data?.map((d) => (
          <Card key={d.id} padding="none" className="design-card">
            {/* shortcut: thumbnails are PNGs of the real player with sample promos, remake them when a design changes */}
            <img className="design-thumb" src={`/thumbs/${d.id}.png`} alt={`Preview of the ${d.name} design`} />
            <div className="design-body">
              <h2>{d.name}</h2>
              <p className="muted">{d.station_count === 0 ? 'Not used on any screen yet' : `Used on ${count(d.station_count, 'screen', 'screens')}`}</p>
            </div>
          </Card>
        ))}
      </div>
    </>
  )
}
