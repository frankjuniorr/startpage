import { useCallback, useEffect, useRef, useState } from 'preact/hooks'

import { getLinks, getLive, putLinks, type Link, type LinkList, type Live } from './api'

export function useClock() {
  const [now, setNow] = useState(() => new Date())
  useEffect(() => {
    const t = setInterval(() => setNow(new Date()), 1000)
    return () => clearInterval(t)
  }, [])
  return now
}

/** Polls the live data; `failed` means the Startpage API itself is unreachable. */
export function useLive() {
  const [live, setLive] = useState<Live | null>(null)
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>
    let stopped = false
    const poll = async () => {
      let next = 15000
      try {
        const data = await getLive()
        if (stopped) return
        setLive(data)
        setFailed(false)
        if (!data.ready) next = 1500
      } catch {
        if (stopped) return
        setFailed(true)
      }
      timer = setTimeout(poll, next)
    }
    void poll()
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [])
  return { live, failed }
}

const CACHE = 'startpage.links'

const cached = (): LinkList => {
  try {
    return JSON.parse(localStorage.getItem(CACHE) ?? '') as LinkList
  } catch {
    return { revision: 0, links: [] }
  }
}

export interface Notice {
  text: string
  undo?: Link[]
}

/**
 * The link list. The last one seen is kept in the browser so the page draws at once
 * (and still has its links when the server is down). Writes are queued, so quick
 * successive changes never conflict with each other.
 */
export function useLinks() {
  const [list, setList] = useState<LinkList>(cached)
  const [notice, setNotice] = useState<Notice | null>(null)
  const revision = useRef(list.revision)
  const queue = useRef(Promise.resolve())
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)

  const accept = useCallback((next: LinkList) => {
    revision.current = next.revision
    setList(next)
    try {
      localStorage.setItem(CACHE, JSON.stringify(next))
    } catch {
      // private mode: the cache is only a convenience
    }
  }, [])

  const show = useCallback((next: Notice) => {
    clearTimeout(timer.current)
    setNotice(next)
    timer.current = setTimeout(() => setNotice(null), 6000)
  }, [])

  const reload = useCallback(() => getLinks().then(accept), [accept])

  useEffect(() => {
    reload().catch(() => {})
    // Another device may have edited the list while this tab was in the background.
    const onVisible = () => document.visibilityState === 'visible' && reload().catch(() => {})
    document.addEventListener('visibilitychange', onVisible)
    return () => document.removeEventListener('visibilitychange', onVisible)
  }, [reload])

  const save = useCallback(
    (links: Link[], message?: Notice) => {
      setList((current) => ({ ...current, links }))
      if (message) show(message)
      queue.current = queue.current.then(async () => {
        try {
          accept(await putLinks({ revision: revision.current, links }))
        } catch (error) {
          show({ text: (error as Error).message })
          await reload().catch(() => {})
        }
      })
    },
    [accept, reload, show],
  )

  return { links: list.links, save, notice, dismiss: () => setNotice(null) }
}
