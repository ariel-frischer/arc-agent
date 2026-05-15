package workflow

import (
	"fmt"
	"sort"
	"strings"
)

const maxReferenceCards = 4

type referenceCard struct {
	Title      string
	Keywords   []string
	Summary    string
	Bad        string
	Good       string
	Great      string
	StageNotes map[StageName][]string
}

func referenceContextForStage(stage StageName, prompt string) string {
	if !stageUsesReferenceContext(stage) {
		return "(none)"
	}

	cards := selectReferenceCards(prompt)
	var b strings.Builder
	b.WriteString("Selected Hello Interview references:\n")
	b.WriteString("- Use this deterministic reference context as inspiration, not as schema authority.\n")
	b.WriteString("- Do not rely on agent-side searching, external docs, or skill invocation; all required context is in this prompt.\n")
	b.WriteString("- Preserve the validated YAML contract even when a reference suggests richer details.\n")
	b.WriteString("- ")
	b.WriteString(stageReferenceEmphasis(stage))
	b.WriteString("\n")

	for _, card := range cards {
		b.WriteString("\n")
		fmt.Fprintf(&b, "Reference: %s\n", card.Title)
		fmt.Fprintf(&b, "- Shape: %s\n", card.Summary)
		fmt.Fprintf(&b, "- Bad: %s\n", card.Bad)
		fmt.Fprintf(&b, "- Good: %s\n", card.Good)
		fmt.Fprintf(&b, "- Great: %s\n", card.Great)
		if notes := card.StageNotes[stage]; len(notes) > 0 {
			b.WriteString("- Apply here:\n")
			for _, note := range notes {
				fmt.Fprintf(&b, "  - %s\n", note)
			}
		}
	}

	return strings.TrimRight(b.String(), "\n")
}

func stageUsesReferenceContext(stage StageName) bool {
	switch stage {
	case StageRequirements, StageEntities, StageAPI, StageHighLevelDesign, StageDeepDives, StageDiagram:
		return true
	default:
		return false
	}
}

func stageReferenceEmphasis(stage StageName) string {
	switch stage {
	case StageRequirements:
		return "Stage emphasis: infer workload shape, consistency boundary, numeric latency/throughput targets, durability target, assumptions, and explicit out-of-scope items."
	case StageEntities:
		return "Stage emphasis: choose 3-6 core domain nouns that later APIs exchange; avoid infrastructure tables and premature database modeling."
	case StageAPI:
		return "Stage emphasis: map public endpoints one-by-one to functional requirements; use cursor pagination and 202/status URLs when patterns imply lists or long-running work."
	case StageHighLevelDesign:
		return "Stage emphasis: for every functional requirement, explain the naive bottleneck, the reasonable production choice, and the stronger design with its new operational cost."
	case StageDeepDives:
		return "Stage emphasis: turn selected references into concrete probes about scale, latency, failure, consistency, cost, security, and the metrics that prove the design works."
	case StageDiagram:
		return "Stage emphasis: translate selected references into visible architecture: edge/API, services, data stores, caches, queues, workers, CDN, async paths, and numbered FR flows."
	default:
		return "Stage emphasis: preserve the artifact contract."
	}
}

func selectReferenceCards(prompt string) []referenceCard {
	scored := make([]scoredReferenceCard, 0, len(referenceCards))
	for index, card := range referenceCards {
		score := referenceScore(card, prompt)
		if score > 0 {
			scored = append(scored, scoredReferenceCard{
				card:  card,
				score: score,
				index: index,
			})
		}
	}
	if len(scored) == 0 {
		return []referenceCard{fallbackReferenceCard()}
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].index < scored[j].index
		}
		return scored[i].score > scored[j].score
	})

	count := len(scored)
	if count > maxReferenceCards {
		count = maxReferenceCards
	}
	cards := make([]referenceCard, 0, count)
	for i := 0; i < count; i++ {
		cards = append(cards, scored[i].card)
	}
	return cards
}

type scoredReferenceCard struct {
	card  referenceCard
	score int
	index int
}

