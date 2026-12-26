import type { Link } from '../api'
import { iconURL } from '../icons'

export interface CardView {
  link: Link
  className: string
  text: string
  editing: boolean
  first: boolean
  last: boolean
  onEdit: () => void
  onMove: (step: -1 | 1) => void
}

export function LinkCard({ link, className, text, editing, first, last, onEdit, onMove }: CardView) {
  const icon = iconURL(link.icon)
  const body = (
    <>
      {icon ? <img src={icon} alt="" /> : <span class="let">{link.name[0]?.toUpperCase()}</span>}
      <span>
        <b>{link.name}</b>
        <small>{text}</small>
      </span>
    </>
  )
  if (!editing && link.url) {
    return (
      <a class={className} href={link.url}>
        {body}
      </a>
    )
  }
  return (
    <div class={`${className} ed${editing ? ' mexe' : ''}`}>
      <button
        type="button"
        class="go"
        aria-label={editing ? `Editar ${link.name}` : `${link.name}: adicionar endereço`}
        onClick={onEdit}
      >
        {body}
      </button>
      {editing && (
        <div class="mvs">
          <button type="button" class="mv" aria-label={`Subir ${link.name}`} disabled={first} onClick={() => onMove(-1)}>
            <Chevron d="m3 10 5-5 5 5" />
          </button>
          <button type="button" class="mv" aria-label={`Descer ${link.name}`} disabled={last} onClick={() => onMove(1)}>
            <Chevron d="m3 6 5 5 5-5" />
          </button>
        </div>
      )}
    </div>
  )
}

const Chevron = ({ d }: { d: string }) => (
  <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <path d={d} />
  </svg>
)
