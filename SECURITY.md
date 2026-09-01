# Security policy

## Reporting a vulnerability

Do not report suspected vulnerabilities in a public issue.

Use GitHub's private vulnerability reporting for this repository. Include the affected version, impact, prerequisites, reproduction steps, and any proposed mitigation. Remove credentials, personal data, and unrelated production data from all evidence.

If private vulnerability reporting is not available, email
[roman.vassilchenko.work@gmail.com](mailto:roman.vassilchenko.work@gmail.com)
with `AdalQarau security` in the subject. Do not send live credentials; use a
revocable proof or coordinate a safer transfer channel first.

The maintainers will acknowledge a complete report, assess severity, and coordinate remediation and disclosure. Response and fix timelines depend on impact and reproducibility; no fixed service-level agreement is offered.

## Supported versions

Security fixes target `trunk` and the latest published backend and frontend
releases. Older releases are unsupported unless maintainers explicitly announce
an exception in a security advisory. Reports should therefore be reproduced on
the latest release when possible.

| Surface | Supported |
| --- | --- |
| `trunk` | Yes |
| Latest backend release | Yes |
| Latest frontend release | Yes |
| Older releases | No |

## Scope

Reports are welcome for the backend, frontend, protobuf contracts, build and deployment configuration, authentication, authorization, data isolation, exports, and dependency supply chain.

Testing must remain non-destructive and comply with the repository license and applicable law. Do not access data belonging to other users, disrupt production, perform denial-of-service testing, or retain sensitive data.

## Disclosure process

Maintainers will validate the report, determine affected versions, prepare a
fix, and coordinate publication of a GitHub security advisory. Please keep the
report private until the advisory is published or the maintainers agree that it
can be disclosed. Credit is offered when requested and legally permissible.

The policy does not authorize testing against production or third-party systems
and does not create a bug-bounty or service-level commitment.
