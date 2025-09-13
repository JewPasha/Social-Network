import { useEffect, useState } from "react"
import { getPosts } from "./service"
import { EPostType } from "./types"
import { Comment } from "./Comment"

import { EditorContainer } from "./EditorContainer"

export const CommentWrapper = props => {
  const commentQuery = {
    parent: props.post.id,
    group: props.post.group_id,
    asc: true
  }
  const [loading, setLoading] = useState(false)
  const [localComments, setLocalComments] = useState([])
  const [hideChildren, setHideChildren] = useState(props.hideChildren)
  const [show, setShow] = useState(false)

  const [comments, setComments] = useState([])

  const [editorOpen, setEditorOpen] = useState(false)

  const fetchPosts = async () => {
    setLoading(true)
    const newPosts = await getPosts({
      ...commentQuery
    })
    if (newPosts.posts.length > 0) {
      let filter = newPosts.posts.filter(p => {
        return !localComments.find(l => l.id === p.id)
      })
      setComments([...comments, ...filter])
    }
    setLoading(false)
  }

  useEffect(() => {
    fetchPosts()
  }, [])

  const editor = (
    <EditorContainer
      type={EPostType.comment}
      container={{
        parent: props.post.id,
        group: props.post.group_id,
        userId: props.post.author_id,
        editor: true
      }}
      callback={comment => {
        setLocalComments([...localComments, comment])
        setComments([comment, ...comments])
        setHideChildren(false)
        setEditorOpen(false)
        setShow(false)
      }}
    />
  )

  return (
    <div className={props.root ? "p-4" : "pl-4 pt-2"}>
      <div>
        <Comment
          comment={props.post}
          key={props.post.id}
          onClickReply={() => {
            setEditorOpen(!editorOpen)
          }}
          onClickShowComments={() => setShow(!show)}
        />
      </div>
      {editorOpen && editor}

      {props.post.parent_id == 0 ? (
        <div>
          {show && (
            <div>
              {!hideChildren &&
                !loading &&
                comments.map(comment => {
                  return (
                    <div key={comment.id}>
                      <CommentWrapper
                        post={comment}
                        level={props.level + 1}
                        hideChildren={props.level >= 3}
                        root={false}
                      />
                    </div>
                  )
                })}
            </div>
          )}
        </div>
      ) : (
        <></>
      )}
    </div>
  )
}
