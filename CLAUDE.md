# CLAUDE.md

Startpage: browser start page over a homelab Homepage. See `README.md` for the layout and settings.

- **Public repository**: no real links, addresses, tokens or credentials; examples use `example` domains.
- UI text is Portuguese; code, comments and commits are English (conventional commits with gitmoji).
- Assumptions about Homepage's internal API stay in `api/internal/homepage`.
- Deployed by the Helm chart `k8s/startpage` of the `homelab` repo; a release bumps its `image.tag`.
- CI/CD jobs come from `frankjuniorr/github-pipelines`: call its reusable workflows, never copy a job from another app.
- Check with `just test`, `just lint` and `just local` before releasing.