func referenceScore(card referenceCard, prompt string) int {
	normalized := normalizeReferenceText(prompt)
	score := 0
	for _, keyword := range card.Keywords {
		keyword = normalizeReferenceText(keyword)
		if keyword == "" {
			continue
		}
		if strings.Contains(normalized, keyword) {
			score += 2 + strings.Count(keyword, " ")
		}
	}
	return score
}

func normalizeReferenceText(value string) string {
	value = strings.ToLower(value)
	replacer := strings.NewReplacer(
		"-", " ",
		"_", " ",
		"/", " ",
		".", " ",
		",", " ",
		":", " ",
		";", " ",
		"(", " ",
		")", " ",
	)
	value = replacer.Replace(value)
	return strings.Join(strings.Fields(value), " ")
}

func fallbackReferenceCard() referenceCard {
	return referenceCard{
		Title:   "General Product System Design",
		Summary: "Start with a simple end-to-end design, then add scale, reliability, and operational controls only where NFRs require them.",
		Bad:     "Jump directly to many services, queues, and specialized stores without a concrete bottleneck.",
		Good:    "Use a small set of stateless services, one source-of-truth data store, and clear public APIs tied to requirements.",
		Great:   "Add caching, partitioning, async processing, or specialized stores only where latency, throughput, contention, or durability targets demand them.",
		StageNotes: map[StageName][]string{
			StageHighLevelDesign: {
				"Keep the first architecture understandable before introducing advanced components.",
				"Attach every major component to a requirement or measurable NFR.",
			},
			StageDeepDives: {
				"Choose deep dives from the strongest NFR pressure points instead of listing every possible concern.",
			},
		},
	}
}

