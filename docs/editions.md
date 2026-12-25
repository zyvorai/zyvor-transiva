# Editions

What this repository does, and what Transiva Platform adds.

[Back to the README](../README.md)

---

## Transiva Enterprise: what is different

This repository proves the export. **[Transiva Platform](https://zyvor.dev/transiva?utm_source=github&utm_medium=transiva&utm_campaign=readme_edition)**, the enterprise version, runs the whole move: more sources, the guest repaired and converted in the same job, and your company sign-in.

| Source platforms | Export, repair, convert, deploy | SSO |
|:---:|:---:|:---:|
| **8** (this repository: 2) | **1 job** (this repository: export, then hand off) | **LDAP, OIDC and SAML** for the dashboard and API |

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

Both editions use the Zyvor Production Licence v2.0: production use needs a paid order beyond the free grants of the [Free Use Addendum](https://github.com/zyvorai/zyvor-transiva/blob/main/FREE-USE-ADDENDUM.md). Plans: [docs/SUBSCRIPTION-MODEL.md](SUBSCRIPTION-MODEL.md).
