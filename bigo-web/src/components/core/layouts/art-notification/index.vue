<!-- Empty notification shell. No sample messages or unread counts. -->
<template>
  <section v-if="value" class="art-notification-panel" role="status" aria-live="polite">
    <ElEmpty description="暂无通知" :image-size="48" />
    <ElButton text @click="emit('update:value', false)">关闭</ElButton>
  </section>
</template>

<script setup lang="ts">
  defineOptions({ name: 'ArtNotification' })
  defineProps<{ value: boolean }>()
  const emit = defineEmits<{ 'update:value': [value: boolean] }>()
</script>

<style scoped>
  .art-notification-panel {
    position: absolute;
    top: 58px;
    right: 20px;
    z-index: 2100;
    width: min(320px, calc(100vw - 32px));
    padding: 16px;
    text-align: center;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 10px;
    box-shadow: var(--el-box-shadow-light);
  }
</style>
