## Understanding the Problem

Design a music streaming service that enables users to search a large catalog, stream audio, and manage playlists.

## Functional Requirements

- FR-001: Users can search the music catalog by track, album, artist, or genre with ranked results.
- FR-002: Users can stream audio tracks with adaptive bitrate and continuous playback across sessions.
- FR-003: Users can create, edit, reorder, and delete personal playlists.
- FR-004: Users can add tracks to their personal library and follow public playlists.

## Non-Functional Requirements

- NFR-001 (latency): Audio streaming must start quickly to maintain user engagement. Target: p95 under 100 ms for time-to-first-byte on playback requests.
- NFR-002 (availability): Playback and search must remain available during component failures. Target: 99.99% availability for streaming and search endpoints.
- NFR-003 (consistency): Playlist mutations must not lose data or produce conflicting states. Target: Strong consistency for playlist create, update, and delete operations with read-after-write guarantee under 500 ms.
- NFR-004 (throughput): The system must support peak concurrent usage without degradation. Target: Sustain 2 million concurrent audio streams and 500,000 search queries per second at peak.
- NFR-005 (durability): User-generated playlists and library data must survive infrastructure failures. Target: Replicate user data across 3 availability zones with RPO under 1 minute and zero unrecoverable loss.

## Out of Scope

- Podcasts, audiobooks, and spoken-word content
- Creator analytics, royalty reporting, and artist dashboards
- Advertising, ad insertion, and sponsored content
- Offline downloads and device-local sync
- Music recommendation and personalization algorithms
- Social features and friend activity feeds
- Billing, subscriptions, and payment processing
- Live audio streaming and real-time broadcasts

## Core Entities

- User: Listener account that owns playlists and library content.
- Artist: Music creator or group that produces albums and tracks.
- Album: Curated collection of tracks released together.
- Track: Single audio recording that can be streamed, searched, and added to playlists.
- Playlist: User-created, ordered collection of tracks that can be public or private.

## API or System Interface

Interface style: REST

Catalog search

- GET /v1/search: Search the music catalog by track, album, artist, or genre with ranked results.

Audio streaming

- GET /v1/tracks/{track_id}/stream: Request an audio stream for a track, returning a redirect to the CDN edge for adaptive bitrate delivery.
- GET /v1/me/playback-state: Retrieve the user's current playback state and position to enable continuous playback across sessions.
- PUT /v1/me/playback-state: Update the user's playback state and position.

Playlist management

- POST /v1/playlists: Create a new personal playlist.
- GET /v1/me/playlists: List the user's personal playlists.
- GET /v1/playlists/{playlist_id}: Retrieve a playlist's metadata.
- PUT /v1/playlists/{playlist_id}: Edit a playlist's name, description, or visibility.
- DELETE /v1/playlists/{playlist_id}: Delete a personal playlist.
- GET /v1/playlists/{playlist_id}/tracks: List the tracks in a playlist.
- POST /v1/playlists/{playlist_id}/tracks: Add one or more tracks to a playlist.
- DELETE /v1/playlists/{playlist_id}/tracks/{track_id}: Remove a track from a playlist.
- PUT /v1/playlists/{playlist_id}/tracks/reorder: Reorder tracks within a playlist.

User library

- POST /v1/library/tracks/{track_id}: Add a track to the user's personal library.
- DELETE /v1/library/tracks/{track_id}: Remove a track from the user's personal library.
- GET /v1/library/tracks: List tracks saved in the user's personal library.
- POST /v1/playlists/{playlist_id}/follow: Follow a public playlist.
- DELETE /v1/playlists/{playlist_id}/follow: Unfollow a public playlist.
- GET /v1/library/playlists: List public playlists the user follows.

## High-Level Design

