import { create } from "zustand"
import { getGroupList, getUserList } from "./service"

export const listStore = create()((set, get) => ({
  Ulist: [],
  Glist: [],
  fetchUserList: () => {
    return getUserList().then(res => {
      set(state => ({ Ulist: [] }))
      res.forEach(user => {
        set(state => ({ Ulist: [...state.Ulist, user] }))
      })
    })
  },
  fetchGroupList: () => {
    return getGroupList().then(res => {
      set(state => ({ Glist: [] }))
      res.forEach(g => {
        set(state => ({ Glist: [...state.Glist, g] }))
      })
    })
  }
}))
