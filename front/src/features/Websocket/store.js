import { create } from "zustand"
import { chatStore } from "../Chat/store"
import { notificationsStore } from "../Notifications/store"
import { ENotificationType } from "../Notifications/types"

const wsConnect = url =>
  new Promise((resolve, reject) => {
    const ws = new WebSocket(url)
    ws.onopen = () => {
      console.log("Websocket connection opened")
      resolve(ws)
    }
    ws.onerror = err => {
      console.log("Websocket connection failed", err)
      reject(err)
    }
  })

// TODO: reconnect
export const socketStore = create()((set, get) => ({
  WSConnecting: false,
  WSconnected: false,
  socket: null,
  initWS: async () => {
    if (!get().WSConnecting && !get().WSconnected) {
      set(state => ({ WSConnecting: true }))
      get().connectWS()
    }
  },
  connectWS: async () => {
    console.log("Starting ws connection")
    try {
      const s = await wsConnect("ws://localhost:8080/api/ws")
      const socket = s
      set(state => ({
        WSconnected: socket.readyState === socket.OPEN,
        WSConnecting: false,
        socket: socket
      }))
      socket.onmessage = function(e) {
        const data = JSON.parse(e.data)
        switch (data.type) {
          case ENotificationType.follow:
            notificationsStore.getState().addFollowRequestNotification(data)
            break
          case ENotificationType.event:
            notificationsStore.getState().addEventNotification(data)
            break
          case ENotificationType.request:
          case ENotificationType.invite:
            notificationsStore.getState().addGroupNotification(data)
            break
          case ENotificationType.followresponse:
            // Just refresh chats
            chatStore.getState().fetchChats()
            break
          case ENotificationType.messageGroup:
          case ENotificationType.messagePrivate:
            const chat = {
              id:
                data.type == ENotificationType.messagePrivate
                  ? data.fromID
                  : data.toID,
              type:
                data.type == ENotificationType.messagePrivate
                  ? "private"
                  : "group",
              online: "1",
              name: data.from,
              seen: false
            }
            const message = {
              time: data.time,
              senderId: data.fromID,
              sender: data.from,
              message: data.message,
              id: Number(new Date().getTime().toString())
            }
            chatStore.getState().handleNewChatMessage(chat, message)
            break
          default:
            console.log("Unknown message:", data)
            break
        }
      }
    } catch (error) {
      console.log(error)
    }
  },
  disconnectWS: () => {
    console.log("Disconnecting websocket")
    try {
      get().socket.close()
    } catch (error) {
      console.log(error)
    }
    set(state => ({
      WSconnected: false,
      WSConnecting: false,
      socket: null
    }))
  }
}))
