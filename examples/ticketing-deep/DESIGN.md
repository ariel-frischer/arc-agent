## Understanding the Problem

Design a ticketing platform that enables users to discover events, browse seat availability, place short-term timed holds on seats, and complete checkout reservations.

## Functional Requirements

- FR-001: Users can search and browse events by keyword, date, location, and category.
- FR-002: Users can view event details including venue layout, seat sections, and pricing.
- FR-003: Users can select specific seats and acquire a short-term timed hold on them during checkout.
- FR-004: Users can complete purchase for held seats within the hold window and receive a confirmed reservation.
- FR-005: Users can view their purchase history and digital ticket details for past and upcoming events.

## Non-Functional Requirements

- NFR-001 (latency): Event search and browse must respond quickly for interactive browsing. Target: p95 under 200ms for search queries.
- NFR-002 (consistency): Seat inventory must never allow overselling; a seat must not be held or sold to two users simultaneously. Target: Zero oversold seats; strong consistency on seat state within a single data center.
- NFR-003 (availability): The platform must remain available during peak on-sale events with high concurrent user load. Target: 99.99% uptime for read paths, 99.9% for write paths during on-sales.
- NFR-004 (throughput): Must handle traffic spikes from major on-sale events without degradation. Target: Support 10x average traffic burst within 60 seconds of ticket on-sale.
- NFR-005 (durability): Completed purchase records and ticket confirmations must never be lost. Target: Zero data loss for confirmed reservations; replicated across at least 2 availability zones.

## Out of Scope

- Resale and secondary marketplace
- Venue operations and management (seat map creation, event scheduling)
- Fraud scoring and detection
- Marketing emails and push notifications
- Payment gateway integration (assumes payment provider handles actual money movement)
- Recommendation engine or personalization
- Admin dashboards for venue operators or event organizers
- Mobile native applications (web-only for MVP)

## Core Entities

- User: Authenticated user who can browse events, hold seats, and complete purchases.
- Event: A scheduled performance or show at a venue with date, category, and pricing.
- Venue: Physical location with a seat map and capacity where events are held.
- Seat: Individual ticketed location within a venue for a specific event.
- SeatHold: Short-lived timed hold placed on one or more seats during the checkout flow.
- Reservation: Confirmed purchase record for held seats with payment confirmation.

## API or System Interface

Interface style: REST

Event discovery

- GET /v1/events: Search and browse events by keyword, date, location, and category.
- GET /v1/events/{event_id}: Get event details including venue, date, section map, and pricing.

Seat inventory

- GET /v1/events/{event_id}/seats: Browse seat availability for an event, grouped by section with status and price.
- POST /v1/holds: Place a short-term timed hold on selected seats during the checkout flow.

Checkout and reservations

- POST /v1/reservations: Complete purchase for held seats and create a confirmed reservation.

Purchase history

- GET /v1/users/{user_id}/reservations: List purchase history and digital ticket details for the authenticated user.
- GET /v1/reservations/{reservation_id}: Get details of a specific reservation including tickets and payment confirmation.

## High-Level Design

A layered ticketing architecture that separates read-heavy event discovery (AP, eventually consistent) from strongly consistent seat inventory and checkout (CP). The read path uses CDN edge caching, a search index, and a detail cache to serve 100M daily searches with low latency. The write path uses a virtual queue to absorb on-sale bursts, a partitioned relational store for seat inventory with pessimistic locking, Redis-backed timed holds with automatic expiry, and a checkout saga with idempotency and reconciliation for zero-data-loss reservations. The design prioritizes strong consistency on the seat inventory and checkout paths to prevent overselling, while accepting eventual consistency on event catalog reads.

- Virtual Queue Service: Absorbs on-sale traffic bursts by queueing incoming users before they reach the API tier.
  Rationale: Satisfies NFR-004 throughput burst handling; prevents seat inventory and checkout services from being overwhelmed during major on-sale events.
  Operational concerns:
  - Queue capacity must be provisioned for 10x peak burst; auto-scale queue workers based on backlog depth.
  - Users who abandon the queue lose their place; provide a session-rejoin mechanism with the queue token.
  - Monitor queue depth and wait time as leading indicators of on-sale health.
- Auth Service: Validates user authentication tokens and identifies the calling user for all authenticated endpoints.
  Rationale: Assumption states users authenticate before purchasing; anonymous users can browse but not transact. This service enforces that boundary.
  Operational concerns:
  - Token validation must be fast (sub-ms) to avoid adding latency to p95 targets.
  - Rotate signing keys regularly; cached public keys reduce validation latency.
