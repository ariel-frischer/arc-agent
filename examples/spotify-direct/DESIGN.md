## Understanding the Problem

Design a global music streaming service supporting catalog search, audio playback delivery, and playlist management for millions of concurrent users.

## Functional Requirements

- FR-001: Users can search the music catalog by text queries for tracks, albums, and artists with ranked relevance results.
- FR-002: Users can stream audio tracks with adaptive bitrate selection and near-instant playback start.
- FR-003: Users can create, edit, and manage personal playlists including adding, removing, and reordering tracks.
- FR-004: Users can browse and view detailed metadata for tracks, albums, artists, and their own listening library.
- FR-005: Users can receive real-time updates to playback state and playlist changes across connected devices.

## Non-Functional Requirements

- NFR-001 (availability): Playback and search must remain available during single-region or single-AZ failures. Target: 99.99% uptime for playback and search; graceful degradation to cached/stale catalog data during outages.
- NFR-002 (consistency): Playlist mutations must be strongly consistent to prevent duplicate tracks or lost edits. Target: Read-after-write consistency for playlist edits: subsequent reads within 1 second reflect the mutation globally.
- NFR-003 (latency): Audio streaming latency must support uninterrupted playback with adaptive buffering. Target: Time to first byte under 200 ms p95; rebuffering ratio under 0.1% of listening sessions.
- NFR-004 (throughput): The system must handle peak concurrent streaming and search load during global evening hours. Target: Support 50 million daily active users with 10 million concurrent streams at peak; 100,000 search queries per second at peak.
- NFR-005 (durability): User-generated playlists and audio assets must not be lost. Target: Zero unrecoverable loss of audio assets; playlist data RPO under 5 seconds with point-in-time recovery capability.

## Out of Scope

- Podcasts and audiobooks
- Creator analytics and artist dashboards
- Advertising insertion and ad targeting
- Offline downloads and local sync
- Social features (following friends, activity feeds, sharing)
- Recommendation and personalization algorithms (treated as external input to catalog)
- Music upload and content ingestion pipeline (assumed pre-existing)
- Billing, subscriptions, and payment processing
- Digital rights management (DRM) implementation details
- Live audio streaming and radio

## Core Entities

- User: Person or account that owns playlists and listening library.
- Track: A single musical recording with associated metadata and audio assets.
- Album: A collection of tracks released together.
- Artist: A musical performer or group with a discography.
- Playlist: User-curated ordered collection of tracks.
- UserLibrary: A user's saved tracks, albums, and followed artists for quick access.

## API or System Interface

Interface style: REST

Catalog search

- GET /v1/catalog/search: Search the music catalog by text queries for tracks, albums, and artists with ranked relevance results.

Playback delivery

- GET /v1/tracks/{track_id}/playback: Retrieve adaptive bitrate streaming information to begin near-instant playback for a track.

Playlist management

- POST /v1/playlists: Create a new personal playlist.
- GET /v1/playlists/{playlist_id}: Retrieve a playlist including its ordered tracks.
- PUT /v1/playlists/{playlist_id}: Update playlist metadata such as title.
- DELETE /v1/playlists/{playlist_id}: Delete a personal playlist.
- POST /v1/playlists/{playlist_id}/tracks: Add one or more tracks to a playlist.
- POST /v1/playlists/{playlist_id}/actions/remove-tracks: Remove tracks from a playlist by entry identifiers.
- POST /v1/playlists/{playlist_id}/actions/reorder-tracks: Reorder tracks within a playlist.

Browse metadata

- GET /v1/tracks/{track_id}: Retrieve detailed metadata for a track.
- GET /v1/albums/{album_id}: Retrieve detailed metadata for an album.
- GET /v1/artists/{artist_id}: Retrieve detailed metadata for an artist.
- GET /v1/artists/{artist_id}/albums: List albums for an artist.
- GET /v1/albums/{album_id}/tracks: List tracks for an album.
- GET /v1/me/library: Retrieve the current user's listening library overview.
- GET /v1/me/library/tracks: List saved tracks in the user's library.
- GET /v1/me/library/albums: List saved albums in the user's library.
- GET /v1/me/library/artists: List followed artists in the user's library.

