## Understanding the Problem

Design a YouTube core video platform that lets users upload video files, the system transcode them into multiple resolutions, and users play back videos on demand delivered through CDN caches globally.

## Functional Requirements

- FR-001: Users can upload video files with title and description metadata.
- FR-002: Users can view a list of their uploaded videos, each showing its processing status and metadata.
- FR-003: Users can play back any public video on demand at adaptive bitrates across devices.
- FR-004: Users can update metadata or delete their uploaded videos.

## Non-Functional Requirements

- NFR-001 (latency): Video playback must start quickly from the moment a user taps play regardless of region. Target: p95 time-to-first-frame under 500 ms globally.
- NFR-002 (availability): The playback path must remain available even when the upload or metadata services are degraded. Target: 99.95% uptime for the playback serving path per year.
- NFR-003 (durability): Uploaded video files must never be lost once the system confirms receipt to the user. Target: 99.999999999% (11 nines) annual durability on source video data.
- NFR-004 (scalability): The system must handle a heavy read-to-write imbalance, with playback dominating traffic by orders of magnitude over uploads. Target: Support at least 100:1 playback-to-upload QPS ratio without degrading upload throughput.
- NFR-005 (capacity): Upload ingestion and transcoding pipeline must keep pace with peak arrival rates. Target: Process at least 500 hours of uploaded video per minute at peak.

## Out of Scope

- Video recommendations and personalized feeds.
- Comments, likes, and social engagement features.
- Live streaming ingestion and delivery.
- Monetization, ads, and billing systems.
- Creator analytics, dashboards, and revenue reports.
- User authentication and identity management (assume external IdP).
- Content moderation, copyright detection, and takedown automation.
- Admin tooling and operational dashboards.

## Core Entities

- User: Person or account that owns uploaded videos. Authenticated externally; this entity carries ownership and display identity for API responses.
- Video: A video file uploaded by a user. Tracks metadata, processing lifecycle state, and the original source file location.
- VideoRendition: A transcoded output of a video at a specific resolution and bitrate. Playback clients select among renditions for adaptive bitrate streaming.

## API or System Interface

Interface style: REST

Video upload

- POST /v1/videos: Initiate a video upload with title and description. Returns a presigned object-storage URL for direct file upload and a status URL for tracking transcoding progress.

Video library

- GET /v1/videos: List the authenticated user's uploaded videos with processing status and metadata, ordered by most recent first.
- GET /v1/videos/{video_id}: Retrieve a single video's metadata, processing status, and available renditions.

Video playback

- GET /v1/videos/{video_id}/playback: Return an adaptive-bitrate master manifest URL served through the CDN for the requested video.

Video management

- PATCH /v1/videos/{video_id}: Update a video's title or description metadata.
- DELETE /v1/videos/{video_id}: Delete a video and all its transcoded renditions permanently.

## High-Level Design

The architecture separates the system into three independent serving paths: an upload path where clients upload directly to geo-redundant Object Storage via presigned URLs and an async Transcoding Pipeline processes videos through a queue-backed worker pool; a metadata path where a dedicated Video Metadata Service with read replicas and caching handles library listings and management operations; and a playback path where a lightweight Playback Manifest Service resolves videos to CDN-served adaptive bitrate manifests, with the CDN caching segments globally for sub-500ms time-to-first-frame. This tri-path design isolates the high-volume playback path (AP, 99.95% availability) from the strongly-consistent upload path (CP for writes), allows independent scaling of each tier, and satisfies the 100:1 read-to-write ratio by pushing bulk data delivery entirely onto the CDN and keeping application servers on the control plane.

- Upload API: Stateless HTTP service that accepts upload initiation requests, validates metadata, creates Video records, and returns presigned Object Storage URLs for direct client-to-storage uploads. Implements the POST /v1/videos endpoint from the Video Upload endpoint group.
  Rationale: Separates upload metadata validation from the bulk data path. Application servers stay on the control plane, never handling multi-GB file streams, per the Large Blobs reference pattern.
  Operational concerns:
  - Rate-limit upload initiation per user to prevent abuse and storage exhaustion.
  - Monitor presigned-URL generation latency; degrade gracefully if Object Storage auth service is slow.
  - Horizontally scale behind a load balancer; no instance-local state.
