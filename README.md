<div align="center">

<img src="docs/assets/hero.svg" width="100%" alt="Transiva: export virtual machines as jobs, from VMware vSphere and Nutanix AHV.">

[![CI](https://github.com/zyvorai/zyvor-transiva/actions/workflows/ci.yml/badge.svg)](https://github.com/zyvorai/zyvor-transiva/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zyvorai/zyvor-transiva?label=release&color=0071e3)](https://github.com/zyvorai/zyvor-transiva/releases)
[![License: Zyvor Production Licence v2.0](https://img.shields.io/badge/license-Zyvor_Production_Licence_v2.0-0071e3)](LICENSE)

<a href="#quickstart">Quickstart</a> &nbsp;·&nbsp; [Documentation](docs/documentation-map.md) &nbsp;·&nbsp; [REST API](openapi.yaml) &nbsp;·&nbsp; [Editions](docs/editions.md)

</div>

Transiva is for teams moving virtual machines off VMware vSphere or Nutanix AHV: it discovers them and exports their disks, one at a time from a CLI or as jobs from a daemon with a REST API and web dashboard. Converting the disks to run on KVM is a separate step.

![Export with Transiva, convert with h2kvm](docs/ux/readme-how-it-works.jpg)

## Web dashboard

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/ux/dashboard/overview-dark.webp">
  <img src="docs/ux/dashboard/overview-light.webp" alt="Dashboard overview with sample data: a live connection marker and counts of 2 active, 4 completed, 1 queued and 1 failed export, above the activity chart and connection status.">
</picture>

The daemon's dashboard: export counts and activity, updated live. Screenshots use sample data.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/ux/dashboard/jobs-dark.webp">
  <img src="docs/ux/dashboard/jobs-light.webp" alt="Jobs page with sample data: vSphere and Nutanix export jobs that are pending, running, completed and failed, with progress, duration and a Cancel button on running jobs.">
</picture>

**Jobs:** search and filter exports, follow their progress and cancel running ones.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/ux/dashboard/export-dark.webp">
  <img src="docs/ux/dashboard/export-light.webp" alt="New export page on the vSphere tab: the Connect to vSphere form, the first of three steps before VM discovery and export options.">
</picture>

**New export:** connect to vSphere or Nutanix Prism, discover VMs, then choose export options.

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

## What you get

| Feature | What it does |
|---|---|
| **Discover first** | List and inspect VMs through the provider API before you export. |
| **One tool, two sources** | vSphere and Nutanix AHV, from the same CLI and daemon. [Nutanix](docs/nutanix.md) |
| **Jobs for fleets** | Interactive CLI for one-offs; the `transivad` daemon and REST API for many VMs. [OpenAPI](openapi.yaml) |
| **Retried downloads** | A dropped vSphere download is retried from the bytes already written. |
| **Offline artifacts** | No guest agent, and source disks are not modified. The CLI can shut a running VM down first (`-power-off`). |
| **Verifiable output** | Manifests with checksums, and offline checks and signatures. [Verification](docs/artifact-verification.md) |
| **Metrics** | Prometheus metrics at `/metrics`, behind the API key. [Metrics](docs/authentication.md#metrics) |

<a id="binaries"></a>

`make build` produces `transivaexport` (the CLI) and `transivad` (the daemon), plus the same programs under their legacy names `hyperexport` and `hypervisord`.

Transiva handles discovery and export. Conversion is a separate step with [h2kvm](https://github.com/zyvorai/zyvor-h2kvm), and guest inspection with [GuestKit](https://github.com/zyvorai/zyvor-guestkit): [where it fits](docs/suite-fit.md).

<a id="why-teams-start-here"></a><a id="enterprise"></a>

This repository covers two source platforms. [Transiva Platform](https://zyvor.dev/transiva?utm_source=github&utm_medium=transiva&utm_campaign=readme_edition) is the enterprise edition; see [what is different](docs/editions.md).

## Documentation

| Topic | Pages |
|---|---|
| Start | [Quick start](docs/quick-start.md) · [Nutanix](docs/nutanix.md) · [All pages](docs/documentation-map.md) |
| Operate | [Deployments](deployments/README.md) · [Sign-in and metrics](docs/authentication.md) · [Verify exports](docs/artifact-verification.md) |
| Background | [The renewal trap](docs/renewal-trap.md) · [Where it fits](docs/suite-fit.md) · [Editions](docs/editions.md) |
| Project | [Changelog](CHANGELOG.md) · [Support and related](docs/support-and-related.md) · [Security](SECURITY.md) |

<a id="related-repos"></a>

## Maturity

> **Maturity (honest):** this repository covers **two sources** and **full exports** (no CBT, no multi-provider dashboard). More sources, built-in conversion, company sign-in and supported releases are [**Transiva Platform**](#enterprise).

## Donate

Under the [Free Use Addendum](FREE-USE-ADDENDUM.md), evaluation is free for 60 days on any number of nodes (no production use), and use on up to 3 nodes for your own internal operations, production included, is free; beyond that a paid Order is needed. If it helps you, you can donate any amount you like: <https://rzp.io/rzp/utwdYh3>. A donation is voluntary and supports development and maintenance. It is not a purchase: it buys no support, SLA, features, priority or license, and it is not tax-deductible (Zyvor AI Labs Private Limited is a company, not a charity). Support contracts are separate: [sales@zyvor.dev](mailto:sales@zyvor.dev).

## License

**Free, with no order** ([Transiva Free Use Addendum](FREE-USE-ADDENDUM.md)): evaluate on any number of nodes for 60 days (no production use), or run up to 3 nodes, production included. This applies where other text here says a paid order is needed.

Transiva is licensed under the [Zyvor Production Licence v2.0](LICENSE) (SPDX: `LicenseRef-Zyvor-Production-2.0`; see [NOTICE](NOTICE)). Under the [Free Use Addendum](FREE-USE-ADDENDUM.md), evaluation is free for 60 days on any number of nodes (no production use), and use on up to 3 nodes for your own internal operations, production included, is free; beyond that a paid Order is needed.

**Zyvor Enterprise** adds what production teams ask for: supported releases, deployment and upgrade guidance, priority incident triage, a named technical contact and 24x7 critical intake. Plans and terms: [docs/SUBSCRIPTION-MODEL.md](docs/SUBSCRIPTION-MODEL.md) · [Pricing](https://zyvor.dev/pricing?utm_source=github&utm_medium=transiva&utm_campaign=readme_license) · [sales@zyvor.dev](mailto:sales@zyvor.dev). Migration: USD 75 / 60 / 50 per VM (INR 7,434 / 5,947 / 4,956), minimum USD 2,500 (INR 247,800). Prices: INR incl. 18% GST in India; US dollars excl. tax elsewhere. Buy / get a quote: [zyvor.dev/buy](https://zyvor.dev/buy). Orders of USD 5,000 or more and quotes are invoiced in USD through Skydo.

Security reports → [SECURITY.md](SECURITY.md).
