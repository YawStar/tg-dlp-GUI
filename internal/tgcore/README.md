# tgcore

A copy of the parts of the **tg-dlp** CLI that this GUI uses directly
(login, session files, password cache, account metadata). They live here so the
GUI builds on its own, without a `replace tg-dlp => ../tg-dlp` line.

| Folder        | Copied from                | Notes                                          |
|---------------|----------------------------|------------------------------------------------|
| `accounts`    | `core/accounts`            | + its test                                     |
| `session`     | `core/session`             | + its test                                     |
| `client`      | `core/client`              |                                                |
| `middlewares` | `core/middlewares`         |                                                |
| `runtime`     | `pkg/runtime/runtime.go`   | only the flags + `DebugLog` (no self-updater)  |
| `telegram`    | `pkg/telegram/helpers.go`  | only the FLOOD_WAIT helpers the middlewares use|

The only change made to these files is the import path (`tg-dlp/...` ->
`tg-dlp_GUI/internal/tgcore/...`).

## Keep in sync with the CLI

The GUI reads and writes the same session file, password cache and `.meta`
file as the `tg-dlp` command line tool. If the CLI changes how it stores any
of these, copy the changed files here again, otherwise a session created by
the GUI may not be readable by the CLI (or the other way round).
