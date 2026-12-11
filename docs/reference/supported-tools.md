# Supported Tools

Downshift compacts output from 70+ command families. Commands not on this list
pass through unchanged.

## Test Runners

| Tool | Commands |
|------|----------|
| Go | `go test` |
| Rust | `cargo test` |
| Python | `pytest`, `python -m pytest` |
| JavaScript | `vitest`, `jest`, `npm test`, `pnpm test`, `yarn test`, `bun test` |
| PHP | `phpunit`, `pest`, `./vendor/bin/phpunit` |
| Flutter | `flutter test` |
| Dart | `dart test` |
| Gradle | `gradle test`, `./gradlew test` |
| Maven | `mvn test`, `./mvnw test` |
| Playwright | `playwright test`, `npx playwright test` |
| Cypress | `cypress run` |
| CMake (CTest) | `ctest` |
| Swift | `swift test` |
| Elixir | `mix test` |

A passing run of these is one count line (`Pytest: PASS (25 passed in 0.42s)`; a plain passing pytest run prints its closing line, `25 passed in 0.42s`, with no marker). When
CCR keeps the raw output (the default), the kept form is shorter for `go test`
(package rows and the common prefix are cut; the header keeps the package, no-test
and coverage min/max figures) and for Pytest, Cargo test, Playwright, Vitest,
Mix test and dart/flutter test (the duration is cut). Jest, PHPUnit, Cypress, RSpec,
dotnet test, `go test -v`, Gradle and Maven keep the count line as it is: its figures
are all counts, or its shape has no duration that can be cut safely. See
[compaction.md](../features/compaction.md#passing-runs).

## Go Toolchain

| Command | Description |
|---------|-------------|
| `go build` | Compile packages |
| `go run` | Compile and run |
| `go install` | Compile and install |
| `go mod tidy` | Add/remove modules |
| `go mod download` | Download modules |
| `go mod verify` | Verify dependencies |
| `go generate` | Run go generate |
| `go fmt` | Format code |
| `go vet` | Report suspicious constructs |
| `go doc` | Show documentation |
| `go version` | Print version |
| `go env` | Print environment |
| `go list` | List packages |
| `go get` | Download modules |
| `go work` | Workspace commands |
| `go clean` | Remove object files |

## Go Linters

| Tool | Commands |
|------|----------|
| staticcheck | `staticcheck ./...` |
| golangci-lint | `golangci-lint run` |
| govulncheck | `govulncheck ./...` |

## Rust/Cargo

| Command | Description |
|---------|-------------|
| `cargo build` | Compile packages |
| `cargo run` | Run binary |
| `cargo check` | Check without building |
| `cargo clippy` | Run lints |
| `cargo fmt` | Format code |
| `cargo doc` | Build documentation |
| `cargo add` | Add dependencies |
| `cargo update` | Update dependencies |
| `cargo tree` | Show dependency tree |
| `cargo audit` | Audit for vulnerabilities |
| `cargo outdated` | Show outdated deps |
| `cargo clean` | Remove artifacts |
| `cargo fetch` | Fetch dependencies |
| `cargo vendor` | Vendor dependencies |
| `cargo metadata` | Output JSON metadata |

## Python

| Tool | Commands |
|------|----------|
| pip | `pip list`, `pip show`, `pip freeze`, `pip check` |
| pip3 | `pip3 list`, `pip3 show`, `pip3 freeze`, `pip3 check` |
| uv | `uv pip list`, `uv run`, `uv sync`, `uv lock`, `uv tree` |
| ruff | `ruff check`, `ruff format --check` |
| rubocop | `rubocop` (read-only, default formatter) |
| mypy | `mypy` |
| black | `black --check` |
| isort | `isort --check` |
| pyright | `pyright` |
| bandit | `bandit` |
| poetry | `poetry show`, `poetry check`, `poetry lock`, `poetry run` |
| pdm | `pdm list`, `pdm show`, `pdm lock`, `pdm run` |

## Ruby

| Tool | Commands |
|------|----------|
| Bundler | `bundle install` (`--jobs N`, `--retry N` with N in digits, `--local`, `--prefer-local`): each gem's `Fetching`, `Installing` and `Using` row and the resolution progress are dropped and counted (`bundle: N installed, M already present`); `Bundle complete!`, post-install messages, git-sourced gems and every unknown line stay. A failed run stays raw |

## Build Systems

| Tool | Commands |
|------|----------|
| make | `make`, `gmake`. Once CCR stores the output of a successful plain build, it prints `make ok, N lines cut`, every line with a problem word (warning, error, traceback, `not ok`, killed, segfault, missing, ...), every `make:` message but the directory chatter, and the last line. A run that prints what you asked to read stays whole: `-n`/`--dry-run`, `-p`, `-q`, `-v`/`--version`, `-h`/`--help`, and a `help`, `list`, `targets`, `var(s)`, `info`, `version`, `usage`, `print*` or `show*` target |
| cmake | `cmake` |
| ninja | `ninja` |
| bazel | `bazel build`, `bazel test`, `bazel run`, `bazel query` |
| just | `just` |
| task | `task` |
| nx | `nx run`, `nx build`, `nx test`, `nx lint` |
| deno | `deno test`, `deno check`, `deno lint` (no `run`, `install`, `task`, `compile`, `--watch`, `--fix` or remote URL) |
| zig | `zig build`, `zig test` (no `zig run`, no `run*` build step, no `--watch` or `--test-cmd`) |
| lerna | `lerna run`, `lerna exec -- <allowlisted command>`, `lerna list` |
| changesets | `changesets status`, `changesets version` |

## Frontend

| Tool | Commands |
|------|----------|
| TypeScript | `tsc` |
| Next.js | `next build` |
| Vite | `vite build` (`vite preview` serves until stopped and is never wrapped) |
| Turbo | `turbo run` |
| npm | `npm test`, `npm run build` |
| pnpm | `pnpm test`, `pnpm run build` |
| pnpm reports | `pnpm outdated` (`-r`, `-D`/`--dev`, `-P`/`--prod`, `--no-optional`, `--compatible`, `--long`, package names): the box borders go, every package, version and column stays. `pnpm audit` (`--audit-level low\|moderate\|high\|critical`, `-D`, `-P`, `--no-optional`, `--ignore-registry-errors`): each advisory box becomes one line, every advisory and field stays, the totals stay. The exit-1 run with findings is compacted too; `--fix`, `--json` and `--format` are not wrapped |
| yarn | `yarn test`, `yarn build` |
| bun | `bun test`, `bun build` |

## PHP

| Tool | Commands |
|------|----------|
| Composer | `composer validate`, `composer show`, `composer outdated`, `composer audit` |
| Composer install | `composer install`: each package's `Locking`, `Downloading` and `Installing ... Extracting archive` row, the progress bars and the fixed progress lines go, closing with `composer: N locked, N downloaded, N installed`; warnings, upgrades, removals, scripts and every unknown line stay; stderr is read. A failed run stays raw; `update` and `require` are not wrapped |
| Artisan | `artisan test`, `artisan route:list`, `artisan config:show` |
| Laravel Sail | `sail test`, `sail artisan` |
| PHPStan | `phpstan` |
| Psalm | `psalm` |
| PHP-CS-Fixer | `php-cs-fixer check` |
| Pint | `pint --test` |
| Rector | `rector --dry-run` |

## Linters/Formatters

| Tool | Commands |
|------|----------|
| ESLint | `eslint` |
| Prettier | `prettier --check` |
| Biome | `biome check`, `biome lint` |

## Git

All git subcommands are supported:

`git status`, `git log`, `git diff`, `git show`, `git branch`, `git fetch`,
`git pull`, `git push`, `git commit`, `git add`, `git stash`, `git remote`,
`git tag`, `git config`, `git rev-parse`, `git ls-files`

Once CCR stores the output, two more fold into a stored digest:

| Command | Description |
|---------|-------------|
| `git log -p` | Each commit as `hash [refs] subject [N files +A -D]`, then one `path +A -D` row per file (`binary`, `(new)`, `(deleted)`, `(renamed from OLD)`, `(mode changed)`; 12 per commit, the rest counted). Quoted non-ASCII names print as UTF-8. A header or hunk it cannot prove (an unknown header line, a hunk whose line count does not match, a name it cannot establish, a combined merge diff) keeps the old fold |
| `git diff --stat` | A directory of 3 or more files folds into `dir/ (N files, ~M changes)`; a root file, a rename and a path with a danger word keep their own row, and the summary line stays |

## Kubernetes/Helm

| Tool | Commands |
|------|----------|
| kubectl | `kubectl get`, `kubectl describe`, `kubectl logs`. Once CCR stores a `kubectl get pods` table of 6 or more rows, every Running pod with all containers ready, and every Completed pod, folds into one count per namespace; a pod not ready, in any other status, or restarted 5 or more times stays whole |
| helm | `helm list`, `helm status` |

## Listings and search

| Command | Description |
|---------|-------------|
| `ls` | Names only; lossy, so any danger word keeps it raw |
| `ls -l`, `ls -la` (8 rows or more, 512 bytes or more) | `size name` per row, led by `d` or `l` for a directory or symlink (the `-> target` stays); permission bits, link count, owner, group, date and the `total N` line are dropped. Lossy: it runs only when CCR stored the listing, and a row with a danger word stays whole. Also inside a compound command of `ls`, `cd`, `pushd`, `pwd` and `echo`. It never runs when the command sorts by time (`-t`), carries any other flag or an environment assignment, pipes the listing (`\| grep`, `\| sort`, `\| awk`, `\| head`) or redirects it; such a listing keeps its date |
| Output of 1 KiB or more of any command that runs `grep`, `rg`, `ag`, `ack` or `git grep` in one of its segments (`cd P && sed -n … && grep -rn … \| head`), with 8 or more consecutive `path:line:text` rows | Each run of rows is folded with no loss: the directory the paths share once, each path once, then its `line:text` rows; the other lines are untouched. No row is dropped, so it also runs inside the agent's own `\| head`. Skipped when it saves under 10%, and for a command with no search (a file whose text looks like rows is never rewritten) |
| Output of any command that runs `grep -n` or `rg -n` with context lines (`-A`, `-B`, `-C`), piped, redirected or plain (`grep -rn -C2 x internal/ \| head -60`) | Each run of rows of one file is written under one `path:` header as `N:match` and `N-context` rows, with a `--` between its blocks; the `--` between files stays. No row, number, text or separator is dropped, so it also runs inside the agent's own `\| head`. A context row counts only when its path also prints a match row. Skipped with an indented line or a carriage return, when under 80% of the lines are rows, and when it saves under 10%. A single-file search (no path on its rows) stays raw |
| `find` | Indented path tree, lossless; `-exec`, `-delete` and other acting primaries are refused |
| `tree` | Two-space indentation instead of the drawn prefix, a `/` on each directory, the summary kept; a run of more than 24 sibling files folds to the first 12 and a count unless a name holds a danger word. Lossy. tree's own error notes keep it raw; `-o`, `-H`, `-X`, `-J`, `-f`, `-i` and other format options are refused |
| `grep -r`, `rg` | Matches grouped by file (`path:line:text` with `-n`, `path:text` without); up to 20 rows per file and 200 in all, then a count of what was cut; a row is read only under a path operand, so a single-file search stays raw |
| `grep -rn`, `rg -n`, `git grep -n` (grouped form over 2 KiB, CCR on) | A stored digest: the totals, then up to 6 directories largest first (`dir/ (N matches in M files)`), 3 files each with 2 rows of up to 100 bytes (rows with a danger word first and whole), and a count of what is left out; `downshift retrieve` returns every match |
| `grep -rl`, `rg -l` | A list of paths, shown as the find tree |
| `grep -rc`, `rg -c` | `path:count` rows; files with a count of 0 folded into one count |

## Reading files

| Command | Description |
|---------|-------------|
| `cat FILE`, `head`/`tail -n N FILE`, `sed -n 'A,Bp' FILE` | A source or Markdown file of 300 lines or more folds to its outline: the first 8 and last 4 lines, every declaration line (`func`, `def`, `class`, `type`, `interface`, `impl`, `export`, `const`, headings) and every line with a danger word, each with its file line number. A note gives the folded count and the exact `sed -n` range that prints the whole text; with CCR on the full text is also under `downshift retrieve`. Short files, other extensions, files with fewer than 3 declarations and secret-looking names stay raw |
| `cat FILE.log`, `tail -n N FILE.log` | A log of 40 lines or more: each run of 3 or more consecutive lines that differ only in timestamps, ids and numbers collapses to its first line, a count and the last line of the run; a run of identical lines to the line and a count. A run of merely similar lines that holds a danger word (`error`, `fail`, ...) is kept whole. When no run is long enough (levels or workers alternate), each shape seen 3 times or more prints once as `Nx <first line> (lines A-B)` and every danger line or rarer line prints whole with its number. A note gives the folded count and the command that prints the whole text |
| `cat FILE.json`, `jq . FILE` | A single JSON document of 4 KiB or more becomes its schema: every key, the type of each value, the length of each array and the shape of its first element (up to 40 keys per object, 6 levels). Values are never shown. A cut document (`head`, `tail`), several documents and invalid JSON stay raw |
| `wc -l FILE...` | Runs through the wrapper; the output is not changed |

## GitLab CLI

| Command | Description |
|---------|-------------|
| `glab mr list\|view\|diff`, `glab issue list\|view`, `glab ci status\|list`, `glab pipeline list` | Read-only. GitLab tokens (`glpat-`, `gldt-`, `glptt-`, `glrt-` and the other `gl*-` kinds, 20+ token characters), `PRIVATE-TOKEN` and `Bearer` values and `user:token@` in a URL are replaced by `[redacted]`; nothing else is cut, because the output formats are not documented (the corpus fixtures are synthetic). `-w`/`--web`, `--show-token`, `--live`, `ci view`, `ci trace`, `api`, `auth`, `config`, `variable`, `job` and every write verb stay unwrapped. The raw output is never offered to the CCR store |

## Fetching a URL

| Command | Description |
|---------|-------------|
| `curl [-sSiIfL] [-m N] [-X GET\|HEAD] URL`, `wget -qO- URL` | A response of 2 KiB or more keeps its status line, key headers (`content-type`, `content-length`, `content-encoding`, `location`, `cache-control`, `etag`, `last-modified`, `retry-after`, `server`) and the first 1,024 and last 512 bytes of the body, with the count of bytes cut; other headers are counted. The value of any header named like a credential (`Set-Cookie`, `Authorization`, `*token*`, `*key*`, `*session*`) is replaced by `[redacted]`. Only read-style forms are wrapped: no output file, upload, form, body, `-H`, `-u`, `-b`, config file or method but GET and HEAD. A status of 400 or more, or more than 30 danger-word lines in the cut stretch, stays raw. The raw response is never offered to the CCR store |

Why 300 lines: over this repository's 1,998 source and Markdown files (measured 2026-11-06), a 200-line cut would reach 12% of the files (35% of the bytes) and a 300-line cut 2.8% (14% of the bytes). At 300, 54 of the 56 files fold and the folded text is 71.5% smaller, with every danger-word line kept. 300 is the size the project already treats as a file too long to read whole, so the fold lands on the long tail where an outline helps and a short file is never hidden.

## Environment

| Command | Description |
|---------|-------------|
| `env`, `printenv` (bare; any argument is refused) | The value of every credential variable (a name with TOKEN, SECRET, PASSWORD, API_KEY, ACCESS_KEY, AUTH, COOKIE, SESSION, CREDENTIAL) becomes `[redacted]`, and every token the redactor knows is redacted anywhere. A `*PATH` list loses its repeated entries; another value over 256 bytes keeps its first 64. The listing is never stored, and a pipe stage after it is refused |

## Terraform

| Command | Description |
|---------|-------------|
| `terraform plan` | Show execution plan |
| `terraform fmt -check` | Check formatting |

## Cloud CLI

| Tool | Commands |
|------|----------|
| AWS CLI | `aws describe`, `aws list`, `aws get`, `aws s3 ls`, `aws s3 cp`, `aws logs` |
| Azure CLI | `az list`, `az show`, `az pipelines` |

## Docker

| Command | Description |
|---------|-------------|
| `docker ps` | List containers (the default table only). Once CCR stores a table of 6 or more rows, `Up` (healthy included) and `Exited (0)` containers fold into counts; a non-zero exit, unhealthy, starting, restarting, paused, created or dead container stays whole |
| `docker logs` | View logs |
| `docker images` | List images |
| `docker build` | Build image |

## GitOps

| Tool | Commands |
|------|----------|
| ArgoCD | `argocd list`, `argocd get`, `argocd diff` |
| Kustomize | `kustomize build` |

## Observability

| Tool | Commands |
|------|----------|
| Loki | `logcli` |
| Sentry | `sentry-cli` |
| Grafana | `grafana-cli` |
| Datadog | `datadog-ci` |

## Database

| Tool | Commands |
|------|----------|
| MySQL | Read queries only |
| Redis | Read commands only |

## Version Managers

| Tool | Commands |
|------|----------|
| nvm | `nvm list`, `nvm use`, `nvm install` |
| rbenv | `rbenv versions`, `rbenv version` |
| pyenv | `pyenv versions`, `pyenv version` |
| asdf | `asdf list`, `asdf current` |
| mise | `mise list`, `mise current`, `mise use` |
| fnm | `fnm list`, `fnm use` |
| volta | `volta list` |
| proto | `proto list`, `proto run` |
| direnv | `direnv status`, `direnv allow` |

## GitHub CLI

All `gh` subcommands are supported:

`gh pr`, `gh run`, `gh api`, `gh issue`, `gh repo`, `gh auth`, `gh search`,
`gh workflow`, `gh release`, `gh gist`, `gh browse`, `gh status`

---

## Desktop automation

| Command | Behavior |
|---------|----------|
| `agent-desktop snapshot ...`, `agent-desktop find ...` (subcommand first) | A successful envelope is re-encoded one line per element with every field kept; a repeat read of the same window is sent as the lines that changed. `--debug`, `--screenshot`, `--help`, `--version`, a global flag before the subcommand, every action (`click`, `type`, ...) and `agent-desktop mcp` stay unwrapped; an error envelope stays raw. [Guide](../guides/agent-desktop.md) |

---

## Missing a Tool?

Run `downshift learning suggestions` to see which uncompacted commands you use
most frequently. Then [contribute a compressor](../contrib/compressors.md)
or [open an issue](https://github.com/tiagovilasboas/downshift-ai/issues).
