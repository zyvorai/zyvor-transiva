<div align="center">

<picture>
  <source media="(prefers-reduced-motion: reduce)" srcset="docs/social/transiva-hero-still.jpg">
  <img src="docs/social/transiva-hero.gif" width="100%" alt="Transiva: move VMs off VMware vSphere and Nutanix AHV. Discover them, export their disks as jobs, verify the artifacts, and hand off to h2kvm for conversion to KVM.">
</picture>

### Get your VMs out of VMware vSphere and Nutanix AHV, as export jobs you can watch and artifacts you can check.

[![CI](https://github.com/zyvorai/zyvor-transiva/actions/workflows/ci.yml/badge.svg)](https://github.com/zyvorai/zyvor-transiva/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zyvorai/zyvor-transiva?label=release&color=0071e3)](https://github.com/zyvorai/zyvor-transiva/releases)
[![License: Zyvor Production Licence v2.0](https://img.shields.io/badge/license-Zyvor_Production_Licence_v2.0-0071e3)](LICENSE)

<a href="#quickstart">Quickstart</a> &nbsp;·&nbsp; <a href="#see-it">Screenshots</a> &nbsp;·&nbsp; <a href="#how-it-works">Architecture</a> &nbsp;·&nbsp; [Documentation](docs/documentation-map.md) &nbsp;·&nbsp; [REST API](openapi.yaml) &nbsp;·&nbsp; [Editions](docs/editions.md)

</div>

Transiva is for teams moving virtual machines off VMware vSphere or Nutanix AHV: it discovers them and exports their disks, one at a time from a CLI or as jobs from a daemon with a REST API and web dashboard. Converting the disks to run on KVM is a separate step.

## From clone to discovered VMs

<picture>
  <source media="(prefers-reduced-motion: reduce)" srcset="docs/social/transiva-quickstart-still.png">
  <img src="docs/social/transiva-quickstart.gif" width="100%" alt="Terminal recording: make build, then transivaexport connects, finds 4 virtual machines, one is selected, pre-export validation passes with one warning and the OVF export starts; then the daemon answers /status with zero jobs.">
</picture>

<sub>Output copied from the CI job that runs the Quickstart below against govmomi's simulated vCenter. The simulator cannot export disks, so the recording stops where the export starts.</sub>

## What you get

<table>
<tr>
<td width="33%" valign="top">🔎 <b>Discover first</b><br>List and inspect VMs through the provider API before you export.</td>
<td width="33%" valign="top">🔀 <b>Two sources, one tool</b><br>vSphere and <a href="docs/nutanix.md">Nutanix AHV</a>, from the same CLI and daemon.</td>
<td width="33%" valign="top">📋 <b>Jobs for fleets</b><br><code>transivad</code> queues exports and reports progress over a <a href="openapi.yaml">REST API</a> and dashboard.</td>
</tr>
<tr>
<td width="33%" valign="top">🔁 <b>Retried downloads</b><br>A dropped vSphere download is retried from the bytes already written.</td>
<td width="33%" valign="top">✅ <b>Checkable output</b><br>Manifests with SHA-256 checksums, <a href="docs/artifact-verification.md">offline checks and Ed25519 signatures</a>.</td>
<td width="33%" valign="top">🧊 <b>Offline artifacts</b><br>No guest agent; source disks are not modified. <code>-power-off</code> shuts a running VM down first.</td>
</tr>
<tr>
<td width="33%" valign="top">🧰 <b>Batch and filters</b><br><code>-batch</code>, <code>-filter</code>, <code>-folder</code>, <code>-dry-run</code> and <code>-validate-only</code> on the CLI.</td>
<td width="33%" valign="top">📈 <b>Metrics</b><br>Prometheus metrics at <a href="docs/authentication.md#metrics"><code>/metrics</code></a>, behind the API key.</td>
<td width="33%" valign="top">🔗 <b>Hand-off</b><br>Convert with <a href="https://github.com/zyvorai/zyvor-h2kvm">h2kvm</a>, inspect guests with <a href="https://github.com/zyvorai/zyvor-guestkit">GuestKit</a>. <a href="docs/suite-fit.md">Where it fits</a></td>
</tr>
</table>

<a id="see-it"></a>

## See it

The daemon's web dashboard, with sample data.

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/ux/dashboard/overview-dark.webp"><img src="docs/ux/dashboard/overview-light.webp" alt="Dashboard overview with sample data: counts of active, completed, queued and failed exports, above the activity chart and connection status."></picture>

| Jobs: follow progress, cancel running exports | New export: connect, discover, choose options |
|:---:|:---:|
| <picture><source media="(prefers-color-scheme: dark)" srcset="docs/ux/dashboard/jobs-dark.webp"><img src="docs/ux/dashboard/jobs-light.webp" alt="Jobs page with sample data: vSphere and Nutanix export jobs with status, progress and duration."></picture> | <picture><source media="(prefers-color-scheme: dark)" srcset="docs/ux/dashboard/export-dark.webp"><img src="docs/ux/dashboard/export-light.webp" alt="New export page on the vSphere tab: the Connect to vSphere form."></picture> |

## How it works

```mermaid
flowchart LR
    CLI["transivaexport<br/>CLI"] --> P
    UI["Web dashboard<br/>REST clients"] --> D["transivad<br/>API · job queue"]
    D --> P["Export providers"]
    P -->|"vSphere API"| V[("vCenter / ESXi")]
    P -->|"Prism Central API<br/>NFS mounts + qemu-img"| N[("Nutanix AHV")]
    P --> A["Disks and descriptors<br/>OVF · OVA · qcow2 · raw<br/>artifact-manifest.json"]
    A --> VER["Offline verify and sign"]
    A -.->|separate step| K["h2kvm → KVM"]
```

vSphere exports produce OVF or OVA; Nutanix exports convert disks from your NFS-mounted storage containers to qcow2 or raw. The CLI writes the manifest with `-manifest`.

<a id="60-second-quick-start"></a>

## Quickstart

Build from source. You need Go 1.27.4+ and `make`, plus a vCenter/ESXi endpoint to export from (for Nutanix, see the [Nutanix guide](docs/nutanix.md)).

```bash
git clone https://github.com/zyvorai/zyvor-transiva.git
cd zyvor-transiva
make build            # binaries land in build/

export GOVC_URL=https://vcenter.example.com/sdk
export GOVC_USERNAME=administrator@vsphere.local
export GOVC_PASSWORD='your-password'
export GOVC_INSECURE=1   # only for self-signed certificates
./build/transivaexport   # pick a VM
```

To run the daemon, REST API and web dashboard:

```bash
export TRANSIVA_API_KEY="$(openssl rand -hex 24)"
./build/transivad
# in another shell with the same key:
curl -H "X-API-Key: $TRANSIVA_API_KEY" http://localhost:8080/status
```

The dashboard is at <http://localhost:8080/web/dashboard/>. Signing in to it needs a Linux build with PAM support; other builds refuse every password ([Sign-in](docs/authentication.md)).

Containers and Kubernetes: [deployments/](deployments/README.md). Prebuilt binaries: [Releases](https://github.com/zyvorai/zyvor-transiva/releases).

<a id="binaries"></a>

`make build` produces `transivaexport` (the CLI) and `transivad` (the daemon), plus the same programs under their legacy names `hyperexport` and `hypervisord`.

## Status and limits

- **Two sources**: VMware vSphere and Nutanix AHV.
- **Full exports only**: no changed-block tracking and no multi-provider dashboard.
- **No conversion built in** for the hand-off to KVM: use [h2kvm](https://github.com/zyvorai/zyvor-h2kvm).
- **Nutanix** needs the storage containers mounted over NFS and `qemu-img` on the export host.
- **A verification pass** means the files match the manifest. It does not mean the guest boots ([what it checks](docs/artifact-verification.md)).
- **Dashboard sign-in** needs a Linux build with PAM.
- **The v0.2.0 daemon container image does not start**; use a later release or build from source.

<a id="why-teams-start-here"></a><a id="enterprise"></a>

[Transiva Platform](https://zyvor.dev/transiva?utm_source=github&utm_medium=transiva&utm_campaign=readme_edition), the enterprise edition, adds more sources, built-in conversion, company sign-in and supported releases: [what is different](docs/editions.md).

## Documentation

| Topic | Pages |
|---|---|
| Start | [Quick start](docs/quick-start.md) · [Nutanix](docs/nutanix.md) · [All pages](docs/documentation-map.md) |
| Operate | [Deployments](deployments/README.md) · [Sign-in and metrics](docs/authentication.md) · [Verify exports](docs/artifact-verification.md) |
| Background | [The renewal trap](docs/renewal-trap.md) · [Where it fits](docs/suite-fit.md) · [Editions](docs/editions.md) |
| Project | [Changelog](CHANGELOG.md) · [Support and related](docs/support-and-related.md) · [Security](SECURITY.md) |

<a id="related-repos"></a>

## Licence

**Free** on up to 3 nodes for your own use, production included.\
**Free to evaluate** for 60 days on any number of nodes (not for production).\
**Anything else** needs a paid order: [pricing](https://zyvor.dev/pricing) · sales@zyvor.dev

Source-available under the [Zyvor Production Licence v2.0](LICENSE) with the
[Free Use Addendum](FREE-USE-ADDENDUM.md). Those files are the terms; this is a summary.
Earlier releases keep the licence they shipped with.

Security reports → [SECURITY.md](SECURITY.md).
