# GO-KASABI

A simple implementation of a game session manager with players using websockets.

## 🏃‍♂️ Quick Start

### Prerequisites

- Go 1.22
- Redis
- Docker (optional)
- Postman (for testing demo)

### Local Development

1. **Clone the repository**
   ```bash
   git clone https://github.com/tunamsyar/go-kasabi.git
   cd go-kasabi
   ```

2. **Setup**
   ```bash
    # Go
    go mod download
    go build -o ./cmd/server

    # Redis
    redis-start
   ```

3. **Testing**
   1. Open Postman
   2. Set to use Websockets
      ![Postman WS](public/screenshots/postman-1.png)
   3. Fill url with format:
      `ws://localhost:8080/ws?session_id={random_id}&player_id={any_random_id}`
   4. Click on Connect
   5. Open another tab and fill `session_id` with the same as previous tab's `session_id` but `player_id` should **NOT** be the same as previous tab
   6. Click Connect

**Parameters:**
- `session_id` (string, required): Session ID (e.g., "session_1", "new-york-1")
- `player_id` (string, required): Player ID (e.g., "player_1", "1")

### Docker Setup

```bash
# Start all services with Docker Compose
docker compose up --build
```


## 🚀 Features

- **Game state broadcast**: Any player joins in, every user gets update on game state. Also handles for when a player leaves the session.
- **Session Player Collider**: If user is already in a session and another user tries to enter session with the same `player_id` it will not connect
- **Multi Session Support**: Multiple sessions can be created by user but no validation if player id is already in a different session.
- **Session Recovery**: In the event of server crash, game state is restored, and user is able to join the same session.

---
## Documentation

Write up on scaling up the application
---
## 1. System Architecture

### High-Level Architecture

![System Architecture](public/screenshots/system-architecture.png)


### Core Components

#### 1. Gateway Layer
- **Purpose**: Handle WebSocket connections, authentication, and protocol translation
- **Responsibilities**:
  - Client connection management
  - Protocol translation (WebSocket ↔ Internal)
  - Rate limiting and DDoS protection
  - Client authentication and authorization

#### 2. Session Layer (Actor Model)
- **Purpose**: Manage game sessions/rooms as independent actors
- **Responsibilities**:
  - State management for individual sessions
  - Delta compression and conflict resolution
  - Player join/leave handling
  - Tick-based state updates

#### 3. Message Broker
- **Purpose**: Facilitate communication between components
- **Technology**: Redis Pub/Sub for session communication, NATS for service coordination

#### 4. State Storage
- **Hot Storage**: Redis for frequently accessed state
- **Persistent Storage**: PostgreSQL for game history and player data

## 2. Communication Protocol

### WebSocket Protocol Choice
**Justification**: WebSockets provide:
- Full-duplex communication
- Low latency compared to HTTP polling
- Wide browser support
- Efficient for frequent updates

**Alternative Considered**: WebRTC Data Channels
- **Pros**: P2P communication, lower server load
- **Cons**: Complex NAT traversal, limited reliability guarantees
- **Decision**: WebSockets for server-authoritative model with better consistency

## 3. Performance Optimizations

### Delta Compression Strategy

```go
type StateDelta struct {
    Timestamp    int64            `json:"ts"`
    SessionID    string           `json:"sid"`
    Updates      []PropertyUpdate `json:"updates"`
    Checksum     uint32           `json:"checksum"`
}

type PropertyUpdate struct {
    EntityID   string      `json:"eid"`
    Property   string      `json:"prop"`
    Value      interface{} `json:"val"`
    Operation  string      `json:"op"` // "set", "add", "remove"
}
```

### Bandwidth Optimization Techniques

1. **Binary Serialization**: Protocol Buffers for efficient serialization
2. **Delta Updates**: Only send changed properties
3. **Spatial Partitioning**: Area-of-interest filtering
4. **Priority-based Updates**: Critical vs. cosmetic updates
5. **Compression**: LZ4 compression for large payloads

### Concurrency Model