var referenceCards = []referenceCard{
	{
		Title:    "URL Shortener / Bitly",
		Keywords: []string{"url shortener", "short url", "short link", "bitly", "redirect", "short code", "link analytics"},
		Summary:  "Short-code creation is write-light; redirects are read-heavy and latency-sensitive; analytics should not block redirects.",
		Bad:      "Resolve every redirect from primary storage and write click analytics synchronously.",
		Good:     "Use a redirect service with cache-first reads and queue click events for asynchronous aggregation.",
		Great:    "regional redirect services with warmed caches, CDN/edge routing for hot links, preallocated code ranges, and idempotent analytics.",
		StageNotes: map[StageName][]string{
			StageRequirements: {
				"Separate link creation latency from redirect latency; redirects usually need the strictest target.",
				"Call out analytics freshness as eventually consistent unless the prompt requires real-time dashboards.",
			},
			StageEntities: {
				"Core nouns are typically User, ShortURL, ClickEvent, and AnalyticsSummary.",
				"Keep short_code or short_url_id consistent across entities and API responses.",
			},
			StageAPI: {
				"Use POST for link creation, GET for redirect, and cursor-paginated reads for analytics/history.",
				"Redirect endpoints can return RedirectResponse rather than exposing destination internals.",
			},
			StageHighLevelDesign: {
				"Show redirect traffic isolated from authenticated link-management traffic.",
				"Use Bad/Good/Great to evolve from primary DB lookups to cache/CDN/regional routing.",
			},
			StageDeepDives: {
				"Probe cache misses, hot links, stale destination updates, short-code uniqueness, and duplicate click events.",
			},
			StageDiagram: {
				"Include separate Link API, Redirect Service, Redirect Cache, Link Store, Click Event Queue, and Analytics Worker nodes.",
			},
		},
	},
	{
		Title:    "Scaling Reads",
		Keywords: []string{"read heavy", "reads", "feed", "timeline", "browse", "search results", "redirect", "view", "download", "popular", "hot", "url shortener", "short url", "short link", "bitly"},
		Summary:  "High-volume reads usually progress from database indexes to replicas, application caches, and CDN/edge caching.",
		Bad:      "Serve every request from the source database or recompute results on every read.",
		Good:     "Add query-appropriate indexes, read replicas, and Redis-style caching for hot data.",
		Great:    "Use edge caching/CDN, cache warming, request coalescing, hot-key mitigation, and graceful stale reads where allowed.",
		StageNotes: map[StageName][]string{
			StageRequirements: {
				"Capture read/write ratio and p95/p99 latency target for the dominant read path.",
			},
			StageHighLevelDesign: {
				"Make cache invalidation and replication lag explicit tradeoffs, not hidden assumptions.",
			},
			StageDeepDives: {
				"Probe cache hit rate, hot keys, cold starts, stale data tolerance, and fallback behavior when cache or replica tiers fail.",
			},
			StageDiagram: {
				"Place cache/CDN on the read path and show fallback to source-of-truth storage.",
			},
		},
	},
	{
		Title:    "Handling Large Blobs",
		Keywords: []string{"file", "upload", "download", "blob", "image", "photo", "video", "media", "document", "dropbox", "youtube", "storage"},
		Summary:  "Large binary transfers should bypass application servers; metadata lives in a database while blobs live in object storage/CDN.",
		Bad:      "Upload and download large files through application servers or store blobs directly in the primary database.",
		Good:     "Store blobs in object storage and metadata in a database; return presigned URLs for transfer.",
		Great:    "Use direct presigned uploads/downloads, multipart/resumable upload, CDN delivery, lifecycle tiers, and storage event reconciliation.",
		StageNotes: map[StageName][]string{
			StageRequirements: {
				"Include file size, upload/download latency, bandwidth, durability, and resumability assumptions.",
			},
			StageEntities: {
				"Core nouns often include User, File, FileVersion, UploadSession, Share, or MediaAsset.",
			},
			StageAPI: {
				"Use initiate-upload endpoints that return presigned URLs; use 202/status URLs for processing or transcoding.",
			},
			StageHighLevelDesign: {
				"Keep application servers on the metadata/control path, not the bulk data path.",
				"Add object-storage notifications or reconciliation so metadata and blob state converge after failures.",
			},
			StageDeepDives: {
				"Probe multipart upload, retries, orphaned blobs, CDN invalidation, versioning, and lifecycle/cost controls.",
			},
			StageDiagram: {
				"Show client direct transfer to object storage/CDN separately from API metadata calls.",
			},
		},
	},
	{
		Title:    "Dropbox-style File Storage",
		Keywords: []string{"dropbox", "file sync", "sync files", "share file", "folder", "drive", "document storage"},
		Summary:  "File systems need upload/download/share flows plus metadata consistency, access control, versioning, and device sync.",
		Bad:      "Keep file permissions inline as a growing share list on file metadata and route every transfer through one file server.",
		Good:     "Use object storage for bytes, normalized share metadata, and a metadata service for authorization.",
		Great:    "Use multipart direct upload, CDN-backed download, separate share tables, version history, sync cursors, and conflict handling.",
		StageNotes: map[StageName][]string{
			StageRequirements: {
				"Clarify whether sync, sharing, version history, offline access, or collaboration are in scope.",
			},
			StageHighLevelDesign: {
				"Separate metadata, sharing/ACL checks, blob storage, and sync notification paths.",
			},
			StageDeepDives: {
				"Probe resumable upload, conflict resolution, permission checks, and change feed cursor semantics.",
			},
			StageDiagram: {
				"Show metadata service, object storage, CDN, share/ACL store, and optional sync event queue.",
			},
		},
	},
	{
		Title:    "Managing Long-Running Tasks",
		Keywords: []string{"long running", "background", "async", "job", "queue", "worker", "transcode", "encode", "process", "report", "submission", "judge"},
		Summary:  "Slow work should acknowledge quickly, track job state, and run in independently scaled workers when synchronous latency cannot hold.",
		Bad:      "Run expensive work in the request/response API path.",
		Good:     "Return 202 with a job ID/status URL and process work from a queue with worker pools.",
		Great:    "Add idempotency, retry policy, DLQ, progress/status tracking, cancellation, autoscaling, and workflow orchestration for multi-step jobs.",
		StageNotes: map[StageName][]string{
			StageRequirements: {
				"State the synchronous response target and the eventual completion target separately.",
			},
			StageAPI: {
				"Use 202 Accepted plus status_path for work that cannot finish inside the latency target.",
			},
			StageHighLevelDesign: {
				"Show queue, worker pool, job store, and retry/DLQ behavior only when the operation is genuinely slow.",
			},
			StageDeepDives: {
				"Probe poison messages, duplicate execution, queue backlog, cancellation, and partial completion.",
			},
			StageDiagram: {
				"Mark the job queue and worker path as async and separate it from the synchronous API response.",
			},
		},
	},
	{
		Title:    "Dealing With Contention",
		Keywords: []string{"ticket", "seat", "booking", "reservation", "inventory", "auction", "bid", "checkout", "payment", "last item", "contention", "lock"},
		Summary:  "High-contention resources need a clear consistency boundary and short-lived ownership/reservation semantics.",
		Bad:      "Let every client write directly to the same resource and rely on last-write-wins.",
		Good:     "Use a transactional reservation service with status, expiration, idempotency, and optimistic or pessimistic locking.",
		Great:    "Use virtual queues, short-lived holds, partitioned hot resources, reconciliation, and explicit overload/backpressure behavior.",
		StageNotes: map[StageName][]string{
			StageRequirements: {
				"State whether the contested resource must be strongly consistent and what oversell/duplicate-write risk is unacceptable.",
			},
			StageEntities: {
				"Core nouns often include User, Resource, Reservation/Hold, Order, Payment, and InventoryItem.",
			},
			StageAPI: {
				"Use idempotency keys for reservation/checkout mutation endpoints.",
			},
			StageHighLevelDesign: {
				"Keep the contested write path simple and strongly consistent before distributing it.",
			},
			StageDeepDives: {
				"Probe lock expiry, abandoned holds, retries, duplicate payments, fairness, and overload behavior.",
			},
			StageDiagram: {
				"Show reservation service, strongly consistent store, hold expiry/reconciliation worker, and optional waiting queue.",
			},
		},
	},
	{
		Title:    "Real-time Updates",
		Keywords: []string{"real time", "realtime", "chat", "comments", "notification", "presence", "websocket", "sse", "live", "stream updates"},
		Summary:  "Realtime systems need a protocol choice, connection management, fanout strategy, delivery semantics, and recovery for missed updates.",
		Bad:      "Use tight polling or push everything through one stateful server without partitioning.",
		Good:     "Use SSE/WebSockets with pub/sub, connection state, and sequence/cursor-based catch-up.",
		Great:    "Partition channels, route sticky connections, apply backpressure, use presence heartbeats, and support replay/gap detection.",
		StageNotes: map[StageName][]string{
			StageRequirements: {
				"Separate send/write latency from delivery fanout latency and offline delivery semantics.",
			},
			StageAPI: {
				"Expose the public mutation APIs and describe realtime interface style without listing internal pub/sub calls.",
			},
			StageHighLevelDesign: {
				"Separate connection gateways from durable message/event storage and fanout workers.",
			},
			StageDeepDives: {
				"Probe reconnects, missed messages, ordering, duplicate delivery, presence expiry, and hot channels.",
			},
			StageDiagram: {
				"Show realtime gateway, pub/sub or stream, durable store, and client reconnect/catch-up path.",
			},
		},
	},
	{
		Title:    "Search and Inverted Indexes",
		Keywords: []string{"search", "full text", "index", "inverted index", "autocomplete", "query", "ranking", "filter"},
		Summary:  "Search workloads need a read-optimized index built asynchronously from source-of-truth data.",
		Bad:      "Scan the primary database with LIKE queries or compute ranking at request time over all records.",
		Good:     "Use a search index with tokenization, ranking, and filters; update it from writes or events.",
		Great:    "Shard the index, handle reindex/backfill, support typo/fuzzy matching where needed, and tune relevance/caching for hot queries.",
		StageNotes: map[StageName][]string{
			StageRequirements: {
				"State query latency, indexing freshness, ranking quality, and filter/sort requirements.",
			},
			StageHighLevelDesign: {
				"Show source-of-truth writes flowing asynchronously into the search index.",
			},
			StageDeepDives: {
				"Probe reindexing, stale results, shard keys, hot queries, ranking, and backfill after failures.",
			},
			StageDiagram: {
				"Show write path to primary store and async indexer path into search storage.",
			},
		},
	},
}
