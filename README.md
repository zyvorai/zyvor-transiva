<div align="center">

# Transiva

[![CI](https://github.com/zyvorai/zyvor-transiva/actions/workflows/ci.yml/badge.svg)](https://github.com/zyvorai/zyvor-transiva/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/tag/zyvorai/zyvor-transiva?label=release&sort=semver&style=flat-square&color=0071e3&labelColor=1d1d1f)](https://github.com/zyvorai/zyvor-transiva/tags)
[![Go 1.27+](https://img.shields.io/badge/go-1.27+-0071e3?style=flat-square&labelColor=1d1d1f)](https://go.dev/)
[![License: Zyvor Production Licence v2.0](https://img.shields.io/badge/license-Zyvor_Production_Licence_v2.0-0071e3?style=flat-square&labelColor=1d1d1f)](LICENSE)

[![Book a demo](https://img.shields.io/badge/Book_a_demo-0071e3?style=for-the-badge)](https://zyvor.dev/schedule?utm_source=github&utm_medium=transiva&utm_campaign=readme_hero)
[![30-day PoC](https://img.shields.io/badge/30--day_PoC-000000?style=for-the-badge)](https://zyvor.dev/poc?utm_source=github&utm_medium=transiva&utm_campaign=readme_hero)
[![Quickstart](https://img.shields.io/badge/Quickstart-0a84ff?style=for-the-badge)](#quickstart)

![Transiva: export virtual machines as a job. From VMware vSphere and Nutanix AHV, with a CLI, a REST API and a web dashboard.](docs/social/transiva-social-preview.png)

### Escape the renewal trap. Export becomes a job.

**Enterprise workload mobility starts with honest offline export.** Transiva is a Go control plane that discovers, inventories, and orchestrates workload exports from VMware vSphere and Nutanix AHV, handing artifacts to [h2kvm](https://github.com/zyvorai/zyvor-h2kvm) for conversion. Fleet jobs run through a REST daemon — **Zyvor Production Licence v2.0** (30-day trial on request), no guest agent, source VM untouched until cutover.

**2 source hypervisors** · **1 workflow for both** · **0 guest agents** · **CLI + REST**

[**Platform docs**](https://zyvor.dev/docs/transiva-platform?utm_source=github&utm_medium=transiva&utm_campaign=readme_hero) · [**Nutanix guide**](docs/nutanix.md) · [**OpenAPI**](openapi.yaml) · [**Enterprise: what is different**](#enterprise)

</div>

---

## Why Transiva

| When this happens… | Transiva gives you… |
|---|---|
| Every hypervisor renewal buries your VMs deeper in someone else's proprietary API | Discovery via the provider API and an inventory of workloads before you export anything |
| Getting out means a spreadsheet, a maintenance window and a pile of one-off `ovftool` invocations | Export as a job: interactive CLI for one-offs, the `transivad` daemon plus REST for fleets |
| A vSphere download drops mid-transfer | Automatic retries that continue from the bytes already written |
| Part of the estate is on vSphere, part on Nutanix AHV | Two sources, one CLI and one daemon |
| Nobody will approve an agent in production guests | Offline artifacts, no guest agent, the source VM untouched until cutover |
| The export is only step one of the exit | A clean hand-off: artifacts flow into h2kvm and GuestKit, then KVM, KubeVirt and Zeus OS |

![Capabilities at a glance: Discover, Export, Automate, Hand off](docs/ux/readme-capabilities.jpg)

---

## How it fits together

![Export with Transiva, convert with h2kvm](docs/ux/readme-how-it-works.jpg)

**Export with Transiva → convert with [h2kvm](https://github.com/zyvorai/zyvor-h2kvm) → assure with [GuestKit](https://github.com/zyvorai/zyvor-guestkit) → operate on [Zeus OS](https://zyvor.dev/zeus-os?utm_source=github&utm_medium=transiva&utm_campaign=readme_suite) or [Zorvia](https://github.com/zyvorai/zyvor-zorvia).** Each is a separate tool; Zorvia's own importer is Experimental.

### Where this fits: the Zyvor suite

**transiva** (discover · export) → **[h2kvm](https://github.com/zyvorai/zyvor-h2kvm)** (convert to QCOW2) → **[GuestKit](https://github.com/zyvorai/zyvor-guestkit)** (inspect · repair) → KVM · libvirt · KubeVirt → **[Zeus OS](https://zyvor.dev/zeus-os?utm_source=github&utm_medium=transiva&utm_campaign=readme_suite)** (day-2).

Methodology: **Discover → Assess → Convert → Deploy → Operate → Optimize.** This repo covers discover + export. [Full hypervisor-exit route →](https://zyvor.dev/hypervisor-exit?utm_source=github&utm_medium=transiva&utm_campaign=readme_suite) · The diagram and stage table: [docs/suite-fit.md](docs/suite-fit.md).

---

<a id="60-second-quick-start"></a>

## Quickstart

Build from source. You need Go 1.27.4+ ([go.mod](go.mod)) and `make`, plus a vCenter/ESXi or Nutanix Prism endpoint to export from.

```bash
git clone https://github.com/zyvorai/zyvor-transiva.git
cd zyvor-transiva
make build            # binaries land in build/

export GOVC_URL=https://vcenter.example.com/sdk
export GOVC_USERNAME=administrator@vsphere.local
export GOVC_PASSWORD='your-password'
export GOVC_INSECURE=1   # only for self-signed certificates
./build/transivaexport
```

To run the daemon, REST API and web dashboard, start it from the repository root:

```bash
export TRANSIVA_API_KEY="$(openssl rand -hex 24)"
./build/transivad
# in another shell with the same key:
curl -H "X-API-Key: $TRANSIVA_API_KEY" http://localhost:8080/status
```

The dashboard is at <http://localhost:8080/web/dashboard/>. Signing in to it needs a Linux build with PAM support; other builds refuse every password. See [docs/authentication.md](docs/authentication.md).

> **v0.2.0 note:** the v0.2.0 daemon container image does not start, and no Helm chart has been published for it. The fix is not in a release yet, so build from source (or build the image yourself, see [deployments/](deployments/README.md)).

Nutanix AHV and the REST API are covered in **[docs/quick-start.md](docs/quick-start.md)** and **[docs/nutanix.md](docs/nutanix.md)**.

<a id="binaries"></a>

| Binary (`make build`) | Role |
|--------|------|
| `transivaexport` (same program: `hyperexport`) | Interactive and scriptable exports, offline artifact checks |
| `transivad` (same program: `hypervisord`) | REST API daemon and web dashboard |

`go run ./cmd/nutanix-pickup` runs standalone Nutanix discovery and pickup. The legacy `hyper*` names are built alongside for compatibility.

---

## The renewal trap — escaped with an API

Every hypervisor renewal buries your VMs deeper in someone else’s proprietary API. Getting out usually means a spreadsheet, a maintenance window, and a pile of one-off `ovftool` invocations. **Transiva turns that into a job.**

<div align="center">

| **2** source hypervisors | **1** workflow for both | **0** guest agents |
|:---:|:---:|:---:|
| Zyvor Production Licence v2.0 (30-day trial on request) | CLI + REST | Offline export — source VM untouched |

</div>

<table>
<tr>
<td valign="top" width="33%">
<b>Discover and inventory</b><br>
Discover via the provider API and inventory workloads before you export anything.<br>
<a href="docs/renewal-trap.md">The renewal trap</a>
</td>
<td valign="top" width="33%">
<b>Retried downloads</b><br>
A download drops mid-transfer? Retries continue from the bytes already written.<br>
<a href="docs/quick-start.md">Quick start</a>
</td>
<td valign="top" width="33%">
<b>Two sources, one workflow</b><br>
vSphere and Nutanix AHV through the same CLI and daemon.<br>
<a href="docs/nutanix.md">Nutanix guide</a>
</td>
</tr>
<tr>
<td valign="top" width="33%">
<b>Offline, no guest agent</b><br>
Offline artifacts; the source VM is untouched until cutover.<br>
<a href="docs/renewal-trap.md">Why teams start here</a>
</td>
<td valign="top" width="33%">
<b>Scriptable end to end</b><br>
Interactive CLI for one-offs; daemon plus REST for fleets. Source, Dockerfiles and RPM packaging.<br>
<a href="openapi.yaml">OpenAPI</a>
</td>
<td valign="top" width="33%">
<b>Clean handoff</b><br>
Artifacts flow into h2kvm and GuestKit, then KVM, KubeVirt and Zeus OS.<br>
<a href="docs/suite-fit.md">Where it fits</a>
</td>
</tr>
</table>

<a id="why-teams-start-here"></a>

---

<a id="enterprise"></a>

## Transiva Enterprise: what is different

This repository proves the export. **[Transiva Platform](https://zyvor.dev/transiva?utm_source=github&utm_medium=transiva&utm_campaign=readme_edition)**, the enterprise version, runs the whole move: more sources, the guest repaired and converted in the same job, and your company sign-in.

<table>
<tr>
<td align="center" width="33%"><h2>8</h2>source platforms<br><sub>this repository: 2</sub></td>
<td align="center" width="33%"><h2>1 job</h2>export, repair, convert, deploy<br><sub>this repository: export, then hand off</sub></td>
<td align="center" width="33%"><h2>SSO</h2>LDAP, OIDC and SAML<br><sub>for the dashboard and API</sub></td>
</tr>
</table>

| | **This repository** | **Transiva Platform (Enterprise)** |
|---|---|---|
| **Sources** | vSphere, Nutanix AHV | vSphere, Nutanix AHV, **Hyper-V, AWS, Azure, GCP, Proxmox, OpenStack** |
| **Conversion and guest repair** | Hand-off to [h2kvm](https://github.com/zyvorai/zyvor-h2kvm) | **Built into the job**: boot files and drivers fixed, qcow2 or raw out |
| **Boot check** | — | **Optional per job** for Linux guests: the job fails if the converted disk does not boot |
| **Where it lands** | Exported artifacts | **libvirt, KubeVirt or OpenStack** |
| **Sign-in** | Local accounts and API keys | Adds **LDAP, OIDC and SAML** |
| **AI agents** | — | **Read-only MCP server** |
| **Dashboard** | Export and jobs | **Redesigned**, light and dark: migrate, infrastructure, observe |
| **Support** | GitHub Issues | **Enterprise subscription** with response targets, up to 24x7 critical intake |

Both editions use the Zyvor Production Licence v2.0: production use needs a paid order. Plans: [docs/SUBSCRIPTION-MODEL.md](docs/SUBSCRIPTION-MODEL.md).

**Bring us your worst estate.** [30-day PoC](https://zyvor.dev/poc?utm_source=github&utm_medium=transiva&utm_campaign=readme_footer) · [Platform demo](https://zyvor.dev/contact?intent=demo&utm_source=github&utm_medium=transiva&utm_campaign=readme_footer) · [Pricing](https://zyvor.dev/pricing?utm_source=github&utm_medium=transiva&utm_campaign=readme_footer)

---

## Development

```bash
make test
make lint
```

PRs welcome. Security reports → [SECURITY.md](SECURITY.md).

## Support the project

Transiva is source-available, maintained by **Susant Sahani** at [Zyvor AI Labs](https://zyvor.dev?utm_source=github&utm_medium=transiva&utm_campaign=readme_footer).

| | |
|---|---|
| **Production / Platform** | [Book a demo](https://zyvor.dev/schedule?utm_source=github&utm_medium=transiva&utm_campaign=readme_footer) · [30-day PoC](https://zyvor.dev/poc?utm_source=github&utm_medium=transiva&utm_campaign=readme_footer) · [sales@zyvor.dev](mailto:sales@zyvor.dev) |
| **Issues** | [GitHub Issues](https://github.com/zyvorai/zyvor-transiva/issues) |
| **General** | [info@zyvor.dev](mailto:info@zyvor.dev) |

<a id="related-repos"></a>Related repositories (h2kvm, guestkit, chimera, netevd), social assets and more: [docs/support-and-related.md](docs/support-and-related.md).

## Documentation

| Topic | Doc |
|---|---|
| Every page, in one list | [docs/documentation-map.md](docs/documentation-map.md) |
| Quick start, binaries, Nutanix | [docs/quick-start.md](docs/quick-start.md) · [docs/nutanix.md](docs/nutanix.md) |
| The renewal trap and why teams start here | [docs/renewal-trap.md](docs/renewal-trap.md) |
| Where Transiva fits in the Zyvor suite | [docs/suite-fit.md](docs/suite-fit.md) |
| Verify exports offline (bundle, OVA, signatures) | [docs/artifact-verification.md](docs/artifact-verification.md) |
| REST API | [openapi.yaml](openapi.yaml) |

---

## Maturity

> **Maturity (honest):** this repository covers **two sources** and **full exports** (no CBT, no multi-provider dashboard). More sources, built-in conversion, company sign-in and supported releases are [**Transiva Platform**](#enterprise).

---

## Part of the Zyvor stack

| Product | Role next to Transiva |
|---|---|
| **Transiva** | Discover and export VMs from vSphere and Nutanix AHV, as jobs |
| **[Scout](https://github.com/zyvorai/scout)** | Pairs with Transiva before export: read-only readiness scoring and migration-wave planning |
| **[h2kvm](https://github.com/zyvorai/zyvor-h2kvm)** | Converts Transiva's exported artifacts to QCOW2 and deploys them |
| **[GuestKit](https://github.com/zyvorai/zyvor-guestkit)** | Inspects and repairs the converted guests |
| **[Zorvia](https://github.com/zyvorai/zyvor-zorvia)** | Source-available KubeVirt platform to operate the workloads on |

→ [zyvor.dev](https://zyvor.dev)

---

## Donate

A 30-day trial is available on request from sales@zyvor.dev (a paid evaluation Order at no charge); production and any other use needs a paid Order under the Zyvor Production Licence v2.0. If it helps you, you can donate any amount you like: <https://rzp.io/rzp/utwdYh3>. A donation is voluntary and supports development and maintenance. It is not a purchase: it buys no support, SLA, features, priority or license, and it is not tax-deductible (Zyvor AI Labs Private Limited is a company, not a charity). Support contracts are separate: [sales@zyvor.dev](mailto:sales@zyvor.dev).

## License

**Free, with no order** ([Transiva Free Use Addendum](FREE-USE-ADDENDUM.md)): evaluate on any number of nodes for 60 days (no production use), or run up to 3 nodes, production included. This applies where other text here says a paid order is needed.

Transiva is licensed under the [Zyvor Production Licence v2.0](LICENSE) (SPDX: `LicenseRef-Zyvor-Production-2.0`; see [NOTICE](NOTICE)). A 30-day trial is available on request from [sales@zyvor.dev](mailto:sales@zyvor.dev) (a paid evaluation Order at no charge); production and any other use needs a paid Order under the Zyvor Production Licence v2.0 ([zyvor.dev/buy](https://zyvor.dev/buy)).

**Zyvor Enterprise** adds what production teams ask for: supported releases, deployment and upgrade guidance, priority incident triage, a named technical contact and 24x7 critical intake. Plans and terms: [docs/SUBSCRIPTION-MODEL.md](docs/SUBSCRIPTION-MODEL.md) · [Pricing](https://zyvor.dev/pricing?utm_source=github&utm_medium=transiva&utm_campaign=readme_license) · [sales@zyvor.dev](mailto:sales@zyvor.dev). Migration: USD 75 / 60 / 50 per VM (INR 7,434 / 5,947 / 4,956), minimum USD 2,500 (INR 247,800). Prices: INR incl. 18% GST in India; US dollars excl. tax elsewhere. Buy / get a quote: [zyvor.dev/buy](https://zyvor.dev/buy). Orders of USD 5,000 or more and quotes are invoiced in USD through Skydo.

Security reports → [SECURITY.md](SECURITY.md).

---

<div align="center">

### Bring us your worst estate

[![Book a demo](https://img.shields.io/badge/Book_a_demo-0071e3?style=for-the-badge)](https://zyvor.dev/schedule?utm_source=github&utm_medium=transiva&utm_campaign=readme_footer)
[![30-day PoC](https://img.shields.io/badge/Start_a_30--day_PoC-000000?style=for-the-badge)](https://zyvor.dev/poc?utm_source=github&utm_medium=transiva&utm_campaign=readme_footer)
[![Pricing](https://img.shields.io/badge/Pricing-1d1d1f?style=for-the-badge)](https://zyvor.dev/pricing?utm_source=github&utm_medium=transiva&utm_campaign=readme_footer)
[![Contact sales](https://img.shields.io/badge/Contact_sales-0a84ff?style=for-the-badge)](mailto:sales@zyvor.dev?subject=Transiva)
[![Star on GitHub](https://img.shields.io/github/stars/zyvorai/zyvor-transiva?style=for-the-badge&logo=github&label=Star&color=2997ff)](https://github.com/zyvorai/zyvor-transiva)

</div>
