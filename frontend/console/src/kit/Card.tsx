import type { HTMLAttributes } from 'react';

// Panel with border and shadow. Use it to group content.
export function Card({ className = '', ...rest }: HTMLAttributes<HTMLDivElement>) {
  return <div className={`ui3-card ${className}`} {...rest} />;
}
