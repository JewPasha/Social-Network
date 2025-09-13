import { useEffect, useState } from "react"
import { newPost } from "./service"
import { EPostVisibility, EPostType } from "./types"
import React from "react"
import { Editor } from "./Editor"
import { uniqueId } from "lodash"
import { SelectModal } from "./selectModal"
export const EditorContainer = props => {
  const [editorError, setEditorError] = useState("")
  const [showModal, setShowModal] = useState(false)
  const [groupVisual, setGroupVisual] = useState(false)
  const [editorFile, setEditorFile] = useState({
    key: uniqueId("elem"),
    fileName: "",
    image: ""
  })
  const [postFormState, setPostFormState] = useState({
    parent: props.container.parent,
    group: props.container.group,
    visibility: EPostVisibility.public,
    text: "",
    access: "",
    image: ""
  })

  const handleSelectedClose = () => {
    setShowModal(false)
  }

  const handleApplySelected = selected => {
    setPostFormState({
      ...postFormState,
      access: selected
    })
    setShowModal(false)
  }
  const handleChange = event => {
    let value
    if (event.type === "emoji") {
      setPostFormState({
        ...postFormState,
        text: postFormState.text + event.detail.value
      })
      return
    }

    value = event.target.value
    if (event.target.name === "image") {
      setEditorFile({
        ...editorFile,
        fileName: event.target.files[0].name,
        image: URL.createObjectURL(event.target.files[0])
      })
      value = event.target.files[0]
    } else {
      value = event.target.value
    }
    setPostFormState({
      ...postFormState,
      [event.target.name]: value
    })
    if (value == "selected") {
      setPostFormState({
        ...postFormState,
        visibility: EPostVisibility.selected
      })
      setShowModal(true)
    } else if (value == "private") {
      setPostFormState({
        ...postFormState,
        access: "",
        visibility: EPostVisibility.private
      })
      setShowModal(false)
    } else if (value == "public") {
      setPostFormState({
        ...postFormState,
        access: "",
        visibility: EPostVisibility.public
      })
      setShowModal(false)
    }
  }
  const handleNewPost = async () => {
    const response = await newPost(postFormState)
    if (response.success) {
      setEditorError("")
      setPostFormState({
        ...postFormState,
        visibility: EPostVisibility.public,
        text: "",
        access: "",
        image: ""
      })
      setEditorFile({
        ...editorFile,
        fileName: "",
        image: "",
        key: uniqueId("elem")
      })

      props.callback(response.post)
    } else {
      console.log(response.message)
      setEditorError(response.message)
    }
  }
  useEffect(() => {
    if (postFormState.group > 0) {
      setGroupVisual(true)
    }
  }, [postFormState])

  if (props.type === EPostType.comment) {
    return (
      <React.Fragment>
        <Editor
          textAreaPlaceholderText="Comment..."
          submitButtonText="Comment"
          error={editorError}
          text={postFormState.text}
          file={editorFile}
          handleChange={handleChange}
          handleSubmit={handleNewPost}
          visibilitySelector={false}
          visibilityGroup={groupVisual}
        />
      </React.Fragment>
    )
  } else {
    return (
      <React.Fragment>
        <Editor
          textAreaPlaceholderText="Write your post?"
          submitButtonText="Post"
          error={editorError}
          text={postFormState.text}
          file={editorFile}
          handleChange={handleChange}
          handleSubmit={handleNewPost}
          visibilitySelector={true}
          visibilityGroup={groupVisual}
        />
        {postFormState.visibility == "selected" && (
          <div className="card m-4 p-3 bg-light">
            Users selected: {postFormState.access}
            <button
              className="btn btn-outline-secondary mt-2 "
              onClick={() => setShowModal(!showModal)}
            >
              Reselect
            </button>
          </div>
        )}
        {showModal && (
          <SelectModal
            applyChanges={handleApplySelected}
            show={showModal}
            close={handleSelectedClose}
          />
        )}
      </React.Fragment>
    )
  }
}
