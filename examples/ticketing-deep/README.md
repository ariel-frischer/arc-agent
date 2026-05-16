# Ticketing

Deep-dive flash-model example for event discovery, seat inventory holds, and
checkout reservations.

![Excalidraw architecture](diagram.excalidraw.png)

![Mermaid architecture](diagram.png)

## Run Metadata

| Field | Value |
|---|---|
| Source workspace | `designs/eval-flash-ticketing-deep-full` |
| Model | `opencode-go/deepseek-v4-flash` |
| Agent preset | `opencode` |
| Max steps | `50` |
| Deep dives | `true` |
| Excalidraw theme | `dark` |

Prompt:

> Design a ticketing platform like Ticketmaster: event discovery, seat inventory holds, and checkout reservation flow. Exclude resale marketplace, venue operations, fraud scoring, and marketing emails.

Browse the generated design in [DESIGN.md](DESIGN.md). Diagram sources:
[Mermaid](diagram.mmd), [Excalidraw](diagram.excalidraw).
