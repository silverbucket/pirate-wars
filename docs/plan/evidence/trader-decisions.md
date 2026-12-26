# Trader decisions before the pirate

26 December 2026. TP-7 working tree against `561ba3d`. Automated tests and play only.

On seed 42, the old game supplied five consecutive 128-tick digests. Each includes every trader's position, heading, sail, speed, progress, route, cargo and waiting state, all port stocks and the traffic random stream on every tick. Mac and Chromium matched all five. A separate test reversed the order of decisions at a berth, at sea and in a fight. The same ships chose the same actions without changing their saved passages.

Run `TRAFFIC_TIMING=1 go test . -run '^Test(TraderReplay|TrafficTickBudget)$' -count=1 -v` and `go test ./cmd/npc`. For Chromium, compile the root test with `GOOS=js GOARCH=wasm go test -c -o test.wasm .` and run through Go's wasm_exec.js with the same filter and environment.

| Platform | Tick p95 | Budget |
| --- | ---: | ---: |
| Mac | 41.3 µs | 300 µs |
| Headless Chromium | 200 µs | 1,500 µs |

Ten fresh voyages, each with ten bursts of 64 ticks. This excludes drawing and world setup. The browser test harness reported a resize callback after Go exited. The running browser game showed no such error. Other hardware and larger fleets remain unmeasured.

From the title press **B**, then **O** for Crown Reef and click **Resume**. Watch the marked ship circle while the unmarked trader passes the harbour. The Cutthroat went from 1.0 to 2.8 tiles away and the flagship took five points of damage.

![The Cutthroat alongside](tp-7-after.webp)
![The Cutthroat turning away](tp-7-end.webp)
