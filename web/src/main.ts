import '@fontsource-variable/bricolage-grotesque/wght.css'
import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import './styles.css'
import GameView from './views/GameView.vue'
import StartView from './views/StartView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: StartView },
    { path: '/g/:id', component: GameView, props: true },
    { path: '/:rest(.*)', redirect: '/' },
  ],
})

createApp(App).use(router).mount('#app')
