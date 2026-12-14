# Household connections and access

[Use cases and acceptance](EPIC.md) · [Safety rules](../../CONTRIBUTING.md) · [Current server](../../src/cmd/ghost/serve.go) · [Web request boundary](../../src/internal/web/server.go)

Proposed design. All connections are opt-in. The first viewer targets another Windows or Linux computer with a small companion installed. A phone with only a browser is outside this first version.

A separate [backup custody grant](../BACKUPS.md) would let each peer retain encrypted copies without access to another avatar’s private state.

## 1. Pair once, grant one purpose at a time

Keep Ghost bound to loopback with the existing same-user check. Use an operator-managed SSH service reachable only on the trusted home network as the entry point. Ghost never installs the service, changes firewall rules, requests elevation, advertises itself or opens a router port. If the service is absent or its network scope is uncertain, report the prerequisite and stay local. A known key still needs a trusted network path when a laptop travels.

Use a separate key per direction, realm and grant. A local pairing screen generates the key on the initiating device. Transfer only the public request and a random installation ID by QR or file. On the destination, the owner chooses the allowed role, subject, duration and friendly alias. Compare device and server fingerprints on the two screens before saving. Reject reused or expired pairing requests. The owner provisions the restricted public key in the existing SSH service and returns the verified host key and grant ID. The viewer also needs a trusted local HTTPS origin for each destination. Check certificate trust during pairing and fail with a local setup explanation if missing. These setup steps are the main one-time cost. Keep host addresses and aliases in private configuration.

| Grant | Who holds it | Permitted operation |
| --- | --- | --- |
| Check-in | Reporting Ghost | Send its own health summary to its named watcher and receive acknowledgement. |
| Opinion | Requesting Ghost | Submit an allowed question to a named reviewer and collect only that requester's replies. |
| Viewer | Person on a paired computer | Read selected site views during an unlocked session. No peer operations. |

Pin the SSH host key and refuse changes until the owner pairs again. Keep viewer keys under the user's OS key agent with interactive unlock. An unattended Ghost needs its own noninteractive key protected by owner-only storage. Never make a viewer key available to a worker or model. Separate production and canary trust stores, keys, queues and endpoints. Reject cross-realm traffic before looking up evidence.

## 2. Restrict the transport at both ends

Use a fixed SSH forced command for each grant, with a locally assigned opaque ID. It starts a small bridge under the owning ordinary account. Forbid interactive login, arbitrary commands, subsystems, PTY, agent, X11 and port forwarding for that key. Ignore client command text and environment overrides. Transfer bounded data over standard input and output. No shell interpolation, remote URLs, arbitrary destination ports or general HTTP proxy. Use a library for the client transport, subject to dependency review. Never build a shell invocation from a message.

The bridge submits the request to a dedicated local handler with same-user verification and a grant-specific credential. The handler derives identity from the authenticated grant, checks the current local permission on every request and returns only its defined response. Do not forward the owner's local session or give the bridge a generic admin route. The bridge runs with owner privileges and is trusted code. Keep it small and review it separately. A compromised owner account is outside this isolation boundary.

