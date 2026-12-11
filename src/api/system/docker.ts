import { post } from '@/utils/request'

export interface DockerContainerItem {
  id: string
  name: string
  image: string
  state: string
  status: string
  isSelf: boolean
}

export function getDockerContainers() {
  return post<DockerContainerItem[]>({
    url: '/system/docker/list',
  })
}

export function controlDockerContainer(id: string, action: 'start' | 'stop' | 'restart') {
  return post<any>({
    url: '/system/docker/action',
    data: { id, action },
  })
}
