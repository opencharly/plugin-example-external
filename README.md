# plugin-example-external

The reference out-of-tree plugin (`verb:externalprobe`).

The plugin's importable provider package serves the `externalprobe` check verb
on the sdk/kit check-verb contract and its self-contained CUE schema. It is
compiled into charly in-process when the candy is listed in `compiled_plugins:`,
or fetched and served out-of-process by `cmd/serve` through `transport.Main` —
the same server and the same `RunVerb` in both placements.

## What it provides

| Capability | Surface |
|---|---|
| `verb:externalprobe` | the `externalprobe:` check verb — a deterministic pass echoing its `marker` |

It is the companion of the built-in `plugin-example`.

## How to use it

Compose the plugin candy in a box or check bed's `candy:` list:

```yaml
- '@github.com/opencharly/plugin-example-external/candy/plugin-example-external:<tag>'
```

Then author the verb in a plan:

```yaml
- check: the externalprobe verb passes
  id: externalprobe-dispatches
  externalprobe: {marker: external-plugin-ok}
  context: [runtime]
```

## Layout

- `candy/plugin-example-external/` — the plugin module: `plugin.go` (the verb
  + `NewCheckVerb()`/`NewMeta()`/`NewServer()`), `cmd/serve/main.go` (the
  out-of-process entrypoint), `schema/externalprobe.cue` (the self-contained
  `#ExternalprobeInput`), `params/cue_types_gen.go`.
- `charly.yml` — the root project manifest (`discover: candy`).
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.

## Related

- Owning skill: `/charly-check:check` — the check verb catalog. This candy
  carries no `skill:` entity of its own; the gap is tracked in
  [opencharly/opencharly#291](https://github.com/opencharly/opencharly/issues/291).
- `/charly-internals:plugin` — the plugin/provider model.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
