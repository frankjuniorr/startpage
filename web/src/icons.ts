// Bundled icons by name. A link without one draws its initial.
const PNG = new Set(['glances', 'argocd', 'garage', 'wikijs'])

export const iconURL = (name: string) => (name ? `/icons/${name}.${PNG.has(name) ? 'png' : 'svg'}` : '')
