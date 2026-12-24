import {
  addStudyDays,
  cloneStudyDoc,
  makeStudyNode,
  patchStudyNode,
  studyChildren,
  studyDay,
  validateStudyDocument,
  type StudyDoc
} from './study-plan'

export function studyWeekStart(date: string): string {
  const value = studyDay(date)
  return value === undefined ? '' : addStudyDays(date, -((new Date(value).getUTCDay() + 6) % 7))
}
export function addStudyTask(doc: StudyDoc, title: string, week: string) {
  if (!title.trim()) throw new Error('先写下要做的事')
  const next = cloneStudyDoc(doc),
    node = makeStudyNode(title.trim(), doc.rootId, 'task')
  if (week) {
    node.startDate = studyWeekStart(week)
    if (!node.startDate) throw new Error('请选择有效的周日期')
    node.endDate = addStudyDays(node.startDate, 6)
  }
  next.nodes.push(node)
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  return { document: next, id: node.id }
}
export function studyWeekTasks(doc: StudyDoc, week: string) {
  const start = studyWeekStart(week),
    end = addStudyDays(start, 6)
  return doc.nodes.filter(
    (node) =>
      node.kind !== 'topic' && node.startDate && node.startDate <= end && node.endDate >= start
  )
}
export function scheduleStudyWeek(doc: StudyDoc, id: string, week: string): StudyDoc {
  const node = doc.nodes.find((n) => n.id === id)
  if (!node || node.kind === 'topic') throw new Error('请选择一个任务')
  if (studyChildren(doc, id).length) throw new Error('含子任务的安排请在时间线中整体移动')
  const start = week ? studyWeekStart(week) : ''
  if (week && !start) throw new Error('日期格式错误')
  const next = patchStudyNode(doc, id, {
    startDate: start,
    endDate: start ? addStudyDays(start, 6) : ''
  })
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  return next
}
export function carryStudyWeek(doc: StudyDoc, week: string): StudyDoc {
  const ids = new Set(
    studyWeekTasks(doc, week)
      .filter((n) => !['done', 'paused'].includes(n.status) && !studyChildren(doc, n.id).length)
      .map((n) => n.id)
  )
  const next = cloneStudyDoc(doc)
  for (const node of next.nodes)
    if (ids.has(node.id)) {
      node.startDate = addStudyDays(node.startDate, 7)
      node.endDate = addStudyDays(node.endDate, 7)
    }
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  return next
}
