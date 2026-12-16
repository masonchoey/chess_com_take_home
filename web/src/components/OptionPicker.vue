<script setup lang="ts" generic="T extends string">
defineProps<{ label: string; options: { value: T; label: string }[] }>()
const chosen = defineModel<T>({ required: true })
// Groups the radio buttons, so arrow keys stay within one picker.
const name = `picker-${Math.random().toString(36).slice(2)}`
</script>

<template>
  <fieldset>
    <legend class="visually-hidden">{{ label }}</legend>
    <label v-for="option in options" :key="option.value">
      <input v-model="chosen" class="visually-hidden" type="radio" :name="name" :value="option.value" />
      <span>{{ option.label }}</span>
    </label>
  </fieldset>
</template>

<style scoped>
fieldset {
  min-width: 0;
  margin: 0;
  padding: 4px;
  border: 0;
  border-radius: var(--radius);
  background: var(--surface);
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: 1fr;
}
label {
  position: relative;
}
span {
  display: grid;
  place-items: center;
  min-height: 44px;
  border-radius: calc(var(--radius) - 4px);
  color: var(--muted);
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s;
}
label:hover span {
  color: var(--text);
}
input:checked + span {
  background: var(--line);
  color: var(--text);
}
input:focus-visible + span {
  outline: 3px solid var(--text);
  outline-offset: -3px;
}
</style>
