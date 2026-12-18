# A Tale of a Million Calls (C1M)

An engineering experiment attempting to establish and hold **1,000,000 simultaneous connections on a single Go server process** on one local Debian 13 desktop machine (16 GB RAM, AMD Ryzen 5 5600 — no cloud servers).

---

## Repository Structure

```text
C1M/
├── server/
│   ├── go.mod          # Server Go module (Go 1.27.5)
│   ├── go.sum
│   ├── main.go         # Raw TCP server (:8080), accept loop, per-conn reader
│   └── metrics.go      # Prometheus /metrics endpoint (127.0.0.1:2112)
├── clients/
│   ├── go.mod          # Client Go module (Go 1.27.5)
│   ├── go.sum
│   ├── main.go         # Load generator (-n target), holds net.Conn slice
│   ├── dialer.go       # Pool of 20 loopback source-IP dialers (127.0.0.1–.20)
│   └── metrics.go      # Prometheus /metrics endpoint (127.0.0.1:2113)
└── README.md
```

---

## Ports & Services Cheat Sheet

| Port | Service | Endpoint / URL | Purpose |
| --- | --- | --- | --- |
| `8080` | Go TCP Server | `127.0.0.1:8080` | Raw TCP listener accepting benchmark connections |
| `2112` | Go Server Metrics | `http://127.0.0.1:2112/metrics` | Prometheus metrics for `c1m-server` (isolated from `:8080`) |
| `2113` | Go Client Metrics | `http://127.0.0.1:2113/metrics` | Prometheus metrics for `c1m-client` |
| `9100` | Node Exporter | `http://localhost:9100/metrics` | Linux host kernel, RAM, CPU, FD, TCP, conntrack metrics |
| `9090` | Prometheus | `http://localhost:9090/targets` | Scrapes all targets every `2s` (`/etc/prometheus/prometheus.yml`) |
| `3000` | Grafana | `http://localhost:3000` | Live 16-panel `C1M` dashboard |

---

## Commands Reference

### 1. Run the Server and Client

**Start the Go server:**
```bash
cd ~/Projects/C1M/server
go run .
```

**Start the Go client** (example: 50,000 connections):
```bash
cd ~/Projects/C1M/clients
go run . -n 50000
```

> Always use `go run .` (not `go run main.go`) so Go compiles `metrics.go` and `dialer.go` alongside `main.go`.

---

### 2. Linux Networking & Port Tuning (Temporary — Resets on Reboot)

**Increase ephemeral port range temporarily** *(expands each loopback IP from 28,232 to 64,512 ports; `20 IPs × 64,512 = 1,290,240` tuples)*:
```bash
sudo sysctl -w net.ipv4.ip_local_port_range="1024 65535"
```

**Verify current ephemeral port range:**
```bash
/usr/sbin/sysctl net.ipv4.ip_local_port_range
```

**(Optional) Reserve service & metrics ports so Linux never assigns them as ephemeral ports:**
```bash
sudo sysctl -w net.ipv4.ip_local_reserved_ports="2112,2113,3000,8080,9090,9100"
```

---

### 3. Monitoring Stack Commands (Native Debian Services)

**Check service status:**
```bash
systemctl is-active prometheus prometheus-node-exporter grafana-server
```

**Restart Prometheus after editing `/etc/prometheus/prometheus.yml`:**
```bash
sudo systemctl restart prometheus
```

**Quick metrics sanity checks:**
```bash
curl -s localhost:2112/metrics | grep c1m_server
curl -s localhost:2113/metrics | grep c1m_client
curl -s localhost:9100/metrics | grep conntrack
```

---

### 4. Read-Only System & Kernel Diagnostics

**Check shell file descriptor limits (soft / hard):**
```bash
ulimit -Sn -Hn
```

**Inspect TCP socket summary & kernel socket memory:**
```bash
ss -s
cat /proc/net/sockstat
```

**Check key TCP & Netfilter sysctls:**
```bash
/usr/sbin/sysctl net.ipv4.ip_local_port_range net.core.somaxconn net.ipv4.tcp_max_syn_backlog net.ipv4.tcp_mem net.netfilter.nf_conntrack_max net.netfilter.nf_conntrack_count
```

**Check TCP accept queue drops / overflows:**
```bash
nstat -az TcpExtListenOverflows TcpExtListenDrops
```

**Check kernel logs for conntrack drops, SYN floods, or OOM events:**
```bash
sudo dmesg -T | grep -iE 'conntrack|overflow|oom|syn flooding|table full' | tail -n 20
```
