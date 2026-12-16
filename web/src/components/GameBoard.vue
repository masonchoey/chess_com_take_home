<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Game, Player } from '../api'
import GameDisc from './GameDisc.vue'

const props = defineProps<{
  board: Game['board']
  winningCells?: Game['winningCells']
  lastMove?: Game['lastMove']
  moveCount?: number
  /** Whose disc a click would drop; null if it is not a person's turn. */
  activePlayer?: Player | null
  /** A move is being sent, so clicks are ignored for a moment. */
  busy?: boolean
  /** Draws the board only, without column buttons. */
  decorative?: boolean
}>()
const emit = defineEmits<{ drop: [column: number] }>()

const ROWS = 6
const COLS = 7
// Drawing units: a cell is 100 square, with one extra row above the board
// where the next disc waits.
const centreX = (column: number) => column * 100 + 50
const centreY = (row: number) => (ROWS - 1 - row) * 100 + 50
const WAITING_Y = -54

const hole = (column: number, row: number) =>
  `M${centreX(column) - 39} ${centreY(row)}a39 39 0 1 0 78 0a39 39 0 1 0-78 0Z`
const holes = Array.from({ length: ROWS * COLS }, (_, i) => hole(i % COLS, Math.floor(i / COLS)))
const facePath = `M14-14H686a28 28 0 0 1 28 28V586a28 28 0 0 1-28 28H14a28 28 0 0 1-28-28V14a28 28 0 0 1 28-28Z${holes.join('')}`

const winning = computed(() => new Set((props.winningCells ?? []).map(String)))

const discs = computed(() =>
  props.board.flatMap((cells, row) =>
    cells.flatMap((player, column) => (player ? [{ row, column, player, key: `${row},${column}` }] : [])),
  ),
)

// Only a disc that arrives while the board is on screen falls into place.
// Discs that were already there after a refresh just appear.
const falling = ref<string | null>(null)
watch(
  () => props.moveCount ?? 0,
  (count, previous) => {
    const last = props.lastMove
    falling.value = last && count > previous ? `${last.row},${last.column}` : null
  },
)

const aimed = ref<number | null>(null)
const heights = computed(() =>
  Array.from({ length: COLS }, (_, column) => props.board.filter((row) => row[column]).length),
)
const isOpen = (column: number) => !!props.activePlayer && heights.value[column] < ROWS
const canDrop = (column: number) => isOpen(column) && !props.busy

// Clicking a column moves focus there, which blurs the column clicked before
// it. That must not clear the aim at the column under the pointer.
function stopAiming(column: number) {
  if (aimed.value === column) aimed.value = null
}

// A hint only: the server decides where the disc really lands. It stays up
// while a move is sent, so it does not flicker on every click.
const preview = computed(() =>
  aimed.value !== null && isOpen(aimed.value)
    ? { column: aimed.value, row: heights.value[aimed.value], player: props.activePlayer! }
    : null,
)

function columnLabel(column: number) {
  const contents = props.board.flatMap((row) => row[column] ?? [])
  const state = contents.length === ROWS ? 'full' : contents.length ? 'from the bottom' : 'empty'
  return `Column ${column + 1}, ${state}${contents.length ? `: ${contents.join(', ')}` : ''}`
}

const buttons = ref<HTMLButtonElement[]>([])
function moveFocus(from: number, step: number) {
  buttons.value[(from + step + COLS) % COLS]?.focus()
}
</script>

<template>
  <div class="board">
    <svg viewBox="-16 -104 732 720" aria-hidden="true">
      <rect class="back" x="0" y="0" width="700" height="600" />

      <g v-if="preview" :transform="`translate(${centreX(preview.column)} ${WAITING_Y})`">
        <GameDisc :player="preview.player" />
      </g>

      <g
        v-for="disc in discs"
        :key="disc.key"
        :transform="`translate(${centreX(disc.column)} ${centreY(disc.row)})`"
      >
        <g
          class="disc"
          :class="{
            falling: falling === disc.key,
            dimmed: winning.size > 0 && !winning.has(disc.key),
          }"
          :style="{
            '--fall': `${WAITING_Y - centreY(disc.row)}px`,
            '--fall-time': `${0.25 + (ROWS - disc.row) * 0.05}s`,
          }"
        >
          <GameDisc :player="disc.player" />
        </g>
      </g>

      <path class="face" :d="facePath" fill-rule="evenodd" />

      <circle
        v-if="preview"
        class="landing"
        :class="preview.player"
        :cx="centreX(preview.column)"
        :cy="centreY(preview.row)"
        r="36"
      />
      <circle
        v-for="[row, column] in winningCells"
        :key="`${row},${column}`"
        class="win"
        :cx="centreX(column)"
        :cy="centreY(row)"
        r="42"
      />
    </svg>

    <div v-if="!decorative" class="columns" role="group" aria-label="Board columns">
      <!-- aria-disabled rather than disabled, so keyboard focus stays put
           while a move is being sent. -->
      <button
        v-for="(_, column) in COLS"
        :key="column"
        ref="buttons"
        type="button"
        :aria-label="columnLabel(column)"
        :aria-disabled="!canDrop(column)"
        :class="{ open: isOpen(column) }"
        @click="canDrop(column) && emit('drop', column)"
        @pointerenter="$event.pointerType === 'mouse' && (aimed = column)"
        @pointerleave="stopAiming(column)"
        @focus="aimed = ($event.target as HTMLElement).matches(':focus-visible') ? column : aimed"
        @blur="stopAiming(column)"
        @keydown.left.prevent="moveFocus(column, -1)"
        @keydown.right.prevent="moveFocus(column, 1)"
      />
    </div>
  </div>
</template>

<style scoped>
.board {
  position: relative;
  width: 100%;
}
svg {
  display: block;
  width: 100%;
}
.back {
  fill: #0f0c1f;
}
.face {
  fill: var(--board);
  stroke: var(--board-edge);
  stroke-width: 3;
}

.disc {
  transition: opacity 0.3s 0.45s;
}
.dimmed {
  opacity: 0.3;
}
.falling {
  animation: fall var(--fall-time) both;
}
@keyframes fall {
  0% {
    transform: translateY(var(--fall));
    animation-timing-function: cubic-bezier(0.5, 0, 0.9, 0.6);
  }
  72% {
    transform: none;
    animation-timing-function: ease-out;
  }
  86% {
    transform: translateY(calc(var(--fall) * 0.05));
    animation-timing-function: ease-in;
  }
  100% {
    transform: none;
  }
}

.landing {
  fill: none;
  stroke-width: 5;
  stroke-dasharray: 12 10;
}
.landing.red {
  stroke: var(--red);
}
.landing.yellow {
  stroke: var(--yellow);
}
.win {
  fill: none;
  stroke: var(--text);
  stroke-width: 7;
  animation: appear 0.3s 0.5s both;
}
@keyframes appear {
  from {
    opacity: 0;
  }
}

.columns {
  position: absolute;
  inset: 0 2.186%; /* the board's 16-unit frame, out of 732 */
  display: grid;
  grid-template-columns: repeat(7, 1fr);
}
.columns button {
  padding: 0;
  border: 0;
  border-radius: 12px;
  background: none;
  cursor: default;
  touch-action: manipulation;
  -webkit-tap-highlight-color: transparent;
}
.columns button.open {
  cursor: pointer;
}
.columns button:focus-visible {
  outline-offset: -3px;
}
</style>
