import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const projectRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const apiSource = fs.readFileSync(path.join(projectRoot, 'src/api/bigo.ts'), 'utf8')
const viewSource = fs.readFileSync(
  path.join(projectRoot, 'src/views/bigo/admin/ai-settings.vue'),
  'utf8'
)

const testRequest = apiSource.match(
  /export function fetchTestAIProfile[\s\S]*?request\.post[\s\S]*?\r?\n\s*}\)\r?\n}/
)?.[0]

assert.ok(testRequest, '必须保留 AI 配置测试请求')
assert.match(testRequest, /timeout:\s*(?:3[5-9]|[4-9]\d)\d{3}/, '前端必须等待后端测试完成')
assert.match(testRequest, /showErrorMessage:\s*false/, '测试错误应在弹窗中完整展示')
assert.match(viewSource, /responsePreview/, '弹窗必须显示模型实际返回内容')

console.log('Bigo AI settings connection test UI tests passed')
