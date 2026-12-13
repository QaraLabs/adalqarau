// ============================================
// IV. ADALQARAU SYSTEM ARCHITECTURE
// ============================================

= AdalQarau System Architecture

AdalQarau monitors GosZakup data using rules rather than machine learning due to: lack of labeled fraud data, need for legal transparency, and real-time performance requirements. Data retrieval occurs every 10 minutes.

#set math.equation(numbering: none)

The system implements eight indicators:

Contract Value Increase detects price increases >15% after signing:
$ delta_V = frac(V_a - V_p, V_p) dot 100%, quad delta_V > 15% $
where $V_a$ is actual value and $V_p$ is planned value.

Excessive Dumping flags prices ≥30% below estimates, Minimal Dumping targets 0-5% drops:
$ rho = frac(P_0 - P_f, P_0) dot 100% $
where $P_0$ is starting price and $P_f$ is final price.

Accelerated Payment identifies payments within 5 days ($tau = t_p - t_c$, $tau <= 5$).

Partnership Intensity flags when ≥70% of contracts involve same counterparty:
$ I_(b,s) = frac(n_(b,s), max(N_b, N_s)), quad I_(b,s) >= 0.7 and n_(b,s) >= 5 $

Joint Tender Participation detects suppliers bidding together in ≥70% of tenders:
$ J_(i,j) = frac(|T_i inter T_j|, min(|T_i|, |T_j|)), quad J_(i,j) >= 0.7 and |T_i inter T_j| >= 3 $

Anomalous Prices flags ≥15% deviation from median:
$ epsilon = frac(|p - tilde(p)|, tilde(p)) dot 100%, quad epsilon >= 15% $

Contract Fragmentation detects splitting into contracts ≤3M KZT within 90 days ($F_(b,s,c) = {(v_1, ..., v_k) : forall i, v_i <= V_"th" and t_k - t_1 <= Delta_"max"}$).

@tab:indicators summarizes all thresholds.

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

Joint Tender Participation detection algorithm (Algorithm 1) identifies supplier pairs bidding together frequently by computing overlap ratio $J_(i,j) = |T_i inter T_j|/min(|T_i|, |T_j|)$ where $T_i$ and $T_j$ are tender sets for suppliers $i$ and $j$.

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
        *Input:* Tenders $T$, $theta = 0.7$, $k = 3$ | *Output:* Pairs $S$ \
        Build inverted index $I[s] = {t : s in P_t}$ for each supplier \
        For each pair $(s_i, s_j)$: compute shared tenders, if $|"shared"| >= k$ and $J >= theta$ add to $S$
      ]
    )
  ],
  caption: [Joint Tender Participation detection algorithm.],
) <alg:cobidder>