- Video Metadata Service: Stateless HTTP service that owns all read and write operations on Video and VideoRendition metadata. Serves GET /v1/videos, GET /v1/videos/{video_id}, PATCH /v1/videos/{video_id}, and DELETE /v1/videos/{video_id} endpoints from the Video Library and Video Management endpoint groups.
  Rationale: Consolidates metadata CRUD into one service so that the upload and playback paths remain isolated from metadata contention. Read-heavy listing queries (FR-002) benefit from dedicated caching and replica scaling without impacting upload writes.
  Operational concerns:
  - Cache hot-video metadata with a short TTL (30-60s) to absorb read spikes at p95 < 100 ms.
  - Use cursor-based pagination on listings; no offset-based pagination that degrades on deep pages.
  - Monitor replication lag on read replicas; stale listings degrade user experience.
  - Circuit-breaker on the primary DB writes so metadata service remains available for reads during DB failover.
- Playback Manifest Service: Stateless HTTP service that resolves a video_id to a CDN-served master manifest URL for adaptive bitrate playback. Serves GET /v1/videos/{video_id}/playback from the Video Playback endpoint group.
  Rationale: Keeps the playback path lightweight and independent from upload and metadata paths (NFR-002). This service is on the critical latency path for every playback start, so it must be fast (p95 < 100 ms for the API call; CDN handles the subsequent manifest and segment retrieval under 500 ms TTFF) and globally available.
  Operational concerns:
  - Cache video-to-manifest mappings aggressively (minutes TTL) since rendition sets rarely change after transcoding completes.
  - Deploy in multiple regions behind geo-routed load balancers so manifest resolution is close to the user.
  - Gracefully degrade if Metadata DB is unreachable: return stale cached manifest URLs rather than failing playback.
  - Monitor p95 latency for manifest resolution; if it creeps above 50 ms, increase cache hit rate or add edge-local replicas.
- Transcoding Pipeline: Event-driven service that detects completed uploads, enqueues transcoding jobs, tracks job progress, and finalizes Video records when all renditions are ready. Internal pipeline component supporting FR-001.
  Rationale: Decouples upload ingestion from processing so that upload finalization (p95 < 200 ms) is not blocked by transcode latency (minutes). The pipeline absorbs peak upload bursts (NFR-005 at 500 hours/min) by queueing work rather than synchronously invoking workers. The CP requirement for uploads is satisfied because the Upload API writes to Metadata DB synchronously before returning 202; the pipeline only transitions status forward.
  Operational concerns:
  - Monitor queue depth and processing lag; autoscale workers when backlog exceeds a threshold.
  - Use dead-letter queues for jobs that fail after max retries; alert on DLQ growth.
  - Idempotency keys on transcode jobs so at-least-once event delivery does not produce duplicate work.
  - Circuit-breaker on Object Storage during manifest generation; retry with backoff.
- Transcoding Worker Pool: Horizontally scalable pool of GPU-accelerated workers that pull TranscodeJob messages from the job queue, download source files from Object Storage, transcode to all target resolutions, and upload renditions back to Object Storage. Internal compute tier supporting FR-001.
  Rationale: Transcoding is the most CPU/GPU-intensive operation in the system. Isolating workers in a dedicated pool allows independent scaling from the serving tier. Queue-based pull model ensures workers are only consuming resources when there is work, critical for cost control given the upload/playback asymmetry (NFR-004).
  Operational concerns:
  - Autoscale worker count based on queue depth; minimum fleet for baseline throughput, burst to handle peak 500 hours/min (NFR-005).
  - Monitor per-job transcode duration and failure rate; alert on regression that would increase processing lag beyond minutes.
  - Use spot/preemptible instances for workers in non-critical windows to reduce cost; fall back to on-demand if spot capacity is unavailable.
  - Validate output renditions (file size, duration match) before reporting success to catch corrupted transcodes.
- CDN: Commercial global content delivery network with edge points of presence that caches video segments and manifests close to users. Serves all bulk video data for FR-003 and protects the origin Object Storage from direct read traffic.
  Rationale: Without a CDN, every playback request would hit the Object Storage origin, adding inter-region latency (TTFF would be seconds, not milliseconds) and overwhelming origin bandwidth. The CDN satisfies NFR-001 (p95 TTFF < 500 ms) and NFR-002 (99.95% playback availability) by distributing content to edge caches near users and decoupling playback availability from backend services.
  Operational concerns:
  - Monitor cache hit ratio per region; low hit ratios increase origin load and latency.
  - Configure origin shield (tiered caching) so a single mid-tier cache absorbs cold-edge requests rather than flooding Object Storage.
  - Set cache TTLs: segments immutable (max-age weeks), manifests short (max-age seconds to minutes) so new renditions propagate quickly.
  - Pre-warm caches for popular/trending videos to avoid cache-fill latency on first play.

## Mermaid Diagram

<h3 align="center">YouTube Core Video Platform Architecture</h3>

