export const GenericButton = props => {
  const buttonHandler = event => {
    event.preventDefault()
    props.action()
  }
  let buttonClass = "btn btn-outline-secondary"

  return (
    <button onClick={buttonHandler} className={buttonClass}>
      {props.name}
    </button>
  )
}
