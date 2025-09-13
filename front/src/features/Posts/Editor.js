import { GenericButton } from "../../components/GenericButton"
import { EPostVisibility } from "./types"

import { Emoji } from "./Emoji"

export const Editor = props => {
  return (
    <div>
      {props.visibilitySelector ? (
        <div className="card m-4 p-3 bg-light">
          <div className="text-center">{props.error}</div>
          <div className="mb-3">
            <h5 className="card-title fs-4">What's on your mind?</h5>
            <h6 className="card-subtitle mb-2 text-muted">Write a new post</h6>
            <div>
              <textarea
                name="text"
                rows={4}
                className="w-100"
                placeholder={props.textAreaPlaceholderText}
                value={props.text}
                onChange={props.handleChange}
              ></textarea>
              <Emoji
                callback={emoji => {
                  props.handleChange(
                    new CustomEvent("emoji", { detail: { value: emoji } })
                  )
                }}
              />
            </div>
          </div>
          <div className="row">
            {props.visibilityGroup ? (
              <></>
            ) : (
              <div className="col-md-2">
                <label className="form-label">Select privacy</label>
                <select className="form-control" onChange={props.handleChange}>
                  {Object.keys(EPostVisibility).map((x, i) => {
                    return (
                      <option id={x} key={x}>
                        {x}
                      </option>
                    )
                  })}
                </select>
              </div>
            )}
            <div className="col-md-6">
              <label className="form-label">Add image</label>
              <input
                name="image"
                className="form-control"
                type="file"
                accept=".png,.jpeg,.jpg,.gif"
                id={props.file.key}
                onChange={props.handleChange}
              />
            </div>
            <div className="col-md-2 mt-auto ">
              <GenericButton
                name={props.submitButtonText}
                style="neutral"
                action={() => {
                  props.handleSubmit()
                  let o = document.querySelector("#public")
                  o?.setAttribute("selected", "true")
                }}
              />
            </div>
          </div>
          {props.file.image ? (
            <div className="m-3">
              <img
                className="rounded mx-auto d-block"
                width="auto"
                height="260"
                src={props.file.image}
              />
            </div>
          ) : (
            <></>
          )}
        </div>
      ) : (
        <div className="card m-4 p-3 bg-light">
          <div className="text-center">
            {`${props.error?.charAt(0).toUpperCase()}${props.error.slice(1)}`}
          </div>
          <div>
            <textarea
              name="text"
              rows={2}
              className="w-100"
              placeholder={props.textAreaPlaceholderText}
              value={props.text}
              onChange={props.handleChange}
            ></textarea>
            <Emoji
              callback={emoji => {
                props.handleChange(
                  new CustomEvent("emoji", { detail: { value: emoji } })
                )
              }}
            />
          </div>
          <div className="row">
            <div className="col-md-6">
              <input
                name="image"
                className="form-control"
                type="file"
                accept=".png,.jpeg,.jpg,.gif"
                id={props.file.key}
                onChange={props.handleChange}
              />
            </div>

            <div className="col-md-2 mt-auto">
              <GenericButton
                name={props.submitButtonText}
                style="neutral"
                action={() => {
                  props.handleSubmit()
                  let o = document.querySelector("#public")
                  o?.setAttribute("selected", "true")
                }}
              />
            </div>
          </div>
          {props.file.image ? (
            <div className="m-3">
              <img
                className="rounded mx-auto d-block"
                width="auto"
                height="260"
                src={props.file.image}
              />
            </div>
          ) : (
            <></>
          )}
        </div>
      )}
    </div>
  )
}
