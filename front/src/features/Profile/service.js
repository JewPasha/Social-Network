import { api } from "../../api/axios"

export const getUserProfile = async id => {
  try {
    const response = await api.get("/api/profile/info/" + id)
    console.log(response)
    return { ...response.data, loading: false }
  } catch (error) {
    console.log("unauthorized", error)
    return undefined
  }
}

export const setProfileStatus = async isPublic => {
  const resp = await api.post("api/profile/status", {
    public: isPublic
  })
  console.log(resp)
}

export const getFollowerStatus = async req => {
  try {
    const resp = await api.post("/api/profile/isfollower", req)
    return resp.data
  } catch (error) {
    return undefined
  }
}
export const getFollowRequestStatus = async req => {
  try {
    const resp = await api.post("/api/follow/pending", req)
    return resp.data
  } catch (error) {
    return undefined
  }
}

export const sendFollowRequest = async req => {
  try {
    const resp = await api.post("/api/follow/request", req)
    console.log(resp)
    if (resp.status != 200) {
      console.log("err", resp)
      return "I'am error"
    } else {
      if (resp.data.message === "following user successfully") {
        return "following"
      }
      if (resp.data.message === "request successfully sent") {
        return "pending"
      }
    }
  } catch (error) {
    console.log(error)
    return "I'am error"
  }
  return ""
}

export const sendUnfollowRequest = async req => {
  try {
    const resp = await api.post("/api/follow/unfollow", req)
    if (resp.status != 200) {
      console.log("err", resp)
      return "error"
    } else {
      return "success"
    }
  } catch (error) {
    console.log(error)
    return "error"
  }
}

export const getAllFollowers = async req => {
  try {
    const response = api.post("/api/profile/followers", req)
    return (await response).data
  } catch (error) {
    console.log(error)
    return undefined
  }
}

export const getAllFollowing = async req => {
  try {
    const response = api.post("/api/profile/following", req)
    return (await response).data
  } catch (error) {
    console.log(error)
    return undefined
  }
}
