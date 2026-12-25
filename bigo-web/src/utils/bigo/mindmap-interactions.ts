import {
  cloneStudyDoc,
  layoutMindmap,
  makeStudyNode,
  studyID,
  studyRows,
  validateStudyDocument,
  type MindLayout,
  type StudyDoc,
  type StudyNode,
  type MindImage
} from './study-plan'

export interface MindTopicDraft {
  id: string
  parentId: string
  afterId: string
  side: StudyNode['side']
}
export interface MindTopicCreate extends MindTopicDraft {
  title: string
  image?: MindImage
  select?: boolean
}
function stableRootSides(doc: StudyDoc): StudyNode[] {
  let index = 0
  return doc.nodes.map((node) => {
    if (node.parentId !== doc.rootId) return node
    const side = index++ % 2 ? 'right' : 'left'
    return node.side === 'auto' ? { ...node, side } : node
  })
}

export function draftMindTopic(doc: StudyDoc, selected: string, sibling: boolean): MindTopicDraft {
  if (doc.nodes.length >= 1000) throw new Error('每份文档最多1000个主题')
  const source =
    doc.nodes.find((n) => n.id === selected) || doc.nodes.find((n) => n.id === doc.rootId)!
  const parentId = sibling && source.parentId ? source.parentId : source.id
  let side: StudyNode['side'] = 'auto'
  if (parentId === doc.rootId) {
    const positions = layoutMindmap(doc).positions
    if (sibling && source.parentId)
      side = positions.find((p) => p.node.id === source.id)?.side === -1 ? 'left' : 'right'
    else {
      const branches = positions.filter((p) => p.node.parentId === doc.rootId)
      side =
        branches.filter((p) => p.side < 0).length < branches.filter((p) => p.side > 0).length
          ? 'left'
          : 'right'
    }
  }
  const draft = {
    id: studyID(),
    parentId,
    afterId: sibling && source.parentId ? source.id : '',
    side
  }
  const error = validateStudyDocument(previewMindTopic(doc, draft, '主题'))
  if (error) throw new Error(error)
  return draft
}
export function previewMindTopic(
  doc: StudyDoc,
  draft: MindTopicDraft | undefined,
  title: string
): StudyDoc {
  if (
    !draft ||
    doc.nodes.some((n) => n.id === draft.id) ||
    !doc.nodes.some((n) => n.id === draft.parentId)
  )
    return doc
  const node = {
    ...makeStudyNode(title.trim() || '输入主题', draft.parentId),
    id: draft.id,
    side: draft.side
  }
  const nodes = stableRootSides(doc).map((n) =>
    n.id === draft.parentId && n.collapsed ? { ...n, collapsed: false } : n
  )
  const after = draft.afterId
    ? nodes.findIndex((n) => n.id === draft.afterId && n.parentId === draft.parentId)
    : -1
  nodes.splice(after < 0 ? nodes.length : after + 1, 0, node)
  return { ...doc, nodes }
}
export function insertMindTopic(
  doc: StudyDoc,
  draft: MindTopicDraft,
  title: string,
  image?: MindImage
): StudyDoc {
  if (!title.trim()) throw new Error('请输入主题名称')
  if (!doc.nodes.some((n) => n.id === draft.parentId) || doc.nodes.some((n) => n.id === draft.id))
    throw new Error('上级主题已变化，请重新添加')
  const next = previewMindTopic(doc, draft, title)
  if (image) next.nodes.find((n) => n.id === draft.id)!.image = { ...image }
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  return next
}
const placeholderTitles = new Set(['新主题', '未命名主题', '输入主题'])
export function emptyMindTopicIds(doc: StudyDoc): Set<string> {
  const removable = new Set<string>(),
    children = new Map<string, string[]>()
  for (const node of doc.nodes) {
    const list = children.get(node.parentId) || []
    list.push(node.id)
    children.set(node.parentId, list)
  }
  for (const { node } of studyRows(doc, true).reverse()) {
    if (
      node.id !== doc.rootId &&
      node.kind === 'topic' &&
      placeholderTitles.has(node.title.trim()) &&
      !node.notes.trim() &&
      !node.image &&
      !node.link &&
      !node.color &&
      !node.startDate &&
      !node.endDate &&
      !node.estimateMinutes &&
      !node.progress &&
      node.status === 'pending' &&
      node.priority === 'medium' &&
      !node.dependsOn.length &&
      (children.get(node.id) || []).every((id) => removable.has(id))
    )
      removable.add(node.id)
  }
  return removable
}
export function cleanEmptyMindTopics(doc: StudyDoc): StudyDoc {
  const ids = emptyMindTopicIds(doc),
    next = cloneStudyDoc(doc)
  next.nodes = stableRootSides(next)
    .filter((n) => !ids.has(n.id))
    .map((n) => ({ ...n, dependsOn: n.dependsOn.filter((id) => !ids.has(id)) }))
  return next
}
export function mindNeighbor(layout: MindLayout, id: string, direction: string): string {
  const source = layout.positions.find((p) => p.node.id === id)
  if (!source) return id
  const x = source.x + source.width / 2,
    y = source.y + source.height / 2
  const candidates = layout.positions
    .filter((p) => p.node.id !== id)
    .map((p) => ({ id: p.node.id, dx: p.x + p.width / 2 - x, dy: p.y + p.height / 2 - y }))
  const horizontal = direction === 'ArrowLeft' || direction === 'ArrowRight',
    positive = direction === 'ArrowRight' || direction === 'ArrowDown'
  return (
    candidates
      .filter((p) => (horizontal ? p.dx : p.dy) * (positive ? 1 : -1) > 1)
      .map((p) => ({
        id: p.id,
        score: Math.abs(horizontal ? p.dx : p.dy) + 2 * Math.abs(horizontal ? p.dy : p.dx)
      }))
      .sort((a, b) => a.score - b.score)[0]?.id || id
  )
}
