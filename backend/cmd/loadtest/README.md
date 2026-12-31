# Deployment load test

Run this tool from your laptop or another workstation — never from the NAS
being measured.

## Quick start (Single Benchmark Link)

1. Open `/admin/benchmark` in the deployed app (Admin/Owner only).
2. Click **Create Benchmark Sandbox** — it creates a disposable `[LOADTEST]`
   event, quiz, and test image, and starts Question 1 immediately.
3. Copy the single **Benchmark Link** and run from the repository root:

```sh
./scripts/benchmark.sh 'https://quiz.example.com/admin/benchmark?event=...&module=...&media=...&players=150'
```

Or run `./scripts/benchmark.sh` with no arguments and paste the link when prompted.

The tool automatically:
- verifies the target event is a `[LOADTEST] ` sandbox event,
- detects the active question index and `runId`,
- registers each virtual player, opens WebSockets, downloads the test image,
  polls the event endpoint, sends a simultaneous answer burst with valid
  `submissionId` + `runId`, and verifies every `answer:ack` and observer update.

Click **Next Question** or **Reset & Restart** in `/admin/benchmark` to reuse
the exact same link for back-to-back runs (e.g. 25, 50, 100, 150, 200, 250).

## Optional overrides

You can override any preset from the link via flags:

```sh
./scripts/benchmark.sh -players 250 -hold 60s -output /tmp/bench-250.json '<BENCHMARK_LINK>'
```

- `-json` prints machine-readable JSON instead of the formatted summary table.
- `-mode idle -hold 30m` runs a 30-minute connection & polling soak test.
- `-join-spread 30s` spreads player arrivals over 30 seconds instead of a simultaneous storm.
- `-origin https://quiz.example.com` overrides the Origin header when testing over LAN.

## Advanced manual mode

```sh
cd backend && go run ./cmd/loadtest \
  -ws-url wss://quiz.example.com/ws \
  -module TEST_MODULE_ID \
  -players 100 \
  -poll-url 'https://quiz.example.com/events/TEST_EVENT_ID?userId={id}' \
  -confirm I_UNDERSTAND_THIS_WRITES_TEST_ANSWERS
```

For full NAS microbenchmarks and pprof capture, see [backend/perf/README.md](../../perf/README.md).
