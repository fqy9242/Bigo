import App from './App.vue'
import { createApp } from 'vue'
import { initStore } from './store'                 // Store
import { initRouter } from './router'               // Router
import language from './locales'                    // 国际化
import '@styles/core/tailwind.css'                  // tailwind
import '@styles/index.scss'                         // 样式
import 'katex/dist/katex.min.css'
import '@utils/sys/console.ts'                      // 控制台输出内容
import { setupGlobDirectives } from './directives'
import { setupErrorHandle } from './utils/sys/error-handle'
import { normalizeDirectPaperScanEntry } from './utils/bigo/paper-scan-entry'

normalizeDirectPaperScanEntry()

document.addEventListener(
  'touchstart',
  function () {},
  { passive: false }
)

function disableImageDragging(root: ParentNode): void {
  if (root instanceof HTMLImageElement) {
    root.draggable = false
  }
  root.querySelectorAll<HTMLImageElement>('img').forEach((image) => {
    image.draggable = false
  })
}

disableImageDragging(document)
const imageDragObserver = new MutationObserver((mutations) => {
  mutations.forEach((mutation) => {
    mutation.addedNodes.forEach((node) => {
      if (node instanceof Element) disableImageDragging(node)
    })
  })
})
imageDragObserver.observe(document.documentElement, { childList: true, subtree: true })
document.addEventListener(
  'dragstart',
  (event) => {
    if (event.target instanceof Element && event.target.closest('img')) event.preventDefault()
  },
  true
)

const app = createApp(App)
initStore(app)
initRouter(app)
setupGlobDirectives(app)
setupErrorHandle(app)

app.use(language)
app.mount('#app')
