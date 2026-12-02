import { createApp } from 'vue'
import App from './App.vue'
import { buildContainer, containerKey } from './app/container'
import { createAppRouter } from './router'
import './style.css'

const container = buildContainer()
// Resume a session from the refresh cookie in the background; guarded routes wait for it
// (container.session.ready), public pages render immediately.
void container.session.restore()

createApp(App).use(createAppRouter(container.session)).provide(containerKey, container).mount('#app')
