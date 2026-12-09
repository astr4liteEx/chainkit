# Schemas

Add one `schema/<kind>.schema.json` for each kind this tool owns (protocol
P8.1). A kind has one owner; do not redefine another tool's kind. Register
the current version of every owned kind in `SchemaVersions` in
`internal/app/app.go` so `version --json` advertises it.
