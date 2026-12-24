import {
  addStudyNode,
  cloneStudyDoc,
  makeStudyNode,
  newStudyDocument,
  studyDay,
  validateStudyDocument,
  type StudyDoc
} from './study-plan'

export function newDailyStudyReview(date: string): StudyDoc {
  if (studyDay(date) === undefined) throw new Error('请选择有效的复盘日期')
  const doc = newStudyDocument(`${date} 学习复盘`, 'review')
  doc.startDate = doc.endDate = date
  doc.dailyMinutes = 0
  return doc
}
export function appendReviewTopic(doc: StudyDoc, subject: string, topic: string) {
  if (doc.kind !== 'review' || !topic.trim()) throw new Error('先写下今天学了什么')
  let next = cloneStudyDoc(doc),
    parentId = next.rootId
  if (subject.trim()) {
    let branch = next.nodes.find((n) => n.parentId === next.rootId && n.title === subject.trim())
    if (!branch) {
      branch = makeStudyNode(subject.trim(), next.rootId)
      next.nodes.push(branch)
    }
    parentId = branch.id
  }
  const result = addStudyNode(next, parentId)
  next = result.document
  next.nodes.find((n) => n.id === result.id)!.title = topic.trim()
  const error = validateStudyDocument(next)
  if (error) throw new Error(error)
  return { document: next, id: result.id }
}
