import { createWebHistory, createRouter } from 'vue-router'

import Recieve from './pages/PageReceive.vue'
import ShowNumber from './pages/PageCurrentQueue.vue'
import Clear from './pages/PageClearQueue.vue'


const routes = [
    { path: '/', redirect: '/it05-1' },
    {path: '/it05-1', component: Recieve},
    {path: '/it05-2', component: ShowNumber},
    {path: '/it05-3', component: Clear},
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
})