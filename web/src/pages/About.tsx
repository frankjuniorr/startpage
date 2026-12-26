import { useEffect, useState } from 'preact/hooks'

import { getVersion } from '../api'
import icon from '../assets/home-icon.svg'
import { Header } from '../components/Header'

export function About({ onBack }: { onBack: () => void }) {
  const [api, setAPI] = useState('')
  useEffect(() => {
    getVersion().then((v) => setAPI(v.version), () => setAPI('indisponível'))
  }, [])
  const built = new Date(__BUILD_DATE__).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' })

  return (
    <div class="pg ab">
      <Header />
      <button type="button" class="bt vt" onClick={onBack}>
        Voltar
      </button>
      <main class="abm">
        <div class="ico">
          <div class="ane" />
          <img src={icon} alt="Ícone da home: uma casa com telhado em ponta de folha e uma árvore dentro" />
        </div>
        <div class="tx2">
          <h1>home</h1>
          <p>No Homelab, a floresta é o sistema operacional. As máquinas são a raiz e sustentam tudo o que cresce em cima. A rede é o micélio, que corre por baixo da terra e leva sinal de um canto ao outro.</p>
          <p>Cada mudança no Git abre um ramo, cada release fecha mais um anel no tronco, e cada serviço no ar é uma folha aberta para a luz.</p>
          <p>A home é a clareira. É onde você chega, vê que horas são e percebe, num olhar, se a floresta está bem.</p>
          <div class="ver">
            <b>v{__VERSION__}</b>
            <span>
              API {api}, {built}
            </span>
          </div>
        </div>
      </main>
    </div>
  )
}
