# Transiva Monitoring

Comprehensive monitoring and alerting setup for Transiva using Prometheus and Grafana.

## Overview

This monitoring stack provides:

- **Prometheus**: Metrics collection and storage
- **Grafana**: Visualization dashboards
- **Alertmanager**: Alert routing and notification
- **Alert Rules**: Pre-configured alerts for critical conditions

## The metrics endpoint

The daemon serves `/metrics` on its API port (8080), behind the same authentication as the API. Send the API key as `Authorization: Bearer <key>` or `X-API-Key`. There is no read-only key, so protect wherever Prometheus keeps it. Turn the endpoint off with `metrics.enabled: false` in the config file, or `TRANSIVA_METRICS_ENABLED=false`.

## Quick Start

### Docker Compose

```bash
cd monitoring
TRANSIVA_API_KEY=<the daemon's key> GRAFANA_PASSWORD=<a password> docker compose up -d
```

Prometheus scrapes `transiva:8080`, so run the daemon on the `transiva-monitoring` network under that name, or edit the target in `prometheus/`.

Access the services:
- **Grafana**: http://localhost:3000 (user `admin`, password `GRAFANA_PASSWORD`; an existing Grafana volume keeps its old password)
- **Prometheus**: http://localhost:9090
- **Alertmanager**: http://localhost:9093

### Kubernetes

Use the [ServiceMonitor and PrometheusRule](../deployments/kubernetes/monitoring) or the Helm chart's `monitoring.serviceMonitor` values.

## Dashboards

- `grafana/dashboards/transiva-overview.json`: active export jobs.
- `grafana/dashboards/transiva-jobs.json`: job duration, completion rate and jobs by provider.

## Alert Rules

Defined in `prometheus/alerts.yaml` (and the identical `alerts.yml`): daemon down, failing export jobs, API latency and 5xx rate, memory, CPU and goroutines.

## Metrics Exposed

| Metric | Labels |
|---|---|
| `transiva_jobs_total` | `status` (started, completed, failed), `provider` (vsphere, nutanix) |
| `transiva_job_duration_seconds` | `status`, `provider` |
| `transiva_active_jobs` | |
| `transiva_api_requests_total` | `method`, `endpoint` (route pattern), `status_code` |
| `transiva_api_request_duration_seconds` | `method`, `endpoint` |
| `transiva_build_info` | `version`, `go_version` |

The standard `go_*`, `process_*` and `promhttp_*` metrics are exported too. Requests rejected for missing or wrong credentials are not counted, and neither are WebSocket connections.

## Configuration

### Prometheus

Edit `prometheus/prometheus.yaml` (or `prometheus.yml`) to configure:

- **Scrape interval**: How often to collect metrics
- **Retention**: How long to keep data
- **Alert rules**: Custom alert conditions
- **Remote storage**: For long-term storage

### Grafana

Dashboard provisioning:

```yaml
# grafana/provisioning/dashboards.yaml
apiVersion: 1

providers:
  - name: 'Transiva'
    folder: 'Transiva'
    type: file
    options:
      path: /etc/grafana/provisioning/dashboards
```

Datasource provisioning:

```yaml
# grafana/provisioning/datasources.yaml
apiVersion: 1

datasources:
  - name: Prometheus
    type: prometheus
    url: http://prometheus:9090
    isDefault: true
```

### Alertmanager

Configure alert routing in `alertmanager/config.yaml`:

```yaml
route:
  receiver: 'default'
  group_by: ['alertname', 'severity']
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 12h

receivers:
  - name: 'default'
    email_configs:
      - to: 'team@example.com'
        from: 'alerts@example.com'
        smarthost: 'smtp.example.com:587'

  - name: 'slack'
    slack_configs:
      - api_url: 'https://hooks.slack.com/services/...'
        channel: '#alerts'
        title: 'Transiva Alert'

  - name: 'pagerduty'
    pagerduty_configs:
      - service_key: 'your-service-key'
```

## Best Practices

1. **Use Labels Wisely**: Don't create high-cardinality labels
2. **Set Appropriate Retention**: Balance storage and data needs
3. **Configure Alerts Carefully**: Avoid alert fatigue
4. **Monitor the Monitors**: Ensure Prometheus/Grafana are healthy
5. **Use Recording Rules**: Pre-compute expensive queries
6. **Secure Endpoints**: Use authentication for metrics endpoints
7. **Document Custom Metrics**: Maintain metric documentation
8. **Test Alerts**: Trigger test alerts to verify notification paths

## Troubleshooting

### Metrics Not Appearing

1. Check Prometheus targets: http://localhost:9090/targets
2. Verify service is exposing `/metrics` endpoint
3. Check Prometheus logs for scrape errors
4. Verify network connectivity

### Dashboards Not Loading

1. Check Grafana datasource connection
2. Verify dashboard JSON syntax
3. Check Grafana provisioning logs
4. Ensure Prometheus has data

### Alerts Not Firing

1. Verify alert rules syntax
2. Check Prometheus alerts page: http://localhost:9090/alerts
3. Verify Alertmanager configuration
4. Check notification receiver settings

### High Cardinality

1. Review label values
2. Use recording rules to pre-aggregate
3. Set appropriate retention policies
4. Consider downsampling with Thanos/Cortex

## Advanced Features

### Recording Rules

Pre-compute expensive queries:

```yaml
groups:
  - name: transiva_recording_rules
    interval: 1m
    rules:
      - record: job:transiva_job_duration_seconds:p95
        expr: histogram_quantile(0.95, rate(transiva_job_duration_seconds_bucket[5m]))

      - record: job:transiva_api_requests:rate5m
        expr: rate(transiva_api_requests_total[5m])
```

### Federated Prometheus

For multi-cluster setups:

```yaml
scrape_configs:
  - job_name: 'federate'
    scrape_interval: 15s
    honor_labels: true
    metrics_path: '/federate'
    params:
      'match[]':
        - '{job="transiva"}'
    static_configs:
      - targets:
          - 'prometheus-1:9090'
          - 'prometheus-2:9090'
```

### Thanos Integration

For long-term storage and global view:

```bash
# Run Thanos sidecar
thanos sidecar \
  --prometheus.url=http://localhost:9090 \
  --tsdb.path=/prometheus/data \
  --objstore.config-file=bucket.yaml
```

## Resources

- [Prometheus Documentation](https://prometheus.io/docs/)
- [Grafana Documentation](https://grafana.com/docs/)
- [Alert Rules Best Practices](https://prometheus.io/docs/practices/alerting/)
- [Metric Naming](https://prometheus.io/docs/practices/naming/)

## License

SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
