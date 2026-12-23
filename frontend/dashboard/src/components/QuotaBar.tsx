import { useEffect, useRef, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { useLocation } from 'react-router'
import { HardDrive, Monitor, Plus } from 'lucide-react'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { announceBillingChanged, useBillingChanged } from '../data/billingChanged'
import { useDialogUrl } from '../data/dialogUrl'
import { money } from '../format'
import { Button, Dialog, FormField, SelectInput } from '../kit'
import { t } from '../i18n'

// What the top bar needs from GET /admin/billing.
type QuotaBilling = {
  balance: number
  screens: number
  storage_used_bytes: number
  storage_limit_bytes: number
  storage_packs: StoragePack[]
}

type StoragePack = { id: number; size_mb: number; price_per_month: number }

// What the buy dialog sends: one storage pack with how many. Zero means none.
type Choice = { pack_id: number; pack_qty: number }

// The price of a purchase at today's prices, in rupiah. Worked out by the server.
type Quote = { storage_cost: number; total: number }

// An online order, as the server reports it. qr_image is set only while it waits for payment.
type Order = {
  id: number
  order_id: string
  status: 'pending' | 'paid' | 'done' | 'failed'
  amount: number
  pack_qty: number
  qr_image: string
  note: string
}

const MB = 1024 * 1024

// Bytes as MB with at most two decimals: 0.42, 1, 10.5.
function megabytes(bytes: number): string {
  return (bytes / MB).toFixed(2).replace(/\.?0+$/, '')
}

// QuotaBar: storage and screens in the top bar. The + next to storage opens the storage purchase dialog.
// The dialog has its own address (?dialog=buy-storage), so browser Back closes it.
// The purchase dialog is drawn on the page body (a portal), not inside the top bar. The bar's background filter would hold its overlay to the bar.
// The numbers reload when the page changes.
export default function QuotaBar() {
  const billing = useLoad<QuotaBilling>('/admin/billing')
  const { reload } = billing
  useBillingChanged(reload)
  const { pathname } = useLocation()
  const seen = useRef(pathname)
  const { dialog, open: openDialog, close } = useDialogUrl()
  const buying = dialog === 'buy-storage'
  const b = billing.data

  useEffect(() => {
    if (seen.current === pathname) return
    seen.current = pathname
    reload()
  }, [pathname, reload])

  return (
    <div className="flex flex-nowrap items-center gap-2">
      <QuotaChip
        icon={<HardDrive size={16} aria-hidden="true" />}
        label={t('Storage')}
        value={b ? t('{used} of {limit} MB', { used: megabytes(b.storage_used_bytes), limit: megabytes(b.storage_limit_bytes) }) : '—'}
        addLabel={t('Buy more storage')}
        onAdd={() => openDialog('buy-storage')}
      />
      <QuotaChip icon={<Monitor size={16} aria-hidden="true" />} label={t('Screens')} value={b ? String(b.screens) : '—'} />
      {b &&
        buying &&
        createPortal(
          <BuyDialog
            packs={b.storage_packs}
            onClose={close}
            onDone={() => {
              close()
              announceBillingChanged()
            }}
          />,
          document.body,
        )}
    </div>
  )
}

function QuotaChip({ icon, label, value, addLabel, onAdd }: { icon: ReactNode; label: string; value: string; addLabel?: string; onAdd?: () => void }) {
  return (
    <span className="ui3-chip cursor-default gap-2 pr-1" title={`${label}: ${value}`}>
      {icon}
      {/* The label is hidden under 1280px to keep the top bar on one line. The title tooltip still gives it. */}
      <span className="hidden text-muted xl:inline">{label}</span>
      <span className="font-semibold whitespace-nowrap text-ink">{value}</span>
      {onAdd && (
        <button type="button" className="ml-1 grid size-5 place-items-center rounded-full bg-brand text-white hover:opacity-90" aria-label={addLabel} title={addLabel} onClick={onAdd}>
          <Plus size={12} aria-hidden="true" />
        </button>
      )}
    </span>
  )
}

// One storage pack purchase. The price is worked out by the server. Then a QR code is shown, and the
// pack is bought when the payment comes through. Storage packs last one month, so there is no months choice.
function BuyDialog({ packs, onClose, onDone }: { packs: StoragePack[]; onClose: () => void; onDone: () => void }) {
  const [packID, setPackID] = useState(packs[0]?.id ?? 0)
  const [packQty, setPackQty] = useState(1)
  const [priced, setPriced] = useState<{ key: string; quote?: Quote; error?: string }>()
  const [order, setOrder] = useState<Order>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  const pack = packs.find((p) => p.id === packID) ?? packs[0]
  const choice: Choice = { pack_id: pack?.id ?? 0, pack_qty: pack ? packQty : 0 }
  const canBuy = choice.pack_qty > 0
  const key = JSON.stringify(choice)
  const shown = priced?.key === key ? priced : undefined

  // The price is asked again whenever the choice changes. An answer for an old choice is ignored.
  useEffect(() => {
    if (!canBuy || order) return
    const body = JSON.parse(key) as Choice
    let current = true
    const timer = window.setTimeout(() => {
      api<Quote>('POST', '/admin/payments/quote', body)
        .then((quote) => {
          if (current) setPriced({ key, quote })
        })
        .catch((e: unknown) => {
          if (current) setPriced({ key, error: errorText(e) })
        })
    }, 250)
    return () => {
      current = false
      window.clearTimeout(timer)
    }
  }, [key, canBuy, order])

  // While the QR code waits for payment, ask the server every few seconds.
  const orderID = order?.id
  const orderStatus = order?.status
  useEffect(() => {
    if (!orderID || orderStatus !== 'pending') return
    let current = true
    const timer = window.setInterval(() => {
      api<Order>('GET', `/admin/payments/${orderID}`)
        .then((o) => {
          if (current) setOrder(o)
        })
        .catch(() => {
          // try again on the next tick
        })
    }, 4000)
    return () => {
      current = false
      window.clearInterval(timer)
    }
  }, [orderID, orderStatus])

  // Once the payment is in, the wallet has changed: the top bar and the Billing page reload.
  useEffect(() => {
    if (orderStatus === 'paid' || orderStatus === 'done') announceBillingChanged()
  }, [orderStatus])

  async function pay() {
    setBusy(true)
    setError(undefined)
    try {
      setOrder(await api<Order>('POST', '/admin/payments', choice))
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  const count20 = Array.from({ length: 20 }, (_, i) => i + 1)

  if (order) {
    return (
      <Dialog
        key="order"
        open
        title={order.status === 'done' || order.status === 'paid' ? t('Payment received') : t('Pay with QR code')}
        onClose={onClose}
        footer={
          order.status === 'pending' ? (
            <Button variant="secondary" onClick={onClose}>
              {t('Close')}
            </Button>
          ) : order.status === 'failed' ? (
            <>
              <Button variant="secondary" onClick={onClose}>
                {t('Close')}
              </Button>
              <Button onClick={() => setOrder(undefined)}>{t('Start again')}</Button>
            </>
          ) : (
            <Button onClick={onDone}>{t('Done')}</Button>
          )
        }
      >
        <div className="grid justify-items-center gap-3 text-center">
          {order.status === 'pending' && (
            <>
              <img src={order.qr_image} alt={t('QR code to pay')} width={240} height={240} />
              <p>
                <strong>{money(order.amount, 'IDR')}</strong>
              </p>
              <p className="ui3-muted text-xs">{t('Scan this code with any app that supports QRIS. The storage is added when the payment comes through.')}</p>
              <p role="status" className="ui3-muted text-xs">
                {t('Waiting for payment…')}
              </p>
            </>
          )}
          {order.status === 'done' && (
            <p role="status" className="text-emerald-700">
              {t('Paid. Your storage is updated.')}
            </p>
          )}
          {order.status === 'paid' && (
            <p role="status">
              {t('Paid. {note}', { note: order.note })}
            </p>
          )}
          {order.status === 'failed' && (
            <p className="ui3-error-box" role="alert">
              {t('The payment did not go through. The code may have run out or been cancelled.')}
            </p>
          )}
        </div>
      </Dialog>
    )
  }

  return (
    <Dialog
      key="choose"
      open
      title={t('Buy more storage')}
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button disabled={busy || !canBuy || !shown?.quote} onClick={pay}>
            {t('Pay with QR code')}
          </Button>
        </>
      }
    >
      <p className="ui3-muted mb-4">{t('Pick a pack and how many. Then pay with a QR code.')}</p>
      <div className="grid gap-3">
        {pack ? (
          <>
            <FormField id="qb-pack" label={t('Pack')}>
              <SelectInput id="qb-pack" value={pack.id} onChange={(e) => setPackID(Number(e.target.value))}>
                {packs.map((p) => (
                  <option key={p.id} value={p.id}>
                    {t('{size} MB, {price} a month', { size: p.size_mb, price: money(p.price_per_month, 'IDR') })}
                  </option>
                ))}
              </SelectInput>
            </FormField>
            <FormField id="qb-packs" label={t('How many packs')}>
              <SelectInput id="qb-packs" value={packQty} onChange={(e) => setPackQty(Number(e.target.value))}>
                {count20.map((n) => (
                  <option key={n} value={n}>
                    {n}
                  </option>
                ))}
              </SelectInput>
            </FormField>
          </>
        ) : (
          <p className="ui3-muted">{t('No storage packs are for sale yet. Ask your provider.')}</p>
        )}
      </div>
      <div className="mt-5 flex items-center justify-between gap-3 border-t border-line pt-4 text-sm" aria-live="polite">
        {!canBuy ? (
          <span className="ui3-muted">{t('Pick a storage pack.')}</span>
        ) : shown?.error ? (
          <span className="text-red-600">{shown.error}</span>
        ) : shown?.quote ? (
          <strong className="text-ink">{money(shown.quote.total, 'IDR')}</strong>
        ) : (
          <span className="ui3-muted">{t('Working out the price…')}</span>
        )}
      </div>
      {error && (
        <p className="ui3-error-box mt-3" role="alert">
          {error}
        </p>
      )}
    </Dialog>
  )
}
