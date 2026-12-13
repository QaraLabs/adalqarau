// ============================================
// IV. ADALQARAU SYSTEM ARCHITECTURE
// ============================================

= AdalQarau System Architecture

AdalQarau monitors GosZakup data using rules rather than machine learning due to: lack of labeled fraud data, need for legal transparency, and real-time performance requirements.

Data retrieval occurs every 10 minutes from GosZakup API. The system implements eight indicators:

#set math.equation(numbering: none)

Contract Value Increase indicator detects situations when contract price increases by more than 15% after signing. This pattern corresponds to common manipulation scheme: companies submit low bids initially, then escalate prices during implementation.

$ delta_V = frac(V_a - V_p, V_p) dot 100%, quad delta_V > 15% $

Here $V_a$ is the actual contract value and $V_p$ is the planned value.

Excessive Dumping indicator marks contracts where final price falls 30% or more below initial estimate. Such significant price reductions may indicate predatory pricing tactics or poor quality delivery.

$ rho = frac(P_0 - P_f, P_0) dot 100%, quad rho >= 30% $

Minimal Dumping indicator applies same calculation but targets small price decreases in range 0-5%. Minor price reductions can signal collusive agreements between bidders creating appearance of competition.

$ rho = frac(P_0 - P_f, P_0) dot 100%, quad 0% <= rho <= 5% $

Variables $P_0$ and $P_f$ represent starting price and final price respectively.

Accelerated Payment indicator identifies cases when payment occurs within 5 days after contract signing. Rapid payments may bypass standard verification procedures.

$ tau = t_p - t_c, quad tau <= 5 $

Variable $tau$ denotes time interval in days between contract signing and payment execution.

Partnership Intensity indicator measures concentration of business relationships between specific buyer-supplier pairs. Alert triggers when 70% or more of either party's contracts involve the same counterparty.

$ I_(b,s) = frac(n_(b,s), max(N_b, N_s)), quad I_(b,s) >= 0.7 and n_(b,s) >= 5 $

Here $n_(b,s)$ is the number of contracts between buyer $b$ and supplier $s$. $N_b$ and $N_s$ are their total contracts.

Joint Tender Participation indicator detects suppliers who frequently submit bids in same tenders. Alert generates when two suppliers participate together in 70% or more of overlapping tenders.

$ J_(i,j) = frac(|T_i inter T_j|, min(|T_i|, |T_j|)), quad J_(i,j) >= 0.7 and |T_i inter T_j| >= 3 $

Sets $T_i$ and $T_j$ contain tenders where suppliers $i$ and $j$ submitted bids.

Anomalous Prices indicator performs comparison of unit prices against market benchmarks. Flag activates when observed price deviates 15% or more from median value.

$ epsilon = frac(|p - tilde(p)|, tilde(p)) dot 100%, quad epsilon >= 15% $

Parameter $p$ represents actual unit price while $tilde(p)$ denotes median price derived from ENS-TRU database or historical records.

Contract Fragmentation indicator searches for artificial splitting of purchases. Some procurement entities divide large purchases into smaller contracts for circumventing regulatory thresholds.

$ F_(b,s,c) = {(v_1, ..., v_k) : forall i, v_i <= V_"th" and t_k - t_1 <= Delta_"max"} $

Threshold values are set as $V_"th" = 3 times 10^6$ KZT and $Delta_"max" = 90$ days. Detection examines contract sequences involving identical buyer, supplier, and procurement category.

@tab:indicators lists all eight indicators with their thresholds.

#figure(
  table(
    columns: 4,
    align: (left, left, center, center),
    table.header(
      [*Indicator*], [*Category*], [*Threshold*], [*Min Value*]
    ),
    [Contract Value Increase], [Price], [$delta_V > 15%$], [10M KZT],
    [Excessive Dumping], [Price], [$rho >= 30%$], [10M KZT],
    [Minimal Dumping], [Price], [$0% <= rho <= 5%$], [10M KZT],
    [Accelerated Payment], [Process], [$tau <= 5$ days], [10M KZT],
    [Partnership Intensity], [Relationship], [$I >= 70%$], [$n >= 5$],
    [Joint Tender Participation], [Relationship], [$J >= 70%$], [$n >= 3$],
    [Anomalous Prices], [Price], [$epsilon >= 15%$], [100K KZT],
    [Contract Fragmentation], [Process], [$V <= 3$M KZT], [$k >= 2$],
  ),
  caption: [Summary of AdalQarau risk indicators with detection thresholds and minimum requirements.],
) <tab:indicators>

@alg:cobidder shows how the Joint Tender Participation detection works. The algorithm finds supplier pairs that bid together too often.

#figure(
  align(left)[
    #set text(size: 9pt)
    #block(
      fill: luma(248),
      inset: 10pt,
      radius: 4pt,
      width: 100%,
      [
        *Algorithm 1:* Joint Tender Participation Detection \
        *Input:* Set of tenders $T$, threshold $theta = 0.7$, min shared $k = 3$ \
        *Output:* Set of suspicious supplier pairs $S$

        1: *for each* tender $t in T$ *do* \
        2: #h(1em) Extract supplier set $P_t$ from bids \
        3: *end for* \
        4: Build inverted index: $I[s] arrow.l {t : s in P_t}$ \
        5: *for each* supplier pair $(s_i, s_j)$ where $i < j$ *do* \
        6: #h(1em) $"shared" arrow.l I[s_i] inter I[s_j]$ \
        7: #h(1em) *if* $|"shared"| >= k$ *then* \
        8: #h(2em) $J arrow.l |"shared"| / min(|I[s_i]|, |I[s_j]|)$ \
        9: #h(2em) *if* $J >= theta$ *then* \
        10: #h(3em) $S arrow.l S union {(s_i, s_j, J, "shared")}$ \
        11: #h(2em) *end if* \
        12: #h(1em) *end if* \
        13: *end for* \
        14: *return* $S$
      ]
    )
  ],
  caption: [Joint Tender Participation detection algorithm using set intersection.],
) <alg:cobidder>