Check the actual server policy on each OS. OpenSSH documents [forced commands and key restrictions](https://man.openbsd.org/sshd.8#AUTHORIZED_KEYS_FILE_FORMAT) and [strict host verification](https://man.openbsd.org/ssh_config.5#StrictHostKeyChecking). Windows has [different key storage for administrator accounts](https://learn.microsoft.com/en-us/windows-server/administration/openssh/openssh-server-configuration#authorizedkeysfile). Exclude shared administrator key files. Prove account identity, forced command restrictions and denial of all forwarding on each target before enabling it. If any check fails, keep pairing disabled. Linux also needs [SER-5](../ser/PLAN.md) for local ownership checks.

**Lost device.** From the destination's local site, revoke the grant, close its active streams, invalidate sessions and discard queued deliveries for it. Reject subsequent requests even before the owner removes the SSH key. Show the key fingerprint to remove. Rotate by pairing a new key and retiring the old grant. Revocation cannot recall information already viewed.

## 3. Open a site from another desk

The saved shortcut starts a same-user loopback viewer on the viewing computer. It authenticates to the destination with the viewer key. A one-use browser handoff establishes a short-lived session scoped to one destination. Use an opaque random ticket in a URL fragment, remove it from history immediately and redeem once via a same-origin POST. Keep tickets out of logs. Require local HTTPS with a trusted certificate, a dedicated origin per destination and a host-only Secure, HttpOnly, SameSite=Strict session cookie. Prove origin isolation, including cookie scope across ports, before shipping. Close on lock, explicit sign-out, revocation or 15 minutes idle, with an eight-hour maximum. These are trial defaults.

Serve packaged Angular assets locally. The remote side returns typed projections for Today, recent run outcomes and summarized findings with their supporting numeric readings. Display source, realm, observation time and connection status. Mark stale data on disconnect and clear it on logout. Keep responses out of persistent browser caches. Enforce a server-side operation allowlist and field allowlist. Even a read can expose raw model conversations, private paths or diary text. Omit these along with mail bodies, configuration, file downloads, chat, approvals, repairs and all admin writes. Reject unknown routes, hosts, origins and redirects. Preserve CSP and existing request guards. Never rely on disabled buttons.

## 4. Exchange small, attributable messages

Use versioned, length-prefixed JSON with a proposed 16 KiB frame limit. Each envelope carries realm, intended recipient, message ID, kind, creation and expiry times, optional reply ID and a typed body. Authenticate before parsing the body. Match sender and recipient to the grant. Reject unknown fields, invalid ranges, oversized frames, stale or future-dated messages beyond clock tolerance and replies without a pending request. Rate-limit each grant and bound queued work.

- **Check-in** carries sequence, last successful scheduled check, current eligibility, optional planned absence with an end time and a coarse health state. Acknowledge after durable receipt. An independent sender in the resident site can continue when scheduled work stalls. It never wakes the model.
- **Question** carries an allowed topic, evidence IDs, units, observation times and a few approved facts. Go constructs it from the preview. No raw prompts, free-form instructions, paths, journals, credentials or attachments.
- **Answer** returns the request ID, verdict, referenced evidence IDs, observation times, source kind and a short reason code. Render reasons locally. Distinguish direct measurement, rule and model review. The requester polls on the same grant. No reverse access is implied. Permit one answer or abstention, no referrals or recursive questions.

Use separate local inbox and outbox tables with a unique grant and message ID pair. Acknowledge duplicates without repeating effects. Retries use bounded backoff until expiry. A replay never extends freshness. Keep accepted sequence numbers across restarts. Use a ten-minute opinion deadline and a single outstanding review per incident initially. Run optional inference only when the normal local model lock and budget allow. Never start a model or delay urgent local mail. If review expires, record “no reply” and continue locally. Treat all peer content as untrusted data. Keep only decision metadata and referenced facts needed to explain an incident. Purge expired payloads and retain replay protection through the acceptance window.

## 5. Give each watch a named owner

Configure one primary watcher per subject, expected hours in an explicit time zone, a check-in interval and a grace period. Start with 15-minute reports, two missed intervals and five minutes of grace. A first-ever pairing remains pending until a valid report arrives. Show incomplete coverage locally. A planned absence expires automatically. A watcher can itself be watched under an independent grant. Do not relay alerts around a cycle.

Track contact and job progress separately. Use local receipt time for contact and the subject's successful job receipts for progress. Apply [S57's continuous availability rule](../sprints/S57-laptop.md) to the watcher before blaming silence. Restart the observation window after a watcher outage, clock anomaly, maintenance or coverage gap. Report a stalled job only with fresh evidence of the subject's own continuous eligibility for two scheduled intervals. Reuse its local eligibility calculation and include the covered duration in the health summary.

Open one incident per subject and condition. Write one local Maildir letter on transition, suppress repeats and record one recovery. If several peers vanish together, group the notice as lost contact with multiple peers. Never conclude which network or computer failed. A disconnected watcher can leave local mail unread. Immediate delivery outside the household would require a separate decision.

## 6. Ship in slices

1. **Offline protocol.** Build two synthetic canaries with fake clocks and an in-memory transport. Test malformed messages, forged identities, duplicates, expiry, retries, restart, conflicting receipts and cross-realm rejection. Keep all new grants off by default.
2. **Restricted connection.** On controlled Windows and Linux accounts prove that each key can perform only its single role. Test changed host keys, unpaired devices, local user mismatch and revocation during a stream. Stop if the service grants broader account access.
3. **Watch.** Replay a fortnight with scheduled gaps, a watcher outage, planned absence, simultaneous loss, job stall and recovery. Assert exact letter counts and zero model calls. Then trial two real canaries for a week.
4. **Viewer.** Test the shortcut, lock, expiry, back button, network loss and revoked access. Verify sensitive fields never cross the wire and all writes fail at the destination. Regenerate Go-derived types and run Angular tests and browser smoke.
5. **Opinions.** Begin with deterministic receipt comparisons. Add optional model review only after the [prompt rubric](../PROMPT-RUBRIC.md) and offline disagreement, timeout and abstention cases pass. Measure useful changes in advice and needless interruptions before enabling automation.

Run the [repository gates](../../AGENTS.md) for each affected area, including root privacy and command guards. Before release exercise both heavy suites. Roll back by disabling the household handler, closing sessions and removing the paired SSH keys. Verify local checks, site and mail still work independently.
