// What the group detail pane gets from the groups page: a way to refresh the left list after a group is renamed or deleted.
import { useOutletContext } from 'react-router'

export type GroupsContext = { reloadGroups: () => void }

// Undefined when the detail is opened outside the groups page.
export function useGroupsContext(): GroupsContext | undefined {
  return useOutletContext<GroupsContext | undefined>()
}
