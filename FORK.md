# This fork

A fork of [yuin/gopher-lua](https://github.com/yuin/gopher-lua), carrying **two changes**: a line
hook, so that a host can stop a Lua program before the instruction on a given source line; and an
inclusive local's first instruction, without which the local a line declares has no name at that
line — exactly where a debugger looks first.

It exists because the editor that uses it (notepad-go) needs a step debugger, and gopher-lua has
the debug library (`debug.getinfo`, `debug.getlocal`, `debug.getstack`) but not `debug.sethook` —
so without this there is no way to learn that execution reached line N. The line of every
instruction is already compiled in (`LFunction.Proto.DbgSourcePositions`, one entry per program
counter), which is why the change is a few lines in the VM loop rather than a new mechanism.

Upstream issue: [yuin/gopher-lua#130](https://github.com/yuin/gopher-lua/issues/130) ("Support
Hooks in GopherLua", open since 2017). That proposal exposes more than this fork does: all four
hook events (`call`, `return`, `line`, `count`), `debug.sethook` to Lua scripts, a `Hooker`
interface and a hook table. This fork deliberately does less — see the note on `debug.sethook`
below.

## The change

Base: `v1.1.2` (upstream's newest tag). Against that tag, the whole difference is:

| file | change |
|---|---|
| `hook.go` | new — `LineHook`, `SetLineHook`, `fireLineHook`, `CurrentLine` (46 lines) |
| `vm.go` | `fireLineHook(L, cf)` after `cf.Pc++` in both interpreter loops (2 lines) |
| `value.go` | three fields on `LState`: `lineHook`, `hookedFrame`, `hookedLine` (3 lines) |
| `function.go` | `LocalName`: `StartPc < pc` → `StartPc <= pc` (1 line + comment) |

### The second change, and why it is here

`LocalName(regno, pc)` counts the locals whose scope covers `pc`, and gopher-lua's range test was
exclusive at the start. PUC Lua's `luaF_getlocalname` is `startpc <= pc && pc < endpc`. With `<`,
the local a line declares is the one name missing at that line's first instruction — measured:

    local name = "world"
    local msg = "hello, " .. name     -- line 2
    print(msg)                        -- line 3: hook here

at the line-3 hook the register holding `msg` already contains `hello, world` (the assignment on
line 2 has run) but `LocalName` answers `(*temporary)`, so a debugger's variable list shows the
value under no name. One character of the range test fixes it. It is a small behaviour change for
every `debug.getlocal` caller, so it was checked against the whole suite: the official Lua 5.1
tests (`_lua5.1-tests`, which include `db.lua`'s `getlocal` checks) pass with it.

The hook is a **Go-side** API (`LState.SetLineHook(func(*LState, *Debug))`) and **`debug.sethook` is
not opened to Lua**. That is deliberate: gopher-lua runs untrusted third-party plugin scripts here,
and a script that can install its own hook machinery or reach the debug library's registry access
is a larger surface than a program that is merely being debugged. The host asks to be told about
lines; the script is not given the same power.

The hook fires once per *line change within a frame* (the same rule as Lua's `LUA_MASKLINE`), from
the VM loop, so it costs one comparison per instruction when no hook is installed
(`lineHook == nil` short-circuits first).

## Tests

    go test ./...

passes, including `script_test.go`, whose `TestGlua` runs `_glua-tests` (with `db.lua`) and whose
`TestLua` runs the official **Lua 5.1 test suite** (`_lua5.1-tests`). Measured 2026-12-04: before
the `LocalName` change `ok 9.826s` for the whole module; with it `ok 10.147s`, no failures either
time. `go test ./...` is the gate for any further change here.

`go vet` reports three findings that are upstream's, not this fork's: `vm.go:1383` and `vm.go:1385`
self-assignments, and `state.go:1549` unreachable code.

## Using it

    require github.com/yuin/gopher-lua v1.1.2
    replace github.com/yuin/gopher-lua => github.com/michibot-ai/gopher-lua <this commit>

Nothing else changes: this fork keeps upstream's module path and its public API, so a program that
used gopher-lua before this fork used it unchanged.

## Keeping up with upstream

Upstream's last push was 2026-04-01 (`v1.1.2`). The changes are confined to the four places above,
so re-basing on a newer upstream is: take upstream, apply `hook.go`, add the two `fireLineHook`
calls, add the three fields, make the range test inclusive. If upstream ever lands #130 itself, this fork should be dropped and
the host moved to whatever API that lands with.
