# Security policy

## Supported versions

Only the latest release receives security fixes. Older releases are not
patched; upgrade to the current version before reporting.

| version | supported |
| ------- | --------- |
| latest release | yes |
| older releases | no |

## Reporting a vulnerability

Please do not open a public issue with exploit details.

Use GitHub's private vulnerability reporting from the repository's
**Security** tab ("Report a vulnerability"). If that option is not
available to you, open an issue titled `security report request` with no
technical details, and a private contact channel will be arranged.

Include in your report:

- the affected version (`flow --version`) and platform,
- a description of the issue and its impact,
- reproduction steps or proof-of-concept code, if you have them.

You can expect an acknowledgment within a few days. Fixes are released as
normal version bumps with a changelog entry; reporters are credited in the
release notes unless they prefer to remain anonymous.

## Scope notes

flow reads OS network counters, enumerates your own processes and sockets
(best-effort, subject to OS permissions), and can optionally make periodic TCP
connections to a configured latency target. It stores a config file,
daily totals, and any custom themes locally. Reports about those behaviors
working as documented on your own machine are not vulnerabilities;
unexpected crashes, unsafe file handling, or ways for one local user to
affect another user's flow data are.
