<script setup lang="ts">
import type { Player } from '../api'

defineProps<{ player: Player }>()
</script>

<!-- One disc centred on 0,0 in a 100-unit cell. Each player has a symbol as
     well as a colour, so the discs can be told apart without colour. -->
<template>
  <g :class="player">
    <circle class="body" r="42" />
    <circle class="rim" r="33" />
    <circle v-if="player === 'red'" class="symbol" r="13" />
    <path v-else class="symbol" d="M0-19 5-5 19 0 5 5 0 19-5 5-19 0-5-5Z" />
  </g>
</template>

<style scoped>
.red {
  --disc: var(--red);
  --shade: #c9303f;
}
.yellow {
  --disc: var(--yellow);
  --shade: #cf8f0c;
}
.body {
  fill: var(--disc);
}
.rim,
.symbol {
  fill: none;
  stroke: var(--shade);
  stroke-width: 5;
  stroke-linejoin: round;
}
</style>
