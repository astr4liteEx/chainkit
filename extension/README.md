# Extensions

`Discover` and `Lookup` use `<tool>-<name>` executables from absolute `PATH`
entries, with the first match winning. A caller gives built-ins precedence.
`Describer` asks extensions for their single-line `--describe` answers with
bounded output and a deadline. Keep the raw requirements and call
`CheckCompatibility` against the host's version record before listing or
running an extension; a returned error means incompatible or unknown, not
necessarily that it must be prevented from running.

`Env` sets `<TOOL>_BIN` for callbacks; `Bin` supplies the standalone fallback.
`Exec` replaces the host with the selected extension and preserves its
arguments and streams. Terminal table rendering of extension output needs the
separate child-process path and the terminal package.
