# Governance

AdalQarau is maintained by the people listed in [`MAINTAINERS.md`](MAINTAINERS.md).
Maintainers triage issues, review changes, manage releases, and protect the
security and domain invariants of the project.

## Decisions

Routine decisions are made through review by the maintainer responsible for the
affected area. Cross-cutting changes should begin with a public design issue and
seek rough consensus among the affected maintainers. Decisions prioritize:

1. user safety, authorization, privacy, and explainable evidence;
2. compatibility of released contracts and forward-only migrations;
3. correctness and maintainability;
4. a small operational footprint and a clear self-hosting path.

When consensus is not possible, the repository maintainers decide whether and
how a change proceeds. Security incidents and embargoed vulnerabilities may be
handled privately until coordinated disclosure is safe.

## Roles and ownership

Maintainers may update repository policy, merge approved work, and publish
releases within their listed scope. Area ownership is also encoded in
[`CODEOWNERS`](../../.github/CODEOWNERS). New maintainers are added by consensus of the existing
maintainers after sustained, trusted project work; inactive maintainers may be
moved to emeritus status by the same process.

Maintainer status is operational. It does not by itself grant or change
copyright, joint-licensor authority, trademark rights, or commercial-licensing
authority. Those matters remain governed by [`LICENSE`](../../LICENSE),
[`NOTICE`](../../NOTICE), and written agreements.

## Contribution policy

Issues and design discussions are public by default. The current legal boundary
for pull requests is documented in [`CONTRIBUTING.md`](../../CONTRIBUTING.md). A
maintainer cannot waive it merely by approving a technical design.
