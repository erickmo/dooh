import Breadcrumbs from '../components/Breadcrumbs'
import { useState, type FormEvent } from 'react'
import { api, errorText } from '../api'
import { getRole } from '../auth'
import { LoadMessage } from '../components/LoadMessage'
import { Panel } from '../components/Panel'
import { announceBillingChanged, useBillingChanged } from '../data/billingChanged'
import { useDialogUrl } from '../data/dialogUrl'
import { useLoad } from '../data/useLoad'
import { dateTime, money } from '../format'
import { Button, FormField, PageHeader, SelectInput, DetailList } from '../kit'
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
  online_payment: boolean
}

// Billing: your wallet, which of your screens are free, and the months your paid screens are paid for.
// Your oldest screens are free. A paid screen shows only while its paid month lasts. A month is paid by QR code, or from the wallet.
export default function BillingPage() {
  const billing = useLoad<Billing>('/admin/billing')
  useBillingChanged(billing.reload)
  const b = billing.data
  const { open } = useDialogUrl() // ?dialog=buy-screens is drawn by the top bar (QuotaBar)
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
            <DetailList
              items={[
                { label: t('Screens you have'), value: b.screens },
                { label: t('Free screens, no charge'), value: b.free_screens },
                { label: t('Screens paid monthly'), value: b.billable_screens },
              ]}
            />
            <p className="ui3-muted mt-4">{t('Your oldest screens are free. Other screens need a paid month.')}</p>
          </Panel>
          {b.billed && (
            <>
              <Panel title={t('Wallet')}>
                <DetailList
                  items={[
                    { label: t('Balance'), value: money(b.balance, 'IDR') },
                    { label: t('Price per screen a month'), value: b.price_per_month ? money(b.price_per_month, 'IDR') : t('Not set yet') },
                    { label: t('Screens'), value: b.screens },
                    { label: t('Screens with no paid month'), value: b.off },
                    { label: t('Next paid month ends'), value: dateTime(b.next_end) },
                  ]}
                />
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
                  <div className="flex flex-wrap gap-2">
                    {b.online_payment && getRole() === 'owner' && (
                      <Button disabled={b.billable_screens === 0 || !b.price_per_month} onClick={() => open('buy-screens')}>
                        {t('Pay with QR code')}
                      </Button>
                    )}
                    <Button type="submit" variant={b.online_payment ? 'secondary' : 'primary'} busy={busy} disabled={b.billable_screens === 0 || !b.price_per_month}>
                      {t('Pay from wallet')}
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
