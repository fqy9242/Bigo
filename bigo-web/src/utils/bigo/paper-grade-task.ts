export function isActivePaperGradeTask(task: Pick<Api.Bigo.PaperGradeTask, 'status'>): boolean {
  return task.status === 'queued' || task.status === 'running'
}

export function createPaperGradeRequestKey(): string {
  return (
    globalThis.crypto?.randomUUID?.() ||
    `grade-${Date.now()}-${Math.random().toString(36).slice(2)}`
  )
}

// Compatibility for older grading dialogs. Only short status requests are
// awaited; suspending/closing the page cannot cancel the server's saved job.
export async function waitForPaperGradeTask<T>(
  initial: Api.Bigo.PaperGradeTask,
  loadTask: (id: number) => Promise<Api.Bigo.PaperGradeTask>,
  loadResult: (gradeId: number) => Promise<T>,
  pause: () => Promise<void> = () => new Promise((resolve) => setTimeout(resolve, 3000))
): Promise<T> {
  let task = initial
  const startedAt = Date.now()
  while (isActivePaperGradeTask(task)) {
    if (Date.now() - startedAt > 25 * 60 * 1000) {
      throw new Error('答卷已保存在后台，请到考试中心查看阅卷任务状态，不要重复上传。')
    }
    await pause()
    task = await loadTask(task.id)
  }
  if (task.status !== 'succeeded' || !task.gradeId) {
    throw new Error(task.errorMessage || '阅卷未完成，答卷已保留，可在考试中心使用原答卷重试。')
  }
  return loadResult(task.gradeId)
}
