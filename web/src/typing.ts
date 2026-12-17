/** How long searches and lookups wait after the last keystroke before they
 *  ask the server, so typing a word sends one request, not one per letter. */
export const TYPING_PAUSE = 300

/** A function that runs `fn` once typing has paused for `wait` ms. Each
 *  call restarts the wait; `cancel` drops a run still waiting, as when the
 *  box loses focus or the screen closes. */
export function afterTyping<A extends unknown[]>(fn: (...args: A) => void, wait = TYPING_PAUSE) {
  let timer: ReturnType<typeof setTimeout> | undefined
  const run = (...args: A) => {
    clearTimeout(timer)
    timer = setTimeout(() => fn(...args), wait)
  }
  return Object.assign(run, { cancel: () => clearTimeout(timer) })
}
