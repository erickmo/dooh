import type { ReactNode } from 'react';
import { LoadMessage, type LoadState } from './LoadMessage';
import { Panel } from './Panel';

// A titled panel whose body loads from the server. Loading and failure show in place of the body.
// An empty answer shows emptyText. Otherwise children draws the data.
export function AsyncPanel<T>({
  title,
  extra,
  state,
  failText,
  isEmpty,
  emptyText = 'Nothing here yet.',
  children,
}: {
  title: string;
  extra?: ReactNode;
  state: LoadState<T>;
  failText?: string;
  isEmpty?: (data: T) => boolean;
  emptyText?: string;
  children: (data: T) => ReactNode;
}) {
  return (
    <Panel title={title} extra={extra}>
      {(state.error || state.data === undefined) && <LoadMessage state={state} failText={failText} />}
      {state.data !== undefined && (isEmpty?.(state.data) ? <p className="ui3-muted">{emptyText}</p> : children(state.data))}
    </Panel>
  );
}