The architecture separates read-heavy, latency-sensitive workloads (search and streaming) from strongly consistent, write-heavy user data (playlists and library). Public APIs route search to a dedicated Search Service backed by an inverted index, streaming to a metadata API that offloads bytes to a CDN, and playlist and library operations to sharded relational stores. Playback state is isolated in a fast key-value store for cross-device continuity. Caches and read replicas absorb catalog and user-data reads, while asynchronous pipelines keep the search index and analytics eventually consistent. This design satisfies the 2M concurrent stream and 500k search QPS targets while preserving strong consistency for user mutations.


- Search API: Public REST endpoint for catalog search queries.
  Rationale: Isolates search traffic from other API operations and allows independent scaling of read-heavy search workloads.
  Operational concerns:
  - Rate-limit abusive queries to protect the Search Service.
  - Cache popular queries at the edge to reduce backend load.
  - Monitor p95 latency against the 150 ms target.
- Streaming API: Public REST endpoint for audio streaming requests and playback state management.
  Rationale: Keeps application servers on the metadata and control path while offloading bulk audio delivery to the CDN.
  Operational concerns:
  - Monitor time-to-first-byte against the 100 ms p95 target.
  - Circuit-break on CDN failures with fallback to alternate origins.
  - Rate-limit manifest requests to prevent abuse.
- Playlist API: Public REST endpoint for playlist create, edit, reorder, and delete operations.
  Rationale: Centralizes playlist business logic and enforces strong consistency for user-generated data.
  Operational concerns:
  - Enforce idempotency keys to prevent duplicate mutations on retries.
  - Monitor write latency against the 300 ms p95 target.
  - Alert on replication lag for read-after-write guarantees.
- Library API: Public REST endpoint for adding, removing, and listing saved tracks and followed playlists.
  Rationale: Isolates user-library data operations from playlist and catalog traffic for independent scaling.
  Operational concerns:
  - Monitor read latency against the 100 ms p95 target.
  - Use database-level unique constraints for idempotency.
  - Scale read replicas independently from write masters.
- Catalog Service: Internal service that manages canonical metadata for artists, albums, and tracks.
  Rationale: Provides a single source of truth for catalog data and decouples metadata consumers from the underlying database.
  Operational concerns:
  - Replicate catalog reads across availability zones.
  - Monitor consistency between the Catalog Database and the Search Index.
  - Backfill the Search Index after bulk catalog updates.
- Search Service: Internal service that executes full-text queries against the Search Index.
  Rationale: Offloads complex query execution from the API layer and allows the search index to scale independently.
  Operational concerns:
  - Monitor query latency and index lag.
  - Shard the index by catalog partition to handle peak 500k QPS.
  - Implement graceful degradation to cached top results during index rebalancing.
- Playback State Service: Internal service that tracks user playback position and device state.
  Rationale: Separates ephemeral session data from durable playlist and library stores, allowing a lower-durability, higher-speed storage choice.
  Operational concerns:
  - Use TTLs to auto-expire inactive playback sessions.
  - Replicate state across zones for 99.99% availability.
  - Monitor storage capacity and eviction rates.
- CDN: Distributed edge network that delivers encoded audio files and album artwork directly to clients.
  Rationale: Offloads bulk data transfer from the application tier and reduces latency by placing content close to users.
  Operational concerns:
  - Monitor cache hit ratio and origin offload.
  - Purge or update cached manifests when audio encodings change.
  - Track egress costs and optimize via tiered caching.

## Mermaid Diagram

<h3 align="center">Spotify Music Streaming Architecture</h3>

<p align="center"><sub>The diagram shows the left-to-right runtime architecture for a music streaming service. Clients interact with public APIs for search, streaming, playlists, and library operations. Search flows through a dedicated Search Service backed by an inverted index with async catalog updates. Streaming stays on the metadata and control path while offloading audio bytes to a CDN backed by object storage. Playlist and library writes go to sharded relational stores, with cache invalidation on mutations. Playback state is isolated in a fast key-value store for cross-device continuity.</sub></p>

