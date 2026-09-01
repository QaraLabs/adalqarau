# Maintainers

| Maintainer                                                 | Scope                                   |
| ---------------------------------------------------------- | --------------------------------------- |
| [@RomanVassilchenko](https://github.com/RomanVassilchenko) | Backend and repository-wide maintenance |
| [@wsehl](https://github.com/wsehl)                         | Frontend and GitHub configuration       |

Area review ownership is enforced by [`.github/CODEOWNERS`](../../.github/CODEOWNERS).
For ordinary questions and proposals, use the repository issue forms rather
than contacting maintainers directly. Security and conduct reports use their
documented private channels.

Maintainers are operational stewards. The joint licensors and copyright notice
are listed separately in [`NOTICE`](../../NOTICE); being a maintainer does not imply
authority to act for every licensor.

## Merge policy

Merge pull requests into `trunk` with squash merge and delete their head branch
after the merge. Keep only branches that are part of the active release or
deployment workflow; short-lived feature, fix, documentation, test, and
automation branches must not accumulate after their work is complete.
