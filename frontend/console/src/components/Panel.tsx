import type { ReactNode } from 'react'
import { Card } from '../kit'

// A titled card, drawn the UI3 way (card head with a title, an optional subtitle, and an optional action on the right).
export function Panel({ title, subtitle, extra, flush, className = '', children }: { title?: string; subtitle?: string; extra?: ReactNode; flush?: boolean; className?: string; children: ReactNode }) {
  return (
    <Card className={`${flush ? 'ui3-card--flush ' : ''}${className}`}>
      {title && (
        <div className="ui3-card__head">
          <div className="ui3-card__titles">
            <h2>{title}</h2>
            {subtitle && <p>{subtitle}</p>}
          </div>
          {extra && <div className="ui3-card__extra">{extra}</div>}
        </div>
      )}
      {children}
    </Card>
  )
}
