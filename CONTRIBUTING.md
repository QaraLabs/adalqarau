# Contributing

Thank you for your interest in AdalQarau.

## Current contribution policy

Bug reports, security reports, reproducible diagnostics, documentation feedback, and design discussions are welcome.

The project does not currently accept external code contributions. AdalQarau has five joint licensors and supports separate commercial licensing. A contributor agreement must be approved before third-party code can be incorporated without making the ownership and licensing model ambiguous.

Do not open a pull request containing code until the maintainers have published and requested the applicable contributor agreement. Unsolicited code contributions may be closed without review.

## Reporting bugs

Open an issue with:

- the affected version or commit;
- operating system and deployment mode;
- minimal reproduction steps;
- expected and actual behavior;
- sanitized logs or screenshots.

Never include credentials, access tokens, personal data, production procurement records that are not already public, or other sensitive information.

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

`just test` runs backend unit tests. Frontend verification consists of type checking, linting, formatting checks, and a production build.

## License

Viewing or discussing the source does not change its license. AdalQarau is distributed under the [PolyForm Noncommercial License 1.0.0](LICENSE). Commercial use requires a [separate written license](COMMERCIAL_LICENSE.md).
