// Connection types. Version 1 has only ERPNext.
export const TYPE_OPTIONS = [{ value: 'erpnext', label: 'ERPNext' }]

export const TYPE_LABEL: Record<string, string> = Object.fromEntries(TYPE_OPTIONS.map((t) => [t.value, t.label]))