Real-time updates

- GET /v1/me/events: Server-sent events stream for real-time playback state and playlist changes across devices.

## High-Level Design

The architecture separates read-heavy catalog operations (search, browse, playback metadata) from strongly-consistent playlist mutations and real-time sync. AP-optimized paths use CDN, distributed caches, and search indexes to meet latency and throughput targets. CP-optimized playlist writes use sharded databases with synchronous replication and durable event fanout. Audio bytes bypass application servers entirely via CDN-backed object storage. Real-time updates use stateless gateways over a durable event log, enabling cross-device sync with replay capability.

- Search API: Handles catalog search queries and returns ranked results for tracks, albums, and artists.
  Rationale: Isolates search-specific scaling (index sharding, query parsing) from other API traffic.
  Operational concerns:
  - Rate-limit expensive queries to prevent index overload.
  - Monitor cache hit ratio for query result caching.
  - Alert on search index lag behind catalog source of truth.
- Playback API: Manages audio streaming manifests and directs clients to audio delivery infrastructure.
  Rationale: Separates metadata/control plane for playback from the bulk audio byte delivery path, keeping application servers lightweight.
  Operational concerns:
  - Validate entitlements before generating manifests.
  - Monitor manifest generation latency p95.
  - Rate-limit manifest requests to prevent abuse.
- Playlist API: Handles playlist creation, mutation, and reads with strong consistency guarantees.
  Rationale: Playlist mutations require CP semantics; isolating this service allows tailored consistency mechanisms without affecting read-heavy paths.
  Operational concerns:
  - Enforce strict serialization for concurrent edits to the same playlist.
  - Monitor replication lag for cross-region read-after-write.
  - Alert on playlist mutation latency p95.
- Browse API: Serves catalog metadata reads for tracks, albums, artists, and user libraries.
  Rationale: Catalog metadata is read-heavy and cacheable; separating browse from mutation paths enables AP-optimized serving.
  Operational concerns:
  - Cache hot metadata aggressively; monitor staleness.
  - Scale read replicas and cache clusters for peak evening traffic.
  - Handle thundering herd on new release pages.
- Realtime Gateway: Maintains persistent connections for real-time updates across user devices.
  Rationale: Connection state is long-lived and memory-intensive; separating gateways from event storage allows independent scaling of connection capacity vs durability.
  Operational concerns:
  - Monitor connection count and memory per gateway instance.
  - Implement heartbeat and stale connection cleanup.
  - Scale gateways horizontally with sticky routing by user ID.
- Event Bus: Publishes internal events and fanouts real-time updates to connected gateways.
  Rationale: Decouples event producers (playlist mutations, playback starts) from consumers (realtime gateways), enabling async, durable fanout.
  Operational concerns:
  - Monitor topic partition lag and consumer group health.
  - Ensure at-least-once delivery with idempotent consumers.
  - Plan for partition rebalancing during peak load.
- Distributed Cache: Caches hot catalog metadata, playlists, and search results to reduce database and index load.
  Rationale: Required to meet latency targets (100ms browse, 150ms search) and throughput (100K QPS search, 10M concurrent streams) without overloading primary stores.
  Operational concerns:
  - Monitor cache eviction rates and memory pressure.
  - Plan for cache warming on cold starts or region failover.
  - Handle hot-key issues for trending content.

## Mermaid Diagram

<h3 align="center">Music Streaming Architecture</h3>

<p align="center"><sub>The diagram presents a single left-to-right runtime architecture for a global music streaming platform. Client devices reach distinct API services for search, playback manifests, playlist edits, metadata browse, and real-time subscriptions. Read-heavy catalog paths rely on a distributed cache and search index with fallback to the catalog metadata database, while audio bytes are delivered directly from a CDN backed by object storage.</sub></p>

<p align="center"><sub>Playlist mutations are written strongly consistently to the sharded user and playlist database, with cache invalidation and an async event published to the event bus. The event bus fans out updates to realtime gateways, which push changes to subscribed client devices. Dashed lines indicate asynchronous cache fills, search index updates, and real-time fanout.</sub></p>

