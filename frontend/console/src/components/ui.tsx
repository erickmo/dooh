import type { ReactNode } from 'react'

// Every option below is optional. The default is the look the screens already use.
// Copied from ui2 (components/ui.tsx). Removed: StatusTag, PriorityTag, MemberChip (they used the ui2 demo data).

export type CardVariant = 'plain' | 'outline' | 'tinted'
export type CardPadding = 'default' | 'compact' | 'none'

export type CardProps = {
  /** Heading text or any node. Omit it for a card with no heading. */
  title?: ReactNode
  /** Smaller line under the heading. */
  subtitle?: ReactNode
  /** Right-hand side of the heading: buttons, badges, links. */
  action?: ReactNode
  /** Bottom strip, for totals, links or a save row. */
  footer?: ReactNode
  /** plain: white card. outline: border, no shadow. tinted: page colour. */
  variant?: CardVariant
  /** default: 14px inside. compact: 10px. none: no padding (for tables that run to the edge). */
  padding?: CardPadding
  /** full: spans the whole row of a card grid. */
  span?: 'auto' | 'full'
  className?: string
  id?: string
  children?: ReactNode
}

export function Card({ title, subtitle, action, footer, variant = 'plain', padding = 'default', span = 'auto', className = '', id, children }: CardProps) {
  const cls = [
    'card',
    variant !== 'plain' ? `card-${variant}` : '',
    padding !== 'default' ? `card-pad-${padding}` : '',
    span === 'full' ? 'span-all' : '',
    className,
  ]
    .filter(Boolean)
    .join(' ')
  const heading = subtitle ? (
    <div className="card-titles">
      {title && <h2>{title}</h2>}
      <p className="muted small">{subtitle}</p>
    </div>
  ) : (
    title && <h2>{title}</h2>
  )
  return (
    <article className={cls} id={id}>
      {(title || subtitle || action) && (
        <header className="card-head">
          {heading}
          {action}
        </header>
      )}
      {children}
      {footer && <footer className="card-foot">{footer}</footer>}
    </article>
  )
}

export type BadgeTone = 'neutral' | 'ok' | 'warn' | 'danger'

/** A small pill with a status word. `tone` sets the colours. */
export function Badge({ tone = 'neutral', children }: { tone?: BadgeTone; children: ReactNode }) {
  return <span className={`status-badge tone-${tone}`}>{children}</span>
}

export type PageHeaderProps = {
  title: ReactNode
  subtitle?: ReactNode
  /** Small pill after the title, for a count or a status. */
  badge?: ReactNode
  /** Right-hand side: the primary action first. */
  actions?: ReactNode
}

export function PageHeader({ title, subtitle, badge, actions }: PageHeaderProps) {
  return (
    <div className="page-head">
      <div>
        {badge ? (
          <div className="page-title-row">
            <h1>{title}</h1>
            {badge}
          </div>
        ) : (
          <h1>{title}</h1>
        )}
        {subtitle && <p className="muted">{subtitle}</p>}
      </div>
      {actions && <div className="head-actions">{actions}</div>}
    </div>
  )
}

export type EmptyStateProps = {
  title: ReactNode
  /** Text under the title. Same as children; use whichever reads better. */
  description?: ReactNode
  /** Picture or icon above the title. */
  icon?: ReactNode
  /** The button or link that fixes the empty state. */
  action?: ReactNode
  /** sm: for a card or a panel. md: for a whole screen. */
  size?: 'sm' | 'md'
  children?: ReactNode
}

export function EmptyState({ title, description, icon, action, size = 'md', children }: EmptyStateProps) {
  return (
    <div className={size === 'sm' ? 'empty empty-sm' : 'empty'}>
      {icon && <div className="empty-icon" aria-hidden="true">{icon}</div>}
      <h2>{title}</h2>
      {description ?? children}
      {action && <div className="empty-action">{action}</div>}
    </div>
  )
}

export type FieldProps = {
  label: string
  /** Shown under the control when there is no error. */
  hint?: ReactNode
  /** Shown under the control, in red. Replaces the hint. */
  error?: string
  /** Spans the whole row of a two-column form. */
  full?: boolean
  required?: boolean
  children: ReactNode
}

export function Field({ label, hint, error, full, required, children }: FieldProps) {
  return (
    <label className={`field ${full ? 'full' : ''}`}>
      <span>
        {label}
        {required && <span className="req" aria-hidden="true"> *</span>}
      </span>
      {children}
      {error ? (
        <span className="err" role="alert">{error}</span>
      ) : (
        hint && <span className="hint muted small">{hint}</span>
      )}
    </label>
  )
}

export type TabItem<T extends string> = {
  id: T
  label: ReactNode
  /** Small number after the label, for example how many items are in the tab. */
  count?: number
  icon?: ReactNode
  disabled?: boolean
}

export function Tabs<T extends string>({ tabs, value, onChange, size = 'md', ariaLabel }: { tabs: TabItem<T>[]; value: T; onChange: (id: T) => void; size?: 'sm' | 'md'; ariaLabel?: string }) {
  return (
    <div className={size === 'sm' ? 'tabs tabs-sm' : 'tabs'} role="tablist" aria-label={ariaLabel}>
      {tabs.map((t) => (
        <button
          key={t.id}
          type="button"
          role="tab"
          aria-selected={t.id === value}
          disabled={t.disabled}
          className={`tab ${t.id === value ? 'active' : ''}`}
          onClick={() => onChange(t.id)}
        >
          {t.icon}
          {t.label}
          {t.count !== undefined && <span className="tab-count">{t.count}</span>}
        </button>
      ))}
    </div>
  )
}
