import { useState } from 'react'
import { Monitor, Plus, Wallet } from 'lucide-react'
import { getRole } from '../auth'
import { api, errorText } from '../api'
import Breadcrumbs from '../components/Breadcrumbs'
import ConfirmDialog from '../components/ConfirmDialog'
import { LoadMessage } from '../components/LoadMessage'
import { Panel } from '../components/Panel'
import { announceBillingChanged, useBillingChanged } from '../data/billingChanged'
import { useDialogUrl } from '../data/dialogUrl'
import { priceFor, type PriceTier } from '../data/prices'
import { useLoad } from '../data/useLoad'
import { dateTime, money } from '../format'
import { Button, DetailList, PageHeader } from '../kit'
import { t } from '../i18n'
import ScreenDialog from './ScreenDialog'
import '../styles/billing.css'

type Billing = {
  billed: boolean
  balance: number
  screens: number // with the unused places
  unused: number // places bought that no screen uses yet
  free_screens: number // free screens in use
  default_free_screens: number
  client_free_screens: number
  billable_screens: number
  off: number
  price_tiers: PriceTier[]
  next_end: string | null
  upcoming: { kind: 'screens' | 'storage'; amount: number; date: string }[]
  upcoming_total: number
  online_payment: boolean
}

const rp = (n: number) => money(n, 'IDR')

// Billing: how many screens you may use and what more of them cost, and the wallet that pays for them every month.
// The oldest screens are free. More places are bought first (screen quota) and used by the next screens. "Add a screen" without a
// free or bought place makes the screen and then opens the payment for it.
// The payment and top-up dialogs are drawn by the top bar (QuotaBar): ?dialog=buy-quota, buy-screens and top-up.
export default function BillingPage() {
  const billing = useLoad<Billing>('/admin/billing')
  useBillingChanged(billing.reload)
  const { dialog, open, close } = useDialogUrl()
  const b = billing.data
  const role = getRole()
  const owner = role === 'owner'

  return (
    <div className="ui3-page">
      <Breadcrumbs items={[{ label: t('Billing') }]} />
      <PageHeader title={t('Billing')} subtitle={t('Your screens, what they cost, and the wallet that pays for them')} />
      {!b && (
        <Panel>
          <LoadMessage state={billing} failText={t('Could not load your billing.')} />
        </Panel>
      )}
      {b && !b.billed && <p className="ui3-muted">{t('Billing is off for your account, so your screens stay on. Ask your provider if you have questions.')}</p>}
      {b && (
        <div className="grid items-start gap-5 xl:grid-cols-2">
          <ScreensCard b={b} canAdd={role !== 'viewer'} owner={owner} onAdd={() => open('new-screen')} onPay={() => open('buy-screens')} onQuota={() => open('buy-quota')} onDrop={() => open('drop-quota')} />
          {b.billed && <WalletCard b={b} owner={owner} onTopUp={() => open('top-up')} />}
        </div>
      )}
      {b && b.unused > 0 && dialog === 'drop-quota' && <DropQuota n={b.unused} onClose={close} />}
      {b && dialog === 'new-screen' && (
        <ScreenDialog
          onSaved={() => {
            announceBillingChanged()
            // above the free ones: pay for it right away
            if (owner && b.billed && b.unused === 0 && b.screens >= b.default_free_screens + b.client_free_screens) open('buy-screens')
            else close()
          }}
          onClose={close}
        />
      )}
    </div>
  )
}

// Gives up the places no screen uses, so the wallet stops paying for them.
function DropQuota({ n, onClose }: { n: number; onClose: () => void }) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  async function drop() {
    setBusy(true)
    setError(undefined)
    try {
      await api('DELETE', '/admin/billing/unused-screens')
      announceBillingChanged()
      onClose()
    } catch (err) {
      setError(errorText(err))
      setBusy(false)
    }
  }
  return (
    <ConfirmDialog
      open
      title={t('Remove unused quota?')}
      message={t('{n} unused places are removed now, and the wallet does not pay for them again. The rest of their paid month is not paid back.', { n })}
      confirmLabel={t('Remove')}
      danger
      busy={busy}
      error={error}
      onConfirm={drop}
      onCancel={onClose}
    />
  )
}

