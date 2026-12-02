// Sample recipes have no photos, so each gets a generated illustration (an inline SVG
// data URI). It needs no network, never 404s, and is obviously a stand-in.

const PALETTE: ReadonlyArray<readonly [string, string]> = [
  ['#FDBA74', '#C2410C'],
  ['#FCD34D', '#B45309'],
  ['#BEF264', '#4D7C0F'],
  ['#FDA4AF', '#BE123C'],
  ['#A5B4FC', '#4338CA'],
  ['#99F6E4', '#0F766E'],
]

export function placeholderImage(seed: string, glyph: string): string {
  let h = 0
  for (const ch of seed) h = (h * 31 + ch.charCodeAt(0)) >>> 0
  const [light, dark] = PALETTE[h % PALETTE.length]!
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 600" preserveAspectRatio="xMidYMid slice">
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="${light}"/><stop offset="1" stop-color="${dark}"/></linearGradient></defs>
<rect width="800" height="600" fill="url(#g)"/>
<circle cx="400" cy="300" r="210" fill="#ffffff" fill-opacity=".22"/>
<circle cx="400" cy="300" r="150" fill="#ffffff" fill-opacity=".28"/>
<text x="400" y="352" font-size="170" text-anchor="middle">${glyph}</text></svg>`
  return `data:image/svg+xml;utf8,${encodeURIComponent(svg)}`
}
