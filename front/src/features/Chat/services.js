import { api } from "../../api/axios"
export const getChats = async () => {
  const response = await api.get("/api/chatlists")
  return response.data
}
export const getChatMessages = async query => {
  const response = await api.post("/api/chat/getmessages", query)
  if (response.data.messages != null) {
    return response.data.messages
  } else {
    return []
  }
}
export const sendChatMessage = async message => {
  const response = await api.post("/api/chat/send", message)
}
export const chatSeen = async message => {
  const response = await api.post("/api/chat/seen", message)
}
