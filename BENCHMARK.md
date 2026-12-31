# Local ledger measurements

Run go run ./cmd/measure from the configured project root. The run seeded 1,000 distinct synthetic Observations and then issued a grant and audited read for each. docs/raw.json contains the raw microsecond series and CPU identifier, logical CPU count, OS and Go version. Each history sample averages 25 calls for the latest 100 decisions. Single history calls were too short for this timer. Measurements precede the dependency update and exclude Fabric and HTTP.

| Operation | Samples | p50 µs | p95 µs | p99 µs |
|---|---:|---:|---:|---:|
| Grant | 1000 | 5748 | 8612 | 12263 |
| Read | 1000 | 6062 | 9885 | 15653 |
| History batch mean | 200 | 244 | 366 | 568 |

The committed JSON is a snapshot. A new run writes `.runtime/bench-*/raw.json` in a separate directory.