<p align="center"><sub>Shows the four main user flows: upload initiation via presigned URLs with direct-to-storage file transfer, asynchronous transcoding through a queue-backed worker pool, CDN-fronted adaptive bitrate playback, and metadata CRUD operations. The diagram separates the synchronous API paths from the async transcoding pipeline and CDN edge delivery, reflecting the three independent serving tiers from the high-level design.</sub></p>

```mermaid
%%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
flowchart LR
  User[User]
  UploadAPI[Upload API]
  MetadataService[Video Metadata Service]
  PlaybackService[Playback Manifest Service]
  Pipeline[Transcoding Pipeline]
  Queue[(Transcoding Job Queue)]
  Workers[Transcoding Worker Pool]
  MetadataDB[(Video Metadata DB)]
  ObjStore[(Object Storage)]
  CDN[CDN]

  %% FR-001: Upload initiation
  User -->|1 Initiate upload| UploadAPI
  UploadAPI -->|Write record| MetadataDB
  UploadAPI -->|Presigned URL| ObjStore
  User -->|Upload file| ObjStore

  %% FR-001: Async transcoding
  ObjStore -.->|Event| Pipeline
  Pipeline -->|Update status| MetadataDB
  Pipeline -->|Enqueue job| Queue
  Queue -->|Pull job| Workers
  Workers -->|Fetch source| ObjStore
  Workers -->|Store renditions| ObjStore
  Workers -.->|Complete| Pipeline
  Pipeline -->|Save renditions| MetadataDB
  Pipeline -->|Store manifest| ObjStore

  %% FR-002: Video library
  User -->|2 List videos| MetadataService
  MetadataService -->|Query| MetadataDB

  %% FR-003: Playback
  User -->|3 Play video| PlaybackService
  PlaybackService -->|Check ready| MetadataDB
  User -->|Stream segments| CDN
  CDN -->|Origin-pull| ObjStore

  %% FR-004: Video management
  User -->|4 Update or delete| MetadataService
  MetadataService -->|Apply| MetadataDB
  MetadataService -.->|Invalidate| CDN
  MetadataService -.->|Cleanup| ObjStore

  classDef service fill:#dbeafe,stroke:#2563eb,color:#0f172a
  classDef storage fill:#fef3c7,stroke:#d97706,color:#0f172a
  classDef async fill:#1f2937,stroke:#111827,color:#ffffff
  classDef delivery fill:#f3e8ff,stroke:#9333ea,color:#0f172a
  classDef client fill:#f0fdf4,stroke:#16a34a,color:#0f172a

  class UploadAPI,MetadataService,PlaybackService,Pipeline,Workers service
  class MetadataDB,ObjStore storage
  class Queue async
  class CDN delivery
  class User client
```

## Potential Deep Dives

- Transcoding pipeline idempotency and failure recovery: The Transcoding Pipeline consumes at-least-once Object Storage upload-completion events and enqueues TranscodeJob messages. Without idempotency, duplicate events produce duplicate transcode jobs that waste GPU hours and risk corrupting rendition state. Workers can fail mid-transcode, leaving partially uploaded renditions and never transitioning Video.status to ready. The pipeline must guarantee that every completed upload eventually reaches status=ready, that no video is silently stuck in processing, and that retries do not create duplicate or inconsistent VideoRendition records.

- CDN cache miss latency and manifest staleness under global playback: Playback depends on CDN edge caches serving HLS/DASH manifests and video segments close to users. A cold cache miss forces an origin-pull from Object Storage, which adds inter-region network latency and can push time-to-first-frame (TTFF) above the p95 500 ms target (NFR-001). Meanwhile, manifest TTLs must be short enough that newly transcoded renditions become playable quickly after status=ready, creating a tension between freshness and cache hit ratio. During regional outages or CDN POP failures, playback must continue from alternate edges without exceeding the 99.95% availability target (NFR-002).

- Object Storage event reconciliation and drift between storage and metadata: The upload flow depends on Object Storage emitting an upload-completed event notification to trigger the Transcoding Pipeline. If this event is lost, delayed, or delivered out of order, the Video record remains stuck in status=uploading while the source file sits in Object Storage, permanently invisible to the transcoding pipeline. Conversely, a Video record may exist in Metadata DB while the corresponding Object Storage object was never fully uploaded. Over time, orphaned blobs accumulate storage cost, and orphaned Video records create a misleading user experience. NFR-003 requires 11 nines durability on source data, meaning the system must not lose a successfully stored source file even if its metadata event is dropped.


## Design Review

Risks

