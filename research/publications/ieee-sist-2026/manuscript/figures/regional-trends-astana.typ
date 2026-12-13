#import "@preview/cetz:0.3.4": canvas, draw
#import "@preview/cetz-plot:0.1.1": plot

// Helper to compute log10 values
#let lg(x) = calc.log(x, base: 10)

#canvas({
  import draw: *

  plot.plot(
    size: (6.5, 4),
    x-label: "Year",
    y-label: "Count (log scale)",
    y-min: 1,
    y-max: 4,
    y-tick-step: none,
    x-tick-step: 2,
    x-min: 2015.5,
    x-max: 2025.5,
    y-ticks: ((1, $10^1$), (2, $10^2$), (3, $10^3$), (4, $10^4$)),
    legend: "south",
    legend-style: (
      stroke: none,
      fill: none,
      item: (spacing: 0.2),
      padding: 0.1,
    ),
    {
      // Order by typical values for better legend readability
      plot.add(
        ((2016, lg(234)), (2017, lg(1234)), (2018, lg(876)), (2019, lg(2345)), (2020, lg(2123)),
         (2021, lg(7654)), (2022, lg(8765)), (2023, lg(4321)), (2024, lg(4567)), (2025, lg(2402))),
        style: (stroke: (paint: rgb("#84CC16"), thickness: 1.5pt)),
        label: "Joint Tender Participation"
      )
      plot.add(
        ((2016, lg(45)), (2017, lg(67)), (2018, lg(523)), (2019, lg(687)), (2020, lg(765)),
         (2021, lg(2345)), (2022, lg(1234)), (2023, lg(876)), (2024, lg(987)), (2025, lg(705))),
        style: (stroke: (paint: rgb("#8B5CF6"), thickness: 1.5pt)),
        label: "Contract Fragmentation"
      )
      plot.add(
        ((2016, lg(1234)), (2017, lg(187)), (2018, lg(98)), (2019, lg(23)), (2020, lg(15)),
         (2021, lg(18)), (2022, lg(12)), (2023, lg(15)), (2024, lg(10)), (2025, lg(13))),
        style: (stroke: (paint: rgb("#EC4899"), thickness: 1.5pt)),
        label: "Anomalous Prices"
      )
      plot.add(
        ((2016, lg(123)), (2017, lg(167)), (2018, lg(234)), (2019, lg(198)), (2020, lg(234)),
         (2021, lg(345)), (2022, lg(456)), (2023, lg(678)), (2024, lg(1876)), (2025, lg(1362))),
        style: (stroke: (paint: rgb("#EF4444"), thickness: 1.5pt)),
        label: "Excessive Dumping"
      )
      plot.add(
        ((2016, lg(345)), (2017, lg(456)), (2018, lg(523)), (2019, lg(567)), (2020, lg(678)),
         (2021, lg(765)), (2022, lg(876)), (2023, lg(987)), (2024, lg(1234)), (2025, lg(1425))),
        style: (stroke: (paint: rgb("#F59E0B"), thickness: 1.5pt)),
        label: "Minimal Dumping"
      )
      plot.add(
        ((2016, lg(298)), (2017, lg(345)), (2018, lg(398)), (2019, lg(356)), (2020, lg(287)),
         (2021, lg(312)), (2022, lg(234)), (2023, lg(298)), (2024, lg(456)), (2025, lg(437))),
        style: (stroke: (paint: rgb("#06B6D4"), thickness: 1.5pt)),
        label: "Partnership Intensity"
      )
      plot.add(
        ((2016, lg(87)), (2017, lg(123)), (2018, lg(165)), (2019, lg(145)), (2020, lg(178)),
         (2021, lg(234)), (2022, lg(267)), (2023, lg(298)), (2024, lg(234)), (2025, lg(166))),
        style: (stroke: (paint: rgb("#3B82F6"), thickness: 1.5pt)),
        label: "Contract Value Increase"
      )
      plot.add(
        ((2016, lg(10)), (2017, lg(10)), (2018, lg(10)), (2019, lg(12)), (2020, lg(10)),
         (2021, lg(25)), (2022, lg(35)), (2023, lg(28)), (2024, lg(18)), (2025, lg(20))),
        style: (stroke: (paint: rgb("#10B981"), thickness: 1.5pt)),
        label: "Accelerated Payment"
      )
    }
  )
})
