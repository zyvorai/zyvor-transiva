# Docker Compose

Builds the daemon from this repository and runs it with Redis, Prometheus and Grafana. Read the [deployment notes](../README.md#read-this-first) first: the published v0.2.0 image cannot start. Set `TRANSIVA_API_KEY` in `.env`: Prometheus is given the same key to scrape `/metrics`.

## Start

```bash
cd deployments/docker

# The config file is required; the daemon exits without it
mkdir -p config
printf 'database_path: /data/transiva.db\n' > config/config.yaml

cat > .env <<EOF
TRANSIVA_API_KEY=$(openssl rand -hex 24)
GOVC_URL=https://vcenter.example.com/sdk
GOVC_USERNAME=administrator@vsphere.local
GOVC_PASSWORD=your-password
GOVC_INSECURE=1
EOF

docker compose up -d --build
docker compose logs -f hypervisord
curl http://localhost:8080/health
```

`.env` holds credentials; keep it out of version control.

## Nutanix

A daemon started with `--config` does not read the `NUTANIX_*` variables. Add a `nutanix` section to `config/config.yaml` (see [config.example.yaml](../../config.example.yaml)) and mount the storage containers into the service. The image does not install `qemu-img`, which Nutanix export needs.

## Stop

```bash
docker compose down       # keep data
docker compose down -v    # delete volumes, including exports
```
