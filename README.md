# whostname

> A tiny Go HTTP server that reports both the **container/process hostname** and the **physical host name** — inspired by [`whoami`](https://github.com/traefik/whoami).  
> Useful for diagnosing routing in Docker Swarm, Kubernetes, and load balancer environments.

## Endpoints

| Path | Description |
|------|-------------|
| `GET /` | Styled HTML page with container hostname, physical host, OS, arch and timestamp |
| `GET /raw` | Plain-text: both container and physical hostname |
| `GET /health` | JSON health check → `{"status":"ok"}` |

---

## Running locally

```bash
go build -o whostname .
./whostname          # default port 8080
PORT=9090 ./whostname
```

---

## Docker

```bash
# Build
docker build -t whostname .

# Run — volume mount exposes physical hostname
docker run -p 8080:8080 \
  -v /etc/hostname:/host_hostname:ro \
  whostname

# Or via env var
docker run -p 8080:8080 \
  -e PHYSICAL_HOSTNAME=$(hostname) \
  whostname
```

---

## Docker Swarm + Traefik

Uses Swarm's `{{.Node.Hostname}}` template to inject the physical node name:

```bash
docker stack deploy -c docker-stack.yml --with-registry-auth whostname
```

---

## Kubernetes

Uses the **Downward API** (`spec.nodeName`) to inject the physical node name — no mounts or manual env vars needed.

```bash
# Edit k8s.yml — replace whostname.seudominio.com with your domain
kubectl apply -f k8s.yml

# Check rollout
kubectl rollout status deployment/whostname
kubectl get pods -o wide
```

**Resources deployed:**

| Resource | Purpose |
|----------|---------|
| `Deployment` | 3 replicas, spread across nodes via `topologySpreadConstraints` |
| `Service` | ClusterIP on port 80 → 8080 |
| `Ingress` | nginx ingress with optional TLS (cert-manager) |
| `HPA` | Auto-scale 2–10 replicas based on CPU |
| `PodDisruptionBudget` | Guarantees at least 1 replica during node maintenance |

---

## Diagnosing routing

```bash
# Hit the service 10x — watch container and node hostnames rotate
for i in $(seq 10); do
  curl -s https://whostname.seudominio.com/raw
  echo "---"
done
```

Expected output (confirms Traefik/ingress is routing across nodes):
```
container: a3f8b2c1
physical:  node-01
---
container: 7b9e1f2a
physical:  node-03
```
