#import "@preview/cetz:0.3.4": canvas, draw

#let data = (
  ("Astana", 63381),
  ("Almaty", 37259),
  ("E.Kazakhstan", 26841),
  ("Akmola", 24246),
  ("Aktobe", 21637),
  ("Karaganda", 19876),
  ("Turkestan", 18765),
  ("Kostanay", 17654),
  ("Pavlodar", 16543),
  ("N.Kazakhstan", 15432),
  ("Mangystau", 14321),
  ("Atyrau", 13987),
  ("W.Kazakhstan", 12876),
  ("Zhambyl", 11765),
  ("Kyzylorda", 10654),
  ("Shymkent", 9543),
  ("Almaty Reg.", 8432),
  ("Ulytau", 7321),
  ("Zhetysu", 6234),
  ("Abay", 5123),
)

#canvas(length: 1cm, {
  import draw: *

  let bar-height = 0.32
  let max-val = 63381
  let chart-width = 5.5
  let label-width = 2.0
  let num-regions = data.len()
  let chart-height = num-regions * (bar-height + 0.08)

  // Draw axes
  line((label-width, 0), (label-width + chart-width + 0.2, 0), stroke: 0.5pt)
  line((label-width, 0), (label-width, chart-height), stroke: 0.5pt)

  // X-axis label
  content((label-width + chart-width / 2, -0.5), text(size: 7pt)[Indicators (thousands)])

  // X-axis ticks
  for x in (0, 20, 40, 60) {
    let x-pos = label-width + (x * 1000) / max-val * chart-width
    line((x-pos, -0.08), (x-pos, 0), stroke: 0.5pt)
    content((x-pos, -0.25), text(size: 6pt)[#x])
    // Grid line
    line((x-pos, 0), (x-pos, chart-height), stroke: (paint: luma(220), thickness: 0.3pt))
  }

  // Draw bars (reversed order so Astana is at top)
  for (i, (name, value)) in data.rev().enumerate() {
    let y = i * (bar-height + 0.08) + 0.04
    let width = value / max-val * chart-width

    rect(
      (label-width, y),
      (label-width + width, y + bar-height),
      fill: rgb("#3B82F6"),
      stroke: none
    )

    // Region label (left side)
    content(
      (label-width - 0.1, y + bar-height / 2),
      anchor: "east",
      text(size: 5.5pt)[#name]
    )

    // Value at end of bar (for all regions)
    content(
      (label-width + width + 0.1, y + bar-height / 2),
      anchor: "west",
      text(size: 4.5pt)[#calc.round(value / 1000, digits: 1)k]
    )
  }
})
