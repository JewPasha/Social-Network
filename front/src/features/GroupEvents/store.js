import { create } from "zustand"
import { getGroupEvents, getGroupMembers } from "./service"

export const eventStore = create((set, get) => ({
  groupId: 7,
  groupEvents: [],
  groupMembers: [],
  getMembers: () => {
    getGroupMembers(get().groupId).then(response => {
      if (response) {
        set(state => ({
          groupMembers: response
        }))
      }
    })
  },
  getEvents: () => {
    getGroupEvents(get().groupId).then(e => {
      set(state => ({
        groupEvents: e?.reverse()
      }))
    })
  },
  updateEvent: event => {
    set(state => ({
      groupEvents: get().groupEvents.map(e => {
        return e.id == event.id ? event : e
      })
    }))
  },
  createEvent: event => {},
  clear: () => {
    set(state => ({
      groupId: 0,
      groupEvents: []
    }))
  }
}))
