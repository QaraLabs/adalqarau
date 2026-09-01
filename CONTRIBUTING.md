# Contributing

Thank you for helping improve AdalQarau. Participation is governed by the
[code of conduct](.github/CODE_OF_CONDUCT.md).

## What is currently welcome

- reproducible bug reports;
- documentation corrections proposed in an issue;
- design discussions and focused feature proposals;
- proposals for risk indicators that state their evidence and limitations;
- private, responsible security reports.

Use the matching issue form where possible. Search existing issues first and
keep each report focused on one problem. For a larger design, open an issue
before preparing implementation work.

## Pull request status

The project does not currently accept unsolicited external code or
documentation pull requests. AdalQarau has five joint licensors and supports
separate commercial licensing. The licensors have not yet published an approved
contributor agreement for third-party copyrightable contributions.

Do not open a pull request unless a maintainer has explicitly requested it and
provided the applicable contribution terms. An invitation to discuss or
prototype a change is not by itself permission to incorporate it. Unsolicited
pull requests may be closed without review. This policy avoids implying a
license grant that has not been agreed; it does not announce or substitute for
a CLA.

## Reporting bugs

Open an issue with:

- the affected version or commit;
- operating system and deployment mode;
- minimal reproduction steps;
- expected and actual behavior;
- sanitized logs or screenshots.

Never include credentials, access tokens, personal data, production procurement records that are not already public, or other sensitive information.

For vulnerabilities, do not open an issue. Follow [`SECURITY.md`](SECURITY.md).

## Design and indicator proposals

A useful proposal explains:

- the user problem and who is affected;
- the smallest useful behavior;
- source-data availability and lawful-use constraints;
- authorization, privacy, and operational implications;
- how the result remains explainable and testable.

An indicator proposal must also describe the rule, evidence shown to a reviewer,
likely false positives, missing-data behavior, and a validation approach. A risk
signal must never be presented as proof of corruption or another legal finding.

## Development environment

Use the repository flake rather than installing Go tools into the module:

```bash
nix develop
pnpm --dir src/frontend install --frozen-lockfile
just generate
just lint
just test
just build
```

`just test` runs backend and frontend unit tests. Frontend verification also
includes type checking, linting, formatting checks, and a production build.

Generated protobuf, Connect, sqlc, and Paraglide output must be regenerated with
the repository commands rather than edited by hand. Released migrations are
forward-only and immutable.

## License

Viewing or discussing the source does not change its license. AdalQarau is distributed under the [PolyForm Noncommercial License 1.0.0](LICENSE). Commercial use requires a [separate written license](COMMERCIAL_LICENSE.md).
