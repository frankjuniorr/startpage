import { useEffect, useRef, useState } from 'preact/hooks'

import { GROUPS, SOURCES, type Link } from '../api'

interface Props {
  initial: Link
  onSave: (link: Link) => void
  onDelete: () => void
  onClose: () => void
}

/** New (empty id) or existing link. A modal <dialog> gives focus trap and Escape for free. */
export function LinkDialog({ initial, onSave, onDelete, onClose }: Props) {
  const [link, setLink] = useState(initial)
  const [error, setError] = useState('')
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => dialog.current?.showModal(), [])

  const set = <K extends keyof Link>(key: K, value: Link[K]) => {
    setLink((current) => ({ ...current, [key]: value }))
    setError('')
  }
  const submit = (event: Event) => {
    event.preventDefault()
    const name = link.name.trim()
    const url = link.url.trim()
    if (!name) return setError('Dê um nome ao link.')
    if (!/^https?:\/\/\S+$/.test(url)) return setError('O endereço precisa começar com http:// ou https://.')
    onSave({ ...link, name, url })
  }
  const value = (event: Event) => (event.currentTarget as HTMLInputElement | HTMLSelectElement).value

  return (
    <dialog ref={dialog} class="dg" aria-labelledby="dgt" onClose={onClose}>
      <form onSubmit={submit} noValidate>
        <h2 id="dgt">{initial.id ? 'Editar link' : 'Novo link'}</h2>
        <label>
          Nome
          <input class="tx" type="text" maxLength={60} value={link.name} onInput={(e) => set('name', value(e))} />
        </label>
        <label>
          Endereço
          <input class="tx" type="url" placeholder="https://" value={link.url} onInput={(e) => set('url', value(e))} />
        </label>
        <label>
          Descrição
          <input class="tx" type="text" maxLength={120} value={link.desc} onInput={(e) => set('desc', value(e))} />
        </label>
        <div class="duo">
          <label>
            Grupo
            <select class="tx" value={link.group} onChange={(e) => set('group', value(e))}>
              {GROUPS.map((group) => (
                <option key={group}>{group}</option>
              ))}
            </select>
          </label>
          <label>
            Dados ao vivo
            <select class="tx" value={link.source} onChange={(e) => set('source', value(e))}>
              {SOURCES.map(([id, label]) => (
                <option key={id} value={id}>
                  {label}
                </option>
              ))}
            </select>
          </label>
        </div>
        <label class="ck">
          <input type="checkbox" checked={link.monitor} onChange={(e) => set('monitor', e.currentTarget.checked)} />
          Verificar se está no ar
        </label>
        {error && (
          <p class="er" role="alert">
            {error}
          </p>
        )}
        <div class="ft">
          {initial.id && (
            <button type="button" class="bt del" onClick={onDelete}>
              Excluir
            </button>
          )}
          <button type="button" class="bt" onClick={onClose}>
            Cancelar
          </button>
          <button type="submit" class="bt on">
            Salvar
          </button>
        </div>
      </form>
    </dialog>
  )
}
