# Resolver Royale 🏆 

A cross-platform DNS benchmark that races 22 public resolvers against your current DNS and tells you which one is actually fastest from your location.

## Your DNS Might Be Slower Than It Should Be

ISP-assigned DNS resolvers are often the bottleneck you never think to check. Switching to a faster public resolver can shave milliseconds off every single network request your machine makes — page loads, API calls, `git fetch`, package installs. The catch: "fastest" depends entirely on where you are. Cloudflare wins in some regions, Google in others, Quad9 somewhere else. Without measuring from your own machine, you're guessing.

## Benchmark, Rank, Apply

Resolver Royale fires 50 queries per server (5 iterations across 10 popular domains) against 22 DNS providers — including your current resolver — and scores each one on a weighted composite of average latency, median latency, jitter, and reliability. Results are ranked with letter grades (A+ through F), and the winner comes with a copy-paste command to switch your DNS immediately.

## Example

```
  Current DNS:  192.168.1.1
  Source file:  /etc/resolv.conf

  Benchmarking 23 servers in parallel ...

  Rank  Name                      IP               Avg    Med    Jitter  Rel%   Score  Grade
  ────  ────────────────────────  ───────────────  ─────  ─────  ──────  ─────  ─────  ─────
     1  Cloudflare                1.1.1.1          8.2ms  6.0ms  42ms    100%   90.3   A
     2  Google                    8.8.8.8          12.1ms 10.0ms 38ms    100%   87.6   A-
     3  Quad9                     9.9.9.9          15.4ms 12.0ms 51ms    100%   84.1   B+
   ...

  ╔══════════════════════════════════════════════════════════════════╗
  ║  🏆  Fastest DNS: Cloudflare
  ║     IP:          1.1.1.1
  ║     Score:       90.3 (A)
  ╚══════════════════════════════════════════════════════════════════╝
```

## Usage

```bash
# Build (Go 1.23+, no other dependencies)
go build -o resolver-royale .

# Run the benchmark
./resolver-royale

# Apply the fastest DNS (requires sudo)
sudo ./resolver-royale --apply

# Restore DHCP defaults
sudo ./resolver-royale --restore
```

Cross-compile for another machine:

```bash
GOOS=linux GOARCH=amd64 go build -o resolver-royale-linux .
```

## Speed: Go vs. the Original Bash Script

Resolver Royale started as a bash script (`dig` + `bc`). The Go rewrite was timed against it, back to back, on the same Mac and network:

| Version | Wall time | CPU time |
|---|---|---|
| bash (`dns-benchmark.sh`) | 3:57.6 (237.6s) | 25.2s |
| Go | 15.4s | 0.29s |

That is about **15× faster**: **93.5% less wall time** and about 99% less CPU time.

Most of the gain comes from design:

- **Dead servers are skipped early.** One resolver did not answer at all in that run. Bash waited out all 50 of its queries at a 3s timeout each: 150s of the 237s total. Go gives up after the first 5 failures.
- **Servers are tested in parallel.** Bash tested them one at a time. Go tests all of them at once, and each server's own queries still run one after another, so its timings stay clean.
- **No process per query.** Bash started `dig`, `awk` and `bc` for every query. Go sends the UDP packet itself.

## License

[MIT](LICENSE)

<BR>
