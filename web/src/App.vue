<template>
  <!-- The key gives each game a fresh view, e.g. after "Play again". -->
  <RouterView v-slot="{ Component, route }">
    <component :is="Component" :key="route.path" />
  </RouterView>
</template>
