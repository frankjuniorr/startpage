// Bundled icons by name, or the https address of an icon the app serves itself. A link without one draws its initial.
const PNG = new Set(['glances', 'argocd', 'garage', 'wikijs', 'kestra'])

export const iconURL = (name: string) => {
  if (!name || name.startsWith('https://')) return name
  return `/icons/${name}.${PNG.has(name) ? 'png' : 'svg'}`
}
