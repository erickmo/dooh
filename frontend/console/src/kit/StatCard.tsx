import { Link } from 'react-router';
import { t } from '../i18n';
import { Button } from './Button';
import { Icon } from './Icon';

// One number card on a dashboard: title, icon, number, hint. The number links to its list. `span` is its share of 12 columns.
// While the number loads it shows "…". After a failed load it shows "—", and Try again when `onRetry` is given.
export interface StatCardProps {
  label: string;
  value?: number | string;
  hint: string;
  icon: string;
  span: number;
  to: string;
  error?: string;
  onRetry?: () => void;
}

export function StatCard({ label, value, hint, icon, span, to, error, onRetry }: StatCardProps) {
  return (
    <section className="ui3-widget" style={{ gridColumn: `span ${span}` }} aria-label={label}>
      <div className="ui3-card">
        <div className="ui3-card__head">
          <div className="ui3-card__titles">
            <h2>{label}</h2>
          </div>
          <div className="ui3-card__extra">
            <span className="ui3-stat__icon">
              <Icon name={icon} size={14} />
            </span>
          </div>
        </div>
        <div className="ui3-stat">
          <div className="ui3-stat__body">
            <div className="ui3-stat__value">
              <Link to={to} className="text-ink no-underline">
                {value ?? (error ? '—' : '…')}
              </Link>
            </div>
          </div>
          <p className="ui3-stat__hint">
            <span>{error ? t('Could not load.') : hint}</span>
          </p>
          {error && onRetry && (
            <div>
              <Button variant="secondary" size="small" onClick={onRetry}>
                {t('Try again')}
              </Button>
            </div>
          )}
        </div>
      </div>
    </section>
  );
}
