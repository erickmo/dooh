import { useEffect, useRef, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { useLocation } from 'react-router'
import { HardDrive, Monitor, Plus, Wallet } from 'lucide-react'
import { getRole } from '../auth'
import { useLoad } from '../data/useLoad'
import { announceBillingChanged, useBillingChanged } from '../data/billingChanged'
import { useDialogUrl } from '../data/dialogUrl'
import { megabytes, money } from '../format'
import { t } from '../i18n'
import { BuyDialog, screenTotal, type BuyBilling } from './BuyDialog'

// What the top bar needs from GET /admin/billing.
type QuotaBilling = BuyBilling

// QuotaBar: storage, screens and the wallet in the top bar. The + next to storage and the + next to screens
// open the same form, which sells both; each starts with its own part filled in. The + next to the wallet tops it up. Each dialog has its own address
// (?dialog=buy-storage, ?dialog=buy-quota, ?dialog=top-up; ?dialog=buy-screens pays for screens that are off, opened from the Billing page),
// so browser Back closes it and any page can open it with a link. Only the owner of the account can pay.
// The purchase dialog is drawn on the page body (a portal), not inside the top bar. The bar's background filter would hold its overlay to the bar.
// The numbers reload when the page changes.
export default function QuotaBar() {
  const billing = useLoad<QuotaBilling>('/admin/billing')
  const { reload } = billing
  useBillingChanged(reload)
  const { pathname } = useLocation()
  const seen = useRef(pathname)
  const { dialog, open: openDialog, close } = useDialogUrl()
  const buying = dialog === 'top-up' ? 'topup' : dialog === 'buy-screens' ? 'screens' : dialog === 'buy-quota' || dialog === 'buy-storage' ? 'quota' : undefined
  const owner = getRole() === 'owner'
  const b = billing.data

  useEffect(() => {
    if (seen.current === pathname) return
    seen.current = pathname
    reload()
  }, [pathname, reload])

  return (
    <div className="flex flex-nowrap items-center gap-1 sm:gap-2">
      {/* a phone has room for two: the + of the screens opens the same form, where the storage is shown too */}
      <span className={b?.billed ? 'hidden sm:contents' : 'contents'}>
        <QuotaChip
          icon={<HardDrive size={16} aria-hidden="true" />}
          label={t('Storage')}
          value={b ? t('{used} of {limit} MB', { used: megabytes(b.storage_used_bytes), limit: megabytes(b.storage_limit_bytes) }) : '—'}
          addLabel={t('Buy more storage')}
          onAdd={owner ? () => openDialog('buy-storage') : undefined}
        />
      </span>
      <QuotaChip
        icon={<Monitor size={16} aria-hidden="true" />}
        label={t('Screens')}
        value={!b ? '—' : b.billed ? t('{used} of {total}', { used: b.screens - b.unused, total: screenTotal(b) }) : String(b.screens)}
        addLabel={t('Buy screen quota')}
        onAdd={owner && b?.billed ? () => openDialog('buy-quota') : undefined}
      />
      {b?.billed && (
        <QuotaChip icon={<Wallet size={16} aria-hidden="true" className="max-[400px]:hidden" />} label={t('Wallet')} value={money(b.balance, 'IDR')} addLabel={t('Top up')} onAdd={owner ? () => openDialog('top-up') : undefined} />
      )}
      {b &&
        buying &&
        createPortal(
          <BuyDialog
            key={dialog}
            kind={buying}
            start={dialog === 'buy-storage' ? 'storage' : 'screens'}
            billing={b}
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
    <span className="ui3-chip cursor-default gap-1 pr-1 xl:gap-2" title={`${label}: ${value}`}>
      {icon}
      {/* The label is hidden under 1536px to keep the top bar on one line. The title tooltip still gives it. */}
      <span className="hidden text-muted 2xl:inline">{label}</span>
      <span className="font-semibold whitespace-nowrap text-ink">{value}</span>
      {onAdd && (
        <button type="button" className="grid size-5 xl:ml-1 place-items-center rounded-full bg-brand text-white hover:opacity-90" aria-label={addLabel} title={addLabel} onClick={onAdd}>
          <Plus size={12} aria-hidden="true" />
        </button>
      )}
    </span>
  )
}