```go
type SessionActor struct {
    id          string
    state       *GameState
    players     map[string]*Player
    inbox       chan Message
    outbox      chan Message
    ticker      *time.Ticker
    shutdown    chan struct{}
}

func (s *SessionActor) Run() {
    for {
        select {
        case msg := <-s.inbox:
            s.handleMessage(msg)
        case <-s.ticker.C:
            s.processGameTick()
        case <-s.shutdown:
            return
        }
    }
}
```

## 4. Scalability Strategy

### Horizontal Scaling Approach

#### Session Sharding
```
Session Distribution Strategy:
- Hash-based sharding by Session ID
- Consistent hashing for node addition/removal
- Session migration support for load balancing
```

#### Load Balancing
- **Gateway Level**: Round-robin with sticky sessions
- **Session Level**: Consistent hashing based on session ID
- **Database Level**: Read replicas and write sharding

#### Auto-scaling Triggers
- CPU utilization > 70%
- Memory usage > 80%
- Connection count > threshold
- Message queue depth > threshold

### Bottleneck Identification & Mitigation

| Bottleneck | Symptoms | Mitigation |
|------------|----------|------------|
| Gateway Overload | High connection latency | Add gateway instances |
| Session Actor Overload | Delayed updates | Session splitting/migration |
| Database Overload | Query timeouts | Read replicas, caching |
| Network Bandwidth | Packet loss | Delta compression, CDN |
| Memory Usage | GC pressure | State cleanup, object pooling |

## 5. Fault Tolerance & Resilience

### Failure Scenarios & Handling

#### Client Disconnection
```go
type ReconnectionStrategy struct {
    MaxReconnectAttempts int
    BackoffMultiplier   float64
    StateBufferDuration time.Duration
}

func (s *SessionActor) bufferStateForReconnection(playerID string) {
    buffer := s.reconnectionBuffers[playerID]
    buffer.States = append(buffer.States, s.state.Clone())
    buffer.Timestamp = time.Now()
}
```

The `bufferStateForReconnection` method is part of a reconnection strategy to support clients that temporarily disconnect and then reconnect.

When a player disconnects, their session actor (the `SessionActor`) can store (“buffer”) snapshots of recent game state in memory. This helps the client catch up when they reconnect, avoiding the need to resend the entire world state from scratch.

**The method**:

- retrieves the buffer for the given playerID

- appends a cloned snapshot of the current game state into that buffer

- updates a timestamp so you know when the buffer was last refreshed

By maintaining this buffer, the server can later replay these buffered state updates to the player upon reconnection, providing a smoother experience and reducing state desynchronization issues.

#### Server Failure
- **Session Migration**: Transfer session state to healthy nodes
- **State Checkpointing**: Periodic state snapshots to persistent storage
- **Circuit Breaker**: Prevent cascade failures

#### Data Consistency
- **Optimistic Locking**: Version-based conflict resolution
- **State Reconciliation**: Merge conflicting states using timestamps
- **Rollback Mechanism**: Revert to last known good state

## 6. Implementation Internals

### Event Loop Architecture
```go
type EventLoop struct {
    poller   *netpoll.Poller
    handlers map[int]ConnectionHandler
    shutdown chan struct{}
}

func (el *EventLoop) Run() {
    for {
        select {
        case <-el.shutdown:
            return
        default:
            events, err := el.poller.Poll(100)
            if err != nil {
                continue
            }
            for _, event := range events {
                go el.handleEvent(event)
            }
        }
    }
}
```
The `EventLoop` struct implements an asynchronous, non-blocking I/O loop using a `netpoll.Poller`. It continuously polls for network events and handles them concurrently:

- `poller`: Waits for I/O readiness events (e.g. new data on a connection).
- `handlers`: Maps file descriptors or connection IDs to their corresponding handlers.
- `shutdown`: A channel used to gracefully exit the loop.

In the `Run()` method:

- The loop polls every 100ms for new events.
- Each incoming event is handled asynchronously in its own goroutine via `go el.handleEvent(event)`, enabling high concurrency.
- It listens for a shutdown signal to terminate cleanly.

### Memory Management
- **Object Pooling**: Reuse message objects to reduce GC pressure
- **Buffer Pools**: Reuse byte buffers for serialization
- **State Cleanup**: Automated cleanup of inactive sessions

