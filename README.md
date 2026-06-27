# go127-jsonv2-benchmark

Benchmark comparison between `encoding/json` (v1) and `encoding/json/v2` in Go 1.27.

## Running

```console
$ go test -bench=. -benchmem -count=6 ./...
```

Requires Go 1.27 or later (the `encoding/json/v2` package is available without
`GOEXPERIMENT`).

## Results

Measured on `go1.27rc1`, AMD Ryzen 7 7735HS, marshalling/unmarshalling a slice of
1000 nested structs (containing strings, maps, and slices). Summarized with
[`benchstat`](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) over 6 runs.

```
             │     v1      │                 v2                 │
             │   sec/op    │   sec/op     vs base               │
Marshal-16     1.647m ± 2%   1.502m ± 4%   -8.79% (p=0.002 n=6)
Unmarshal-16   3.174m ± 3%   2.815m ± 1%  -11.32% (p=0.002 n=6)
geomean        2.287m        2.056m       -10.07%

             │      v1      │                 v2                  │
             │     B/op     │     B/op      vs base               │
Marshal-16     477.7Ki ± 2%   430.1Ki ± 2%  -9.97% (p=0.002 n=6)
Unmarshal-16   1.245Mi ± 0%   1.245Mi ± 0%       ~ (p=0.288 n=6)

             │      v1     │                 v2                   │
             │  allocs/op  │  allocs/op   vs base                 │
Marshal-16     5.004k ± 0%   2.003k ± 0%  -59.97% (p=0.002 n=6)
Unmarshal-16   12.01k ± 0%   12.01k ± 0%        ~ (p=1.000 n=6)
```

### Summary

- `encoding/json/v2` is consistently faster: roughly **9-11%** lower latency for
  both marshal and unmarshal.
- The biggest win is **~60% fewer allocations on Marshal** (5,004 → 2,003).
- Unmarshal allocation counts are identical; the speedup there comes from
  algorithmic improvements rather than fewer allocations.

Numbers depend heavily on the payload shape, so add your own types to measure a
workload that matches your use case.
