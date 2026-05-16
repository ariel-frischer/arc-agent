## Understanding the Problem

Design a file storage service where users upload files, organize them in folders, sync metadata across devices, and share files via links.

## Functional Requirements

- FR-001: Users can upload files of any type up to 10 GB and organize them in a nested folder hierarchy.
- FR-002: Users can retrieve and download their files by navigating the folder structure.
- FR-003: Users can sync folder and file metadata (names, sizes, timestamps, paths) across multiple devices.
- FR-004: Users can generate shareable read-only links to grant access to specific files or folders.
- FR-005: Users can manage shared links by viewing, revoking, and setting optional expiration on them.

## Non-Functional Requirements

- NFR-001 (availability): The service must remain available for reads even during partial infrastructure failures. Target: 99.9% uptime for read operations per month.
- NFR-002 (consistency): Uploads and share link mutations must be durable and immediately visible after acknowledgment. Target: Strong consistency on write acknowledgment; eventual consistency on metadata listing under 5 seconds.
- NFR-003 (latency): Metadata operations (folder listing, file info, share link resolution) must feel interactive. Target: p95 under 200 ms.
- NFR-004 (throughput): The system must handle a read-heavy workload with a high ratio of downloads to uploads. Target: Support 500 million metadata reads and 10 million uploads per day.
- NFR-005 (durability): Uploaded file bytes must never be lost and metadata must survive infrastructure failures. Target: 99.999999999% (11 nines) durability for file blobs; point-in-time recovery for metadata within 30 days.

## Out of Scope

- Collaborative real-time editing of files
- Enterprise administration, user provisioning, and SSO
- Malware and virus scanning of uploaded files
- Backup and restore user interface or self-service recovery flows
- Offline local sync agent with conflict resolution
- Version history and file revision tracking
- Billing, subscription management, and storage quota enforcement

## Core Entities

- User: Account that owns files, folders, and share links.
- File: Uploaded file with metadata and an object-storage reference.
- Folder: Directory node in the user's folder hierarchy.
- ShareLink: Read-only shareable link granting access to a file or folder.

## API or System Interface

Interface style: REST

File Upload & Download

- POST /v1/files/upload: Initiate a file upload. Returns a presigned URL for direct upload to object storage and a status URL to poll for completion.
- GET /v1/files: List files within a folder with cursor pagination.
- GET /v1/files/{file_id}: Retrieve metadata for a single file.
- GET /v1/files/{file_id}/download: Redirect to a time-limited presigned download URL for the file blob.

Folder Management

- POST /v1/folders: Create a new folder in the user's hierarchy.
- GET /v1/folders: List folders within a parent folder with cursor pagination.
- GET /v1/folders/{folder_id}: Retrieve metadata for a single folder.

Metadata Sync

- GET /v1/sync/changes: Retrieve file and folder metadata changes since a given cursor for cross-device sync.

Share Links

- POST /v1/shares: Create a read-only share link for a file or folder with optional expiration.
- GET /v1/shares: List all share links created by the authenticated user with cursor pagination.
- GET /v1/shares/{share_link_id}: Retrieve details for a specific share link.
- DELETE /v1/shares/{share_link_id}: Revoke a share link by marking it inactive.

Shared Content Access

- GET /v1/shared/{token}: Access a shared file or folder using the share link token. Returns file metadata with download information or folder contents.

## High-Level Design

The architecture separates concerns into three paths: file bytes flow directly between clients and object storage via presigned URLs, bypassing application servers entirely. A user-partitioned relational database is the source of truth for all metadata (files, folders, share links, change log). A Metadata Service with read-through Redis cache handles the 50:1 read-heavy folder browsing and download redirect workload. A Sync Service exposes a cursor-based change log for cross-device metadata synchronization. A Share Service with dedicated table and token cache manages share link lifecycle: creation, token resolution, listing, revocation, and expiration. Two async workers close durability gaps: the Upload Reconciliation Worker consumes object storage events to finalize upload metadata, and the Share GC Worker purges expired and revoked links. A CDN accelerates hot file downloads. The design prioritizes AP for metadata reads (cache-first, 5-second staleness) and CP for writes (strong acknowledgment on uploads and share mutations), matching the stated cap_choice.


- Upload Service: Handles upload initiation by generating presigned URLs to object storage for direct client-to-storage transfer. Tracks in-progress uploads and exposes status endpoints. Never touches file bytes.
  Rationale: Keeps application servers on the control path only. A 10 GB file would saturate app server bandwidth if proxied directly; presigned URLs let object storage absorb the transfer load and provide 11 nines durability (NFR-005). Decouples upload throughput from app server capacity.
  Operational concerns:
  - Rate-limit upload initiation requests per user to prevent abuse.
  - Monitor presigned URL generation latency against p95 100 ms target.
  - Track in-progress upload state for recovery when clients disconnect mid-upload.
