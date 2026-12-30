## Unreleased (One Monita)

### New design, shared by every Monita app

- Home shows what needs you, what is coming up and what is connected.
- Once a message is acknowledged, Archive becomes its main button. Undo stays next to it.
- Connections lists every source and app tied to this server, with anything that needs a look first.
- New dark mode with its own header, navigation and approved light-lettered logo. The logo is centered in the sidebar.
- Pop-ups no longer cover page buttons.

### Setup

- Name your first channels right in the setup wizard.
- New installs open a setup wizard. It needs the one-time code printed in the server log.
- New installs no longer start with admin/admin. To create the first account without the wizard, set `MONITA_DEFAULTUSER_PASS`. Existing accounts are not affected.
- Connect Android, Chrome and Home Assistant with a one-time code or QR code instead of a password or token. Codes work once and expire after 10 minutes.

### Plugins

- Six plugins now come with Monita. They are off until you turn them on, and each sends to its own channel.
  - **Uptime** tells you when a website or server stops answering, and when it is back.
  - **Certificates and domains** warns you before a certificate or a domain name runs out.
  - **Docker watch** tells you when a container stops, becomes unhealthy, keeps restarting or has an update.
  - **Weather Wire Network** sends weather alerts for the counties you choose.
  - **AdGuard Cluster Manager** receives your cluster's signed events, and warns you when no node answers.
  - **Repo Depot** receives app updates, failed installs, stopped apps and offline machines.
- They have a settings form and a live status. Editing the settings as YAML is still possible.
- See [docs/PLUGINS.md](docs/PLUGINS.md).

### API

- `GET` and `PUT /plugin/:id/panel`, `POST /plugin/:id/check`. `GET /plugin` reports `builtIn`, `description`, `applicationId`, `statusTone` and `statusText`.
- `POST /pairing`, `GET` and `DELETE /pairing/:id`, `POST /pairing/redeem`, `PUT /current/client`, `GET /automation/upcoming`, `GET` and `POST /setup`, `GET` and `PUT /admin/public-url`.
- Capabilities report `pairing` and `upcoming`.

### Fixed

- Monita opens without a connection once you have visited it over HTTPS, and tells you the server is away. The file behind this was never served before. Only the app itself is kept on the device, never messages, pictures or attachments.
- The private address of a plugin is masked in the server log.
- Messages from a plugin no longer wait while another plugin is turned on or off.
- "Cancel elevation" ended nothing and extended administrator access to the policy maximum. It now ends the access at once.

## 2.0.8 — 2026-12-24

### Reliable message images

- Show each message image at a readable size, with an in-page viewer for the full-resolution original.
- When the browser cannot load an image directly, fetch it through the signed-in connection and embed it as base64. If that also fails, show the reason and a Retry button instead of an empty space.
- Show images in conversation threads and Advanced Search results, where they were missing.
- Keep images on notifications that Quiet Hours delivers later.
- Mark attachment downloads as private so shared proxies do not store camera images.

## 2.0.6 — 2026-12-06

- Prefer hybrid ML-KEM key establishment in the built-in TLS server, retaining classical interoperability.
- Update React Router to 8.5.1 and extend the Docker test timeout for slower build environments.

## 2.0.5 — 2026-11-30

- Upgrade PostgreSQL driver pgx to 5.13.0, addressing GHSA-j38q-h3ph-jjpq and GHSA-95fj-3fxw-g62g; align puddle to 2.2.3.
- Upgrade Node.js build image to 24.22.3 (November 11 security release); enforce the committed Yarn lockfile.
- Align local Docker Go compiler to 1.27.4.
- No database schema, API, UI or deployment architecture changes. Rebuild runtime binaries and container images; preserve existing data.

## 2.0.3 — 2026-10-23

### High-severity third-party dependency security fixes

- Update Vite to 8.1.6, fixing CVE-2026-112942 in its launch-editor middleware.
- Update follow-redirects to 1.16.1, fixing CVE-2026-111755 and CVE-2026-111756.
- Update Rolldown to 1.1.5 and compatible @oxc-project/types/native bindings; lock all 19 affected npm packages to verified npm registry SHA512 checksums.
- Preserve the Go 1.27.3 and Node.js 24.22.1 runtime patches introduced in v2.0.2.
- Keep notification, chat, authentication, and updater compatibility unchanged.
- Rebuild Monita server/container images before treating installed systems as updated.

