# Local profiling

From the repository root, run:

```sh
make profile
go tool pprof -top -cum reports/greetings.pprof
```

`make profile` runs `BenchmarkGreetings` with CPU sampling enabled, saves the
profile and test binary under `reports/`, and prints a table sorted by flat
CPU time. For interactive analysis, run `go tool pprof reports/greetings.pprof`
and try `top20`, `top20 -cum`, and `list Greet`. Increase `-benchtime` in the
Makefile if the profile contains too few samples.

The benchmark cycles through four fixed names and calls the service directly.
It includes structured log formatting to `io.Discard`, but not HTTP, startup,
or log output I/O. `BenchmarkGreetings` in
`internal/domains/greetings/benchmark_test.go` is the place to adapt the
workload to representative inputs. Keep setup outside the measured loop.

For timing and allocation measurements, use the unprofiled `make benchmark`.
Save baseline and patch results under identical conditions and compare them
with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat). A profile
helps find CPU hot spots; it is not proof of a latency improvement or a CI
performance gate. Use synthetic inputs and keep profile artifacts out of Git.
