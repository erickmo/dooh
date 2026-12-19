import { useState, type FormEvent } from 'react'
import Breadcrumbs from '../components/Breadcrumbs'
import { LoadMessage } from '../components/AsyncCard'
import { Card, Field, PageHeader } from '../components/ui'
import { api, errorText } from '../api'
import { useLoad } from '../data/useLoad'
import { dateTime, money } from '../format'

type Billing = {
  billed: boolean
  balance: number
  screens: number
  off: number
  price_per_month: number
  next_end: string | null
  screen_cap: number
  extra_screens: number
  extra_until: string | null
}

// Billing: your wallet, the screens you may have, and the months your screens are paid for.
// A screen shows only while its paid month lasts. Buying takes the cost from the wallet. Credit is added by the Promo Display team for now.
export default function BillingPage() {
  const billing = useLoad<Billing>('/admin/billing')
  const b = billing.data
  const [months, setMonths] = useState(1)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [bought, setBought] = useState<string>()
  const [slots, setSlots] = useState(1)
  const [screenMonths, setScreenMonths] = useState(1)
  const [screensBusy, setScreensBusy] = useState(false)
  const [screensError, setScreensError] = useState<string>()
  const [screensBought, setScreensBought] = useState<string>()

  async function buyScreens(e: FormEvent) {
    e.preventDefault()
    setScreensBusy(true)
    setScreensError(undefined)
    setScreensBought(undefined)
    try {
      await api('POST', '/admin/screen-quota/buy', { slots, months: screenMonths })
      setScreensBought(`Bought ${slots} more ${slots === 1 ? 'screen' : 'screens'} for ${screenMonths} ${screenMonths === 1 ? 'month' : 'months'}.`)
      billing.reload()
    } catch (err) {
      setScreensError(errorText(err))
    } finally {
      setScreensBusy(false)
    }
  }

  async function buy(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(undefined)
    setBought(undefined)
    try {
      await api('POST', '/admin/billing/buy', { months })
      setBought(`Bought ${months} ${months === 1 ? 'month' : 'months'} for all your screens.`)
      billing.reload()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <Breadcrumbs items={[{ label: 'Billing' }]} />
      <PageHeader title="Billing" subtitle="Your wallet, and the months your screens are paid for" />
      <div className="row">
        {!b && <LoadMessage state={billing} failText="Could not load your billing." />}
        {b && !b.billed && (
          <p className="muted">Billing is off for your account, so your screens stay on. Ask your provider if you have questions.</p>
        )}
        {b && (
          <Card title="Screens">
            <dl className="detail-grid">
              <dt>Screens you can have</dt>
              <dd>{b.screen_cap}</dd>
              <dt>Extra screens bought</dt>
              <dd>
                {b.extra_screens}
                {b.extra_until ? ` until ${dateTime(b.extra_until)}` : ''}
              </dd>
            </dl>
            <form onSubmit={buyScreens} noValidate>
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
                <select className="ctl" value={screenMonths} onChange={(e) => setScreenMonths(Number(e.target.value))}>
                  {Array.from({ length: 12 }, (_, i) => i + 1).map((m) => (
                    <option key={m} value={m}>
                      {m}
                    </option>
                  ))}
                </select>
              </Field>
              <p className="muted">The price is taken from the wallet. It renews each month while the wallet has credit.</p>
              {screensError && <p className="error" role="alert">{screensError}</p>}
              {screensBought && <p role="status">{screensBought}</p>}
              <button type="submit" className="btn-primary" disabled={screensBusy}>
                Buy screens
              </button>
            </form>
          </Card>
        )}
        {b && b.billed && (
          <>
            <Card title="Wallet">
              <dl className="detail-grid">
                <dt>Balance</dt>
                <dd>{money(b.balance, 'IDR')}</dd>
                <dt>Price per screen a month</dt>
                <dd>{b.price_per_month ? money(b.price_per_month, 'IDR') : 'Not set yet'}</dd>
                <dt>Screens</dt>
                <dd>{b.screens}</dd>
                <dt>Screens with no paid month</dt>
                <dd>{b.off}</dd>
                <dt>Next paid month ends</dt>
                <dd>{dateTime(b.next_end)}</dd>
              </dl>
              <p className="muted">
                A screen turns off when its paid month ends. If the wallet has enough credit, the month renews by itself.
              </p>
            </Card>
            <Card title="Buy months">
              <form onSubmit={buy} noValidate>
                <Field label="Months">
                  <select className="ctl" value={months} onChange={(e) => setMonths(Number(e.target.value))}>
                    {Array.from({ length: 12 }, (_, i) => i + 1).map((m) => (
                      <option key={m} value={m}>
                        {m}
                      </option>
                    ))}
                  </select>
                </Field>
                <p>
                  Total for all {b.screens} {b.screens === 1 ? 'screen' : 'screens'}:{' '}
                  {b.price_per_month ? money(b.price_per_month * b.screens * months, 'IDR') : 'prices are not set yet'}
                </p>
                {error && <p className="error" role="alert">{error}</p>}
                {bought && <p role="status">{bought}</p>}
                <button type="submit" className="btn-primary" disabled={busy || b.screens === 0 || !b.price_per_month}>
                  Buy
                </button>
              </form>
            </Card>
          </>
        )}
      </div>
    </>
  )
}