- Event Search Service: Handles search and browse queries against the event catalog with filtering by keyword, date, location, and category.
  Rationale: Satisfies FR-001 search/browse with p95 under 200ms. A dedicated search index avoids expensive full-table scans on the primary event store.
  Operational concerns:
  - Rebuild index periodically from the event catalog source of truth; measure index freshness lag.
  - Cache miss on an unpopular search must still complete within 200ms p95.
  - Rate-limit expensive wildcard searches that could stress the index.
- Event Detail Service: Serves event detail pages including venue layout, seat sections, and pricing.
  Rationale: Satisfies FR-002 event details with p95 under 300ms. Denormalizing event+venue+section data avoids N+1 queries on every page load.
  Operational concerns:
  - Cache invalidation must be prompt when event status changes (e.g. sold out to cancelled).
  - Stale detail pages showing incorrect availability confuse users; use short TTL (30-60s) for status-sensitive fields.
- Seat Inventory Service: Manages seat state transitions (available, held, reserved) and processes short-term timed hold requests.
  Rationale: Satisfies FR-002 seat browse and FR-003 hold placement. Strong consistency on seat state is required to prevent overselling (NFR-002).
  Operational concerns:
  - Row-level locks per event keep the critical section small; monitor lock contention during peak on-sales.
  - Hold requests must complete within p95 500ms; long-held locks trigger the expiry worker.
  - Rate-limit hold attempts per user per event to mitigate scalper behavior.
- Checkout Service: Orchestrates the purchase flow: validates an active hold, charges the user via the payment provider, and creates a confirmed reservation.
  Rationale: Satisfies FR-004 checkout flow. Delegates actual money movement to a third-party payment provider as assumed in requirements.
  Operational concerns:
  - Payment provider calls may be slow (seconds); use idempotency keys to prevent double-charges on retry.
  - If payment succeeds but seat transition fails, run an async reconciliation worker to refund or complete the reservation.
  - Monitor checkout funnel drop-off to detect payment provider issues or hold expiry friction.
- Purchase History Service: Serves the authenticated user's past and upcoming reservations with digital ticket details.
  Rationale: Satisfies FR-005 purchase history with p95 under 500ms. A dedicated read path isolates history queries from the transactional checkout path.
  Operational concerns:
  - Reservation data is durably replicated so reads can be served from replicas without impacting write throughput.
  - Cache user reservation list with short TTL to handle repeated page refreshes without taxing the DB.
- Hold Expiry Worker: Background process that detects expired seat holds and atomically releases them back to available inventory.
  Rationale: Holds are short-lived (5-10 minutes per assumption); expired holds must release inventory promptly so other users can purchase those seats.
  Operational concerns:
  - Worker must process expiries within seconds to make hot seats available for the next user.
  - Coordinate with Seat Inventory Service to avoid race conditions between hold expiry and a concurrent hold request on the same seat.
  - Monitor expiry-to-release latency as a key metric for inventory freshness.

## Mermaid Diagram

<h3 align="center">Ticketing Platform Architecture</h3>

<p align="center"><sub>The diagram shows five numbered user flows mapped to functional requirements. Read paths (FR-1 search, FR-2 event details) hit the CDN edge first and fall through to the Event Search Service or Event Detail Service backed by Elasticsearch and Redis cache. Write paths (FR-3 seat hold, FR-4 checkout) pass through the Virtual Queue Service to absorb on-sale bursts, then through Auth Service to the Seat Inventory Service and Checkout Service. The Seat Inventory Service uses pessimistic row locking on a relational database partitioned by event, with short-lived holds in a Redis TTL store. The Checkout Service orchestrates hold validation, payment provider charge, seat reservation, and durable reservation persistence. The Hold Expiry Worker runs asynchronously to release expired holds back to inventory. FR-5 purchase history reads from Reservation Store read replicas via the Purchase History Service.</sub></p>

