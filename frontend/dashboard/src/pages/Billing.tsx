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
  free_screens: number
  billable_screens: number
  off: number
  price_per_month: number
  next_end: string | null
}

// Billing: your wallet, which of your screens are free, and the months your paid screens are paid for.
// Your oldest screens are free. A paid screen shows only while its paid month lasts. Buying takes the cost from the wallet. Credit is added by the Promo Display team for now.
export default function BillingPage() {
  const billing = useLoad<Billing>('/admin/billing')
  useBillingChanged(billing.reload)
  const b = billing.data
  const [months, setMonths] = useState(1)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const [bought, setBought] = useState<string>()

  async function buy(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(undefined)
    setBought(undefined)
    try {
      await api('POST', '/admin/billing/buy', { months })
      setBought(months === 1 ? t('Bought {n} month for your paid screens.', { n: months }) : t('Bought {n} months for your paid screens.', { n: months }))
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
                <dt>{t('Screens you have')}</dt>
                <dd>{b.screens}</dd>
              </div>
              <div>
                <dt>{t('Free screens, no charge')}</dt>
                <dd>{b.free_screens}</dd>
              </div>
              <div>
                <dt>{t('Screens paid monthly')}</dt>
                <dd>{b.billable_screens}</dd>
              </div>
            </dl>
            <p className="ui3-muted mt-4">{t('Your oldest screens are free. Other screens need a paid month.')}</p>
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
                    {t('Total for {n} paid screens:', { n: b.billable_screens })}{' '}
                    {b.price_per_month ? money(b.price_per_month * b.billable_screens * months, 'IDR') : t('prices are not set yet')}
                  </p>
                  {b.billable_screens === 0 && <p className="ui3-muted">{t('All your screens are free, so there is nothing to buy.')}</p>}
                  {error && <div className="ui3-error-box" role="alert">{error}</div>}
                  {bought && <p role="status">{bought}</p>}
                  <div>
                    <Button type="submit" busy={busy} disabled={b.billable_screens === 0 || !b.price_per_month}>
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
