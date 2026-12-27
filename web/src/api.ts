export const GROUPS = ['Casa', 'Cluster', 'VPS', 'Nuvem'] as const

export const SOURCES = [
  ['', 'Nenhum'],
  ['proxmox', 'Proxmox'],
  ['homeassistant', 'Home Assistant'],
  ['adguard', 'AdGuard Home'],
  ['glances', 'Glances'],
  ['argocd', 'Argo CD'],
  ['freshrss', 'FreshRSS'],
] as const

export interface Link {
  id: string
  group: string
  name: string
  url: string
  desc: string
  source: string
  monitor: boolean
  icon: string
}

export interface LinkList {
  revision: number
  links: Link[]
}

export interface Status {
  state: 'up' | 'down' | ''
  downMinutes?: number
  text?: string
}

export interface Live {
  ready: boolean
  available: boolean
  weather: string
  nodes: { name: string; cpu: number; ram: string }[]
  links: Record<string, Status>
}

async function call<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, init)
  const body = await res.json().catch(() => null)
  if (!res.ok || body === null) throw new Error(body?.error ?? 'O servidor não respondeu.')
  return body as T
}

export const getLinks = () => call<LinkList>('/api/links')
export const getLive = () => call<Live>('/api/live')
export const getVersion = () => call<{ version: string }>('/api/version')
export const putLinks = (list: LinkList) =>
  call<LinkList>('/api/links', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(list),
  })

export interface Usage {
  used: number
  total: number
}

export interface Machine {
  name: string
  running: boolean
  cpu: number
  cores?: number
  memory: Usage
  disk?: Usage
  uptime?: number
}

export interface Item {
  name: string
  on: boolean
  detail?: string
}

export interface Dashboard {
  hosts: Machine[]
  vms: Machine[]
  storages: (Usage & { name: string })[]
  cluster: Machine[]
  others: Machine[]
  home: { people: Item[]; lights: Item[]; playing: Item[] } | null
}

export const getDashboard = () => call<Dashboard>('/api/dashboard')
export const askSummary = (force: boolean) =>
  call<{ text: string; at: string }>(`/api/dashboard/summary?force=${force}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
  })
