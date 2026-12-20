// The console is in English only. The UI3 kit calls t() for its own labels. Here t() returns the English text,
// with the {name} values filled in. Nothing is translated.
export function t(text: string, values?: Record<string, string | number>): string {
  if (!values) return text;
  return text.replace(/\{(\w+)\}/g, (whole, key: string) => (key in values ? String(values[key]) : whole));
}
