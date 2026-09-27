import { fetchUploadImage } from '@/api/bigo'

export interface AiChatImageAttachment {
  file: File
  previewUrl: string
  uploadedUrl?: string
  status: 'uploading' | 'ready' | 'error'
  error?: string
}

const MAX_IMAGE_SIZE = 10 * 1024 * 1024
const SUPPORTED_IMAGE_TYPES = ['image/png', 'image/jpeg', 'image/webp', 'image/gif']

export function useAiChatImage() {
  const imageInputRef = ref<HTMLInputElement>()
  const pendingImage = ref<AiChatImageAttachment>()
  let uploadSequence = 0

  function validateImage(file: File): string | undefined {
    if (!SUPPORTED_IMAGE_TYPES.includes(file.type)) {
      return '仅支持 PNG、JPG、WEBP 或 GIF 图片'
    }
    if (file.size > MAX_IMAGE_SIZE) {
      return '图片不能超过 10MB'
    }
    return undefined
  }

  function clearPendingImage(): void {
    uploadSequence++
    if (pendingImage.value?.previewUrl) {
      URL.revokeObjectURL(pendingImage.value.previewUrl)
    }
    pendingImage.value = undefined
    if (imageInputRef.value) imageInputRef.value.value = ''
  }

  async function setPendingImage(file?: File | null): Promise<void> {
    if (!file) return
    const validationError = validateImage(file)
    if (validationError) {
      ElMessage.warning(validationError)
      return
    }

    clearPendingImage()
    const sequence = ++uploadSequence
    const attachment: AiChatImageAttachment = {
      file,
      previewUrl: URL.createObjectURL(file),
      status: 'uploading'
    }
    pendingImage.value = attachment

    try {
      const result = await fetchUploadImage(file)
      if (sequence !== uploadSequence) return
      pendingImage.value = {
        ...attachment,
        uploadedUrl: result.url,
        status: 'ready'
      }
    } catch (error: any) {
      if (sequence !== uploadSequence) return
      pendingImage.value = {
        ...attachment,
        status: 'error',
        error: error?.message || '图片上传失败'
      }
    }
  }

  function selectImageFile(file?: File | null): void {
    void setPendingImage(file)
  }

  function handleImageInputChange(event: Event): void {
    const input = event.target as HTMLInputElement
    selectImageFile(input.files?.[0])
  }

  function handleImagePaste(event: ClipboardEvent): void {
    const file = Array.from(event.clipboardData?.files || []).find((item) =>
      item.type.startsWith('image/')
    )
    if (!file) return
    event.preventDefault()
    selectImageFile(file)
  }

  onBeforeUnmount(() => {
    clearPendingImage()
  })

  return {
    imageInputRef,
    pendingImage,
    clearPendingImage,
    selectImageFile,
    handleImageInputChange,
    handleImagePaste
  }
}
