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
    y-max: 6,
    y-tick-step: none,
    x-tick-step: 2,
    x-min: 2015.5,
    x-max: 2025.5,
    y-ticks: ((1, $10^1$), (2, $10^2$), (3, $10^3$), (4, $10^4$), (5, $10^5$), (6, $10^6$)),
    legend: "south",
    legend-style: (
      stroke: none,
      fill: none,
      item: (spacing: 0.2),
      padding: 0.1,
    ),
    {
      // Order by typical values (high to low) for better legend readability
      plot.add(
        ((2016, lg(2808)), (2017, lg(15247)), (2018, lg(10775)), (2019, lg(30625)), (2020, lg(26323)),
         (2021, lg(101097)), (2022, lg(111536)), (2023, lg(43682)), (2024, lg(117208)), (2025, lg(60126))),
        style: (stroke: (paint: rgb("#84CC16"), thickness: 1.5pt)),
        label: "Joint Tender Participation"
      )
      plot.add(
        ((2016, lg(344)), (2017, lg(517)), (2018, lg(6862)), (2019, lg(8839)), (2020, lg(9280)),
         (2021, lg(52601)), (2022, lg(19567)), (2023, lg(6281)), (2024, lg(24957)), (2025, lg(33344))),
        style: (stroke: (paint: rgb("#8B5CF6"), thickness: 1.5pt)),
        label: "Contract Fragmentation"
      )
      plot.add(
        ((2016, lg(21099)), (2017, lg(4098)), (2018, lg(3177)), (2019, lg(241)), (2020, lg(86)),
         (2021, lg(139)), (2022, lg(81)), (2023, lg(85)), (2024, lg(40)), (2025, lg(147))),
        style: (stroke: (paint: rgb("#EC4899"), thickness: 1.5pt)),
        label: "Anomalous Prices"
      )
      plot.add(
        ((2016, lg(3419)), (2017, lg(5526)), (2018, lg(5302)), (2019, lg(5335)), (2020, lg(8363)),
         (2021, lg(7676)), (2022, lg(8704)), (2023, lg(13071)), (2024, lg(20274)), (2025, lg(20563))),
        style: (stroke: (paint: rgb("#F59E0B"), thickness: 1.5pt)),
        label: "Minimal Dumping"
      )
      plot.add(
        ((2016, lg(1105)), (2017, lg(1595)), (2018, lg(2310)), (2019, lg(1897)), (2020, lg(1955)),
         (2021, lg(2049)), (2022, lg(2757)), (2023, lg(4696)), (2024, lg(6641)), (2025, lg(3318))),
        style: (stroke: (paint: rgb("#EF4444"), thickness: 1.5pt)),
        label: "Excessive Dumping"
      )
      plot.add(
        ((2016, lg(3342)), (2017, lg(5282)), (2018, lg(5943)), (2019, lg(5004)), (2020, lg(3551)),
         (2021, lg(3762)), (2022, lg(2325)), (2023, lg(2585)), (2024, lg(1546)), (2025, lg(3106))),
        style: (stroke: (paint: rgb("#06B6D4"), thickness: 1.5pt)),
        label: "Partnership Intensity"
      )
      plot.add(
        ((2016, lg(972)), (2017, lg(1831)), (2018, lg(2296)), (2019, lg(1877)), (2020, lg(1940)),
         (2021, lg(2612)), (2022, lg(2738)), (2023, lg(4033)), (2024, lg(4147)), (2025, lg(2446))),
        style: (stroke: (paint: rgb("#3B82F6"), thickness: 1.5pt)),
        label: "Contract Value Increase"
      )
      plot.add(
        ((2016, lg(2)), (2017, lg(6)), (2018, lg(50)), (2019, lg(59)), (2020, lg(49)),
         (2021, lg(195)), (2022, lg(764)), (2023, lg(1119)), (2024, lg(832)), (2025, lg(776))),
        style: (stroke: (paint: rgb("#10B981"), thickness: 1.5pt)),
        label: "Accelerated Payment"
      )
    }
  )
})
