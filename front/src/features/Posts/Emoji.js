export const Emoji = props => {
    const emojiRow1 = ["🤩", "💩", "💨", "👍", "👎", "😀", "🤣"]
    const emojiRow2 = ["😇", "😗", "🤑", "😬", "🤢", "🥶", "🥴"]
    return (
      <div className="mb-2">
        <ul className="list-group list-group-horizontal">
          {emojiRow1.map(emoji => (
            <li
              className="list-group-item"
              style={{ cursor: "pointer" }}
              key={emoji}
              onClick={() => props.callback(emoji)}
            >
              {emoji}
            </li>
          ))}
        </ul>
        <ul className="list-group list-group-horizontal">
          {emojiRow2.map(emoji => (
            <li
              className="list-group-item bg"
              style={{ cursor: "pointer" }}
              key={emoji}
              onClick={() => props.callback(emoji)}
            >
              {emoji}
            </li>
          ))}
        </ul>
      </div>
    )
  }
  