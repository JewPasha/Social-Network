import { api } from "../../api/axios"

export const getUserList = async () => {
  const response = await api.get("/api/allusers")
  return response.data
}

export const getGroupList = async () => {
  const response = await api.get("/api/grouplist")
  return response.data
}
