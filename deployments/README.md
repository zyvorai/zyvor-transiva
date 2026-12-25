# Deploying Transiva

Container, Podman and Kubernetes files for the `transivad` daemon. For running from source, see [docs/quick-start.md](../docs/quick-start.md).

## Read this first

- **The v0.2.0 daemon image cannot start**, and no Helm chart has been published for it. The fix is not in a release yet. Until it is, build the image from this repository; do not pull `latest` and expect it to work.
- An image built from this source serves the web dashboard (it is compiled into the daemon); the v0.2.0 image does not. The Dockerfiles build for `amd64` and `arm64` and need BuildKit.
- Prometheus metrics are at `/metrics` on the API port (8080). The scraper must send the API key, as `X-API-Key` or `Authorization: Bearer <key>`; the ServiceMonitor, Prometheus and compose files here do. The v0.2.0 image does not serve them.
- Every API route except `/health` (including `/metrics`) needs `TRANSIVA_API_KEY` to be set and sent as `X-API-Key` or a bearer token ([authentication](../docs/authentication.md)).

## Build the image

From the repository root:

```bash
docker build -f deployments/docker/dockerfiles/Dockerfile.hypervisord -t transiva/hypervisord:latest .
```

The image starts with `--config /config/config.yaml`, so mount a config file there:

```bash
mkdir -p config
printf 'database_path: /data/transiva.db\n' > config/config.yaml

docker run -d --name transiva -p 8080:8080 \
  -e DAEMON_ADDR=0.0.0.0:8080 \
  -e TRANSIVA_API_KEY="$TRANSIVA_API_KEY" \
  -e GOVC_URL -e GOVC_USERNAME -e GOVC_PASSWORD \
  -v "$PWD/config:/config:ro" \
  -v transiva-data:/data -v transiva-exports:/exports \
  transiva/hypervisord:latest

curl http://localhost:8080/health
```

## Options

| Directory | What it is | Notes |
|---|---|---|
| [helm/](helm/README.md) | Helm chart | Install from the local chart with your own image |
| [docker/](docker/README.md) | Docker Compose stack | Builds the image locally |
| [podman/](podman/) | Compose file and Quadlet unit (`quadlet/transiva.container`) | Expects a local `transiva/hypervisord` image |
| [kubernetes/](kubernetes/README.md) | Kustomize base and overlays | Create the `transiva-api-key` secret |

## Limits

The daemon keeps its data in SQLite, so run one replica.
