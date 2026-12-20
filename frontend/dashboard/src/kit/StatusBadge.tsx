import type { Tone } from '../config/types';

export function StatusBadge({ label, tone = 'neutral' }: { label: string; tone?: Tone }) {
  return <span className={`ui3-badge ui3-badge--${tone}`}>{label}</span>;
}
