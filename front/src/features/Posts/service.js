import { api } from "../../api/axios"
export const getPosts = async query => {
  try {
    const url = query.user_id ? "/api/profile/posts" : "/api/posts"
    const response = await api.post(url, query)
    if (response.data.posts != null) {
      return response.data
    } else {
      return { posts: [] }
    }
  } catch (error) {
    console.log(error)
    return { posts: [] }
  }
}

export const newPost = async form => {
  let formdata = new FormData()
  Object.keys(form).forEach(k => {
    formdata.append(k, form[k])
  })
  try {
    const resp = await fetch("http://localhost:8080/api/post/new", {
      method: "POST",
      body: formdata,
      credentials: "include"
    })
    if (resp.status != 200) {
      const message = await resp.text()
      return { message: message, success: false, post: null }
    } else {
      const message = await resp.json()
      return { message: message.message, success: true, post: message }
    }
  } catch (error) {
    return { message: "Internal error", success: false, post: null }
  }
}
