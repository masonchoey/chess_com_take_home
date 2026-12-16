// Remembers which game to offer under "Continue". The game itself stays on the
// server. Storage can be blocked by the browser; the game works without it.
const KEY = 'connect4:last-game'

export function rememberGame(id: string) {
  try {
    localStorage.setItem(KEY, id)
  } catch {
    /* storage unavailable */
  }
}

export function lastGameId(): string | null {
  try {
    return localStorage.getItem(KEY)
  } catch {
    return null
  }
}
