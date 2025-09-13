import { useState } from "react"

export const Comment = props => {
  const [commentShow, setCommentShow] = useState(false)
  const wrapperFunction = () => {
    props.onClickShowComments()
    setCommentShow(!commentShow)
  }
  return props.comment.parent_id == 0 ? (
    <div
      className="card  "
      key={props.comment.id}
      style={{ cursor: "pointer" }}
    >
      <div className="card-body" onClick={() => wrapperFunction()}>
        <div className="row border-bottom">
          <h6 className="col card-subtitle mb-2 text-muted">
            Post by: {props.comment.author}{" "}
          </h6>
          <h6 className="col card-subtitle mb-2 text-muted text-end">
            {new Date(Date.parse(props.comment.created)).toLocaleDateString(
              "en-GB"
            )}
          </h6>
        </div>
        <p className="card-text">{props.comment.text} </p>
      </div>

      {props.comment.image ? (
        <div className="">
          <img src={"/images/" + props.comment.image} height="160px" />
        </div>
      ) : (
        ""
      )}

      <div className="flex flex-col items-end border">
        <div className="row">
          <button
            className="col-md-4 border rounded-start text-center ms-2 text-muted bg-light"
            onClick={() => props.onClickReply()}
          >
            Write a comment
          </button>
          <button
            className="col border rounded-end text-center me-2 text-muted bg-light"
            onClick={() => wrapperFunction()}
          >
            Comments: {commentShow ? "shown" : "hiden"}
          </button>
        </div>
      </div>
    </div>
  ) : (
    <div className="card ms-4" key={props.comment.id}>
      <div className="card-body">
        <div className="row border-bottom">
          <h6 className="col card-subtitle mb-2 text-muted">
            Comment by: {props.comment.author}
          </h6>
          <h6 className="col card-subtitle mb-2 text-muted text-end">
            {new Date(Date.parse(props.comment.created)).toLocaleDateString(
              "en-GB"
            )}
          </h6>
        </div>
        <p className="card-text">{props.comment.text}</p>
      </div>

      {props.comment.image ? (
        <div className="">
          <img src={"/images/" + props.comment.image} height="160px" />
        </div>
      ) : (
        ""
      )}
    </div>
  )
}
