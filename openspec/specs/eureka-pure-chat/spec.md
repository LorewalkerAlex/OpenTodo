# eureka-pure-chat Specification

## Purpose
Provide a plain, reliable Eureka conversation surface over the existing external assistant transport, with direct desktop and phone entry and without exposing unsupported built-in agent controls.

## Requirements

### Requirement: External assistant status is explicit

The assistant status SHALL include an additive external marker only when the external backend is configured. The external status SHALL name Eureka, SHALL carry no diagnostic Echo model or image capability, and the external Skill catalog SHALL be empty. A native compatible model server SHALL retain the built-in assistant presentation.

#### Scenario: External status

- **WHEN** a signed-in user reads assistant status with the external backend configured
- **THEN** the response marks the external mode, names Eureka and offers no Echo model or photo capability

#### Scenario: Native compatible provider

- **WHEN** the built-in assistant uses a compatible model server without the external backend
- **THEN** its provider, Skills, capture and native settings continue as before

### Requirement: Eureka has a plain-text conversation surface

External mode SHALL reuse the existing `/ask` page, local Threads, message renderer, composer, History, New chat, Copy and Stop controls. It SHALL NOT offer Skills, Context, capture, provider/model details, token usage, editing, regeneration, change-set review or native provider settings. Each external send SHALL contain only the newest user text, correlation IDs, timezone and client metadata.

#### Scenario: Ordinary external turn

- **WHEN** a consenting user sends ordinary text in an existing Thread
- **THEN** the request contains that one new user message and does not replay earlier messages or include native Skill, context, workday or proposal fields

#### Scenario: Existing local history

- **WHEN** a device opens an existing local Thread
- **THEN** its messages remain visible without migration, while unsupported rewriting actions stay absent and no history is synchronized to another device

#### Scenario: Offline or interrupted turn

- **WHEN** the device is offline or the SSE turn is interrupted
- **THEN** the existing error and cancellation behavior applies, no history convergence is claimed, and no unknown result is automatically resent

### Requirement: Eureka is a primary destination

External mode SHALL place Eureka in the desktop primary destinations in place of Views, with Views available in More, and in the phone tab bar in place of Projects, with Projects available from the drawer. Hosted native frames SHALL allow the existing Web chrome to provide these destinations without a native-shell contract change. Built-in assistant navigation SHALL remain unchanged.

#### Scenario: Desktop navigation

- **WHEN** external mode is available on a desktop
- **THEN** Eureka opens `/ask` from the primary destinations and Views remains available in More, within the existing destination budget

#### Scenario: Phone and hosted frame navigation

- **WHEN** external mode is available on a phone, including a hosted native frame
- **THEN** one tap on the existing bottom bar opens `/ask`, Projects remains available from the drawer, and no native-shell release is required

### Requirement: External consent describes actual behavior

External consent SHALL name Eureka and SHALL explain that Eureka may read and change tasks, notes, projects, labels and reminders through the server. It SHALL NOT claim that all changes wait for client review. Native provider, usage, routine and auto-apply settings SHALL NOT be presented as controls of the external assistant.

#### Scenario: First external conversation

- **WHEN** a user reviews consent before the first external message
- **THEN** the disclosure names Eureka, describes server-side reads and writes, and retains the existing explicit acceptance requirement

#### Scenario: External settings

- **WHEN** a user opens assistant settings in external mode
- **THEN** consent and device-local conversation controls remain available without Echo, native Provider, usage, routine or auto-apply controls
