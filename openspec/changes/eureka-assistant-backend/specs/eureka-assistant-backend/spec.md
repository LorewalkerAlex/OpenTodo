# eureka-assistant-backend

## ADDED Requirements

### Requirement: Plain-text turns are correlated and deduplicated

The client SHALL generate an opaque `turn_id` for every ordinary send and SHALL send it with the existing `thread_id`. The external backend SHALL reject missing or unbounded identifiers before contacting Deep Eureka. Deep Eureka SHALL treat a repeated `(thread_id, turn_id)` as a duplicate and SHALL NOT create another Run.

#### Scenario: Ordinary send

- **WHEN** a signed-in, consenting user sends ordinary text
- **THEN** OpenTodo forwards the authenticated user, `thread_id`, `turn_id` and messages to the configured Deep Eureka Source

#### Scenario: Repeated turn

- **WHEN** the same `turn_id` arrives again for the same Thread
- **THEN** the Source preserves the original Fact and does not enqueue another Run

#### Scenario: Missing correlation

- **WHEN** an external turn lacks `thread_id` or `turn_id`
- **THEN** OpenTodo returns `invalid_input` without calling the Source

### Requirement: Existing chat presentation remains unchanged

The existing `/ask` components and device-local Threads SHALL be reused without a layout or storage migration. The Source SHALL submit only the newest user text to the Deep Eureka native Session for an ordinary new turn.

#### Scenario: Two consecutive turns

- **WHEN** a user sends two ordinary messages in one Thread
- **THEN** both use the same Deep Eureka native Session and the second submission contains only the newest user text

#### Scenario: Two Threads

- **WHEN** a user sends messages in two Threads
- **THEN** their Bindings, native Sessions, queues and Actions remain isolated

### Requirement: Replies complete through the existing SSE client

Deep Eureka SHALL return a reply through its authorized `opentodo_reply` Action and SHALL finish the response with `done` or a safe `error`. OpenTodo SHALL allow the configured Source turn to run within the existing assistant turn deadline and SHALL propagate cancellation. An unknown delivery result SHALL NOT be sent again automatically.

#### Scenario: Reply

- **WHEN** the model calls `opentodo_reply`
- **THEN** the client receives the reply as `text`, receives `done`, and saves both sides in the existing device-local Thread

#### Scenario: Slow model run

- **WHEN** a Source response takes longer than 35 seconds but remains within the assistant deadline
- **THEN** the OpenTodo backend keeps the SSE turn open unless the client cancels or the deadline expires

#### Scenario: Failed or disconnected turn

- **WHEN** the Run fails or the client disconnects before delivery
- **THEN** the result is recorded as failed or unknown and no automatic replay or second reply is attempted

### Requirement: The final deployment has one OpenTodo image

The deployment SHALL use the DIY OpenTodo image and the existing Deep Eureka plugin without a connector or Echo container. The Echo-only build and service configuration SHALL be removed after cutover.

#### Scenario: Production composition

- **WHEN** the verified release is deployed
- **THEN** Compose starts one OpenTodo application container and no Echo or connector container

### Requirement: Unsupported capabilities stay outside this phase

This change SHALL NOT expose task tools, MCP, Skills, long-term memory, schedules, subscriptions, images, voice or change sets through the Deep Eureka OpenTodo Preset. Offline Thread behavior and task synchronization SHALL remain unchanged because this change writes no task data.

#### Scenario: Preset tool catalog

- **WHEN** the OpenTodo Preset is mounted
- **THEN** `opentodo_reply` is its only channel-specific tool and no task or Skill capability is added
