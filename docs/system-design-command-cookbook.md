# System Design Command Cookbook

Run these from the repo root. Each prompt is scoped like a typical system design
interview: a named product area, a few core features, and explicit exclusions to
keep the design focused.

## Spotify Music Streaming

```bash
arc-agent new "Design Spotify music streaming: catalog search, playback delivery, and playlists. Exclude podcasts, creator analytics, ads, and offline downloads." --out designs/spotify-deepseek --model opencode-go/deepseek-v4-pro
```

## YouTube Core Video

```bash
arc-agent new "Design YouTube core video platform: video upload, transcoding, and playback delivery through CDN caches. Exclude recommendations, comments, live streaming, monetization, and creator analytics." --out designs/youtube-core-video-deepseek --model opencode-go/deepseek-v4-pro
```

## URL Shortener

```bash
arc-agent new "Design a URL shortener like Bitly: create short links, resolve redirects, and basic click analytics. Exclude billing, team management, abuse ML, and branded campaign tools." --out designs/url-shortener-deepseek --model opencode-go/deepseek-v4-pro
```

## Multi-Channel Notifications

```bash
arc-agent new "Design a multi-channel notification system: event ingestion, user preferences, and delivery fanout for email, push, and SMS. Exclude marketing campaign authoring, analytics dashboards, and in-app inbox UI." --out designs/notifications-deepseek --model opencode-go/deepseek-v4-pro
```

## News Feed

```bash
arc-agent new "Design a social news feed: post creation, follow graph fanout, and ranked feed reads. Exclude direct messaging, stories, ads, and content moderation ML." --out designs/news-feed-deepseek --model opencode-go/deepseek-v4-pro
```

## Chat Messaging

```bash
arc-agent new "Design a chat messaging system: one-to-one messages, group conversations, and read receipts. Exclude voice/video calls, end-to-end encryption key management, bots, and payments." --out designs/chat-deepseek --model opencode-go/deepseek-v4-pro
```

## Ride Hailing

```bash
arc-agent new "Design a ride-hailing dispatch system: rider trip requests, driver matching, and live trip state updates. Exclude payments, driver onboarding, pricing optimization, and fraud detection." --out designs/ride-hailing-deepseek --model opencode-go/deepseek-v4-pro
```

## Food Delivery

```bash
arc-agent new "Design a food delivery ordering system: restaurant menu browsing, order placement, and courier dispatch. Exclude payments, promotions, restaurant onboarding, and customer support chat." --out designs/food-delivery-deepseek --model opencode-go/deepseek-v4-pro
```

## Ticketing

```bash
arc-agent new "Design a ticketing platform like Ticketmaster: event discovery, seat inventory holds, and checkout reservation flow. Exclude resale marketplace, venue operations, fraud scoring, and marketing emails." --out designs/ticketing-deepseek --model opencode-go/deepseek-v4-pro
```

## File Storage

```bash
arc-agent new "Design a file storage service like Dropbox: file upload, folder sync metadata, and sharing links. Exclude collaborative editing, enterprise admin, malware scanning, and backup restore UI." --out designs/file-storage-deepseek --model opencode-go/deepseek-v4-pro
```

## Web Crawler

```bash
arc-agent new "Design a web crawler: URL frontier scheduling, page fetching, and deduplication. Exclude full search ranking, browser rendering, ad indexing, and public query serving." --out designs/web-crawler-deepseek --model opencode-go/deepseek-v4-pro
```

