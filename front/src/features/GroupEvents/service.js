import { api } from "../../api/axios"

export const createEvent = async data => {
  try {
    await api.post(`/api/groups/events/new`, data)
    return true
  } catch (error) {
    console.log(data)
    return false
  }
}

export const getGroupEvents = async id => {
  try {
    const response = await api.get("/api/groups/events/" + id)
    return response.data
  } catch (error) {
    return undefined
  }
}

export const getGroupMembers = async id => {
  try {
    const response = await api.get("/api/groups/members/" + id)
    return response.data
  } catch (error) {
    return undefined
  }
}

export const eventStatuChange = async data => {
  try {
    const response = await api.post(`/api/groups/events/status/change`, data)
    return response.data
  } catch (error) {
    return "an error occurred"
  }
}
