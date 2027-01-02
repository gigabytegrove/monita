<p align="center">
  <img src="assets/monita-banner.svg" alt="Monita" width="800">
</p>

<h1 align="center">Monita</h1>

<p align="center"><strong>Notifications · Messaging · Automation</strong></p>

<!-- GIGABYTE GROVE REPOSITORY BADGES START -->
<p align="center">
  <a href="https://github.com/gigabytegrove/monita"><img alt="GitHub repository" src="https://img.shields.io/badge/GitHub-Repository-181717?logo=github&logoColor=white"></a>
  <a href="https://github.com/gigabytegrove/monita/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/gigabytegrove/monita?style=flat&logo=github&label=Stars"></a>
  <a href="https://github.com/gigabytegrove/monita/forks"><img alt="GitHub forks" src="https://img.shields.io/github/forks/gigabytegrove/monita?style=flat&logo=github&label=Forks"></a>
  <a href="https://github.com/gigabytegrove/monita/issues"><img alt="Open issues" src="https://img.shields.io/github/issues/gigabytegrove/monita?style=flat&logo=github&label=Issues"></a>
  <a href="https://github.com/gigabytegrove/monita/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/gigabytegrove/monita?style=flat&label=Release"></a>
  <a href="https://github.com/gigabytegrove/monita/blob/master/LICENSE"><img alt="License" src="https://img.shields.io/github/license/gigabytegrove/monita?style=flat&label=License"></a>
  <a href="https://paypal.me/gigabytegrove"><img alt="Donate via PayPal" src="https://img.shields.io/badge/Donate-PayPal-0070BA?logo=paypal&logoColor=white"></a>
</p>
<p align="center">
  <a href="https://github.com/gigabytegrove/monita">Repository</a> · <a href="https://github.com/gigabytegrove/monita/stargazers">Stars</a> · <a href="https://github.com/gigabytegrove/monita/forks">Forks</a> · <a href="https://github.com/gigabytegrove/monita/issues">Issues</a> · <a href="https://github.com/gigabytegrove/monita/releases">Releases</a> · <a href="https://paypal.me/gigabytegrove">Donate via PayPal</a>
</p>
<!-- GIGABYTE GROVE REPOSITORY BADGES END -->

