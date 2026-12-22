// Every zone name the browser knows, for example Asia/Makassar. Old browsers get a short list.
export function zoneNames(): string[] {
  const list = (Intl as unknown as { supportedValuesOf?: (key: string) => string[] }).supportedValuesOf
  return list ? list('timeZone') : ['UTC', 'Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura']
}
