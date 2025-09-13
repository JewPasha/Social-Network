import { api } from "../../api/axios"

export const getNotifications = async () => {
  try {
    const response = await api.get("/api/notifications")
    console.log(response)
    if (response.data != null) {
      return response.data
    } else {
      return
    }
  } catch (error) {
    console.log(error)
    return
  }
}

export const getUnseenNotificationsCount = async () => {
  try {
    const response = await api.get("/api/notifications/unseen")
    if (response.data != null) {
      return response.data.unseen
    } else {
      return 0
    }
  } catch (error) {
    console.log(error)
    return 0
  }
}

export const setNotificationsSeen = async () => {
  try {
    const response = await api.post("/api/notifications/setseen")
    return response.data
  } catch (error) {
    console.log(error)
    return false
  }
}

export const sendFollowerResponse = async data => {
  try {
    const response = await api.post("/api/follow/response", data)
    return response.data
  } catch (error) {
    console.log(error)
  }
}

export const sendNotificationResponse = async data => {
  try {
    const response = await api.post("/api/notifications/respond", data)
  } catch (error) {
    console.log(error)
  }
}
