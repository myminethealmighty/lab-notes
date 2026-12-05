# Monitoring — Prometheus / Grafana / cAdvisor / Node Exporter

Lab Compose stack for host + container resource charts. **Does not invent app RPS numbers** — k6 JSON under `benchmarks/results/` remains the source of truth for API performance.

## Ports

| Service | URL / port |
|---------|------------|
| Grafana | http://127.0.0.1:3000 (admin / `labadmin`; anonymous Viewer on) |
| Prometheus | http://127.0.0.1:9090 |
| cAdvisor | http://127.0.0.1:8080 |
| Node Exporter | http://127.0.0.1:9100/metrics |

## Start / stop

Requires **Docker** running (`docker info` succeeds).

```bash
cd monitoring
docker compose up -d
docker compose ps
docker compose down
```

If Docker is stopped: open the app from Spotlight / Applications, wait until the whale icon is idle, then re-run `docker compose up -d`.

## Scrapes

`prometheus/prometheus.yml` scrapes Prometheus itself, cAdvisor, Node Exporter, and optionally `host.docker.internal:8001–8003/metrics` (apps do not expose Prometheus metrics yet — those targets may show as DOWN until exporters are added).

Grafana datasource is auto-provisioned to Prometheus. Drop dashboard JSON under `grafana/provisioning/dashboards/json/` if you want file-provisioned charts; until then use Grafana Explore or import community Node Exporter / cAdvisor dashboards by ID.

## Relation to k6

| Source | What it measures |
|--------|------------------|
| k6 `benchmarks/results/{php,go,rust}/*.json` | App RPS / latency / errors |
| This Compose stack | Host CPU/RAM/disk, container stats |
