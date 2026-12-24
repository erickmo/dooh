import { useEffect, useState } from 'react'
import { api, errorText } from '../api'
import { announceBillingChanged } from '../data/billingChanged'
import { money } from '../format'
import { Button, Dialog, FormField, NumberInput, SelectInput } from '../kit'
import { t } from '../i18n'

type StoragePack = { id: number; size_mb: number; price_per_month: number }

// What the dialog needs from GET /admin/billing.
export type BuyBilling = {
  storage_packs: StoragePack[]
  billable_screens: number
  off: number // paid screens that are off now; a purchase of months is for these first
  balance: number
  online_payment: boolean // the provider has set up online payment
}

// What the buy dialog sends: one storage pack with how many, or months for the paid screens, or new places in the screen quota with
// months, or an amount for the wallet. Zero means none.
type Choice = { pack_id: number; pack_qty: number; months: number; screens: number; top_up: number }

// The price of a purchase at today's prices, in rupiah. Worked out by the server.
type Quote = { storage_cost: number; screens: number; screens_cost: number; total: number }

// An online order, as the server reports it. qr_image is set only while it waits for payment.
type Order = {
  id: number
  order_id: string
  status: 'pending' | 'paid' | 'done' | 'failed' | 'review' // review: paid, but not the right amount
  amount: number
  pack_qty: number
  months: number
  test: boolean // opened on the payment company's test site: no real money
  qr_image: string
  note: string
}

// The words for each kind of purchase. The steps are the same: choose, see the price, pay by QR code.
const KINDS = {
  topup: {
    title: t('Top up your wallet'),
    intro: t('Pick an amount. Then pay with a QR code. The wallet pays your screens and storage every month by itself.'),
    pending: t('Scan this code with any app that supports QRIS. The amount is added to your wallet when the payment comes through.'),
    done: t('Paid. The amount is in your wallet.'),
    nothing: t('Pick an amount from Rp 10.000 to Rp 10.000.000.'),
  },
  storage: {
    title: t('Buy more storage'),
    intro: t('Pick a pack and how many. Then pay with a QR code.'),
    pending: t('Scan this code with any app that supports QRIS. The storage is added when the payment comes through.'),
    done: t('Paid. Your storage is updated.'),
    nothing: t('Pick a storage pack.'),
  },
  quota: {
    title: t('Buy screen quota'),
    intro: t('Pick how many screens and how many months. After the payment you can add the screens, and they are on right away.'),
    pending: t('Scan this code with any app that supports QRIS. The quota is added when the payment comes through.'),
    done: t('Paid. Your screen quota is updated.'),
    nothing: t('Pick how many screens.'),
  },
  screens: {
    title: t('Pay for screens'),
    intro: t('Pick how many months. Then pay with a QR code.'),
    pending: t('Scan this code with any app that supports QRIS. Your screens turn on when the payment comes through.'),
    done: t('Paid. Your screens are on.'),
    nothing: t('All your screens are free, so there is nothing to buy.'),
  },
}

// The amounts offered for a top-up, in rupiah, and the smallest and largest the server takes.
const AMOUNTS = [50000, 100000, 200000, 500000]
const MIN_TOP_UP = 10000
const MAX_TOP_UP = 10000000

