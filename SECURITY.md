# Security Policy

## Reporting a vulnerability

Report privately through GitHub's
[security advisories](https://github.com/frankjuniorr/startpage/security/advisories/new). Do not open a
public issue. Include the affected component (API, web), the version and how to reproduce it.

## Scope and assumptions

Startpage is meant for a **trusted network** (LAN / VPN) behind a TLS reverse proxy. It has **no
authentication**: anyone who can reach it can read and edit the links and see the live status. Do not
expose it to the internet.

The API reads the internal API of a Homepage instance and forwards only a few derived fields.

## Verifying the images

```sh
cosign verify ghcr.io/frankjuniorr/startpage-api:<version> \
  --certificate-identity-regexp '^https://github\.com/frankjuniorr/github-pipelines/\.github/workflows/docker-publish\.yml@' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-github-workflow-repository frankjuniorr/startpage
```
