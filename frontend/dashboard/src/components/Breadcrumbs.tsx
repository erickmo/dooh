import { Fragment } from 'react'
import { Link } from 'react-router'
import { ChevronRight } from 'lucide-react'
import { t } from '../i18n'

export type Crumb = { label: string; to?: string }

export default function Breadcrumbs({ items }: { items: Crumb[] }) {
  return (
    <nav aria-label={t('Breadcrumb')} className="crumbs">
      <ol>
        {items.map((c, i) => (
          <Fragment key={`${c.label}-${i}`}>
            <li>{c.to && i < items.length - 1 ? <Link to={c.to}>{c.label}</Link> : <span aria-current="page">{c.label}</span>}</li>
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
