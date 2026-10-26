---
date: 2026-10-26 11:35
tags:
  - architecture
  - project
  - k8s
  - go
  - k3s-sentinel
---
# 🏗️ Project Architecture: k3s-sentinel

`k3s-sentinel` is a lightweight, cloud-native diagnostic agent and automation service written in Go and hosted directly on the local k3s cluster. 

The project is built iteratively, mirroring the progression of *Learning Go* and *Kubernetes in Action*. Each sprint ticket pairs a specific Go programming concept with a Kubernetes cluster operational pattern.

```mermaid
flowchart TD
    subgraph K3sCluster ["Local k3s Cluster (Host: 192.168.100.134)"]
        SVC["Service: k3s-sentinel<br/>(ClusterIP / NodePort)"]
        
        subgraph SentinelPod ["Pod: k3s-sentinel"]
            CTR["Go Container<br/>(k3s-sentinel binary)"]
            PROBES["Health Probes<br/>(/healthz & /readyz)"]
            STORE["Local PVC<br/>(/var/log/sentinel)"]
        end
        
        API["k3s API Server"]
        DNS["CoreDNS<br/>(kube-system)"]
        
        SVC --> SentinelPod
        CTR -->|Periodically Probes| DNS
        CTR -->|Watches Pod Events| API
        CTR -->|Persists Diagnostic Dumps| STORE
    end
```

---

## 🗺️ Progressive Roadmap (The Milestone Ladder)

### Milestone 1: Minimal Daemon & Probe Engine (Current Foundation)
* **Go concepts:** Basic types, slices, maps, functions, `net/http` server.
* **Kubernetes concepts:** Pod anatomy, container port binding, liveness and readiness HTTP probes, ClusterIP Services.
* **Deliverable:** A Go web service that serves `/healthz`, `/readyz`, and `/api/v1/status`. It stores probe history in Go maps and runs as a minimal Pod on k3s.

### Milestone 2: Structured Telemetry & Configuration Injection
* **Go concepts:** Structs, field tags (`json:"..."`), JSON serialization, methods with value and pointer receivers.
* **Kubernetes concepts:** ConfigMaps (environment variables and mounted volumes), Secrets, and Downward API metadata.
* **Deliverable:** The agent ingests configuration files via mounted ConfigMaps, parses them into Go structs, and exposes structured JSON metrics.

### Milestone 3: Packaging, Cross-Compilation & Minimal Containers
* **Go concepts:** Toolchain builds, `CGO_ENABLED=0`, target architecture flags (`GOOS=linux GOARCH=amd64`).
* **Kubernetes concepts:** Distroless container images, container user privileges (`runAsNonRoot`), image pull policies.
* **Deliverable:** A production Dockerfile producing a tiny (under 20 MB) distroless container image pushed to the local k3s containerd runtime.

### Milestone 4: Storage, Write-Ahead Logs & Error Wrapping
* **Go concepts:** Pointers, error wrapping with `%w`, `errors.Is`, `errors.As`, file I/O with `os` and `io`.
* **Kubernetes concepts:** PersistentVolumes (PV), PersistentVolumeClaims (PVC), k3s `local-path` storage class.
* **Deliverable:** Diagnostic dumps and node probe histories persist across pod restarts using a mounted PersistentVolume.

### Milestone 5: Graceful Shutdown & Context Cancellation
* **Go concepts:** `context.Context`, channel signal catching (`os/signal`, `syscall.SIGTERM`), timeouts.
* **Kubernetes concepts:** Pod termination lifecycle, preStop hooks, `terminationGracePeriodSeconds`, zero-downtime rolling updates in Deployments.
* **Deliverable:** When receiving SIGTERM from kubelet, the agent stops accepting new requests, flushes pending disk writes within a 10-second deadline, and exits with code 0.

### Milestone 6: Concurrency & Async Probing Engine
* **Go concepts:** Goroutines, buffered channels, `sync.RWMutex`, `select` loops, worker pools, race detection (`-race`).
* **Kubernetes concepts:** High-frequency health checks without blocking incoming API calls, ReplicaSet scaling.
* **Deliverable:** A background worker pool in Go continuously probes internal cluster DNS and external gateways, synchronizing health metrics to the HTTP handler safely via read/write mutexes.

### Milestone 7: Extending Kubernetes with client-go (Operator Prototype)
* **Go concepts:** Interfaces, composition, mocking, third-party packages.
* **Kubernetes concepts:** RBAC (ServiceAccount, Role, RoleBinding), Kubernetes REST API, `client-go` Informers, Custom Resource Definitions (CRDs).
* **Deliverable:** Sentinel authenticates against the k3s API server, watches for pods entering `CrashLoopBackOff`, and generates incident summaries automatically.
