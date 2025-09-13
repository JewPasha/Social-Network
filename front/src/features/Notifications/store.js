import { create } from "zustand"
import { subscribeWithSelector } from "zustand/middleware"
import {
  getNotifications,
  getUnseenNotificationsCount,
  setNotificationsSeen
} from "./services"

export const notificationsStore = create()(
  subscribeWithSelector((set, get) => ({
    group: [],
    event: [],
    follow: [],
    unseen: 0,
    addGroupNotification: notif => {
      set(state => ({
        group: [...state.group, notif]
      }))
      if (!window.location.href.includes("notifications")) {
        set(state => ({
          unseen: state.unseen + 1
        }))
      }
    },
    addEventNotification: notif => {
      set(state => ({
        event: [...state.event, notif],
        unseen: state.unseen + 1
      }))
    },
    addFollowRequestNotification: notif => {
      set(state => ({
        follow: [...state.follow, notif],
        unseen: state.unseen + 1
      }))
    },
    removeGroupNotificationByID: notifID => {
      set(state => ({
        group: state.group.filter(notif => notif.id != notifID)
      }))
    },
    removeEventNotificationByID: notifID => {
      set(state => ({
        event: state.event.filter(notif => notif.id != notifID)
      }))
    },
    removeEventNotificationByEventID: eventId => {
      set(state => ({
        event: state.event.filter(notif => notif.eventId != eventId)
      }))
    },
    removeFollowRequestNotificationByID: notifID => {
      set(state => ({
        follow: state.follow.filter(notif => notif.id != notifID)
      }))
    },
    loadNotificationsFromServer: () => {
      getNotifications().then(notifs => {
        set(state => ({
          // @ts-ignore
          group: [...notifs.invite, ...notifs.request],
          event: [...notifs.event],
          follow: [...notifs.follow]
        }))
      })
      getUnseenNotificationsCount().then(count => {
        set(state => ({ unseen: count }))
      })
    },
    markNotificationsSeen: () => {
      setNotificationsSeen().then(() => {
        set(state => ({ unseen: 0 }))
      })
    },
    loadUnseenNotificationCountFromServer: () => {
      getUnseenNotificationsCount().then(count => {
        set(state => ({ unseen: count }))
      })
    }
  }))
)
