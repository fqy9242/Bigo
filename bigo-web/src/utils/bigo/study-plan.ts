import { beijingDate } from './home-countdown'
export type StudyDoc = Api.Bigo.StudyDocument
export type StudyNode = Api.Bigo.StudyNode
export type MindImage = Api.Bigo.StudyNodeImage
export const STUDY_DAY = 86400000
export const studyToday = () => beijingDate(new Date())
export function studyDay(value: string): number | undefined {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value || '')
  if (!m || +m[1] < 1900) return undefined
  const n = Date.UTC(+m[1], +m[2] - 1, +m[3]),
    d = new Date(n)
  return d.getUTCFullYear() === +m[1] && d.getUTCMonth() === +m[2] - 1 && d.getUTCDate() === +m[3]
    ? n
    : undefined
}
export const addStudyDays = (date: string, days: number) => {
  const value = studyDay(date)
  return value === undefined
    ? ''
    : new Date(value + Math.round(days) * STUDY_DAY).toISOString().slice(0, 10)
}
export const studyID = () =>
  globalThis.crypto?.randomUUID?.() ||
  `n-${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`
export const cloneStudyDoc = (doc: StudyDoc): StudyDoc => JSON.parse(JSON.stringify(doc))
export function makeStudyNode(
  title: string,
  parentId = '',
  kind: StudyNode['kind'] = 'topic'
): StudyNode {
  return {
    id: studyID(),
    parentId,
    title,
    kind,
    status: 'pending',
    progress: 0,
    startDate: '',
    endDate: '',
    estimateMinutes: 0,
    notes: '',
    priority: 'medium',
    collapsed: false,
    dependsOn: [],
    color: '',
    side: 'auto',
    link: ''
  }
}
export function newStudyDocument(title: string, kind: StudyDoc['kind']): StudyDoc {
  const root = makeStudyNode(title)
  return {
    version: 1,
    title,
    kind,
    startDate: '',
    endDate: '',
    dailyMinutes: 240,
    rootId: root.id,
    nodes: [root]
  }
}
export function studyChildren(doc: StudyDoc, id: string): StudyNode[] {
  return doc.nodes.filter((node) => node.parentId === id)
}
export function studyBranch(doc: StudyDoc, id: string): Set<string> {
  const children = new Map<string, string[]>()
  for (const node of doc.nodes) {
    const list = children.get(node.parentId) || []
    list.push(node.id)
    children.set(node.parentId, list)
  }
  const result = new Set<string>(),
    pending = [id]
  while (pending.length) {
    const current = pending.pop()!
    if (result.has(current)) continue
    result.add(current)
    pending.push(...(children.get(current) || []))
  }
  return result
}
export function studyRows(
  doc: StudyDoc,
  includeCollapsed = false
): Array<{ node: StudyNode; depth: number }> {
  const result: Array<{ node: StudyNode; depth: number }> = [],
    seen = new Set<string>()
  const visit = (id: string, depth: number) => {
    if (seen.has(id) || depth > 32) return
    seen.add(id)
    const node = doc.nodes.find((n) => n.id === id)
    if (!node) return
    result.push({ node, depth })
    if (!node.collapsed || includeCollapsed)
      for (const child of studyChildren(doc, id)) visit(child.id, depth + 1)
  }
  visit(doc.rootId, 0)
  return result
}
export function validateStudyDocument(doc: StudyDoc): string {
  if (
    !doc ||
    doc.version !== 1 ||
    !['plan', 'mindmap', 'review'].includes(doc.kind) ||
    typeof doc.title !== 'string' ||
    !doc.title.trim() ||
    Array.from(doc.title).length > 120 ||
    !Array.isArray(doc.nodes) ||
    !doc.nodes.length ||
    doc.nodes.length > 1000
  )
    return '规划格式错误或主题数量超过1000'
  const ids = new Map<string, StudyNode>()
  if (doc.kind === 'review' && (!doc.startDate || doc.startDate !== doc.endDate))
    return '请选择复盘日期'
  const hasChildren = new Set(doc.nodes.map((node) => node?.parentId))
  let totalNotes = 0
  if (!Number.isInteger(doc.dailyMinutes) || doc.dailyMinutes < 0 || doc.dailyMinutes > 1440)
    return '每日可用时间应为0—1440分钟'
  for (const n of doc.nodes) {
    if (
      !n ||
      typeof n.id !== 'string' ||
      !/^[A-Za-z0-9_-]{1,64}$/.test(n.id) ||
      ids.has(n.id) ||
      typeof n.title !== 'string' ||
      !n.title.trim() ||
      Array.from(n.title).length > 140
    )
      return '主题名称或标识错误'
    ids.set(n.id, n)
    if (doc.kind === 'review' && n.kind !== 'topic') return '复盘只记录知识主题，不设置任务状态'
    if (
      !['topic', 'task', 'milestone'].includes(n.kind) ||
      !['pending', 'doing', 'done', 'paused'].includes(n.status)
    )
      return '主题类型或状态错误'
    if (!Array.isArray(n.dependsOn) || n.dependsOn.length > 20) return '前置任务格式错误'
    if (
      !['low', 'medium', 'high'].includes(n.priority) ||
      !['auto', 'left', 'right'].includes(n.side)
    )
      return '优先级或分支方向错误'
    if (
      !Number.isInteger(n.progress) ||
      n.progress < 0 ||
      n.progress > 100 ||
      !Number.isInteger(n.estimateMinutes) ||
      n.estimateMinutes < 0 ||
      n.estimateMinutes > 60000
    )
      return '进度或预估时间超出范围'
    if (typeof n.notes !== 'string') return '备注格式错误'
    totalNotes += Array.from(n.notes).length
    if (Array.from(n.notes).length > 12000 || totalNotes > 200000) return '主题备注过长，请拆分文档'
    if (n.color && !/^#[0-9a-fA-F]{6}$/.test(n.color)) return '主题颜色格式错误'
    if (n.image !== undefined && !safeMindImage(n.image)) return '节点图片地址或显示尺寸不正确'
    if (
      [n.offsetX, n.offsetY].some(
        (value) => value !== undefined && (!Number.isInteger(value) || Math.abs(value) > 20000)
      )
    )
      return '导图位置超出范围，请使用自动布局或拖动画布'
    if (typeof n.link !== 'string' || (n.link && !safeStudyLink(n.link)))
      return '关联资料须为站内路径或HTTP(S)链接'
    if (
      (n.startDate || n.endDate) &&
      (studyDay(n.startDate) === undefined ||
        studyDay(n.endDate) === undefined ||
        n.endDate < n.startDate)
    )
      return '开始和结束日期不正确'
    if (n.kind === 'milestone' && n.startDate !== n.endDate) return '里程碑日期须一致'
  }
  if (!ids.has(doc.rootId) || ids.get(doc.rootId)!.parentId) return '中心主题不存在'
  for (const n of doc.nodes) {
    let id = n.id
    const seen = new Set<string>()
    for (let depth = 0; ; depth++) {
      if (depth > 32 || seen.has(id) || !ids.has(id)) return '主题层级循环、过深或上级不存在'
      seen.add(id)
      if (id === doc.rootId) break
      id = ids.get(id)!.parentId
    }
    if (n.dependsOn.some((id) => !ids.has(id) || id === n.id || ids.get(id)!.kind === 'topic'))
      return '前置任务不存在'
    if (
      n.dependsOn.length &&
      (n.kind === 'topic' || hasChildren.has(n.id) || n.dependsOn.some((id) => hasChildren.has(id)))
    )
      return '前置关联仅支持没有子主题的任务，请先拆分阶段与任务'
  }
  const colors = new Map<string, number>()
  const visit = (id: string): boolean => {
    if (colors.get(id) === 1) return false
    if (colors.get(id) === 2) return true
    colors.set(id, 1)
    for (const dep of ids.get(id)!.dependsOn) if (!visit(dep)) return false
    colors.set(id, 2)
    return true
  }
  if (doc.nodes.some((n) => !visit(n.id))) return '任务依赖存在循环'
  if (
    (doc.startDate || doc.endDate) &&
    (studyDay(doc.startDate) === undefined ||
      studyDay(doc.endDate) === undefined ||
      doc.endDate < doc.startDate)
  )
    return '规划日期范围错误'
  const dates = [doc.startDate, doc.endDate, ...doc.nodes.flatMap((n) => [n.startDate, n.endDate])]
    .map(studyDay)
    .filter((v): v is number => v !== undefined)
  if (dates.length && Math.max(...dates) - Math.min(...dates) > 3660 * STUDY_DAY)
    return '规划日期跨度最多10年'
  return ''
}
export function safeStudyLink(value: string): boolean {
  if (!value || value.length > 1000 || /[\\\r\n\t]/.test(value)) return false
  if (/^\/(?!\/)/.test(value)) return true
  try {
    const url = new URL(value)
    return (
      ['https:', 'http:'].includes(url.protocol) && !!url.hostname && !url.username && !url.password
    )
  } catch {
    return false
  }
}
export function safeMindImage(image: MindImage | undefined): boolean {
  return (
    !!image &&
    typeof image.url === 'string' &&
    safeStudyLink(image.url) &&
    Number.isInteger(image.width) &&
    image.width >= 32 &&
    image.width <= 640 &&
    Number.isInteger(image.height) &&
    image.height >= 24 &&
    image.height <= 800
  )
}
export function patchStudyNode(doc: StudyDoc, id: string, patch: Partial<StudyNode>): StudyDoc {
  const next = cloneStudyDoc(doc),
    node = next.nodes.find((n) => n.id === id)
  if (!node) return next
  Object.assign(node, patch, { id: node.id, parentId: node.parentId })
  node.title = node.title.trim() || '未命名主题'
  if (patch.status === 'done') node.progress = 100
  else if (patch.status === 'pending') node.progress = 0
  else if (patch.progress !== undefined) {
    if (patch.progress === 100) node.status = 'done'
    else if (node.status === 'done') node.status = patch.progress > 0 ? 'doing' : 'pending'
  }
  if (node.kind === 'milestone') node.endDate = node.startDate
  if (id === next.rootId) next.title = node.title
  return next
}
export function addStudyNode(
  doc: StudyDoc,
  selected: string,
  sibling = false
): { document: StudyDoc; id: string } {
  if (doc.nodes.length >= 1000) throw new Error('每份文档最多1000个主题')
  const next = cloneStudyDoc(doc),
    source = next.nodes.find((n) => n.id === selected) || next.nodes[0]
  const node = makeStudyNode('新主题', sibling && source.parentId ? source.parentId : source.id)
  source.collapsed = false
  const index = sibling ? next.nodes.findIndex((n) => n.id === source.id) + 1 : next.nodes.length
  next.nodes.splice(index, 0, node)
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  return { document: next, id: node.id }
}
export function reparentStudyNode(doc: StudyDoc, id: string, parentId: string): StudyDoc {
  if (
    id === doc.rootId ||
    studyBranch(doc, id).has(parentId) ||
    !doc.nodes.some((n) => n.id === parentId)
  )
    throw new Error('不能移动到自身或子主题下')
  const next = cloneStudyDoc(doc),
    node = next.nodes.find((n) => n.id === id)
  if (!node) return next
  node.parentId = parentId
  delete node.offsetX
  delete node.offsetY
  next.nodes = next.nodes.filter((n) => n.id !== id)
  next.nodes.push(node)
  next.nodes.find((n) => n.id === parentId)!.collapsed = false
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  return next
}
export function deleteStudyBranch(doc: StudyDoc, id: string): StudyDoc {
  if (id === doc.rootId) throw new Error('不能删除中心主题，请删除整份规划')
  const next = cloneStudyDoc(doc),
    ids = studyBranch(next, id)
  next.nodes = next.nodes
    .filter((n) => !ids.has(n.id))
    .map((n) => ({ ...n, dependsOn: n.dependsOn.filter((d) => !ids.has(d)) }))
  return next
}
export function studyRange(doc: StudyDoc, id: string): { start: string; end: string } | undefined {
  const ids = studyBranch(doc, id),
    starts: string[] = [],
    ends: string[] = []
  for (const n of doc.nodes)
    if (ids.has(n.id) && n.startDate && n.endDate) {
      starts.push(n.startDate)
      ends.push(n.endDate)
    }
  return starts.length ? { start: starts.sort()[0], end: ends.sort().at(-1)! } : undefined
}
export function shiftStudyBranch(doc: StudyDoc, id: string, days: number): StudyDoc {
  const next = cloneStudyDoc(doc),
    ids = studyBranch(next, id)
  for (const n of next.nodes)
    if (ids.has(n.id) && n.startDate && n.endDate) {
      n.startDate = addStudyDays(n.startDate, days)
      n.endDate = addStudyDays(n.endDate, days)
    }
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  return next
}
export function resizeStudyTask(doc: StudyDoc, id: string, start: string, end: string): StudyDoc {
  if (studyChildren(doc, id).length) throw new Error('阶段范围由子任务汇总，可拖动整个阶段移动')
  const next = patchStudyNode(doc, id, { startDate: start, endDate: end })
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  return next
}
export function studyProgress(doc: StudyDoc) {
  const tasks = doc.nodes.filter((n) => n.kind !== 'topic'),
    weight = tasks.reduce((s, n) => s + Math.max(1, n.estimateMinutes), 0)
  return {
    tasks: tasks.length,
    done: tasks.filter((n) => n.status === 'done').length,
    percent: weight
      ? Math.floor(
          tasks.reduce((s, n) => s + n.progress * Math.max(1, n.estimateMinutes), 0) / weight
        )
      : 0
  }
}
export function studyWarnings(doc: StudyDoc, today = studyToday()): string[] {
  const warnings: string[] = [],
    byId = new Map(doc.nodes.map((n) => [n.id, n]))
  const overdue = doc.nodes.filter(
    (n) =>
      n.kind !== 'topic' && n.endDate && n.endDate < today && !['done', 'paused'].includes(n.status)
  )
  if (overdue.length) warnings.push(`${overdue.length} 项任务已逾期`)
  const outside = doc.nodes.filter(
    (n) =>
      n.startDate &&
      ((doc.startDate && n.startDate < doc.startDate) || (doc.endDate && n.endDate > doc.endDate))
  )
  if (outside.length) warnings.push(`${outside.length} 项安排超出目标日期范围`)
  const dependency = doc.nodes.filter(
    (n) =>
      n.startDate &&
      n.dependsOn.some((id) => {
        const prior = byId.get(id)
        return prior?.endDate && n.startDate <= prior.endDate
      })
  )
  if (dependency.length) warnings.push(`${dependency.length} 项任务与前置日期冲突，可顺延后续任务`)
  if (doc.dailyMinutes > 0) {
    const loads = new Map<number, number>()
    for (const n of doc.nodes)
      if (
        n.kind !== 'topic' &&
        n.status !== 'paused' &&
        n.startDate &&
        n.endDate &&
        n.estimateMinutes > 0
      ) {
        const start = studyDay(n.startDate)!,
          end = studyDay(n.endDate)! + STUDY_DAY
        const minutes = n.estimateMinutes / ((end - start) / STUDY_DAY)
        loads.set(start, (loads.get(start) || 0) + minutes)
        loads.set(end, (loads.get(end) || 0) - minutes)
      }
    const dates = [...loads.keys()].sort((a, b) => a - b)
    let minutes = 0,
      overloaded = 0
    for (let i = 0; i < dates.length - 1; i++) {
      minutes += loads.get(dates[i]) || 0
      if (minutes > doc.dailyMinutes + 1)
        overloaded += Math.round((dates[i + 1] - dates[i]) / STUDY_DAY)
    }
    if (overloaded) warnings.push(`${overloaded} 天的均摊预估超过每日可用时间`)
  }
  return warnings
}
export function repairStudyDependencies(doc: StudyDoc): StudyDoc {
  let next = cloneStudyDoc(doc)
  const visited = new Set<string>()
  const move = (id: string) => {
    if (visited.has(id)) return
    visited.add(id)
    for (const dep of next.nodes.find((n) => n.id === id)!.dependsOn) move(dep)
    const node = next.nodes.find((n) => n.id === id)!
    if (!node.startDate) return
    const earliest = node.dependsOn
      .map((d) => next.nodes.find((n) => n.id === d)?.endDate)
      .filter((d): d is string => !!d)
      .sort()
      .at(-1)
    if (earliest && node.startDate <= earliest)
      next = shiftStudyBranch(
        next,
        id,
        Math.round((studyDay(addStudyDays(earliest, 1))! - studyDay(node.startDate)!) / STUDY_DAY)
      )
  }
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  for (const n of next.nodes) move(n.id)
  return next
}

export function createExamTemplate(
  title: string,
  start: string,
  end: string,
  goals: string[],
  dailyMinutes = 0
): StudyDoc {
  const doc = newStudyDocument(title, 'plan')
  Object.assign(doc, { startDate: start, endDate: end, dailyMinutes })
  if (
    (start || end) &&
    (studyDay(start) === undefined || studyDay(end) === undefined || end < start)
  )
    throw new Error('请选择有效的目标日期')
  const first = start || studyToday()
  const monday = addStudyDays(first, -((new Date(studyDay(first)!).getUTCDay() + 6) % 7))
  const last = addStudyDays(monday, 6)
  for (const title of [...new Set(goals.map((value) => value.trim()).filter(Boolean))]) {
    const task = makeStudyNode(title, doc.rootId, 'task')
    task.startDate = first
    task.endDate = end && end < last ? end : last
    doc.nodes.push(task)
  }
  const error = validateStudyDocument(doc)
  if (error) throw new Error(error)
  return doc
}

export interface MindPosition {
  node: StudyNode
  x: number
  y: number
  width: number
  height: number
  side: number
}
export interface MindLayout {
  positions: MindPosition[]
  edges: Array<{ from: string; to: string; path: string }>
  width: number
  height: number
}
export function resetMindmapOffsets(doc: StudyDoc): StudyDoc {
  const next = cloneStudyDoc(doc)
  for (const node of next.nodes) {
    delete node.offsetX
    delete node.offsetY
  }
  return next
}
function mindmapEdges(positions: MindPosition[]): MindLayout['edges'] {
  const byId = new Map(positions.map((p) => [p.node.id, p])),
    edges: MindLayout['edges'] = []
  for (const p of positions) {
    const parent = byId.get(p.node.parentId)
    if (!parent) continue
    const right = p.x + p.width / 2 >= parent.x + parent.width / 2
    const x1 = right ? parent.x + parent.width : parent.x,
      x2 = right ? p.x : p.x + p.width
    const y1 = parent.y + parent.height / 2,
      y2 = p.y + p.height / 2
    edges.push({
      from: parent.node.id,
      to: p.node.id,
      path: `M ${x1} ${y1} C ${(x1 + x2) / 2} ${y1}, ${(x1 + x2) / 2} ${y2}, ${x2} ${y2}`
    })
  }
  return edges
}
export function translateMindmapBranch(
  layout: MindLayout,
  branch: Set<string>,
  dx: number,
  dy: number
): MindLayout {
  const positions = layout.positions.map((p) =>
    branch.has(p.node.id) ? { ...p, x: p.x + dx, y: p.y + dy } : p
  )
  return {
    positions,
    edges: mindmapEdges(positions),
    width: Math.max(layout.width, ...positions.map((p) => p.x + p.width + 40)),
    height: Math.max(layout.height, ...positions.map((p) => p.y + p.height + 40))
  }
}
const mindCharSize = (char: string) => (/[MW@#%&]/.test(char) ? 1 : /[ -~]/.test(char) ? 0.58 : 1)
export function mindTitleLines(title: string, capacity = 12): string[] {
  const lines: string[] = []
  let line = '',
    width = 0
  for (const char of Array.from(title)) {
    const size = mindCharSize(char)
    if (char === '\n' || width + size > capacity) {
      lines.push(line)
      line = ''
      width = 0
      if (char === '\n') continue
    }
    line += char
    width += size
  }
  if (line || !lines.length) lines.push(line)
  return lines
}
export function layoutMindmap(doc: StudyDoc): MindLayout {
  const positions: MindPosition[] = [],
    children = new Map<string, StudyNode[]>()
  for (const n of doc.nodes) {
    const list = children.get(n.parentId) || []
    list.push(n)
    children.set(n.parentId, list)
  }
  const ownWidth = (node: StudyNode) =>
    Math.max(
      node.id === doc.rootId ? 180 : node.kind === 'topic' ? 88 : 128,
      node.image ? node.image.width + (node.id === doc.rootId ? 32 : 24) : 0,
      Math.ceil(
        Math.max(
          ...mindTitleLines(node.title, node.id === doc.rootId ? 14 : 12).map((line) =>
            Array.from(line).reduce((sum, char) => sum + mindCharSize(char), 0)
          )
        ) *
          14 +
          (node.id === doc.rootId ? 32 : 24)
      )
    )
  const ownHeight = (node: StudyNode) =>
    (node.image ? node.image.height + 8 : 0) +
    Math.max(
      node.id === doc.rootId ? 48 : node.kind === 'topic' ? 40 : 56,
      mindTitleLines(node.title, node.id === doc.rootId ? 14 : 12).length * 18 +
        (node.kind === 'topic' ? 24 : 40)
    )
  const heights = new Map<string, number>(),
    measure = (id: string): number => {
      const n = doc.nodes.find((n) => n.id === id)!,
        list = n.collapsed ? [] : children.get(id) || []
      const h = list.length
        ? Math.max(
            ownHeight(n),
            list.reduce((s, child) => s + measure(child.id), 0) + (list.length - 1) * 18
          )
        : ownHeight(n)
      heights.set(id, h)
      return h
    }
  measure(doc.rootId)
  const root = doc.nodes.find((n) => n.id === doc.rootId)!
  const rootHeight = ownHeight(root)
  const rootWidth = ownWidth(root)
  const rootPosition = { node: root, x: 0, y: 0, width: rootWidth, height: rootHeight, side: 1 }
  positions.push(rootPosition)
  const place = (node: StudyNode, y: number, side: number, parent: MindPosition) => {
    const height = ownHeight(node),
      width = ownWidth(node),
      gap = parent.node.id === doc.rootId ? 64 : Math.max(64, 260 - parent.width)
    const position = {
      node,
      x: side > 0 ? parent.x + parent.width + gap : parent.x - gap - width,
      y: y - height / 2,
      width,
      height,
      side
    }
    positions.push(position)
    const list = node.collapsed ? [] : children.get(node.id) || []
    let cursor = y - (heights.get(node.id) || 64) / 2
    for (const child of list) {
      const h = heights.get(child.id) || 64
      place(child, cursor + h / 2, side, position)
      cursor += h + 18
    }
  }
  const first = root.collapsed ? [] : children.get(root.id) || [],
    sides = [[], []] as StudyNode[][]
  first.forEach((n, i) => sides[n.side === 'left' ? 0 : n.side === 'right' ? 1 : i % 2].push(n))
  sides.forEach((list, sideIndex) => {
    let cursor =
      rootHeight / 2 -
      (list.reduce((s, n) => s + (heights.get(n.id) || 64), 0) +
        Math.max(0, list.length - 1) * 18) /
        2
    for (const n of list) {
      const h = heights.get(n.id) || 64
      place(n, cursor + h / 2, sideIndex ? 1 : -1, rootPosition)
      cursor += h + 18
    }
  })
  const nodesById = new Map(doc.nodes.map((node) => [node.id, node])),
    offsets = new Map<string, { x: number; y: number }>()
  const offsetFor = (id: string): { x: number; y: number } => {
    if (offsets.has(id)) return offsets.get(id)!
    const node = nodesById.get(id),
      parent = node?.parentId ? offsetFor(node.parentId) : { x: 0, y: 0 }
    const value = { x: parent.x + (node?.offsetX || 0), y: parent.y + (node?.offsetY || 0) }
    offsets.set(id, value)
    return value
  }
  for (const p of positions) {
    const offset = offsetFor(p.node.id)
    p.x += offset.x
    p.y += offset.y
  }
  const minX = Math.min(...positions.map((p) => p.x)) - 40,
    minY = Math.min(...positions.map((p) => p.y)) - 40
  for (const p of positions) {
    p.x -= minX
    p.y -= minY
  }
  return {
    positions,
    edges: mindmapEdges(positions),
    width: Math.max(...positions.map((p) => p.x + p.width)) + 40,
    height: Math.max(...positions.map((p) => p.y + p.height)) + 40
  }
}
const xmlStudy = (text: string) =>
  text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;')
export function renderMindmapSVG(
  doc: StudyDoc,
  embeddedImages: Record<string, string> = {}
): string {
  const layout = layoutMindmap({
    ...doc,
    nodes: doc.nodes.map((node) => ({ ...node, collapsed: false }))
  })
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${layout.width}" height="${layout.height}" viewBox="0 0 ${layout.width} ${layout.height}"><rect width="100%" height="100%" fill="white"/>${layout.edges.map((e) => `<path d="${e.path}" fill="none" stroke="#a4b3c5" stroke-width="2"/>`).join('')}${layout.positions
    .map(
      (p) =>
        `<g><rect x="${p.x}" y="${p.y}" width="${p.width}" height="${p.height}" rx="8" fill="${p.node.id === doc.rootId ? '#eef3ff' : '#fff'}" stroke="${/^#[0-9a-f]{6}$/i.test(p.node.color) ? p.node.color : '#c4ceda'}"/><text x="${p.x + 12}" y="${p.y + 24}" font-size="13" fill="#283548" font-family="Arial,Microsoft YaHei,sans-serif">${mindTitleLines(
          p.node.title,
          p.node.id === doc.rootId ? 14 : 12
        )
          .map((line, i) => `<tspan x="${p.x + 12}" dy="${i ? 18 : 0}">${xmlStudy(line)}</tspan>`)
          .join(
            ''
          )}</text>${p.node.image ? `<image x="${p.x + (p.width - p.node.image.width) / 2}" y="${p.y + p.height - p.node.image.height - 12}" width="${p.node.image.width}" height="${p.node.image.height}" href="${xmlStudy(embeddedImages[p.node.image.url] || p.node.image.url)}" preserveAspectRatio="xMidYMid meet"/>` : ''}</g>`
    )
    .join('')}</svg>`
}
export function exportStudyMarkdown(doc: StudyDoc): string {
  const rootImage = doc.nodes.find((n) => n.id === doc.rootId)?.image
  return (
    `# ${doc.title}\n\n${rootImage ? `![主题图片](${rootImage.url})\n\n` : ''}${doc.nodes.find((n) => n.id === doc.rootId)?.notes ? doc.nodes.find((n) => n.id === doc.rootId)!.notes + '\n\n' : ''}` +
    studyRows(doc, true)
      .filter((r) => r.depth)
      .map(
        ({ node, depth }) =>
          `${'  '.repeat(depth - 1)}- ${node.kind !== 'topic' ? `[${node.status === 'done' ? 'x' : ' '}] ` : ''}${node.title.replace(/\n/g, ' ')}${node.image ? `\n${'  '.repeat(depth)}![主题图片](${node.image.url})` : ''}${
            node.notes
              ? '\n' +
                node.notes
                  .split('\n')
                  .map((line) => '  '.repeat(depth) + line)
                  .join('\n')
              : ''
          }`
      )
      .join('\n')
  )
}
export function exportStudyFreeMind(doc: StudyDoc): string {
  const make = (id: string): string => {
    const node = doc.nodes.find((n) => n.id === id)!
    return `<node TEXT="${xmlStudy(node.title)}">${studyChildren(doc, id)
      .map((n) => make(n.id))
      .join('')}</node>`
  }
  return `<?xml version="1.0" encoding="UTF-8"?><map version="1.0.1">${make(doc.rootId)}</map>`
}
export class StudyHistory {
  past: string[] = []
  future: string[] = []
  push(doc: StudyDoc) {
    this.past.push(JSON.stringify(doc))
    this.future = []
    while (this.past.length > 40 || this.past.reduce((n, text) => n + text.length, 0) > 4_000_000)
      this.past.shift()
  }
  undo(current: StudyDoc): StudyDoc | undefined {
    const prior = this.past.pop()
    if (!prior) return
    this.future.push(JSON.stringify(current))
    return JSON.parse(prior)
  }
  redo(current: StudyDoc): StudyDoc | undefined {
    const next = this.future.pop()
    if (!next) return
    this.past.push(JSON.stringify(current))
    return JSON.parse(next)
  }
}
