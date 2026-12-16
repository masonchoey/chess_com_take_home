import { ref, shallowRef } from 'vue'
import { ApiError, fetchGame, playMove, type Game } from './api'
import { rememberGame } from './lastGame'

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
    try {
      game.value = await action()
      rememberGame(id)
    } catch (error) {
      const { code, message } = error as ApiError
      if (code === 'GAME_NOT_FOUND') notFound.value = true
      else failure.value = { message, retry: () => run(action) }
    } finally {
      busy.value = false
    }
  }

  const load = () => run(() => fetchGame(id))

  function drop(column: number) {
    const current = game.value
    if (!current || current.status !== 'in_progress') return
    return run(async () => {
      try {
        return await playMove(id, column, current.moveCount)
      } catch (error) {
        // Another tab moved, or a retried move had already gone through.
        // Either way the server's position is the right one to show.
        if (error instanceof ApiError && error.code === 'STALE_STATE') return fetchGame(id)
        throw error
      }
    })
  }

  return { game, busy, notFound, failure, load, drop }
}
