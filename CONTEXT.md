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

## System invariants

- Authentication is Google OAuth only; the product does not provide username/password login.
- Region and role access come from authenticated context, never from trusted request fields.
- Risk indicators are decision-support signals, not legal findings.
- Database migrations are forward-only for deployed environments and are not rewritten after release.
- Frontend code is verified by unit tests, static checks, and production builds;
  backend behavior is covered by unit and integration tests.
- Development tools must be available on `PATH`; do not add ad hoc `go get` or `go install` bootstrap paths.
