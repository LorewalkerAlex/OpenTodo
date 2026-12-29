# Design

## Context

Deep Eureka owns the model context and task tools. OpenTodo owns authentication, consent, turn correlation, SSE transport and the device-local display log. The external contract already accepts plain text only; the UI should expose that contract instead of the built-in provider agent's capabilities.

## Decisions

### D1. Gate simplification on an explicit external status field

`GET /api/v1/me/assistant` adds `external: true` only when `OPENTODO_ASSISTANT_BACKEND_URL` is configured. A compatible model server without that setting keeps the full built-in UI. The frontend never infers Eureka from `provider=compatible` alone.

### D2. Reuse the current surface and subtract external-only controls

The existing `/ask`, panel, `ComposerFrame`, local `AssistantThread`, message renderer, consent, history and send/stop controls stay in use. External mode removes unsupported tray items, starter Skills, message rewriting, status/provider lines, usage and proposal-only explanations. No proposal story is needed: this is not a new screen, layout, pattern or asset; the maintainer selected deletion and reuse in EURE-228. `docs/design-patterns.md` sidebar destination and one-feature-one-place rules apply, and `docs/design-decisions.md` records the external-only destination choice.

### D3. Send one new message, retain local append-only history

An external request contains one user message, not the last 40 messages. `thread_id` continues selecting the DSH Session, and a fresh `turn_id` protects each submission. IndexedDB continues displaying the local conversation with its existing retention. There is no history convergence because Threads remain device-local; offline text cannot be sent and stays subject to the existing error handling. Native history editing and server Chatlog are rejected.

### D4. Substitute existing destinations within the current budget

External mode replaces Views with Eureka among desktop primary destinations and moves Views into More, retaining at most six fixed primary destinations. On phones it replaces Projects with Eureka in the existing tab bar; Projects remains in the drawer. On hosted native frames the existing `chrome.shown=false` hides the native bar and the existing Web bar and add button take over. Built-in assistant mode leaves all destinations and native chrome unchanged. No shortcut is added; `g k` remains the existing `/ask` shortcut.

### D5. Keep status and consent truthful without inventing a model label

External status names Eureka and carries no model id or image support. The Echo placeholder is removed. External consent uses the existing provider sentence with Eureka, plus an explicit statement that Eureka may read and change tasks, notes, projects, labels and reminders. The external field list is empty because that sentence is the complete high-level disclosure; native routines, memory, usage and provider settings are hidden rather than misrepresented. DSH Binding model names remain server-side and are not fabricated in the UI.

### D6. Preserve transport validation and failure behavior

Authentication, consent, user authorization, bounded IDs, non-empty text, per-user concurrency, SSE cancellation and the no-automatic-retry rule remain unchanged. Simplification does not silently turn a failed or unknown turn into a new Run. The existing four-second bounded task-sync attempt remains outside the chat history contract.

## Data-model impact

- OpenTodo op schema, task data, sync, exports and backups: no change.
- `AssistantThread`: no schema change; existing per-device local records remain readable and append-only through the external UI.
- Assistant status: additive optional `external` field only; no new route and no authentication change.
- Deep Eureka: no schema, Session, Binding, Fact or Action change.

## Dependencies and footprint

No dependencies, native contract changes or new assets. No meaningful image or runtime-memory increase; the change is conditional TypeScript and a small status field.

## Interface budget

The change keeps one existing scroller per column, two existing header actions (History and New chat), no new chrome row, no new shortcut and no new task property. Desktop primary destinations remain within six fixed rows; promoted destinations keep their current behavior. The phone keeps four icon tabs and the existing add button.

## Risks / Trade-offs

- Web and phone Threads remain separate; this is accepted and not represented as synchronized history.
- Existing local messages created through the native assistant may contain Skills, usage or change-set data; external rendering hides unsupported actions but does not migrate or delete those records.
- Physical Android acceptance is still required for the Web-chrome fallback inside the hosted frame; the implementation uses the already-supported hide-chrome contract and does not change the native shell.
