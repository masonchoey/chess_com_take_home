export type Player = 'red' | 'yellow'

/** [row, column]; row 0 is the bottom row. */
export type Cell = [number, number]

export interface Game {
  id: string
  status: 'in_progress' | 'won' | 'draw'
  currentPlayer: Player | null
  winner: Player | null
  moveCount: number
  lastMove: { row: number; column: number; player: Player } | null
  winningCells: Cell[]
  board: (Player | null)[][]
}

export class ApiError extends Error {
  constructor(
    readonly code: string,
    message: string,
  ) {
    super(message)
  }
}

async function request(path: string, body?: unknown): Promise<Game> {
  let response: Response
  try {
    response = await fetch(`/api/games${path}`, {
      method: body === undefined ? 'GET' : 'POST',
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: AbortSignal.timeout(10_000),
    })
  } catch {
    throw new ApiError('UNREACHABLE', "Can't reach the game server.")
  }
  // A proxy error page is not JSON, so a failed parse also means "unreachable".
  const data = await response.json().catch(() => null)
  if (response.ok && data) return data
  throw new ApiError(
    data?.error?.code ?? 'UNREACHABLE',
    data?.error?.message ?? "Can't reach the game server.",
  )
}

export const createGame = () => request('', {})

export const fetchGame = (id: string) => request(`/${encodeURIComponent(id)}`)

/** expectedMoveCount lets the server reject a move made from an old position. */
export const playMove = (id: string, column: number, expectedMoveCount: number) =>
  request(`/${encodeURIComponent(id)}/moves`, { column, expectedMoveCount })
