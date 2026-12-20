import { Fragment } from 'react'
import { Link } from 'react-router'
import { ChevronRight } from 'lucide-react'
import { t } from '../i18n'

export type Crumb = { label: string; to?: string }

// The trail above a page title, like Screens > Billing. The last item is the current page.
export default function Breadcrumbs({ items }: { items: Crumb[] }) {
  return (
    <nav aria-label={t('Breadcrumb')} className="mb-2 text-xs text-muted">
      <ol className="flex flex-wrap items-center gap-1.5">
        {items.map((c, i) => (
          <Fragment key={`${c.label}-${i}`}>
            <li>{c.to && i < items.length - 1 ? <Link to={c.to} className="ui3-link">{c.label}</Link> : <span aria-current="page" className="text-ink">{c.label}</span>}</li>
            {i < items.length - 1 && (
              <li aria-hidden="true">
                <ChevronRight size={14} />
              </li>
            )}
          </Fragment>
        ))}
      </ol>
    </nav>
  )
}
