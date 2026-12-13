#import "@preview/cetz:0.3.4": canvas, draw

#set align(center)

#canvas(length: 0.85cm, {
  import draw: *

  // Color palette
  let color-external = rgb("#64748b")
  let color-data = rgb("#2563eb")
  let color-business = rgb("#059669")
  let color-api = rgb("#7c3aed")
  let color-ui = rgb("#0891b2")

  // Simple box function
  let draw-box(x, y, w, h, color, label, sublabel: none) = {
    rect((x, y), (x + w, y + h),
         fill: color.lighten(90%),
         stroke: (paint: color, thickness: 1.5pt),
         radius: 0.15)

    content((x + w/2, y + h/2 + (if sublabel != none { 0.12 } else { 0 })),
            text(size: 9pt, weight: "bold", fill: color.darken(20%))[#label])

    if sublabel != none {
      content((x + w/2, y + h/2 - 0.12),
              text(size: 6.5pt, fill: black.lighten(30%))[#sublabel])
    }
  }

  let bw = 3.8  // box width
  let bh = 0.85  // box height
  let hgap = 0.6  // horizontal gap
  let vgap = 0.5  // vertical gap

  // Row 1: GosZakup -> Data Sync
  draw-box(0, 3, bw, bh, color-external, "GosZakup Portal", sublabel: "goszakup.gov.kz")
  draw-box(bw + hgap, 3, bw, bh, color-data, "Data Sync", sublabel: "10-min intervals")

  // Arrow: GosZakup -> Data Sync (horizontal)
  line((bw, 3 + bh/2), (bw + hgap, 3 + bh/2),
       mark: (end: "stealth"), stroke: (thickness: 1.2pt, paint: black.lighten(40%)))

  // Arrow: Data Sync down (vertical)
  let sync-center-x = bw + hgap + bw/2
  line((sync-center-x, 3), (sync-center-x, 3 - vgap),
       mark: (end: "stealth"), stroke: (thickness: 1.2pt, paint: black.lighten(40%)))

  // Row 2: PostgreSQL -> Risk Engine
  draw-box(bw + hgap, 3 - bh - vgap, bw, bh, color-data, "PostgreSQL", sublabel: "14.47M contracts")
  draw-box(0, 3 - bh - vgap, bw, bh, color-business, "Risk Engine", sublabel: "8 indicators")

  // Arrow: PostgreSQL -> Risk Engine (horizontal, right to left)
  let row2-y = 3 - bh - vgap + bh/2
  line((bw + hgap, row2-y), (bw, row2-y),
       mark: (end: "stealth"), stroke: (thickness: 1.2pt, paint: black.lighten(40%)))

  // Arrow: Risk Engine -> REST API (vertical down)
  let risk-center-x = bw/2
  let row3-y = 3 - 2*bh - 2*vgap + bh/2
  line((risk-center-x, 3 - bh - vgap), (risk-center-x, 3 - 2*bh - 2*vgap + bh),
       mark: (end: "stealth"), stroke: (thickness: 1.2pt, paint: black.lighten(40%)))

  // Row 3: REST API -> Web App
  draw-box(0, 3 - 2*bh - 2*vgap, bw, bh, color-api, "REST API", sublabel: "Connect RPC")
  draw-box(bw + hgap, 3 - 2*bh - 2*vgap, bw, bh, color-ui, "Web App", sublabel: "Vue 3 Dashboard")

  // Arrow: REST API -> Web App (horizontal, left to right)
  line((bw, row3-y), (bw + hgap, row3-y),
       mark: (end: "stealth"), stroke: (thickness: 1.2pt, paint: black.lighten(40%)))
})
