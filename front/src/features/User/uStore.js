import { create } from "zustand"
import { chatStore } from "../Chat/store"
import { notificationsStore } from "../Notifications/store"
import { socketStore } from "../Websocket/store"
import { isSessionValid, login, logout, register } from "./service"

export const userStore = create()((set, get) => ({
  userId: 0,
  onLineUser: "",
  privateChats: [],
  loading: false,
  statusCheckRunning: false,
  errorMessage: "",
  registrationErrorMessage: "",
  checkSessionStatus: () => {
    if (!get().loading) {
      set(state => ({ loading: true }))
      isSessionValid().then(resp => {
        if (resp.id > 0) {
          set(state => ({ onLineUser: resp.userName }))
          set(state => ({ userId: resp.id }))
          socketStore.getState().initWS()
          notificationsStore.getState().loadNotificationsFromServer()
        }
        set(state => ({ loading: false }))
      })
    }
  },
  login: form => {
    login(form).then(response => {
      if (response.success) {
        socketStore.getState().initWS()
        notificationsStore.getState().loadNotificationsFromServer()
        set(state => ({ userId: response.id }))
        set(state => ({ onLineUser: response.userName }))
      } else {
        set(state => ({ errorMessage: response.message }))
      }
    })
  },
  register: form => {
    register(form)
      .then(resp => {
        if (resp.status != 200) {
          resp.text().then(msg => {
            set(state => ({ registrationErrorMessage: msg }))
          })
        } else {
          resp.json().then(json => {
            set(state => ({
              registrationErrorMessage: "",
              userId: json.id,
              onLineUser: json.userName
            }))
            socketStore.getState().initWS() // hiljem lisatud vaatan üle
          })
        }
      })
      .catch(resp => {
        set(state => ({ registrationErrorMessage: "Internal error" }))
      })
  },
  logout: () => {
    logout()
    socketStore.getState().disconnectWS()
    set(state => ({ userId: 0 }))
    set(state => ({ onLineUser: "" }))
    chatStore.getState().resetChats()
  }
}))
