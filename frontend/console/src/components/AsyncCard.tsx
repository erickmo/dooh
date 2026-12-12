// A card whose body loads from the server. It shows loading, a failure with Try again, and an empty note,
// so each card only writes what it shows when there is data.
import type { ReactNode } from 'react';
import { Card } from './ui';

export type LoadState<T> = { data?: T; error?: string; loading: boolean; reload: () => void };

// The loading and failure line on its own, for a screen or form that cannot draw without its data.
export function LoadMessage({ state, failText = 'Could not load.' }: { state: LoadState<unknown>; failText?: string }) {
  if (state.error) {
    return (
      <p className="muted">
        {failText} <button type="button" className="btn-outline dash-retry" onClick={state.reload}>Try again</button>
      </p>
    );
  }
  if (state.data === undefined) return <p className="muted">Loading…</p>;
  return null;
}

export function AsyncCard<T>({
  title,
  className,
  state,
  failText = 'Could not load.',
  isEmpty,
  emptyText = 'No figures yet.',
  children,
}: {
  title?: string;
  className?: string;
  state: LoadState<T>;
  failText?: string;
  isEmpty?: (data: T) => boolean;
  emptyText?: string;
  children: (data: T) => ReactNode;
}) {
  return (
    <Card title={title} className={className}>
      {(state.error || state.data === undefined) && <LoadMessage state={state} failText={failText} />}
      {state.data !== undefined && (isEmpty?.(state.data) ? <p className="muted">{emptyText}</p> : children(state.data))}
    </Card>
  );
}
