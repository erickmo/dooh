import { useEffect, useState, type ReactNode } from 'react'
import { ArrowRight, HardDrive, Monitor } from 'lucide-react'
import { api, errorText } from '../api'
import { announceBillingChanged } from '../data/billingChanged'
import { priceFor, rangeOf, type PriceTier } from '../data/prices'
import { megabytes, money } from '../format'
import { Button, DetailList, Dialog, FormField, NumberInput, SelectInput } from '../kit'
import { t } from '../i18n'
import '../styles/quota.css'

type StoragePack = { id: number; size_mb: number; price_per_month: number }

// What the dialog needs from GET /admin/billing.
export type BuyBilling = {
  billed: boolean // when billing is off there is no screen quota to buy
  storage_packs: StoragePack[]
  price_tiers: PriceTier[]
  screens: number // screens made, and places bought and not used yet
  unused: number
  default_free_screens: number
  client_free_screens: number
  storage_used_bytes: number
  storage_limit_bytes: number
  billable_screens: number
  off: number // paid screens that are off now; a purchase of months is for these first
  balance: number
  online_payment: boolean // the provider has set up online payment
}

// The screen quota: every screen that has a place, or the free number when fewer are in use.
export const screenTotal = (b: BuyBilling) => Math.max(b.screens, b.default_free_screens + b.client_free_screens)

// What the buy dialog sends: one storage pack with how many, or months for the paid screens, or new places in the screen quota for
// one month (alone or with storage), or an amount for the wallet. Zero means none.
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
  quota: {
    title: t('Buy more quota'),
    intro: t('Pick screens, storage, or both, and pay once. You can use them right after the payment.'),
    pending: t('Scan this code with any app that supports QRIS. The quota is added when the payment comes through.'),
    done: t('Paid. Your quota is updated.'),
    nothing: t('Pick screens or storage.'),
  },
  screens: {
    title: t('Pay for screens'),
    intro: t('Pay the first month for the screens that are off. They turn on right after the payment.'),
    pending: t('Scan this code with any app that supports QRIS. Your screens turn on when the payment comes through.'),
    done: t('Paid. Your screens are on.'),
    nothing: t('All your screens are on, so there is nothing to pay.'),
  },
}

// The amounts offered for a top-up, in rupiah, and the smallest and largest the server takes.
const AMOUNTS = [50000, 100000, 200000, 500000]
const MIN_TOP_UP = 10000
const MAX_TOP_UP = 10000000

