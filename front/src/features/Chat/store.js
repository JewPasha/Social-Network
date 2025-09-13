import { create } from "zustand"
import { chatSeen, getChats } from "./services"
export const chatStore = create()((set, get) => ({
  private: [],
  group: [],
  activeChat: null,
  activeChatMessages: [],
  activeChatOffset: 0,
  lastMessage: 0,
  incrementOffset: i => {
    set(state => ({ activeChatOffset: state.activeChatOffset + i }))
  },
  changeActiveChat: chat => {
    set(state => ({ activeChatOffset: 0 }))
    set(state => ({ activeChatMessages: [] }))
    set(state => ({ activeChat: chat }))
  },
  resetActiveChat: () => {
    set(state => ({ activeChatOffset: 0 }))
    set(state => ({ activeChatMessages: [] }))
    set(state => ({ activeChat: null }))
  },
  prependToActiveChat: message => {
    set(state => ({
      activeChatMessages: [...message, ...state.activeChatMessages]
    }))
  },
  appendToActiveChat: message => {
    set(state => ({
      activeChatMessages: [...state.activeChatMessages, ...message]
    }))
  },
  resetChats: () => {
    set({ private: [] })
    set({ group: [] })
  },
  handleNewChatMessage: async (chat, message) => {
    if (
      chat.type === get().activeChat?.type &&
      chat.id === get().activeChat?.id
    ) {
      get().appendToActiveChat([message])
      set(state => ({
        activeChatOffset: state.activeChatOffset + 1
      }))
      chatSeen({ sender: chat.id, type: chat.type })
    } else {
      if (chat.type === "private") {
        // In case of a new chat we want to refresh the chat list
        if (!get().private.find(c => c.id === chat.id)) {
          await get().fetchChats()
        }
        set({
          private: [
            ...get().private.map(c => {
              if (chat.name === c.name) c.seen = false
              return c
            })
          ]
        })
      } else {
        if (!get().group.find(c => c.id === chat.id)) {
          await get().fetchChats()
        }
        set({
          group: [
            ...get().group.map(c => {
              if (chat.id === c.id) c.seen = false
              return c
            })
          ]
        })
      }
    }
  },
  makeSeen: chat => {
    set({
      private: [
        ...get().private.map(c => {
          if (chat.name === c.name) c.seen = true
          return c
        })
      ]
    })
  },
  makeGroupSeen: chat => {
    set({
      group: [
        ...get().group.map(c => {
          if (chat.id === c.id) c.seen = true
          return c
        })
      ]
    })
  },
  fetchChats: () => {
    return getChats().then(res => {
      set(state => ({ private: [], group: [] }))
      res.forEach(chat => {
        chat.type === "private"
          ? set(state => ({ private: [...state.private, chat] }))
          : set(state => ({ group: [...state.group, chat] }))
      })
    })
  }
}))
