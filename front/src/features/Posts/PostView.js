import { Post } from "./Post"

export const PostView = props => {
  return (
    <div className="">
      {props.posts.length > 0 ? (
        props.posts.map(p => <Post post={p} key={p.id} type={props.type} />)
      ) : (
        <div id="NO POSTS" className="">
          No posts yet
        </div>
      )}
    </div>
  )
}
