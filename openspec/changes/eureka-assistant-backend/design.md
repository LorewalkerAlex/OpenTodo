# Design

## Context

The external backend branch already preserves OpenTodo authentication, consent and per-user concurrency while bypassing the built-in provider loop. Echo proved this transport. Deep Eureka already owns Trigger, Binding, native Session, Run and Action, so this change adds only the client correlation id and backend hardening required by that Source.

## Decisions

### D1. Reuse device-local chat history

The existing IndexedDB `AssistantThread` remains the user-visible chat log. It keeps its current per-device, non-synced retention behavior. Deep Eureka's native Session is the model context; Source Facts are only deduplication and audit records. A third chat-history store is rejected.

### D2. Correlate submissions with `turn_id`

`thread_id` selects the long-lived Deep Eureka Binding and native Session. A fresh `turn_id` per send deduplicates accidental transport retries. Only the latest user message is submitted to the native Session, avoiding repeated history on every turn. Editing and regeneration do not rewrite native history in this phase.

### D3. Keep one OpenTodo image

OpenTodo connects directly to a private Deep Eureka Source HTTP endpoint. A connector container is unnecessary. Echo is temporary and is removed after the replacement is verified. The DSH plugin remains a separate existing service, not an OpenTodo image.

### D4. Stream a small event contract

The Source returns `status`, `text`, `done`, and safe `error` events. A complete `opentodo_reply` Action may emit the full text in one event; token-level streaming and fabricated usage are not required. Disconnects and unknown outcomes are not automatically retried.

### D5. Validate before the external hop

The external branch uses the same turn parser and limits as the native branch, then requires bounded `thread_id` and `turn_id`. The HTTP client allows the existing five-minute assistant turn plus its grace period and still propagates cancellation. The Echo 35-second total timeout is rejected for real model runs.

## Data-model impact

- OpenTodo op schema, tasks, sync, exports and backups: no change.
- Device-local `AssistantThread`: no schema change; `turn_id` is request-only and is not displayed.
- Deep Eureka: additive Source Facts keyed by Binding and `turn_id`; existing native Session and Action tables remain authoritative for their own roles.

## Dependencies and footprint

No dependencies. One temporary Echo container and its image are removed; the remaining OpenTodo image has negligible code growth.

## Interface budget

No screen, layout, component, chrome, task property, sidebar destination, scroll region or shortcut changes.

## Risks / Trade-offs

- Local edit/regenerate and native history can differ; excluded from acceptance and left for a later change.
- A whole reply can arrive in one SSE event rather than token chunks; accepted for the minimal text phase.
- Local chat retention remains device-only; accepted and not represented as synchronized history.