- The upload-completion callback introduces a new client-side requirement that may not be feasible for all client platforms. If adoption is low, the system remains dependent on the Object Storage event path for the majority of uploads.
- The reconciliation sweeper has a race condition where it may incorrectly classify a valid in-flight upload as an orphan if it queries Object Storage metadata while a multipart upload is still in progress. Grace periods must be tuned per observed upload duration percentiles.
- CDN origin shield adds cost and is a centralized component that can become a single point of failure for cache-fill requests if not deployed across multiple regions with its own failover strategy.
- The Playback Manifest Service cache of manifest URL mappings could return a CDN URL for a manifest that was deleted after video deletion if cache invalidation lags behind the soft-delete, causing brief playback failures.

Gaps

- Worker pool GPU allocation strategy is unresolved and has significant cost and throughput implications for NFR-005.
- The mechanism for surfacing transcode failure reasons to users in FR-002 is underspecified; the GET /v1/videos/{video_id} response should include a failure_reason field.
- No explicit retry budget or circuit-breaker thresholds are defined for the CDN origin-pull path; these need tuning based on observed latency distributions per region.

Assumptions

- Object Storage provides S3-compatible event notifications with at-least-once delivery within 60 seconds for 99.9% of events.
- The CDN provider supports stale-while-revalidate and stale-if-error cache directives on origin responses.
- The reconciliation sweeper can scan the full Video table and Object Storage key space within the chosen reconciliation interval without overloading either system.
- Transcoding to 8 fixed resolutions can complete within 300 seconds for 95% of source videos using the chosen worker hardware.

## Key Decisions

- Direct-to-Object-Storage uploads via presigned URLs rather than routing video bytes through application servers: Video files can be up to 50 GB. Streaming that volume through app servers would saturate network interfaces, consume server memory, and create a single-region bottleneck for a global user base. The Large Blobs reference confirms that application servers should stay on the metadata/control path, not the bulk data path.
  Tradeoffs:
  - Clients must perform a two-step upload (API call then direct storage PUT), adding client-side logic.
  - Presigned URL generation depends on Object Storage auth service availability; if it is degraded, new uploads cannot be initiated.
  - Server loses visibility into upload progress mid-transfer; status reconciliation relies on Object Storage event notifications.
- Async transcoding pipeline decoupled from upload finalization via a message queue and worker pool: Transcoding a 50 GB video to 8 resolutions takes minutes. Synchronous processing would block the upload response, violate the p95 < 200 ms upload acknowledgment target, and prevent the system from absorbing 500 hours/min peak upload volume (NFR-005). The job queue absorbs bursts and workers scale independently.
  Tradeoffs:
  - Videos are not playable immediately after upload; users see status=processing for minutes, which must be communicated clearly in the UI.
  - At-least-once queue delivery requires idempotent job processing to avoid duplicate or partial transcode work.
  - Worker pool autoscaling adds cost variability; cold-start latency for new workers can temporarily increase queue depth.
- CDN-fronted playback with Object Storage as the origin, rather than serving video from application servers or a dedicated media server tier: With 5 million playback starts per hour and a 100:1 read-to-write ratio, application servers cannot serve video bytes directly without becoming the bottleneck. A global CDN places content at edge POPs near users, achieving p95 TTFF < 500 ms (NFR-001) and 99.95% availability (NFR-002) by decoupling playback from backend services.
  Tradeoffs:
  - CDN cost scales with egress volume; at YouTube scale this is the dominant infrastructure cost.
  - Cache misses (cold videos, cache evictions) add origin-pull latency; origin shielding mitigates this but adds complexity.
  - Manifest cache TTL must be short enough to surface new renditions quickly after transcode completes.
- Separate Video Metadata Service with read replicas and caching for the library and management paths, isolated from upload and playback services: Metadata reads (FR-002) and writes (FR-004) have different latency targets and access patterns than upload ingestion or playback serving. A dedicated service can use read replicas for high-volume listing queries, maintain an in-memory cache for hot metadata, and apply concurrency control on writes without coupling those concerns to the upload or playback code paths.
  Tradeoffs:
  - Read replica lag means a just-uploaded video may briefly not appear in listings, trading consistency for read scalability.
  - Cache invalidation after PATCH/DELETE introduces a window where clients see stale metadata.
  - The separate service is an additional deployment unit to monitor and scale, but it isolates blast radius.
- Soft-delete with async CDN invalidation and Object Storage lifecycle cleanup for video deletion (FR-004): Synchronous CDN purge and Object Storage file deletion would block the delete response, violating the p95 < 200 ms target. Soft-delete marks the record immediately and returns, while async workers handle cache invalidation and storage cleanup. This also provides a safety net for accidental deletions.
  Tradeoffs:
  - Deleted videos remain accessible from CDN edge caches for the duration of the manifest TTL (seconds to minutes).
  - Storage costs accrue for soft-deleted content until the async cleanup completes or the retention period expires.
  - An additional async cleanup worker is needed, with monitoring to ensure it completes within the configured SLA.