## 2.0.2 — 2026-10-23

### October 2026 security maintenance

- Rebuild the server and native updater binaries using patched Go 1.27.3, including the October 19 crypto/x509 security update.
- Pin the frontend build toolchain to Node.js 24.22.1, addressing the October 21 Node.js advisories.
- Align verify and release toolchain versions and update golangci-lint for Go 1.27 compatibility.
- Preserve existing notification channels, chat history, authentication, configuration and upgrade behavior.
- Back up the Monita data directory before applying the release. Native binaries and container images must be rebuilt from the updated source before the runtime patch takes effect.

## 2.0.0 — 2026-10-14

### Shared Monita 2.0 server release

- Corrected Channel owner/admin message-workflow authorization while preserving per-message opt-in enforcement for Assign, Resolve and Attach controls.
- Resolved threaded Chat mentions before message distribution, including muted Channel members and validated recipient membership.
- Improved attachment cleanup with a grace period for concurrently uploaded files; added orphan-cleanup regression coverage.
- Fixed the Go race/coverage Makefile recipe, synchronized generated API documentation, and corrected Web updater formatting to restore CI verification.
- Retains the 24-hour Notification Channel retention migration and unlimited-by-default Chat history and keeps legacy protocol compatibility routes where required for rolling upgrades.
- Adds coordinated rollout documentation for the Home Assistant and Android 2.0 companions.

**Rolling upgrade:** Back up the Monita database and attachment storage first. Upgrade the server before Home Assistant and Android. Do not infer that Android 2.0 has been published merely because server 2.0 is available.

## 1.3.9 — 2026-10-05

### Stable Web UI redesign and update channels

- Promotes the 1.3.9 redesign line to **Stable**.
- Includes the redesigned Monita Web UI with the blue-and-gray visual system.
- Includes working **Light / Dark / System** appearance controls.
- Includes the reorganized **Account**, **Notifications**, **Security**, and **Updates** settings tabs.
- Includes server-persisted **Stable / RC / Beta / Alpha / Preview** update-channel selection.
- The Software Update page and Dashboard update banner both honor the selected channel.
- Stable remains the default update channel for existing installations.
- Includes refreshed Web/PWA cache identifiers for the stable 1.3.9 build.

## 1.3.9-alpha2 — 2026-10-05

### Settings organization and update channels

- Reorganized **Settings** into dedicated **Account**, **Notifications**, **Security**, and **Updates** tabs.
- Added a server-persisted **Update channel** selector under **Settings → Updates**.
- Added **Stable**, **Release Candidate**, **Beta**, **Alpha**, and **Preview / Development** channel choices.
- Broader channels include releases from the safer channels below them; for example, Alpha receives Stable, RC, Beta, and Alpha releases.
- The Software Update page now filters GitHub releases according to the selected channel.
- The Dashboard update-available banner honors the same server-level channel preference.
- Stable remains the default for existing installations until an administrator opts into prerelease updates.
- Added backend validation and persistence tests plus UI release-channel filtering tests.

## 1.3.9-alpha1 — 2026-10-05

### Web UI redesign — first alpha

- First prerelease build of the redesigned Monita Web UI.
- Restored a working **Light / Dark / System** appearance selector with persistent per-browser preference.
- Rebalanced the interface around Monita's blue-and-gray visual identity and reduced the overly purple/indigo cast.
- Reduced excessive global rounding across controls, menus, inputs, chips, and dialogs.
- Updated Web/PWA asset cache identifiers so 1.3.9-alpha1 branding and styling load without stale 1.3.8 shell assets.
- This is an **Alpha** release and is intentionally published on the prerelease update channel.

## 1.3.8 — 2026-10-05

### Release-channel aware software updates