- Metadata Service: Serves file and folder metadata including hierarchy navigation, listing with cursor pagination, file info, and download redirect resolution. Read-heavy service using cache-first reads with a relational database as source of truth.
  Rationale: Centralizes metadata logic for interactive folder browsing (FR-001, FR-002). Cache-first reads handle the 50:1 read-to-write ratio (NFR-004) and target p95 200 ms latency (NFR-003) without overloading the primary database.
  Operational concerns:
  - Cache invalidation on folder/file mutations must complete within the 5-second staleness window.
  - Scale replicas horizontally; trigger auto-scaling when p95 read latency exceeds 200 ms.
  - Detect and alert on cache-hit ratio drops below threshold.
- Sync Service: Provides cursor-based incremental change tracking so clients can synchronize folder and file metadata across devices without recomputing the full folder tree.
  Rationale: A dedicated change log avoids O(total files) full-tree scans on every device poll (FR-003). Cursor-based pagination gives clients incremental deltas to apply locally, reducing bandwidth and server load compared to full-tree recomputation.
  Operational concerns:
  - Change log table grows unbounded; implement TTL-based trimming with a configurable retention window.
  - WebSocket connection state is ephemeral; handle reconnect with cursor replay.
  - Monitor sync query latency against p95 200 ms target; drain slow connections.
- Share Service: Manages the full lifecycle of share links: creation with optional expiration, token-based shared-content resolution, owner listing, revocation, and abuse prevention.
  Rationale: Isolating share logic from file metadata keeps sharing concerns self-contained. A dedicated ShareLink table enables O(1) token lookup, efficient owner listing, and independent caching/invalidation — all required by FR-004 and FR-005.
  Operational concerns:
  - Cache invalidation on revocation is security-critical; monitor invalidation success rate.
  - Rate-limit public share access by IP; alert on abuse spikes.
  - Monitor token resolution latency against p95 200 ms target.
- Upload Reconciliation Worker: Consumes object storage upload-completion event notifications and finalizes file metadata in the database, ensuring uploads are never orphaned when clients disconnect before notifying the server.
  Rationale: Object storage event notifications provide a durable reconciliation path satisfying NFR-002 (uploads must be durable and immediately visible after acknowledgment) even when the client callback path fails or the client crashes mid-upload.
  Operational concerns:
  - Events are at-least-once; enforce idempotency via (user_id, storage_key) composite key.
  - Monitor event-processing lag to catch queue backpressure.
  - Handle event schema changes from the storage provider.
- Share GC Worker: Periodic background worker that purges expired and revoked share links from the ShareLink table and associated metadata to prevent unbounded storage growth.
  Rationale: Without GC, the ShareLink table grows without bound as users create and revoke links over years. Periodic cleanup prevents storage bloat and keeps token-lookup indexes efficient (FR-005).
  Operational concerns:
  - Schedule cleanup in low-traffic windows to minimize contention on the Metadata DB.
  - Alert if cleanup batch size or duration grows unexpectedly.
  - Ensure grace period is long enough to avoid deleting links still referenced in pending access logs.

## Mermaid Diagram

<h3 align="center">File Storage Service Architecture</h3>

<p align="center"><sub>Clients interact with four API services: Upload Service for presigned-URL upload initiation, Metadata Service for folder browsing and download redirects, Sync Service for incremental metadata sync with WebSocket push, and Share Service for share link lifecycle management. File bytes flow directly between clients and object storage (or CDN) via presigned URLs without traversing application servers. A Metadata Cache absorbs the 50:1 read-heavy folder listing load; a Share Token Cache speeds public share access. Two async workers close durability gaps: the Upload Reconciliation Worker finalizes metadata from object storage events, and the Share GC Worker purges expired and revoked links.</sub></p>

```mermaid
%%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
flowchart LR
  Client[Client]
  PublicVisitor[Public Visitor]

  UploadService[Upload Service]
  MetadataService[Metadata Service]
  SyncService[Sync Service]
  ShareService[Share Service]

  ObjectStorage[(Object Storage)]
  CDN[CDN]
  MetadataCache[(Metadata Cache)]
  ShareTokenCache[(Share Token Cache)]
  MetadataDB[(Metadata DB)]
  UploadEventQueue[Upload Event Queue]
  UploadReconWorker[Upload Reconciliation Worker]
  ShareGCWorker[Share GC Worker]

  Client -->|1 Upload init| UploadService
  Client -->|2 Browse / Download| MetadataService
  Client -->|3 Sync changes| SyncService
  Client -->|4 Create share| ShareService
  Client -->|5 Revoke share| ShareService
  PublicVisitor -->|4 Access shared| ShareService

  Client -->|Upload bytes| ObjectStorage
  Client -->|Download bytes| ObjectStorage
  Client -->|Download bytes| CDN

  UploadService -->|Writes pending upload| MetadataDB

  MetadataService -->|Read-through| MetadataCache
  MetadataCache -->|Fallback on miss| MetadataDB
  MetadataService -->|Presigned download URL| ObjectStorage
  MetadataService -->|CDN redirect| CDN
  MetadataService -->|Invalidate on mutation| MetadataCache

  SyncService -->|Read change log| MetadataDB
  SyncService -.->|WebSocket push| Client

  ShareService -->|Token cache| ShareTokenCache
  ShareTokenCache -->|Fallback on miss| MetadataDB
  ShareService -->|CRUD shares| MetadataDB
  ShareService -->|Invalidate on revoke| ShareTokenCache

  ObjectStorage -.->|Upload completion event| UploadEventQueue
  UploadEventQueue -.->|Consume| UploadReconWorker
  UploadReconWorker -.->|Finalize file metadata| MetadataDB

  ShareGCWorker -.->|Purge expired / revoked| MetadataDB

  classDef client fill:#1e293b,stroke:#475569,color:#f1f5f9
  classDef service fill:#e0f2fe,stroke:#0369a1,color:#0f172a
  classDef storage fill:#fef3c7,stroke:#d97706,color:#0f172a
  classDef async fill:#1f2937,stroke:#111827,color:#ffffff
  classDef cdn fill:#ddd6fe,stroke:#7c3aed,color:#0f172a

  class Client,PublicVisitor client
  class UploadService,MetadataService,SyncService,ShareService service
  class MetadataCache,ShareTokenCache,MetadataDB,ObjectStorage storage
  class UploadEventQueue,UploadReconWorker,ShareGCWorker async
  class CDN cdn
```