### Concurrency Safety
```go
type ThreadSafeGameState struct {
    mu    sync.RWMutex
    state *GameState
}

func (ts *ThreadSafeGameState) Update(delta StateDelta) {
    ts.mu.Lock()
    defer ts.mu.Unlock()
    ts.state.ApplyDelta(delta)
}

func (ts *ThreadSafeGameState) GetSnapshot() *GameState {
    ts.mu.RLock()
    defer ts.mu.RUnlock()
    return ts.state.Clone()
}
```
The `ThreadSafeGameState` struct wraps access to a `GameState` using a `sync.RWMutex` to ensure safe concurrent access in a multi-goroutine environment.

- `Update(delta StateDelta)` locks the state exclusively (`Lock`) to safely apply changes.

- `GetSnapshot()` uses a read lock (`RLock`) to allow multiple readers while preventing writes, and returns a cloned snapshot of the state to avoid exposing shared memory.

This design ensures the game state can be safely read and updated by different goroutines without data races.



## 7. Trade-offs Analysis

### Architecture Trade-offs

| Decision | Pros | Cons | Rationale |
|----------|------|------|-----------|
| Actor Model | Isolation, Scalability | Memory overhead | Better fault isolation |
| WebSockets | Low latency, Reliability | Server resources | Server-authoritative model |
| Binary Protocol | Efficiency | Development complexity | Performance critical |
| Redis for Hot State | Speed | Memory usage | Real-time requirements |

### Performance vs. Consistency Trade-offs
- **Eventual Consistency**: Better performance, potential temporary inconsistencies
- **Strong Consistency**: Guaranteed correctness, higher latency
- **Chosen Approach**: Configurable consistency levels per game type

## 8. Testing Strategy

### Load Testing Plan

#### Phase 1: Component Testing
```bash
# Gateway load test
wrk -t12 -c400 -d30s --latency ws://localhost:8080/ws

# Session actor stress test
go test -bench=BenchmarkSessionActor -benchmem -count=5
```

#### Phase 2: Integration Testing
- **Scenario**: 1000 concurrent players in 100 sessions
- **Metrics**: Latency (p95, p99), throughput, memory usage
- **Tools**: Artillery.io for WebSocket load testing

#### Phase 3: Chaos Engineering
- `pod_failure`: Randomly terminates pods with a 0.1% chance per minute, simulating crashes or unexpected exits.

- `network_partition`: Introduces 30-second network splits, testing how components handle communication loss.

- `cpu_stress`: Simulates high CPU usage (80% load), challenging the system’s performance and auto-scaling response.

This helps uncover weaknesses in fault tolerance, recovery, and overall system robustness.

### Performance Benchmarks
- **Target Latency**: < 50ms p95 for state updates
- **Target Throughput**: 10,000 messages/sec per gateway
- **Target Concurrency**: 10,000 concurrent connections per gateway

### Reliability Testing
- **Connection Drop Simulation**: Random disconnections with reconnection testing
- **Server Failure Simulation**: Graceful shutdown and state migration
- **Network Partition Testing**: Split-brain scenario handling

## 9. Monitoring & Observability

### Key Metrics
- **Connection Metrics**: Active connections, connection rate
- **Message Metrics**: Messages/sec, message size distribution
- **Latency Metrics**: End-to-end latency, processing time
- **Resource Metrics**: CPU, memory, network utilization
- **Business Metrics**: Active sessions, player actions/sec

### Alerting Strategy
- **High Latency**
  - **Trigger**: When the 95th percentile latency (p95_latency) exceeds 100ms.
  - **Severity**: Warning
  - **Purpose**: Detects degraded user experience caused by slow response times in the application.

- **Connection Drop**
  - **Trigger**: When the connection drop rate exceeds 5%.
  - **Severity**: Critical
  - **Purpose**: Identifies serious networking or backend issues affecting user connectivity.

- **Memory Usage**
  - **Trigger**: When memory usage exceeds 85%.
  - **Severity**: Warning
  - **Purpose**: Warns of potential out-of-memory risks and helps plan for scaling or memory tuning.
