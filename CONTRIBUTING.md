# Contributing to GOOSE — In the Cluster

Thanks for helping the goose do more damage. Bug reports, mission modules,
docs, and code are all welcome.

## Before you start

- Read the [Code of Conduct](CODE_OF_CONDUCT.md).
- For anything larger than a small fix, open an issue first so we can agree on
  the approach. Design background lives in [`doc/`](doc/) and [`docs/`](docs/);
  planned work is in [`ROADMAP.md`](ROADMAP.md).
- Security problems go through [SECURITY.md](SECURITY.md), not public issues.

## License of contributions

The project is licensed under the
[PolyForm Noncommercial License 1.0.0](LICENSE). By submitting a contribution
you confirm that you wrote it or have the right to submit it, and you license it
to the project maintainer and to everyone under the same license. You also grant
the maintainer (and bcp-education, which offers the commercial edition) the
right to relicense your contribution, including under commercial terms.
If that doesn't work for you, please say so in the issue before writing code.

## Development setup

You need Go (see `go.mod`), Node with pnpm, [Task](https://taskfile.dev), and
Docker. A local cluster such as [kind](https://kind.sigs.k8s.io) is needed for
end-to-end work.

```sh
task install     # dependencies
task generate    # API codegen and other generated code
task build       # build the CLI and web apps
task test        # unit tests
task lint        # golangci-lint and web linters
task ci          # everything CI runs
```

Run `task --list` for the full set. Never commit `.env` files or cloud tokens;
the Hetzner end-to-end run reads its token from the environment or OS keychain.

## Pull requests

- Branch from `main`, keep PRs focused, and include tests for behavior changes.
- Run `task ci` locally; CI must be green.
- Use [Conventional Commits](https://www.conventionalcommits.org) for commit
  messages (`feat:`, `fix:`, `docs:`, `chore:` ...), as in the existing history.
- Update docs and the roadmap when behavior changes.

## Writing mission modules

Game content lives in `content/`. See [`doc/content.md`](doc/content.md) and
[`doc/modules.md`](doc/modules.md) for the format and authoring guidelines.
