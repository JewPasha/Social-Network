import { useEffect, useState } from "react"
import { EditorContainer } from "./EditorContainer"
import { PostView } from "./PostView"
import { getPosts } from "./service"
import { EPostType } from "./types"

export const PostContainer = props => {
  const postQuery = {
    parent: 0,
    asc: false,
    group: 0
  }

  const userPostQuery = {
    user_id: 0
  }

  const [posts, setPosts] = useState([])
  const [loading, setLoading] = useState(false)

  const fetchPosts = async () => {
    setLoading(true)
    let query
    if (props.userId !== 0) {
      query = { ...userPostQuery, user_id: props.userId }
    } else {
      query = {
        ...postQuery,
        parent: props.parent,
        group: props.group
      }
    }
    const newPosts = await getPosts(query)
    console.log(newPosts)
    if (newPosts.posts.length > 0) {
      setPosts([...posts, ...newPosts.posts])
    }
    setLoading(false)
  }

  useEffect(() => {
    fetchPosts()
  }, [])

  return (
    <div>
      {props.editor && (
        <div className="">
          <EditorContainer
            type={EPostType.post}
            container={props}
            callback={post => {
              setPosts([post, ...posts])
            }}
          />
        </div>
      )}
      <PostView type={EPostType.post} posts={posts} postsLoading={loading} />
    </div>
  )
}
