# Mac mini runtime comparison, 2026-12-25

This run supplies the README timing tables. It compares three runtimes
on identical inputs on one Mac. The [VM investigation](../2026-12-25-darwin-arm64-vm/)
separately measures the effect of changing Lunar on that same machine.
The [previous Linux timing report](../2026-12-05-linux-amd64-sendai/) and
[retained heap measurements](../2026-09-25-linux-amd64-memory/) remain
historical measurements on their original hosts.

## Method

- Apple M6 Mac mini (Mac18,5), Darwin 27.2.0, arm64, Go 1.27.4.
- Lunar source and benchmark harness match commit
  [`117c218`](https://github.com/mmcdole/lunar/commit/117c218811e1c424d21ac74dc2035d3fe3585d29).
  The runner recorded local snapshot
  `8e559d11e90b5601692dc2018c6b3c58ecbf33dd` with clean Git tree
  `c1ab826289e8bea3ad0da8f9bffec82367317b5c`. Only benchmark documentation
  differs between the local snapshot and that commit.
- GopherLua `v1.1.2` and Shopify go-lua
  `v0.0.0-20250718183320-1e37f32ad7d0` from the benchmark module.
- AC power, no CPU affinity, no other measurement jobs on the machine.
  Background activity and frequency were uncontrolled. The runner set
  `GOGC=100`, `GOMEMLIMIT=off`, `GOMAXPROCS=1` and `-cpu=1`.
- Fifteen rounds with rotating order and one fresh test process per runtime
  per round. The 500 ms target applies to each benchmark. One iteration
  can exceed it. Loading, setup, warmup and Go-side result checks are outside
  the timed loop. [Are We Fast Yet](../../PROGRAMS.md) also verifies results
  in Lua during that loop. The [Benchmarks Game harness](../../program_compare_test.go)
  uses depth 12 for binary-trees, size 8 for fannkuch-redux, 20,000 steps
  for n-body and size 150 for spectral-norm.

All 45 processes passed. Each of the 26 workloads has 15 observations for
each runtime, giving 1,170 measurements. Each cell below shows the median
time per operation and the fourth and twelfth sorted observations in
brackets. For independent samples this is a 96.5% distribution-free interval
for the median. Fresh string hash seeds can produce substantial variation
on small, full record tables. Treat overlapping results cautiously.

## Are We Fast Yet

| Workload | Lunar | GopherLua | go-lua |
|---|---:|---:|---:|
| Richards (ms) | 191.6 [188.7, 196.0] | 683.5 [666.3, 697.4] | 846.0 [835.3, 855.8] |
| DeltaBlue (ms) | 41.24 [40.10, 41.74] | 105.9 [102.3, 110.6] | 4,942.4 [4,895.9, 5,062.1] |
| JSON (ms) | 229.7 [225.6, 235.8] | 636.6 [621.9, 647.6] | 725.0 [702.7, 738.2] |
| CD (ms) | 815.8 [789.1, 827.2] | 2,185.7 [2,091.9, 2,239.5] | 2,502.4 [2,450.2, 2,569.5] |
| Bounce (ms) | 192.9 [189.5, 200.6] | 1,045.6 [1,031.7, 1,083.8] | 1,135.0 [1,122.1, 1,144.2] |
| List (ms) | 170.0 [158.8, 206.9] | 439.9 [430.2, 447.2] | 484.7 [480.4, 501.0] |
| Mandelbrot (ms) | 216.3 [214.4, 221.2] | 765.1 [744.0, 793.6] | 945.9 [921.7, 982.9] |
| NBody (ms) | 438.1 [425.5, 471.7] | 2,261.9 [2,193.1, 2,306.3] | 2,827.4 [2,791.2, 2,901.9] |
| Permute (ms) | 192.4 [186.2, 202.1] | 521.0 [505.4, 537.3] | 680.0 [656.6, 708.3] |
| Queens (ms) | 196.1 [186.2, 202.2] | 445.9 [436.6, 457.1] | 581.8 [566.9, 644.9] |
| Sieve (ms) | 187.4 [185.1, 198.2] | 712.3 [697.1, 750.1] | 806.4 [777.8, 896.0] |
| Storage (ms) | 202.9 [196.5, 207.8] | 1,155.7 [1,143.1, 1,176.8] | 1,156.3 [1,146.4, 1,203.6] |
| Towers (ms) | 288.2 [282.4, 293.8] | 657.4 [653.2, 678.6] | 1,000.5 [993.5, 1,014.4] |

The geometric mean of the 13 medians was 213.4 ms for Lunar, 702.1 ms for
GopherLua and 1,115.0 ms for go-lua. The other runtimes took 3.29× and
5.23× as long as Lunar respectively by this measure.

## Benchmarks Game

| Workload | Lunar | GopherLua | go-lua |
|---|---:|---:|---:|
| binary-trees (ms) | 85.00 [83.94, 90.48] | 128.6 [124.3, 132.8] | 125.2 [123.6, 133.4] |
| fannkuch-redux (ms) | 8.79 [8.63, 8.95] | 23.95 [23.87, 24.76] | 26.85 [26.67, 27.56] |
| n-body (ms) | 24.80 [23.21, 26.46] | 142.0 [136.6, 149.8] | 143.2 [139.0, 147.2] |
| spectral-norm (ms) | 31.37 [30.86, 32.13] | 119.8 [115.3, 124.5] | 105.5 [103.7, 111.1] |

The geometric mean of the four medians was 27.62 ms for Lunar, 85.10 ms
for GopherLua and 84.41 ms for go-lua.

## Interpreter controls

| Workload | Lunar | GopherLua | go-lua |
|---|---:|---:|---:|
| Numeric loop, 10,000 iterations (µs) | 39.47 [39.39, 39.80] | 202.6 [199.0, 211.0] | 229.9 [224.8, 236.8] |
| Fixed Lua calls, 1,000 calls (µs) | 13.63 [13.36, 14.24] | 59.47 [58.51, 60.02] | 42.83 [42.35, 43.77] |
| Field access, 10,000 iterations (µs) | 88.01 [86.15, 92.84] | 627.1 [616.7, 666.3] | 684.4 [669.9, 723.7] |
| String append, 256 iterations (µs) | 27.32 [26.77, 28.69] | 32.30 [31.27, 34.45] | 43.52 [43.33, 45.16] |

## Embedding

| Workload | Lunar | GopherLua | go-lua |
|---|---:|---:|---:|
| Go to Lua, two scalars (ns) | 42.05 [41.31, 43.53] | 43.26 [42.06, 44.32] | 96.15 [94.87, 98.81] |
| Lua to Go, 1,000 callbacks (µs) | 32.28 [31.20, 33.09] | 71.58 [70.14, 72.83] | 56.84 [55.74, 57.26] |
| 128-byte string echo (ns) | 50.16 [48.97, 51.51] | 62.59 [60.33, 64.06] | 94.30 [93.69, 97.64] |
| Pass prebuilt table (ns) | 166.3 [163.8, 174.3] | 369.3 [357.1, 394.3] | 690.6 [670.7, 714.4] |
| Build and pass table (µs) | 1.46 [1.43, 1.54] | 0.97 [0.95, 1.02] | 1.19 [1.12, 1.22] |

Building and passing a new table took longer in Lunar than in either
comparator. Passing the same table repeatedly favored Lunar. Ordinary
Go-to-Lua scalar calls were close between Lunar and GopherLua.

## Allocation traffic

Median allocations per timed operation for selected cases follow.
The table measures Go allocation counts. The [retained memory report](../2026-09-25-linux-amd64-memory/)
measures live heap after collection on a separate machine.

| Workload | Lunar | GopherLua | go-lua |
|---|---:|---:|---:|
| Richards | 8,225 | 1,475,587 | 10,568,801 |
| DeltaBlue | 170,775 | 586,337 | 1,293,881 |
| JSON | 474,419 | 3,263,063 | 8,922,481 |
| CD | 5,121,011 | 25,785,929 | 24,842,660 |
| Storage | 368,730 | 6,457,079 | 26,402,496 |
| Binary trees | 1,009,043 | 1,009,811 | 2,533,642 |
| Pass prebuilt table | 0 | 0 | 57 |
| Build and pass table | 6 | 37 | 89 |

## Reproduction

In a clean checkout, with `out` set to an absolute output directory outside
the repository, run the following under the build wrapper on the Mac mini.

```sh
cd benchmarks
go test ./...
go vet ./...
LUNAR_BENCH_MACHINE_MODEL=Mac18,5 \
LUNAR_BENCH_CPU_MODEL='Apple M6' \
LUNAR_BENCH_POWER_POLICY='Mac mini, AC power, serialized benchmark workloads, no CPU affinity, other system activity uncontrolled' \
  ./run-comparison.sh "$out/public.txt"
```

For each benchmark name, program or case, and runtime, sort the 15
`ns/op` values and select observations 4, 8 and 12. Divide by 1,000 for
microseconds or 1,000,000 for milliseconds. For the allocation table use
observation 8 after independently sorting `allocs/op`. Calculate geometric
means using unrounded medians within each program suite. The [benchmark
protocol](../../README.md#statistical-summaries) also gives benchstat
commands for inspecting the individual rows.
