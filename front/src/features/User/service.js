import { api } from "../../api/axios"

export const register = async form => {
  let formdata = new FormData()
  Object.keys(form).forEach(k => {
    if (k == "birthday" && form[k].length > 0) {
      formdata.append(k, new Date(form[k]).toISOString())
    } else {
      formdata.append(k, form[k])
    }
  })
  return fetch("http://localhost:8080/api/register", {
    method: "POST",
    body: formdata,
    credentials: "include"
  })
}

export const login = async form => {
  try {
    const resp = await api.post("/api/login", form)
    if (resp.status !== 200) {
      return { id: 0, success: false, userName: "", message: resp.data }
    } else {
      return {
        id: resp.data.id,
        userName: resp.data.userName,
        success: true,
        message: "Logged in"
      }
    }
  } catch (error) {
    return {
      id: 0,
      success: false,
      userName: "",
      message: error.response.data ? error.response.data : error.message
    }
  }
}

export const isSessionValid = async () => {
  try {
    const resp = await api.post("/api/session")
    if (resp.status !== 200) {
      return { id: 0, userName: "" }
    } else {
      return { id: resp.data.id, userName: resp.data.userName }
    }
  } catch (error) {
    return {
      id: 0,
      userName: ""
    }
  }
}

export const logout = () => {
  api.post("/api/logout")
}

export const getNotifications = () => {
  api.get("/api/notifications")
}