function ScreensCard({ b, canAdd, owner, onAdd, onPay, onQuota, onDrop }: { b: Billing; canAdd: boolean; owner: boolean; onAdd: () => void; onPay: () => void; onQuota: () => void; onDrop: () => void }) {
  const free = b.default_free_screens + b.client_free_screens
  const price = priceFor(b.price_tiers, b.billable_screens)
  return (
    <Panel title={t('Your screens')}>
      <div className="bill-tiles">
        <Tile label={t('Free')} value={t('{used} of {total}', { used: b.free_screens, total: free })} hint={b.free_screens < free ? t('{n} left to use', { n: free - b.free_screens }) : t('All in use')} />
        <Tile label={t('Paid monthly')} value={b.billable_screens - b.off} hint={t('On now')} />
        <Tile label={t('Not paid')} value={b.off} hint={b.off > 0 ? t('Off until you pay') : t('None')} alert={b.off > 0} />
      </div>

      {b.unused > 0 && (
        <p className="bill-note">
          {t('{n} places in your quota are not used yet. The next screens you add use them.', { n: b.unused })}{' '}
          {owner && (
            <button type="button" className="ui3-link" onClick={onDrop}>
              {t('Remove unused quota')}
            </button>
          )}
        </p>
      )}
      {b.billed && (
        <>
          <p className="bill-lead">
            {price
              ? t('Your first {n} screens are free. Every screen after that costs {price} a month.', { n: free, price: rp(price) })
              : t('Your first {n} screens are free. Prices for more screens are not set yet. Ask your provider.', { n: free })}
          </p>
          {b.price_tiers.length > 1 && (
            <table className="bill-prices">
              <thead>
                <tr>
                  <th>{t('Paid screens')}</th>
                  <th>{t('Price per screen a month')}</th>
                </tr>
              </thead>
              <tbody>
                {b.price_tiers.map((p, i) => {
                  const next = b.price_tiers[i + 1]
                  return (
                    <tr key={p.from_screens} className={b.billable_screens > 0 && p.price_per_month === price ? 'is-now' : undefined}>
                      <td>{!next ? t('{n} or more', { n: p.from_screens }) : next.from_screens - 1 === p.from_screens ? p.from_screens : `${p.from_screens}–${next.from_screens - 1}`}</td>
                      <td>{rp(p.price_per_month)}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          )}
          <ol className="bill-steps">
            <li>{t('Buy screen quota: pick how many screens.')}</li>
            <li>{t('Pay the first month with a QR code or from your wallet.')}</li>
            <li>{t('Add your screens. They are on right away. After that the wallet pays them every month.')}</li>
          </ol>
        </>
      )}
      <div className="bill-actions">
        {owner && b.billed && b.billable_screens > 0 && (
          <Button variant={b.off > 0 ? 'primary' : 'secondary'} disabled={!price} onClick={onPay}>
            {b.off > 0 ? t('Pay for {n} screens', { n: b.off }) : t('Add months')}
          </Button>
        )}
        {owner && b.billed && (
          <Button variant="secondary" onClick={onQuota}>
            {t('Buy screen quota')}
          </Button>
        )}
        {canAdd && (
          <Button variant={b.off > 0 ? 'secondary' : 'primary'} onClick={onAdd}>
            <Plus size={16} aria-hidden="true" /> {t('Add a screen')}
          </Button>
        )}
      </div>
    </Panel>
  )
}

function WalletCard({ b, owner, onTopUp }: { b: Billing; owner: boolean; onTopUp: () => void }) {
  const short = b.upcoming_total - b.balance
  return (
    <Panel title={t('Wallet')}>
      <div className="bill-balance">
        <Wallet size={24} aria-hidden="true" />
        <div>
          <span>{t('Balance')}</span>
          <strong>{rp(b.balance)}</strong>
        </div>
        {owner && <Button onClick={onTopUp}>{t('Top up')}</Button>}
      </div>
      {!b.online_payment && <p className="bill-note">{t('Online payment is not set up yet. Ask your provider.')}</p>}
      {short > 0 && <p className="bill-note">{t('Your wallet is {amount} short for the payments below. Top up before the date, or those screens turn off.', { amount: rp(short) })}</p>}

      <h3 className="bill-sub">{t('Next 30 days')}</h3>
      {b.upcoming.length === 0 ? (
        <p className="ui3-muted">{t('Nothing to pay.')}</p>
      ) : (
        <DetailList
          look="rows"
          items={b.upcoming.map((c) => ({ key: c.kind, label: `${c.kind === 'screens' ? t('Screens') : t('Storage')}, ${dateTime(c.date)}`, value: rp(c.amount), strong: true }))}
        />
      )}
      <p className="bill-lead">
        <Monitor size={16} aria-hidden="true" />{' '}
        {t('On the day a paid month ends, the wallet pays the next month by itself. If there is not enough in it, the screen turns off. It turns on again by itself after you top up. We email you a few days before when the wallet is too low.')}
      </p>
    </Panel>
  )
}

function Tile({ label, value, hint, alert }: { label: string; value: string | number; hint: string; alert?: boolean }) {
  return (
    <div className={`bill-tile${alert ? ' is-alert' : ''}`}>
      <span>{label}</span>
      <strong>{value}</strong>
      <small>{hint}</small>
    </div>
  )
}
