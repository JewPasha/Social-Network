import { api } from "../../api/axios"

export const createGroup = async form => {
  let formdata = new FormData()
  Object.keys(form).forEach(k => {
    formdata.append(k, form[k])
  })
  return fetch("http://localhost:8080/api/groups/new", {
    method: "POST",
    body: formdata,
    credentials: "include"
  })
}

export const getGroupInfo = async id => {
  try {
    const response = await api.get("/api/groups/info/" + id)
    return { ...response.data }
  } catch (error) {
    console.log(error)
    return undefined
  }
}

export const getGroupPending = async req => {
  try {
    const response = await api.get(`/api/groups/pending/${req.groupID}`)
    return response.data
  } catch (error) {
    return undefined
  }
}

export const sendGroupRequest = async req => {
  try {
    const response = await api.post(`/api/groups/request/${req.groupID}`)
    if (response.status != 200) {
      console.log("err", response)
      return false
    } else {
      return true
    }
  } catch (error) {
    console.log(error)
    return false
  }
}

export const getGroupInvitables = async req => {
  try {
    const response = await api.get(`/api/groups/invitables/${req.groupID}`)
    return response.data
  } catch (error) {
    return undefined
  }
}

export const sendInvite = async req => {
  try {
    const response = await api.post(`/api/groups/invite/${req.groupID}`, {
      id: req.id
    })
    return response.data
  } catch (error) {
    return undefined
  }
}
