<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NButton, NEmpty, NInput, NModal, NSpin, NSwitch, NTag, useMessage } from 'naive-ui'
import type { DockerContainerItem } from '@/api/system/docker'
import { controlDockerContainer, getDockerContainers } from '@/api/system/docker'

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void
}>()

const ms = useMessage()
const loading = ref(false)
const keyword = ref('')
const containers = ref<DockerContainerItem[]>([])
const busyMap = ref<Record<string, boolean>>({})

const show = computed({
  get: () => props.visible,
  set: (val: boolean) => emit('update:visible', val),
})

const filteredContainers = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw)
    return containers.value
  return containers.value.filter(
    item => item.name.toLowerCase().includes(kw) || item.image.toLowerCase().includes(kw),
  )
})

const runningCount = computed(() => containers.value.filter(c => c.state === 'running').length)

async function fetchContainers() {
  loading.value = true
  try {
    const res = await getDockerContainers()
    if (res.code === 0 && Array.isArray(res.data))
      containers.value = res.data
    else
      ms.error(res.msg || '获取 Docker 容器列表失败')
  }
  catch (err: any) {
    ms.error(err?.message || '获取 Docker 容器列表失败')
  }
  finally {
    loading.value = false
  }
}

async function handleAction(item: DockerContainerItem, action: 'start' | 'stop' | 'restart') {
  if (item.isSelf && action === 'stop') {
    ms.warning('为防止面板失联，禁止停止 sun-panel 自身')
    return
  }
  busyMap.value[item.id] = true
  try {
    const res = await controlDockerContainer(item.id, action)
    if (res.code === 0) {
      const label = action === 'start' ? '已启动' : action === 'stop' ? '已停止' : '已重启'
      ms.success(`${item.name} ${label}`)
      await fetchContainers()
    }
    else {
      ms.error(res.msg || '操作失败')
    }
  }
  catch (err: any) {
    ms.error(err?.message || '操作失败')
  }
  finally {
    busyMap.value[item.id] = false
  }
}

function handleToggle(item: DockerContainerItem, value: boolean) {
  handleAction(item, value ? 'start' : 'stop')
}

watch(
  () => props.visible,
  (val) => {
    if (val)
      fetchContainers()
  },
)
</script>

<template>
  <NModal
    v-model:show="show"
    preset="card"
    title="Docker 容器开关"
    style="width: 92vw; max-width: 720px; border-radius: 1rem;"
    :bordered="true"
    size="small"
  >
    <template #header-extra>
      <div class="flex items-center gap-2 mr-2">
        <NTag size="small" :bordered="false" type="success">
          运行中 {{ runningCount }} / {{ containers.length }}
        </NTag>
        <NButton size="tiny" secondary :loading="loading" @click="fetchContainers">
          刷新
        </NButton>
      </div>
    </template>

    <div class="mb-3">
      <NInput v-model:value="keyword" clearable placeholder="搜索容器名或镜像..." size="small" />
    </div>

    <NSpin :show="loading">
      <div class="docker-list">
        <NEmpty v-if="!loading && filteredContainers.length === 0" description="未找到 Docker 容器" />
        <div
          v-for="item in filteredContainers"
          :key="item.id"
          class="docker-row"
        >
          <div class="docker-info">
            <div class="docker-title">
              <span class="status-dot" :class="item.state === 'running' ? 'dot-running' : 'dot-stopped'" />
              <span class="docker-name">{{ item.name }}</span>
              <NTag v-if="item.isSelf" size="tiny" type="info" :bordered="false">
                当前面板
              </NTag>
            </div>
            <div class="docker-meta">
              <span class="docker-image">{{ item.image }}</span>
              <span class="docker-status">{{ item.status }}</span>
            </div>
          </div>

          <div class="docker-actions">
            <NButton
              size="tiny"
              secondary
              :disabled="busyMap[item.id] || item.state !== 'running'"
              @click="handleAction(item, 'restart')"
            >
              重启
            </NButton>
            <NSwitch
              size="small"
              :value="item.state === 'running'"
              :loading="!!busyMap[item.id]"
              :disabled="item.isSelf"
              @update:value="(val: boolean) => handleToggle(item, val)"
            />
          </div>
        </div>
      </div>
    </NSpin>
  </NModal>
</template>

<style scoped>
.docker-list {
  max-height: 62vh;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.docker-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 10px;
  background: rgba(128, 128, 128, 0.08);
}

.docker-info {
  min-width: 0;
  flex: 1;
}

.docker-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  font-size: 14px;
}

.docker-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.docker-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 3px;
  font-size: 12px;
  opacity: 0.72;
}

.docker-image {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 260px;
}

.docker-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.dot-running {
  background-color: #4e9a7e;
  box-shadow: 0 0 6px rgba(78, 154, 126, 0.65);
}

.dot-stopped {
  background-color: #8c8c8c;
}
</style>
