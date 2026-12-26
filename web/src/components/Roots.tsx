// The mycelium: a bundle of five curves from the search box down to each column.
const COLUMNS = [0, 26, 52, 78]
const STRANDS = [
  [60, 3, 1],
  [70, 1.2, 0.6],
  [50, 1.2, 0.6],
  [82, 1, 0.35],
  [38, 1, 0.35],
]

export function Roots() {
  return (
    <svg class="rt" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
      <defs>
        <linearGradient id="rg" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="0" y2="100">
          <stop offset="0" stop-color="#C6FF6B" />
          <stop offset="1" stop-color="#35DB86" />
        </linearGradient>
      </defs>
      <g fill="none" stroke="url(#rg)">
        {COLUMNS.flatMap((x) =>
          STRANDS.map(([y, width, opacity]) => (
            <path
              key={`${x}-${y}`}
              vector-effect="non-scaling-stroke"
              d={`M50 0C50 ${y} ${x} ${100 - y} ${x} 100`}
              stroke-width={width}
              opacity={opacity}
            />
          )),
        )}
      </g>
    </svg>
  )
}
