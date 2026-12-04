# Inventory

Parts in numbered boxes and gear (tools, valuables) on a register; Go + SQLite + vanilla JS on the kit (`github.com/bhr-tools/kit`). Its "datasheet" look (Plex, ruled tables, square corners via `--r*: 0`) is on purpose.

Read `~/Dev/bhr-tools/Kit/CONVENTIONS.md` before changing the interface; a fix here is checked in the other apps.

- Go tests: `nix shell nixpkgs#go -c go test ./...`
- JS tests: `nix shell nixpkgs#nodejs -c node --import ./vendor/github.com/bhr-tools/kit/web/node/register.mjs --test "tests/js/*.test.mjs"`
- e2e (Playwright, screenshots in `tests/e2e/out`): `tests/e2e/run.sh`
- Screenshots before/after: `APP=Inventory SCRIPT=shots-inventory.py ~/Dev/bhr-tools/Kit/tools/run.sh <rev|WORK> <port> <dir>`
- Kit bump: `go get github.com/bhr-tools/kit@vX && go mod vendor`
