# Changelog

All notable changes to Transiva are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.3.1] - 2027-01-02

### Security
- **Breaking (Compose):** the Compose stacks no longer start Grafana with `admin`/`admin`; set `GRAFANA_PASSWORD` before `docker compose up`.
- Cleared Trivy advisories in the documentation site's lockfile.
- Updated the OpenTelemetry Go modules to 1.48.0.
- Patched critical and high npm advisories in the web dashboard.

### Fixed
- The operator no longer panics at start on its flags, and dead image and Helm repository references are corrected.
- `hyperexport` reports the version it was built from instead of `v0.2.0`.

### Changed
- Dependencies, toolchains and CI actions updated.

## [0.3.0] - 2026-12-25

### Added
- Prometheus metrics at `/metrics` on the API port, behind API authentication. Scrapers send the API key as `Authorization: Bearer <key>` or `X-API-Key`. On by default; turn off with `metrics.enabled: false` or `TRANSIVA_METRICS_ENABLED=false`.
- Export job metrics (`transiva_jobs_total`, `transiva_job_duration_seconds`, `transiva_active_jobs`) are now recorded.
- `linux/arm64` container images alongside `linux/amd64`. The Dockerfiles now need BuildKit.

### Changed
- **Breaking:** Python and TypeScript SDKs 3.0.0 remove `HyperSDK`, `AsyncHyperSDK`, `HyperSDKError` and `HyperSDKConfig`. Use `Transiva`, `AsyncTransiva`, `TransivaError` and `TransivaConfig`. See [sdk/README.md](sdk/README.md#migrating-from-2x-to-30).
- **Breaking:** `make docker-build` builds the `transivad` daemon image.
- **Breaking:** a `daemon_addr` in a config file now takes effect. `0.0.0.0:8080`, as in the example, listens on all interfaces where the daemon previously stayed on localhost. `connection_pool.enabled: true` also takes effect.
- **Breaking:** manifests record `transiva_version` instead of `hypersdk_version`. Old manifests are still read. Go: `ManifestMetadata.TransivaVersion`, `nutanix.ClientConfigFromTransiva`.
- Environment variables are now `TRANSIVA_*`. The old `HYPERSDK_*` names still work and are deprecated.
- `cmd/transiva-dashboard`, `cmd/transiva-operator`, the CRD files and the Grafana dashboard files are renamed to match.
- The bundled alerts and Grafana dashboards query only metrics the daemon exports; rules and panels for others were removed.
- Export directories are created with mode 0750 (was 0755), so other local users can no longer read exported disks. A service that reads exports must share the daemon's group.
- This release is covered by the [Free Use Addendum](FREE-USE-ADDENDUM.md): a 60-day evaluation and a free tier of up to 3 nodes.

### Removed
- **Breaking:** the `ctl` export method, which ran a `hyperctl` binary from `PATH` if one was installed. `hyperctl` is not part of this repository. Jobs now use `govc`, `ovftool` or the built-in web method; a job that asks for `ctl` falls back to the default with a warning. `/capabilities` no longer lists it, and its priority numbers shift to 1-3.
- **Breaking:** the Go package `cmd/completion` (shell completions for `hyperctl`), `exporters.CTLExporter` and `capabilities.ExportMethodCTL`.
- **Breaking:** port 8081 in the Helm chart (`service.metricsPort`, `config.metricsAddr`), the Kubernetes manifests and the compose files. Nothing ever listened on it.

### Fixed
- Config files: `vcenter_url`, `daemon_addr`, `download_workers`, `chunk_size`, `retry_*`, `log_level`, `progress_style`, `show_eta`, `refresh_rate` and `connection_pool` were silently ignored.
- The web dashboard is compiled into the daemon, so it is served from any working directory and from the container image.
- Build, install and packaging scripts no longer refer to commands that are not in this repository.
- SDK examples failed: `ExportFormat` was not exported from the Python package, and TypeScript exported `JobStatus`, `ExportFormat` and `ExportMethod` as types only.
- `make docker-build` built a command that does not exist.
- `Dockerfile.transivad` produced a binary that could not start on its base image.
- `chunk_size` renders as an integer in the Helm chart, which now defaults to image 0.3.0.
- The production Kustomize overlay applies again (`DOWNLOAD_WORKERS` was set twice) and uses 5 workers.
- `hypervisord` reports the version it was built from; every build used to report 0.0.1.

### Security
- `golang.org/x/net` updated to 0.64.0 (CVE-2026-97044).

## [0.2.1] - 2026-12-25

### Fixed
- The `transiva-hypervisord` image could not start: a musl binary on a glibc base. It is now linked statically.
- Helm chart release: the chart directory did not match what the tests and workflows expected.
- Helm chart: the pod never started, because the permissions init container needs root under `runAsNonRoot`.

### Changed
- **Breaking:** Prometheus metrics are renamed from `hypersdk_*` to `transiva_*`. Update dashboards and alerts.
- The chart is published only to `oci://ghcr.io/zyvorai/charts/transiva`, and its image tag defaults to the chart's app version.

## [0.2.0] - 2026-12-24

### Changed
- README and project site now set out what the enterprise version adds, and no
  longer list features it was described as having that are not part of it.
- Updated Zyvor logo files.

### Added (round 3: pre-flight and bundle hygiene, see docs/RESEARCH.md)

- `-assess-manifest` / `POST /artifacts/assess`: metadata-only readiness
  verdict (ready / conditionally_ready / not_ready) with Forklift-style
  concerns; no disk is read. `-assess-fail-on warning` gates CI on warnings.
- `-estimate-space` / `POST /artifacts/estimate-space`: lower and upper bounds
  of the destination space a conversion needs (qcow2 or raw), with a fit verdict
  against `-estimate-free-dir`, `-estimate-free-bytes` or `free_bytes`.
- `-report-strays` / `report_strays` on verify-bundle: lists files next to the
  manifest that no disk references (disk-like files warn; never fails the run).
- `-fill-checksums`: adds SHA-256 to disks that lack one, atomically, never
  replacing a recorded value; warns that any detached signature becomes stale.

### Added

- Offline artifact verification (package `artifact`, docs/artifact-verification.md):
  - `-verify-bundle` / `POST /artifacts/verify-bundle`: checks every disk in an
    Artifact Manifest (size, SHA-256, header versus declared format, qcow2
    backing files, VMDK extents, duplicate paths, path confinement, size caps).
  - `-inspect-ova` / `POST /artifacts/inspect-ova`: streams an OVA without
    extracting; validates entry names and types, OVF file references and `.mf`
    digests (SHA1/SHA256/SHA512). `.cert` signatures are reported, not verified.
  - Ed25519 detached manifest signatures: `-gen-signing-key`, `-sign-manifest`,
    `-verify-signature`, `POST /artifacts/verify-signature` (signing is CLI-only).
  - New config `artifact_root` / env `ARTIFACT_ROOT` confines the endpoints;
    unset disables them.
- Manifest tooling (CLI, package `artifact`): `-build-manifest DIR` creates an
  Artifact Manifest for disks produced by other tools (header-sniffed formats,
  SHA-256, relative paths, no overwrite); `-diff-manifests A -diff-against B`
  compares two manifests by disk ID (exit 1 on differences); `-write-sha256sums
  M` prints checksums in `sha256sum -c` format.
- docs/RESEARCH.md: migration-tooling research with ranked ideas.
- openapi.yaml documents the `/artifacts/*` routes; `daemon/openapi` has a test
  that fails if a registered route is not in the spec.

### Fixed

- CI: golangci-lint v2.15 (errcheck on unchecked writes in the artifact CLI, staticcheck
  QF1002 in artifact/ova.go) failed the Lint job; fixed and verified with
  golangci-lint (0 issues).
- `manifest.VerifyChecksums` panicked on a short checksum value and stopped at
  the first mismatch; it now rejects malformed values and reports every mismatch.
- `manifest.ReadFromFile` read files of any size and type; it now caps at 8 MiB
  and refuses non-regular files. New `manifest.ValidateSchema` validates without
  touching the filesystem; NUL bytes in `local_path` are rejected.
- Workflow manifest submit/validate endpoints read unbounded request bodies;
  both now cap at 8 MiB.
- `gofmt -l .` was non-empty (75 files); the tree is now gofmt-clean.

### Changed (dependency and toolchain upgrades)

- `go get -u ./...` plus `go mod tidy`; `go` directive raised to 1.27.4.
  Notable bumps: govmomi v0.56.2, aws-sdk-go-v2 v1.48.0 (and service modules),
  azcore v1.24.0, google.golang.org/api v0.316.0, oci-go-sdk v65.131.0,
  kubevirt.io/client-go and api v1.10.0, golang.org/x/crypto v0.59.0,
  kin-openapi v0.153.0, nutanix clustermgmt v4.4.1.
- OpenStack provider migrated from `github.com/gophercloud/gophercloud` v1 to
  `github.com/gophercloud/gophercloud/v2` (context-first API, `image/v2` package
  path, `ResponseCodeIs` for 404 checks).
- GitHub Actions: `actions/setup-go` v5/v6 -> v7, `actions/setup-node` v4 -> v7;
  Node pins 20/22 -> 24. No Python pins exist in this repo.
- Dockerfile runtime base `fedora-minimal:43` -> `44` (tag verified on the
  Fedora registry). The builder stays on the floating `golang:1.27-alpine`
  (1.27.4-alpine verified to exist).

### Held back (with reasons)

- `k8s.io/api`, `apimachinery`, `client-go`, `apiextensions-apiserver` stay on
  v0.36.4 and `sigs.k8s.io/controller-runtime` on v0.24.1: v0.37.x of client-go
  drops `kubernetes/typed/scheduling/v1alpha2`, which `kubevirt.io/client-go`
  v1.10.0 still imports, so the build fails. Revisit when kubevirt.io ships
  support for client-go 0.37.
- `github.com/aliyun/aliyun-oss-go-sdk` stays on v3.0.2+incompatible: a `/v3`
  module path exists on the Go proxy but was not migrated in this pass (not
  verified API-compatible, no OSS endpoint to test against).
- `go.opentelemetry.io/otel/exporters/jaeger` v1.17.0 stays: the module is
  deprecated upstream (use OTLP); replacing it is a behaviour change, not a bump.
- CI Go matrix stays on 1.27.x only: `go.mod` requires 1.27.x, so a 1.26.x leg
  cannot build this module.
- `docker-compose.yml` third-party images (`redis:7-alpine`,
  `prom/prometheus:v2.48.1`, `grafana/grafana:10.2.3`): newer majors exist
  (redis 8-alpine, prometheus v3.16.0, grafana 13.2.0, tags verified on Docker
  Hub) but config and dashboard compatibility could not be tested here without
  Docker, so they are left alone.
- `fedora:41` / `rockylinux:9` in the release RPM matrix: left, the `fc41` /
  `el9` dist labels are part of the artifact names.
- Unverified action pins left unchanged: `actions/cache@v6`,
  `actions/upload-artifact@v4`, `codecov/codecov-action@v7`,
  `golangci/golangci-lint-action@v9`, `github/codeql-action/upload-sarif@v4`,
  `aquasecurity/trivy-action@master`, `softprops/action-gh-release@v3`,
  `helm/kind-action@v1`, `azure/setup-kubectl@v5`,
  `DavidAnson/markdownlint-cli2-action@v25`, `peter-evans/create-pull-request@v5`,
  `medyagh/setup-minikube@latest`, `ludeeus/action-shellcheck@master`,
  `actions/upload-release-asset@v1`.
- Already at the verified majors: checkout v7, download-artifact v8,
  upload-pages-artifact v5, deploy-pages v5, build-push-action v7,
  setup-buildx v4, login-action v4, metadata-action v6, azure/setup-helm v5.
