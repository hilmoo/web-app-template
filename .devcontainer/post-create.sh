#!/usr/bin/env bash
set -e

# host nix (daemon mode) is bind-mounted at /nix: make nix visible
[ -e /nix/var/nix/profiles/default/etc/profile.d/nix-daemon.sh ] && . /nix/var/nix/profiles/default/etc/profile.d/nix-daemon.sh

[ -w /cache ] || sudo chown "$(id -u):$(id -g)" /cache

direnv allow
devbox install

[ -f .env ] || cp .env.example .env

# go stuff
devbox run go work sync

# node stuff
devbox run pnpm install

# lefthook
if [ -d .git ]; then
  devbox run lefthook install
fi

direnv reload

# per-developer hook, set POST_CREATE_LOCAL in compose.local.yaml (e.g. install your coding agent)
if [ -n "${POST_CREATE_LOCAL:-}" ]; then
  bash -c "$POST_CREATE_LOCAL"
fi
