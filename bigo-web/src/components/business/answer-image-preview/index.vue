<template>
  <section v-if="previewItems.length" class="answer-image-preview" aria-label="答卷图片预览">
    <div class="preview-heading">
      <span>已选择 {{ previewItems.length }} 张答卷</span>
      <small>点击图片预览，可左右切换</small>
    </div>
    <div class="preview-grid">
      <figure v-for="(item, index) in previewItems" :key="item.key" class="preview-card">
        <div class="preview-image">
          <ElImage
            :src="item.url"
            :preview-src-list="previewURLs"
            :initial-index="index"
            fit="cover"
            preview-teleported
            hide-on-click-modal
            @dragstart.prevent
          />
          <span class="preview-action">预览</span>
        </div>
        <figcaption>
          <strong>第 {{ index + 1 }} 页</strong>
          <span :title="item.name">{{ item.name }}</span>
        </figcaption>
      </figure>
    </div>
  </section>
</template>

<script setup lang="ts">
  import type { UploadUserFile } from 'element-plus'

  interface PreviewItem {
    key: string
    name: string
    url: string
  }

  const props = defineProps<{
    files: UploadUserFile[]
  }>()

  const previewItems = ref<PreviewItem[]>([])
  const managedURLs = new Map<string, string>()
  const previewURLs = computed(() => previewItems.value.map((item) => item.url))

  function fileKey(file: UploadUserFile): string {
    const raw = file.raw
    return [file.uid, raw?.name || file.name, raw?.size || 0, raw?.lastModified || 0].join(':')
  }

  function releaseUnusedURLs(activeKeys: Set<string>): void {
    for (const [key, url] of managedURLs) {
      if (activeKeys.has(key)) continue
      URL.revokeObjectURL(url)
      managedURLs.delete(key)
    }
  }

  function syncPreviewItems(): void {
    const activeKeys = new Set<string>()
    const nextItems: PreviewItem[] = []
    for (const file of props.files) {
      const key = fileKey(file)
      let url = file.url || ''
      if (!url && file.raw) {
        activeKeys.add(key)
        url = managedURLs.get(key) || URL.createObjectURL(file.raw)
        managedURLs.set(key, url)
      }
      if (url) nextItems.push({ key, name: file.name, url })
    }
    releaseUnusedURLs(activeKeys)
    previewItems.value = nextItems
  }

  const fileSignature = computed(() =>
    props.files
      .map((file) => {
        const raw = file.raw
        return [fileKey(file), file.url || '', raw?.type || ''].join('|')
      })
      .join(';')
  )

  watch(fileSignature, syncPreviewItems, { immediate: true })
  onBeforeUnmount(() => releaseUnusedURLs(new Set()))
</script>

<style lang="scss" scoped>
  .answer-image-preview {
    width: 100%;
    padding-top: 12px;
  }
  .preview-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 8px;
    color: #334155;
    font-size: 13px;
    small {
      color: #94a3b8;
      font-size: 12px;
    }
  }
  .preview-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 10px;
  }
  .preview-card {
    min-width: 0;
    margin: 0;
    overflow: hidden;
    border: 1px solid #e2e8f0;
    border-radius: 8px;
    background: #fff;
  }
  .preview-image {
    position: relative;
    height: 112px;
    overflow: hidden;
    background: #f8fafc;
    :deep(.el-image) {
      width: 100%;
      height: 100%;
      cursor: zoom-in;
    }
    :deep(.el-image__inner) {
      user-select: none;
      -webkit-user-drag: none;
    }
    &:hover .preview-action {
      opacity: 1;
    }
  }
  .preview-action {
    position: absolute;
    right: 8px;
    bottom: 8px;
    padding: 2px 7px;
    color: #fff;
    pointer-events: none;
    background: rgb(15 23 42 / 72%);
    border-radius: 4px;
    opacity: 0;
    transition: opacity 0.15s ease;
  }
  figcaption {
    display: flex;
    gap: 6px;
    align-items: center;
    padding: 8px;
    font-size: 12px;
    strong {
      flex: none;
      color: #334155;
    }
    span {
      min-width: 0;
      overflow: hidden;
      color: #64748b;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
  @media (max-width: 640px) {
    .preview-heading {
      align-items: flex-start;
      flex-direction: column;
      gap: 2px;
    }
    .preview-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .preview-image {
      height: 104px;
    }
    .preview-action {
      opacity: 1;
    }
  }
</style>
