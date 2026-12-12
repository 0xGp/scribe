# Architecture scaffold

A starting tree for a new project: folders, docs, and settings. There is no application code and nothing to install.

Copy this repo when a project starts. Fill in the docs. Add code only after [docs/SCOPE.md](docs/SCOPE.md) says what is in scope.

## Start a new project

```bash
gh repo create my-project --template 0xGp/architecture-scaffold --private --clone
cd my-project
git checkout -b dev
git push -u origin dev
```

Then rename the product in [AGENTS.md](AGENTS.md) and write the end goal in [docs/SCOPE.md](docs/SCOPE.md).

## How the folders are arranged

```text
app/          interface and API routes, when you add them
lib/          domain logic, one folder per domain
db/           schema notes and migrations
blockchain/   chain setup, when the project needs it
agents/       one folder per agent: ROLE, TASKS, VERIFICATION
test/         specs before implementation
deploy/       where the live app will be hosted
scripts/      one-off helpers
docs/         scope, decisions, features, workflow
```

## How branches are arranged

Work never lands on `main` first. Cut a branch from `dev`, open a pull request into `dev`, and merge there. `main` receives `dev` only when you ask for a release.

```text
ui/<short-slug>   interface
feat/  fix/  docs/  chore/  test/   everything else
        \
         +-->  dev  -->  main
```

## What an agent reads first

1. [AGENTS.md](AGENTS.md)
2. [docs/SCOPE.md](docs/SCOPE.md)
3. [docs/architecture.md](docs/architecture.md)
4. [docs/decisions/](docs/decisions/README.md)
5. [docs/workflow/](docs/workflow/README.md)
