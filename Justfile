set shell := ["bash", "-euo", "pipefail", "-c"]

default:
    @just --list

# build the images and run them with a throwaway PostgreSQL on http://localhost:8089
local:
    docker compose up -d --build --remove-orphans

down:
    docker compose down --volumes

test:
    cd api && go test -race -cover ./...

lint:
    cd api && go vet ./... && golangci-lint run --config ../.golangci.yml ./...
    cd web && npm run lint && npm run typecheck

# --- release --------------------------------------------------------------
# (run `just local` and test in the browser first) full release: main, pull, CHANGELOG.md, tag, push, wait for the Release workflow, print the URL
release VERSION:
    #!/usr/bin/env bash
    set -euo pipefail
    v="{{VERSION}}"; v="${v#v}"
    [[ "$v" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$ ]] \
      || { echo "error: '$v' is not semver (X.Y.Z or X.Y.Z-rc.N)"; exit 1; }
    tag="v$v"
    command -v gh >/dev/null || { echo "error: gh (GitHub CLI) is required"; exit 1; }
    [[ -z "$(git status --porcelain)" ]] || { echo "error: working tree is not clean (commit or stash first)"; exit 1; }

    echo "==> switching to main and pulling"
    git checkout main
    git pull --ff-only origin main
    git fetch --quiet --force --tags origin
    ! git rev-parse -q --verify "refs/tags/$tag" >/dev/null || { echo "error: tag $tag already exists"; exit 1; }

    echo "==> updating CHANGELOG.md"
    tmp="$(mktemp -d)"
    trap 'rm -rf "$tmp"' EXIT
    if [[ -f cliff.toml ]]; then
      cp cliff.toml "$tmp/cliff.toml"
    else
      curl -fsSL -o "$tmp/cliff.toml" \
        https://raw.githubusercontent.com/frankjuniorr/github-pipelines/v1/actions/release-notes/cliff.toml
    fi
    docker run --rm --user "$(id -u):$(id -g)" -v "$PWD:/app" -v "$tmp/cliff.toml:/cliff.toml:ro" \
      orhunp/git-cliff:2.14.2@sha256:1e696a381a1b0366bb6ccbb6bd4e50e73473fda88eab3a757b95e0d0d66c9531 \
      --config /cliff.toml --tag "$tag" --output /app/CHANGELOG.md
    git add CHANGELOG.md
    git commit -m "🔖 chore(release): $tag"

    echo "==> tagging $tag at $(git rev-parse --short HEAD) and pushing"
    git tag -a "$tag" -m "Startpage $tag"
    git push --atomic origin main "$tag"

    echo "==> waiting for the Release workflow (Trivy gate, images, SBOM, cosign, GitHub Release)"
    run=""
    for _ in $(seq 1 30); do
      run="$(gh run list --workflow release.yml --branch "$tag" --limit 1 --json databaseId -q '.[0].databaseId // empty')"
      [[ -n "$run" ]] && break
      sleep 2
    done
    [[ -n "$run" ]] || { echo "error: Release workflow did not start; check GitHub Actions"; exit 1; }
    gh run watch "$run" --exit-status || { echo "error: Release workflow failed: gh run view $run --log-failed"; exit 1; }

    echo "==> released $tag"
    gh release view "$tag" --json url -q .url
