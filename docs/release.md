# Releasing chainkit

chainkit is a library, not a command archive. A release is two annotated tags
on one commit: `v0.1.0` for the root module and `tui/v0.1.0` for the nested
`tui` module. The `tui/` prefix is required because `tui` is its own module.

## Before tagging

- Agree the version with the release plan; the first library release is
  `v0.1.0`.
- Release a clean tree. `scripts/check.sh` passes, and `scripts/check-dev.sh`
  passes when the sibling checkouts are present.
- `tui/go.mod` must require the root module at the release version, not a
  `v0.0.0` placeholder; otherwise a consumer of `tui/v0.1.0` cannot resolve
  the root module. Keep the `replace` with `../`: Go ignores it in consumers,
  and chainkit's own `tui` tests need it before the root tag exists.
- Write the annotated tag message with the version, the commit and what the
  release contains.

## Create both tags locally

From the chainkit checkout, at the exact commit to release:

```sh
git tag -a v0.1.0 -m "chainkit v0.1.0" <commit>
git tag -a tui/v0.1.0 -m "chainkit/tui v0.1.0" <commit>
```

Use the same 40-character commit for both tags. Check it before publishing:

```sh
git rev-parse v0.1.0^{commit}
git rev-parse tui/v0.1.0^{commit}
```

Both commands must print that commit. Never move a tag after it is published.

## Publish and pin

Creating and pushing tags is a release-gated action; a packaging or
snapshot check must not do it. On approval, push both tags to the approved
remote and record the tag objects and the full commit SHA.

Consumers then pin the one commit:

- Go modules require `github.com/astr4liteEx/chainkit v0.1.0` and
  `github.com/astr4liteEx/chainkit/tui tui/v0.1.0`.
- Reusable-workflow `uses:` lines use the full 40-character commit SHA from
  those tags, never a branch or a moving tag.

Both tags must point at the same commit so the root and `tui` modules are
always the same code.
