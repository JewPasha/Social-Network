import { CommentWrapper } from "./CommentWrapper"

export const Post = props => {
  return (
    <div className="my-8 bg-quint rounded-lg gap-2" key={props.post.id}>
      <CommentWrapper
        post={props.post}
        level={0}
        hideChildren={false}
        root={true}
      />
    </div>
  )
}
