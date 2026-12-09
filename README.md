# chainkit

Shared infrastructure for the tools rebuild. The first integration test
exercises the Nessus-to-report chain using the sibling checkouts.

Run the full check from this directory:

```sh
../../refactor/box/run scripts/check.sh
```

The check builds `nessie`, `kb`, and `rpt` from their sibling repositories
into `../bin`, then runs the tests in `chains/`. It needs Go 1.27, Rust 1.99,
Python 3, and jq 1.7 or newer. It uses the checked-in scanner and KB fixtures,
an ephemeral loopback fake KB, and temporary home, cache, and report directories.
No running service, credentials, real scan, or existing report is needed.