// One purchase: screen quota and storage packs together, one month for the screens that are off, or money for the wallet. `start` says what
// the quota form begins with. The price is worked out by the server. Then a QR code is shown, and the purchase is made when the payment comes through.
export function BuyDialog({ kind, start, billing, onClose, onDone }: { kind: keyof typeof KINDS; start?: 'screens' | 'storage'; billing: BuyBilling; onClose: () => void; onDone: () => void }) {
  const words = KINDS[kind]
  const packs = billing.storage_packs
  const [screensText, setScreensText] = useState(start === 'screens' && billing.billed ? '1' : '')
  const screens = Math.max(0, Math.floor(Number(screensText) || 0))
  const [packID, setPackID] = useState(start === 'storage' ? (packs[0]?.id ?? 0) : 0) // 0: no storage
  const [amount, setAmount] = useState('100000')
  const [priced, setPriced] = useState<{ key: string; quote?: Quote; error?: string }>()
  const [order, setOrder] = useState<Order>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  const pack = packs.find((p) => p.id === packID)
  const choice: Choice =
    kind === 'topup'
      ? { pack_id: 0, pack_qty: 0, months: 0, screens: 0, top_up: Number(amount) || 0 }
      : kind === 'quota'
        ? { pack_id: pack?.id ?? 0, pack_qty: pack ? 1 : 0, months: 0, screens, top_up: 0 }
        : { pack_id: 0, pack_qty: 0, months: billing.off > 0 ? 1 : 0, screens: 0, top_up: 0 }
  // as the server does it: screens that are off are paid first, and only the rest are new places
  const newPlaces = Math.max(0, screens - billing.off)
  const paidAfter = billing.billable_screens + newPlaces
  const tierPrice = priceFor(billing.price_tiers, paidAfter)
  const canBuy = choice.pack_qty > 0 || choice.months > 0 || choice.screens > 0 || (choice.top_up >= MIN_TOP_UP && choice.top_up <= MAX_TOP_UP)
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

  // from the money already in the wallet: no QR code, done at once
  async function payFromWallet() {
    setBusy(true)
    setError(undefined)
    try {
      await api('POST', '/admin/billing/buy', choice)
      setOrder({ id: 0, order_id: '', status: 'done', amount: 0, pack_qty: 0, months: choice.months, test: false, qr_image: '', note: '' })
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
      wide={kind === 'quota'}
      onClose={onClose}
      footer={
        <>
          <Button data-cancel variant="secondary" onClick={onClose}>
            {t('Cancel')}
          </Button>
          {kind !== 'topup' && shown?.quote && billing.balance >= shown.quote.total && (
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
            {billing.billed && (
              <QuotaPart
                icon={<Monitor size={16} aria-hidden="true" />}
                title={t('Screens')}
                now={t('{n} screens', { n: screenTotal(billing) })}
                nowHint={t('{used} in use, {free} free of charge', { used: billing.screens - billing.unused, free: billing.default_free_screens + billing.client_free_screens })}
                after={t('{n} screens', { n: screenTotal(billing) + newPlaces })}
                changed={newPlaces > 0}
                add={
                  <FormField id="qb-screens" label={t('Add')}>
                    <NumberInput id="qb-screens" min={0} placeholder="0" value={screensText} onChange={setScreensText} />
                  </FormField>
                }
              >
                {billing.price_tiers.length > 0 && (
                  <div className="qta-prices">
                    <span>{t('Price per screen a month')}</span>
                    <ul>
                      {billing.price_tiers.map((p, i) => (
                        <li key={p.from_screens} className={paidAfter > 0 && p.price_per_month === tierPrice ? 'is-now' : undefined} aria-current={paidAfter > 0 && p.price_per_month === tierPrice ? 'true' : undefined}>
                          {t('{range} paid screens', { range: rangeOf(billing.price_tiers, i) })} <strong>{money(p.price_per_month, 'IDR')}</strong>
                        </li>
                      ))}
                    </ul>
                  </div>
                )}
                {billing.off > 0 && screens > 0 && <p className="ui3-muted text-xs">{t('{n} of your screens are not paid and are off. This purchase turns those on first; the rest is new quota.', { n: billing.off })}</p>}
              </QuotaPart>
            )}
            <QuotaPart
              icon={<HardDrive size={16} aria-hidden="true" />}
              title={t('Storage')}
              now={`${megabytes(billing.storage_limit_bytes)} MB`}
              nowHint={t('{used} MB in use', { used: megabytes(billing.storage_used_bytes) })}
              after={`${megabytes(billing.storage_limit_bytes + (pack?.size_mb ?? 0) * 1024 * 1024)} MB`}
              changed={!!pack}
              add={
                packs.length > 0 ? (
                  <FormField id="qb-pack" label={t('Add')}>
                    <SelectInput id="qb-pack" value={packID} onChange={(e) => setPackID(Number(e.target.value))}>
                      <option value={0}>{t('None')}</option>
                      {packs.map((p) => (
                        <option key={p.id} value={p.id}>
                          {t('{size} MB, {price} a month', { size: p.size_mb, price: money(p.price_per_month, 'IDR') })}
                        </option>
                      ))}
                    </SelectInput>
                  </FormField>
                ) : (
                  <p className="ui3-muted text-xs">{t('No storage packs are for sale yet. Ask your provider.')}</p>
                )
              }
            />
            <p className="ui3-muted text-xs">{t('You pay the first month now. After that the wallet pays every month by itself, also for quota you do not use. Keep enough in your wallet.')}</p>
          </>
        ) : billing.off > 0 ? (
          <p>
            {t('{n} screens to pay for.', { n: billing.off })}{' '}
            <span className="ui3-muted">{t('After this month the wallet pays every month by itself. Keep enough in your wallet.')}</span>
          </p>
        ) : null}
      </div>
      <div className="mt-5 flex items-center justify-between gap-3 border-t border-line pt-4 text-sm" aria-live="polite">
        {!canBuy ? (
          <span className="ui3-muted">{words.nothing}</span>
        ) : shown?.error ? (
          <span className="text-red-600">{shown.error}</span>
        ) : shown?.quote ? (
          kind === 'quota' ? (
            <DetailList
              look="rows"
              className="w-full"
              items={[
                screens > 0 && { label: t('{n} screens × {price}', { n: screens, price: money(shown.quote.screens_cost / screens, 'IDR') }), value: money(shown.quote.screens_cost, 'IDR') },
                pack && { label: t('Storage {size} MB', { size: pack.size_mb }), value: money(shown.quote.storage_cost, 'IDR') },
                { label: t('To pay now, for the first month'), value: money(shown.quote.total, 'IDR'), strong: true },
                billing.billed && { label: t('Wallet balance'), value: money(billing.balance, 'IDR') },
              ]}
            />
          ) : (
            <strong className="whitespace-nowrap text-ink">{money(shown.quote.total, 'IDR')}</strong>
          )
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

// One line of the quota form: what the client has now, what it adds, and what it has after the purchase, side by side.
function QuotaPart({ icon, title, now, nowHint, add, after, changed, children }: { icon: ReactNode; title: string; now: string; nowHint: string; add: ReactNode; after: string; changed: boolean; children?: ReactNode }) {
  return (
    <section className="qta" aria-label={title}>
      <h3>
        {icon} {title}
      </h3>
      <div className="qta-row">
        <div className="qta-box">
          <span>{t('You have now')}</span>
          <strong>{now}</strong>
          <small>{nowHint}</small>
        </div>
        <div className="qta-add">{add}</div>
        <ArrowRight className="qta-arrow" size={18} aria-hidden="true" />
        <div className={`qta-box${changed ? ' is-new' : ''}`} aria-live="polite">
          <span>{t('After buying')}</span>
          <strong>{after}</strong>
        </div>
      </div>
      {children}
    </section>
  )
}
