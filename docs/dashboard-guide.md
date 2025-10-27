# Dashboard Guide for HydraServe Observability

## Quick Start

### 1. Access the Dashboards

```bash
# Dashboard URLs
Prometheus:  http://localhost:9090
Grafana:     http://localhost:3000  (admin/admin)
Jaeger:      http://localhost:16686
```

### 2. Dashboard Roles

```
┌─────────────────────────────────────────────────┐
│              Inference Request                   │
│                                                  │
│  Send → http://localhost:8000/v1/generate        │
│                                                  │
└──────────────────┬──────────────────────────────┘
                   │
                   ▼
          ┌─────────────────┐
          │   OpenTelemetry │  ← Sends traces with
          │   Instrumentation│    GPU metrics
          └────────┬────────┘
                   │
                   ▼
          ┌─────────────────┐
          │  OTEL Collector │  ← Aggregates traces
          │  (:4317, :4318) │    and metrics
          └────────┬────────┘
                   │
          ┌────────┴────────┐
          │                 │
          ▼                 ▼
    ┌──────────┐      ┌──────────┐
    │ Prometheus│      │  Jaeger   │
    │  :9090   │      │  :16686  │
    └────┬─────┘      └──────────┘
         │
         ▼
    ┌──────────┐
    │  Grafana │
    │  :3000   │
    └──────────┘
```

## Prometheus Dashboard

### What is it?
**Time-series database and query engine** for metrics.

### How to Use

#### 1. View Active Targets

Go to: **Status > Targets**

You should see:
```
✅ Prometheus (http://localhost:9090/graph)
✅ OTEL Collector (http://otel-collector:8888/metrics)
```

When inference service starts:
```
✅ Inference Service (http://inference:8000/metrics)
```

#### 2. Query Metrics

In the query bar, try these:

**Check if services are up:**
```promql
up
```

**Request count (once service is running):**
```promql
rate(inference_requests_total[5m])
```

**GPU Utilization:**
```promql
avg(gpu_utilization_percent)
```

**Cache Hit Rate:**
```promql
rate(cache_hits_total[5m]) / (rate(cache_hits_total[5m]) + rate(cache_misses_total[5m]))
```

**P95 Latency:**
```promql
histogram_quantile(0.95, inference_request_duration_seconds)
```

#### 3. View Graphs

1. Enter a query in the box
2. Click "Graph" tab
3. Adjust time range (top right)
4. Click "Execute"

### Example Session

```
1. Query: up
   Result: Shows all services and their status (0 = down, 1 = up)

2. Query: rate(inference_requests_total[5m])
   Result: Shows requests per second

3. Query: histogram_quantile(0.95, inference_request_duration_seconds)
   Result: Shows 95th percentile latency
```

## Jaeger Dashboard

### What is it?
**Distributed tracing UI** for viewing request flow and timing.

### How to Use

#### 1. Search for Traces

**Leave fields empty** to see all recent traces

OR filter by:
- **Service**: `hydraserve-inference`
- **Tags**: 
  - `model=mistral-7b`
  - `gpu.utilization_percent>50`
  - `cache.hit=true`

#### 2. Understanding the Timeline View

When you click on a trace, you see:

```
┌─────────────────────────────────────────────┐
│ TOTAL DURATION: 2.5s                         │
└─────────────────────────────────────────────┘
│                                              │
│  Gateway (10ms)                             │
│    │                                         │
│    ├─ ReceiveRequest: 10ms                   │
│    │                                         │
│    ▼                                         │
│  Scheduler (5ms)                            │
│    ├─ SelectNode: 3ms                       │
│    └─ Queue: 2ms                            │
│    │                                         │
│    ▼                                         │
│  Inference (2.4s) ◄─── LONGEST               │
│    ├─ GPU Allocate: 2ms                     │
│    ├─ Cache Lookup: 15ms (HIT ✓)            │
│    ├─ GPU Inference: 2.38s                  │
│    └─ GPU Deallocate: 1ms                   │
│                                              │
└─────────────────────────────────────────────┘

Attributes:
  model: mistral-7b
  gpu.memory_used_mb: 4096
  gpu.utilization_percent: 95.3
  gpu.temperature_celsius: 67
  cache.hit: true
  tokens_generated: 512
  tokens_per_second: 215.4
```

#### 3. Analyze Request Flow

Click on any span to see:
- **Tags**: All attributes (GPU metrics, cache hits, etc.)
- **Logs**: Timestamped events
- **Process**: Service details

**Look for:**
- Red spans = errors
- Long spans = bottlenecks
- GPU attributes = utilization during request
- Cache hits vs misses

#### 4. Use Cases

**Find slow requests:**
```
Filter by: minDuration=5000ms
Find: All requests taking >5 seconds
```

**Find GPU-intensive requests:**
```
Filter by Tag: gpu.utilization_percent>90
Find: Requests that maxed out GPU
```

**Investigate cache misses:**
```
Filter by Tag: cache.hit=false
Find: Requests that had to compute everything
```

## Grafana Dashboard

### What is it?
**Visualization platform** for creating dashboards and alerts.

### How to Use

#### 1. First Time Setup

**Login:**
- Username: `admin`
- Password: `admin`
- Change password when prompted

**Add Data Source:**
1. Go to **Configuration** > **Data Sources**
2. Click **Add data source**
3. Select **Prometheus**
4. URL: `http://prometheus:9090`
5. Click **Save & Test**