- Added full semantic-version support for prerelease builds such as `1.3.9-alpha`, `1.3.9-beta`, and `1.3.9-rc.1`.
- Added proper prerelease ordering so Alpha → Beta → RC → Stable upgrades are recognized correctly.
- Added an explicit **Release channel** indicator to **Settings → Software Update**.
- The updater now displays the complete published version string instead of reducing prerelease builds to the base version.
- The managed update API now accepts and installs prerelease release tags while retaining checksum and runtime-version verification.
- Stable releases continue to display as **Stable**.
- Bumped the Web/PWA shell cache so the updated Software Update interface is loaded immediately.

This release intentionally keeps the existing Monita Web UI. The separate Web UI redesign begins with **1.3.9-alpha**.

<p align="center">
  <img src="assets/monita-banner.svg" alt="Monita" width="720">
</p>

# Changelog

## 1.3.7 — 2026-10-03

### Complete Monita source identity cleanup

- Migrated the internal Go module/import path from the upstream server path to `github.com/gigabytegrove/monita`.
- Renamed former MU-only source files, types, realtime internals, and capability identity to canonical Monita names.
- Added canonical `/monitainfo` and `/api/monita/v1/*` endpoints while retaining legacy aliases for existing clients.
- Added canonical `X-Monita-Key`, `X-Monita-MFA-Code`, and Monita webhook signature headers with legacy the original notification platform header fallbacks.
- Moved new session cookies, backup names, message extras, Docker/build paths, test harnesses, and current UI copy to Monita naming.
- Preserved only deliberate compatibility/legal/history references to the original notification platform.

### Compatibility

- Existing the original notification platform-style headers, compatibility routes, legacy environment variables, legacy config/database/secret paths, and legacy backup bundles remain accepted.
- External `github.com/monita/plugin-api` and `github.com/monita/location` dependencies remain because they are upstream compatibility dependencies.
- Historical changelog/release notes and license attribution are intentionally not rewritten.

## 1.3.6 — 2026-10-03

### Monita naming and interface refresh

- Replaced remaining active Monita product branding across runtime, configuration, and user-facing surfaces with Monita naming.
- Made `MONITA_*` the primary environment-variable namespace while retaining legacy `MONITA_*` and `MONITA_*` fallbacks where required for upgrade compatibility.
- Renamed the server environment template to `monita-server.env.example` and updated fresh installs to prefer `data/monita.db` while automatically preserving existing `data/monita.db` deployments.
- Updated secret-store, plugin trust, connector, audit-export, CLI, and SMTP/syslog identity strings to Monita equivalents.
- Introduced a new polished Monita Web UI visual system with refreshed surfaces, navigation, header, login, cards, controls, spacing, and typography.
- Hid the Appearance/theme selector from Settings while retaining stored/system theme compatibility.
- Preserved protocol-level compatibility identifiers such as `/monitainfo` and required upstream Go dependency/module references to avoid breaking existing clients.

### Compatibility

- Existing deployments using legacy the original notification platform environment-variable names continue to work through compatibility fallbacks.
- Existing `data/monita.db` databases are detected automatically and continue to be used in place.
- No manual database migration is required.

## 1.3.5 — 2026-10-01

### Canonical application branding

- Replaced the hard-coded **Monita / Messaging & alerts** header treatment with the supplied canonical full Monita logo.
- Mobile header branding now uses the supplied canonical standalone Monita icon.
- Added versioned icon/logo URLs and advanced the PWA shell cache so browsers and installed PWAs discard stale branding assets immediately.
- Updated favicon, Apple touch icon, Microsoft tile icon, and PWA manifest icon references to the canonical standalone icon.
- No database, API, protocol, or configuration migration is required.

## 1.3.4 — 2026-10-01

### Transparent icon background

- Removed only the 512×512 gray canvas rectangle from the canonical Monita icon SVG so the icon background is transparent.
- Preserved all icon artwork, gradients, embedded image data, geometry, colors, clipping, and the original 512×512 vector canvas unchanged.
- Updated the active Web/PWA icon aliases to the same transparent canonical artwork.

### Compatibility

- No database, API, protocol, or configuration migration is required.
- Existing deployments can update in place.

