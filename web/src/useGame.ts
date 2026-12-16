import { ref, shallowRef } from 'vue'
import { ApiError, fetchGame, isComputersTurn, playComputerMove, playMove, type Game } from './api'
import { rememberGame } from './lastGame'

// The computer usually answers in a few milliseconds. Waiting this long lets
// the person's disc land before the computer's disc drops.
const COMPUTER_PAUSE_MS = 600

/** Holds one game as the server last described it, and sends moves. */
export function useGame(id: string) {
  const game = shallowRef<Game | null>(null)
  const busy = ref(false)
  const notFound = ref(false)
  const failure = shallowRef<{ message: string; retry: () => void } | null>(null)

  async function run(action: () => Promise<Game>) {
    if (busy.value) return
    busy.value = true
    failure.value = null
    let retry = action
    try {
      game.value = await action()
      rememberGame(id)
      if (isComputersTurn(game.value)) {
        // The person's move is saved by now, so a retry must not repeat it.
        // Loading the game is enough: that leads back here if it is still the
        // computer's turn.
        retry = () => fetchGame(id)
        game.value = await computerMove(game.value)
      }
    } catch (error) {
      const { code, message } = error as ApiError
      if (code === 'GAME_NOT_FOUND') notFound.value = true
      else failure.value = { message, retry: () => run(retry) }
    } finally {
      busy.value = false
    }
  }

  async function computerMove(current: Game) {
    const pause = new Promise((resolve) => setTimeout(resolve, COMPUTER_PAUSE_MS))
    const next = await latestIfStale(playComputerMove(id, current.moveCount))
    await pause
    return next
  }

  /** Another tab moved, or a retried move had already gone through. Either way
   *  the server's position is the right one to show. */
  function latestIfStale(move: Promise<Game>) {
    return move.catch((error) => {
      if (error instanceof ApiError && error.code === 'STALE_STATE') return fetchGame(id)
      throw error
    })
  }

  const load = () => run(() => fetchGame(id))

  function drop(column: number) {
    const current = game.value
    if (!current || current.status !== 'in_progress') return
    return run(() => latestIfStale(playMove(id, column, current.moveCount)))
  }

  return { game, busy, notFound, failure, load, drop }
}
