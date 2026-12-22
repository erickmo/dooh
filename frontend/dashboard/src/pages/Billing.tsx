import Breadcrumbs from '../components/Breadcrumbs'
import { useState, type FormEvent } from 'react'
import { api, errorText } from '../api'
import { LoadMessage } from '../components/LoadMessage'
import { Panel } from '../components/Panel'
import { announceBillingChanged, useBillingChanged } from '../data/billingChanged'
import { useLoad } from '../data/useLoad'
import { dateTime, money } from '../format'
import { Button, FormField, PageHeader, SelectInput } from '../kit'
import { t } from '../i18n'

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
  useBillingChanged(billing.reload)
  const b = billing.data
  const [months, setMonths] = useState(1)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [bought, setBought] = useState<string>()
  const [slots, setSlots] = useState(1)
  const [screensBusy, setScreensBusy] = useState(false)
  const [screensError, setScreensError] = useState<string>()
  const [screensBought, setScreensBought] = useState<string>()

  async function buyScreens(e: FormEvent) {
    e.preventDefault()
    setScreensBusy(true)
    setScreensError(undefined)
    setScreensBought(undefined)
    try {
      await api('POST', '/admin/screen-quota/buy', { slots })
      setScreensBought(slots === 1 ? t('Bought {n} more screen for one month.', { n: slots }) : t('Bought {n} more screens for one month.', { n: slots }))
      announceBillingChanged()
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
      setBought(months === 1 ? t('Bought {n} month for all your screens.', { n: months }) : t('Bought {n} months for all your screens.', { n: months }))
      announceBillingChanged()
    } catch (err) {
      setError(errorText(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="ui3-page">
      <Breadcrumbs items={[{ label: t('Billing') }]} />
      <PageHeader title={t('Billing')} subtitle={t('Your wallet, and the months your screens are paid for')} />
      {!b && (
        <Panel>
          <LoadMessage state={billing} failText={t('Could not load your billing.')} />
        </Panel>
      )}
      {b && !b.billed && <p className="ui3-muted">{t('Billing is off for your account, so your screens stay on. Ask your provider if you have questions.')}</p>}
      {b && (
        <div className="grid items-start gap-5 xl:grid-cols-2">
          <Panel title={t('Screens')}>
            <dl className="ui3-dl">
              <div>
                <dt>{t('Screens you can have')}</dt>
                <dd>{b.screen_cap}</dd>
              </div>
              <div>
                <dt>{t('Extra screens bought')}</dt>
                <dd>
                  {b.extra_screens}
                  {b.extra_until ? ` ${t('until {date}', { date: dateTime(b.extra_until) })}` : ''}
                </dd>
              </div>
            </dl>
            <form onSubmit={buyScreens} noValidate className="ui3-stack mt-5">
              <FormField id="more-screens" label={t('More screens')}>
                <SelectInput id="more-screens" value={slots} onChange={(e) => setSlots(Number(e.target.value))}>
                  {Array.from({ length: 20 }, (_, i) => i + 1).map((n) => (
                    <option key={n} value={n}>
                      {n}
                    </option>
                  ))}
                </SelectInput>
              </FormField>
              <p className="ui3-muted">{t('The price is taken from the wallet. It renews each month while the wallet has credit.')}</p>
              {screensError && <div className="ui3-error-box" role="alert">{screensError}</div>}
              {screensBought && <p role="status">{screensBought}</p>}
              <div>
                <Button type="submit" busy={screensBusy}>
                  {t('Buy screens')}
                </Button>
              </div>
            </form>
          </Panel>
          {b.billed && (
            <>
              <Panel title={t('Wallet')}>
                <dl className="ui3-dl">
                  <div>
                    <dt>{t('Balance')}</dt>
                    <dd>{money(b.balance, 'IDR')}</dd>
                  </div>
                  <div>
                    <dt>{t('Price per screen a month')}</dt>
                    <dd>{b.price_per_month ? money(b.price_per_month, 'IDR') : t('Not set yet')}</dd>
                  </div>
                  <div>
                    <dt>{t('Screens')}</dt>
                    <dd>{b.screens}</dd>
                  </div>
                  <div>
                    <dt>{t('Screens with no paid month')}</dt>
                    <dd>{b.off}</dd>
                  </div>
                  <div>
                    <dt>{t('Next paid month ends')}</dt>
                    <dd>{dateTime(b.next_end)}</dd>
                  </div>
                </dl>
                <p className="ui3-muted mt-4">{t('A screen turns off when its paid month ends. If the wallet has enough credit, the month renews by itself.')}</p>
              </Panel>
              <Panel title={t('Buy months')}>
                <form onSubmit={buy} noValidate className="ui3-stack">
                  <FormField id="billing-months" label={t('Months')}>
                    <SelectInput id="billing-months" value={months} onChange={(e) => setMonths(Number(e.target.value))}>
                      {Array.from({ length: 12 }, (_, i) => i + 1).map((m) => (
                        <option key={m} value={m}>
                          {m}
                        </option>
                      ))}
                    </SelectInput>
                  </FormField>
                  <p>
                    {b.screens === 1 ? t('Total for all {n} screen:', { n: b.screens }) : t('Total for all {n} screens:', { n: b.screens })}{' '}
                    {b.price_per_month ? money(b.price_per_month * b.screens * months, 'IDR') : t('prices are not set yet')}
                  </p>
                  {error && <div className="ui3-error-box" role="alert">{error}</div>}
                  {bought && <p role="status">{bought}</p>}
                  <div>
                    <Button type="submit" busy={busy} disabled={b.screens === 0 || !b.price_per_month}>
                      {t('Buy')}
                    </Button>
                  </div>
                </form>
              </Panel>
            </>
          )}
        </div>
      )}
    </div>
  )
}
