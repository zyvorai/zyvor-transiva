# The renewal trap and why teams start here

The problem Transiva addresses, the export flow, and how it compares with one-off scripts.

[Back to the README](../README.md)

---

## The renewal trap — escaped with an API

Every hypervisor renewal buries your VMs deeper in someone else’s proprietary API. Getting out usually means a spreadsheet, a maintenance window, and a pile of one-off `ovftool` invocations.

**Transiva turns that into a job.**

```text
  vSphere · Nutanix AHV
           │
           ▼
  ┌────────────────────────────────────────┐
  │  Transiva                              │──►  discover · inventory · export
  │  transivaexport                        │──►  interactive and scripted exports
  │  transivad                             │──►  jobs · REST · dashboard
  └────────────────────────────────────────┘
           │
           ▼
  h2kvm → GuestKit → KVM / KubeVirt → Zeus OS
```

| | | |
|:---:|:---:|:---:|
| **2** source hypervisors | **1** workflow for both | **0** guest agents |
| Zyvor Production Licence v2.0 | CLI + REST | Offline export — source VM untouched |

**Export with Transiva → convert with [h2kvm](https://github.com/zyvorai/zyvor-h2kvm) → assure with [GuestKit](https://github.com/zyvorai/zyvor-guestkit) → operate on [Zeus OS](https://zyvor.dev/zeus-os?utm_source=github&utm_medium=transiva&utm_campaign=readme_suite).**

> **Maturity (honest):** this repository covers **two sources** and **full exports** (no CBT, no multi-provider dashboard). More sources, built-in conversion, company sign-in and supported releases are [**Transiva Platform**](https://github.com/zyvorai/zyvor-transiva#enterprise).

## Why teams start here

| Before one-off scripts | With Transiva |
|-----------------|----------------|
| `ovftool` one-offs and tribal scripts | One CLI + job model for vSphere **and** Nutanix |
| Spreadsheet of VMs nobody trusts | Inventory read from the provider API |
| A download drops mid-transfer | Retries continue from the bytes already written (vSphere) |
| Conversion mutates the live guest | Offline artifacts — source VM untouched until cutover |
| No path to KubeVirt / Zeus OS | Clean handoff into the Zyvor suite |

- **Two sources, one workflow.** vSphere and Nutanix AHV through the same CLI and daemon.
- **Scriptable end to end.** Interactive CLI for one-offs; daemon + REST for fleets.
- **Source-available.** Zyvor Production Licence v2.0, no phone-home, no agent in the guest. Source, Dockerfiles, RPM packaging.

---