## Key Decisions

- File bytes never traverse application servers; clients upload and download directly to object storage via presigned URLs: Files up to 10 GB would saturate app server bandwidth and memory. Object storage provides 11 nines durability (NFR-005) with built-in horizontal scaling, making it both more durable and more scalable than application-server-managed storage.

  Tradeoffs:
  - Two-phase protocol for uploads (initiate via Upload Service, transfer to object storage, finalize via callback or reconciliation).
  - Presigned URL generation adds per-request latency; must meet p95 under 100 ms for upload initiation and download redirect.
  - Orphaned blobs are possible when notification fails; requires event-driven reconciliation.
- Metadata reads use cache-first strategy with eventual consistency; metadata writes use strong consistency through the primary database: The 50:1 read-to-write ratio (NFR-004) makes caching highly effective at absorbing read traffic. Strong consistency on writes satisfies NFR-002 (upload and share mutations must be durable and immediately visible after acknowledgment). The 5-second eventual-consistency window for listing is acceptable for a file browser where users perceive folder contents as updating quickly.

  Tradeoffs:
  - Cache invalidation on folder mutations creates a brief staleness window up to 5 seconds.
  - Cold cache adds DB latency on first access to infrequently visited folders.
  - Cache infrastructure (Redis) is an additional stateful service to operate and monitor.
- Metadata database is partitioned by user_id: All operations except share token resolution are user-scoped (a user only queries their own files and folders). Partitioning by user_id isolates load, enables horizontal scaling as user count grows, and prevents one heavy user from degrading another's experience.

  Tradeoffs:
  - Share token resolution crosses user boundaries (public access lookup of any user's shared content), requiring a globally indexed token column.
  - Cross-partition queries are not supported; the share token index must span partitions or use a separate lookup structure.
  - Partition rebalancing when a user outgrows their partition adds operational complexity.
- Share links use a dedicated ShareLink table and Share Token Cache instead of inline flags on file/folder metadata: A separate table gives share links their own lifecycle, indexing, and access patterns independent of file metadata. This cleanly satisfies FR-004 (generate shareable links) and FR-005 (manage share links) with O(1) token lookup, efficient owner listing, and independent cache invalidation on revocation — which is a security-critical path.

  Tradeoffs:
  - Additional table and cache to operate, back up, and monitor.
  - Cache invalidation on revocation must be reliable; a missed invalidation means a revoked link remains accessible until cache TTL.
  - Token uniqueness must be guaranteed at insert time; random token generation with collision retry adds a rare write-retry path.
- Object storage event notifications drive upload metadata reconciliation: Clients may crash or disconnect after uploading bytes but before notifying the Upload Service. Event-driven reconciliation ensures metadata is always finalized when a blob lands in storage, satisfying NFR-002 (durable and immediately visible after acknowledgment) without relying on client reliability.

  Tradeoffs:
  - Events are at-least-once; reconciliation worker must handle duplicates idempotently via (user_id, storage_key) deduplication.
  - Adds a dependency on the cloud provider's event notification system (S3 Event Notifications, GCS Pub/Sub).
  - Queue backpressure must be monitored; a delayed reconciliation means the file metadata is not yet visible to the user.
- CDN accelerates hot file downloads but does not cache metadata or share token lookups: File bytes are large, static, and benefit from edge caching for popular content. Metadata and share token data change too frequently and need authoritative, low-latency lookups; caching them at the CDN edge would risk serving stale access decisions (e.g., revoked share links).

  Tradeoffs:
  - CDN adds per-GB egress and cache-fill costs.
  - CDN TTL must be short enough that revoked-shared-file content is not served beyond the allowed window.
  - CDN cache-warming is implicit (driven by demand); popular files naturally migrate to edge caches.
