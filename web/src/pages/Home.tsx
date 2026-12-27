import { useState } from 'preact/hooks'

import { GROUPS, type Link } from '../api'
import { Header } from '../components/Header'
import { LinkCard } from '../components/LinkCard'
import { LinkDialog } from '../components/LinkDialog'
import { Roots } from '../components/Roots'
import { useClock, useLinks, useLive } from '../hooks'
import { matches, move, summary } from '../view'

const webSearch = (q: string) => `https://duckduckgo.com/?q=${encodeURIComponent(q.trim())}`

const emptyLink = (group: string): Link => ({ id: '', group, name: '', url: '', desc: '', source: '', monitor: true, icon: '' })

export function Home({ onAbout }: { onAbout: () => void }) {
  const { links, save, notice, dismiss } = useLinks()
  const { live, failed } = useLive()
  const now = useClock()
  const [query, setQuery] = useState('')
  const [editing, setEditing] = useState(false)
  const [open, setOpen] = useState<Link | null>(null)

  const loading = !failed && !live?.ready
  const offline = failed || (!!live?.ready && !live.available)
  const searching = !!query.trim()
  // The first match on screen (column order) is what Enter opens.
  const target = searching
    ? GROUPS.flatMap((g) => links.filter((l) => l.group === g)).find((l) => l.url && matches(l, query))
    : undefined
  const status = summary(links, live, loading, offline)

  const submit = (event: Event) => {
    event.preventDefault()
    if (searching) window.location.assign(target ? target.url : webSearch(query))
  }

  const saveLink = (link: Link) => {
    const exists = links.some((l) => l.id === link.id)
    const next = exists
      ? links.map((l) => (l.id === link.id ? link : l))
      : [...links, { ...link, id: Date.now().toString(36) }]
    save(next, { text: `${link.name} foi ${exists ? 'salvo' : 'adicionado'}.`, undo: links })
    setOpen(null)
  }

  const remove = (link: Link) => {
    save(links.filter((l) => l.id !== link.id), { text: `${link.name} foi excluído.`, undo: links })
    setOpen(null)
  }

  const card = (link: Link, index: number, size: number) => {
    const st = live?.links[link.id]
    const down = !offline && st?.state === 'down'
    const text = offline ? '' : (st?.text ?? '')
    const hit = target?.id === link.id
    const classes = ['s']
    if (loading) {
      if (link.source) classes.push('car')
    } else if (down) classes.push('fora')
    else if (!offline && st?.state === 'up') classes.push('up')
    if (text && !down) classes.push('vivo')
    if (searching && !matches(link, query)) classes.push('off')
    if (hit) classes.push('hit')
    return (
      <LinkCard
        key={link.id}
        link={link}
        className={classes.join(' ')}
        text={down ? `Fora do ar há ${st?.downMinutes ?? 0} min` : text || link.desc}
        editing={editing}
        first={index === 0}
        last={index === size - 1}
        onEdit={() => setOpen(link)}
        onMove={(step) => save(move(links, link.id, step))}
      />
    )
  }

  return (
    <div class="pg">
      <div class="bg" />
      <Header />
      <div class="top">
        <h1 class="clk">
          <span>{String(now.getHours()).padStart(2, '0')}</span>
          <span class="c">:</span>
          <span class="m">{String(now.getMinutes()).padStart(2, '0')}</span>
        </h1>
        <p class="dt">{now.toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })}</p>
        <div class="hr">
          <p class={status.className}>
            <i />
            <span>{status.text}</span>
          </p>
          {live?.weather && !offline && (
            <p class="wt">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#A9F26A" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M9 4.5V3M4.4 6.4 3.3 5.3M3 11H1.8M13.6 6.4l1.1-1.1M5.6 13A4 4 0 1 1 12.4 9" />
                <path d="M8.5 20h9a4 4 0 0 0 .4-8 5.5 5.5 0 0 0-10.6 1.2A3.5 3.5 0 0 0 8.5 20Z" />
              </svg>
              <span>{live.weather}</span>
            </p>
          )}
          <a class="bt lk" href="#dashboard">
            Dashboard
          </a>
          <button type="button" class="bt inf" aria-label="Sobre a home" title="Sobre a home" onClick={onAbout}>
            <svg width="20" height="20" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true">
              <path d="M10 9v5M10 6v.01M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Z" />
            </svg>
          </button>
          <button type="button" class={editing ? 'bt on' : 'bt'} onClick={() => setEditing(!editing)}>
            {editing ? 'Concluir' : 'Editar'}
          </button>
        </div>
        <form class="sf" onSubmit={submit}>
          <input
            value={query}
            onInput={(e) => setQuery(e.currentTarget.value)}
            type="text"
            autoFocus
            aria-label="Buscar serviço ou na web"
            placeholder="Buscar serviço ou na web"
            autocomplete="off"
            spellcheck={false}
          />
          <span class="hint">{searching ? (target ? `Enter abre ${target.name}` : 'Enter busca na web') : ''}</span>
        </form>
      </div>

      <main class="net">
        <Roots />
        <div class="cols">
          {GROUPS.map((group) => {
            const mine = links.filter((l) => l.group === group)
            return (
              <section class="g" key={group}>
                <h2>{group}</h2>
                {mine.map((link, i) => card(link, i, mine.length))}
                {editing && (
                  <div class="s ed mais">
                    <button type="button" class="go" onClick={() => setOpen(emptyLink(group))}>
                      Adicionar link
                    </button>
                  </div>
                )}
              </section>
            )
          })}
        </div>
        <section class="nos" aria-label="Máquinas">
          {(offline ? [] : (live?.nodes ?? [])).map((node) => (
            <div class="no" key={node.name}>
              <h3>
                {node.name}
                <span>CPU {node.cpu}%</span>
              </h3>
              <div class="bar">
                <i style={{ width: `${Math.min(node.cpu, 100)}%` }} />
              </div>
              <p>{node.ram}</p>
            </div>
          ))}
        </section>
      </main>

      {open && <LinkDialog initial={open} onSave={saveLink} onDelete={() => remove(open)} onClose={() => setOpen(null)} />}
      {notice && (
        <div class="ts" role="status">
          {notice.text}
          <button
            type="button"
            onClick={() => {
              if (notice.undo) save(notice.undo)
              dismiss()
            }}
          >
            {notice.undo ? 'Desfazer' : 'Fechar'}
          </button>
        </div>
      )}
    </div>
  )
}