```mermaid
%%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
flowchart LR
  Client[Client]

  SearchAPI[Search API]
  StreamingAPI[Streaming API]
  PlaylistAPI[Playlist API]
  LibraryAPI[Library API]

  SearchService[Search Service]
  CatalogService[Catalog Service]
  PlaybackStateService[Playback State Service]

  CDN[CDN]

  CatalogDB[(Catalog Database)]
  SearchIndex[(Search Index)]
  PlaylistStore[(Playlist Store)]
  LibraryStore[(Library Store)]
  ObjectStorage[(Object Storage)]
  PlaybackStateStore[(Playback State Store)]
  Cache[(Cache)]

  Client -->|1 Search query| SearchAPI
  SearchAPI --> SearchService
  SearchService --> SearchIndex
  SearchService --> Cache
  SearchService --> CatalogService
  CatalogService --> CatalogDB
  CatalogService -.->|async update| SearchIndex
  CatalogService --> Cache

  Client -->|2 Stream request| StreamingAPI
  StreamingAPI --> Cache
  StreamingAPI --> CatalogService
  StreamingAPI -->|return CDN URL| Client
  Client -->|fetch audio| CDN
  CDN --> ObjectStorage

  Client -->|3 Playback state| StreamingAPI
  StreamingAPI --> PlaybackStateService
  PlaybackStateService --> PlaybackStateStore

  Client -->|4 Playlist mutation| PlaylistAPI
  PlaylistAPI --> PlaylistStore
  PlaylistAPI -.->|invalidate| Cache

  Client -->|5 Library mutation| LibraryAPI
  LibraryAPI --> CatalogService
  LibraryAPI --> LibraryStore
  LibraryAPI -.->|invalidate| Cache

  classDef client fill:#f3e8ff,stroke:#7e22ce,color:#0f172a
  classDef api fill:#e0f2fe,stroke:#0369a1,color:#0f172a
  classDef service fill:#dcfce7,stroke:#166534,color:#0f172a
  classDef storage fill:#f3f4f6,stroke:#4b5563,color:#0f172a
  classDef cdn fill:#fef3c7,stroke:#92400e,color:#0f172a

  class Client client
  class SearchAPI,StreamingAPI,PlaylistAPI,LibraryAPI api
  class SearchService,CatalogService,PlaybackStateService service
  class CatalogDB,SearchIndex,PlaylistStore,LibraryStore,ObjectStorage,PlaybackStateStore,Cache storage
  class CDN cdn
```

## Key Decisions

- AP for reads and CP for writes: Search, catalog metadata, and streaming lookups tolerate brief staleness to maximize availability under load. Playlist mutations and library additions require strong consistency to prevent lost updates and conflicting states.

  Tradeoffs:
  - Read replicas and caches may lag behind the source of truth by milliseconds.
  - Strongly consistent writes require routing to the primary shard, adding a small latency penalty.
- CDN offload for audio delivery: Keeping application servers on the metadata and control path avoids making them a bandwidth bottleneck for millions of concurrent streams.

  Tradeoffs:
  - CDN cache invalidation must be explicit when audio encodings are updated.
  - Multi-CDN adds operational complexity for origin failover and cost optimization.
- Sharded relational stores for user data: Playlists and library data are scoped to individual users, making user_id a natural shard key that enables horizontal scaling and limits blast radius.

  Tradeoffs:
  - Cross-user queries such as public playlist discovery require secondary indexes or aggregation services.
  - Rebalancing shards during user growth adds operational overhead.
- Async search index updates from catalog changes: Search is read-optimized and can tolerate brief staleness, so decoupling the index from the primary database prevents write latency from being affected by indexing overhead.

  Tradeoffs:
  - New catalog content may take seconds to appear in search results.
  - Requires a reliable change-data-capture or event pipeline to keep the index synchronized.
- Dedicated Playback State Store: Playback state is ephemeral, high-velocity data with different access patterns and durability requirements than playlists or library data.

  Tradeoffs:
  - Lower durability guarantees for playback position compared to playlists.
  - Requires separate replication and failover planning.
