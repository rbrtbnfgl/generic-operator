# example-operator

A Kubernetes operator skeleton built with [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime).
It defines an `Example` custom resource and reconciles it into a `Deployment`.

```yaml
apiVersion: apps.example.com/v1alpha1
kind: Example
metadata:
  name: example-sample
spec:
  replicas: 2
  image: nginx:1.27
```

## Layout

| Path | Purpose |
|------|---------|
| `api/v1alpha1/` | CRD Go types (`+kubebuilder` markers drive generation) |
| `internal/controller/` | Reconciliation logic and tests |
| `cmd/main.go` | Manager entrypoint (metrics, probes, leader election) |
| `config/` | Kustomize manifests: CRD, RBAC, manager Deployment, samples |
| `.github/workflows/ci.yml` | Lint, test, generated-files check, image push to GHCR |

## Getting started

1. Resolve dependencies and generate code/manifests:
   ```sh
   go mod tidy && make generate manifests
   ```
2. Run locally against your current kube context:
   ```sh
   make install      # apply CRDs
   make run          # run the controller locally
   kubectl apply -f config/samples/
   ```
3. Deploy in-cluster: `make docker-build docker-push deploy IMG=<image>`

## Adding another API/controller

Add types under `api/<version>/`, a reconciler under `internal/controller/`,
register it in `cmd/main.go`, then run `make generate manifests`.
Or scaffold with [kubebuilder](https://book.kubebuilder.io): `kubebuilder create api`.
