# DoobTube — user guide

## What DoobTube is

DoobTube is the 420Integrated video application built over canonical 420Media.

Public viewing does not require a Wallet.

A Wallet is requested only when an action requires user/creator authority.

## Home and discovery

Open **Home** to browse the public feed.

Only content eligible for public presentation should appear.

Feed/search ordering is presentation, not proof of ownership, legitimacy or Rights.

## Search

Use **Search** for public media discovery.

A Search result cannot grant access to PRIVATE or UNLISTED media.

No result and Search-service failure are shown as different conditions.

## Watching video

Open a media card to view its detail page.

The detail surface shows:

- title;
- creator/controller presentation;
- Media state;
- visibility;
- provenance reference where available;
- playback availability.

Playback uses a locator supplied by the qualified service.

DoobTube does not derive playback URLs from Storage object IDs.

For a video with a currently authorized playback locator, you may select a local WebVTT (.vtt) caption file of at most 256 KiB, or remove local captions. The file remains on your device, is not uploaded, and is not a publisher-verified track. It is cleared when playback authority changes or the watch view is left. A locator refresh may require you to reselect the file. The current Media owner does not supply publisher caption tracks, transcripts or live captions.

## Wallet connection

Connect an injected Wallet when you need an authority-bearing action.

DoobTube checks the configured chain/network.

Wrong-network state blocks mutations while public browsing remains available.

DoobTube never asks for:

- private key;
- seed phrase;
- mnemonic.

Never paste those into DoobTube.

## Creator/channel page

Creator/channel pages are presentation groupings.

They are not a second Identity system and are not proof of real-world identity.

420Identity remains optional.

## Creator library

A connected creator can open **Library** to inspect creator-authorized media state.

Possible states include loading, empty, populated, paginated results and error/revalidation-required. Use Next page or Previous page to move through at most 24 publications at a time. Refresh restarts at the first page. The focused page announcement describes the current page. Manage publication opens the owner publication controls; deletion status and metadata export are available only with qualified owner authority.

## Upload

The repository V1 upload workflow requires:

1. correct Wallet/network;
2. a `video/*` file;
3. PRIVATE, UNLISTED or PUBLIC visibility;
4. Storage agreement/capacity references;
5. SHA-256 preparation;
6. idempotent Media upload preparation;
7. qualified upload transport;
8. canonical Media state revalidation.

The accessible progress indicator reports owner-confirmed bytes rather than local bytes sent. Resume safely re-admits the selected file and resumes from the confirmed offset. After reopening the browser, reselect the same file and canonical placement. Abandon staging requires confirmation and does not cancel canonical Storage capacity.

Uploading bytes does **not** mean the media is READY.

DoobTube shows success only after canonical readiness is confirmed.

## Livestream

The Live surface supports:

- create;
- status refresh;
- start;
- stop.

Livestream authority remains bound to the canonical controller.

If start/stop is uncertain or fails, refresh canonical status before retrying.

Do not put stream credentials into public URLs.

## Subscriptions

Creator-update subscriptions are:

- opt-in;
- reversible at the owning service;
- free in V1;
- not paid access entitlement;
- separate from promotional consent.

## Reports and appeals

You can report eligible content through the moderation surface.

A report does not itself delete, transfer or rewrite media ownership/Rights.

Appeals preserve prior decision history.

Moderators have app-scoped Media authority only.

## Sharing

DoobTube copies canonical application references on the approved DoobTube origin. PUBLIC and UNLISTED published videos have a direct watch link; PRIVATE, withdrawn and unavailable videos cannot be shared. Only a currently eligible PUBLIC scoped publication is exposed as a SmokeSignals ecosystem preview. An UNLISTED direct link never becomes a public preview or grants PRIVATE access. Sharing does not upload another copy, transfer Media/Storage ownership or create a reward claim.

Creator-update notices link only to the referenced canonical watch route after current consent and notice validation. Direct Messenger sending, advertising, sponsored viewing, creator monetization, comments, reactions and playlists are not adopted in V1.

## Delete/export

The repository-qualified DT-R14 Media owner API supports authenticated deletion requests and owner metadata/provenance export when the canonical runtime exposes that capability. Withdrawal is immediate; physical retirement is subject to retention, holds, canonical Storage release and provider confirmation. Use Data to enter a canonical publication ID, check its deletion/retention status, export its metadata or confirm withdrawal and retirement. An invalid ID does not initiate an owner request. Deletion checks the current publication revision; export contains metadata/provenance, not media bytes. Where the capability is unavailable, the Data surface fails closed. Immutable protocol history, externally retained copies and backups are not guaranteed erased.

## Accessibility

The web application includes:

- semantic navigation and skip-to-content without changing the application route;
- labelled forms;
- keyboard-native controls;
- visible focus;
- status/alert announcements;
- native video controls;
- reduced-motion support, keyboard focus on the destination heading and page-status announcements;
- responsive layouts.

## Safety and privacy

DoobTube is non-custodial.

Remember:

- public Search/feed is derived;
- Identity is optional;
- Wallet signing remains in your Wallet;
- public visibility depends on canonical Media/Rights state;
- notifications do not gain Wallet authority;
- moderation is not protocol ownership authority.

## Current release status

The repository application is **not** testnet-ready, Genesis-ready or production-ready merely because local build/tests pass.

Production-equivalent qualification is a later roadmap phase.
