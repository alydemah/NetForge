import type { Core } from 'cytoscape'

export function exportCytoscapeSVG(cy: Core): string {
  const svg = cy.svg({
    full: true,
    scale: 2,
    bg: '#020617',
  })
  return svg
}

export function exportCytoscapePNG(cy: Core): Promise<Blob> {
  return new Promise((resolve) => {
    const png = cy.png({
      full: true,
      scale: 2,
      bg: '#020617',
      output: 'blob',
    })
    resolve(png as unknown as Blob)
  })
}

export function downloadFile(data: Blob | string, filename: string, type: string) {
  const blob = typeof data === 'string' ? new Blob([data], { type }) : data
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}
