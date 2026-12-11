# Extensions

`Discover` and `Lookup` use `<tool>-<name>` executables from absolute `PATH`
entries, with the first match winning. A `.exe` suffix names the same
extension as the bare file. A caller gives built-ins precedence.
`Describer` asks extensions for their single-line `--describe` answers with
bounded output (1 MiB), a deadline and a private process group killed at the
deadline. `CacheFile` remembers a successful answer until the file's size or
modification time changes. Keep the raw requirements and call
`CheckCompatibility` against the host's version record before listing or
running an extension; a returned error means incompatible or unknown, not
necessarily that it must be prevented from running.

Report is a thin adapter over this package: it supplies `REPORT_BIN`,
`REPORT_REPORT_DIR` and the cache path, and keeps its table and schema hooks.
`chainkit/cli` uses the same discovery, describe and compatibility code.

`Env` sets `<TOOL>_BIN` for callbacks; `Bin` supplies the standalone fallback.
`Exec` replaces the host with the selected extension and preserves its
arguments and streams. Terminal table rendering of extension output needs the
separate child-process path and the terminal package.

## Trust

Extensions are trusted code, not data: they run with the host's own
permissions. `Trust` is the one statement hosts show for extensions, plugins
and chain packs. No sandbox is claimed; install and run only code you trust.
