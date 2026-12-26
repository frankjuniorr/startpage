import type { Link, Live } from './api'

const plain = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()

export const matches = (link: Link, query: string) => plain(`${link.name} ${link.desc}`).includes(plain(query.trim()))

/** Swaps a link with its neighbour of the same group. */
export function move(links: Link[], id: string, step: -1 | 1): Link[] {
  const next = [...links]
  const i = next.findIndex((l) => l.id === id)
  let j = i + step
  while (next[j] && next[j].group !== next[i]?.group) j += step
  const a = next[i]
  const b = next[j]
  if (a && b) {
    next[i] = b
    next[j] = a
  }
  return next
}

export function summary(links: Link[], live: Live | null, loading: boolean, offline: boolean) {
  if (loading) return { className: 'st sem', text: 'Verificando serviços' }
  if (offline) return { className: 'st sem', text: 'Sem dados ao vivo' }
  const state = (l: Link) => live?.links[l.id]?.state
  const down = links.filter((l) => state(l) === 'down')
  if (down.length === 1) return { className: 'st ruim', text: `${down[0]!.name} fora do ar` }
  if (down.length > 1) return { className: 'st ruim', text: `${down.length} serviços fora do ar` }
  const up = links.filter((l) => state(l) === 'up').length
  return { className: 'st', text: up === 1 ? '1 serviço no ar' : `${up} serviços no ar` }
}
