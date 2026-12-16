<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { createGame, type ApiError, type Game, type Player } from '../api'
import GameBoard from '../components/GameBoard.vue'
import GameDisc from '../components/GameDisc.vue'
import { useGame } from '../useGame'

const props = defineProps<{ id: string }>()
const router = useRouter()
const { game, busy, notFound, failure, load, drop } = useGame(props.id)
onMounted(load)

const players: Player[] = ['red', 'yellow']
const names: Record<Player, string> = { red: 'Red', yellow: 'Yellow' }

const headline = computed(() => {
  const g = game.value
  if (!g) return ''
  if (g.winner) return `${names[g.winner]} wins`
  if (g.status === 'draw') return "It's a draw"
  return `${names[g.currentPlayer!]}'s turn`
})

// Screen readers hear the move as well as what happens next.
const announcement = computed(() => {
  const last = game.value?.lastMove
  return last
    ? `${names[last.player]} played column ${last.column + 1}. ${headline.value}.`
    : headline.value
})

const activePlayer = computed(() => (busy.value ? null : (game.value?.currentPlayer ?? null)))

const restartError = ref('')
async function playAgain() {
  restartError.value = ''
  try {
    const next: Game = await createGame()
    await router.push(`/g/${next.id}`)
  } catch (e) {
    restartError.value = (e as ApiError).message
  }
}
</script>

<template>
  <main v-if="notFound" class="message">
    <h1>Game not found</h1>
    <p>The link may be wrong, or the game may have been deleted.</p>
    <RouterLink class="button primary" to="/">Back to start</RouterLink>
  </main>

  <main v-else-if="game" class="game">
    <GameBoard
      class="table"
      :board="game.board"
      :winning-cells="game.winningCells"
      :last-move="game.lastMove"
      :move-count="game.moveCount"
      :active-player="activePlayer"
      @drop="drop"
    />

    <section class="panel" aria-label="Game status">
      <h1 :class="game.winner">{{ headline }}</h1>
      <p class="visually-hidden" role="status">{{ announcement }}</p>

      <ul class="players">
        <li
          v-for="player in players"
          :key="player"
          :class="{ active: player === (game.currentPlayer ?? game.winner) }"
        >
          <svg viewBox="-44 -44 88 88" aria-hidden="true"><GameDisc :player="player" /></svg>
          <span>{{ names[player] }}</span>
        </li>
      </ul>

      <div v-if="failure" class="failure" role="alert">
        <p>{{ failure.message }}</p>
        <button class="button" @click="failure.retry">Retry</button>
      </div>

      <div class="actions">
        <button v-if="game.status !== 'in_progress'" class="button primary" @click="playAgain">
          Play again
        </button>
        <p v-if="restartError" role="alert">{{ restartError }}</p>
        <RouterLink class="button" to="/">Menu</RouterLink>
      </div>
    </section>
  </main>

  <main v-else-if="failure" class="message">
    <h1>Couldn't load the game</h1>
    <p role="alert">{{ failure.message }}</p>
    <button class="button primary" @click="failure.retry">Retry</button>
  </main>

  <main v-else class="message" aria-busy="true"><p>Loading game…</p></main>
</template>

<style scoped>
.game {
  width: min(100% - 2rem, 1040px);
  margin: auto;
  padding-block: 1rem;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 260px;
  gap: clamp(1.5rem, 4vw, 3.5rem);
  align-items: center;
}
.table {
  /* Keep the whole board on screen: its drawing is 732 by 720. */
  max-width: calc((100dvh - 2rem) * 732 / 720);
  justify-self: end;
}
.panel {
  display: grid;
  gap: 1.5rem;
}
.panel h1 {
  font-size: 2.3rem;
  white-space: nowrap;
  font-weight: 800;
}
h1.red {
  color: var(--red);
}
h1.yellow {
  color: var(--yellow);
}

.players {
  margin: 0;
  padding: 0;
  list-style: none;
  display: grid;
  gap: 0.5rem;
}
.players li {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.6rem 0.8rem;
  border-radius: var(--radius);
  color: var(--muted);
  font-size: 1.1rem;
  font-weight: 600;
  transition: background-color 0.2s;
}
.players li.active {
  background: var(--surface);
  color: var(--text);
}
.players svg {
  width: 34px;
  flex: none;
}

.actions,
.failure {
  display: grid;
  gap: 0.75rem;
}
.failure {
  padding: 0.9rem;
  border: 1px solid var(--red);
  border-radius: var(--radius);
}

.message {
  width: min(100% - 2.5rem, 380px);
  margin: auto;
  display: grid;
  gap: 1rem;
}
.message h1 {
  font-size: 2.5rem;
}
.message p {
  color: var(--muted);
}

@media (max-width: 760px) {
  .game {
    grid-template-columns: 1fr;
    gap: 1rem;
    align-content: center;
  }
  .table {
    justify-self: center;
    max-width: calc((100dvh - 15rem) * 732 / 720);
    min-width: min(100%, 280px);
  }
  .panel {
    display: contents;
  }
  .panel h1 {
    order: -2;
    font-size: 2rem;
  }
  .players {
    order: -1;
    grid-template-columns: 1fr 1fr;
  }
  .players li {
    padding: 0.4rem 0.6rem;
  }
  .players svg {
    width: 26px;
  }
}
</style>
