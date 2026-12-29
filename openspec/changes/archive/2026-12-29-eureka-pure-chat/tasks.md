# Tasks

## 1. External status and request contract

- [x] 1.1 Add the explicit external status marker, remove the Echo/image placeholders and return an empty external Skill catalog; verify with `go test ./internal/httpapi -run 'Assistant(Backend|Skills)' -count=1`.
- [x] 1.2 Render the simplified external surface and send only the newest user text without native Skill, context, workday or proposal fields; verify with `npm test -- src/app/assistantSurface.test.tsx src/app/assistantSkills.test.tsx src/app/askEntry.test.tsx` in `web/`.
- [x] 1.3 Substitute the existing desktop and phone destinations and hide hosted native chrome only in external mode; verify with `npm test -- src/app/askEntry.test.tsx src/app/phoneFrame.test.tsx src/app/tabBar.test.tsx` in `web/`.

## 2. Consent and settings

- [x] 2.1 Name Eureka in external status and consent, state the actual read/write behavior, and hide native provider, usage, routine and auto-apply settings; verify with `npm test -- src/app/assistantSurface.test.tsx src/app/settingsSections.test.tsx` in `web/`.
- [x] 2.2 Refresh the message catalog and check its targeted invariants with `node scripts/i18n/extract.mjs --write` and `npm test -- src/lib/i18n/i18n.test.ts` in `web/`.

## 3. Verification and documentation

- [x] 3.1 Run `npm run typecheck` and `npm run build` in `web/`, then `go test ./internal/httpapi -run 'Assistant(Backend|Skills)' -count=1`; record only affected checks, not the full suite.
- [x] 3.2 Inspect the changed screen at desktop and phone widths using the existing stories or preview path; verify plain text send/reply and the hosted-chrome contract without repeating paid model benchmarks.
- [x] 3.3 Update `EUREKA.md`, deployment records, `docs/design-decisions.md` and `changelog.d/Changed/eureka-pure-chat.md`; run `make docs && make docs-check` and targeted OpenSpec validation.
- [ ] 3.4 Commit and push the reviewed change, then follow the downstream tagged-image release path. Production deployment must use the tested tagged digest; if release CI is still running, report it instead of treating local output as a production release.