## 1.3.3 — 2026-10-01

### Canonical branding refresh

- Replaced the active Monita Web, PWA, documentation, and release artwork with the exact vector masters supplied on 2026-10-01.
- The full logo and standalone icon are now preserved as canonical SVG source files and reused directly by their active aliases.
- Removed obsolete Monita PNG artwork from the active repository tree so stale branding cannot appear through an unused fallback.
- Branding documentation now explicitly forbids redraws, recolors, traces, substitutions, or silent regenerated variants.

### Compatibility

- No database migration is required.
- No API or client protocol changes are required.
- Existing deployments can update in place.

## 1.3.2 — 2026-10-01

### Web shell

- Fixed literal `\\n` escape sequences being rendered above the Monita header in the desktop Web UI and installed PWA.
- PWA metadata is now emitted as normal HTML lines instead of escaped text.
- Bumped the PWA shell cache so installed clients discard the defective cached 1.3.1 shell immediately.
- No database, protocol, or client migration is required.

## 1.3.1 — 2026-10-01

### Desktop realtime notifications

- Incoming realtime messages now create an in-app toast in the desktop Web UI and installed PWA even when browser/OS notification permission is unavailable.
- Toasts identify the originating Chat or Notification Channel, include the sender when available, and show a short message preview.
- Mention toasts explicitly state that the current user was mentioned and remain visible longer than ordinary message toasts.
- Every realtime toast includes an **Open** action that jumps directly to the originating Channel or Chat.
- Desktop toast stacking is capped so bursts of messages remain readable without covering the entire interface.

## 1.3.0 — 2026-10-01

### Desktop and PWA

- Reworked the desktop Web UI around a communication-first workspace instead of treating Chats and Notification Channels as the same message list.
- Chat Channels now use a full-height conversation view with left/right message bubbles, sender identity, day separators, mention emphasis, typing state, inline collaboration controls, search, and a persistent composer.
- Desktop navigation separates Chats from Notification Channels so conversation traffic and operational alerts are easier to scan.
- Added a real installable Monita PWA with a service worker, cached application shell, standalone manifest metadata, install control, and same-origin asset caching while leaving authenticated API responses uncached.

### Mentions

- New Chat messages now use canonical `monita::mentionUserIds` metadata for realtime clients.
- The Web/PWA client recognizes both canonical and legacy mention metadata for existing deployments.
- Browser/PWA notifications explicitly state when another user mentioned you and open the correct Channel.
- Mention alerts also trigger the Web notification sound even when the underlying Chat message priority is below the normal sound threshold.

### Branding cleanup

- Removed remaining user-facing Monita labels from the active Web experience.
- API descriptions now use Monita terminology while documented the original notification platform compatibility remains intact where it is technically required.
- Internal compatibility identifiers are preserved only where changing them would break existing clients, upgrades, or persisted data.

## 1.2.0 — 2026-09-30

### Message controls

- Added per-message controls for assignment, resolve/reopen, and post-send attachments.
- Normal notifications no longer show Assign, Resolve, or Attach unless the sender explicitly enables those controls.
- The server enforces the same control metadata, so hidden controls cannot be invoked directly through the API.
- Enabled Attach permits recipients of that message to add a file/image; it is no longer restricted to message managers after the sender explicitly opts the message into attachment workflow.
- Capability discovery advertises `messageControls: true`.

### Retention

- Notification Channels now default to 24-hour message retention.
- Existing Notification Channels are migrated once to 24-hour retention.
- Chat Channels are migrated to indefinite retention by default.
- Retention uses exact 24-hour periods and applies equally to active and archived messages.
- Expired messages remove their attachment records; the existing orphan-attachment cleanup removes the corresponding stored files.

### Administration

- Administrators can permanently delete an individual message in any Channel, including its associated attachment records and stored attachment files.
- Archiving keeps the complete message and its attachments together.

### Chat mentions

- Added `@username` member autocomplete to the Monita Web Chat composer.
- `@username` tokens are visually highlighted in Web Chat messages.
- Channel owners and administrators can retrieve mention candidates even when they do not have a redundant direct membership row.
- Existing mention persistence and targeted mention delivery remain in place.

