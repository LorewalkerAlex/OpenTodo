# Proposal

## Why

The external Deep Eureka assistant currently inherits OpenTodo's built-in agent controls. Skills, context, photos, provider details and history rewriting do not match the external plain-text contract; some fail outright, and the phone entry is buried behind the drawer. The maintainer approved a Eureka-only surface made by removing controls and reusing existing destinations and components (EURE-228).

## What Changes

- Add an explicit external marker to assistant status. The external UI is a plain Eureka conversation; the built-in assistant keeps its existing behavior.
- Reuse `/ask`, its message list, local Threads, composer, History, New chat, Copy and Stop. Remove Skills, Context, capture, provider/model details, token usage, editing, regeneration, change-set UI and native provider settings from the external surface.
- Submit only the newest user text with `thread_id`, `turn_id`, timezone and client metadata. Device-local history remains append-only and is not replayed or synchronized.
- Put Eureka in the desktop primary destinations in place of Views, which moves to More. Put Eureka in the phone tab bar in place of Projects, which remains available from the drawer. Hosted native frames hide their own bar so the existing Web bar can provide this destination without a native-shell release.
- Name the assistant Eureka in external status and consent, remove the Echo placeholder and image capability, and describe actual task writes rather than review-only proposals.

## Out of Scope

- Cross-device or server-synchronized chat history, editing, regeneration and native Session rewriting.
- Images, voice, Skills, change sets, a new chat layout, new visual assets or a second runtime.
- Changes to task synchronization, the op log, native-shell contracts, the built-in assistant and its compatible model-server mode.
- Automatic retries after an unknown delivery result.

## Roadmap

Personal downstream integration. Adds `eureka-pure-chat` under **Now**; it does not advance an upstream milestone.

## Capabilities

### New Capabilities
- `eureka-pure-chat`: A compatible, Eureka-specific plain-text presentation over the existing external assistant transport.

### Modified Capabilities
- The external branch of `eureka-assistant-backend` gains the explicit status marker and truthful external consent. Native behavior is unchanged.

## Impact

- Frontend: conditional removal in existing assistant and navigation components; no storage migration or new dependency.
- Backend: additive status metadata, an empty external Skill catalog and external-specific consent fields; no new route or task write.
- Native shells: existing `chrome.shown=false` behavior hides the hosted bar; no Kotlin, Swift or bridge change.
- Dependencies and image size: none added; the lazy assistant chunk should be unchanged or smaller in behavior, with a small metadata increase.