```mermaid
%%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
flowchart LR
  User[User / Browser]
  CDN[CDN Edge]
  VQ[Virtual Queue Service]
  Auth[Auth Service]
  EventSearch[Event Search Service]
  EventDetail[Event Detail Service]
  SeatInventory[Seat Inventory Service]
  Checkout[Checkout Service]
  PurchaseHistory[Purchase History Service]
  ExpiryWorker[Hold Expiry Worker]

  EventCatalog[(Event Catalog Store\nElasticsearch)]
  DetailCache[(Event Detail Cache\nRedis)]
  SeatDB[(Seat Inventory Store\nRelational DB)]
  HoldStore[(Hold Store\nRedis TTL)]
  ReservationDB[(Reservation Store\nRelational DB)]

  PaymentProvider[Payment Provider\nExternal]

  User -->|1 Search events| CDN
  User -->|2 View event details| CDN
  User -->|3 Seat hold| VQ
  User -->|4 Checkout| VQ
  User -->|5 Purchase history| Auth

  CDN -->|Cache hit| User
  CDN -->|Cache miss| EventSearch
  CDN -->|Cache miss| EventDetail

  VQ -->|Release to| Auth

  Auth -->|Token| EventSearch
  Auth -->|Token| EventDetail
  Auth -->|Token| SeatInventory
  Auth -->|Token| Checkout
  Auth -->|Token| PurchaseHistory

  EventSearch -->|Query index| EventCatalog
  EventSearch -.->|Cache popular results| CDN

  EventDetail -->|Read| DetailCache
  EventDetail -->|Assemble on miss| EventCatalog
  EventDetail -.->|Cache page| CDN

  SeatInventory -->|Lock and transition seats| SeatDB
  SeatInventory -->|Create timed hold| HoldStore

  Checkout -->|Validate hold| HoldStore
  Checkout -->|Charge| PaymentProvider
  Checkout -->|Reserve seats| SeatDB
  Checkout -->|Persist reservation| ReservationDB

  PurchaseHistory -->|Read replicas| ReservationDB

  ExpiryWorker -.->|Release expired seats| SeatDB
  ExpiryWorker -.->|Remove expired| HoldStore

  classDef service fill:#e0f2fe,stroke:#0369a1,color:#0f172a
  classDef datastore fill:#fef3c7,stroke:#d97706,color:#0f172a
  classDef async fill:#1e293b,stroke:#334155,color:#ffffff
  classDef external fill:#f3f4f6,stroke:#6b7280,color:#0f172a
  classDef edge fill:#d1fae5,stroke:#059669,color:#0f172a

  class EventSearch,EventDetail,SeatInventory,Checkout,PurchaseHistory,Auth,VQ service
  class EventCatalog,DetailCache,SeatDB,HoldStore,ReservationDB datastore
  class ExpiryWorker async
  class PaymentProvider external
  class CDN edge
```

## Potential Deep Dives

- Seat inventory lock contention and hold expiry race conditions: The Seat Inventory Service uses pessimistic row-level locks per event partition to prevent overselling. During a major on-sale (10x burst), tens of thousands of concurrent users target the same event, creating lock contention on the seat rows. Each hold request locks selected seat rows, validates availability, transitions them to held, and commits. Under high contention, lock wait times inflate hold latency beyond the p95 500ms target. Separately, the Hold Expiry Worker races with new hold requests: a worker releasing an expired hold at the same moment a user attempts to hold the same seat can cause a transient 409 conflict if the worker's transaction interleaves. The architecture mitigates contention by gating on-sale traffic through the virtual queue (releasing users at a rate the DB can sustain), bounding row lock duration with short hold timeouts, and using a per-event lock shard so one event's contention does not spill to others. Lock wait time, hold request p99 latency, and expiry-to-release lag are the key operational signals.

- Virtual queue burst absorption and reconnection mechanics: The virtual queue sits in front of the API tier during on-sale events to absorb 10x traffic bursts (NFR-004). Users are assigned a queue position and a signed queue token, then poll for their position. The queue releases users into the API tier at a configurable rate that keeps the Seat Inventory and Checkout services within their sustainable throughput. The critical challenge is that the queue itself must accept and track up to 10M concurrent connections during a major on-sale, and it must handle users who disconnect (close browser, lose network) and reconnect. Abandoned positions must time out so the queue does not stall. The queue also applies fair ordering: users who joined first are released first, and the queue token carries a timestamp and cryptographic signature to prevent position forgery. Key signals are queue depth, average wait time, reconnection rate, and token validation failure rate.

- Checkout saga idempotency and payment-seat reconciliation: The checkout flow is a saga: validate hold, charge payment provider, transition seats from held to reserved, create reservation record, mark hold as converted. Each step can fail, and the payment step is particularly dangerous because the payment provider may succeed on their side but the response is lost in transit (timeout, network partition). Without idempotency, a client retry causes a second charge. The design uses a client-supplied idempotency key (e.g., hold_id + timestamp hash) on the POST /v1/reservations endpoint. The Checkout Service deduplicates by key and returns the already-created reservation on duplicate requests. The most critical edge case is when the payment provider confirms the charge but the DB transaction that transitions seats and creates the reservation fails. In this state, money moved but the user has no reservation. An async reconciliation worker periodically scans for such orphaned payments: reservations where payment_token exists but seat state is still held, or where the payment was captured in the provider's ledger but no reservation was created. The worker completes the reservation or initiates a refund via the payment provider's API. Key signals are checkout success rate, idempotency key collision rate, payment-to-reservation conversion rate, and reconciliation worker backlog depth.


## Design Review

Risks