// One purchase: storage packs for this month, places in the screen quota, months for the screens above the free ones, or money for the wallet. The price is worked
// out by the server. Then a QR code is shown, and the purchase is made when the payment comes through.
export function BuyDialog({ kind, billing, onClose, onDone }: { kind: keyof typeof KINDS; billing: BuyBilling; onClose: () => void; onDone: () => void }) {
  const words = KINDS[kind]
  const packs = billing.storage_packs
  const [months, setMonths] = useState(1)
  const [screens, setScreens] = useState(1)
  const [packID, setPackID] = useState(packs[0]?.id ?? 0)
  const [packQty, setPackQty] = useState(1)
  const [amount, setAmount] = useState('100000')
  const [priced, setPriced] = useState<{ key: string; quote?: Quote; error?: string }>()
  const [order, setOrder] = useState<Order>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  const pack = packs.find((p) => p.id === packID) ?? packs[0]
  const choice: Choice =
    kind === 'storage'
      ? { pack_id: pack?.id ?? 0, pack_qty: pack ? packQty : 0, months: 0, screens: 0, top_up: 0 }
      : kind === 'topup'
        ? { pack_id: 0, pack_qty: 0, months: 0, screens: 0, top_up: Number(amount) || 0 }
        : kind === 'quota'
          ? { pack_id: 0, pack_qty: 0, months, screens, top_up: 0 }
          : { pack_id: 0, pack_qty: 0, months: billing.billable_screens > 0 ? months : 0, screens: 0, top_up: 0 }
  const canBuy = choice.pack_qty > 0 || choice.months > 0 || (choice.top_up >= MIN_TOP_UP && choice.top_up <= MAX_TOP_UP)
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

  // months or quota from the money already in the wallet: no QR code, done at once
  async function payFromWallet() {
    setBusy(true)
    setError(undefined)
    try {
      await api('POST', '/admin/billing/buy', { months, screens: choice.screens })
      setOrder({ id: 0, order_id: '', status: 'done', amount: 0, pack_qty: 0, months, test: false, qr_image: '', note: '' })
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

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

  const upTo = (n: number) =>
    Array.from({ length: n }, (_, i) => (
      <option key={i} value={i + 1}>
        {i + 1}
      </option>
    ))

  if (order) {
    return (
      <Dialog
        key="order"
        open
        title={order.status === 'done' || order.status === 'paid' ? t('Payment received') : order.status === 'review' ? t('Payment needs a check') : t('Pay with QR code')}
        onClose={onClose}
        footer={
          order.status === 'pending' || order.status === 'review' ? (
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
              <p className="ui3-muted text-xs">{words.pending}</p>
              {order.test && <p className="text-xs text-amber-700">{t('This is a test payment. No real money is taken.')}</p>}
              <p role="status" className="ui3-muted text-xs">
                {t('Waiting for payment…')}
              </p>
            </>
          )}
          {order.status === 'done' && (
            <p role="status" className="text-emerald-700">
              {words.done}
            </p>
          )}
          {order.status === 'paid' && (
            <p role="status">
              {t('Paid. {note}', { note: order.note })}
            </p>
          )}
          {order.status === 'review' && (
            <p className="ui3-error-box" role="alert">
              {t('We got your payment, but the amount does not match the order. Do not pay again. Ask your provider to check it, and give this order number: {order}.', { order: order.order_id })}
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
      title={words.title}
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          {(kind === 'screens' || kind === 'quota') && shown?.quote && billing.balance >= shown.quote.total && (
            <Button variant={billing.online_payment ? 'secondary' : 'primary'} disabled={busy} onClick={payFromWallet}>
              {t('Pay from wallet')}
            </Button>
          )}
          <Button disabled={busy || !canBuy || !shown?.quote || !billing.online_payment} onClick={pay}>
            {t('Pay with QR code')}
          </Button>
        </>
      }
    >
      <p className="ui3-muted mb-4">{words.intro}</p>
      <div className="grid gap-3">
        {kind === 'topup' ? (
          <>
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-4" role="group" aria-label={t('Amount')}>
              {AMOUNTS.map((n) => (
                <Button key={n} variant={amount === String(n) ? 'primary' : 'secondary'} aria-pressed={amount === String(n)} onClick={() => setAmount(String(n))}>
                  {money(n, 'IDR')}
                </Button>
              ))}
            </div>
            <FormField id="qb-amount" label={t('Or another amount (Rp)')} help={t('From Rp 10.000 to Rp 10.000.000.')}>
              <NumberInput id="qb-amount" stepper={false} value={amount} onChange={setAmount} />
            </FormField>
          </>
        ) : kind === 'quota' ? (
          <>
            <div className="grid grid-cols-2 gap-3">
              <FormField id="qb-screens" label={t('How many screens')}>
                <SelectInput id="qb-screens" value={screens} onChange={(e) => setScreens(Number(e.target.value))}>
                  {upTo(20)}
                </SelectInput>
              </FormField>
              <FormField id="qb-quota-months" label={t('Months')}>
                <SelectInput id="qb-quota-months" value={months} onChange={(e) => setMonths(Number(e.target.value))}>
                  {upTo(12)}
                </SelectInput>
              </FormField>
            </div>
            {billing.off > 0 && <p className="ui3-muted text-xs">{t('{n} of your screens are not paid and are off. This purchase turns those on first; the rest is new quota.', { n: billing.off })}</p>}
            <p className="ui3-muted text-xs">{t('When these months end, the wallet pays the next month by itself, also for quota you do not use.')}</p>
          </>
        ) : kind === 'screens' ? (
          billing.billable_screens > 0 && (
            <FormField id="qb-months" label={t('Months')} help={
                billing.off > 0
                  ? t('For {n} screens that are off now. They turn on right after the payment.', { n: billing.off })
                  : t('For {n} screens above your free ones. New months are added after the ones you already paid for.', { n: billing.billable_screens })
              }>
              <SelectInput id="qb-months" value={months} onChange={(e) => setMonths(Number(e.target.value))}>
                {upTo(12)}
              </SelectInput>
            </FormField>
          )
        ) : pack ? (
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
                {upTo(20)}
              </SelectInput>
            </FormField>
          </>
        ) : (
          <p className="ui3-muted">{t('No storage packs are for sale yet. Ask your provider.')}</p>
        )}
      </div>
      <div className="mt-5 flex items-center justify-between gap-3 border-t border-line pt-4 text-sm" aria-live="polite">
        {!canBuy ? (
          <span className="ui3-muted">{words.nothing}</span>
        ) : shown?.error ? (
          <span className="text-red-600">{shown.error}</span>
        ) : shown?.quote ? (
          <>
            <strong className="text-ink">{money(shown.quote.total, 'IDR')}</strong>
            {kind === 'quota' && <span className="ui3-muted">{t('{price} per screen a month', { price: money(shown.quote.total / screens / months, 'IDR') })}</span>}
          </>
        ) : (
          <span className="ui3-muted">{t('Working out the price…')}</span>
        )}
      </div>
      {!billing.online_payment && <p className="ui3-muted mt-3">{t('Online payment is not set up yet. Ask your provider.')}</p>}
      {error && (
        <p className="ui3-error-box mt-3" role="alert">
          {error}
        </p>
      )}
    </Dialog>
  )
}