✅ You should see "Data source is working"

#### 2. Create Your First Dashboard

**Option A: Create Empty Dashboard**
1. Go to **Dashboards** > **New Dashboard**
2. Click **Add visualization**
3. Select **Prometheus** data source
4. Enter query: `rate(inference_requests_total[5m])`
5. Click **Apply**

**Option B: Import Dashboard**
1. Go to **Dashboards** > **Import**
2. Use a dashboard ID (search on https://grafana.com/dashboards)
3. Select Prometheus data source
4. Click **Import**

#### 3. Useful Queries for Panels

**Request Rate Panel:**
```promql
rate(inference_requests_total[5m])
```
- Type: Graph
- Title: "Requests per Second"

**GPU Utilization Panel:**
```promql
avg(gpu_utilization_percent)
```
- Type: Gauge
- Title: "Average GPU Utilization"

**Latency Panel:**
```promql
histogram_quantile(0.95, inference_request_duration_seconds)
```
- Type: Graph
- Title: "P95 Latency"

**Cache Hit Rate Panel:**
```promql
rate(cache_hits_total[5m]) / (rate(cache_hits_total[5m]) + rate(cache_misses_total[5m]))
```
- Type: Stat
- Title: "Cache Hit Rate"

**GPU Memory Panel:**
```promql
gpu_memory_used_bytes / gpu_memory_total_bytes * 100
```
- Type: Graph
- Title: "GPU Memory Usage %"

**Queue Depth Panel:**
```promql
inference_queue_depth
```
- Type: Stat
- Title: "Queue Depth"

#### 4. Setup Alerts

**Create an alert:**
1. In any panel, click **Edit**
2. Click **Alert** tab
3. Set conditions:
   ```
   WHEN: avg() OF query(A, 5m, now) IS ABOVE 90
   ```
4. Add notification channel
5. Save

**Example Alerts:**

**High GPU Utilization:**
```promql
avg(gpu_utilization_percent) > 90
```

**Low Cache Hit Rate:**
```promql
rate(cache_hits_total[5m]) / (rate(cache_hits_total[5m]) + rate(cache_misses_total[5m])) < 0.5
```

**High Queue Depth:**
```promql
inference_queue_depth > 10
```

**High GPU Temperature:**
```promql
gpu_temperature_celsius > 80
```

## Example Workflow

### Scenario: "Why is my request slow?"

**Step 1: Check Jaeger**
1. Open Jaeger: http://localhost:16686
2. Find the slow trace (longest duration)
3. Click on it
4. Look for the longest span → usually "Inference: Generate"
5. Check attributes:
   - `gpu.utilization_percent: 30` ← GPU not fully used?
   - `cache.hit: false` ← Cache miss?
   - `queue.wait_ms: 5000` ← Queued for 5 seconds?

**Step 2: Check Prometheus**
1. Query: `gpu_utilization_percent`
2. Check if GPU is at 100% (bottleneck)
3. Query: `cache_hit_rate`
4. If low, investigate why

**Step 3: Check Grafana**
1. Open dashboard with latency graph
2. Look for spikes
3. Correlate with time of the slow request

### Scenario: "Is my GPU being underutilized?"

**Step 1: Prometheus Query**
```promql
avg(gpu_utilization_percent)
```
- If <50% consistently = underutilized

**Step 2: Jaeger**
- Filter by: `gpu.utilization_percent<50`
- See which models/tasks use GPU inefficiently

**Step 3: Grafana Alert**
- Set alert when `gpu_utilization_percent < 30` for 10 minutes
- Get notified when resources are wasted

### Scenario: "Cache performance"

**Step 1: Calculate Hit Rate**
```promql
rate(cache_hits_total[5m]) / (rate(cache_hits_total[5m]) + rate(cache_misses_total[5m]))
```

**Step 2: Analyze in Jaeger**
- Look at traces with `cache.hit=false`
- Check `cache.saved_tokens` attribute
- See which requests could benefit from better caching

**Step 3: Optimize**
- If hit rate <50%, consider:
  - Increasing cache TTL
  - Prefetching common prefixes
  - Adjusting cache size

## Quick Reference

| **Dashboard** | **URL** | **Login** | **Purpose** |
|--------------|---------|-----------|-------------|
| Prometheus | http://localhost:9090 | None | Query metrics, view targets |
| Grafana | http://localhost:3000 | admin/admin | Create dashboards, alerts |
| Jaeger | http://localhost:16686 | None | View traces, debug requests |

| **When to Use** | **Go To** |
|----------------|-----------|
| "What's my current GPU usage?" | Prometheus → Query: `gpu_utilization_percent` |
| "Which requests are slowest?" | Jaeger → Filter by duration |
| "Show me a graph of requests over time" | Grafana → Create panel |
| "What's my cache hit rate?" | Prometheus → Query: `rate(cache_hits_total[5m])...` |
| "Why did request ABC-123 take 10s?" | Jaeger → Search trace ID |
| "Alert me if GPU is overheating" | Grafana → Create alert |
| "Show me per-request GPU metrics" | Jaeger → View trace attributes |

## Next Steps

1. **Start sending requests** to your inference service
2. **Watch traces appear** in Jaeger
3. **Query metrics** in Prometheus
4. **Create dashboards** in Grafana
5. **Set up alerts** for anomalies

Happy monitoring! 🎉

