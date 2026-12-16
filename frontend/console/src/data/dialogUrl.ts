// A dialog's address: ?dialog=<name>, and ?item=<id> when the dialog is about one row.
// Opening adds a history step, so Back leaves the dialog. Closing replaces it. Other keys (sort, page) stay.
// Same as frontend/dashboard/src/data/dialogUrl.ts: the two apps keep their own copies.
import { useCallback } from 'react'
import { useSearchParams } from 'react-router'

export function useDialogUrl() {
  const [search, setSearch] = useSearchParams()
  const dialog = search.get('dialog') ?? ''
  const item = Number(search.get('item')) || 0

  const open = useCallback(
    (name: string, id = 0) => {
      setSearch((prev) => {
        const next = new URLSearchParams(prev)
        next.set('dialog', name)
        if (id) next.set('item', String(id))
        else next.delete('item')
        return next
      })
    },
    [setSearch],
  )

  const close = useCallback(() => {
    setSearch(
      (prev) => {
        const next = new URLSearchParams(prev)
        next.delete('dialog')
        next.delete('item')
        return next
      },
      { replace: true },
    )
  }, [setSearch])

  return { dialog, item, open, close }
}
