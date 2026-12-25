# Quick start

Build Transiva, export from VMware vSphere or Nutanix AHV, and run the daemon and REST API.

[Back to the README](../README.md)

---

## Build

You need Go 1.27.4+ and `make`.

```bash
git clone https://github.com/zyvorai/zyvor-transiva.git
cd zyvor-transiva
make build
```

This writes `build/transivaexport` and `build/transivad`, plus the same programs under their legacy names `build/hyperexport` and `build/hypervisord`.

Release note: the v0.2.0 daemon container image does not start and no Helm chart has been published for it. Build from source until a newer release is out.

## Export from VMware vSphere

`transivaexport` reads its vCenter connection from the environment (it has no `--config` flag):

```bash
export GOVC_URL=https://vcenter.example.com/sdk
export GOVC_USERNAME=administrator@vsphere.local
export GOVC_PASSWORD='your-password'
export GOVC_INSECURE=1   # only for self-signed certificates

./build/transivaexport                                   # pick a VM interactively
./build/transivaexport -vm web-prod-01 -output ./export -format ova -manifest
```

## Export from Nutanix AHV

Nutanix export reads disks from storage containers that you have mounted over NFS, and converts them with `qemu-img`.

```bash
export NUTANIX_HOST=prism-central.example.com
export NUTANIX_USERNAME=admin
export NUTANIX_PASSWORD='your-password'

./build/transivaexport --provider nutanix -vm web-prod-01 \
  -output /var/lib/transiva/nutanix \
  -mounts 'default-container:/mnt/nutanix/default' -resolve-containers
```

Full walkthrough: **[nutanix.md](nutanix.md)**.

## Daemon, REST API and dashboard

Run the daemon from the repository root, so it finds the dashboard files. It listens on `localhost:8080` unless you pass `--addr` or set `DAEMON_ADDR`.

```bash
export TRANSIVA_API_KEY="$(openssl rand -hex 24)"
./build/transivad

# in another shell with the same key
curl http://localhost:8080/health
curl -H "X-API-Key: $TRANSIVA_API_KEY" http://localhost:8080/status
```

- Every API route except `/health`, the dashboard files and `/api/login` needs the API key or a session token.
- Dashboard sign-in needs a Linux build with PAM (`make build-daemon GO_TAGS=pam`); see [authentication.md](authentication.md).
- A `--config` file can set `vcenter_url`, `username`, `password` and `daemon_addr`; the `GOVC_*` and `DAEMON_ADDR` environment variables override them.
- Prometheus metrics are at `/metrics`, behind the same key ([authentication.md](authentication.md#metrics)).

REST reference: [openapi.yaml](../openapi.yaml). Containers and Kubernetes: [deployments/](../deployments/README.md).
