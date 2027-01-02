# AGENTS.md

Go CLI (cobra) that wraps Kind + Goja to run a local Kubernetes dev cluster with a
zot pull-through cache. Module `github.com/torloejborg/easykube`. Entry: `main.go` -> `cmd.Execute()`.

## Commands

- Build: `go build` (binary `easykube` lands in repo root; gitignored). CI does `go build ./... && go vet ./... && go test -count=1 ./...` + golangci-lint on Go 1.27.
- Test: `go test ./...`; single package `go test ./pkg/ez/...`. Tests are offline: they use `afero.NewMemMapFs()` and gomock mocks, no docker/kind needed.
- Lint: `make lint` (go vet + golangci-lint, config in `.golangci.yml`).
- Regenerate mocks after editing `pkg/core/interfaces.go`: `make mock` (mockgen, output `mock/m_interfaces.go`).
- Nix dev shells: `nix develop` (default, includes prebuilt binary + completion), `nix develop .#light` (toolchain only), `nix develop .#docs` (adds hugo/plantuml). After changing dependencies: `make gomod2nix` to refresh `gomod2nix.toml` — the flake build consumes it, so a stale file breaks `nix build`.

## Code layout

- `cmd/` — cobra commands. Pattern: `foo.go` holds the command + wires a `EasyKubeFactory` (`foo_actual.go` holds the real task implementations). Version comes from linker flag `-X .../pkg/vars.Version` (see Makefile).
- `pkg/core` — interfaces (`interfaces.go` is the mockgen source), addon/stack model, dependency resolver, task manager.
- `pkg/ez` — implementations: config, container runtime (docker/podman), k8s utils, addon reader.
- `pkg/js` — goja scripting runtime; each `ek_*.go` exposes an addon API function *and* its `DocumentedFunction` doc entry. All doc entries are aggregated by `AllDocumentedFunctions()` in `pkg/js/all.go`.
- `pkg/repl` — the interactive `easykube repl` session: readline loop over a long-lived goja runtime, multi-line completeness scanner, meta commands (`:help :load :addons :config :clear :run :quit`), tab completion built from the doc registry and addon names. `:load <addon>` runs whole addons through fresh `JsUtils` contexts like `add` does; the `_repl` JS global mirrors the meta commands.
- `pkg/resources/data` — embedded templates (cluster/zot/skaffold configs, TS/markdown schema templates).
- `test_addons/` — fixture addons (broken, circular, diamond, exec, portconfig, `__jslib`) used by tests; `test/` has shared mock helpers.

## Error handling conventions

- `pkg/` functions return errors; `panic` and `os.Exit` are forbidden there
  (enforced by forbidigo, see `.golangci.yml`). `os.Exit` is legal in exactly one
  place: `cmd.Execute`.
- **The one exception is the goja boundary**: the native addon functions bound in
  `pkg/js` signal failures by panicking (string or error); `ExecAddonScript` and
  the REPL recover them and render `SourceError`s with source excerpts. The
  contract is documented on `ConfigureEasykubeScript` in `pkg/js/easykube.go`.
- `pkg/core/cobra_command_helper.go` is exempted: its panics only fire after a
  `Flags().Lookup` guard (a programming error, not a runtime condition).
- Error idiom: wrap with context — `fmt.Errorf("failed to x %s: %w", name, err)`;
  sentinels wrap the same way (`fmt.Errorf("%w: ...", ErrFoo, ...)`). Compare
  with `errors.Is`/`errors.As`, never `err.Error() ==`.

## Generated artifacts (don't hand-edit)

- `easykube.d.ts` (repo root, gitignored) and the JS API markdown reference are generated:
  `go run . schema [-n easykube.d.ts | --format md]`. Adding a new `ek_*` function requires appending its doc entry to the list in `pkg/js/all.go` (the same list powers the REPL's `help` and tab completion).
- Docs site: `make docs` (alias of `make hugo`) — runs `go run . schema --format md` into `documentation/markdown/content/js_reference/easykube.md` (the generator emits hugo frontmatter), then builds hugo from `documentation/markdown` into `documentation/site` (`docs` is a symlink to it). Hugo comes from `nix develop .#docs`; the built site is committed and served by github pages under `/easykube/`, hence `relativeURLs` throughout.
- Docs theme: [plume](https://themes.gohugo.io/themes/hugo-theme-plume/) as a git submodule in `documentation/markdown/themes/plume` (`git submodule update --init` on a fresh clone). Site-level overrides of the theme live in `documentation/markdown/{layouts,assets}` and exist because the site is served from a subpath and the menu nests pages:
  - `layouts/_default/_partials/`: head, head/preload and header use `relURL`/ancestor-relative links; sidebar/baseof also give the home page a sidebar (menu + search); `layouts/index.json` and `home.webappmanifest.webmanifest` are deprecation/`Locale` fixes.
  - `assets/css/`: the theme's css files copied with `url("/...")` rewritten to `url("../...")` (its absolute icon/font urls 404 under the subpath), plus `menu.css` with dropdown styling for the nested menu.
  - `assets/js/search.js`: the theme's client-side search (fed by the hugo `json` home output, `/` focuses the box), patched to fetch `index.json` and resolve result permalinks against the site root.

## Runtime gotchas

- Runtime prerequisites (for actually booting a cluster, not for build/test): docker or podman, kustomize, kubectl, helm on PATH. Cluster is named `easykube-kind`; kubeconfig goes to `~/.kube/easykube` (existing kubeconfigs untouched).
- Config: `easykube config --use-defaults` to create; `easykube config --edit` opens `$VISUAL`. `boot`/`destroy` need config; `add`/`list` resolve addons from `addon-root` (companion repo `torloejborg/easykube-addons`).
- Release: `./release.sh <version>` — requires the `gh` CLI, runs `make dist` (linux+windows zips, optional upx) then `gh release create`.
