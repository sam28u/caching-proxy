
# Caching Proxy 🚀

A high-performance, multi-tier caching proxy built entirely in Go. Designed for developers building frontend applications, this CLI tool sits between your local environment and remote APIs to eliminate network latency, bypass rate limits, and enable seamless offline development.

## 🏗️ Architecture

This proxy utilizes a two-tier caching strategy to ensure maximum speed and reliability:
* **L1 Cache (RAM):** Saves responses directly to memory (`/tmp`) for millisecond retrieval.
* **L2 Cache (SSD):** Persists responses to disk (`~/.cache`) to survive system reboots and memory flushes.
* **Smart Fallback:** If RAM is cleared, the proxy seamlessly falls back to the SSD cache and promotes the data back to RAM.

## 📦 Installation

### The Native Way (Requires Go)
You can install the proxy globally on your machine using standard Go tools:
```bash
go install [github.com/sam28u/caching-proxy@latest](https://github.com/sam28u/caching-proxy@latest)

```

### Build from Source

```bash
git clone [https://github.com/sam28u/caching-proxy.git](https://github.com/sam28u/caching-proxy.git)
cd caching-proxy
go build -o caching-proxy main.go

```

## 🚀 Usage

Start the proxy by pointing it to your target origin API.

```bash
caching-proxy --port 8080 --origin [https://dummyjson.com](https://dummyjson.com)

```

Now, instead of fetching data from `https://dummyjson.com/products` in your frontend code, you fetch from `http://localhost:8080/products`. The proxy handles the routing, caching, and cache-busting automatically.

### Available Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--port` | `3000` | The local port the proxy will listen on. |
| `--origin` | `""` | **(Required)** The remote URL to forward requests to. |
| `--ttl` | `24h` | Time-to-live for cached responses (e.g., `30s`, `15m`, `2h`). |
| `--clear-cache` | `false` | Clears all L1 and L2 caches locally and exits immediately. |

## ⚡ Advanced Features

### ⏱️ Time-To-Live (TTL)

Control exactly how long data stays fresh. When a cached file expires, the proxy automatically deletes it and fetches a fresh payload from the origin server on the next request.

```bash
caching-proxy --port 8080 --origin [https://api.example.com](https://api.example.com) --ttl 30m

```

### 🧹 Remote Cache Invalidation

Need to flush the cache without shutting down the server? You can trigger a remote wipe via the built-in admin API using `curl`:

```bash
curl -X DELETE http://localhost:8080/admin/clear-cache

```

## 🔍 Observing the Cache

The proxy attaches a custom HTTP header to every response so you can observe the routing logic in real-time.

* `X-Cache: HIT-L1 (RAM)` - Served from memory.
* `X-Cache: HIT-L2 (SSD)` - Served from disk.
* `X-Cache: MISS` - Fetched fresh from the remote origin.

To see this in your terminal, run:

```bash
curl -i http://localhost:8080/your-endpoint

```