```mermaid
%%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
flowchart LR
    Client[Client Devices] -->|1 Search| SearchAPI[Search API]
    Client -->|2 Playback| PlaybackAPI[Playback API]
    Client -->|3 Playlist edit| PlaylistAPI[Playlist API]
    Client -->|4 Browse| BrowseAPI[Browse API]
    Client -->|5 Subscribe| RealtimeGW[Realtime Gateway]
    Client -->|2 Stream audio| CDN[CDN]

    SearchAPI -->|Query cache| CacheCluster[(Cache Cluster)]
    SearchAPI -->|Search index| SearchIndex[(Search Index)]
    SearchAPI -->|Metadata fallback| CatalogMetaDB[(Catalog Metadata DB)]

    PlaybackAPI -->|Track metadata| CacheCluster
    PlaybackAPI -->|Return manifest| Client

    PlaylistAPI -->|Strong write| UserPlaylistDB[(User & Playlist DB)]
    PlaylistAPI -->|Invalidate cache| CacheCluster
    PlaylistAPI -->|Publish change| EventBus[Event Bus]

    BrowseAPI -->|Read cache| CacheCluster
    BrowseAPI -->|Cache miss| CatalogMetaDB

    EventBus -.->|Fanout update| RealtimeGW

    CDN -->|Origin fetch| AudioObjStore[(Audio Object Store)]

    CatalogMetaDB -.->|Async index update| SearchIndex
    CatalogMetaDB -.->|Cache fill| CacheCluster
    UserPlaylistDB -.->|Cache fill| CacheCluster

    classDef client fill:#f3f4f6,stroke:#6b7280,color:#111827
    classDef api fill:#dbeafe,stroke:#2563eb,color:#1e40af
    classDef datastore fill:#dcfce7,stroke:#16a34a,color:#14532d
    classDef cache fill:#fef9c3,stroke:#ca8a04,color:#713f12
    classDef messaging fill:#f3e8ff,stroke:#9333ea,color:#581c87
    classDef cdn fill:#fce7f3,stroke:#db2777,color:#831843

    class Client client
    class SearchAPI,PlaybackAPI,PlaylistAPI,BrowseAPI,RealtimeGW api
    class UserPlaylistDB,CatalogMetaDB,AudioObjStore datastore
    class CacheCluster,SearchIndex cache
    class EventBus messaging
    class CDN cdn
```

## Key Decisions

- Use AP for catalog reads and CP for playlist writes: Catalog search and browse can tolerate brief staleness for availability during partitions. Playlist mutations require strong consistency to prevent duplicates and lost edits per NFR-002.
  Tradeoffs:
  - Read replicas and caches may lag behind source of truth by seconds.
  - Playlist writes have higher latency due to synchronous replication and locking.
- Serve audio bytes via CDN presigned URLs, not through application servers: Meets NFR-003 (200ms TTFB) and NFR-004 (10M concurrent streams) by keeping application servers on the control path only. Follows Handling Large Blobs reference pattern.
  Tradeoffs:
  - Requires CDN invalidation on audio asset updates (assets are immutable per assumptions, so rare).
  - Loss of fine-grained per-request logging at the edge; analytics rely on client-side or CDN logs.
- Use fanout-on-write for real-time updates via Event Bus: Supports FR-005 (cross-device sync) with durable delivery and replay. Separates connection state (Realtime Gateway) from event durability (Event Bus). Follows Real-time Updates reference pattern.
  Tradeoffs:
  - Adds infrastructure complexity: topic partitioning, consumer lag monitoring, and gap recovery logic.
  - Event ordering within a user channel must be preserved; requires partition-by-user-ID routing.
- Cache-first for catalog browse and search with explicit invalidation: Required to meet latency targets (100ms browse, 150ms search) and peak QPS. Follows Scaling Reads reference pattern.
  Tradeoffs:
  - Cache invalidation on catalog updates must be handled; ingestion pipeline triggers invalidation.
  - Brief stale reads possible after catalog update; acceptable per AP choice for reads.
