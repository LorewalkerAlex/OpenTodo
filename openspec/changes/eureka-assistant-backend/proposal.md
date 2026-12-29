# Proposal

## Why

The personal downstream currently proves the external assistant transport with a diagnostic Echo service. The next step is ordinary text conversation with the existing Deep Eureka runtime, without adding another assistant UI, chat-history service, or OpenTodo image.

## What Changes

- Add a client-generated `turn_id` beside the existing device-local `thread_id` so an external Source can deduplicate one user submission.
- Validate external turns before forwarding and allow a complete model run to finish within the existing assistant turn deadline instead of the Echo-specific 35-second total timeout.
- Keep the existing `/ask` interface and device-local Threads unchanged. Only the newest user text is interpreted by Deep Eureka; its native Session owns model context.
- Deploy one DIY OpenTodo image connected directly to the Deep Eureka OpenTodo Source. Remove the temporary Echo service, image and build path after cutover.
- No new mandatory environment variable, task operation, op-log field, UI layout, or server-side chat history.

## Out of Scope

- MCP, task reads or writes, Skills, long-term memory, schedules, subscriptions, images, voice and change sets.
- Editing or regenerating history in the Deep Eureka native Session.
- Cross-device or server-synchronized chat history.
- Visual, wording and interaction redesign.

## Roadmap

Personal downstream integration. Adds `eureka-assistant-backend` under **Now**; it does not advance an upstream milestone.

## Capabilities

### New Capabilities
- `eureka-assistant-backend`: Authenticated, deduplicated plain-text turns from the existing OpenTodo assistant UI to Deep Eureka over the external assistant backend.

### Modified Capabilities
<!-- The upstream assistant UI, consent, local Threads and native provider loop retain their existing requirements. -->

## Impact

- Frontend: one opaque identifier per send in `web/src/app/assistant/useAssistantConversation.ts`; no component or layout change.
- Backend: external-turn validation and timeout in `internal/httpapi`; no task data or op-log change.
- Deployment: one OpenTodo image; temporary `cmd/opentodo-echo`, `Dockerfile.echo` and the second image job are removed.
- Dependencies: none. Image and memory impact: removal of the Echo service reduces the deployment footprint.
