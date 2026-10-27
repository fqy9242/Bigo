import assert from 'node:assert/strict'
import { createServer } from 'node:http'
import { createRequire } from 'node:module'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'vite'

const projectRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const requests: Record<string, number> = {}
const timers = new Set<ReturnType<typeof setTimeout>>()
const notifications: string[] = []
const delayMs = 16000
const gradingResult = { correct: true, aiScore: 90, aiFeedback: '本地模拟判分成功' }

// Exercise the real API and HTTP client without calling a paid AI service or opening a browser.
const server = createServer(async (request, response) => {
  const url = request.url || ''
  requests[url] = (requests[url] || 0) + 1
  const chunks: Buffer[] = []
  for await (const chunk of request) chunks.push(Buffer.from(chunk))
  const body = chunks.length ? JSON.parse(Buffer.concat(chunks).toString()) : undefined
  response.setHeader('Content-Type', 'application/json')

  const respond = (data: unknown, code = 200, message = '') => {
    if (!response.destroyed) response.end(JSON.stringify({ code, message, data }))
  }

  if (url.endsWith('/1159/submit')) {
    assert.equal(request.method, 'POST')
    assert.deepEqual(body, { userAnswer: '本地模拟大题作答', durationSeconds: 42 })
    const timer = setTimeout(() => {
      timers.delete(timer)
      respond(gradingResult)
    }, delayMs)
    timers.add(timer)
  } else if (url === '/api/v1/user/home/stats') {
    const timer = setTimeout(() => {
      timers.delete(timer)
      respond({})
    }, delayMs)
    timers.add(timer)
  } else if (url.endsWith('/1160/submit')) {
    assert.deepEqual(body, { selectedOption: 'A' })
    respond({ correct: true, selectedOption: 'A' })
  } else if (url.endsWith('/1161/submit')) {
    respond(null, 500, 'AI 服务暂时不可用')
  } else if (url.endsWith('/1162/submit')) {
    assert.deepEqual(body, {
      gradingMethod: 'manual',
      manualCorrect: false,
      userAnswer: '纸上作答'
    })
    respond({ correct: false, gradingMethod: 'manual', record: { id: 8, gradingMethod: 'manual' } })
  } else {
    response.statusCode = 404
    respond(null, 404, 'Unexpected test request')
  }
})

await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
const address = server.address()
assert.ok(address && typeof address !== 'string')

Object.assign(globalThis, {
  ElMessage: {
    error: (message: string) => notifications.push(message),
    success: () => undefined
  }
})

try {
  const compiled = await build({
    root: projectRoot,
    configFile: false,
    envFile: false,
    logLevel: 'silent',
    resolve: {
      alias: {
        '@/store/modules/user': 'virtual:practice-submit-user',
        '@/locales': 'virtual:practice-submit-locales',
        '@': path.join(projectRoot, 'src')
      }
    },
    define: {
      'import.meta.env.VITE_API_URL': JSON.stringify(`http://127.0.0.1:${address.port}/api/v1`),
      'import.meta.env.VITE_WITH_CREDENTIALS': JSON.stringify('false')
    },
    plugins: [
      {
        name: 'practice-submit-test-environment',
        resolveId(id) {
          if (id.startsWith('virtual:practice-submit-')) return `\0${id}`
        },
        load(id) {
          if (id === '\0virtual:practice-submit-test') {
            return `
              export { fetchSubmitQuestion, fetchHomeStats } from '@/api/bigo'
              export { handleError } from '@/utils/http/error'
            `
          }
          if (id === '\0virtual:practice-submit-user') {
            return 'export const useUserStore = () => ({ accessToken: "", info: {}, logOut() {} })'
          }
          if (id === '\0virtual:practice-submit-locales') return 'export const $t = (key) => key'
        }
      }
    ],
    build: {
      ssr: true,
      write: false,
      minify: false,
      rollupOptions: {
        input: 'virtual:practice-submit-test',
        external: ['axios'],
        output: { format: 'cjs', inlineDynamicImports: true }
      }
    }
  })
  assert.ok(!Array.isArray(compiled) && 'output' in compiled)
  const entry = compiled.output.find((item) => item.type === 'chunk' && item.isEntry)
  assert.ok(entry && entry.type === 'chunk')
  const runtimeModule = { exports: {} as Record<string, (...args: any[]) => any> }
  new Function('require', 'module', 'exports', entry.code)(
    createRequire(import.meta.url),
    runtimeModule,
    runtimeModule.exports
  )
  const api = runtimeModule.exports

  const startedAt = performance.now()
  const [result] = await Promise.all([
    api.fetchSubmitQuestion(6, 1159, {
      userAnswer: '本地模拟大题作答',
      durationSeconds: 42
    }),
    assert.rejects(api.fetchHomeStats(), { code: 408 })
  ])
  assert.deepEqual(result, gradingResult, '大题判分必须能收到超过默认 15 秒才返回的结果')
  assert.ok(performance.now() - startedAt >= delayMs)
  assert.equal(requests['/api/v1/banks/6/questions/1159/submit'], 1)
  assert.equal(requests['/api/v1/user/home/stats'], 1)

  assert.deepEqual(await api.fetchSubmitQuestion(6, 1160, { selectedOption: 'A' }), {
    correct: true,
    selectedOption: 'A'
  })
  const manual = await api.fetchSubmitQuestion(6, 1162, {
    gradingMethod: 'manual',
    manualCorrect: false,
    userAnswer: '纸上作答'
  })
  assert.equal(manual.correct, false)
  assert.equal(manual.record.gradingMethod, 'manual')
  assert.equal(requests['/api/v1/banks/6/questions/1162/submit'], 1)
  await assert.rejects(api.fetchSubmitQuestion(6, 1161, { userAnswer: '失败测试' }), {
    message: 'AI 服务暂时不可用'
  })
  assert.equal(
    requests['/api/v1/banks/6/questions/1161/submit'],
    1,
    '失败的 AI 判分不得自动重复请求'
  )
  assert.deepEqual(notifications, ['httpMsg.requestTimeout', 'AI 服务暂时不可用'])

  const timeoutMessage = 'AI 判分等待超时，作答已保留，请稍后重试，勿连续重复提交。'
  for (const code of ['ECONNABORTED', 'ETIMEDOUT']) {
    assert.throws(
      () => api.handleError({ code, config: { timeoutErrorMessage: timeoutMessage } }),
      { code: 408, message: timeoutMessage },
      '判分超时必须保留该请求的专用提示'
    )
  }
  console.log('Bigo practice submission HTTP regression tests passed (16-second AI response)')
} finally {
  for (const timer of timers) clearTimeout(timer)
  server.closeAllConnections()
  await new Promise<void>((resolve, reject) =>
    server.close((error) => (error ? reject(error) : resolve()))
  )
  Reflect.deleteProperty(globalThis, 'ElMessage')
}
