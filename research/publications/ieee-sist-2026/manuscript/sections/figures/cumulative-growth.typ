#import "@preview/cetz:0.3.4": canvas, draw
#import "@preview/cetz-plot:0.1.1": plot

#canvas({
  import draw: *

  plot.plot(
    size: (6, 3.5),
    x-label: "Year",
    y-label: "Contracts (millions)",
    x-tick-step: 2,
    y-tick-step: 2,
    {
      plot.add(
        (
          (2016, 0.754),
          (2017, 2.365),
          (2018, 3.988),
          (2019, 5.488),
          (2020, 6.968),
          (2021, 8.628),
          (2022, 9.977),
          (2023, 11.062),
          (2024, 11.936),
          (2025, 13.658),
        ),
        style: (stroke: (paint: rgb("#3B82F6"), thickness: 2pt)),
        mark: "o",
        mark-size: 0.1
      )
    }
  )
})
