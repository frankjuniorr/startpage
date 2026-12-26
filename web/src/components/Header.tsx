import mark from '../assets/mark.svg'
import { WORDMARK } from '../wordmark'

export function Header() {
  return (
    <header class="hd">
      <img src={mark} alt="" />
      <div>
        <svg class="word" viewBox="8 -71 692 73" role="img" aria-label="Homelab">
          {WORDMARK.map(([fill, d]) => (
            <path key={fill} fill={fill} d={d} />
          ))}
        </svg>
        <p class="slg">A floresta como sistema operacional</p>
      </div>
    </header>
  )
}