- The seat inventory store is a single relational DB per event partition. If the DB node for a hot event fails during an on-sale, failover to a replica may lose uncommitted hold state, potentially causing overselling or double-booking of held seats. The virtual queue pauses release during failover to drain in-flight transactions.
- Payment provider availability is outside the platform's control. A prolonged payment provider outage blocks all checkouts. The design has no "reserve without payment" fallback mode; this is acceptable per assumptions but is a product risk that should be surfaced.
- The reconciliation worker relies on the payment provider's lookup API to find orphaned charges. If the provider's API is slow or rate-limited during an on-sale, the worker cannot keep up and the orphan detection interval grows.

Gaps

- The hold expiry and checkout paths both transition seat state (held to available vs. held to reserved). The design does not specify a write ordering or conflict resolution strategy if both paths attempt to transition the same seat simultaneously. Current mitigations (FOR UPDATE locks, short transactions) reduce the window but do not eliminate the theoretical race.
- No mechanism is defined for users to recover their seats if their hold expires during the checkout process (e.g., payment provider slow response). A "re-hold" grace period could reduce friction, but this is not in the design.
- The virtual queue does not differentiate between user roles or ticket quantities; a user buying 8 seats for a group waits the same as a user buying 1 seat. Priority queuing for multi-ticket buyers could improve yield for the event organizer but adds complexity.

Assumptions

- Payment provider guarantees idempotency for the same idempotency key within a reasonable window (e.g., 24 hours). If the provider enforces a shorter window, the platform's retry budget must be adjusted accordingly.
- Users who reach the front of the virtual queue complete their hold within the hold duration (5-10 min). If users systematically abandon the checkout at the queue exit, released queue slots go to the next user, which is acceptable.
- The reconciliation worker has the payment provider's refund capability; if a payment is captured but seats cannot be reserved, the platform can initiate a refund programmatically without manual intervention from a support agent.

## Key Decisions

- AP for event discovery reads, CP for seat inventory and checkout writes: Event catalog staleness (seconds) has low user impact, so we optimize for availability on the read path. Seat overselling is unacceptable, so we choose consistency over availability on the write path.
  Tradeoffs:
  - Search results may briefly show a sold-out event as available or vice versa.
  - Seat inventory and checkout writes may be rejected during a partition to maintain consistency; the virtual queue absorbs traffic during such events.
- Partition seat inventory by event_id in the relational DB: Lock contention is per-event; partitioning by event isolates hot events from cold ones and allows independent scaling. Venue capacity is bounded per assumption (~100K seats max), so a single partition can hold one event's seats.
  Tradeoffs:
  - Cross-event queries (e.g. "available seats across all events at this venue") are inefficient and span partitions.
  - Partition rebalancing is needed when events are added or removed; manageable with consistent hashing.
- Short-lived holds backed by Redis TTL with a background expiry worker: Holds must auto-release within 5-10 minutes per assumptions. Redis TTL provides built-in expiry, and the expiry worker ensures the seat inventory store is updated promptly when a hold expires.
  Tradeoffs:
  - Redis is the source of truth for hold liveness; if Redis loses data, holds survive until the worker detects expiry via the DB created_at timestamp.
  - The expiry worker must keep up with hold volume; can be scaled by sharding hold IDs.
- Virtual queue for on-sale traffic bursts: 10x traffic bursts (NFR-004) would overwhelm the seat inventory and checkout services. A virtual queue absorbs the spike and releases users at a rate the backend can sustain.
  Tradeoffs:
  - Users wait in a queue during high-demand on-sales; estimated wait time must be displayed clearly.
  - Queue position is lost if the user closes their browser; a queue token with session affinity mitigates this.
  - Queue infrastructure must itself scale to accept 10M concurrent connections. Use a horizontally scalable queue service (e.g. Redis-backed or cloud-native queue).
- Delegate payment processing to a third-party provider: Requirement assumption states payment gateway integration is out of scope. The platform receives an opaque confirmation token and does not handle sensitive financial data.
  Tradeoffs:
  - Checkout latency depends on the payment provider's response time (p95 under 2s budget includes this).
  - Retry logic must use idempotency keys to prevent double-charging if the provider responds after a timeout.
  - Provider outages block checkout; a circuit breaker prevents cascading failures and returns a clear error to the user.
- Materialized event detail assembly with CDN + Redis cache layers: Event metadata changes infrequently (per assumptions) but is read heavily. Caching at two levels minimizes origin load and keeps detail page latency well under 300ms p95.
  Tradeoffs:
  - Cache invalidation must handle event status transitions (on_sale to sold_out) promptly; short TTL (60s) on CDN and write-through cache updates reduce staleness.
  - The two-layer cache adds deployment complexity but is justified by the read volume (100M searches/day driving millions of detail views).
