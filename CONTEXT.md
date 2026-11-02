# Domain context

AdalQarau analyzes Kazakhstan public procurement data and produces evidence-backed corruption-risk signals for analysts and administrators.

## Terms

- **Contract** — a public procurement agreement, including its amount, financial year, trade method, customer, supplier, and amendment chain.
- **Customer** — the organization purchasing goods, works, or services.
- **Supplier** — the company supplying goods, works, or services.
- **BIN** — the business identification number used to identify a customer or supplier.
- **Tender** — a procurement procedure in which suppliers participate.
- **Trade method** — the procedure used to conduct a procurement.
- **ENSTRU** — the classifier for goods, works, and services used to compare procurement items.
- **Risk indicator** — an analytical signal requiring human review; it is not proof of corruption or another legal violation.
- **Evidence** — contracts, plans, payments, participants, and calculated metrics that explain a risk indicator.
- **Suspicious contract** — a contract prioritized for review using a risk score and contributing factors.
- **Joint bidders** — groups of companies that repeatedly participate in the same tenders and may warrant collusion analysis.
- **Company report** — an asynchronously generated report containing company-level indicator evidence.
- **Unload** — an asynchronously generated Excel export with a tracked lifecycle.
- **Regional access** — authorization restricting a user to approved Kazakhstan regions.
- **Build** — one frozen, self-contained set of facts and indicator results in the analytics service; queries read the published build.

## System invariants

- Authentication is Google OAuth only; the product does not provide username/password login.
- Region and role access come from authenticated context, never from trusted request fields.
- Risk indicators are decision-support signals, not legal findings.
- Time ranges are half-open in code: `[from; before)`. A range a person gives
  in dates, "10 to 21 October", includes its last day and means
  `[10 Oct 00:00; 22 Oct 00:00)` in Asia/Almaty. The zone is named, never an
  offset: Kazakhstan moved from UTC+6 to UTC+5 on 1 March 2024. The end is
  advanced by a calendar day, not by 24 hours. A range given in smaller units
  is taken exactly as given and its end is never widened.
- The inclusive form exists only where people read or type dates: the
  interface, shareable URLs, exports, reports, and notifications. It is
  converted once, on the way in or out. API fields are half-open calendar
  dates, the backend turns them into instants in one place, and everything
  below it (services, SQL, the analytics service) carries instants. A field name says which
  bound it is: `_from` and `_before` for half-open, `_through` only for an
  inclusive end.
- A calendar day, month, or year derived from an instant is derived in
  Asia/Almaty.
- Database migrations are forward-only for deployed environments and are not rewritten after release.
- Frontend code is verified by unit tests, static checks, and production builds;
  backend behavior is covered by unit and integration tests.
- Development tools must be available on `PATH`; do not add ad hoc `go get` or `go install` bootstrap paths.
