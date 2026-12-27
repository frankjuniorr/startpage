import { useCallback, useEffect, useState } from 'preact/hooks'

import { askSummary, getDashboard, type Dashboard as Data, type Item, type Machine, type Usage } from '../api'
import { Header } from '../components/Header'

const GIB = 1024 ** 3
const percent = (u: Usage) => (u.total ? (u.used / u.total) * 100 : 0)
const gib = (u: Usage) => {
  const n = (v: number) => (v / GIB).toLocaleString('pt-BR', { maximumFractionDigits: v < 10 * GIB ? 1 : 0 })
  return `${n(u.used)} de ${n(u.total)} GiB`
}
const uptime = (s: number) => (s >= 86400 ? `${Math.floor(s / 86400)} d ${Math.floor((s % 86400) / 3600)} h` : `${Math.floor(s / 3600)} h`)

/** Colour and word change together, so a full machine never depends on colour alone. */
function Meter({ label, value, detail }: { label: string; value: number; detail?: string }) {
  const level = value >= 90 ? 'crit' : value >= 75 ? 'alto' : ''
  return (
    <div class={`md ${level}`}>
      <p>
        <span>{label}</span>
        <b>
          {level && <em>{level === 'crit' ? 'crítico' : 'alto'} </em>}
          {Math.round(value)}%
        </b>
      </p>
      <div class="bar" role="meter" aria-label={label} aria-valuenow={Math.round(value)} aria-valuemin={0} aria-valuemax={100}>
        <i style={{ width: `${Math.min(value, 100)}%` }} />
      </div>
      {detail && <small>{detail}</small>}
    </div>
  )
}

function Card({ machine: m, extra }: { machine: Machine; extra?: string }) {
  const facts = [m.cores && `${m.cores} vCPU`, m.uptime && `ligado há ${uptime(m.uptime)}`, extra].filter(Boolean)
  return (
    <article class="cd">
      <h3>
        {m.name}
        {!m.running && <span>desligada</span>}
      </h3>
      {facts.length > 0 && <p class="sub">{facts.join(' · ')}</p>}
      {m.running && (
        <>
          <Meter label="CPU" value={m.cpu} />
          <Meter label="Memória" value={percent(m.memory)} detail={gib(m.memory)} />
        </>
      )}
    </article>
  )
}

const Section = ({ title, note, list }: { title: string; note?: string; list: Machine[] }) =>
  list.length === 0 ? null : (
    <section class="ds">
      <h2>{title}</h2>
      {note && <p class="sub">{note}</p>}
      <div class="grid">
        {list.map((m) => (
          <Card key={m.name} machine={m} />
        ))}
      </div>
    </section>
  )

const Things = ({ title, items, on, off, empty }: { title: string; items: Item[]; on: string; off: string; empty: string }) => (
  <article class="cd">
    <h3>{title}</h3>
    {items.length === 0 && <p class="sub">{empty}</p>}
    <ul>
      {items.map((item) => (
        <li key={item.name} class={item.on ? 'on' : ''}>
          <span>{item.name}</span>
          <b>{item.detail || (item.on ? on : off)}</b>
        </li>
      ))}
    </ul>
  </article>
)

/** What the house agent says. The server decides whether it really needs to ask again. */
function Agent() {
  const [answer, setAnswer] = useState<{ text: string; at: string }>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const ask = useCallback((force: boolean) => {
    setBusy(true)
    askSummary(force)
      .then(
        (a) => {
          setAnswer(a)
          setError('')
        },
        (e: Error) => setError(e.message),
      )
      .finally(() => setBusy(false))
  }, [])
  useEffect(() => ask(false), [ask])

  return (
    <article class="cd zen" aria-busy={busy}>
      <h3>
        O que o Zen diz
        <button type="button" class="bt" disabled={busy} onClick={() => ask(true)}>
          {busy ? 'Perguntando…' : 'Perguntar de novo'}
        </button>
      </h3>
      {answer && <p class="fala">{answer.text}</p>}
      {answer && <p class="sub">Respondido às {new Date(answer.at).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}</p>}
      {error && (
        <p class="er" role="alert">
          {error}
        </p>
      )}
    </article>
  )
}

export function Dashboard({ onBack }: { onBack: () => void }) {
  const [data, setData] = useState<Data>()
  const [failed, setFailed] = useState(false)
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>
    let stopped = false
    const poll = async () => {
      try {
        const next = await getDashboard()
        if (stopped) return
        setData(next)
        setFailed(false)
      } catch {
        if (stopped) return
        setFailed(true)
      }
      timer = setTimeout(poll, 15000)
    }
    void poll()
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [])

  return (
    <div class="pg">
      <div class="bg" />
      <Header />
      <button type="button" class="bt vt" onClick={onBack}>
        Voltar
      </button>
      <main class="dash">
        <h1>Dashboard</h1>
        {failed && (
          <p class="er" role="alert">
            O servidor não respondeu{data ? '; os números abaixo são os últimos recebidos' : ''}.
          </p>
        )}
        {!data && !failed && <p class="sub">Lendo o homelab…</p>}
        {data && (
          <>
            <section class="ds">
              <h2>Casa</h2>
              {data.home ? (
                <div class="grid casa">
                  <Agent />
                  <Things title="Pessoas" items={data.home.people} on="em casa" off="fora" empty="Ninguém cadastrado." />
                  <Things title="Luzes" items={data.home.lights} on="acesa" off="apagada" empty="Nenhuma luz." />
                  <Things title="Tocando" items={data.home.playing} on="tocando" off="" empty="Nada tocando." />
                </div>
              ) : (
                <p class="sub">Sem dados do Home Assistant.</p>
              )}
            </section>
            {data.hosts.length > 0 && (
              <section class="ds">
                <h2>OptiPlex · Proxmox</h2>
                <div class="grid">
                  {data.hosts.map((m) => (
                    <Card key={m.name} machine={m} />
                  ))}
                  <article class="cd">
                    <h3>Armazenamento</h3>
                    {data.storages.map((s) => (
                      <Meter key={s.name} label={s.name} value={percent(s)} detail={gib(s)} />
                    ))}
                  </article>
                </div>
              </section>
            )}
            <Section title="Máquinas virtuais" note="Vistas pelo Proxmox: a memória inclui o cache de cada VM." list={data.vms} />
            <Section title="Cluster Kubernetes" list={data.cluster} />
            <Section title="Netuno por dentro" list={data.others} />
            {data.hosts.length + data.cluster.length + data.others.length === 0 && <p class="sub">Sem dados das máquinas.</p>}
          </>
        )}
      </main>
    </div>
  )
}
