# chainkit

Shared infrastructure for the tools rebuild. The first integration test
exercises the Nessus-to-report chain using the sibling checkouts.

Run the full check from this directory:

```sh
../../refactor/box/run scripts/check.sh
```

The check builds `nessie`, `kb`, and `rpt` from their sibling repositories
into `../bin`, then runs the tests in `chains/`. It needs Go 1.27, Rust 1.99,
Python 3.9 or newer, and jq 1.7 or newer. It uses the checked-in scanner and
KB fixtures, an ephemeral loopback fake KB, and temporary home, cache, and
report directories. No running service, credentials, real scan, or existing
report is needed.

The finding chain checks all 14 fixture results against nine matched findings,
including repeated targets, the omitted zero port and unsupported protocol,
and nested KB provenance. It checks the stored report with `validate` and
`assemble`. A scan truncated by 40 bytes must pass its error problem through
the pipeline, exit nonzero at the writer, and leave both an empty and a
populated report unchanged. A separate scope chain tests the same failure
property and imports all three hosts from the whole scan. The finding writer
also receives real scoped findings followed by the error directly, since the
current scope matcher suppresses findings when an upstream error is present.
