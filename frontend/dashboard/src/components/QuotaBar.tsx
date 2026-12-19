import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { useLocation } from 'react-router'
import { HardDrive, Monitor, Plus } from 'lucide-react'
import Dialog from './Dialog'
import { Field } from './ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { money } from '../format'

// What the top bar needs from GET /admin/billing.
type QuotaBilling = {
  balance: number
  screens: number
  screen_cap: number
  storage_used_bytes: number
  storage_limit_bytes: number
  storage_packs: { id: number; size_mb: number; price_per_month: number }[]
}

type Which = 'storage' | 'screens'

const MB = 1024 * 1024

// Bytes as MB with at most two decimals: 0.42, 1, 10.5.
function megabytes(bytes: number): string {
  return (bytes / MB).toFixed(2).replace(/\.?0+$/, '')
}

// QuotaBar: storage and screens in the top bar, each with a + that opens the purchase. The numbers reload when the page changes.
export default function QuotaBar() {
  const billing = useLoad<QuotaBilling>('/admin/billing')
  const { reload } = billing
  const { pathname } = useLocation()
  const seen = useRef(pathname)
  const [open, setOpen] = useState<Which>()
  const b = billing.data

  useEffect(() => {
    if (seen.current === pathname) return
    seen.current = pathname
    reload()
  }, [pathname, reload])

  return (
    <div className="quota-bar">
      <QuotaChip
        icon={<HardDrive size={16} aria-hidden="true" />}
        label="Storage"
        value={b ? `${megabytes(b.storage_used_bytes)} of ${megabytes(b.storage_limit_bytes)} MB` : '—'}
        addLabel="Buy more storage"
        onAdd={() => setOpen('storage')}
      />
      <QuotaChip
        icon={<Monitor size={16} aria-hidden="true" />}
        label="Screens"
        value={b ? `${b.screens} of ${b.screen_cap}` : '—'}
        addLabel="Buy more screens"
        onAdd={() => setOpen('screens')}
      />
      {b && open === 'storage' && (
        <BuyStorage
          data={b}
          onClose={() => setOpen(undefined)}
          onBought={() => {
            setOpen(undefined)
            reload()
          }}
        />
      )}
      {b && open === 'screens' && (
        <BuyScreens
          onClose={() => setOpen(undefined)}
          onBought={() => {
            setOpen(undefined)
            reload()
          }}
        />
      )}
    </div>
  )
}

function QuotaChip({ icon, label, value, addLabel, onAdd }: { icon: ReactNode; label: string; value: string; addLabel: string; onAdd: () => void }) {
  return (
    <span className="quota-chip" title={`${label}: ${value}`}>
      {icon}
      <span className="quota-label">{label}</span>
      <span className="quota-chip-value">{value}</span>
      <button type="button" className="quota-add" aria-label={addLabel} title={addLabel} onClick={onAdd}>
        <Plus size={16} aria-hidden="true" />
      </button>
    </span>
  )
}

function BuyStorage({ data, onClose, onBought }: { data: QuotaBilling; onClose: () => void; onBought: () => void }) {
  const packs = data.storage_packs
  const [packID, setPackID] = useState(packs[0]?.id ?? 0)
  const [quantity, setQuantity] = useState(1)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const pack = packs.find((p) => p.id === packID) ?? packs[0]

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!pack) return
    setBusy(true)
    setError(undefined)
    try {
      await api('POST', '/admin/storage-quota/buy', { pack_id: pack.id, quantity })
      onBought()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog
      open
      size="sm"
      title="Buy more storage"
      description="Each pack adds storage for one month. The price is taken from your wallet and renews each month while the wallet has credit."
      onDismiss={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" form="buy-storage-form" className="btn-primary" disabled={busy || !pack}>
            Buy storage
          </button>
        </>
      }
    >
      <form id="buy-storage-form" onSubmit={onSubmit} noValidate>
        {!pack && <p className="muted">No storage packs are for sale yet. Ask your provider.</p>}
        {pack && (
          <>
            <Field label="Pack">
              <select className="ctl" value={pack.id} onChange={(e) => setPackID(Number(e.target.value))}>
                {packs.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.size_mb} MB, {money(p.price_per_month, 'IDR')} a month
                  </option>
                ))}
              </select>
            </Field>
            <Field label="How many packs">
              <select className="ctl" value={quantity} onChange={(e) => setQuantity(Number(e.target.value))}>
                {Array.from({ length: 20 }, (_, i) => i + 1).map((n) => (
                  <option key={n} value={n}>
                    {n}
                  </option>
                ))}
              </select>
            </Field>
            <p className="muted">
              {quantity * pack.size_mb} MB more for one month. {money(quantity * pack.price_per_month, 'IDR')} from your wallet. Balance now:{' '}
              {money(data.balance, 'IDR')}.
            </p>
          </>
        )}
        {error && <p className="error" role="alert">{error}</p>}
      </form>
    </Dialog>
  )
}

function BuyScreens({ onClose, onBought }: { onClose: () => void; onBought: () => void }) {
  const [slots, setSlots] = useState(1)
  const [months, setMonths] = useState(1)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(undefined)
    try {
      await api('POST', '/admin/screen-quota/buy', { slots, months })
      onBought()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog
      open
      size="sm"
      title="Buy more screens"
      description="Extra screens last one month. The price is taken from your wallet and renews each month while the wallet has credit."
      onDismiss={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" form="buy-screens-form" className="btn-primary" disabled={busy}>
            Buy screens
          </button>
        </>
      }
    >
      <form id="buy-screens-form" onSubmit={onSubmit} noValidate>
        <Field label="More screens">
          <select className="ctl" value={slots} onChange={(e) => setSlots(Number(e.target.value))}>
            {Array.from({ length: 20 }, (_, i) => i + 1).map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </Field>
        <Field label="For months">
          <select className="ctl" value={months} onChange={(e) => setMonths(Number(e.target.value))}>
            {Array.from({ length: 12 }, (_, i) => i + 1).map((m) => (
              <option key={m} value={m}>
                {m}
              </option>
            ))}
          </select>
        </Field>
        {error && <p className="error" role="alert">{error}</p>}
      </form>
    </Dialog>
  )
}
