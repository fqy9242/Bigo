import { renderMindmapSVG, type MindImage, type StudyDoc } from './study-plan'

const imageTypes = new Set(['image/png', 'image/jpeg', 'image/webp', 'image/gif'])
export function mindImageFileError(file: File): string {
  if (
    !imageTypes.has(file.type) &&
    !(file.type === '' && /\.(png|jpe?g|webp|gif)$/i.test(file.name))
  )
    return '仅支持 PNG、JPG、WEBP、GIF 图片'
  if (!file.size) return '图片内容为空'
  return file.size > 10 * 1024 * 1024 ? '单张图片不能超过10MB' : ''
}
export function clipboardMindImages(data: DataTransfer | null): File[] {
  if (!data) return []
  const items = Array.from(data.items || [])
    .filter((item) => item.kind === 'file' && item.type.startsWith('image/'))
    .map((item) => item.getAsFile())
    .filter((file): file is File => !!file)
  return items.length
    ? items
    : Array.from(data.files || []).filter(
        (file) => file.type.startsWith('image/') || /\.(png|jpe?g|webp|gif)$/i.test(file.name)
      )
}
export function mindImageSize(width: number, height: number): { width: number; height: number } {
  if (
    !Number.isFinite(width) ||
    !Number.isFinite(height) ||
    width <= 0 ||
    height <= 0 ||
    width * height > 40_000_000 ||
    width > 20000 ||
    height > 20000
  )
    throw new Error('图片尺寸无效或像素过大')
  const scale = Math.min(1, 240 / width, 180 / height)
  return {
    width: Math.max(32, Math.round(width * scale)),
    height: Math.max(24, Math.round(height * scale))
  }
}
export async function readMindImageSize(file: File): Promise<{ width: number; height: number }> {
  const error = mindImageFileError(file)
  if (error) throw new Error(error)
  const url = URL.createObjectURL(file),
    image = new Image()
  try {
    await new Promise<void>((resolve, reject) => {
      image.onload = () => resolve()
      image.onerror = () => reject(new Error('图片读取失败'))
      image.src = url
    })
    return mindImageSize(image.naturalWidth, image.naturalHeight)
  } finally {
    image.src = ''
    URL.revokeObjectURL(url)
  }
}
export function resizeMindImage(image: MindImage, factor: number): MindImage {
  const scale =
    factor > 1
      ? Math.min(factor, 640 / image.width, 800 / image.height)
      : Math.max(factor, 32 / image.width, 24 / image.height)
  return {
    ...image,
    width: Math.round(image.width * scale),
    height: Math.round(image.height * scale)
  }
}
export function mindImageTitle(file: File): string {
  const title = file.name.replace(/\.[^.]+$/, '').trim()
  return !title || /^(image|clipboard|blob|pasted)([-_\d]*)$/i.test(title)
    ? '截图'
    : Array.from(title).slice(0, 100).join('')
}
export async function exportMindmapImageSVG(
  doc: StudyDoc,
  load: (nodeId: string) => Promise<Blob>
): Promise<string> {
  const embedded: Record<string, string> = {},
    urls = new Set<string>()
  let total = 0
  for (const node of doc.nodes)
    if (node.image && !urls.has(node.image.url)) {
      if (urls.size >= 100) throw new Error('单次图片导出最多包含100张不同图片，请拆分导图')
      urls.add(node.image.url)
      const blob = await load(node.id)
      if (!imageTypes.has(blob.type) || blob.size > 10 * 1024 * 1024)
        throw new Error('图片格式或大小不适合导出')
      total += blob.size
      if (total > 25 * 1024 * 1024) throw new Error('图片总大小超过25MB，请拆分导图')
      embedded[node.image.url] = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(String(reader.result))
        reader.onerror = () => reject(new Error('图片嵌入失败'))
        reader.readAsDataURL(blob)
      })
    }
  return renderMindmapSVG(doc, embedded)
}