## 1.1.9 — 2026-09-30

### Notification Channel image delivery

- Notification Channels can now receive inline image attachments through the same authenticated multipart message path used by Chat Channels.
- Explicit notification titles are preserved for image-bearing Notification Channel messages.
- Notification image messages remain push-style messages rather than self-authored Chat messages, so the posting account still receives its own Home Assistant alerts on connected Monita clients.
- Channel owners and administrators can use the image route even when no redundant membership row exists.
- Capability discovery now advertises `notificationImages: true` for Monita-aware clients.

### Home Assistant compatibility

- Designed for Monita for Home Assistant 1.6.0 and newer.
- Older Home Assistant integrations continue to use their existing text and Chat-image paths unchanged.

## 1.1.8 — 2026-09-28

### Less intrusive administrator elevation

- Normal administrator pages now use the signed-in admin session instead of requiring repeated step-up elevation just to view routine administrative state.
- Viewing users, audit history, security policy, operations, sessions, service accounts, Groups, integrations, schedules, escalations, connectors, update status, and the Plugin Catalog no longer requires elevation.
- Routine non-destructive administration such as creating or editing Groups, integrations, schedules, escalations, connectors, and Channel membership/assignment settings no longer requires repeated password confirmation.
- Step-up elevation remains required for destructive or high-impact actions including user changes/deletion, Channel ownership/security changes, member/group removal, password/MFA/passkey changes, security-policy changes, backup/restore/diagnostics, session revocation, service-account credential changes, secret regeneration, software installation, and destructive deletions.
- The default administrator elevation window is now four hours instead of one hour when no explicit policy has been saved.
- The Web UI now uses the configured administration elevation duration instead of always requesting a hard-coded one-hour window.
- Local, LDAP, passkey, and OIDC elevation paths now honor the configured policy consistently, and password/OIDC requests are capped by that policy.

## 1.1.7 — 2026-09-27

### Chat image messages

- Chat Channels now support sending image attachments directly from the composer on desktop and mobile web.
- The Chat composer accepts JPEG, PNG, GIF, and WebP images, supports up to eight images per message, shows previews before sending, supports drag/drop and pasted images, and allows image-only messages.
- Image attachments are persisted before realtime delivery so recipients receive complete attachment metadata with the original message event.
- Images render inline in message history and open at full size when selected.
- Authenticated image attachment downloads are served inline while non-image attachments retain download behavior.
- Realtime message conversion now preserves extras and collaboration metadata, including attachment information.
- The MU capability document now advertises `chatImages: true` for companion clients.

## 1.1.6 — 2026-09-27

### Channel images on new and existing Channels

- Added Channel image selection directly to **Create Channel**, including local preview, change, and remove-before-create controls.
- New Channels can now be created with their image in the same workflow instead of requiring a second edit afterward.
- Existing Channels continue to expose **Upload image / Change image / Remove image** in **Edit Channel** and the Channel action menu.
- If an image upload fails after Channel creation, Monita preserves the new Channel and token and clearly directs the user to add the image from **Edit Channel**.

## 1.1.5 — 2026-09-27

### Fresh Web UI after updates

- Monita now serves the Web UI entry document with explicit no-cache headers so a completed in-app update cannot leave the browser on an older frontend bundle.
- This ensures UI changes such as the restored Channel image controls appear immediately after updating instead of requiring a hard refresh.
- Existing hashed static assets remain compatible with normal browser caching.

## 1.1.4 — 2026-09-27

### Software update status cleanup

- Completed update progress and activity are now transient instead of being shown again every time the Software Update page is reopened.
- The completion state remains visible while an update is actively being watched, then clears after the page reloads or the user navigates away and returns.
- Failed update states remain visible so errors are not silently hidden.

This changelog highlights user-visible changes in Monita. Older releases may use the previous **Monita** name.

## 1.1.3 — 2026-09-27

### Channel image management

- Restored Channel image controls directly in **Edit Channel**.
- Added the current Channel image preview with **Upload image**, **Change image**, and **Remove image** actions.
- Kept Channel image shortcuts in the Channel action menu.
- Allowed Channel managers to use the same edit and image-management controls already permitted by the server.
- Kept token regeneration and destructive Channel actions restricted to owners and administrators.

