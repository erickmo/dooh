import { useState } from 'react'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { Card, Field, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'

type Tier = { from_screens: number; price_per_month: number }

// Prices for screens, in rupiah for each screen each month. A client pays the tier with the highest "From screens"
// that is not above its own screen count. Saving replaces every tier at once. With no tiers, clients cannot buy months.
export default function PricingPage() {
  const saved = useLoad<Tier[]>('/console/pricing')
  const [edit, setEdit] = useState<Tier[]>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [done, setDone] = useState(false)
  const rows = edit ?? saved.data ?? []

  function change(i: number, field: keyof Tier, value: number) {
    setEdit(rows.map((t, j) => (j === i ? { ...t, [field]: value } : t)))
    setDone(false)
  }

  function add() {
    const next = rows.length ? rows[rows.length - 1].from_screens + 1 : 1
    setEdit([...rows, { from_screens: next, price_per_month: 0 }])
    setDone(false)
  }

  function remove(i: number) {
    setEdit(rows.filter((_, j) => j !== i))
    setDone(false)
  }

  async function save() {
    setBusy(true)
    setError(undefined)
    setDone(false)
    try {
      await api('PUT', '/console/pricing', rows)
      setEdit(undefined)
      saved.reload()
      setDone(true)
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'Pricing' }]} />
      <PageHeader title="Pricing" subtitle="What one screen costs each month, by how many screens the client has" />
      <div className="row">
        {!saved.data && <LoadMessage state={saved} failText="Could not load the prices." />}
        {saved.data && (
          <Card
            title="Price tiers"
            footer={
              <>
                <button type="button" className="btn-outline" onClick={add}>
                  Add tier
                </button>
                <button type="button" className="btn-primary" onClick={save} disabled={busy}>
                  Save prices
                </button>
              </>
            }
          >
            {rows.length === 0 && <p className="muted">No prices yet. Clients cannot buy months until you add a tier.</p>}
            {rows.map((t, i) => (
              <div key={i} style={{ display: 'flex', gap: 12, alignItems: 'flex-end', flexWrap: 'wrap', marginBottom: 12 }}>
                <Field label="From screens" required>
                  <input className="ctl" type="number" min={1} value={t.from_screens} onChange={(e) => change(i, 'from_screens', Number(e.target.value))} />
                </Field>
                <Field label="Rupiah per screen a month" required>
                  <input className="ctl" type="number" min={1} value={t.price_per_month} onChange={(e) => change(i, 'price_per_month', Number(e.target.value))} />
                </Field>
                <button type="button" className="btn-outline" onClick={() => remove(i)}>
                  Remove
                </button>
              </div>
            ))}
            {error && <p className="error" role="alert">{error}</p>}
            {done && <p className="muted" role="status">Prices saved.</p>}
          </Card>
        )}
      </div>
    </>
  )
}
