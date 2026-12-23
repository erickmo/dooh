import type { ReactNode } from 'react';

// Every list of labels with their values. Driven by config: the items say what the rows are.
// look="grid" (default): the label above its value, two or three to a line. look="rows": the label left, the value right, one to a line.
// A number shows in bold in the rows look; `strong` does the same for a text such as an amount.
// `wide` takes the full line in the grid look. An item that is false is left out, so a row can depend on a condition.
export interface DetailItem {
  key?: string | number; // needed only when two labels can be the same
  label: ReactNode;
  value: ReactNode;
  strong?: boolean;
  wide?: boolean;
}

export function DetailList({ items, look = 'grid', className = '' }: { items: (DetailItem | false | null | undefined)[]; look?: 'grid' | 'rows'; className?: string }) {
  const rows = look === 'rows';
  return (
    <dl className={`${rows ? 'ui3-keys' : 'ui3-dl'} ${className}`.trim()}>
      {items.map(
        (item, i) =>
          item && (
            <div key={item.key ?? i} className={item.wide ? 'ui3-span-2' : undefined}>
              <dt>{item.label}</dt>
              <dd>{rows && (item.strong || typeof item.value === 'number') ? <strong>{item.value}</strong> : item.value}</dd>
            </div>
          ),
      )}
    </dl>
  );
}