## 1.1.2 — 2026-09-27

### Single-container software updates

- Software updates now run entirely inside the main Monita container.
- Removed the updater worker container and Docker socket requirement.
- Monita downloads the published runtime for the server architecture, verifies its checksum and version, installs it into persistent Monita data, and restarts itself in place.
- Updated runtimes survive normal container restarts because the active runtime is stored with Monita's persistent data.
- Fresh installations and manual upgrades can continue using prebuilt container images; no local compilation is required.

## 1.1.1 — 2026-09-27

### Faster installs and updates

- Normal Docker installations now download a prebuilt Monita image instead of compiling Monita on the server.
- Prepared the prebuilt release-image distribution used by later update improvements.
- Local source builds remain available for development and troubleshooting.
- Improved container publishing for common 64-bit Intel/AMD and ARM systems.

## 1.1.0 — 2026-09-27

### Monita rebrand

- Renamed the product from Monita to **Monita**
- Added the new Monita logo, icon, colors, and product identity
- Updated the Web UI, browser/PWA identity, documentation, release presentation, and Docker naming
- Kept the original notification platform compatibility for supported clients and integrations
- Preserved existing users, Channels, messages, tokens, and persistent data during the transition

### Updates and deployment

- Standardized the Docker deployment around the Monita name
- Simplified the in-app update experience
- Continued support for existing installations during the transition

## 1.0.2 — 2026-09-27

### Improved

- Simplified the Software Update page
- Reduced update-related clutter in the UI
- Simplified the Docker deployment model

## 1.0.1 — 2026-09-27

### Fixed

- Fixed an issue that could prevent preview or development installations from moving to a published release
- Improved update handling for locally built installations

## 1.0.0 — 2026-09-26

First stable release of the multi-user platform.

### Added

- native Home Assistant pairing
- Chat Channel improvements
- typing indicators for compatible clients
- improved compatibility discovery
- expanded testing and release validation

### Compatibility

- continued support for normal the original notification platform notification delivery
- continued support for existing application and client tokens

## 0.5.0 — 2026-09-26

Major platform expansion focused on security, collaboration, automation, integrations, plugins, and administration.

### Security and identity

- MFA and passkeys
- LDAP / Active Directory
- service accounts
- session administration
- audit logging
- stronger protection for saved integration credentials

### Channels and collaboration

- Channel roles
- Group assignments
- replies and threads
- reactions
- mentions
- acknowledgements
- assignments
- resolve/reopen
- attachments
- templates
- saved searches

### Automation

- expanded scheduling
- Quiet Hours
- Digests
- escalation workflows
- automation history

### Integrations

- improved Webhooks
- improved MQTT
- improved Home Assistant support
- email delivery and inbound email
- RSS / Atom
- Syslog
- Calendar / iCal

### Plugins and operations

- Plugin Catalog improvements
- plugin verification
- backup and restore tools
- diagnostics
- retention and cleanup controls

## 0.3.0 — 2026-09-25

### Added

- native Integrations administration
- Webhook routing
- MQTT
- Home Assistant
- scheduled notifications
- escalation rules
- message acknowledgements
- Quiet Hours
- Digests

## 0.2.2 — 2026-09-25

### Fixed

- improved update-status refresh behavior
- improved update progress and activity display
- clearer update language

## 0.2.1 — 2026-09-25

### Added

- administrator-managed in-app updates
- update notices in the Dashboard and Settings
- safer update handling for development builds

## 0.2.0 — 2026-09-25

First formal pre-release.

### Added

- shared multi-user Channels
- Global Channels
- Channel ownership transfer
- per-user notification preferences
- archive and restore
- Chat Channels
- redesigned Web UI
- user management
- Groups foundation
- Audit Log foundation
- plugin installation
- in-app release discovery

### Compatibility

- existing the original notification platform application tokens remain supported
- existing client-token authentication remains supported
- normal the original notification platform-compatible notification delivery remains supported
