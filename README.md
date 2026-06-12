# Bouncer

A pedagogical, real-time broadcast messaging stream built to demonstrate clean decoupling principles using a high-performance **Go 1.26** backend engine and a responsive **Svelte + Bun** frontend user interface.

The visual architecture is styled with a clean, high-contrast, desaturated geometric interface inspired by the YoRHa system design language in _NieR:Automata_.

---

## Architectural Layout

```text
bouncer/
├── backend/
│   └── bouncer/        # Go 1.26 WebSocket Engine (using [github.com/coder/websocket](https://github.com/coder/websocket))
├── frontend/           # Svelte + Bun UI Engine (NieR Aesthetic)
├── Taskfile.yml        # Unified Task automation suite
└── docker-compose.yml  # Zero-Dockerfile local container sandbox
```

---

## Decoupled Synchronisation Model

Bouncer demonstrates safe state management over persistent TCP connections. The backend core drops direct network-writing blocks from its routing loop, shifting concurrency management entirely to localized channel mailboxes.

- **The Hub**: Tracks all active operator structures. When inbound payloads are broadcast, the Hub drops the message into the specific client's memory channel rather than writing to the socket directly. This isolates the core event loop from network latency or slow client performance.

- **The Client Write Pump**: A dedicated, lightweight goroutine watches its unique channel mailbox, safely flushing queued frames down the network socket asynchronously using the context-aware `wsjson` layer.

---

## Development & Initialization

Bouncer is designed to be fully containerised and environment-agnostic, running smoothly via standard local runtimes or inside lightweight rootless containers.

### Method A: Docker Compose & Podman Sandbox (Recommended)

This approach mounts your workspace directory straight into official, blank runtime containers, allowing full environment reproducibility with zero local dependency management.

1. **Spin up the sandbox:**

```bash
podman-compose up -d
```

2. **Access the infrastructure:**

- Frontend Core Interface: `http://localhost:5173`
- Backend Streaming Engine: `ws://localhost:8080/ws`

_Note: Code mapping preserves hot-reloading. Modifying files on your host machine will immediately trigger UI re-compilation inside the running container workspace._

### Method B: Native Task Runner Execution

If you prefer running the code directly on your local system runtime, ensure you have **Go 1.26+**, **Bun**, and **Task** installed.

**Boot the complete system concurrently:**

```bash
task dev
```

---

## Technical Specifications & Contracts

### Message Frame Schema (JSON)

The client-server interface communicates via structured JSON objects mapping directly between Go structures and JavaScript payloads:

```json
{
  "sender": "Operator_6B",
  "content": "Transmission test. System operational."
}
```

---

## License

Bouncer is open-source software licensed under the terms of the **BSD 3-Clause License**. See the `LICENSE` file for details.
