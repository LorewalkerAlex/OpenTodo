# Tasks

## 1. External turn contract

- [x] 1.1 Add `turn_id` to the TypeScript request and generate it for each send; verify with `npm test -- src/lib/assistantEcho.test.ts src/lib/assistant.test.ts` in `web/`.
- [x] 1.2 Parse and validate external turns and require bounded `thread_id` and `turn_id`; verify invalid input never reaches the Source with `go test ./internal/httpapi -run Assistant -count=1`.
- [x] 1.3 Replace the Echo total timeout with the existing assistant deadline plus grace and preserve cancellation; verify with `go test ./internal/httpapi -run Assistant -count=1`.

## 2. Deep Eureka Source

- [x] 2.1 Add the OpenTodo Source, per-Thread Binding, deduplicating Fact, short-debounce Trigger type and isolated input rendering; verify with `node --test plugin/test/opentodo.test.js`.
- [x] 2.2 Add the minimal Preset and authorized `opentodo_reply` SSE Action; verify replies, duplicate calls, failure and isolation with `node --test plugin/test/opentodo.test.js`.
- [x] 2.3 Wire the Source into the existing coordinator and plugin package without adding MCP, Skills, memory or task tools; verify with `npm run check`.

## 3. Single-image release and documentation

- [x] 3.1 Remove the temporary Echo command, Dockerfile and second image build; verify the remaining workflow and `go test ./internal/config ./internal/httpapi -run Assistant -count=1`.
- [x] 3.2 Update deployment and architecture records, add `changelog.d/Changed/eureka-assistant-backend.md`, and run `make docs && make docs-check`.
- [ ] 3.3 Run `make check` and `openspec validate eureka-assistant-backend --strict` before archiving; confirm both pass.
- [x] 3.4 Deploy the plugin and one DIY OpenTodo image, remove Echo after health checks, and verify consecutive turns, Thread isolation, duplicate rejection and real API text delivery; record browser and physical Android acceptance separately.
