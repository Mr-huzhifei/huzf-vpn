# huzf release process

The panel and Xray kernel are released from separate repositories. Their semantic versions are independent; both channels may start at `v1.0.0`, but tags are scoped to their respective repository.

## Panel release (`huzf-vpn`)

1. Update `config/version` and root `VERSION` to the same numeric version (for example `1.0.1`).
2. Run `go test ./...`, `bash -n install.sh update.sh huzf.sh`, and `git diff --check`.
3. Merge/push source to `main`; build jobs only publish when a `vX.Y.Z` tag is pushed.
4. Push a matching `version.json` whose `version` matches the tag and whose `assets` links point at that tag's per-platform archives. Then push the tag, e.g. `v1.0.1`. The manifest drives the update banner and package URL.

The panel package contains the panel executable, management script, service definitions, VERSION marker and Xray version-list metadata; it does not bundle or replace the Xray kernel. Updating panel files preserves the database and user configuration.

## Xray release (`huzf-Xray`)

1. Build the Xray executable for each supported platform and upload assets named in `xray-version-list.json`.
2. Update the JSON entry version/asset links and set `current: true` for exactly one version. Do not change the panel version.
3. In the Xray repository, copy `docs/xray-release-workflow.yml` to `.github/workflows/release.yml` (adjust `go-version` and build target if that repository's source layout differs), then tag `vX.Y.Z` there.
4. The panel's Xray selector reads the list at its fixed raw URL. A switch downloads only the selected Xray executable, replaces `/usr/local/huzf/bin/xray`, writes the Xray version marker and restarts Xray. The displayed version is read from the binary's `-version` output first, with the marker as fallback. It does not replace the panel, database or settings.

## Manifest formats

`version.json` is the panel channel manifest. Each platform key maps to a downloadable archive URL, e.g. `linux-amd64` or `windows-amd64`.

`xray-version-list.json` is the kernel channel manifest. It contains a `versions` array; each entry has a semantic `version`, a platform-to-binary `assets` map, and optional `current: true`. Keep all versions available for rollback and set only the preferred one as current.
