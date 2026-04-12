# k8s/ — Kubernetes Manifests

Starter manifests for deploying MasPro Prebid Server. Devops should
customize these for your cluster.

## Files

| File | Resource | Purpose |
|---|---|---|
| `namespace.yaml` | Namespace | `maspro` namespace |
| `configmap.yaml` | ConfigMap | Non-secret PBS_* env vars |
| `secret.yaml` | Secret | DB password and other secrets |
| `deployment.yaml` | Deployment | 2 replicas, probes, resource limits |
| `service.yaml` | Service | ClusterIP on ports 8000 + 6060 |
| `hpa.yaml` | HPA | Auto-scale 2–10 pods on CPU/memory |
| `service-monitor.yaml` | ServiceMonitor | Prometheus Operator scrape config |

## Quick deploy

```sh
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/

# Verify
kubectl -n maspro get pods
kubectl -n maspro logs -l app.kubernetes.io/name=maspro-pbs
```

## What devops needs to customize

1. **`configmap.yaml`** — fill in all empty (`""`) values (Postgres host,
   Prebid Cache host, external URL, GVL ID)
2. **`secret.yaml`** — replace `CHANGE_ME` with real credentials
3. **`deployment.yaml`** — adjust `image`, `replicas`, and `resources`
   to match your cluster capacity
4. **Ingress / Gateway** — not included. Add your own Ingress or Gateway
   resource to expose port 8000 externally with TLS termination.
5. **Image pull secrets** — if using a private registry, add
   `imagePullSecrets` to the deployment spec