[![Join the Gigabyte Grove Discord](https://img.shields.io/badge/Discord-Join%20Our%20Community-5865F2?style=for-the-badge&logo=discord&logoColor=white)](https://discord.gg/6Nvbc5cjtj)

**Join the Gigabyte Grove community.** Join our [official Discord community](https://discord.gg/6Nvbc5cjtj) to get faster help, connect with other users and developers, suggest features, test upcoming releases, and contribute to the development and continued support of this project.

Monita is a self-hosted notification and messaging platform for people, teams, home automation, and connected systems. It combines shared Channels, chat, automation, integrations, and multi-user administration in one platform.

> Monita retains selected legacy protocol routes and identifiers where required for existing clients and non-destructive upgrades.

## Current release

Monita and its companion projects maintain independent release schedules. The badges below automatically reflect the latest published stable releases.

| Project | Latest stable release |
| --- | --- |
| Monita Server | [![Latest server release](https://img.shields.io/github/v/release/gigabytegrove/monita?style=flat&label=Server)](https://github.com/gigabytegrove/monita/releases/latest) |
| Monita for Android | [![Latest Android release](https://img.shields.io/github/v/release/gigabytegrove/monita-android?style=flat&label=Android)](https://github.com/gigabytegrove/monita-android/releases/latest) |
| Monita for Home Assistant | [![Latest Home Assistant release](https://img.shields.io/github/v/release/gigabytegrove/monita-ha?style=flat&label=Home%20Assistant)](https://github.com/gigabytegrove/monita-ha/releases/latest) |

### Companion projects

- [Monita for Android](https://github.com/gigabytegrove/monita-android) — native Android client for notifications, messaging, and shared Channels.
- [Monita for Home Assistant](https://github.com/gigabytegrove/monita-ha) — HACS-compatible Home Assistant integration for notifications and automation.

Development branches may contain changes not yet included in published releases. Server, Android, and Home Assistant version numbers are independent.

Release-specific changes are tracked in [CHANGELOG.md](CHANGELOG.md). Installation and update instructions are in [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

## What Monita does

Monita gives you one place to receive, organize, share, and automate notifications.

You can use it to:

- create private, shared, and Global Channels
- deliver notifications to multiple users
- use Chat Channels for two-way conversation
- connect Home Assistant, MQTT, Webhooks, email, RSS/Atom, Syslog, and calendars
- schedule notifications and escalation workflows
- use Quiet Hours, Digests, acknowledgements, mentions, replies, reactions, and assignments
- manage users, Groups, permissions, integrations, and security settings from the Web UI
- continue using supported legacy-compatible clients and integrations during migration

## Why Monita

Traditional push-notification servers are often designed around one user or one application owner. Monita adds shared access and collaboration so the same Channel can be useful to a household, team, support group, or automation environment.

Monita is designed around its own server, Web, Android, Home Assistant, automation, and collaboration experience while retaining selected compatibility contracts needed by existing installations.

## Getting started

### Docker Compose

Docker Compose is the recommended installation method. **Normal installs use a prebuilt Monita image; nothing is compiled on your server.**

```bash
cd /opt
git clone https://github.com/gigabytegrove/monita.git
cd monita
cp .env.example .env
nano .env
docker compose pull
docker compose up -d
```

At minimum, set a secure administrator password in `.env`:

```env
MONITA_DEFAULTUSER_NAME=admin
MONITA_DEFAULTUSER_PASS=CHANGE-THIS-PASSWORD
```

By default, the Web UI is available on:

```text
http://SERVER-IP:8080
```

Persistent application data is stored in the configured Monita data directory and remains in place when the container is updated. Normal installs use the prebuilt Monita image, so users do not need to compile the application locally.

## Prebuilt release image archives

If your environment cannot pull directly from GitHub Container Registry, Monita also publishes prebuilt Docker image archives with each supported release.

Download the archive that matches your server architecture, verify it with the published checksum file, load it with Docker, and start Monita with Docker Compose. This path does not compile Monita locally.

Supported release archives:

- `linux-amd64` for standard 64-bit Intel/AMD systems
- `linux-arm64` for 64-bit ARM systems

## Updating

Monita can check for published releases from **Settings → Software Update**. Starting with 1.1.2, updates are handled entirely inside the single Monita container: Monita downloads and verifies the published runtime, restarts itself in place, and keeps the same persistent data. No updater container or local compilation is used.

For a manual update:

```bash
cd /opt/monita
git pull --ff-only origin master
docker compose pull
docker compose up -d
```

Back up your persistent data before major upgrades.

See [Deployment](docs/DEPLOYMENT.md) for installation, update, backup, and troubleshooting guidance.

## Main features

### Channels and collaboration

- shared Channels for multiple users
- Global Channels managed by administrators
- Chat Channels
- user and Group assignments
- per-user notification preferences
- archive and restore
- replies and threads
- reactions
- mentions
- acknowledgements
- per-message assignment, resolve/reopen, and attachment controls
- image/file attachments on supported messages
- `@username` Chat mentions with autocomplete and visible mention highlighting
- message templates
- saved searches

### Automation

- scheduled notifications
- cron scheduling
- Quiet Hours
- Digests
- escalation workflows
- acknowledgement-aware escalation cancellation

### Integrations

- Home Assistant
- Webhooks
- MQTT
- email delivery and inbound email
- RSS / Atom
- Syslog
- Calendar / iCal

### Administration and security

- local accounts
- OIDC
- LDAP / Active Directory
- TOTP MFA
- passkeys
- recovery codes
- service accounts
- role-based Channel permissions
- active-session management
- audit logging
- backup and restore tools

## Home Assistant

Monita supports both direct Home Assistant connections and native pairing with **Monita for Home Assistant**.

See [Home Assistant integration](docs/HOME_ASSISTANT_NATIVE_PAIRING.md) for setup and usage.

## Legacy compatibility

Monita preserves selected protocol routes, token formats, headers, configuration fallbacks, and migration behavior so existing installations and supported clients can move forward without destructive changes.

New installs and current documentation use Monita-native names and identifiers wherever compatibility does not require otherwise.

## Documentation

- [Deployment](docs/DEPLOYMENT.md)
- [Home Assistant](docs/HOME_ASSISTANT_NATIVE_PAIRING.md)
- [Security](SECURITY.md)
- [Security overview](docs/SECURITY_ROADMAP.md)
- [Roadmap](docs/ROADMAP.md)
- [Branding](docs/BRANDING.md)
- [Contributing](CONTRIBUTING.md)
- [Changelog](CHANGELOG.md)

## Project status

Monita is under active development. The latest stable release and release notes are available from the GitHub Releases page.

## Origins, acknowledgment, and license

Monita is independently developed and maintained by Gigabyte Grove. It began as a fork of an earlier open-source notification server and has since expanded substantially. See [Origins and Credits](CREDITS.md) for the upstream project, contributor acknowledgment, independence statement, and artwork attribution distinctions.

Monita's software is distributed under the MIT License. The original upstream copyright and license notices remain in [LICENSE](LICENSE). The current official Monita logo and icon are identified in [Branding](docs/BRANDING.md).

## Support Gigabyte Grove

If this project is useful to you, you can support ongoing Gigabyte Grove development with an optional [PayPal donation](https://paypal.me/gigabytegrove). Donations are appreciated but never required to use this repository.
