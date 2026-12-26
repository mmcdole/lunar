# Lua call windows, array access and compiler jump lists

Fannkuch used **15–22% less time** across four builds. Passing all results
of one Lua call into another and compiling long logical chains also improved
in every build. Sparse table access cost about 1% more. In a separate
[follow-up](#serialized-follow-up-on-the-mac-mini) with the default build,
the 13 Are We Fast Yet programs used 2.2% less time overall. The four
Benchmarks Game programs used 4.9% less, mostly from Fannkuch.

This is a local investigation on an Apple M6 Mac mini, darwin/arm64. The
baseline is `3e82b1ac58ea3f670f3ba43845ae1c64a86f549f`. The candidate
source matches [`117c218`](https://github.com/mmcdole/lunar/commit/117c218811e1c424d21ac74dc2035d3fe3585d29),
including the file moves. Its root production Go source digest is
`6c74c1818132668ee5271733233b8de2197c5f6f40ee97fbd126963568acc21e`
(SHA-256 of each sorted non-test Go filename, NUL, then its contents,
concatenated in order). The public Go documentation matched byte for byte.
No change to the Lua chunk format or the embedding API was needed.

## What changed

- **Calls.** Like [Lua 5.1's interpreter](https://www.lua.org/source/5.1/lvm.c.html#luaV_execute),
  Lunar can use the stack top set by the preceding instruction for open
  arguments. Verified calls to fixed-arity Lua functions can also request
  all results without reserving a fixed output window. Known-count returns
  can set the new top directly. Pending collection, context checks and
  continuations still take priority on open returns. A direct tail call
  whose registers fit reuses the current result destination and skips
  general layout planning. Tail calls still close captured locals before
  moving arguments.
- **Arrays.** The executor handles an exact integer key with a live array
  slot before entering generic lookup or replacement. Deletion updates
  occupancy. Holes and non-integer keys still follow the existing path,
  including metamethods. Unlike the [earlier shared lookup experiment](../2026-09-07-linux-amd64-array-access/),
  the shortcut is local to Lua instructions. Sparse reads can pay for a
  second numeric check. This is a cost to watch.
- **Compilation.** Lunar keeps [Lua-style pending jumps](https://www.lua.org/source/5.1/lcode.c.html#luaK_concat)
  linked through their instruction offsets. Remembering the tail makes
  each join constant time. Repeatedly appending exits in a long logical
  expression used to walk the growing list on every join. Short-circuit
  lowering now has one implementation for both truth values.
- **Organization.** `compiler_control.go` groups jump patching and condition
  lowering. `stack.go` shares one growth policy across the frame and value
  stacks. `call_nested.go` covers callback reentry and `table_hash.go`
  covers the record store. The root package gained two production files
  and lost 40 lines overall. No speed claim is attached to file naming or
  ordering.

## Measurements

Each cell is the median **percentage change in elapsed time within pairs**
with a distribution-free interval in brackets. Negative is faster. Results
stay separate by build. Go 1.27.4 is the default. The layout test uses
`-ldflags=-randlayout=771` and the inlining stress test uses
`-gcflags=github.com/mmcdole/lunar=-l`, both with Go 1.27.4.
Go 1.26.5 uses its default compiler and linker.

The default, second compiler and randomized layout each have 15 pairs.
The inlining stress test has nine. A separate n-body repeat used 60 pairs
of two timed iterations because the initial differences varied by build.
Each sample ran in a fresh process. The order alternated within each build.
For each row sort the values of `100 * (candidate / baseline - 1)`.
The one-based interval endpoints are 4 and 12 of 15, 2 and 8 of 9, or
22 and 39 of 60. These are nominal 96–97% intervals for independent pairs.
Other jobs ran on this shared machine, including some tests and CBOR runs.
Power, scheduling and background load were uncontrolled. Treat small
differences and isolated wins as exploratory. All comparisons are Lunar
against Lunar on one CPU architecture.

### Complete programs

| Workload | Go 1.27.4 | Go 1.26.5 | Random layout | No inlining |
|---|---:|---:|---:|---:|
| Binary trees | -1.3 [-2.7, +0.9] | +1.0 [-2.5, +1.8] | -1.9 [-3.5, -0.9] | -3.4 [-6.1, +5.9] |
| Fannkuch redux | -19.8 [-21.8, -18.1] | -14.6 [-16.6, -9.6] | -22.1 [-23.5, -20.4] | -14.6 [-21.8, -10.4] |
| N-body | +0.9 [-3.7, +5.5] | +5.7 [-1.4, +17.8] | -1.6 [-5.9, +6.8] | -3.5 [-11.0, +5.5] |
| Spectral norm | -5.2 [-6.6, +1.3] | -4.9 [-9.5, +1.5] | -4.9 [-5.8, -1.5] | +0.2 [-4.7, +3.3] |
| N-body repeat | +1.6 [-2.1, +6.4] | +0.8 [-1.7, +4.0] | -2.6 [-4.2, +1.5] | — |

Fannkuch improved in every pair in all four configurations. Its default
median went from 11.03 to 8.77 ms. Spectral norm improved less consistently.
The n-body repeat did not establish a regression or a gain. Binary trees
showed little repeatable change.

### Focused benchmarks

| Workload | Go 1.27.4 | Go 1.26.5 | Random layout | No inlining |
|---|---:|---:|---:|---:|
| Open calls, one value | -53.5 [-54.9, -51.3] | -53.0 [-54.9, -50.1] | -54.1 [-55.2, -51.0] | -40.2 [-45.6, -36.1] |
| Open calls, four values | -24.0 [-27.1, -17.5] | -23.8 [-27.3, -19.7] | -24.8 [-29.5, -18.3] | -17.6 [-21.2, -9.3] |
| Fixed tail call | -18.2 [-19.6, -14.9] | -17.0 [-19.0, -13.6] | -19.8 [-22.8, -18.7] | -10.2 [-16.0, -3.4] |
| Fixed call, one result | +0.1 [-0.9, +2.2] | +1.2 [-2.6, +3.8] | -0.3 [-7.1, +2.6] | +6.0 [-4.2, +9.4] |
| Dense array | -15.2 [-19.2, -14.0] | -15.4 [-18.1, -12.6] | -14.9 [-18.1, -12.0] | -4.3 [-10.2, +0.1] |
| Dynamic string key | -3.1 [-6.6, -1.8] | -5.4 [-11.5, -0.3] | -0.9 [-3.7, +1.0] | -0.1 [-1.6, +6.7] |
| Sparse keys | +0.5 [-3.4, +2.4] | +1.1 [-0.4, +2.2] | +1.3 [+0.3, +2.6] | +1.4 [-0.8, +9.4] |
| Compile 4,096 `or` operators | -97.0 [-97.1, -96.8] | -96.9 [-96.9, -96.6] | -97.2 [-97.3, -96.8] | -98.2 [-98.3, -98.1] |
| Compile ordinary source | +0.1 [-3.1, +0.5] | +0.7 [-4.0, +5.7] | -1.0 [-3.6, +0.7] | +3.8 [-1.9, +13.6] |

In the default build, 1,000 nested `id(id(x))` iterations went from 52.0 to
25.4 µs and 1,000 `first(expand(x))` iterations from 58.5 to 43.8 µs.
The latter passes four results, which can extend beyond the caller's live
frames and require checked entry. The fixed one-result control showed no
clear gain. The dense loop benefited less without inlining. The sparse
loop was slightly slower in all four configurations, with only the random
layout interval excluding zero.

Compiling the long chain went from 10.80 ms to 0.336 ms in the default
build. This affects loading source. Execution of the resulting code is
unchanged. The ordinary compile fixture allocated 8,960 instead of 8,904
bytes in 118 allocations. The larger jump descriptors explain the extra
space. The long chain held at 493,504 bytes and 60 allocations. All focused
executor loops remained allocation-free in the default build.

### Interpreter and embedding controls

| Workload | Go 1.27.4 | Go 1.26.5 | Random layout |
|---|---:|---:|---:|
| Numeric loop | +1.0 [-2.3, +2.5] | +1.7 [-2.5, +4.7] | +1.5 [-1.4, +3.9] |
| Fixed Lua calls | -0.1 [-6.8, +5.9] | +4.3 [-1.1, +11.1] | -1.5 [-4.3, +6.8] |
| Field read/write | -0.9 [-5.0, +6.7] | +5.6 [-5.7, +10.2] | -0.3 [-2.8, +3.4] |
| String append | +4.1 [-2.9, +12.6] | +0.4 [-3.9, +3.3] | +1.7 [-1.7, +12.7] |
| Go calls Lua | -1.8 [-2.4, +0.6] | +2.3 [-3.1, +3.9] | +3.0 [-1.3, +7.2] |
| Lua calls Go | -0.6 [-6.0, +1.2] | -0.5 [-7.8, +1.4] | -0.6 [-6.4, +9.0] |
| String echo | 0.0 [-1.3, +2.3] | -2.8 [-6.3, -1.0] | -0.4 [-2.6, +4.3] |
| Reuse Go table | -3.7 [-4.9, +0.3] | -4.7 [-6.5, +0.6] | -5.6 [-11.4, -0.2] |
| Build Go table | -1.3 [-5.6, +7.3] | -0.5 [-4.0, +6.7] | +3.1 [-2.5, +8.7] |

The controls show no consistent broad speed change. The default median
allocation count stayed at zero except for string append (248) and building
a Go table (6), both unchanged. The complete programs' allocation counts
differed by at most one in the default build. These counters measure
allocation traffic. Retained memory was outside this combined timing run.

### CBOR application

The [CBOR harness](../../cbor/) checks decoded graph structure and a
round-trip digest after timing. It used fresh processes in randomized order
with two discarded warmup pairs, then 60 pairs for the small graph and 15
for the large graph. Here the percentage is the change between medians
with a paired 95% bootstrap interval from `cmd/compare` (10,000 resamples,
seed 1). Times are milliseconds.

| Graph | Go | Operation | Baseline | Candidate | Time change |
|---|---|---|---:|---:|---:|
| Small | 1.27.4 | Load | 0.733 | 0.681 | −7.09% [−8.69, −6.15] |
| Small | 1.27.4 | Save | 0.646 | 0.629 | −2.64% [−3.43, −1.75] |
| Small | 1.26.5 | Load | 0.747 | 0.703 | −5.85% [−6.84, −4.97] |
| Small | 1.26.5 | Save | 0.662 | 0.641 | −3.14% [−4.37, −1.71] |
| Large | 1.27.4 | Load | 942.089 | 908.965 | −3.52% [−8.76, +1.64] |
| Large | 1.27.4 | Save | 817.838 | 808.717 | −1.12% [−4.79, +3.57] |

Small graph times improved on both compilers. Both large graph intervals
include zero. Median allocated bytes changed by less than 0.1% in every
CBOR comparison. Small graph allocation counts changed by at most one.
Large load went from 665,744 to 665,746 allocations and large save from
2,463,845 to 2,463,819.

## Serialized follow-up on the Mac mini

The first follow-up covered all 13 [Are We Fast Yet](../../PROGRAMS.md#are-we-fast-yet)
programs. Each sample ran the full configured inner loop once after the
harness warmup. Each program checked its output. Baseline and candidate
ran in separate processes, alternating which went first over 15 pairs.
The only runtime measured here was Lunar. No other benchmark ran alongside
the comparison. Go 1.27.4 used the default compiler and linker settings.

| Program | Baseline (ms) | Candidate (ms) | Paired time change (%) |
|---|---:|---:|---:|
| Richards | 195.0 | 193.9 | −2.8 [−9.8, +2.0] |
| DeltaBlue | 39.2 | 37.9 | −0.3 [−10.2, +5.3] |
| JSON | 235.4 | 225.2 | −2.2 [−9.9, +7.6] |
| CD | 816.3 | 805.7 | +0.1 [−4.0, +0.8] |
| Bounce | 189.2 | 187.8 | −2.3 [−6.6, +1.2] |
| List | 205.6 | 163.6 | −5.3 [−23.1, −0.9] |
| Mandelbrot | 209.3 | 216.1 | +1.9 [−0.7, +6.1] |
| NBody | 447.3 | 444.2 | −0.9 [−7.9, +8.4] |
| Permute | 193.2 | 192.2 | +0.8 [−13.5, +6.8] |
| Queens | 197.2 | 193.6 | −4.0 [−8.2, +1.7] |
| Sieve | 202.7 | 187.7 | −8.0 [−10.0, −4.6] |
| Storage | 193.7 | 193.0 | +0.1 [−3.1, +2.4] |
| Towers | 291.7 | 282.0 | −3.6 [−5.5, −0.3] |

The time columns are separate medians. The last column uses the same
paired calculation as the program table above. The ratio of separate
medians can differ substantially from the median change within pairs.
Only List, Sieve and Towers had intervals entirely on the faster side.
The intervals are per workload, without a multiple-comparison correction.
Median allocations were unchanged on 12 programs. JSON's median went
from 474,301 to 474,369 allocations, within the run-to-run variation.

Giving each of the 13 programs equal weight, the suite used **2.2% less
time** [−4.6%, −1.5%]. For each pair, take the geometric mean of the 13
candidate-to-baseline ratios, then summarize those 15 changes as above.
The candidate was faster by this measure in 14 pairs. This describes the
mix of programs in this suite. An application that spends most of its time
in a single operation can behave quite differently.

A separate instrumented build counted successful shortcuts after warmup.
List used 353,000 open call entries and 351,500 tail replacements without
any live array hits. Sieve updated 11,069,000 live array elements. Towers
read and updated 3,240,800 live elements each. Permute also read and updated
over five million elements each, yet its timing was inconclusive. Coverage
alone does not predict an end-to-end gain.

```sh
(cd benchmarks && "$out/app" -test.run='^$' -test.cpu=1 -test.benchmem \
  -test.benchtime=1x -test.bench='^BenchmarkAWFY$/./^runtime=lunar$')
```


### Longer program and control runs

The second follow-up used a 250 ms target for each benchmark, again with
15 alternating pairs on Go 1.27.4. No other benchmark ran concurrently.
Individual pairs still varied considerably, including on the embedding
controls. The intervals describe that variation.

| Workload | Paired time change (%) |
|---|---:|
| Binary trees | +1.1 [−2.5, +7.9] |
| Fannkuch redux | −20.2 [−25.4, −14.0] |
| N-body | +3.7 [−1.8, +13.4] |
| Spectral norm | −5.1 [−7.8, +2.0] |
| Numeric loop | +0.1 [−1.4, +0.8] |
| Fixed Lua calls | −4.0 [−10.7, +3.6] |
| Field read/write | −0.5 [−4.1, +6.0] |
| String append | −1.2 [−6.0, +1.8] |
| Go calls Lua | +1.2 [−5.3, +9.3] |
| Lua calls Go | +1.5 [−6.7, +8.4] |
| String echo | +0.4 [−7.7, +5.0] |
| Reuse Go table | −2.3 [−7.1, +6.1] |
| Build Go table | +0.8 [−9.0, +8.9] |
| Dense array | −15.5 [−19.1, −8.8] |
| Sparse keys | +1.8 [−5.4, +6.5] |
| Vararg call and return | −4.7 [−8.1, +3.9] |
| Fixed call, zero results | +0.2 [−7.2, +8.2] |
| Fixed call, one result | +1.1 [−1.1, +6.9] |

The four Benchmarks Game programs together used **4.9% less time**
[−9.2%, −1.6%] by the same paired geometric mean calculation. Fannkuch
accounts for most of that gain. Excluding it leaves −0.2% [−5.1%, +5.1%].
Dense arrays improved in 14 pairs. Sparse keys were slower in 10 pairs.
None of the interpreter or embedding controls showed a clear change.
Their median allocation counts were unchanged, as were those of the five
executor benchmarks. Binary trees added one allocation per operation.
The other three programs had unchanged median counts.

```sh
"$out/root" -test.run='^$' -test.cpu=1 -test.benchmem -test.benchtime=250ms \
  -test.bench='^BenchmarkExecutor(DenseTableLoop|SparseTableLoop|VarargCallReturn)$|^BenchmarkExecutorLuaCallMatrix$/^(one_result|zero_results)$'
(cd benchmarks && "$out/app" -test.run='^$' -test.cpu=1 -test.benchmem \
  -test.benchtime=250ms -test.bench='^Benchmark(Programs|Interpreter|Embedding)$/./^runtime=lunar$')
```

### Checking sensitivity to string hashing

Lunar chooses a random seed for string hashes in each process. This can
change how often lookups collide. To reduce this source of variation,
a disposable harness linked the two versions as separate Go packages in
one binary. Both initialized `stringHashSeed` from one shared
`maphash.MakeSeed()` value. Each of 15 fresh processes timed one operation
per version after warmup, alternating the order between processes. The
benchmark harness used the same inputs and result checks for each version.
This changes the binary layout and shares process state, so keep these
results separate from the unmodified binaries.

| Workload | Paired time change (%) |
|---|---:|
| AWFY JSON | −1.1 [−4.0, +0.7] |
| AWFY List | −1.6 [−6.5, +1.1] |
| AWFY Mandelbrot | −0.3 [−3.6, +1.9] |
| AWFY NBody | +1.0 [−1.6, +7.1] |
| AWFY Permute | −4.6 [−6.3, +0.1] |
| AWFY Sieve | −10.0 [−13.1, −8.2] |
| AWFY Towers | −1.7 [−2.5, +1.2] |
| Binary trees | −1.7 [−5.1, +3.1] |
| Fannkuch redux | −20.3 [−20.8, −18.3] |
| N-body | −0.4 [−0.7, +1.7] |
| Spectral norm | −5.7 [−6.1, −5.0] |

Fannkuch and Sieve improved in all 15 pairs. The initial List and Towers
gains were less clear here. Neither n-body workload showed a clear change.
The median paired difference in allocation count was zero for all 11
workloads. This check used `-test.benchtime=1x`, `-test.cpu=1` and
`-test.benchmem` with the same Go version and environment as the two
serialized runs. No shared seed or duplicate runtime ships in Lunar.

## Experiments left out

- Coallocating small arrays with table headers cut binary-trees allocations
  from roughly 1.01 million to 675 thousand. Elapsed changes went from
  −1.9% to +10.0% to −6.1% across the default and two alternate layouts
  (six pairs each). Growth could strand 16–64 extra bytes per table.
- Sizing the heap scanner's string map from the previous scan roughly halved
  allocated bytes on repeated 65,536-distinct-string scans. A 262,144-entry
  cap reduced median allocation traffic in a four-pair large CBOR save
  pilot from 309 to 274 MB, but the load median worsened from 1,037 to
  1,104 ms. A stale hint also risks a large transient allocation after
  the graph shrinks. A smaller cap had little benefit. The pilot is too
  short to establish the direction of the timing change.
- Sharing the array read shortcut across all raw readers added overhead
  when inlining was disabled. Compiler scratch reuse and linear search in
  tiny constant pools had inconsistent effects on ordinary compile time.

## Validation and reproduction

Root tests including Lua conformance passed with Go 1.25.0, 1.26.5 and
1.27.4. Go 1.27.4 also passed `go vet ./...` and `go test -race ./...`
at the root, and tests and vet in `benchmarks` and `benchmarks/cbor`,
including the CBOR stock configuration. Linux amd64 and 386 test binaries
cross-compiled. Only Darwin arm64 was executed.

Separate compiler checks compared 2,032 binary dumps and two jump-range
errors with the baseline. An isolated call experiment compared 43,248
stack configurations with checked behavior. Permanent tests cover joined
jump chains, extended and empty result windows, collection and context
fallback, oversized tail calls, deletion and cached metamethod absence.

Use separate disposable source copies and the same Go compiler and build
flags within each pair. Add only the new `BenchmarkExecutorOpenCalls` and
`BenchmarkCompileLogicalChain` functions and their imports to the baseline
tests. Run from a verified build job with outputs in the job. These are
the inner commands for the wrapped process, with `out` unique per build.

```sh
go test -c -o "$out/root" .
(cd benchmarks && go test -c -o "$out/app" .)
(cd benchmarks/cbor && go build -o "$out/cbor" ./cmd/workload)
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=off
"$out/root" -test.run='^$' -test.cpu=1 -test.benchmem -test.benchtime=75ms \
  -test.bench='^BenchmarkExecutor(DenseTableLoop|DynamicStringKeyLoop|SparseTableLoop)$|^(BenchmarkExecutor(OpenCalls|LuaCallMatrix|TailCallMatrix)|BenchmarkCompileSource)$/(^one$|^four$|^fixed$|^one_result$)|^BenchmarkCompileLogicalChain$/^or$/^4096$'
(cd benchmarks && "$out/app" -test.run='^$' -test.cpu=1 -test.benchmem \
  -test.benchtime=75ms -test.bench='^BenchmarkPrograms$/./^runtime=lunar$')
(cd benchmarks && "$out/app" -test.run='^$' -test.cpu=1 -test.benchmem \
  -test.benchtime=85ms -test.bench='^Benchmark(Interpreter|Embedding)$/./^runtime=lunar$')
```

For the n-body repeat select `^BenchmarkPrograms$/^program=nbody$/^runtime=lunar$`
and `-test.benchtime=2x`. For CBOR follow the [paired sampling commands](../../cbor/README.md#fresh-process-paired-sampling)
with the two Lunar binaries, one generated fixture per preset shared
across builds, `-measurement timing -warmups 2 -seed 1` and the counts
above. No external runtime was timed. Raw samples and disposable experiments
remain outside the repository.
