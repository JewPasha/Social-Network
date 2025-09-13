import { useEffect, useRef } from "react"

export const Observer = props => {
  const ref = useRef(null)

  const callbackFunction = entries => {
    const [entry] = entries
    props.visibilityChangeCallback(entry.isIntersecting)
  }

  const options = {
    root: null,
    rootMargin: "20px",
    threshold: 1.0
  }

  useEffect(() => {
    const observer = new IntersectionObserver(callbackFunction, options)
    if (ref.current) observer.observe(ref.current)
    return () => {
      observer.disconnect()
    }
  }, [ref, options])

  return <div ref={ref}></div>
}
