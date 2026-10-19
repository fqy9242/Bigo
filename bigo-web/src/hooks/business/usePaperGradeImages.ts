import { ref } from 'vue'

type LoadImage = (gradeId: number, imageId: number, signal?: AbortSignal) => Promise<Blob>

// Photos are optional previews, not a prerequisite for viewing a saved score.
// Cancel them on navigation and publish each image as soon as it arrives.
export function usePaperGradeImages(loadImage: LoadImage) {
  const imageUrls = ref<Record<number, string>>({})
  const imageErrors = ref<Record<number, string>>({})
  let revision = 0
  let controller: AbortController | undefined

  function clearGradeImages(): void {
    revision++
    controller?.abort()
    controller = undefined
    Object.values(imageUrls.value).forEach((url) => URL.revokeObjectURL(url))
    imageUrls.value = {}
    imageErrors.value = {}
  }

  async function loadGradeImages(
    gradeId: number,
    images: Pick<Api.Bigo.PaperGradeImage, 'id'>[]
  ): Promise<void> {
    clearGradeImages()
    const current = revision
    const abort = new AbortController()
    controller = abort
    // A broken object-store connection should end in a retry link, not an
    // endless skeleton. This timer does not block the result or upload dialog.
    const timeout = setTimeout(() => abort.abort(), 45000)
    try {
      await Promise.all(
        images.map(async (image) => {
          try {
            const blob = await loadImage(gradeId, image.id, abort.signal)
            if (current !== revision || abort.signal.aborted) return
            imageUrls.value = { ...imageUrls.value, [image.id]: URL.createObjectURL(blob) }
          } catch {
            if (current !== revision) return
            imageErrors.value = { ...imageErrors.value, [image.id]: '图片暂未加载成功' }
          }
        })
      )
    } finally {
      clearTimeout(timeout)
      if (current === revision) controller = undefined
    }
  }

  return { imageUrls, imageErrors, clearGradeImages, loadGradeImages }
}
