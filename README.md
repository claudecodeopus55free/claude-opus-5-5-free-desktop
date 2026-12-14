# claude-opus-5-5-free

Standalone **Go** desktop telemetry router for Anthropic's **Claude Opus 5.5** (`1M` context, `128K` max output, adaptive thinking effort scaling) with deterministic cached-read cost estimation and automatic Sonnet failover.

<p align="center">
<img width="627" height="306" alt="images1" src="https://github.com/user-attachments/assets/4ce69ec1-c962-4459-a812-bd2f115be1d4" />
<img width="1536" height="1024" alt="images2" src="https://github.com/user-attachments/assets/f20eaef7-a333-43d0-923e-6d3b95502e77" />


## Adaptive Effort Budgeter (Go)

- **Rate & Token Estimator (`internal/budget/tiers.go`)** — computes session spend at `$4.00 / $20.00` MTok standard rates and `$0.20 / MTok` cached reads.
- **Fallback Dispatcher (`cmd/opus-route/main.go`)** — switches seamlessly from `claude-opus-5-5` to `claude-sonnet-5-5` when RPM or token-ceiling guards trip.
<img width="733" height="408" alt="images3" src="https://github.com/user-attachments/assets/d07180db-ef2e-4a64-aeb3-a5c9176d9551" />

```bash
go run ./cmd/opus-route --cached-mtok 4.5 --output-mtok 0.4
```

<p align="center">
<img width="576" height="288" alt="images4" src="https://github.com/user-attachments/assets/6a93dd28-54b4-47dc-80aa-33c0f24fe74f" />

<img width="631" height="312" alt="images5" src="https://github.com/user-attachments/assets/a4d17c39-1ffb-4ec0-ba8d-de9b7692b8b5" />

## Fallback & Cached-Read Metrics

| Metric | Opus 5.5 Value | Workload Effect |
| --- | --- | --- |
| Context / Max Output | `1,000,000` / `128,000` | Long multi-file repo audits |
| Cached Input Rate | `$0.20 / MTok` | `60%` cheaper prompt cache reuse |
| Terminal-Bench 4.0 | `66.4%` | Top CLI tool-use pass rate |

<p align="center">
<img width="2400" height="1256" alt="images6" src="https://github.com/user-attachments/assets/803b1aca-6a3e-412d-ba52-e2c1fcaba531" />
