# Helm

- [transiva/](transiva/README.md): the chart. Read [Before you install](transiva/README.md#before-you-install).
- [transiva/examples/](transiva/examples/README.md): values files for kind, k3d, minikube, EKS, GKE, AKS and OpenShift.
- [dashboards/](dashboards/README.md): Grafana dashboard JSON.

Check the chart locally:

```bash
bash deployments/scripts/test-helm-chart.sh
helm lint deployments/helm/transiva
```
