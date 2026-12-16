<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ApiError, createGame, fetchGame, type Difficulty, type Player } from '../api'
import GameBoard from '../components/GameBoard.vue'
import OptionPicker from '../components/OptionPicker.vue'
import { lastGameId } from '../lastGame'

const router = useRouter()
const mode = ref<'human' | 'computer'>('human')
const difficulty = ref<Difficulty>('medium')
const humanPlayer = ref<Player>('red')

const starting = ref(false)
const error = ref('')
const unfinished = ref<string | null>(null)

// A mid-game position, for the picture.
const picture = ['.YRRRY.', '..RYR..', '..YRY..', '...Y...', '.......', '.......'].map((row) =>
  [...row].map((c): Player | null => (c === 'R' ? 'red' : c === 'Y' ? 'yellow' : null)),
)

onMounted(async () => {
  const id = lastGameId()
  if (!id) return
  const game = await fetchGame(id).catch(() => null)
  if (game?.status === 'in_progress' && game.moveCount > 0) unfinished.value = id
})

async function start() {
  starting.value = true
  error.value = ''
  try {
    const game = await createGame(
      mode.value === 'human'
        ? { mode: 'human' }
        : { mode: 'computer', difficulty: difficulty.value, humanPlayer: humanPlayer.value },
    )
    await router.push(`/g/${game.id}`)
  } catch (e) {
    error.value = `${(e as ApiError).message} Try again.`
  } finally {
    starting.value = false
  }
}
</script>

<template>
  <main class="start">
    <div class="intro">
      <h1>Connect 4</h1>
      <p class="rule">Take turns dropping discs. First to line up four wins.</p>
      <div class="actions">
        <RouterLink v-if="unfinished" class="button primary" :to="`/g/${unfinished}`">
          Continue last game
        </RouterLink>
        <OptionPicker
          v-model="mode"
          label="Opponent"
          :options="[
            { value: 'human', label: 'Two players' },
            { value: 'computer', label: 'Computer' },
          ]"
        />
        <template v-if="mode === 'computer'">
          <OptionPicker
            v-model="difficulty"
            label="Difficulty"
            :options="[
              { value: 'easy', label: 'Easy' },
              { value: 'medium', label: 'Medium' },
              { value: 'hard', label: 'Hard' },
            ]"
          />
          <!-- Red always starts, so going first means playing Red. -->
          <OptionPicker
            v-model="humanPlayer"
            label="Who goes first"
            :options="[
              { value: 'red', label: 'You first' },
              { value: 'yellow', label: 'Computer first' },
            ]"
          />
        </template>
        <button class="button" :class="{ primary: !unfinished }" :disabled="starting" @click="start">
          New game
        </button>
        <p v-if="error" class="error" role="alert">{{ error }}</p>
      </div>
    </div>
    <GameBoard class="picture" :board="picture" decorative />
  </main>
</template>

<style scoped>
.start {
  width: min(100% - 2.5rem, 1040px);
  margin: auto;
  padding-block: 2rem;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.15fr);
  gap: clamp(2rem, 6vw, 5rem);
  align-items: center;
}
h1 {
  font-size: clamp(3.5rem, 9vw, 6.5rem);
  font-weight: 800;
}
.rule {
  margin-top: 1.25rem;
  max-width: 26ch;
  font-size: 1.2rem;
  color: var(--muted);
}
.actions {
  margin-top: 2rem;
  max-width: 340px;
  display: grid;
  gap: 0.75rem;
}
.error {
  color: #ff9aa1;
}
@media (max-width: 760px) {
  .start {
    grid-template-columns: 1fr;
    gap: 1rem;
  }
  .actions {
    max-width: none;
  }
  .picture {
    max-width: 380px;
    margin-inline: auto;
  }
}
</style>
