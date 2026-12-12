// Empty values show an em dash, never a blank, null or undefined.
export function dash(value: string | number | null | undefined): string {
  return value === null || value === undefined || value === '' ? '—' : String(value)
}

// "1 screen", "2 screens".
export function count(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`
}
