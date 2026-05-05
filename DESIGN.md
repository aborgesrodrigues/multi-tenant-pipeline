## Production pipeline
The pipeline I worked on is a batch pipeline that retrieves data from several sources (Presto tables, S3 files, and gRPC calls to other team services) and transforms it into final Presto tables showing the expected audience type (gender, age, ...) for each hour in the next 60 days. This data is consumed by other services to decide which advertisement to show in each time window. The pipeline is orchestrated with [Flyte](https://flyte.org/), where the required steps are defined. Because it processes billions of records, [Databricks](https://www.databricks.com) is used for data processing. This service is written entirely in Python.

The pipeline steps are:
- Collect device-related data (different Presto tables) and generate parquet files in S3.
- Send gRPC requests to get audiences for devices using data from the previous step. Due to a service limitation, one request must be sent per device, and there are several million devices. QPS must stay under 2000 requests per second per pod (3 pods). To improve performance, requests run in parallel using [asynciolimiter](https://pypi.org/project/asynciolimiter/) and [asyncio.Semaphore](https://docs.python.org/3/library/asyncio.html).
- Join data from previous steps and transform it using PySpark in Databricks. Flyte integrates with Databricks, allowing PySpark code for this step to live in the same project as the previous steps. The final data is saved in S3, and the related Presto tables are updated.

The main problem I faced was the increase in first-step file size, which caused pod OOM crashes. The solution was to split one large parquet file into several smaller parquet files with at most 300,000 records each. Then I created a [generator](https://wiki.python.org/moin/Generators) that reads one file at a time and sends parallel requests for hundreds of thousands of records while respecting QPS limits. This change reduced memory usage from 32 GB to 4 GB.

## Real dual-store on GCP
I would avoid direct dual writes from the API to Bigtable and BigQuery because they can fail under partial outages (one sink succeeds, the other times out). Instead, the API validates the payload, enriches metadata (`schema_version`, `ingested_at`, `correlation ID`), and publishes one canonical event envelope to Pub/Sub. Downstream workers own sink delivery.

For Bigtable (operational path), I would use a row key optimized for tenant isolation and write distribution: `<tenant_id>#<timestamp>#<event_id>`. For idempotency, I would maintain a 24-hour dedup table keyed by `<tenant_id>#<event_id>` with TTL 24h.

For BigQuery (analytical path), the default would be Pub/Sub -> Dataflow -> GCS micro-batches -> BigQuery load jobs every 1-5 minutes. I prefer this over pure streaming for cost control and predictable quotas at high throughput.

Late-arriving events are handled by keeping both `occurred_at` and `ingested_at`. Aggregations run on event time with an allowed lateness window (for example 72 hours), and scheduled correction jobs recompute affected partitions.

For backfill after an outage, I would replay from durable raw event archives in GCS by time range and tenant, writing idempotently with `tenant_id + event_id` as the merge key in BigQuery and dedup key in Bigtable.

For schema evolution (v3 adds nested fields), I would enforce validation per schema version (for example with [go-playground/validator](https://github.com/go-playground/validator)) so required fields are guaranteed before publishing. In BigQuery, I would add nullable `RECORD` fields and preserve the raw payload. In Bigtable, I would keep a forward-compatible envelope in `event:payload` and store stable attributes in typed columns like `meta:schema_version`; new v3 nested attributes would be added as new qualifiers, never by repurposing existing ones.

## Multi-tenant hot shard
If one tenant produces 10x the volume of all others, I would enforce isolation in this order:

1. **Per-tenant quotas and fairness at ingestion.**  
   Use hierarchical token buckets: a global budget to protect shared infrastructure, plus strict per-tenant budgets for steady rate and burst. Add separate limits for write-heavy endpoints (batch) and other endpoints. If needed, additional limit groups can be used, such as batch/write/read. Return `429` with `Retry-After` and publish tenant-specific rejection metrics.  

   **Failure mode:** if limits are static, a large tenant can still create oscillation (accept/reject loops) and hurt p99 latency for smaller tenants during burst edges. Mitigation is adaptive quotas with floor guarantees for long-tail tenants.

2. **Per-tenant Bigtable keyspace sharding.**  
   Keep tenant prefix for isolation, but shard inside tenant: `<tenant_id>#<bucket>#<reverse_ts>#<event_id>`, where `bucket` is hash-based and sized by tenant tier (for example 00-1F). Heavy tenants get more buckets to spread writes across tablets; normal tenants keep fewer buckets to reduce read fan-out. Run periodic hotspot detection and automatic bucket expansion for tenants crossing thresholds. The use of `reverse_ts` is preferred to keep the most recent data first.

   **Failure mode:** over-sharding increases read amplification and cost for tenant scans; under-sharding causes tablet hotspots and write throttling. Mitigation is controlled resharding with dual-write migration windows.

3. **Per-tenant BigQuery cost attribution and hard budget controls.**  
   Stamp every row/job with `tenant_id`, `pipeline`, and `environment` labels. Partition by event date, cluster by `tenant_id`, and use reservations or slot commitments with quota guardrails per workload class. Define monthly tenant cost caps and downgrade policy (for example, move non-critical aggregates from near-real-time to hourly) when spend thresholds are crossed. 
    
   **Failure mode:** accurate attribution without enforcement only gives visibility, not protection. If budgets are soft, one tenant can consume most slots and delay everyone else. Mitigation is policy-as-code with automatic throttling and workload shedding.
