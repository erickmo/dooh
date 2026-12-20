import type { ReactNode } from 'react';

export function PageHeader({ title, subtitle, count, actions }: { title: string; subtitle?: string; count?: number; actions?: ReactNode }) {
  return (
    <div className="ui3-page-head">
      <div>
        <h1>
          {title}
          {count != null && <span className="ui3-count">{count}</span>}
        </h1>
        {subtitle && <p className="ui3-muted">{subtitle}</p>}
      </div>
      {actions && <div className="ui3-page-head__actions">{actions}</div>}
    </div>
  );
}
