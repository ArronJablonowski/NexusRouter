## 2026-11-20 — Unified-memory accelerator health and doctor deadline

GPU resource health now follows the measured shared RAM capacity and pressure on explicitly unified-memory hosts, matching admission's single RAM pool. It does not synthesize dedicated VRAM or utilization measurements. Missing discrete metrics, contradictory VRAM fields, stale/invalid snapshots and actual pressure remain visible. Added threshold, malformed-observation and complete-report regression tests. Race-enabled health/resource/API checks and scoped vet passed; an existing dispatcher fixture also fails on the unchanged source and is recorded separately. [Validation scope](validation/unified-memory-health-2026-11-20.md). The first live build reported healthy/ready and completed the labeled local inference check. Doctor also receives its full seven-second diagnostic HTTP budget instead of inheriting the shorter daemon-control timeout; delayed-response and control regression tests passed. Final deployed code `a30005d9` passed native doctor inspection with healthy/ready status, zero active tasks/submissions, zero unreleased leases/open attention, and working Spark logs/ComfyUI. The local inference check returned `NEXUS_HEALTH_OK`. Live deployment verification is recorded in private operational evidence; no runtime state or credentials are committed.

## 2026-10-09 — Spark workboard schema allegations checked

93/634 primary batches succeeded; qwen batch 94 active. Invalid-field test cases do not show key-validation failure, and oneOf rejects both reorder neighbors. [Triage](qa/2026-10-09-spark-nexusrouter-findings.md) saved. No new reproduced defect/failure; one empty-output source gap and cost reproduction remain pending. Worker healthy; documentation checks only.

## 2026-10-09 — Spark reviewer-token claim rejected upstream

90/634 primary batches succeeded; qwen batch 91 running. Claimed output-cap bypass is blocked by evaluation.Reviewer's upstream usage check, configured cap propagation and an existing overrun test. [Caller evidence](qa/2026-10-09-spark-nexusrouter-findings.md) saved. One unresolved empty-output source gap retained; no new failure/reproduced defect, cost reproduction pending. Worker healthy; documentation checks only.

## 2026-10-09 — Spark QA bounded recovery failed, gap preserved

86/634 successful primary batches; Muse batch 87 active. Batch 82's one same-model recovery also returned empty final text despite token accounting. Both failed receipts retained; no automatic further repeat, and this source batch remains a coverage gap. Worker continues normally. [Failure evidence](qa/2026-10-09-spark-nexusrouter-findings.md) records incomplete coverage; no new reproduced defect or product/provider/service change. Documentation checks only.

## 2026-10-09 — Spark fifth bounded response recovery

83/634 primary batches succeeded; Muse batch 84 active. Nil-provider allegation omits the existing early nil guard. qwen batch 82 has confirmed terminal empty_output; one same-model recovery queued, retaining receipt and active task. All four prior recoveries succeeded. [Evidence](qa/2026-10-09-spark-nexusrouter-findings.md) saved; no new verified defect, cost reproduction pending. Documentation checks only; no product/model/service change.

## 2026-10-09 — Spark summary-validator claims traced

81/634 primary batches succeeded; Muse batch 81 active. Validator resolution occurs before replay branch; source bindings, transactional review CAS and nil-draft guards contradict new claims. [Triage](qa/2026-10-09-spark-nexusrouter-findings.md) saved; no new source-supported/reproduced defect or failure, cost reproduction pending. Worker healthy; documentation checks only.

## 2026-10-09 — Spark summary claims checked across storage/parser boundaries

78/634 primary batches succeeded; Muse batch 78 active. Summary ID uniqueness, timestamp persistence and JSON depth claims omit store/parser guards; unauthorized inspection and config-drift allegations remain unverified without caller traces. [Dispositions](qa/2026-10-09-spark-nexusrouter-findings.md) saved. No new reproduced defect or failure; cost reproduction pending, worker healthy. Documentation checks only.

## 2026-10-09 — Spark monitor policy and join claims checked

73/634 primary batches succeeded, qwen batch 73 active. Sticky regression error is explicitly documented; secret-refresh and Close-join claims omit existing guards/assertions. Remaining evidence/catalog concerns are unverified. [Dispositions](qa/2026-10-09-spark-nexusrouter-findings.md) recorded. No new verified defect/failure/product change, cost reproduction pending. Worker healthy; documentation checks only.

## 2026-10-09 — Spark outcome-supervision hypotheses recorded

70/634 primary batches succeeded; qwen batch 70 active. Outcome-supervision claims omit identical copied MinSamples and file-store ownership restrictions; guard growth and event-reconciliation claims remain unverified without legitimate traces. [Dispositions](qa/2026-10-09-spark-nexusrouter-findings.md) saved. No new source-supported/reproduced defect or failure, cost reproduction pending. Worker healthy; documentation checks only.

## 2026-10-09 — Spark skill-generation claims traced

68/634 primary batches succeeded; Laguna batch 68 active. Skill-selection helper preserves/extends base secrets, cleanup is once-guarded, and credential-drift rejection is deliberate; new claims are unsupported without a privacy-safe reproducer. [Evidence](qa/2026-10-09-spark-nexusrouter-findings.md) saved. No new source-supported/reproduced defect or failure; cost reproduction pending. Worker healthy; documentation checks only.

## 2026-10-09 — Spark policy/run-path candidates traced

63/634 primary batches succeeded, Muse batch 63 active. Malformed-duration and nil-policy/race claims omit validation, nil-safe policy handling and locked/local state; remaining commit-acknowledgment claim is unverified without observable corruption or replay. [Evidence](qa/2026-10-09-spark-nexusrouter-findings.md) records dispositions. No new source-supported/reproduced defect or failure, cost reproduction pending. Worker healthy; documentation checks only.

## 2026-10-09 — Spark remote commander claim checked

59/634 primary batches succeeded; Laguna batch 59 running. Empty-specialist panic claim is blocked by RemoteExecution.Validate before commander admission. [Pinned validator evidence](qa/2026-10-09-spark-nexusrouter-findings.md) recorded; no new confirmed defect, failure or product change. Cost-budget reproduction remains pending. Worker healthy; documentation diff checks only.

## 2026-10-09 — Spark QA fourth recovery succeeded

48/634 primary batches succeeded; Muse batch 48 running. All four terminal empty-output gaps now have successful same-model recovery reports with original receipts retained. Latest inventory/provenance report adds only hypotheses/style concerns, not actionable defects. [Checkpoint](qa/2026-10-09-spark-nexusrouter-findings.md) records limits; cost-candidate reproduction pending. Worker healthy, no new failure or product change; documentation checks only.

## 2026-10-09 — Spark collaboration claims checked at store boundary

46/634 primary batches succeeded; qwen recovery of batch 43 running. Negative-cursor/unbounded-read and private-broadcast leak claims are contradicted by store-side option validation, bounded query and private visibility filtering. [Source evidence](qa/2026-10-09-spark-nexusrouter-findings.md) saved. No new verified defect/product change or failure; worker healthy. Documentation diff checks only.

## 2026-10-09 — Spark QA third bounded response recovery

39/634 successful primary batches; qwen batch 40 running. Batch 37 has confirmed terminal empty_output; one same-model recovery queued, preserving the original receipt and active task. Two earlier recoveries succeeded. No new actionable candidate/reproduced defect or product change. [Workflow evidence](qa/2026-10-09-spark-nexusrouter-findings.md) saved; documentation checks only.

## 2026-10-09 — Spark feedback candidates checked against replay

37/634 primary batches succeeded; qwen batch 37 running. Completed-plus-pending feedback trigger is rejected by replay invariants; empty-domain route feedback remains an unverified custom-producer edge because the real application emitter supplies domain/profile. [Caller evidence](qa/2026-10-09-spark-nexusrouter-findings.md) saved. Worker healthy; no new failures or reproduced defects, cost-candidate reproduction pending. Documentation diff checks only.

## 2026-10-09 — Spark QA cross-review classification corrected

30/634 primary batches succeeded. Delegation lifetime-budget and recoverable-success claims are unsupported by task-scoped registration and outcome invariants. Corrected the campaign's cross-review classifier to retain explicit candidate reports even when they also include NO_VERIFIED_BUGS; tested mixed/noncandidate reports and helper syntax. Active task preserved during worker restart. [Evidence](qa/2026-10-09-spark-nexusrouter-findings.md) records cost-candidate reproduction gap. No new verified defect or product change; documentation checks passed.

## 2026-10-09 — Spark QA source-supported recovery-cost candidate

27/634 primary batches succeeded. qwen batch 25's cost claim has a concrete explicit-model caller path: exhausted positive recovery budget becomes zero, while explicit admission treats zero as an override. Recorded as P2 source-supported candidate pending isolated reproduction and total-budget policy verification, not a reproduced defect. Missing-summary claim rejected by sql.ErrNoRows return. [Evidence and suggested test](qa/2026-10-09-spark-nexusrouter-findings.md) saved. Worker healthy, Muse batch 27 running, no new failures or product changes. Documentation checks only.

## 2026-10-09 — Spark QA both recovery gaps covered

Both terminal empty-output requests now have successful same-model recovery reports, with original receipts retained. Unique successful primary coverage 22/634; qwen batch 22 running. No new actionable candidate/verified defect, failure or product change. [Recovery checkpoint](qa/2026-10-09-spark-nexusrouter-findings.md) records scope and missing callers; documentation diff checks only.

## 2026-10-09 — Spark QA cleanup candidate rejected

21/634 unique primary batches succeeded; qwen recovery for batch 19 running. Muse batch 21's double-cleanup claim is contradicted by the sync.Once helper in pinned resource_reservation.go. No new confirmed defect or product change. [Disposition](qa/2026-10-09-spark-nexusrouter-findings.md) saved with active recovery and temperature evidence. Documentation diff checks only.

## 2026-10-09 — Spark QA second empty-output recovery

19/634 successful unique primary batches. qwen batch 19 has confirmed terminal empty_output; one same-model recovery queued after active Laguna batch 20, preserving the failed receipt. Previous recovery succeeded. Strengthened future final-report instructions and safely restarted the worker, with helper syntax validation. [Workflow evidence](qa/2026-10-09-spark-nexusrouter-findings.md) records pending recovery and coverage. No new verified defect or product/provider/service/config change; documentation diff checks passed.

## 2026-10-09 — Spark QA recovery succeeded

qwen's one recovery attempt succeeded; original empty-output receipt retained. Unique successful coverage 15/634, Muse batch 15 running. New recovery claims are unverified: zero feedback revision is rejected at contract admission, follow-up query is explicitly newest-first, and the truncation claim omits the 256-byte input bound versus 4096-byte summary cap. [Recovery/candidate evidence](qa/2026-10-09-spark-nexusrouter-findings.md) records redaction-expansion uncertainty and missing reproducer. No verified defect or product change; worker healthy. Documentation diff checks only.

## 2026-10-09 — Spark QA recovery running and preview triage

Successful primary coverage 12/634; qwen's one same-model recovery of batch 10 is running. Muse batch 12 raised five preview candidates: duplicate-provider contamination and shared-policy mutation are contradicted by pinned validation/value semantics; three availability claims remain unverified hypotheses. No confirmed defect. [Candidate dispositions](qa/2026-10-09-spark-nexusrouter-findings.md) preserve boundaries and cross-review gaps. Worker healthy; no new primary failure. Documentation diff checks only.

## 2026-10-09 — Spark QA empty-output recovery scheduled

qwen batch 10 failed terminally with empty_output, confirmed through campaign status/events. Original receipt retained; one new same-model recovery attempt scheduled after active Muse batch 12. Worker safely restarted with recovery priority; helper syntax checked. Primary successful coverage 11/634; failure is not counted as reviewed. No replay of uncertain delivery, product/model/service/configuration change or new verified defect. [Recovery evidence](qa/2026-10-09-spark-nexusrouter-findings.md) records remaining gaps. Documentation diff checks passed.

## 2026-10-09 — Spark QA nine-batch checkpoint

Primary coverage 9/634; Muse batch 9 running. Three new Muse batch 6 claims were rejected/unsupported after reading the omitted caller context: unknown-profile capacity denial is tested policy, configuration appends use cloned local slices, and executionCtx is initialized before selection. No new confirmed bugs; the earlier redaction hypothesis remains unverified. qwen/Laguna batches 7–8 reported no verified defects. [Triage evidence](qa/2026-10-09-spark-nexusrouter-findings.md) saved; documentation diff checks only, with no source/configuration/service changes.

## 2026-10-09 — Spark QA first candidate triage

Primary coverage 4/634, with qwen batch 4 running. Muse batch 3 raised three candidates: fail-closed audit cancellation is documented policy, arbitrary ToolBehavior content is blocked by validated fixed enums, and post-marshal redaction remains an unverified edge-case hypothesis without an admitted reproducer. No confirmed defect or product fix. [Evidence and dispositions](qa/2026-10-09-spark-nexusrouter-findings.md) retain exact pinned source references and cross-review limits. Worker healthy; current GPU 82°C / hottest thermal zone 89.3°C, retained sampled peaks 85°C / 93.3°C. Documentation diff validation only.

## 2026-10-09 — Three Spark QA models completed initial batches

Muse, qwen3.8 and Laguna S each completed one assigned batch, reporting no verified bugs and explicit caller/implementation gaps. Primary coverage is 3/634; Muse batch 3 is running and the worker is alive. Candidate cross-reviews remain pending. [QA checkpoint](qa/2026-10-09-spark-nexusrouter-findings.md) records scope and sampled temperatures (GPU peak 85°C; thermal-zone peak 93.3°C). No new failure/recovery, product change or application test run at this check. Documentation diff checks passed.

## 2026-10-09 — Spark QA first completed batch

Muse batch 0 completed with no actionable candidate and explicit missing cross-file caller evidence. NexusRouter status confirms qwen batch 1 running; the sequential worker is alive. Corrected a coverage omission by scheduling two fragments of the minified SPDX schema with original line/character offsets, bringing planned primary batches to 634. The two image assets remain excluded. Sanitized model report saved in [QA findings](qa/2026-10-09-spark-nexusrouter-findings.md). No verified defect or product change is established; 633 primary batches and candidate cross-reviews remain incomplete. Documentation-only diff checks passed; no application tests were rerun.

## 2026-10-09 — Spark repository QA started

User-authorized private code QA of snapshot `7d4b7aac` is running through NexusRouter on Spark, rotating Muse Glimmer, qwen3.8 27B and Laguna S 2.1 across 632 numbered text batches. A sequential worker and ten-minute monitoring preserve request uncertainty and memory safeguards. Initial context-overflow admission failures were diagnosed; smaller replacement batches are admitted and Muse is running. No model findings are verified yet. Live Markdown/state are kept in the private QA workspace; [review report](qa/2026-10-09-spark-nexusrouter-findings.md) records model identities, distributed coverage, cross-review plan and limits. Product source/configuration/services remain unchanged. This is a campaign start, not completed QA.

## 2026-10-09 — Paired Spark deployment

Deployed source `52cfe465` (same application code as local `cef3150a`) to paired DGX Spark instance `dgx-spark`, hostname `spark-9c8a`. Linux ARM64 build/config validation, idle checks and consistent private database backups passed. Paired info and the commander's authenticated browser inspection report available=true and targeting_version=1. Exact remote model-name assignment is now supported by this peer. Ollama retained its process; configuration/trust and local services are unchanged. No inference task was run. See [remote deployment receipt](validation/2026-10-09-spark-deployment.md) for verification and remaining limits.

## 2026-10-09 — Exact targeting deployed locally

Deployed application source `cef3150a` to the existing local commander with a fresh consistent private backup and idle-boundary checks. Configuration was preserved. The new process reports ready; authenticated chat page, configured target catalogue and reviewed script bytes passed verification without inference. Collaboration remains enabled, central logging retained its process and the stopped local remote service remains stopped. Remote hosts were not deployed and need targeting-version-1 updates for exact remote model-name assignment. See [deployment receipt](validation/2026-10-09-exact-target-deployment.md). Reload existing browser tabs and renew approval if prompted. This is a local deployment with scoped validation, not full release/MVP qualification.

## 2026-10-09 — Exact host/model mentions

Added two-stage host/model autocomplete and leading `@hostname/model-ID` assignments in new Web UI chats, including this host's configured models. The composer resolves unique names to stable IDs, displays the destination, strips the assignment from task text and preserves uncertainty/recovery controls. Local manual selections now persist a no-fallback flag; remote explicit tasks cannot activate a commander's default fallback. Updated remote SDK capability/name checking rejects a changed alias before admission. Private zero-cost remote policy, context limits and no history/file transfer remain explicit. README and [assignment guide](host-model-assignments.md) document the supported forms.

Verification covers exact pin persistence/failure, unchanged automatic fallback chains, metadata/browser authority, keyboard completion, ambiguous/reserved selectors, saved request recovery and SDK/mTLS changed-name rejection. Scoped results/remaining gaps are recorded in [validation evidence](validation/2026-10-09-exact-host-model.md). Linear retrieval still requires reauthentication. No live routers, model inference, private runtime data, service/configuration changes or deployment were used for this development turn. CLI/SDK text parsing, paid/cloud remote composer flow, automatic host/model selectors and multiple-specialist assignment remain future work.

## 2026-10-09 — Local commander deployment

Deployed source `d8a3007a` to the existing macOS commander after scoped checks, an idle-boundary recheck and a consistent private backup. Enabled model collaboration in its runtime configuration. The new process reports ready; authenticated collaboration page/API, reviewed script bytes and active settings were verified without inference. Historical unfinished records were preserved. Central logging kept its process; the already stopped local remote host was not started. Remote systems were not deployed. See [deployment receipt](validation/2026-10-09-local-deployment.md) for backup/verification details and limits. Existing browser tabs need reload and renewed approval after restart. This is not signed-release or full-MVP qualification.

## 2026-10-09 — Persistent model collaboration

Added an authenticated Model collaboration page and a private SQLite/WAL message journal. Opt-in task tools let configured models address a recipient or shared topic and read messages during later tasks, without starting recipients. A three-task fixture verifies idea, reply and read-back. Each message records host-issued hostname, harness/registration, runner, provider/model IDs and name, task/session, privacy and UTC timestamp. Serving runner metadata is distinct from the harness; compatible endpoints mark unknown upstreams explicitly or use configured provider `runner` metadata.

The journal provides durable idempotent receipts, bounded records/reads/task quotas, known-secret redaction and local/cloud privacy filtering. The page supports topic filters, timestamp display, source-chat links, preserved drafts/rows, older history and stale-error indication. Settings expose a separate collaboration toggle, disabled by default and requiring restart; older clients cannot erase it by omission. Saved messages remain available when disabled.

Race checks cover storage, configuration atomicity, browser authorization, tools/runtime/remote/harness boundaries and affected application loops. Full Web UI checks passed after fixing a new optional-setting reconciliation regression. Formatting/static/build verification and detailed evidence are recorded in [collaboration validation](validation/2026-10-09-model-collaboration.md). No live inference, router contacts, runtime private data, services, configuration or deployment were changed. Linear remains unavailable pending reauthentication.

**Gaps:** the journal is shared only within one workspace/host. Remote-origin/federated text-only tasks, frozen Workboard capabilities and borrowed delegated workers receive no ambient mailbox authority. Cross-host transport, explicit scoped worker sharing, physical native-harness/model behavior and complete fault/release qualification remain open. These changes do not establish a full repository gate or complete MVP.

## 2026-10-08 — Unified model routing and remote Specialist Cards

Implemented a shared accuracy-ranking path for eligible configured and paired model deployments in the commander daemon and CLI. Added a built-in, text-only remote route for supported local providers, bounded conversation transfer, exact deployment/caller identity separation, fresh destination admission, durable route binding, original-caller status/cancellation, and a top-three fallback chain for confirmed no-output remote failures. Models with multiple harnesses occupy one deployment position. Manual model/commander pins remain unchanged.

The Command grid now reads a dedicated unified preview, showing remote model names and hostnames in yellow with expandable evidence. Browser refresh, stale-response isolation, keyboard disclosure, desktop/mobile layout, safe text rendering and embedded assets are included in verification. Regressions cover stronger remote selection, manual pins, no ambient tool inheritance, original top-three exhaustion, same-host model fallback, corrected/withdrawn evidence, mTLS caller-owned evidence, trust revocation, conversation transfer through SDK intake/dispatch and caller-bound cancellation. No live routers, model inference, credentials, private runtime databases/logs, services or configuration were used for validation. Linear still requires reauthentication; checked-in PRD and user requirements were used.

**Verification checkpoint (2026-10-09):** build, full vet, formatting, new routing/ownership race regressions and the full remote/routing/Web UI boundary suites passed. The broader repository gate failed in release/API/application/CLI tests and was stopped during release packaging after roughly 58 minutes. Representative capacity/readiness/pressure failures reproduce on untouched `052eb93b`; not all broad failures have been independently diagnosed. This is a targeted source checkpoint, not a full-suite or deployment pass.

**Remaining limits:** remote capability requires upgraded conversation-version-1 peers and explicit pairing/storage. Unsupported local tools, compaction/custom estimators and specialized legacy APIs retain their existing paths; generic SDK embedders do not install the bridge implicitly. Remote tokens are buffered until a durable result. Restart recovery stops an interrupted parent, retains the remote binding and relies on the remote deadline; automatic restart reconciliation remains incomplete. Absent configured weight digests are configuration identity, not weight attestation. Physical host/native SSH/model qualification and full MVP/release readiness are not established. Validation results are recorded in [unified-routing evidence](validation/2026-10-08-unified-routing.md).

## 2026-10-08 — README aligned with current routing and Web UI

Reviewed the README against source commit `765f552c`, the checked-in PRD, current routing notes, browser approval discovery, chat preferences and the project workflow. Updated automatic-selection semantics and its separate candidate-pool limitation, terminal browser approval and platform-specific discovery, durable chat rename/pin behavior and backup guidance, and change-scoped validation. Release and cross-host integration gaps remain explicit. Linear could not be refreshed in the preceding requirements review because its connection required reauthentication; this update uses the checked-in requirements and source evidence.

Documentation-only verification: reviewed the diff, checked README relative file links and guide anchors, and ran `git diff --check`. No application tests, live inference or service changes were needed or performed for this update; this is not a full-suite or release-qualification pass.

## 2026-10-08 — Accuracy-first scoring for automatic requests

Updated ordinary model routing so evidence-supported task quality determines the score; lower latency/cost cannot outweigh better accuracy. Ordinary requests no longer explore weaker models, while explicit evaluation callers retain bounded exploration. Domain/profile isolation, decay, prior shrinkage, advisory limits and independent invalid-output penalties remain intact. New route explanations record the policy flag; historical weighted policies remain readable. Explicit model choices and configured commander pins are preserved.

Regressions first reproduced both old behaviors: a faster/cheaper less-accurate route beat the stronger route, and an ordinary draw selected a weaker alternative. Routing race tests and the application durable-domain/pin regression passed. Added a scoped regression that prefers a more accurate paired remote model and still rejects it when authorization is absent. Build, full vet and formatting passed. Full runtime, sessions, remote and harness race suites passed, together with routing checks, durable-route/pin regression and selected telemetry/application boundaries. The broader check was interrupted after release/API fixture failures; selected application checks also exposed a hybrid-delegation fixture failure. Release, two representative API failures and both failed hybrid subcases reproduce on untouched commit663e1572. This is targeted verification with recorded limitations, not a full-suite pass; see [validation evidence](validation/2026-10-08-accuracy-first-routing.md).

**Remaining requirement:** ordinary configured-provider routing and paired-remote automatic dispatch still have separate candidate pools. This change does not make every chat automatically compare all paired hosts. Unified discovery/execution must preserve permissions, tool authority, conversations, durable ownership and cancellation; see [accuracy-first routing](accuracy-first-routing.md). Linear requirements could not be refreshed because the connection requires reauthentication. No live inference or service/configuration changes were used.

## 2026-10-08 — Rename and pin chats from the sidebar

Added a three-dot action button beside each chat title with Rename and Pin/Unpin. Names and pins persist in a private, atomically replaced preferences file beside the task database. The server orders pinned chats first across pagination, then preserves existing recency within each group. Names update both the sidebar and conversation heading; direct chat navigation reloads saved names. Keyboard menu navigation, Escape/focus restoration, bounded rename input, saved-state reconciliation, draft preservation and stale-edit conflicts are covered by fixture-backed Chrome tests at mobile and desktop widths.

Full sessions, configuration, browser-auth, browser-handler and Web UI race suites passed, plus targeted telemetry/application listing and history regressions. Build, vet, source limits, embedded manifest and diff checks passed. A request-count-driven model-inventory test fixture was made phase-driven so automatic polling cannot skip the state being asserted; its assertions are unchanged. See [validation evidence](validation/2026-10-08-chat-actions.md). No live router, model inference, runtime data mutation or deployment was performed. The running Web UI still needs an idle, backed-up daemon deployment and browser reload to expose these assets.

## 2026-10-08 — Installed browser approval discovers the active configuration

Fixed `nexus web approve CODE` looking only in legacy `live-test` directories while the installed commander uses `~/.NexusRouter/config/commander-config.json`. macOS discovery now identifies running user-scoped NexusRouter `serve` services and binds their configuration, scalar environment overrides and credential together. Custom paths and spaces are supported. Multiple matches fail closed with explicit `--service`/`--config` guidance. Portable `NEXUS_CONFIG`/legacy `DARWIN_CONFIG`, standard user locations and explicit token-based configuration support installations outside the original development layout. Linux automatic service credential discovery remains unsupported and is documented.

Regression tests cover installed/custom/legacy paths, ambiguity, explicit precedence, credential isolation, bounded service output and fixture-backed authenticated approval. CLI/control tests passed under race; the full browser-auth suite, scoped native approval checks, vet, formatting and macOS/Linux builds passed. A broad API run failed task-execution admission fixtures; two representative failures reproduced on the untouched base. This is not a full-suite pass. Details: [validation evidence](validation/2026-10-08-web-installation.md). No browser-auth boundary was weakened; no daemon restart or model inference was used for validation.

## 2026-10-07 — Verified QA fixes for admission, settings and Web UI

Validated five review findings with failing deterministic regressions before fixing them: expired live reservations lost their capacity fence; a disabled auxiliary classifier still ran; CLI and Web settings writers used different locks; remote controls retained evicted CSRF grants; and an older model-use refresh could overwrite a successful toggle. Both durable and in-memory reservations now retain capacity until owner cleanup (or proven stopped-owner recovery), classifiers respect model-use policy, built-in settings writers share the update lock, remote controls/events obtain fresh grants, and model-use reads are fenced against saves.

Scoped race, provider stream, build, vet, embedded asset and real-Chrome checks passed. Two existing test fixtures were corrected without relaxing production safeguards or approval assertions: missing known-zero swap telemetry and a reload wait that could observe the previous document. See [validation evidence](validation/2026-10-07-qa-fixes.md) for commands, source state, initial failures and coverage limits. Linear requirements could not be refreshed because the connector required reauthentication; checked-in PRD and progress were used. No live router, model inference, deployment, service or configuration changes were performed. This is scoped verification, not a full `make check` or an MVP completion claim.

## 2026-10-02 — Spark review fixes: bounded live responses and configurable deadlines

Muse's remote review of commit496458c identified that the live WebUI response limit was checked only after the entire body was buffered. Confirmed with a20MiB streaming fixture: baseline consumed21 stream reads; the fix cancels/aborts at the first byte-count overflow after9 reads. Both absent and misleading Content-Length are bounded by the streamed byte count. Existing authenticated CSS and draft-preservation behavior stays intact.

The physical review also exposed the dispatcher's hard-coded five-minute execution deadline: Muse was still generating but terminalized canceled at301seconds. Added optional `daemon.execution_timeout` (100ms–30m; omitted retains5m). Explicit HTTP provider `request_timeout` and policy header deadlines now accept up to30m; defaults remain5m, and caller cancellation still wins. The Spark review configuration uses30m, two128K context models and the existing8GiB free-memory/80% ceiling. These are explicit dedicated-host settings, not new global defaults.

Validation: targeted config/provider/policy/WebUI tests and a dispatcher cancellation integration test; full make check remains required before push. Source inventory, raw remote review output, failure receipts and independent triage are in the local reporting workspace's outputs/spark-code-review-20261002 directory. The full two-model review is ongoing; findings are not accepted without independent confirmation.

## 2026-10-02 — Vertical remote host connections

Remote host flow lines terminate at the top center of each host card; the commander trunk stops at the first remote row. Remote cards no longer receive specialist-style diagonal side branches. Specialist connections and yellow host outlines are preserved. Verified with the existing real-Chrome remote routing checks and embedded asset checks.

## 2026-10-02 — Live WebUI reconciliation

The WebUI now reconciles chats, model inventory, routing, remote membership and caller-owned task results, skills, settings and token odometers in place. Existing chat/workboard event streams remain authoritative; reconnect checks recover missed snapshots without automatically replaying mutations. Visible-page read intervals are generally 3–10 seconds (elimination evidence 30 seconds). Shared watchers bound concurrent jobs, back off failed reads, pause while hidden/offline and wake on reconnect/focus. Read requests have a 12-second deadline. Open confirmations and dirty settings are protected; routing remote model lists retain scroll and unchanged model/creative controls retain focus. Workboard reconnect checks compare committed revisions before rebuilding details.

Authenticated CSS assets publish content ETags and are replaced atomically in the current document when changed. This supports stylesheet deployment without discarding drafts. It does not execute arbitrary new JavaScript or replace the HTML shell; a browser that predates this change must load the updated shell once. New JS/HTML deployments still require opening the new shell.

Verification: browser checks exercise automatically changing token counts and stylesheet updates in the same document, including focused draft preservation; a separate Chrome settings check verifies dirty drafts survive external changes and clean settings converge. Scheduler checks cover overlapping reads, hidden/offline pause, reconnect, disposal and form readiness. Full repository validation and the GitHub push are tracked by the durable validation supervisor after earlier odometer/outline checkpoints.

# Implementation evidence

This file tracks recent work and remaining gaps. Earlier entries are preserved,
unchanged and in original order, in the following archive parts:

- [Part 1](progress-archive/2026-10-01-part-01.md)
- [Part 2](progress-archive/2026-10-01-part-02.md)
- [Part 3](progress-archive/2026-10-01-part-03.md)
- [Part 4](progress-archive/2026-10-01-part-04.md)
- [Part 5](progress-archive/2026-10-01-part-05.md)

Concatenating those files reproduces the former `docs/progress.md` byte for byte.
Its SHA-256 was `e09b5a56b456791660adde6d16cd4b97c4c1d5eef996c2615ddb448ed8f628d4`. Archive entries are historical
checkpoints; they do not establish current completion. Recent entries below are
retained here for ongoing work. Keep each progress file below the release
snapshot limit of 1 MiB; archive older entries before the limit is reached.

### 2026-10-01 — DAR-132 opt-in SDK Pi host-tool routing

Connected NativeTools/native_tools Pi registrations to the ordinary application
registry, rooted file handlers, Workboard/custom-tool definitions, durable scoped
approval executor, redacting submission journal, privacy transport and combined
model/harness reservation. The actual runtime catalogue must equal the selected
catalogue. Identity binds schemas, turn ceiling and extension scope/decision rules;
automatic selection excludes text-only pairs when tools are configured and cloud
models in tool mode. Existing text registrations retain their prior behavior.

The host validates final response contracts before success. Result turns and usage
come from the validated native journal without an aggregate duplicate. Constructor
ordering snapshots settings and installs extensions before computing native
identities. Queue generation 6 fences this new capability; branch/resume storage
readers recognize the envelope version without enabling native continuation.
Custom process-local extensions and replace operations retain queue restrictions.

Installed Pi fixture SDK qualification passed for read/create/deny/contract/escape,
automatic selection, durable queue duplicate suppression and YAML registrations
under race (19.121s). Measured usage totals and secret redaction are verified.
Additional tests with an existing outside-root file and final-response rejection
passed (5.599s). App native identity/configuration tests passed under race (25.412s)
and focused approval/extension/file-tool regressions passed (35.489s); targeted vet,
source formatting/size and diff checks passed. A broader SDK regression run exposed
a duplicate-usage fixture error; the strict gateway correctly refused it and the
corrected native tool cases passed. No production check was relaxed.

Full repository gate/push is queued behind the live SDK gate. No daemon was
reconfigured or deployed. Native tools in the other four harnesses, dedicated
CLI/API tool-mode qualification, broader fault qualification and held-out real-model
accuracy comparisons remain open; this fixture evidence does not close DAR-132.

### 2026-10-01 — DAR-132 authenticated HTTP Pi tool qualification

Added installed-Pi integration through the real authenticated chat handler and
application service with configured native_tools, rooted reads and a pinned
Ollama-wire provider fixture. Plain and SSE output preserve final text and measured
30-input/6-output usage across two turns. Provider bodies and HTTP output exclude
the secret read from the file. Independent durable reads verify the native agent
journal and actual Pi adapter identity.

Client cancellation after a completed tool leaves TaskCanceled; invalid final JSON
leaves TaskFailed. Neither exposes the final answer, outcome or SSE DONE marker.
Unauthenticated calls cannot dispatch inference. Chat and native-task decoders also
reject caller-supplied native_tools, preserving operator-only registration authority.
Updated stale embedding comments to reflect opt-in SDK integration.

Native and adjacent HTTP authority/usage race tests passed (11.846s), including
installed Pi; targeted vet, source and diff checks passed. No real-model benchmark
or deployed daemon was used. CLI process qualification, API operator-approval
workflow qualification, other harness tool adapters and held-out quality evidence
remain open. Full repository gate/push remains queued behind the live SDK gate.

### 2026-10-01 — DAR-132 compiled CLI qualification and release-gate repair

Built cmd/nexus and qualified its actual subprocess configuration-loading path
with installed Pi, production resource measurement and private home/owner state.
Plain output and JSON events/results retain rooted tool execution, secret redaction,
canonical Pi identity and measured 30-input/6-output usage. Configured create without
an approval adapter returns admission_denied before any inference or task database,
and creates no file. CLI qualification passed under the race test driver (4.081s);
the subprocess is a normal compiled CLI. No actual model inference or deployment.

The still-running older SDK full gate reported two releasepack failures. Reproduced
the cause: full go-list JSON reached 1,074,708 bytes and exceeded the existing 1 MiB
bounded command output. Commit dbdb477 requests only the complete set of fields
used by package/graph/module/license validation in both notice derivation paths.
It does not increase output limits, weaken validation or omit dependency nodes.

An actual-Go comparison independently proves the projected closure equals the full
reference: 319 packages, 14 legal modules, identical graph and legal evidence.
Comparison passed under race (7.434s); repository derivation passed (11.008s), and
freeze/verify from a clean committed clone passed (98.020s). Targeted vet/source/diff
checks passed. The old checkout remains untouched while its full gate finishes.
The corrected branch will receive a full gate; its supervisor accepts the older
failure only if the terminal log contains exactly the two reviewed license tests
and only releasepack failed. Any additional failure requires investigation.

Remaining DAR-132 scope includes API operator-approval workflow qualification,
other harness native tools and held-out real-model accuracy evidence. No full-gate
pass or push is claimed for the corrected checkpoint yet.

### 2026-10-01 — DAR-132 native Pi durable HTTP approvals

Qualified installed Pi through the authenticated streaming HTTP task path and the
ordinary durable approval presenter/decision API. While the task occupies the
single execution slot, operators can inspect and decide its pending file create.
No write occurs before approval; unauthenticated and incorrectly bound decisions
are rejected. Replaying the approved command leaves exactly one decision and one
confirmed effect. Denial and canceled requests leave no file or successful harness
outcome, and cancellation rejects subsequent decisions. Independent read-only
journal inspection verifies terminal state and operator attribution. Raw proposed
content is absent from approval inspection.

The installed-Pi fixture integration test passed under race; targeted API vet,
source and diff checks passed. This is protocol/authority qualification, not a
real-model quality result or browser UI verification. Other harness native tool
adapters and held-out accuracy evidence remain open. The earlier SDK full gate
is still running; its known releasepack failures have a separately verified
correction on this branch. A fresh complete gate is required before pushing.

### 2026-10-01 — DAR-132 OpenHands host tool embedding

Implemented native SDK 1.50.1 tool execution through the existing host-owned agent
runtime and authenticated gateway. The bridge exposes only host schemas, maps
native action IDs without trusting child arguments, enforces sequential execution,
returns concrete registered observations, and rejects unsupported/error lifecycles.
Its final text must equal the independently verified gateway result. Resource
admission, scoped execution, journal-before-effect, cancellation and per-turn usage
use existing host mechanisms. Native tools have a separate configuration-bound
identity and immutable configuration snapshot; legacy text mode stays separate.

Initial installed-SDK agent race qualification passed (25.363s). Expanded coverage
adds cancellation inside a tool, turn-budget rejection and identity snapshot checks.
Application/SDK registration remains Pi-only; OpenHands integration there, real
approval-controlled writes and held-out quality evidence are still required.
No live service or model inference was used. Full checkpoint validation/push will
queue behind the existing SDK gate; its frozen checkout remains untouched.

Expanded full OpenHands package race suite, including all installed-SDK native
cases and legacy text regressions, passed (45.135s). Targeted vet, source formatting
and diff checks passed. No full-repository pass or push is claimed yet.

### 2026-10-01 — DAR-132 OpenHands SDK tool routing

Enabled explicit native_tools registrations for OpenHands alongside Pi. Both use
one host agent lifecycle with exact registry matching, local-model restrictions,
context estimation, durable approvals, response validation and usage projection.
OpenHands selection/execution bind its runtime digest, bridge/schema/turn identity
and extension policy rules; other harness tool modes remain rejected.

Shared installed-runtime SDK race qualification passed for Pi and OpenHands
(48.137s): rooted reads, approved create, denied create with no file, existing
outside-root escape rejection, redaction, final response-contract rejection,
automatic selection, YAML startup and queued idempotency/outcome reconciliation.
This uses controlled provider fixtures, not real-model quality comparisons.
Dedicated OpenHands HTTP/CLI/browser approval qualification, remaining harness
tool adapters and held-out quality evidence remain open. Full gate/push remains
queued behind the older SDK validation; no deployment is claimed.

Constructor/identity race checks also passed for both tool modes, including
extension-scope binding, immutable settings snapshots, refusal to upgrade legacy
registrations implicitly, and refusal of cloud tool models. Targeted vet, source
formatting and diff checks passed.

### 2026-10-01 — DAR-132 OpenHands HTTP and compiled CLI qualification

Extended the existing native Pi integration fixtures to installed OpenHands SDK
1.50.1 with executable and dependency-manifest pins. Real authenticated HTTP
plain/SSE execution preserves rooted file results, redaction, measured usage and
actual tool-mode identity. Invalid final JSON and cancellation cannot emit a
successful outcome. Durable operator decisions are tested while the task holds
the single execution slot: pending writes do not occur, unauthenticated/forged
bindings are rejected, repeated approval records one decision/effect, denial
creates no file, and cancellation rejects late approval.

The compiled CLI runs both harnesses with production resource measurement and
private home/owner state. Plain and JSON results retain canonical usage/journals;
configured writes without an approval handler fail before inference or storage.
Race test drivers passed HTTP/operator cases (41.998s) and compiled CLI cases
(9.789s). The CLI subprocess is a normal build. Targeted vet/source/diff passed.
All provider output is controlled fixture data: no real model quality ranking,
live service change or browser presentation qualification is claimed.

Full repository gate/push remains queued behind the older SDK run. Its telemetry
child was freshly observed consuming CPU; no restart or frozen-checkout edit was
performed. Other harness tool adapters and held-out comparative evidence remain
required for DAR-132.

### 2026-10-01 — DAR-132 ordered native tool rendezvous for Goose

Installed Goose 1.52.0 interface probes showed that MCP tool requests can arrive
in reverse provider proposal order. Added an opt-in ordered tool bridge: the host
registers verified proposals in canonical order, and concurrent native arrivals
wait for their predecessor. A waiting call never launches an unrequested one.
Exact retries use cached results; cancellation, timeout, failed execution and
terminal tool results fence later effects. This includes cancellation of the
first call before it acquires the execution slot. Existing Pi/OpenHands bridge
construction retains its existing behavior.

Focused race tests passed (1.522s), covering reverse arrivals, duplicate requests
and registrations, missing predecessors, cancellation/close/timeout, terminal
and recoverable failures, and the canceled-first-call regression. Targeted vet,
source formatting/size and diff checks passed. This is a shared prerequisite;
Goose MCP transport, child-only tool aliases, native lifecycle reconciliation,
SDK opt-in and installed-binary tool qualification remain to be implemented.
No Goose tool-execution readiness or comparative model quality is claimed.
Full repository validation/push is queued behind the frozen SDK gate.

### 2026-10-01 — DAR-132 private Goose MCP transport qualification

Added a private stateless MCP handler over the ordered bridge. It authenticates
loopback requests with a per-run token, snapshots the host tool catalogue, and
supports only initialization, tool listing and verified tool-call retrieval.
Goose's original provider call ID must match a registered host proposal; tool
name and structured arguments must also match, preserving large integer values.
Native session/cwd metadata confers no authority. Changed calls, duplicate JSON
keys, invalid IDs, batches, foreign origins and unauthorized transports reject
without effects. Exact native retries return the cached host result.

Installed Goose 1.52.0 passed the native MCP rendezvous fixture (race driver,
1.630s): its named extension exposed only nexus__lookup, executed two distinct
same-argument call IDs in host order, returned both correctly bound results and
completed a second provider turn. This fixture uses controlled provider data and
a test executor, not SDK journal qualification or real-model quality evidence.
The toolbridge and Goose package race tests passed (1.554s and 2.197s); targeted
vet/source/diff checks passed. Gateway alias projection, native lifecycle/output
reconciliation and application opt-in remain outstanding.

The frozen SDK full gate completed with exactly the two previously reviewed
releasepack license-evidence failures; no additional package/test failures or
panic were found. The current branch includes the validated dbdb477 correction.
A fresh full gate will run against this clean committed checkpoint before push.

### 2026-10-01 — DAR-132 Goose host tool runner and canonical reconciliation

Reused the clean former SDK checkout on codex/goose-native-tools after its gate
terminated; the prior native-adapter checkout remains untouched under full check.
Added Goose embedding entry points using the normal RunHarnessAgent session,
ordered private MCP extension and a separate goose-mcp-tools-v1 identity. The
native child sees namespaced aliases while provider requests and journals retain
canonical tool names. The gateway re-verifies projected streams and exposes an
owned completed transcript for native-output reconciliation. The runner compares
every native tool proposal/result and final answer, rejects missing/replayed or
altered evidence, and preserves per-turn journal usage and process cleanup.

Installed Goose passed nine durable-journal modes (31.646s race driver), plus the
concurrent two-call case and identity ownership checks (3.236s). Cases cover normal,
recoverable and terminal tool results, denial, wrong model, provider/tool
cancellation, turn bounds and Ollama delivery. The gateway race suite passed
(18.642s), including canonical journal, redaction, result retries and concurrent
MCP calls. Projection rejection and legacy runner unit tests passed (1.602s).
All inference is controlled fixture data; no accuracy ranking is claimed.
Normal SDK/config opt-in and HTTP/CLI approval qualification remain open for Goose.

The complete Goose package also passed with native qualification enabled
(45.620s), including the legacy text adapter and private MCP fixture. Targeted
vet, source formatting/size and diff checks passed. Full repository validation
and push will follow the already-running predecessor gate; no deployment is
claimed.

### 2026-10-01 — DAR-132 Goose SDK routing and operator qualification

Enabled explicit native_tools registrations for Goose in config validation and
the closed application adapter registry. Identity selection and execution share
the Goose agent configuration; schemas, turn limits and extension policy remain
bound to the queue/learning identity. Existing local-model, resource, exact
catalogue, approval and response-contract controls are reused. Legacy text
registrations do not acquire tool authority; Hermes/OpenClaw still reject this
flag. No live configuration or deployment was changed.

SDK qualification exposed an overstrict native-output check: provider response
IDs may repeat across turns, while the verifier incorrectly required global
message-ID uniqueness. Removed that unsupported constraint; transcript order and
verified tool-call IDs still reject duplicate/missing/altered lifecycle records.
Added a repeated-response-ID regression and retained replay rejection tests.
The constructor fixture was also updated to expect Goose's own adapter identity.

Installed Goose passed all eight SDK modes (25.425s race driver): rooted reads,
approved create, denied create, response contract, escape rejection, automatic
selection, queued idempotency and YAML configuration. Authenticated HTTP plain/SSE
and durable operator decisions passed (22.972s): pending writes remain absent,
forged/unauthenticated decisions reject, duplicate approval has one effect, denial
and cancellation leave no successful outcome, and late approval rejects. Compiled
CLI qualification passed (4.462s), preserving plain/JSON output, redaction and
canonical usage while rejecting unreviewable writes at admission. Targeted
projection, constructor and config race tests passed (1.444/1.710/1.697s), as did
vet, source formatting/size and diff checks. These are controlled fixtures, not
real-model quality rankings or browser presentation qualification.
Full make check/push remains queued behind the prior branch's live gate.

### DAR-132: Hermes native host-tool embedding checkpoint

Added the pinned Hermes 0.21.5 embedding runner with a host-only namespaced tool
catalogue, original call-ID binding and ordered host execution. The embedding
preserves distinct IDs with identical arguments instead of Hermes's default
name/argument deduplication. Provider requests, tool policy, admission, durable
starts, results and usage remain owned by NexusRouter; native transcripts must
match the completed canonical transcript before accepting final text. Native
memory, context-file discovery and tool-search catalogue rewriting are disabled
in the private run configuration. Installed source is unchanged.

Installed Hermes passed nine native race-test modes (25.615s): normal,
recoverable tool error, end-tool-use, denial, wrong-model rejection, provider and
tool cancellation, turn ceiling and Ollama protocol. A separate two-call fixture
passed (4.161s), checking distinct IDs and original execution order for identical
arguments. Identity/ownership and negative transcript tests passed (1.500s),
including changed result, failure flag, model, final text, call ID and large JSON
integer rejection. Targeted vet, formatting/source limits and diff checks passed.
These tests use controlled providers, not real-model accuracy evidence.

This checkpoint supplies RunAgent/RunAgentTask only. Hermes native_tools SDK/app
registration, broader approval/HTTP/CLI qualification and real-model comparisons
remain outstanding. Full repository validation and push are queued behind the
previous frozen branch's live gate; no deployment is claimed.

### DAR-132: Hermes tools through SDK, HTTP and CLI

Hermes native_tools registrations now use the common native agent lifecycle in
SDK/application routing, with source/runtime pins, local-model policy, tool-scope
identity and queue binding. The text-only adapter remains separate. Configured
Hermes registrations retain hermes_source_dir when constructed through the SDK.

Installed Hermes passed all eight SDK fixture modes (25.350s race driver): read,
approved create, deny, contract, root escape, automatic selection, queue and YAML
configuration. HTTP plain/streaming/contract/cancellation and durable operator
approve/deny/cancel qualification passed (23.285s); compiled CLI plain/JSON output
and admission rejection of unreviewable writes passed (7.327s). Shared constructor,
identity and config race checks passed (1.892/1.371s), along with targeted vet and
source/diff checks. Tests use controlled providers; they do not rank real models.
Full make check and push are queued behind the previous live frozen gate. No
service was deployed. OpenClaw native host tools, real-model comparative runs and
remaining remote-routing product/physical-host qualification remain outstanding.

### DAR-132: OpenClaw native host-tool embedding

Added OpenClaw 2026.9.7 RunAgent/RunAgentTask with a pinned private plugin,
explicit host-only tool catalogue and disabled native tool-search rewriting.
Original callback IDs authorize calls through the ordered loopback host bridge;
normalized native provider IDs never replace canonical journal identity. Bounded
plugin receipts are reconciled against canonical calls, exact JSON arguments,
results and failure flags. Native turn/tool/failure counts and final payload are
also checked against host evidence. Recoverable errors use details.status=error;
OpenClaw's overall ok flag alone never proves successful execution. No installed
package or production configuration was changed.

Installed OpenClaw passed ten native race fixture modes (61.608s driver): normal,
identical-argument distinct calls, recoverable failure, end-tool-use, denied tool,
wrong model, provider/tool cancellation, turn ceiling and Ollama. Negative receipt
and summary reconciliation plus identity/ownership tests passed (1.416s); targeted
vet, source formatting/size and diff checks passed. Direct answers with no tool
calls are accepted only with an empty receipt stream and canonical final answer.
These are controlled fixtures, not real-model comparative evidence.

This checkpoint exposes embedding only. OpenClaw native_tools SDK/application
registration and HTTP/CLI/approval qualification remain next. Full make check and
push are queued behind the preceding frozen branch's live validation; no
production deployment or completed DAR-132 claim.

### DAR-132: OpenClaw tools through SDK/application routing

Enabled explicit OpenClaw native_tools registrations through the shared native
agent lifecycle. Constructor identity and queued authority bind the actual host
tool catalogue and policy; unknown harness kinds still reject. The normal local
model, rooted tools, approval, redaction, response contract and resource controls
remain shared with Pi, OpenHands, Goose and Hermes. Documentation now describes
all five tool-mode adapters and OpenClaw's original-ID/receipt boundary.

Installed OpenClaw 2026.9.7 passed eight SDK modes (52.865s race driver): rooted
read, approved create, denied create, response contract, escape rejection,
automatic routing, queued idempotency and configured registration. HTTP plain/SSE,
contract/cancellation and durable operator approve/deny/cancel passed (46.700s).
Compiled CLI text/JSON and rejection of unreviewable writes passed (14.015s).
Constructor/config race checks passed (1.913/1.350s), plus targeted vet, source
formatting/size and diff checks. Controlled provider fixtures qualify execution
and attribution, not real-model comparative quality or completed DAR-132.

Full make check and normal push are queued behind the preceding live frozen
validation. Its application package passed in 2365.757s and CLI testing continues;
the running checkout remains untouched. No production deployment. Comparative
model/harness learning qualification and remaining remote-routing requirements
are still open.

### DAR-132 real-provider gateway compatibility — 2026-10-01

A separately recorded Pi/Devstral diagnostic captured Ollama 0.34.4 returning
`prompt_eval_cached_count: 0` on its terminal native tool response. The strict
native tool gateway rejected this documented metric before releasing any tool
proposal. Preserve both failed executions and zero quality feedback; they are
infrastructure evidence, not model-quality rejections. An intervening admission
was a zero-dispatch resource deferral, with no provider requests.

Accept the optional cached prompt metric only as a terminal integer within the
measured prompt total. Do not add it to token usage. A regression failed before
the fix; the captured synthetic file-read response now verifies offline with
705 input / 14 output tokens and the original tool arguments. Zero/nonzero cache,
invalid types, negative/oversized values, missing totals and premature metrics
are covered. Gateway race suite passed (18.946s), captured/metric regressions
passed (1.412s), targeted vet and source checks passed. Ollama's upstream
openai/openai_test.go TestToUsage confirms cached tokens are within prompt total.

The queued validation was stopped before it started; the preceding frozen gate
remains untouched. Queue the corrected commit for full make check before push.
Real-provider success and joint held-out accuracy qualification remain open;
no completed inference was replayed and no deployment occurred.

### DAR-132 native Goose streamed fragments — 2026-10-01

The first real Goose/Devstral case completed two provider turns and a canonical
file read, then failed native projection reconciliation. Its failed task remains
infrastructure evidence with zero quality feedback, despite the provider's final
text matching the expected answer. The serial qualification coordinator stopped.

Offline replay with installed Goose reproduced a coverage gap: native stream-json
emits adjacent text deltas with one message ID. Single-record fixture responses
had concealed it. Join only adjacent assistant records with matching IDs and
envelopes (native timestamps may tick); preserve every content fragment, then
validate the full result against the host transcript. Changed metadata, altered
text, extra message IDs and duplicate completion remain rejected. Repeated text
is retained rather than deduplicated, so canonical comparison detects duplicates.
Both text-only and native-tool projections accept the documented stream shape.

The offline native regression failed before correction. Captured synthetic native
stream/transcript fixtures and malformed-fragment checks now pass. Installed
Goose full race suite passed (46.553s), with new token-fragment native mode;
targeted vet, formatting/size and diff checks passed. No new model inference was
used for diagnosis. Full corrected-commit gate and push are queued after the
preceding frozen validation; no deployment or real-provider retry is claimed.


### DAR-133 fresh scoped remote observations — 2026-10-01

The opt-in remote info endpoint now probes only the authenticated peer's permitted
model/cloud catalogue before any provider discovery. The CLI uses normal privacy
transports and bounded inventory requests, shared per provider/locality within one
request, never cached across calls. Model states distinguish present, absent and
unknown; missing credentials or failures do not become positive availability.
Configured capabilities remain configuration claims, not weight/tool attestation.

Info also reports a timestamped normal-host-profiler RAM snapshot, with absent
values for unknown measurements. It grants no reservation or execution authority;
dispatch rechecks admission and the existing available field means dispatcher
health. Stale/future observations and inconsistent resource reports fail closed.
Inputs/outputs are copied so observers cannot mutate the configured catalogue.

Tests cover fresh lookup after model removal, per-request provider sharing,
missing credentials, provider failure, cancellation, scoped discovery through
actual mTLS, and stale/invalid observations. Full focused remote race suite with
native isolated SSH enabled passed (20.632s); CLI discovery race tests passed
(1.488s). No live service or SSH account changed. Full repository validation and
push are queued behind prior frozen gates. Physical two-host qualification,
native-harness capability attestations, pairing UI, automatic remote joint
selection and operational rate/retention policy remain open.

### DAR-133 — caller-owned remote task inventory

Added `remote.Client.Tasks`, `GET /v1/remote/tasks` and `nexus-remote tasks` with
request-ID pagination. The destination queries only the authenticated caller's
retained control-journal requests under the existing inspect scope, and projects
current lifecycle metadata without prompts, output text or configuration digests.
Unbound/lost-response reservations and temporarily unavailable backend status
remain explicitly unknown. Listing never dispatches or retries work. This is a
live ordered traversal; new keys before an earlier cursor require a fresh scan.

Focused tests verify exact caller separation, bounded 100-item pages, malformed
cursor rejection at both client and server, permission revocation, audit records,
cancellation visibility, unknown delivery and no replay. Native OpenSSH loopback
qualification now includes task inventory. Full remote/CLI race tests with native
SSH enabled passed (20.774s/1.367s), as did targeted vet, source formatting/size and
diff checks. Full repository validation and push are queued behind the preceding
remote-observation checkpoint; no full-gate pass is claimed for this change.
Physical two-host qualification, device discovery/pairing UI, automatic remote
accuracy-first selection and operational policy remain incomplete.

### DAR-133 — explicitly scoped remote external harness dispatch

Remote requests can now name a configured external harness registration and
explicit task difficulty. Both caller and destination peer registries require an
additional harness allowlist; existing model permissions do not grant external
harness access. The backend rejects a registration bound to another model and
passes the exact harness/difficulty into the ordinary durable SDK submission.
Optional JSON fields preserve old native request hashes. Automatic remote
selection remains unsupported rather than falling back or bypassing peer scope.

Scoped discovery exposes permitted registration metadata without executable,
source or credential paths. The remote host now opens the configured evidence
store and attaches it to SDK and dispatcher before serving; external registrations
require that evidence directory. The integration test initially caught missing
ledger attachment; this is fixed. Native requests use the supported 8192-token
fixture budget after the 4096-token native fixture was denied before execution.
No production admission constraint was weakened.

Installed Pi over actual isolated OpenSSH plus pinned mTLS and a local synthetic
provider passes durable intake, lost-response recovery, exact duplicate handling,
result/events with actual Pi/model revision/hard difficulty, evidence recording,
and queued/running cancellation. It is a protocol fixture, not real-model quality
or a physical two-host claim. Scope, registration/model mismatch, legacy digest,
invalid auto/difficulty and disclosure tests also pass. The complete remote/CLI
race suite with native Pi and SSH enabled passed (31.083s/1.725s); targeted vet,
source formatting/size and diff checks passed. Full repository check/push is
queued after the task-inventory checkpoint. Other four harnesses inherit the
shared SDK path but are not claimed remotely qualified by this Pi fixture.

### DAR-133 — five installed harnesses through native SSH

Extended the durable remote lifecycle fixture to operator-pinned Pi, OpenClaw,
Goose, OpenHands and Hermes registrations, each using an isolated SSH server,
mTLS, a synthetic local provider and disposable journals/evidence. Pi (9.98s),
OpenClaw (15.40s), Goose (9.83s) and Hermes (11.90s) passed the initial matrix.
OpenHands initially failed after launch: its SDK rejects an 8192-token context
below its required 16384. A fixture-only stderr overlay identified that precise
exception; production stderr handling was unchanged. The OpenHands adapter now
rejects smaller contexts before its admission callback/process launch, with a
regression test. The corrected OpenHands remote case passed (12.31s). Original
failure/diagnostic logs remain in reporting outputs.

All five qualified cases exercise committed-intake and queued-cancel response
loss, same-key recovery without duplicate execution, results/events and exact
actual harness/model revision/difficulty, evidence recording and running cancel.
These are protocol/lifecycle fixtures, not model quality or physical two-host
qualification. Host tools remain covered separately; this matrix is text-only.
The OpenHands race package passed (2.151s); targeted vet/source/diff checks passed.

Consolidated the three waiting remote validation supervisors before any began
running tests. Their prior phases/commits are preserved with superseded status.
One full check of this descendant branch will cover all remote changes after the
currently running e44dacf harness gate, followed by a normal branch push if clean
and successful. No active gate, inference coordinator, provider resident or live
service was stopped. Automatic remote accuracy-first selection, pairing UX,
physical two-host tests and operational policy remain open.

### DAR-133 — bounded per-peer remote request rates

Added destination-side fixed one-minute allowances per authenticated peer and
operation, with bounded defaults and explicit validated registry overrides.
Dispatch, info, inspect and cancellation use independent allowances; throttled
requests return 429/Retry-After without backend execution or journal reservation.
The Go client exposes ErrRateLimited and never retries automatically. Live trust
updates preserve consumed counts; revocation still authenticates first. Counter
storage is bounded by registered peers/operations, with removed-peer pruning.
Only the first throttled request per operation/window is audited to avoid journal
amplification. Existing global concurrency limits still apply; cancellation has
an independent rate budget, not a reserved execution lane.

Remote/CLI race tests passed (10.680s/cached), targeted vet, source formatting/size
and diff checks passed. Tests exercise concurrent exact allowances, expiry,
policy changes, peer isolation, no dispatch after throttling, cancellation,
bounded audit and revocation. The initial revocation assertion expected an HTTP
denial, but fresh connections are rejected during TLS; the test now checks
failure without mistaking throttling for revocation. No production permission
check was weakened. Native OpenSSH loopback plus the new limit tests passed (1.853s).

Counters reset on restart and are not durable billing quotas or deployment-wide
rate coordination. Retention, physical two-host validation, discovery/pairing UI
and automatic accuracy-first remote destination selection remain open. Full
repository validation and normal branch backup are queued before completion.

### DAR-133 — context-bound remote harness identity preview

Added `nexus-remote harness-identity` and the matching Go/HTTPS/SSH discovery
operation. It derives the exact effective native harness identity for a scoped
model/registration/context through the same constructor used by execution.
Client and server enforce model/harness/context scopes; destination rejects cloud
metadata outside peer scope and inconsistent registration/model identity. The
existing info permission, rate allowance and durable operation audit apply.
No task, reservation, provider connection, secret lookup or subprocess is created.

All five adapter previews passed context-isolation and constructor-identity tests
(1.629s race package). Fixtures deliberately use nonexistent executables, no
provider server and a secret lookup that fails if called. The first test fixture
incorrectly enabled native tools with an empty tool catalogue; corrected the
fixture to include the normal read tool, preserving production validation.
Remote/CLI native-SSH race suite passed (20.705s/1.611s); targeted vet and source
checks passed. Identity endpoint scope/no-dispatch tests also run through actual
isolated OpenSSH as well as HTTPS. This is same-host protocol qualification,
not physical two-host evidence.

Responses are configured identities, not installation/availability attestations
or authenticated quality scores. Cross-instance evidence provenance, durable
chosen destination and automatic ranking remain unimplemented. Full repository
validation and backup of this descendant checkpoint are queued behind the
active harness gate; no active gate or comparison input was edited.

### DAR-133 — expected harness identity through durable dispatch

Added optional expected_harness_identity to remote dispatch and the SDK request.
It is validated/copied during ordinary native admission and rechecked against the
actual effective configuration before native execution. Explicit model/harness
and context are required; native-without-harness and auto reject pins rather than
ignoring them. Remote request hashes bind the field while absent fields preserve
legacy encoding. SDK queue payloads retain it across durable dispatch. Submission
contract generation 7 fences prior queued interpretations; upgrade boundary is
documented and no live queue was changed.

Installed Pi durable queue qualification passed (16.619s race), including wrong
identity rejection before provider traffic, exact actual identity on completion,
duplicate handling, registration drift, and queued/running cancellation. Automatic
follow-on evaluation explicitly clears the prior explicit pin. All-five preview/
pin admission and queue-generation focused tests passed (3.128s). Remote/CLI
native-SSH race packages passed (20.934s/1.704s), targeted vet/source checks passed.
The remote installed-Pi SSH test now pins identity and compares canonical completed
provenance exactly, in addition to its lost-response and cancellation checks;
that installed-Pi SSH qualification passed (11.557s race package).
Full repository validation/normal backup remain queued behind the active harness
gate. Per-instance evidence provenance and durable automatic destination selection
remain the next integration work; this is not a completed cross-instance ranker.

### DAR-133 — durable caller destination bindings

Added private caller RouteStore, DispatchRecorded, CLI dispatch --routes and
route-binding inspection. Immutable records bind request ID to destination,
caller leaf-certificate fingerprint and exact task digest before dispatch.
Synced temporary files publish through atomic no-replace hard links, followed by
directory sync; store opening also syncs its existing parent. Exact retries can
reopen safely, while changed destination/task/caller, corrupt records and symlinks
fail closed. The actual TLS client certificate is checked against the saved pin,
including if credentials change after the initial read. No prompts or credentials
are stored. Filesystem failures prevent dispatch; there is no automatic cleanup,
rerouting, retry or overwrite. Rotation/reconciliation and retention boundaries
are documented; callers must preserve the same store for retries.

Concurrent competing choices, reopening, lost-response recovery, altered payload,
caller pin and unsafe-file tests passed (1.683s race). Full remote/CLI race tests
with installed Pi and native OpenSSH passed (31.864s/1.438s). The real SDK lifecycle
now records caller choices, reopens them after committed-intake socket loss and
recovers the same submission, checking exact pinned actual identity and queued/
running cancellation. Targeted vet, source and diff checks passed. These are
same-host fixtures, not physical two-host or power-loss filesystem qualification.
Full repository validation and backup are queued. Automatic ranking and trusted
cross-instance evidence remain separate unfinished requirements.

### DAR-133 remote outcome reconciliation

Added caller-side `RecordedOutcome` / `VerifiedOutcome.Record` and CLI `reconcile`.
Saved destination/caller/task bindings and exact harness identity are checked
against authenticated succeeded status, complete stable-head event pages,
submission/context/prompt/privacy and output. Receipts precede immutable execution
writes in destination/caller-separated ledgers. Completed output creates pending
evidence, never automatic quality credit or imported remote scores. This advances
the evidence prerequisite; bound reviews, cross-instance automatic ranking,
pairing UI and physical two-host qualification remain open. Native Pi SSH reconciliation and the remote/CLI race suites passed (31.910s /
1.807s), with focused caller-change rejection (1.491s), vet, source formatting
and diff checks. Full repository validation is still required before push.

### DAR-133 bound remote review integration

Added operator/evaluator-only `ReviewRecordedOutcome` and `nexus-remote review`.
Reviews bind both the destination/caller/request/event receipt and exact execution;
fresh authenticated canonical reads precede writes. Separate destination ledgers
retain expected-current-head revisions, identical retry behavior, withdrawals and
AI advisory classification. No remote write endpoint, evaluator inference or
imported score totals are introduced. CLI requires strict owner-private review
files. Revision/race/binding tests passed, including stale concurrent updates and
withdrawals. Native Pi/OpenSSH remote and CLI race packages passed 33.471s /
1.483s; vet, source formatting and diff checks passed. Full make check and push
remain queued behind the running preceding gate. Automatic evaluation scheduling, cross-instance ranking,
pairing/discovery UI and physical two-system qualification remain open.

### DAR-133 destination-specific accuracy ranking

Added `harness.SelectScoped` and `Client.RankRecordedCandidates`, preserving
ordinary eligibility/accuracy ordering while separating identical configurations
on different nodes. Ranking reads only caller-owned destination evidence, checks
paired scope and fresh exact configured identity, and returns chosen configuration,
samples and exclusions without dispatch. Missing evidence stays unknown; corrupt
existing ledgers fail closed. A read-only evidence opener cannot append or create
a database. Host-supplied capability/capacity/credential checks remain explicit
requirements, not inferred from raw free RAM. Discovery/admission orchestration,
persisted automatic dispatch and UI integration remain open. Focused isolation,
ordinary-score parity, exploration, read-only/WAL and remote binding tests passed;
native SSH-enabled race suites passed: harness 1.583s, remote 33.782s, CLI
1.705s. Vet, source formatting and diff checks passed. Combined full repository
validation and normal branch backup remain queued behind the live earlier gate.

### DAR-133 durable automatic remote dispatch

Added `AutomaticRequest`, immutable `AutomaticChoice` and `DispatchAutomatic`.
New requests rank then persist destination/caller/intent/exact identity and selected
score provenance before route binding and network dispatch. Retries reconstruct
the saved task without reranking; two concurrent node proposals share one winner.
Lost responses, changed candidates, admission errors and policy changes never
trigger alternate dispatch. Corrupt/manual/changed-intent/changed-caller bindings
fail closed. Deterministic two-endpoint race and recovery tests passed (1.865s);
installed Pi plus native SSH/SDK integration passed in the remote/CLI race suite
(34.281s / 1.628s). Pre-route-binding crash recovery passed (1.582s); vet, source
formatting and diff checks passed. Full repository validation/push remains queued. Host candidate admission
collection, evaluator scheduling, UI and physical two-host qualification remain.

### DAR-133 measured remote harness capacity

Added scoped `harness-capacity` CLI/HTTP/Go observations and same-dispatcher-service
capacity planning using context-scaled model memory plus fixed harness overhead.
Cloud harnesses still account for their local process. Two-second bounded planning
reads live reservations without allocating resources or running a provider.
Automatic ranking now requires the measured admit result; caller flags cannot
bypass wait/unknown capacity. Native SDK/OpenSSH tests use the same planner and
worker service and verify its running reservation is visible. Remote/CLI race
suite passed (34.887s / cached); context/overhead/cloud and inconsistency tests
passed (1.962s / 1.485s). Final SSH capacity/ranking tests passed 2.322s;
vet/source/diff passed. Combined full repository validation and push remain queued.
Capability/credential observation, evaluation scheduling, UI and physical two-host
qualification remain open.

### DAR-133 remote harness readiness

Added scoped `harness-readiness` CLI/HTTP/Go observations and same-service
executable-pin, credential-presence and model-inventory checks. Two-second
callback context and fifteen-second freshness apply. Negative observations cannot
be overridden by positive caller flags during automatic destination selection;
context/capabilities intersect and cost retains the larger estimate. No inference,
reservation or quality evidence is produced. Runtime dependency/version/tool
attestation remains an execution responsibility.

Remote/CLI race suites with native SSH and Pi passed (36.465s/1.682s), including
negative-readiness ranking tests. App prerequisite test passed (1.711s); its first
fixture omitted mandatory harness overhead and was corrected. Vet/source/diff
checks passed. An earlier broader app test process remains live; its binary
contains the pre-correction fixture and is not a passing validation claim.
Full repository gate and push will queue behind the running capacity revision.
Evaluation scheduling, pairing/discovery UI, physical two-host qualification and
production held-out model/harness comparisons remain open.

### DAR-133 discovery-driven automatic routing

Added a configuration-only paired catalogue and bounded candidate discovery.
Ineligible cloud/policy/budget combinations are excluded before readiness or
capacity probes; changed caller credentials/trust abort discovery. Candidate
collection measures prerequisites and capacity, while final ranking rechecks and
uses caller-owned destination evidence. CLI catalogue/candidates/rank/auto-dispatch
and offline automatic-choice operations expose the path. CLI exploration remains
explicitly unsupported; the existing Go evaluator API retains bounded policy.

Recovery checks the durable choice before discovery, preserving same-key replay
without fallback when metadata becomes unavailable. Native Pi/OpenSSH SDK tests
now use discovery for the first automatic dispatch. Remote/CLI race packages
passed (36.635s/1.777s); final policy-change/cloud/no-probe/CLI input tests passed
(2.729s/1.458s), with vet/source/diff checks. Full make check and push remain queued
behind running capacity validation. Pairing/discovery UI, background evaluation,
physical two-host and production held-out qualification remain open.

### DAR-133 automatic result reconciliation and review

Added original-request APIs and CLI commands for automatic status, cancellation,
verified output, reconciliation and bound content review. Both durable choice and
route binding must agree with the saved request; original caller identity is
retained. These paths never discover, dispatch, repair missing bindings or reroute.
Verified output is available in memory for evaluators; persistent evidence still
contains only hashes and attribution. Completion adds no quality vote, repeated
bound review counts once, and existing expected-head/advisory review rules apply.

Remote/CLI race packages passed (38.044s/1.483s), including installed Pi over real
isolated OpenSSH using the new automatic outcome/review APIs, changed-intent and
choice corruption rejection, credential rotation, cancellation, and no repeated
inference. Initial rotation test expected denial rather than the existing identity
conflict error; corrected assertion before the passing suite. Vet/source/diff
checks passed. Full make check/push remains queued behind running capacity work.
Background evaluation, UI, physical two-host and held-out production qualification
remain open; evaluator identity and truthful content grading are host duties.

### Submission version 7 branch/resume regression

The full 810648d repository gate exposed HTTP resume returning invalid_submission.
Reproduced independently: application envelopes had advanced to version 7 for
remote harness identity pins, while both durable branch/resume parsers still
accepted only versions 2–6. Extended those explicit allowlists to version 7;
historical readability, canonical request checks, source/privacy fences and the
application's exact current configuration fence remain intact. No live queue was
upgraded or resumed.

The failing authenticated API test now passes (4.253s package). New durable
admission matrix accepts branch/resume versions 2–7 and rejects versions 1/8
(3.161s). Four application branch/resume execution/restart/source-drift tests pass
(12.063s), with vet/source/diff checks. The older full check is still running and
its failure remains preserved. A corrected descendant full check must run before
push; targeted passes do not relabel the prior failure as a successful gate.

### DAR-133 remote commands in the release executable

Moved the remote CLI implementation/tests into internal/remotecli and wired
`nexus remote` through the normal CLI input/output and signal lifecycle. The
standalone nexus-remote command remains a thin compatibility entry point. Existing
release builds already package cmd/nexus and derive its exact dependency closure,
so remote support no longer depends on a separately built companion executable.
No remote listener starts implicitly; explicit trust/configuration remains required.

Shared CLI and main-entry integration race tests passed (1.427s/1.613s), including
private expected-digest trust replacement, validation, help and supplied stderr.
The first test fixture lacked a private parent directory; corrected its permissions
without weakening trust validation. All four release targets (macOS arm64/amd64,
Linux amd64/arm64) compiled with CGO disabled; native packaged remote help returned
success. Standalone compatibility help and all shared CLI tests also passed.
Vet/source/diff passed. Full repository validation/push remain queued. This is
build inclusion, not signed release publication, native service installation or
physical two-system qualification. OpenSSH is still an external SSH prerequisite.

### DAR-133 current remote review inspection

Added validated snapshot review-state copies and `nexus remote auto-review-state`.
The original route and completed canonical output are authenticated before reading
only that caller/destination's local ledger. Missing evidence is reported without
creating a store. Current head IDs support deliberate expected-head revisions;
inspection does not reserve the head or authorize an overwrite. Classification
separates pending/unverified/withdrawn/advisory/confirmed/non-quality evidence.
No output text, quality judgment, evaluator call or inference is produced.

Remote/harness/shared-CLI race packages passed (38.110s/1.923s/1.933s), including
installed Pi over native isolated SSH. Tests cover missing-store noncreation,
inspection-driven revision, stale-head conflict, immutable snapshot copies and
all classifications. Vet/source/diff passed. Full repository gate/push queued;
background evaluator scheduling, UI, physical second-host and production held-out
qualification remain outstanding.

### DAR-133 — local control-audit inspection (2026-10-01)

Added `nexus remote audit` and `remote.ReadAuditPage` for administrators to read
existing private control journals without SQL tooling, runtime startup or network
credentials. Read-only/query-only transactions return at most 100 bounded records
per page, with a fixed upper sequence for traversal during concurrent appends.
Missing stores remain missing. Instance identity, cursor, path/permission and
record checks fail closed. Replay reservations and all audit history are retained.
This is inspection, not automatic retention, tamper-proof export or peer access.

Focused race tests passed (remote 1.724s, shared CLI 1.933s), covering stable
pagination under new appends, repeatability, preserved request binding/conflict,
missing-store noncreation, unsafe paths, invalid cursors, identity mismatch and
oversized records. Full remote/shared-CLI race packages passed (14.353s/1.785s), and
vet/source/diff checks passed. Byte bounds also reject embedded-NUL oversized
SQLite text. Full repository validation and push remain queued
behind the existing gate. Physical second-host qualification, operational archive
retention, pairing UI and remote evaluator scheduling remain open.

### DAR-133 — explicit archive-bound control-audit retention (2026-10-01)

Added local administrator `audit-archive` and `audit-prune` operations. Export
captures a consistent oldest prefix of up to 10,000 entries into canonical private
JSON, syncs it and publishes without overwriting another archive. Prune requires
its exact hash and compares the entire current prefix before deleting audit rows
and appending an archive-hash marker in one transaction. Requests, submission
bindings, runtime evidence and learning ledgers remain untouched. Same-archive
retry recognizes a retained marker; a marker already archived by subsequent
maintenance yields a conflict. No maintenance was run on live data.

Remote/shared-CLI race suites passed (15.977s/1.782s); vet/source/diff passed.
Tests cover new events after export, retained replay identity/conflict, exact
archive retries, marker failure rollback, tamper/omission/hash/instance rejection,
unsafe archive paths, canceled operations, 10,000-entry batching, no overwrite,
missing-journal noncreation and CLI hash requirements. This provides explicit
retention with operator-managed archive backups, not scheduled deletion, SQLite
file compaction, cryptographic administrator attestation or replay-ID expiration.
Full make check and push remain queued behind the live earlier gate; physical
second-host qualification, pairing UI and background remote evaluation stay open.

### DAR-133 / DAR-132 — durable remote evaluator attempts (2026-10-01)

Added trusted embedding-host APIs `EvaluateRecordedOutcome` and
`EvaluateAutomaticOutcome` using the existing evaluator extension contract.
Canonical output is reauthenticated before evaluation; exact input/receipt,
evaluator descriptor, locality and timeout are durably bound before the sole
invocation. Concurrent/restarted calls never replay an uncertain evaluator.
Validated terminal results persist before ledger reconciliation, allowing a
later authorized call to repair feedback without invoking the evaluator again.
Private tasks reject nonlocal evaluators. Failures/abstentions never become passes;
accept/reject remains advisory AI evidence. Concurrent operator heads win.

Focused remote evaluation/retention race tests passed (5.952s), including explicit
policy conflicts, one-call/one-sample retries, concurrent admission, missing
terminal persistence, evaluator panic/failure/abstention, private-data rejection,
revocation between evaluation and feedback, and operator review races. The common
bounded private-file publication helper now serves archives and evaluator records;
retention regression tests remain included. Full remote/shared-CLI race packages
passed (18.570s/1.937s), and vet/source/diff passed. Main CLI evaluator configuration,
background scheduling, review UI and production evaluation qualification remain
open; no live task or evaluator inference was run. Full repository gate/push
remains serialized behind the current capacity validation.

### Release licensing regression — progress-file snapshot limit (2026-10-01)

The older full gate and a focused latest-source reproduction both failed
TestFreezeAndVerifyLicenseEvidenceFromCleanCommit. Temporary stage diagnostics
located the rejection in immutable source snapshotting: progress.md had grown to
1,066,362 bytes, exceeding the unchanged 1 MiB per-blob capture bound. No dependency
license, trust requirement or release limit was relaxed. Removed the temporary
diagnostics and split the original progress file into bounded historical parts;
verified their ordered concatenation is byte-for-byte identical to the original.
The main progress file retains recent checkpoints and links the preserved history.
Clean-commit license freeze/verification is being revalidated on this correction.

### DAR-132 / DAR-133 — configured remote content evaluator CLI

Added explicit `nexus remote evaluate` and `auto-evaluate` commands to connect
verified remote output and durable evaluator admissions to configured providers.
The original task/automatic request and saved route remain authoritative; no
original inference or discovery is replayed. Required reviewer/config/cost flags
bind evaluator policy, private tasks prohibit cloud evaluators, and local review
uses shared auxiliary resource reservations with provider cleanup before release.
Known secrets are redacted, tools are absent, and review has a one-minute/4096-token
bound. Estimated cost checks do not claim measured billing guarantees. Valid
advisory results reconcile through existing current-head protections, and CLI
status remains visible if reconciliation fails after an admitted attempt.

Verification: provider-backed remote integration called twice produced one
reviewer HTTP call, one original dispatch and one advisory sample with zero
confirmed samples. Full remote and shared CLI race suites passed (18.263s and
1.702s); configured evaluator admission/redaction/reservation race tests passed
(1.576s). Targeted vet, source format/size and diff checks passed. Invalid CLI
input tests cover unknown/trailing/oversized JSON and missing/nonfinite policy
values without creating route/evidence state. Integration uses synthetic local
provider output, not real-model grading accuracy or physical two-host validation.
Full repository gate/push is pending behind the active earlier validation job.
Background review scheduling, review UI, physical two-system qualification and
production accuracy comparison remain incomplete. No running service changed.

### DAR-132 / DAR-133 — shipped evaluator CLI process qualification

Added a test building the actual `cmd/nexus` entry point and launching separate
CLI processes against a real loopback mTLS remote server, private saved route /
trust / credential files, a YAML evaluator config and a synthetic Ollama reviewer.
Both `remote evaluate` and `remote auto-evaluate` return completed/applied status
on the initial invocation and on a new-process retry, with only one evaluator
request per receipt. The tests independently inspect advisory-only learning and
original dispatch counts. A changed automatic prompt is rejected without another
provider request or dispatch. This closes the prior main-CLI integration gap;
it does not qualify real evaluator accuracy or a physical second system.

The initial automatic fixture reused the already-reviewed canonical execution
from the direct test and correctly encountered a current-head conflict before
reviewer dispatch. The final test uses a fresh destination fixture to exercise
both independent CLI paths without weakening the execution/head invariant.
Focused race qualification passed (3.073s package), as did targeted vet, source
format/size and diff checks. Full make check and conditional normal push remain
queued behind the running earlier gate; no deployed service was changed.

### DAR-133 — explicit local peer membership operations

Added `nexus remote peers`, `pair` and `revoke`, backed by `TrustFile.Pair` and
`Revoke`. Operators can inspect registry plus canonical digest, add one verified
and explicitly scoped peer, or remove one peer without reconstructing unrelated
entries. Existing atomic replacement/current-digest checks remain authoritative;
existing IDs, pin collisions, stale writers and missing removals fail closed.
Pairing is offline administrator registration after trusted identity exchange,
not automatic discovery, certificate issuance, or a pairing UI. Credential
rotation/scope updates still use explicit whole-registry replacement. Revocation
blocks future requests without retroactively canceling admitted work.

The CLI shares strict bounded JSON decoding for pair and replace-trust; unknown
fields no longer disappear silently during whole-registry decoding. No remote
membership write endpoint or live-machine trust change was introduced.
Tests cover preserved scopes, failed-update preservation, concurrent writers,
strict CLI inputs and live mTLS revocation. The initial revocation fixture lacked
the private parent-directory permissions required by atomic replacement; fixed
fixture permissions without changing production policy. Full remote/CLI race
suites passed (20.464s / 2.006s), targeted vet, source format/size and diff checks
passed. Full repository validation and push remain queued. Discovery/pairing UI,
physical two-system qualification and other recorded DAR-133 gaps remain open.

### DAR-132 / DAR-133 — bounded remote completion/review watcher

Added `Client.WatchRecordedEvaluation` plus `nexus remote watch-evaluate` and
`auto-watch-evaluate`. A host or supervised process can wait for an explicitly
selected saved request, checking fresh authentication and immutable route intent,
then automatically review successful canonical output through the durable
one-attempt protocol. CLI polling is 15 seconds with an explicit positive total
wait/review deadline capped at 24 hours. Failed/canceled tasks return distinct
ungraded statuses; unknown state, identity change, revocation or transport errors
stop observation. No discovery, task retry/cancellation, missing-result reclaim
or automatic evaluator retry is introduced. Restarts preserve replay protection
only with the same request, routes, evidence root and evaluator policy.

Race tests exercise queued-to-running-to-success, repeated watcher calls with
one evaluator invocation and one original dispatch, failed/canceled/unknown
states, changed intent, revoked trust and deadline exhaustion with no quality
writes. Actual main CLI process tests also cover both watch command spellings
reconciling prior durable results without provider replay. Full remote/CLI race
suites passed (22.989s / 1.971s); targeted vet, source format/size and diff passed.
Full repository check and conditional push are queued. This is per-request
supervised review, not whole-fleet automatic enrollment, service installation or
review UI; those and physical two-host/real-model qualification remain open.

### DAR-133 — native SSH review watcher and shipped CLI qualification

Extended the shipped evaluator CLI subprocess test with opt-in actual OpenSSH
transport (`NEXUS_REMOTE_EVALUATION_SSH=1`). Both direct and automatic evaluation
and watch commands now run through isolated sshd plus pinned mTLS; repeat CLI
processes reconcile the same advisory result without new evaluator or original
inference calls. Added a native SSH watcher test covering queued/running/success,
restart reconciliation, wrong host-key rejection with zero remote polls (despite
a directly reachable HTTPS endpoint), and NexusRouter revocation through SSH.
Transport failures write no review evidence. Disposable keys/listener only;
system SSH service and live routing configuration remain untouched.

Native qualification passed with `NEXUS_REMOTE_SSH_NATIVE=1` and
`NEXUS_REMOTE_EVALUATION_SSH=1`: watcher 2.95s, main CLI 3.99s, race package 8.540s.
Targeted vet, source format/size and diff checks passed. This qualifies actual
SSH lifecycle on one Mac with synthetic evaluator output, not physical two-host,
network partition, cross-platform or model-quality behavior. Full repository
gate/normal push remain queued with the preceding implementation checkpoints.

### DAR-132 / DAR-133 — combined remote dispatch and review workflow

Added `nexus remote dispatch-evaluate` and `auto-dispatch-evaluate` so submitting
a request can enroll its successful output for bounded automatic content review
without a second CLI command. Reviewer configuration/privacy/declared-cost policy
is checked before original dispatch; actual evaluator resources/credentials are
admitted only after canonical completion. Automatic routing uses the existing
accuracy-first discovery/default policy with exploration disabled. The original
request key, route/choice and durable evaluation attempt remain authoritative on
restart; no alternate destination or second evaluator invocation is introduced.
Output separates dispatch, optional saved choice and evaluation, preserving a
useful phase even if review fails after successful submission. Failed/canceled
original tasks remain ungraded and observer exit does not cancel them.

Extended actual cmd/nexus subprocess qualification to begin with a fresh direct
request and a freshly discovered automatic route, then repeat combined commands
and standalone review/watch commands. Original dispatch/evaluator counts remain
one per new request; bad reviewer policy fails before dispatch; changed automatic
intent is rejected. Native SSH-enabled full remote/CLI race suites passed
(40.826s / 1.766s); targeted vet, source format/size and diff checks passed.
Synthetic provider/loopback evidence does not establish real-model accuracy or
physical two-host behavior. Full repository gate/push queued. Global enrollment
of other clients' tasks, installed background service and review UI remain open.

### DAR-132 / DAR-133 — reject unusable review storage before dispatch

A shipped-CLI regression demonstrated that direct dispatch-evaluate accepted an
absolute but publicly accessible evidence root, submitted original work, and only
then failed review persistence (backend submits rose from fixture baseline 1 to
2, reviewer calls stayed 0). Added a common storage preflight before either
direct or automatic submission. It reuses the strict private-root checks and
verifies synced temporary-file creation/removal without generating receipts,
evaluation attempts or quality votes. Existing post-completion checks remain;
preflight does not promise immunity to later capacity/permission/I/O changes.

The same CLI regression now passes with zero extra dispatch/evaluator calls.
Focused race tests also cover private-root reuse, no residual records, public
mode, regular-file and symlink roots, relative paths and missing parents.
Race package passed 4.211s; targeted vet, source formatting/size and diff passed.
Original failure is retained in this note; no production inference was involved.
Full repository validation and conditional push remain queued. This fixes an
admission-order defect, without changing evidence ownership or grading policy.


### DAR-133 — authenticated browser membership (2026-10-01)

Added opt-in `web_ui.remote_trust_file` and a Settings membership panel for
configured HTTPS/SSH peers. Existing browser session/CSRF and strict JSON guards
protect pair/revoke, with explicit identity verification and expected-current
registry digests. The configured path is fixed at daemon startup; browser input
cannot choose it. Existing private registry required; no discovery grants,
credential creation, network probes or service deployment. Conflicts/uncertain
writes clear actionable stale UI state until refresh. Revocation preserves
unrelated peers and does not cancel already admitted work.

Verification: complete internal/webuiapp, internal/config and webui race packages
passed (4.360s / 4.486s / 9.495s), including real private-file CAS, rejected
unauthorized/CSRF/foreign-origin/unverified/duplicate-field inputs, missing/public
registry denial, SSH preservation and browser no-replay recovery behavior.
Updated reviewed embedded-asset digest; resource/CSP/storage restrictions still
pass. Initial new GET fixtures incorrectly carried empty bodies and were fixed
to use the existing strict browserGET helper. Targeted vet and source gate passed.
Full repository validation/push will follow the active preceding check; no full
pass or live deployment is claimed. UI currently accepts a complete peer object;
guided discovery/onboarding, live capabilities/tasks, separate-machine and
cross-platform native qualification remain open.

The preceding 810648d full gate finished with the known branch/resume and license
snapshot failures plus two SDK branch/resume cases with the same version fence.
Both exact SDK failures passed on this descendant with race detection/count=1
(6.903s); existing version-seven correction suffices. The preceding gate remains
failed, not relabeled. Its replacement 3d1a065 full gate is freshly live and is
not interrupted by this UI work.

### DAR-133 — explicit browser remote inspection (2026-10-01)

Added opt-in fixed remote_client certificate/key/CA paths alongside the existing
trust registry. Settings can explicitly inspect each HTTPS/SSH peer's live
capabilities/resources or caller-owned task pages through the normal remote
client. No automatic network probes, task dispatch, cancellation or retry.
Session/CSRF, closed bounded requests, ten-second context, operation slots,
transport pinning/scopes and fresh revocation remain enforced. The configured
certificate is the caller shared by authorized browser operators; no per-session
remote identity is implied. Results remain advisory and are cleared on failure.

Verification: webuiapp race package passed 4.162s, config 4.796s, webui 9.142s.
Includes an actual browser-handler -> remote.Client -> mutual-TLS server fixture
for capability/task reads and revocation before further contact. Initial fixture
omitted required X-Nexus-Instance response header; client correctly denied it,
fixture corrected without weakening validation. Browser behavior tests prove no
implicit network calls, exact pagination cursor, restart traversal on refresh,
no retry and stale-result clearing. Authority tests reject missing CSRF,
foreign-origin, unsupported operations and browser-supplied endpoints; disabled
configuration cannot probe. Targeted vet/source/diff passed. Reviewed embedded
asset digest updated; full check/push queued after the running preceding gate.
No live credentials/service configured. Guided discovery/onboarding, browser
remote task controls, physical two-host and cross-platform qualification remain
incomplete, as does real-model remote accuracy qualification.

### DAR-133 — browser remote task controls (2026-10-01)

Added separately opt-in remote_task_controls, requiring existing remote client
credentials. Each inspected task page can load current status/successful output
and request cancellation only after current active submission inspection and
explicit user confirmation. Browser BFF re-reads original request, checks expected
submission ID and active state, and calls cancellation once. Same session/CSRF,
fixed credentials, bounded input/context, separate control slots, fresh peer
scope/revocation and destination ownership remain authoritative. No task dispatch,
automatic retry or inferred cancellation success. Uncertain response clears the
cancel capability until explicit status reload; terminal tasks cannot be canceled
from this UI. Status is manual rather than event streaming.

Verification: webuiapp race package passed 4.180s; config 4.555s; webui 9.236s.
Tests cover authority/invalid IDs, changed submission/terminal rejection,
projection without configuration digest, explicit-only control, uncertain-response
no replay, and completed result text. Real mutual-TLS browser-client fixture
initially denied cancellation because the peer had only info/inspect scope.
Preserved that rejection as a regression, then explicitly added cancel scope to
verify one authorized call and fresh revocation preventing further calls. Reviewed embedded assets retain
CSP/resource restrictions. Full repository check/push will follow the unchanged
running gate; no live deployment. Guided onboarding, browser dispatch/event
streaming, physical two-host/cross-platform and real-model qualification remain.

### DAR-133 — guided HTTPS/SSH pairing (2026-10-01)

Replaced JSON-only peer entry with grouped identity, transport, scope, privacy,
context/cost and optional request-limit fields. Exact configuration preview
updates on edit. Verification clears when any field changes and after an
uncertain/conflicting write. Defaults grant info only, no model/harness access
and no private/public-network/cloud permissions. SSH and custom-limit fields
are included only when explicitly selected; fingerprints normalize to the
existing canonical lowercase format. No discovery, connection, credential read
or trust-on-first-use occurs while filling the form. Server peer validation and
existing expected-digest/session/CSRF guards remain unchanged.

Verification: full webui race package passed 9.461s; webuiapp race package passed
4.196s. Focused guided form/consent/browser tests passed; a Node-to-Go contract
test generates HTTPS and SSH peers with the actual form builder and validates
both with remote.Peer.Validate. Covers explicit scopes, optional-field exclusion,
duplicate IDs/fingerprints, invalid ports/numerics, verification reset and
uncertain-save no replay. New module included in reviewed asset digest and
resource/CSP guard lists. An example URL placeholder triggered the existing
literal external-resource guard and was replaced with descriptive text; guard
unchanged. Targeted vet/source/diff passed. Combined full check and normal push
remain queued behind the live preceding gate. No live trust/service edits.
Unpaired discovery, physical two-host onboarding and other remote qualification
requirements remain open.


## 2026-10-01 — DAR-133 inline remote confirmations

Replaced browser-native confirmation dialogs for cancellation and peer revocation with accessible inline groups naming the request/peer and effect. Opening/dismissing makes no request; status/membership refresh invalidates confirmation, busy guards prevent duplicate submissions, and uncertain cancellation still requires status reload. Existing backend authentication, CSRF, scopes, expected-submission and registry-digest checks are unchanged.

Web UI race suite passed (9.755s), targeted vet/source/diff checks passed after explicitly updating the reviewed embedded asset digest. Behavior tests cover dismissal, stale confirmations, duplicate clicks and uncertain responses. A real in-app browser exercised production assets against a disposable synthetic HTTP API: exactly one cancel despite a simulated applied-but-503 response, status recovery showing cancellation requested, and one explicitly confirmed revocation. Reporting evidence: outputs/remote-settings-inline-qa. This closes the prior native-dialog browser-check obstruction; it is not live deployment, backend security qualification or physical two-system testing. Full repository validation remains required before push.


## 2026-10-01 — DAR-133 browser lifecycle progress

Added authenticated, CSRF-protected remote-task-events BFF and bounded browser
progress pagination for task IDs from current submission status. Each page
rechecks task ownership and validates the full remote EventPage before emitting
only lifecycle kind/time/sequence. Raw event payloads remain excluded. Uses the
existing inspect permission and HTTPS/SSH client; no new live configuration.

Focused UI and BFF race suites passed (9.753s/4.287s), including actual pinned
mTLS client calls and fresh revocation. Initial fixture used an invalid config
hash and was correctly rejected; corrected fixture preserves strict validation.
Node behavior tests cover pagination, malformed sequences, no duplicate loads,
stale clearing and no retry. Real in-app browser traversed two synthetic progress
pages using production assets (reporting outputs/remote-events-browser-qa); this
is UI fixture evidence, not physical remote-system qualification. Reviewed asset
digest updated after the display-label correction. Full repository check and
normal backup remain queued requirements. Browser dispatch, continuous streaming,
unpaired discovery and physical two-host qualification remain incomplete.


## 2026-10-01 — DAR-133 opt-in browser dispatch

Added remote_dispatch_directory configuration and RecordedRemoteDispatcher wiring,
with session/CSRF-protected bounded dispatch BFF. Exact destination/certificate/
task digest persists in the private RouteStore before network dispatch. UI
requires explicit model selection, request review and send; only opaque peer/key
recovery references enter the URL before sending. No automatic retry or prompt
persistence. The initial session-storage approach was rejected by the existing
shell guard and replaced; the guard remains unchanged.

Actual mTLS BFF fixture covers persisted binding, changed-task conflict and
revocation with zero additional dispatch on rejection. UI tests cover review
invalidation, single send, failed recovery-link persistence, reload without
resending, and queued status with no task IDs. Browser testing exposed membership
unlock incorrectly enabling independently disabled task buttons; fixed by
restoring only buttons locked by the membership operation, with regression test.
Real IAB test with synthetic HTTP fixture confirms recovery URL, same request ID
after reload and status recovery, with one dispatch for the final test identity.
Evidence: reporting outputs/remote-dispatch-browser-qa. Initial storage experiment
remains separately present in its call log, not relabeled as final behavior.

Focused webui/webuiapp/config race suites and vet/source/diff checks pass; full
repository validation and push remain pending. No live daemon, SSH account or
trust changes. This exposes explicit routing only; automated accuracy selection
in the browser, continuous streaming, discovery and physical two-host
qualification remain incomplete.


## 2026-10-01 — production recovery-link boundary correction

Production-handler audit found the prior synthetic browser fixture accepted
Settings query parameters that the real shell rejects. Remote dispatch recovery
now uses only URL fragments, retaining the unchanged query-string restriction.
The fragment contains peer/request references, not prompts or authority.
Added a real HTTP client/server test with authenticated production Handler: the
fragment URL loads the shell without dispatch; the former query URL stays 400.
The Node workflow verifies a query-free fragment before sending and reload
recovery without another dispatch. This corrects a deployment gap not covered by
the earlier synthetic UI fixture; prior browser evidence alone was insufficient
to prove production recovery. Reviewed asset digest updated; full combined gate
remains required before push.

## 2026-10-01 — saved remote request status without prompt persistence

Added read-only `Client.InspectRecorded` and `nexus remote recorded-status`.
The existing immutable route binding supplies destination and caller certificate;
current peer authorization and transport checks remain in force. No original
prompt, candidate discovery, inference, repair, or directory creation is needed.
This supports recovery of explicit and automatic selections without persisting
prompts in browser state; automatic browser integration remains unfinished.

Real mTLS package and CLI fixtures cover saved destination, unchanged record,
no stdin, original caller pin, live revocation, forbidden destination override,
and uncertain intake with no repair or extra dispatch. The initial revocation
fixture failed because its parent directory was not private; corrected the
fixture, preserving the production security check. Full repository gate and
normal push remain pending; no deployment or physical second-host claim.

## 2026-10-01 — opt-in automatic remote browser API

Connected the production discovered accuracy-first remote selector to a bounded
CSRF/session-protected browser API, with separate private evidence-directory
opt-in and startup/per-dispatch storage preflight. Request fields describe only
task requirements; destination, scores, exploration and server paths cannot be
provided by the browser. Original durable choice/binding and caller identity
remain authoritative. Added prompt-free recorded status projection for recovery.

Authority/invalid-input/uncertainty tests cover no unauthorized dispatch or
automatic retry, metadata redaction, exact task classification and no exploration.
Actual mTLS BFF fixture verifies saved-destination status and fresh revocation.
Configuration tests reject absent dispatch authority, disabled UI and unsafe
paths. These checks do not prove full automatic browser behavior: Settings form,
recovery UI and outcome review integration remain unfinished. Full repository
gate/push and physical two-host qualification remain pending.

## 2026-10-01 — Settings automatic remote selection and recovery

Added an opt-in automatic model/harness request form using the production browser
API. Exact requirements are reviewed before one send; field edits invalidate the
review. Request ID is saved in a URL fragment before dispatch, with no prompt or
credential persistence. Reload offers read-only destination lookup and existing
status/result/progress/cancel controls, never candidate reselection or replay.
Uncertain responses remain explicitly uncertain. Independent new work replaces
the recovery link and is labeled separately from retries.

Behavior tests cover stale review, duplicate clicks, failed recovery-link writes,
reload, prompt-free status and opt-in rendering. Real production HTTP fixture
accepts the automatic fragment without any dispatch or status call. Real IAB
verification using production assets with synthetic responses observed exactly
one dispatch (503), reload, one recorded-status lookup, then one task status
lookup. Screenshot/call evidence: reporting outputs/remote-automatic-browser-qa.
This is UI evidence, not physical-host, inference-quality or end-to-end selector
qualification. Browser quality-review integration and remaining remote product
gaps are still open. No daemon configuration or live inference changed.

## 2026-10-01 — production browser automatic dispatch integration

Added a fixture joining the actual authenticated browser handler,
RecordedRemoteAutomatic adapter, remote discovery/ranking, private route/choice
store and remote.Server through mutual TLS. Only the execution backend and its
capability/capacity observations are synthetic. After remote intake commits,
the fixture drops the TLS connection before the dispatch response. Browser API
returns uncertainty; recorded-status recovers the original destination. Exact-key
resubmission remains one backend creation and does not rediscover after catalogue
availability changes. Changed intent and fresh revocation fail without extra
dispatch. Actual received identity, task difficulty and prompt are checked.

Focused race integration, targeted vet and source/diff checks pass. This closes
a protocol-integration gap in prior synthetic browser tests; it does not prove
model quality, ranking among multiple candidates, installed-harness execution,
physical two-system behavior or browser review completion. Combined full gate
and push remain pending. No live service or inference was used.

## 2026-10-01 — opt-in browser remote advisory review API

Added explicit reviewer-model/cost configuration and session/CSRF-protected
evaluate/status API for completed automatic requests. Resolve original intent
before reviewer policy; use the daemon's configured evaluator/shared resource
coordinator and existing durable no-replay evaluation receipts. Authenticated
actual output provenance and private/local policy remain enforced by the remote
evaluator. Browser verdicts, reviewer overrides and arbitrary receipt imports
are not accepted. Evaluation responses do not project a possibly superseded
review; separate read-only status shows current ledger classification/head.

BFF/config race suites passed, as did targeted CLI/BFF/config vet and source/diff
checks. Tests cover unauthorized and malformed requests, no callback before
valid original binding, disabled configuration, explicit cost, uncertainty
without retry, metadata projection and advisory automated-AI current-head status.
These are interface/policy tests, not completed browser-to-provider qualification.
Settings review form, combined background supervision, full repository gate and
physical-host qualification remain pending. No live evaluator invoked.

## 2026-10-01 — Settings completed-output AI review controls

Added separate review-enabled membership flag and completed-only review form.
Original request requirements survive in page memory after dispatch, never
browser storage; reload requires re-entry and the backend checks exact intent.
Confirmation is invalidated by edits. One evaluation per form is followed by
read-only current-head status; uncertainty and an existing head disable another
evaluation. AI/advisory classification is shown explicitly. Backend durable
receipts remain responsible for cross-session replay protection.

Node tests cover no implicit evaluation, stale confirmations, double clicks,
uncertain response, original requirements, missing reload inputs, existing head
and succeeded-only rendering. Webui/BFF race suites, targeted vet and source/diff
checks pass. Real IAB with synthetic endpoints observed one task dispatch and one
evaluation request with identical original requirements, lost review response,
read-only advisory status and reload with no automatic replay. Visual inspection
found cramped field labels; added scoped grid spacing and verified final layout.
Evidence: reporting outputs/remote-review-browser-qa. This is UI qualification,
not live-provider evaluation or physical-host qualification. Background review
supervision and remaining DAR-133 product gaps remain open. Full gate/push pending.

## 2026-10-01 — browser remote review through canonical learning

Extended the production mTLS/discovery/dispatch recovery fixture through runtime
completion events, the browser review API, durable evaluator attempts and scoped
ranking. An accepted AI review contributes one advisory sample; duplicate calls
and a discarded response do not re-evaluate or increase weight. A failed evaluator
remains unscored and is not retried. Changed original intent is rejected before
reviewer policy. Current-head status and ranking retain a later hash-bound
expected-head deterministic correction despite replay of the older evaluation.
No review path redispatches inference or repeats discovery; metadata omits raw
requirements, output and evaluator diagnostics.

Focused integration and complete BFF race tests plus targeted vet/source checks
are recorded with this checkpoint. Initial expanded fixture exceeded the real
bootstrap rate limit by authenticating every request; reused one authenticated
browser session, preserving the production limit. Execution and evaluator output
are synthetic; this is boundary/provenance/learning qualification, not real model
quality or physical second-host evidence. Full gate/push remains queued behind
the unchanged Settings gate. Earlier 3d1a065 full gate passed and was pushed.

## 2026-10-01 — opt-in live remote lifecycle progress

Added Follow progress to the Settings task lifecycle view. It reads new events
through the existing authenticated, scoped HTTPS/SSH API every five seconds,
with one request in flight, one displayed page and a 30-minute following limit.
It drains terminal pages before stopping. Stop, hidden/collapsed/removed views,
failed reads, malformed pages and regressing heads stop following; no automatic
failure retry or task dispatch/cancellation is introduced. Responses arriving
after Stop cannot resume polling or overwrite its status. Last-loaded task state
is labelled separately from newly observed lifecycle state; results remain an
explicit status read.

Behavior tests cover unchanged heads, terminal backlog, failed/revoked reads,
head regression, manual refresh, overlap, late-response suppression, explicit
resume and visibility/time bounds. Real IAB with synthetic endpoints traversed
started/heartbeat/completed automatically and stopped; updated wording following
visual inspection. Evidence is in reporting outputs/remote-progress-follow-browser-qa.
This is browser/read-flow qualification, not physical-host or push-stream evidence.
Reviewed asset digest and targeted tests are recorded with the checkpoint;
full repository validation/push remains queued behind the active Settings gate.

## 2026-10-01 — persistent remote review queue and worker CLI

Added explicit enqueue-review/enqueue-auto-review, run-review-jobs and read-only
review-job-status. Private queue stores original requirements, exact bound route,
reviewer provenance, storage scope and absolute deadline. Worker passes serialize
with an OS lock, poll pending remote status and reuse durable one-attempt review
orchestration. Failed/uncertain evaluation and access/policy failures are terminal
attention records. Shutdown leaves pending jobs recoverable; recovered completed
evaluator results reconcile without repeating inference. No inference dispatch,
automatic enrollment, live service or configuration changes.

Tests cover reopen, queued-to-completed progression, discarded terminal queue
receipt, one advisory sample, changed intent/deadline/policy/storage, failed
review, revocation, expiry, shutdown during evaluation, private storage and real
process lock release after SIGKILL. CLI invalid-input checks are inert. Execution
and evaluator content remain synthetic; automatic daemon/browser enrollment and
physical-host qualification are not claimed. Full repository gate/push is queued
behind the unchanged Settings check after focused qualification.

## 2026-10-01 — automatic dispatch persists review intent first

Added auto-dispatch-review-job and DispatchQueuedAutomaticReview. They persist
original automatic requirements, caller identity, storage scope, reviewer policy
and absolute deadline before discovery or submission, under the review-worker
lock. Workers resolve the original choice without discovery or dispatch. Missing
choice stays pending to expiry; conflicting intent, caller or policy cannot
silently select new work. Terminal supervision cannot authorize another combined
dispatch. Lost dispatch responses preserve the review job and use read-only
canonical completion for later evaluation.

Integration fixture cuts the TLS response after committed dispatch and proves
one evaluator invocation, no repeat selection or submission, and intent on disk
before discovery while the worker is fenced. Unbound intent remains non-executing
after peer availability returns; unsafe queue storage stops dispatch. These are
synthetic output/evaluator fixtures through production mTLS/protocol/storage,
not physical-host qualification. Browser/daemon enrollment remains next; the
explicit combined CLI and existing queue worker form the current usable workflow.
Full repository gate/push remains queued after the active Settings gate.

## 2026-10-01 — remote review supervision lifecycle

Added cancellation-aware RunReviewJobs for embedding hosts: immediate pass,
fifteen-second interval, retry only explicitly identified worker-lock contention.
Storage/integrity failures stop supervision instead of silently retrying. Queue
receipts and evaluator admission still prevent repeated evaluation; the worker
never dispatches tasks. Callers must cancel and join before closing dependencies.

Remote/CLI race suites passed (26.732s / 2.080s), targeted vet and source checks
passed. New tests cover lock contention followed by malformed storage, prompt
shutdown and reopened supervision after interrupted receipt publication using
one evaluator invocation. Synthetic fixtures, not deployed daemon or physical
host evidence. Daemon config/startup/health and browser enrollment remain open.
Full repository validation and normal branch backup are queued separately.

## 2026-10-01 — daemon-owned remote review worker

Added optional web_ui.remote_review.queue_directory, validated as a separate
absolute path under the existing explicit reviewer/evidence/client configuration.
Daemon startup prepares the private queue and owns RunReviewJobs after dispatcher
startup. Shutdown cancels and joins it before closing shared resource/storage
dependencies. Health/readiness reflect unexpected worker exit or queue errors,
without disclosing private diagnostics. Disabled configuration starts no worker.
Individual review verdicts remain in durable receipts/current heads.

Tests cover configuration rejection, disabled/manual compatibility, successful
worker lifecycle, cancellation joining, unexpected nil/error exits and real
malformed queue failure propagating into health. Focused CLI/config/health race
tests passed; targeted vet, source formatting/size and diff checks passed. This
is daemon integration source plus lifecycle tests, not live deployment or an
end-to-end installed-service qualification. Browser automatic enrollment remains
next. Full repository validation and normal branch backup remain queued.

## 2026-10-01 — browser dispatch enrolls background content review

An explicitly configured review queue plus bounded wait now enrolls browser
automatic requests before discovery/submission. Original intent, caller, reviewer
policy and absolute deadline remain immutable; exact retries reuse the saved
deadline, while conflicting or expired enrollment rejects rather than extending
work. Browser fields cannot override reviewer/storage/wait. The membership
projection exposes only an enabled flag; the form discloses private retention
and one advisory AI review before sending. No prompt browser storage added.

Production authenticated remote integration covers committed dispatch with a
lost response, saved intent/deadline, same-key recovery without rediscovery or
duplicate execution, then one queued review with canonical completion. Execution
and evaluator are synthetic. Browser behavior verifies visible disclosure and
no implicit sends. Reviewed embedded asset digest updated; the initial digest
guard failure was expected and not weakened. Physical-host/live-model and
installed-service qualification remain open. No live daemon configuration changed.

Verification: complete web UI/backend/config race suites passed (10.169s /
5.722s / cached); final membership and automatic routing tests passed (2.488s).
Targeted vet, source formatting/size and diff checks passed. Full repository
validation and normal branch backup remain queued behind the active gate.

## 2026-10-01 — recoverable browser review-job visibility

Added explicit Check background review for saved automatic requests. A reload
needs only the request ID. New protected backend read validates saved queue
scope/original choice and fresh authenticated ownership before projecting status
and applied flag. No evaluator, dispatch, repair, raw prompt/output/path or job
hash projection. Missing/unbound/revoked requests remain unavailable; completed
receipts are explicitly distinguished from current quality verdicts.

Production-mTLS integration covers missing, pending, completed and revoked job
reads alongside one evaluation/no repeated execution. Authority tests cover
session, CSRF, origin, strict input and disabled inspector. Browser behavior
covers reload without implicit reads, double click, safe projection, malformed
state and no retry/evaluation. Synthetic fixtures, not live deployment. Reviewed
asset digest updated after expected guard rejection. Full validation/backup
remains queued and broader DAR-133 qualification remains incomplete.

## 2026-10-01 — daemon process qualification found two review lifecycle defects

A disposable production-binary daemon test exposed remote_review error health
with Ready=true: the shared health Outcome calculation omitted that component.
It now gates readiness like other configured review/learning supervisors; disabled
or absent optional review retains compatibility. Source shutdown audit also
found explicit shared-resource cleanup before the deferred review join. The
review worker now joins immediately after HTTP serving ends, before explicit
cleanup as well as deferred cleanup.

The original process test failed on false readiness, preserved as the defect
trigger. Corrected test passed across three fresh daemon processes: corrupt
private queue is unhealthy, restart remains unhealthy without automatic repair,
then explicit test-only corruption removal permits healthy worker startup. All
three exit cleanly on SIGTERM, with no inference calls or private diagnostic
leakage. Focused CLI lifecycle/process race package passed (4.591s), health
readiness tests passed (1.700s). Child is the normal production binary built
by the test, not a live installation. Actual in-flight remote evaluation through
process shutdown and physical-host qualification remain separate evidence gaps.

## 2026-10-01 — unpaired discovery record boundary

Added a closed, bounded DNS-SD version-1 candidate parser for private-network
connection hints, including optional SSH port. Candidate is separate from Peer,
always unverified, with receiver-controlled timestamps/lifetime <=120 seconds.
Reject duplicate case-insensitive keys, authority/unknown fields, mismatched
instance, invalid certificate claim, malformed DNS names/ports and public,
loopback, link-local/scoped/mapped addresses. No network, pairing, credentials,
policy or quality evidence mutation. RFC 6763 informed record structure.

This is the record-validation foundation, not completed LAN discovery. Bounded
interface-specific transport, advertisement lifecycle, conflict handling and UI
remain required. Evaluated an external mDNS library's API/source but added no
dependency or network listener. Focused race tests and vet/source/diff passed;
full remote/CLI race verification follows. No live LAN broadcast performed.

Complete remote/CLI race suites passed (29.614s / 1.720s). A three-second,
two-worker fuzz run completed 27,151 executions without failure. Full repository
validation and normal backup remain queued behind the active Settings gate.

## 2026-10-01 — bounded explicit discovery browse

Added discover --interface NAME --wait DURATION and a private-interface IPv4
legacy-unicast-response DNS-SD browse. One random-ID PTR query; explicit <=10s
context/deadline, packet/record/result budgets, interface/source-port/TTL checks,
source-address agreement, conflict exclusion and expiration. No automatic
startup, credential use, endpoint probing, pairing or execution. Parser accepts
complete same-packet bundles only and refuses malformed/oversized/truncated or
wrong-transaction packets. Partial record assembly, IPv6 browse, advertising and
UI/real multicast qualification remain open.

Added pinned x/net v0.56.0 for DNS messages and interface controls, with required
x/text upgrade to v0.38.0; no zeroconf library added. Synthetic DNS tests cover
valid hints, missing addresses, duplicate SRV, authority injection, TTL zero,
address spoofing, malformed count/size and request ID mismatch. CLI tests reject
missing/unbounded interface settings without performing LAN discovery. No live
broadcast or service configuration changed.

Complete remote/CLI race suites passed (27.358s / 1.686s), targeted vet and
source/diff checks passed. Three-second two-worker DNS fuzz run completed
61,007 executions without failure. Full repository validation and normal backup
remain queued; no actual multicast interoperability result is claimed.

### 2026-10-01 — DAR-133 opt-in discovery advertiser and SSH hint

Added explicit serve-only advertisement interface/TLS-name/optional SSH-port flags.
The advertiser derives the fingerprint from the loaded certificate, checks its
validity and SAN and requires the concrete private listener IPv4 to belong to the
selected interface. Socket setup precedes dispatcher start. Bounded legacy-unicast
PTR responses carry the complete connection bundle with a 30-second TTL; private
source/interface/TTL checks and eight replies per second limit exposure. No
unsolicited announcements, trust changes or task/credential advertisement. Host
shutdown cancels and joins the responder; responder transport failure stops HTTP.
SSH hints do not assert SSH readiness or grant access; strict known-hosts checking
and inner mutual TLS remain required for actual SSH routing.

Remote and CLI race suites passed (26.765s/1.708s); subsequent targeted advertiser
race tests including loopback blocked-reader cancellation passed (1.548s/1.868s).
Vet, source formatting/size and diff checks passed. Synthetic DNS certificate/SAN/
expiry/forged-field/bounds roundtrips remain explicitly untrusted. No multicast
broadcast or live service configuration was performed. Full combined make check
and ordinary push are queued behind the already running frozen validation gate.
Physical two-system multicast/SSH qualification, Settings discovery, IPv6,
fragment assembly and general mDNS probing/collision handling remain open.

### 2026-10-01 — DAR-133 explicit Settings discovery and pairing handoff

Added administrator-fixed web_ui.remote_discovery_interface with membership
prerequisite and inert disabled defaults. Browser discovery is an explicit POST
behind session, same-origin and CSRF authority; input contains only protocol
version, one scan can run at a time, the production interface browse lasts three
seconds and the request context caps at four. It neither reads client credentials
nor changes trust. Errors and cancellation release the scan slot without partial
results. Membership advertises whether discovery was explicitly enabled.

Settings renders unverified connection hints using text nodes. No automatic scan
on load/refresh, duplicate click or stale completion; expired candidates cannot be
copied. Pairing handoff resets old consent, scopes and credential fields and fills
only identity/endpoint/claimed pin/optional SSH port, leaving HTTPS selected until
operator choice. Existing independently verified identity and expected-digest
pairing requirements remain intact. Asset manifest reviewed as
7f201e961f69491d2d3c978af68b013c369b641f44bf40972f36496a72807460.

BFF/config/browser race suites passed (5.811s/config cached/9.791s), including
unauthorized/CSRF/foreign-origin/unknown/duplicate input rejection before scan,
no trust mutation, one concurrent scan, cancellation, explicit UI request,
expiry/late result rejection and clearing prior pairing authority. Vet,
source-size/format and diff checks passed. Initial fixture failure correctly
rejected a non-private test registry directory; fixture now chmods its directory
0700. No live multicast scan or daemon configuration change occurred. Full
combined make check and normal push remain queued behind frozen active validation.
Physical two-system qualification and cross-platform multicast behavior remain
open; these tests do not establish deployment or complete DAR-133.

### 2026-10-01 — DAR-133 real Chrome discovery-to-SSH pairing qualification

Added a production embedded-Settings Chrome qualification with synthetic local
API responses and an isolated browser profile. It proves no automatic scan,
duplicate-click suppression, unverified connection/SSH hints, 390px viewport
without horizontal overflow, connection-detail handoff clearing prior identity
consent/cloud permission/SSH key, default HTTPS retained until explicit SSH
selection, no unverified pairing submission, bounded CSRF-bearing version-only
scan, explicit verified SSH pairing payload with info-only scope/current digest,
receipt reset, and failed scans removing actionable candidates without leaking
private failure text. This complements the production BFF authority/trust tests;
the API fixture does not claim to exercise actual trust mutation or network mDNS.

Required real Chrome race test passed: TestChromeRemoteDiscoveryPairingHandoff
0.83s, package 2.255s, no skip (DARWIN_REQUIRE_CHROME=1). Vet and source
format/size checks passed. No production assets or live configuration changed;
no physical remote peer, SSH connection, multicast scan or inference was used.
Full combined check/ordinary push remains queued behind active frozen validation.
Physical cross-system lifecycle and multicast qualification remain outstanding.

### 2026-10-01 — DAR-133 per-user remote host service templates

Added `nexus remote service-template` with explicit launchd/systemd selection,
main executable, working directory, shared process-admission directory, instance,
listener and runtime/trust/TLS/journal paths. Rendering only emits a reviewable
artifact: no file reads/writes, install, network, credentials copy, trust changes,
SSH server management or discovery. Paths are absolute/normalized/bounded and
control/invalid XML characters reject. Literal launchd argv uses XML escaping;
systemd command uses colon to disable environment expansion, percent escaping,
and context-appropriate value quoting. Upstream parser inspection caught and
corrected WorkingDirectory quoting before commit (single path, not token list).
Both templates use private umask, bounded restart intervals and stop timeout;
Linux includes start limiting/control-group stop. Shared admission path is explicit
rather than silently allocating an isolated reservation namespace.

Remote/CLI race suites passed 27.653s/2.088s; native plutil decoded the generated
plist and preserved quoted/metacharacter paths, argv, umask and admission env.
Vet/source/diff checks passed. Systemd serialization was checked against upstream
source/documentation; native systemd unavailable on this Mac and not claimed.
No service installed or running environment modified. Documentation now separates
current implementation coverage from remaining acceptance, replacing stale first-
implementation gaps. Full combined check/normal backup remains queued behind
active frozen validation; real platform install/restart/shutdown and physical
second-system qualification remain required.

### 2026-10-01 — DAR-133 native launchd remote-host lifecycle

Added explicit NEXUS_REMOTE_LAUNCHD=1 qualification. Builds the production nexus
entry point, renders the generated launchd template, registers only a unique
owned user agent, and serves pinned mutual TLS on loopback using test certificates,
private isolated DB/journal/admission paths and a synthetic local provider.
Authenticated capability read proves startup; launchctl SIGKILL of that owned
fixture proves restart with a different PID; bootout proves deregistration and
loss of endpoint reachability. Cleanup is registered before bootstrap to handle
ambiguous failures. No discovery or dispatch is authorized in fixture peer scopes.

Native race test passed without skip: TestNativeLaunchdRemoteHostLifecycle
32.62s, package 34.164s. Zero provider POSTs; temporary agent removed and no
production service/configuration changed. Vet, source and diff checks passed.
Docker CLI exists but its local daemon socket is absent; no Linux systemd runtime
was available or started. Native Linux validation and physical separate-system
routing remain open. Full combined check/ordinary push remains queued behind
active frozen validation.

### 2026-10-01 — DAR-133 native Linux ARM64 systemd lifecycle on Spark

User supplied the Spark and Mac mini connection route. Authenticated to the Spark
through the mini with strict existing host-key verification. User subsequently
authorized copying its dedicated Spark identity locally; copied with 0600 mode
and saved verified host-key entries separately, then proved direct authentication.
No private key or credential bytes enter the repository or qualification report.

Added explicit NEXUS_REMOTE_SYSTEMD=1 qualification using an absolute prebuilt
native nexus binary. Cross-built main/test executables for Linux ARM64, verified
SHA-256 equality after transfer, and ran on the Spark's actual systemd user
manager. Native systemd-analyze verification, unique temporary unit link/start,
pinned mTLS capability read, literal working/config/admission paths containing
spaces/dollar/percent/quotes, owned-service SIGKILL/restart under a new PID,
stop and endpoint closure passed. Test cleanup removes its own unit links.
Independent post-check found no fixture units/files/processes; existing Ollama
PID 2145 remained present, with zero provider POSTs during the test.

Native test passed in 30.86s, no skip; cross-built Linux binary has no race
instrumentation. Mac compile/vet/source/diff gates passed. Main binary SHA-256
was a7ab00128f1114e568cf9a17accfc169ad3130808cf84d83b4a5006499675382;
test binary 3f70ebf6d8d20dc8c78ec641b2fafdb39b800454004813c1df4669fa23f61724.
Reporting evidence: outputs/spark-systemd-qualification/manifest.json and
native-test.log. Full combined gate/normal push remains queued behind active
frozen validation. This closes native Linux fixture lifecycle, not physical
cross-system dispatch/cancellation/recovery or production deployment.

## 2026-10-01: Physical Mac-to-Spark remote lifecycle fixture

Added an explicit opt-in two-host test using strict SSH identity/known-host
checking, temporary pinned mTLS credentials and a hash-verified Linux ARM64
production host on DGX Spark. HTTPS and SSH both passed dispatch, committed
results/events, running cancellation and duplicate prevention after reopening
the caller route store. Host CLI revocation with expected registry digest
removed caller access. Four synthetic provider requests total; no model
inference. Native Linux resource measurement remains enabled. The initial
fixture disabled measurement and was correctly denied before provider dispatch;
only the fixture was corrected. Production admission was not weakened.

The Mac race-instrumented test passed in 15.10s (package 16.580s); the Linux
production binary is not race-instrumented. Vet, source formatting/line limits
and diff checks passed. Independent remote check found no remaining owned
two-host fixture directories; existing Ollama PID 2145 remained present.
The user-authorized SSH key stays outside Git, mode 0600.

This qualifies the physical synthetic lifecycle, not real model quality or
production deployment. Actual network-loss-after-commit injection, host-restart
task recovery and physical multicast discovery remain unqualified. Full combined
make check and normal push are queued behind the existing frozen gate.

## 2026-10-01: Physical committed-response loss recovery

Extended the Mac-to-Spark fixture with an isolated remote TLS fault proxy.
Ordinary lifecycle checks still contact the production host directly. Only the
response-loss cases use the proxy: both TLS legs authenticate with disposable
test credentials, and the proxy captures/fsyncs the production host's accepted
submission receipt before closing the caller socket without an HTTP response.
The test independently reads that receipt over strict SSH, reopens caller
records and retries the same payload/key. HTTPS and SSH recover the same
submission ID and successful result. Six synthetic provider calls cover four
successful tasks and two canceled tasks; retries add none. This is physical
connection/response loss, not a claim of arbitrary packet-loss or partition
qualification. Production code and admission are unchanged.

Temporary proxy/host processes and credentials are owned and cleaned up by the
fixture. Host-restart task recovery, physical multicast, real-model qualification
and production deployment remain open. Full repository gate and normal push
remain queued behind the already running systemd qualification checkpoint; its
process and checkout were left untouched.

Final physical test passed without skip: 16.76s (race-enabled Mac package
18.313s; Linux production binary not race-instrumented). Vet/source/diff gates
passed. This checkpoint supersedes only the prior waiting two-host gate.

## 2026-10-01: Physical host-crash task reconciliation

Added a controlled single-restart path to the isolated Spark fixture supervisor.
After verifying exact PID command/binary/journal ownership, the test sends
SIGKILL while one synthetic model request is running and a second is durably
queued. It requires a different live host PID, identical persisted storage,
ordinary lease reconciliation, original running task/submission identity and
failed committed history with no output fabrication. The queued task completes
once; replaying the original running request returns its failed submission.
Eight provider calls total across lifecycle, response-loss and restart cases
prove no extra dispatch in this fixture. No production service is killed.

Combined physical test passed without skip in 49.31s (Mac race package 50.868s);
Spark production host not race-instrumented. Vet/source/diff passed. Independent
cleanup inspection found no owned fixture directories and existing Ollama PID
2145 remained present. Updated secure-remote-routing acceptance text to separate
verified physical lifecycle/native managers from remaining external-harness
crash, partition/power-loss, multicast and deployment qualification. Full gate
and ordinary push remain queued behind the live frozen systemd checkpoint;
only the previous waiting two-host gate was superseded.

## 2026-10-01: Physical unpaired IPv4 discovery

The same disposable production Spark host now supports optional explicit
advertising on its private interface, with a caller-side three-second browse.
Fresh route/interface inspection selected Mac en1 and Spark wlP9s9. Physical
DNS-SD returned the exact test endpoint, certificate fingerprint, TLS name and
SSH port with Verified=false; saved caller trust bytes stayed unchanged and
provider calls remained zero during discovery. No implicit pairing.

Combined discovery/HTTPS/SSH/response-loss/crash-recovery fixture passed without
skip: 53.63s (Mac race package55.155s, Linux binary not race-instrumented).
Vet/source/diff passed. Independent cleanup found no owned temporary fixture
directories; existing Ollama PID2145 remained present. Updated acceptance and
opt-in test setup documentation. One physical IPv4 LAN pair is qualified; broader
network interoperability, IPv6, fragmented bundles, external-harness crash side
effects, power loss and production deployment remain open. Only the previous
waiting gate was superseded; combined full validation/ordinary push queued
behind the live frozen systemd checkpoint.

## 2026-10-01: Optional discovery in installed-service templates

Closed a configuration gap: the standalone remote host could advertise but
service-template generation could not preserve those settings. Added explicit
advertise-interface/name/optional SSH-port fields and CLI flags to launchd and
systemd templates. Defaults omit discovery. Incomplete names/interfaces, invalid
SSH ports, non-private/non-IPv4 listeners and mixed-case advertised IDs reject
without output. Rendering remains free of filesystem/network/service mutation;
actual certificate and interface ownership checks stay at host startup.

Focused template race tests passed (remote1.913s/CLI1.565s), complete remote/CLI
race suites passed (26.714s/1.578s), vet/source/diff passed. Tests cover defaults,
explicit argv and incomplete/unsafe settings. No live installed service changed;
new advertised templates still need native-manager discovery qualification.
Full combined repository validation/ordinary push remains queued behind the
live systemd gate; only preceding waiting checkpoint superseded.

## 2026-10-01: Web UI remote advertisement settings

User-requested Settings controls now expose disabled-by-default LAN advertising,
network interface, TLS name and optional SSH port. Shared inert validation backs
config and browser contract. The existing authenticated/CSRF-protected settings
endpoint persists remote_advertisement through expected-file-digest atomic
updates; active/saved projections show restart required. Read-only loaded-config
summary is explicitly not a remote-host health claim. The remote serve command
reads the saved block on startup when explicit advertisement CLI flags are absent.
No live reload, SSH installation, pairing, trust mutation or service restart is
performed by saving. UI explains same-config ownership and CLI precedence.

Real Chrome verifies default-off, invalid incomplete form rejection, valid save,
reset/reload persistence, restart badge and 390px layout. Persistence tests verify
actual config reload, stale digest rejection and no invalid-file replacement.
Initial fixtures failed because one retained enabled skills without a configured
root and the browser acted before initialization; fixtures corrected. Focused
config/browser race passed1.456s/2.145s; full config4.617s, BFF6.019s, webui11.354s,
remotecli1.923s, remoteconfig1.199s; vet/source/diff and CLI compile passed. Reviewed
asset digest be49df0ff697df2c5abbec170f779c027f4f0b89a72bde25fcfee52296a46ddb.

Cross-built fresh Linux ARM64 production host, transferred and SHA-256 verified
69f5d6d6aa5c8c061328193068ba6496266767c148e78e5ed595af8bc05903ff.
Physical Mac-to-Spark test used saved advertisement config with NO advertisement
CLI flags. Exact unverified discovery, HTTPS/SSH lifecycle, response loss and
crash reconciliation passed52.09s/Mac race package53.717s; Linux host not race
instrumented. Eight synthetic provider calls, no real model inference.

The earlier separate launchd self-browse fixture failed to observe its advertised
instance (3.26s), not claimed passed. Its pending patch/helper and failure record
are preserved in reporting outputs/launchd-discovery-pending.* for independent
Spark-browse investigation. That test change is not included here. Native service
advertisement qualification remains open. Full combined gate/normal push queued
behind live frozen systemd validation; no production daemon replaced.

Complete remote race suite also passed26.230s after config integration.


## 2026-10-01 — native systemd advertisement lifecycle

Extended the opt-in Linux user-service fixture with an explicitly selected
private IPv4 interface and generated advertisement flags. Independent browses
at startup, after forced-crash restart and after stop assert exact unverified
claims and final absence. The production host and frozen graders are unchanged.
Native DGX Spark run passed 36.80 seconds with zero provider POSTs; both transferred
binary hashes were checked. Linux test binary is not race-instrumented. Local
service-template race tests passed 1.618 seconds; remote vet and diff checks pass.
An incidental Mac browse occurred during restart and found nothing, so it is
not cross-host qualification. Mac launchd multicast remains unqualified; the
previous minimal-receiver reproduction and Apple TN3179 guidance are recorded
in the remote operations documentation. No privacy settings were changed.

Evidence: reporting outputs/systemd-advertisement-qualification/manifest.json
and native-test.log. Full combined make check and normal push will be queued
behind the already running systemd checkpoint; no full-gate pass or live
deployment is claimed. DAR-133 remains In Progress.


## 2026-10-01 — physical Pi routing and remote clock skew

Extended the physical Mac/Spark fixture with an explicit pinned Pi registration,
separate harness evidence and caller/destination scopes. Actual authenticated
harness identity is bound before dispatch and compared with immutable terminal
events. HTTPS and SSH now exercise Pi success, committed-response loss recovery,
reopened caller deduplication and running cancellation. Later crash recovery
continues to use the native-model path, not arbitrary harness side effects.

The first physical identity probes exposed a real interoperability defect:
Spark replies were about 40ms ahead of the Mac, and any positive clock difference
was rejected. Advisory observation validation now allows up to one second ahead
while retaining the 15-second stale limit. Certificate/evidence times and local
resource admission are unchanged. Boundary tests cover zero, measured offset,
maximum and excessive skew, and stale observations. Initial failure produced
zero harness dispatches; it was not counted as a quality failure.

With the fix, the actual pinned Spark Pi 0.99.2 test passed 50.17s (Mac race package
51.615s), eight synthetic provider calls total. No real-model quality, Linux race
instrumentation or deployment claimed. Installed Pi 0.85.1 remains unchanged;
Pi 0.99.2 uses the isolated previously hash-verified runtime. All fixture host
directories removed and existing Ollama untouched. Relevant focused race tests
passed 1.583s; full remote race suite passed 27.427s. Source checks and targeted vet pass. Full repository validation remains queued.
Evidence: reporting outputs/spark-pi-qualification/physical-test-clock-fix.log.
DAR-133 remains In Progress; full check/normal push queued behind frozen gate.


## 2026-10-01 — physical Pi host-crash recovery

The selected Pi registration now also drives the physical fixture's interrupted
and durably queued tasks. Verified ordinary lease reconciliation preserves
interrupted lineage/events, fails without fabricated text or replay, completes
queued work once, and returns the original failed submission on retry. The
fixture identifies descendants of its exact owned host before SIGKILL by PID
and Linux start time and requires their execution to end within five seconds.
Failure would stop only those fixture descendants and fail qualification.

Physical Mac/Spark combined HTTPS/SSH/Pi test passed 52.39s (Mac race package
53.888s), eight synthetic provider calls. Original children exited naturally;
independent cleanup found no fixture host directories and existing Ollama
remained untouched. Linux host is not race-instrumented. This qualifies Pi text
mode with native tools disabled; it does not establish arbitrary tool side
effects, other harness crash handling, or power-loss recovery. Source, vet and
diff checks pass. Full combined check/normal push will follow the existing
running frozen gate. Evidence: reporting
outputs/spark-pi-qualification/physical-pi-crash.log. DAR-133 remains In Progress.

## 2026-10-01 — Mac permission retest and portable OpenClaw qualification

After the user enabled Nexus local-network access, the disposable freshly built
Mac launchd advertisement still failed independent Spark discovery (9.12s;
Mac race package 9.690s). The fixture cleans up its own agent. Permission alone
has not yet qualified this service path: macOS tracks executable identity through
code signing, and a new test build may differ from the permitted executable.
No production discovery workaround or privacy bypass was introduced. The native
launchd test now supports explicit interface selection and an optional independent
strict-key SSH observer that verifies its CLI digest before each scan. Claims must
remain unverified; startup/restart presence and stop absence are checked.
Evidence: reporting outputs/launchd-discovery-investigation-20261001/permission-retest.json.

OpenClaw native tests now resolve the executable from PATH or an explicit absolute
NEXUS_OPENCLAW_EXECUTABLE instead of assuming Homebrew. On Spark, isolated official
OpenClaw 2026.9.7 with Node 26.10.0 passed native OpenAI-compatible and Ollama fixture
paths (9.38s combined), plus cancellation/provider join (5.43s). Official archive
SHA and npm package integrity were verified; existing installations are unchanged.
Linux tests were not race-instrumented and used synthetic providers, not real-model
quality tests. Evidence: reporting outputs/spark-openclaw-qualification/{manifest.json,native-test.log}.
Full repository validation and normal push remain queued behind the frozen gate;
DAR-133 remains In Progress, including Mac service discovery and broader harness
physical qualification.

Validation for this checkpoint: remote race suite passed 25.923s; OpenClaw race
suite passed 1.974s; targeted go vet and git diff --check passed. Optional physical
Mac discovery qualification remains failing as recorded above.

## 2026-10-01 — physical OpenClaw HTTPS/SSH and crash recovery

The explicit two-host pinned-registration fixture now permits OpenClaw as well
as Pi. Actual isolated Spark OpenClaw 2026.9.7 / Node 26.10.0 passed the full
Mac-to-Spark lifecycle: authenticated identity matches durable completion events,
results/events, running cancellation, response loss after committed acceptance,
reopened caller-store deduplication and live revocation over HTTPS and SSH.
Controlled owned-host SIGKILL required original harness descendants to exit,
preserved failed interrupted lineage without replay or fabricated output, and
completed saved queued work once. Eight synthetic provider calls exactly.

Native test passed 73.18s (Mac race package 74.704s); HTTPS 15.86s, SSH 17.17s.
Independent cleanup found no fixture host directories; existing Ollama PID2145
remained. Linux production host is not race-instrumented. No real-model quality,
native-tool side effects, arbitrary network partitions or power-loss claims.
Source formatting/size gate, remote vet and diff checks passed. Operations docs
updated. Evidence: reporting outputs/spark-openclaw-qualification/physical-test.log
and registration.json plus previously verified runtime manifest. DAR-133 remains
In Progress; combined full gate/normal push queued behind existing live gate.

## 2026-10-01 — Goose physical crash defect and Linux correction

Fresh official release API reports Goose1.52.0, matching the adapter; installed
Spark Goose1.50.0 remains unchanged. Staged isolated Linux ARM64 release1.52.0,
verified official asset SHA256, executable version and hash. Initial physical
HTTPS/SSH cases passed, but owned-host SIGKILL left a Goose child running; fixture
stopped that exact child and failed24.82s. This is preserved, not relabeled.

Linux Goose now sets kernel parent-death SIGKILL on the direct harness process.
The launching Go thread stays locked until child reaping because Linux associates
this signal with the creating thread. Darwin remains unchanged; ordinary group
cancellation remains. New Linux subprocess regression kills the owning host and
requires the direct child to stop; cleanup binds PID to Linux start time. Native
Spark regression passed0.01s. Broader arbitrary tool descendants are not covered.

Fresh hash-verified corrected Linux host passed complete physical Mac/Spark
HTTPS/SSH, cancellation, committed-response loss, duplicate suppression,
revocation and host-crash recovery51.10s (Mac race package52.659s), eight synthetic
provider calls. Original children stopped naturally; interrupted lineage failed
without replay/fabricated text and queued work completed once. Independent cleanup
found no fixture directories and OllamaPID2145 untouched. Goose Mac race1.892s,
remote race26.359s, source formatting/size, vet and diff checks passed. Linux host
and regression are not race-instrumented; no real model-quality claim.
Evidence: reporting outputs/spark-goose-qualification/ includes release metadata,
source/binary hashes, original physical-test.log, parent-death-test.log and
physical-parent-death-fixed.log. DAR-133 remains In Progress, including unresolved
Mac advertised-service identity/permission qualification. Combined full validation
and normal push queued behind the existing frozen gate.

## 2026-10-01 — physical OpenHands remote lifecycle

Fresh PyPI metadata confirms openhands-sdk1.50.1, matching the adapter. Prepared
isolated Spark Python3.12 venv with wheels only; captured dependency freeze,
interpreter SHA256 and installation report with hashes for138 distributions.
Existing environments unchanged. Physical fixture now permits pinned OpenHands
and supplies its required16384 context; normal resource admission remains.

Actual Mac-to-Spark OpenHands over HTTPS/SSH passed63.03s (Mac race64.577s),
including identity-bound durable results/events, cancellation, committed-response
loss recovery, reopened caller-store deduplication, revocation and controlled
host-crash recovery. Original owned child execution ended naturally; interrupted
lineage failed without replay/fabricated output and queued work completed once.
Exactly eight synthetic provider calls. Independent cleanup found no fixture
host directories; existing OllamaPID2145 remained untouched. Source formatting,
size, remote vet and diff checks passed. Linux host is not race-instrumented;
this does not qualify model quality, arbitrary native tools or power loss.

Evidence: reporting outputs/spark-openhands-qualification contains pinned runtime
manifest, install report, registration and physical-test.log. Full combined
validation/normal push queued behind existing live gate. DAR-133 remains In
Progress; Hermes physical qualification and Mac advertised-service permission
identity remain open alongside broader acceptance work.

## 2026-10-01 — physical Hermes and Linux parent-death correction

Prepared isolated Spark Hermes supported source663362680b6ffa4fbffeb58f6682564239a1953b
with Python3.14.7 and frozen upstream uv.lock dependencies. Captured clean source,
lockfile, interpreter and dependency-manifest hashes; existing Hermes unchanged.
Initial physical HTTPS/SSH passed, but owned-host SIGKILL left a Hermes child
running (test35.71s failed); fixture stopped only its owned survivor. Evidence
preserved. Linux Hermes now requests direct-child parent-death SIGKILL and pins
the launching Go thread through reaping, matching the demonstrated Goose fix.
Darwin and ordinary process-group cancellation remain unchanged. Native Linux
parent-death subprocess regression passed0.02s; no arbitrary descendant guarantee.

Fresh hash-verified corrected host passed physical Mac/Spark HTTPS/SSH lifecycle
60.37s (Mac race61.918s), eight synthetic provider calls: bound actual identity,
results/events, cancellation, response-loss deduplication, revoked access and host
crash reconciliation. Original harness children stopped naturally; interrupted
lineage failed without replay/fabricated output, saved queued work completed once.
Independent cleanup found no host fixtures, unchanged clean Hermes source and
existing OllamaPID2145. Hermes race1.700s, remote race26.634s, formatting/source
size, vet and diff checks passed. Linux host/regression not race-instrumented.

All five requested harnesses now have physical text-mode lifecycle evidence;
real-model accuracy, arbitrary native-tool side effects, power loss, Mac service
advertisement and complete release/deployment remain separate gaps. Evidence:
reporting outputs/spark-hermes-qualification retains original physical-test.log,
parent-death-test.log, physical-parent-death-fixed.log and pinned manifest.
DAR-133 remains In Progress. Full combined gate and normal push queued behind
existing live frozen validation; no full-gate pass or deployment claimed.

## 2026-10-01 — physical automatic dispatch and saved-choice recovery

Added opt-in NEXUS_REMOTE_TEST_AUTOMATIC with a pinned harness. On both physical
HTTPS and SSH, discover the paired destination with fresh capacity/readiness,
dispatch automatically, match durable actual identity to the saved choice, then
reopen caller storage and recover the same submission/choice with no candidates
and an invalid current ranking policy. Confirmed/advisory/effective sample counts
remain zero; sole-candidate selection is not comparative accuracy evidence.

Initial fixture incorrectly attempted automatic selection before its preceding
direct task released the sole execution slot. HTTPS correctly returned no eligible
candidate; SSH passed. Preserved initial log. Corrected fixture waits for completed
direct work; production admission unchanged. Combined physical Pi fixture passed
55.94s (Mac race57.480s), exactly ten synthetic calls including existing connection
loss, cancellation, revocation and host-crash cases. Independent cleanup found no
fixture hosts; OllamaPID2145 remained. Source formatting/size, remote vet and diff
checks passed. Linux binary is not race-instrumented; no model quality claim.

Updated stale historical documentation to point to implemented automatic/browser
workflows and distinguish arbitrary tool side effects from qualified harness text
crash recovery. Evidence: reporting outputs/physical-automatic-routing-20261001.log
and physical-automatic-routing-corrected-20261001.log. DAR-133 remains In Progress;
Mac advertised service, broad network/side-effect qualification, real comparative
accuracy, full repository gate and deployment remain open. Combined validation
and normal push queued behind the freshly verified existing live gate.

## 2026-10-01 — release notes reflect external and remote routing

The release-notes template omitted newly implemented external harnesses, secure
remote routing and Settings controls. Added their current behavior and explicit
qualification limits: synthetic physical text evidence, unknown comparative
quality, Linux direct-child crash fixes, and unresolved Mac service advertisement
identity. This prepares accurate candidate collateral; no release approval.
Earlier license evidence remains bound to31e7674 and must be regenerated for a
new final candidate. Proposed candidate artifacts will remain unapproved.

## 2026-10-01 — DAR-48 compiled-source attribution

Review of candidate dc73f7f found a Poul-Henning Kamp redistribution notice in
modernc libc's selected Linux Go source missing from root-only notices. Both
notice construction paths now include target-selected third-party Go source
comments bearing copyright, redistribution, permission-grant or public-domain
text. Derived NOTICE-SOURCE entries bind module-relative path, full source hash
and exact comment bytes; identical repeated comments within a source are retained
once. Main-module and standard-library handling is unchanged. This is conservative
source attribution, not a proof of complete legal coverage or linked-symbol use.

Reads use the existing anchored module root, reject unsafe paths/nonregular files,
bound individual/aggregate source bytes and retain existing notice output limits.
Tests cover nested source attribution, selected versus other-target files, mutation,
deterministic deduplication and unsafe paths. Real four-target notices preserve
the previously omitted attribution; projected versus full Go dependency output
reconstructs identical evidence. Focused race run passed 22.089s; targeted vet and
source-format/size gates passed. Initial broad keyword collection exceeded the
notice bound; final selection plus exact-comment deduplication passes without
raising it. Previous candidate and license records remain immutable; this source
requires new candidate/evidence and full validation before normal backup.

### Follow-up — keep expanded attribution evidence within its bound

The first clean bootstrap freeze for39ebadd failed. A real four-target derivation
isolated the cause: one record per source produced287264 bytes against the
unchanged262144-byte evidence limit. Preserved diagnostic log externally. Group
source sections into one NOTICE-SOURCE-ATTRIBUTIONS.txt per module, retaining
every selected source path/hash and unique original comment. This reduces record
metadata without dropping attribution or increasing either safety bound. The
actual repository evidence-derivation test now reports its canonical byte size.
The waiting39ebadd validation was superseded before it ran; dc73f7f remains live.

### 2026-10-02 — Spark unified-memory correction and real-model QA

Live `nexus resources` on DGX Spark exposed a Linux detection defect: the CPU/GPU
shared-memory host reported `UnifiedMemory: false`. Added bounded, exact kernel
DMI detection for NVIDIA_DGX_Spark without inferring hardware from missing VRAM
telemetry. Proc/cgroup RAM ceilings remain authoritative; a separate VRAM budget
is rejected. Resource race tests and a patched physical Spark binary verify the
correction. Added opt-in real-model HTTPS/SSH qualification and documented the
local/remote QA scope in [Spark and local-model QA](spark-local-model-qa.md).
The expanded real-model test passed over HTTPS and SSH (85.138s with the race
detector), including cancellation after streamed output, caller-journal reopen,
and request-key conflict rejection. Fifteen CLI scenarios covered small-model
outputs, automatic selection, negative admission, SIGINT cancellation, and
Spark 80B inference. An intermediate strict-output mismatch remains recorded;
this is operational QA, not a universal model-accuracy claim. Full-suite
validation and public push remain required for this checkpoint.

### 2026-10-02 — Dedicated warm-memory accounting

Added explicit cold/warm RAM estimates for a dedicated, serial, single-model
loopback Ollama provider on unified-memory hosts. Warm selection requires fresh
installed/resident digest, context and lifetime checks; uncertain cases retain
the cold estimate. No provider-reported byte credits, cross-pool sums, managed
unloading or inference retries. Durable receipts preserve cold estimate and
resident identity while charging the complete incremental estimate. See
[deployment boundary and qualification](dedicated-warm-memory.md).

The initial physical test exposed that `nexus remote serve` had not installed
the main daemon's host-wide resource coordinator. Corrected that omission before
starting the dispatcher. Original failed live evidence is preserved. Regression
coverage includes configuration restrictions, identity/context drift, pressure,
concurrency, replay and cross-store RAM contention. Fresh physical qualification,
full repository validation and publication are tracked separately; passing unit
tests does not complete production deployment or automatic warm-fit routing.

Corrected physical Qwen3-Coder-Next 80B HTTPS/SSH qualification passed in 15.176s,
including live cancellation, caller replay and payload conflicts. Independent
read-only receipt audit verified one 64 GiB cold and three 32 GiB warm reservations.
Dedicated Ollama ran separately with serial execution and indefinite keep-alive,
then stopped; the existing service was untouched. A separate native cgroup probe
showed that MemoryMax does not cover the whole Spark GPU allocation, so no such
enforcement claim or cgroup-derived GPU credit was added. Full check and public
push are still required for this checkpoint.

Review tightened the final residency check: it now runs inside the host
coordinator's cross-process admission transaction, with no active reservations,
including expired/unreleased claims. Added a two-store concurrent cold-admission
regression and expiry fencing. Warm requests cannot use the ordinary unfenced
Acquire method. Updated binding inspection to use a fresh post-probe clock;
focused resource/application regressions pass. This supersedes the initial
local checkpoint before publication; physical verification is being repeated.

Final fenced physical 80B qualification passed in 15.918s, again verifying one
cold and three warm durable charges across HTTPS/SSH. Prior failure and earlier
passing evidence remain separate. Source checks and targeted regression gates
passed; full make check and public push remain pending.


## Concurrent models with Spark unified-memory reserve (2026-10-02)

Added an automatic 8 GiB platform reserve on positively identified DGX Spark
hosts, applied consistently to admission, advisory capacity and residency pressure.
Existing RAM percentages remain authoritative when stricter. Two different models
can contend through independent host coordinator handles; no separate GPU pool or
resident-byte credit is introduced. Parallel worker configurations are accepted
with dedicated warm settings but fall back to full cold estimates; verified warm
admission remains serial and fenced. Per-provider single-model ownership remains
required only for the warm optimization.

Boundary, percentage precedence, integer overflow, tiny-container, planner,
idempotent release and two-store parallel model tests pass under the race detector.
The application warm-fallback regressions and source/vet checks also pass.
Physical two-model Spark qualification passed in 61.04 seconds: Qwen3 8B
(16 GiB cold reservation) and Qwen3-Coder-Next (64 GiB cold reservation) had two
active durable reservations and both model residents in the same observation.
Both completed their requested tasks; 101 samples observed a minimum available
RAM of 62,667,771,904 bytes (58.36 GiB), above the 8 GiB reserve. The dedicated
temporary provider was stopped; the shared Ollama service was not altered.
Initial fixture permission and short request-ID failures occurred before
inference and are preserved separately. The full release gate and push are pending.
This is not a kernel guarantee against external allocations or underestimated needs.


## Live WebUI branding refresh (2026-10-02)

The published WebUI already uses NexusRouter throughout its visible text. The
local live-test service was still running a pre-rename embedded-asset binary and
served “Connect to DarwinRouter.” Corrected the remaining D monogram to N. The
live service was refreshed after confirming no active submissions or resource
reservations and taking a private state/binary backup. Its running bootstrap now
serves “Connect to NexusRouter” with no old brand references. The WebUI and
WebUI application race suites pass; the embedded asset manifest was reviewed and
updated for the monogram. Existing storage paths and authentication
protocol identifiers remain compatibility details, not visible product branding.

## Remote systems on the routing grid (2026-10-02)

Added paired remote systems below the specialist cards, connected to the same
routing diagram. Each card shows the instance, SSH/HTTPS transport, endpoint,
fresh connection status and caller-visible model inventory. Availability remains
advisory; no task is dispatched by this view. Unknown/unreachable peers stay
visible and do not inherit a previous successful status. Unconfigured, empty and
failed membership states are explicit. Inspections use the existing authenticated
and CSRF-protected endpoints, four bounded concurrent requests, cancellation on
refresh/hide, and a 30-second refresh after completion. Specialist inventory is
independent of remote inspection failures. Private SSH credentials are not shown.

Required Chrome qualification passed for two peers, connection failure, escaped
model text, the diagram's 16 terminals, placement below 14 specialist cards,
390-pixel layout, empty membership and membership failure. WebUI and WebUI
application race suites pass. The live service was updated after a private state
backup and idle checks. An authenticated browser session verified the new page
and script through the running daemon, then was revoked. This live daemon has
remote membership disabled and zero paired systems, so the new section correctly
shows setup guidance rather than inventing connected hosts. Full release gate
and public push remain pending.

### 2026-10-02 — Caller-side remote router token odometer

The Stats page now has a separate lifetime remote-router odometer, combining input/output tokens with local/cloud breakdowns. Paired hosts expose token-only, caller-owned receipts derived from current immutable accounting heads across submission task lineages, including auxiliary operations and recorded usage from failed/canceled attempts. Partial measured turns remain lower bounds; missing evidence and unknown locality remain explicit. Locality follows the remote configuration's actual provider/model mapping, never the caller's model names or the transport.

The calling service reconciles owned requests every 30 seconds and at startup, storing cumulative receipts in the private `<remote_trust_file>.usage.db` sidecar. Dispatch/status observations also record receipts. Destination/caller/request keys prevent duplicate polling charges and survive certificate rotation; newer observations replace prior measurements to support accounting corrections. Reconciliation does not dispatch inference or change quality feedback. Retained totals survive peer outages and removals; incomplete reconciliation is shown. Older remote binaries without receipts require upgrade. Existing historical caller-owned requests are backfilled when their remote journals/accounting remain available. Unrelated remote users' tasks and external applications' usage are excluded. The existing on-host cloud/local trips remain independent.

Validation: affected usage, remote, browser API, embedded WebUI and remote CLI race suites pass; Chrome verifies large integer precision, both localities, incomplete-coverage messaging and mobile layout. Tests cover partial failed usage, duplicate task IDs, caller isolation, receipt replay/restart, stale responses, corrections, certificate rotation and overflow. Live Mac/Spark rollout backfilled two prior requests without inference replay (1,273 input / 1,198 output tokens). A new Devstral 24B remote task returned 437 and increased the odometer to 2,517 input / 1,202 output tokens across three requests. Cloud accounting is covered by deterministic mixed-locality fixtures, without paid cloud inference. Reconciliation uses the existing accounting task index. Full repository `make check` and the final push are tracked separately.

### 2026-10-02 — Remote host card outline

Remote host cards on the Routing Grid use the Commander’s exact `#ffe56a` one-pixel outline. The connected-state border override is removed, so both connected and unavailable hosts retain the requested yellow outline; connection state remains in the card text. Existing Chrome routing layout and embedded asset checks pass. Full repository validation and push remain gated separately.

### Spark model review: preserve partial queue results

Qwen review of baseline496458c identified that `run-review-jobs` discarded completed-job metadata when a later queue read or overall wait failed. The CLI now emits available job statuses while retaining a nonzero error exit; enqueue validation behavior is unchanged. Regression coverage checks partial completed/pending results, deadline propagation and output-write failures. Full validation and GitHub push remain queued behind27e3d79; the ongoing remote review continues on its pinned baseline.

### Spark review: routing-grid recovery and adaptive label

Confirmed Qwen baseline findings: auto concurrency rendered as “Up to auto local models,” and failed grid refreshes retried at a fixed five seconds. The grid now labels adaptive concurrency explicitly and backs off failed requests through10/20/40/60seconds, resetting to five seconds after success. Tests cover failure caps, recovery, hidden-tab scheduling and existing stale-response protection. Prior behavior fails the regression. Full gate and normal push remain queued; the active Spark review is uninterrupted.

## 2026-10-02 — Commander central logging

Implemented opt-in instance-wide `logs` export over the existing SSH/mTLS channel,
with separate runtime and security streams. The user's explicit full-chat choice
is preserved: canonical prompt/response/tool content and routing/evaluation
metadata are replicated to a private commander SQLite store. Frozen cursors,
anchor checks, contiguous positions and atomic cursor/record writes preserve
restart safety and expose retention/history gaps. Added continuous `collect-logs`,
metadata-only `logs-status`, explicit private `logs-read`, and an unchecked Web UI
pairing permission. This does not import remote content as commands or learning
quality feedback. See `docs/CENTRAL_LOGGING.md` for setup and coverage boundaries.

Focused race tests cover both-side permissions and revocation, full chat content,
restart/deduplication, source isolation, rollback after storage failure, pruned or
rewritten audit history, frozen security pages, and private-path enforcement.
Full `make check`, normal GitHub push and live deployment are separate gates.
The active Spark source-review tasks must finish their wave before any router
restart. OS/service logs, pre-authentication TLS failures, standalone non-runtime
learning records and a central log browsing dashboard are not implemented by
this increment. No live collection is claimed until the upgraded remote and
commander are deployed and explicitly configured.

## 2026-10-02 — Explicit Ollama thinking control

The generic Ollama provider now accepts an optional provider configuration field
`ollama_think: false` or `true`. Omission preserves the model's default; this is
not a global default change. The setting is restricted to Ollama and propagated
through trusted provider construction to `/api/chat`. Adapters copy the configured
value, and reasoning remains separate from final content. Pi-native adapters keep
their existing independent protocol behavior.

This enables a controlled configuration change for future Spark review calls.
It does not establish why two Qwen batch0004 attempts emitted no final content,
or authorize another attempt on that batch. The source-review coverage gap and
both failed records remain preserved. No live configuration/deployment change is
claimed until separately verified; full validation and normal push remain gates.

## 2026-10-02 — Kanban active jobs panel

The existing live Workboards Kanban now has an Active jobs panel beneath it.
It polls authenticated, state-filtered task and submission pages every five
seconds across the commander, independent of the selected board. Running
submissions already represented by a running task are deduplicated. Finished
jobs disappear after successful reconciliation; read failures retain the last
list with an explicit stale notice. Pagination is bounded with an incomplete
notice instead of silently claiming full coverage. No prompt content is exposed.

Scope is commander-recorded running tasks and queued/running submissions.
Remote-only work is not yet federated into this view, and the UI says so.
Full validation, normal GitHub push and idle-boundary deployment remain pending.
Focused race tests cover authentication, query rejection, failure handling,
pagination, queued jobs and browser reconciliation.

## 2026-10-02 — Remote cards and specialist drilldown

Remote hosts occupy the same responsive two-column layout as specialists, in
a separate final section below every specialist. Cards match the tallest
specialist card and share Commander gold colors, background, glow and pulsing
rings. Vertical-only connectors are retained. Native buttons open an accessible
modal with the selected host's live permitted models grouped by advertised
capability. Refreshes update the open view; revoked peers and failed membership
reads close it, and failed inspections clear the host's cached data.

The remote info protocol does not export learned routing rankings or Commander
selection. The drilldown explicitly labels capability grouping and that missing
ranking scope; it never substitutes the local commander's rankings. It uses
existing authenticated, CSRF-protected SSH/mTLS inspection with no browser
connections to remote URLs. Remote protocol expansion for exact learned-grid
parity remains outstanding.

Real Chromium checks cover bottom positioning, equal column widths and card
height, gold animation, drilldown, injection-safe text, mobile overflow, empty
membership and unavailable hosts. Mobile screenshot inspected. Full validation,
normal GitHub push and safe idle deployment remain required.

## 2026-10-02 — Router Commander label

Renamed the routing-grid heading from Commander / brain to Router Commander.
This label change awaits the same validated idle-boundary UI rollout.


## 2026-10-03 — Feedback API error and capacity responses

Spark source-review batch0056 identified missing retry hints and masked history-service failures. Feedback history and revision capacity responses now include Retry-After: 1. History retains404 for app.ErrAdmission but returns sanitized500 feedback_failed for unexpected service errors. Regression tests verify both capacity paths avoid service invocation and storage details do not leak. Focused API feedback race tests and vet pass. Full make check and normal push are serialized behind Router Commander label validation; this change is not deployed. Full source review and remote-only federation remain incomplete.


## 2026-10-03 — OpenAI deadline error classification

When an admission/unsupported-harness error also matches an expired deadline, the nonstreaming API already prioritized HTTP504/deadline_exceeded but retained invalid_request_error. Reset its type to server_error consistently. A regression covers joined deadline/admission and deadline/unsupported errors. Focused race tests, vet and source checks are required; full make check/normal push are queued behind feedback-api-capacity. Not deployed; broader source review remains incomplete.


### 2026-10-03 — Browser feedback receipt recovery

A durable feedback append followed by a later revision could leave the original browser operation unable to recover its pending receipt: the handler compared its feedback ID only with the latest history entry. Receipt construction now locates the operation's exact entry and uses its original revision. New regression first reproduced `browser mutation unavailable`, then verifies recovery, identical replay and preservation of the later revision. Full validation and normal push remain queued; no deployment claimed. The separate deep session follow-up replay candidate remains under investigation.


## Installed macOS NexusRouter path migration

Added an offline migration for the explicitly configured DarwinRouter skill
store and associated data/service paths. The canonical directory becomes
Application Support/NexusRouter; skills and SQLite files move in place, and a
legacy directory alias retains shared process/resource guard identity. The
launch agent adopts com.nexusrouter.live-test, nexus and NEXUS_ environment
names. Existing destinations, loaded services and open data files fail closed;
private rollback evidence is retained. Regression tests cover inode/data
preservation, path rewriting, permissions, environment migration and refusal
without changes. Live dry-run passed. Full make check and normal push are queued
behind browser-feedback-recovery. The installed path has not yet changed:
application is explicitly gated on full validation and a reconciled idle rollout.


## Unified ~/.NexusRouter installation correction

The user superseded the Application Support-only rename: source, associated
worktrees, skills, pairing configuration, executable and runtime data now have
one canonical parent, ~/.NexusRouter. Added a path-only inventory and guarded
offline consolidation preserving data inodes and legacy references. CLI config
and browser approval prefer the new home; the old migration command refuses
application. Regression tests verify longest-path rewriting, preserved skills,
private configuration and service environment migration. Live application and
full validation status are tracked in the deployment evidence; no completed
migration is inferred from the dry run.


### Local consolidation applied, 2026-10-03

Paused dispatch and preserved successful Muse0105 before stopping the Mac
service. Verified zero Mac queued/running submissions and both hosts' active
reservations. Moved the primary checkout, 29 associated worktrees, skill store,
pairing configuration and runtime data under ~/.NexusRouter; moved356 related
review/resource artifacts into resources/. Verified159 non-configuration live
data files retain both SHA256 and inode identity. Installed the existing fully
validated runtime executable at bin/nexus without changing its bytes; canonical
service restarted healthy and mTLS receipt lookup passed. CLI preferences in
this source change still await the normal validation rollout. Legacy locations
are compatibility aliases, not separate stores. Interrupted validation logs
were preserved, gates restarted, and review resumed at Muse0106 with Qwen0004
still blocked. Full check/push for these source changes remains queued.

## 2026-10-03 rollout read verification

Live rollout verification reproduced two read failures. Task summaries incorrectly imposed the 10,000-event page bound on total task sequence; a stored 10,871-event stream caused the entire running-task list to fail. Summary SQL and validation now accept positive int64 sequences while retaining bounded pages and metadata checks. An existing private Skills directory without catalog.json returned an OS not-exist error rather than the library sentinel; BrowserSkills now presents the empty inventory without creating files.

Both regression tests failed against b845532 and pass with these changes. Focused task-list/Skills race tests passed. Full make check/push and follow-up deployment remain pending. Remote-only jobs federation and exact remote ranking/Commander parity remain outstanding. Muse/Qwen review remains stopped by user.

Full rollout-read validation caught a stale sessions contract test that rejected sequence 10001. Updated it to reject zero and added explicit 10871 acceptance coverage; the complete sessions race suite passed. Failed validation evidence is retained in resources; no push/deployment occurred. Full validation is restarted for the corrected commit.

## 2026-10-04 Codex CLI compatibility

Installed Codex CLI 0.159.3 differed from the 0.153.4 launch profile: 152 feature rows and a removed dotted guardianv2.thread_context feature. Added an exact version profile retaining the prior profile, all strict launch controls, and unchanged tool-name validation. Read-only health discovery now accepts bounded, structurally validated account/updated notices while account/read remains authoritative. No execution-path notification rules were relaxed.

Live HealthModels and checked-launch probes pass without starting a thread, turn, or inference. Complete codexbridge/codexrpc race suites pass, including malformed and excessive notification cases and unsupported feature metadata. Full validation/push and deployment remain pending. Remote jobs/rankings parity and historic task reconciliation are still outstanding.

### 2026-10-04 — Caller-owned remote active jobs

The Workboards Active jobs panel now reads paired remote task inventories using the existing CSRF-protected inspection endpoint and only peers granting inspect. It shows queued/running caller-owned requests, excludes terminal requests, labels host and observation time, and validates instance/cursor/order before rendering. Four bounded workers scan at most ten pages per host; truncation or remote failures are explicitly incomplete and do not suppress local results. This is a live caller-scoped traversal, not global host inventory. Focused browser contract tests cover permission scoping, rendering, and malformed host responses. Full validation and deployment pending. Exact remote learned rankings/Commander parity and historic local running-head reconciliation remain unfinished.

### 2026-10-04 — Remote inventory store reuse
Remote inventory first page took 15.21 seconds on Spark, beyond the browser's 10-second inspection deadline. Remote SDK status calls used a distinct standalone service and ran a database open/quick_check for each request. The serving backend now binds status reads to the dispatcher-owning service, preserving its store identity validation and avoiding repeated full database checks. Callback errors propagate without fallback. Focused regression verification and full validation precede deployment; live latency improvement remains unverified. Remote ranking parity and historic task reconciliation remain outstanding.

### 2026-10-04 — Scoped inventory prerequisite for remote rankings
Local inventory now has a scoped collection path that avoids unpermitted providers and removes unpermitted model names. An empty scope makes no discovery requests; the existing local path retains unrestricted local inventory behavior. A focused race test verifies traffic isolation, output filtering, and local compatibility. Remote ranking/Commander wiring and parity are not yet implemented. Full validation is pending; no runtime deployment is needed for this unused prerequisite.

### Pending implementation batch — validation explicitly stopped
Remote policy preview now scopes health and inventory discovery before scoring, transports bounded rankings and Commander identifiers, and renders them in the remote modal. Connected-system hostnames refresh with authenticated info; connectors share specialist branch geometry.

Managed vLLM adds explicit runner trust permission, fixed systemd-unit start/stop/status, idle submission/task/reservation checks, start-time RAM/thermal admission, and Settings controls. It reuses the OpenAI-compatible provider. Spark unit/config fragments are prepared separately; no unit or runtime configuration has been installed or started. The unit is operator-owned and must match the configured model/memory policy. Focused tests for new contracts are authored but not run, per user instruction. Full tests, build, push, deployment and live verification remain stopped.

Historical reconciliation remains unresolved. One historical task has an unreleased writer lease and uncertain effects; the existing read-only recovery contract cannot prove a safe terminal outcome. No runtime history was altered or deleted. Two terminal-submission/task mismatches and the other historical heads still require supported reconciliation. Do not label the rollout complete.


## Hybrid remote delegation (2026-10-04)
Implemented explicit bounded local Commander delegation alongside default direct remote execution, permission-scoped specialist IDs, persisted deadline/call/depth bounds, and dispatch form controls. Reuses worker cancellation and durable result events. Cloud Commander assignments are intentionally unavailable pending enforceable aggregate spend accounting. Tests authored but not run; no validation, push, deployment or inference performed. See hybrid-remote-delegation.md.


## Dedicated Active Jobs page (2026-10-04)
Moved Active Jobs from Workboards to /app/active-jobs with primary navigation. Local and caller-owned remote jobs have separate counts, empty/error states and independent refresh loops; remote rows identify their host and link to existing Settings request controls. Validation remains stopped; not tested or deployed.


## Active job descriptions and detail cards (2026-10-04)
Job rows use bounded recorded user-instruction excerpts from the redacted presentation API, with metadata fallback when unavailable. Native dialog shows host/state/IDs/timestamps/instructions, full-conversation link for local jobs and existing authenticated status/result/cancellation controls for remote jobs. Remote inventory supplies only caller-owned bounded presentation excerpts; no raw tool/system content. Queued submissions without task history cannot yet supply descriptions. No tests or deployment performed; validation remains stopped.


## Chat descriptions (2026-10-04)
Chat list and conversation headings use concise redacted user-instruction excerpts, loaded with four bounded concurrent requests and cached in memory. IDs remain in URLs and tooltips. Missing/inaccessible history is explicitly unavailable. No inference or validation suites; deploy per standing user authorization.

## Chats, Workboards and Settings UI QA (2026-10-04)
Reproduced and fixed Workboards clearing its loaded list/cards before a refresh succeeded. Validated replacement snapshots now swap atomically; failed refreshes retain visible content and show a stale-data warning. Pagination refresh ignores superseded cursors. Chat list reconciliation also retains content until a replacement arrives. Settings preserves drafts during manual refresh and conflicting saves, retains loaded settings after read failures, and bounds requests with the shared timeout. vLLM host selection is disabled during its in-flight action. Responsive form constraints prevent narrow-screen overflow, and the transcript has a minimum visible height with scrolling for longer controls. Chat description rendering is split into its own served, digest-tracked asset.

QA: complete webui and internal/webuiapp suites passed with the race detector and Chrome required (14 real Chrome tests). Added failed-refresh/recovery coverage for Chats/Workboards, extended Settings draft/conflict/failure checks, and tested Chat/Settings widths 319, 390, 1024, 1440 px. Existing browser coverage includes board CRUD, filters, details, movement, keyboard/focus and inert hostile content. Updated stale test fixtures for the dedicated Jobs route and hybrid dispatch controls. Tests use synthetic data; no inference or live task mutations. Full repository make check and GitHub push were not run; the prior long validation stop remains in force outside this explicitly requested UI QA. Deployment follows the user's standing authorization, with idle checks and backups; live post-deployment results are recorded separately under ~/.NexusRouter/resources.

## Inspector in-place refresh (2026-10-04)
Removed clear-and-rebuild polling from the read-only Inspector. Health/resources/usage detail rows are keyed by label; model, route, tool and audit rows are reconciled by identity. Unchanged text is untouched and changed text updates its existing text node. Loading notices only appear on initial load; successful polls do not toggle loaded sections. Failed requests retain the last values with an unavailable notice, and overlapping global refreshes are coalesced. A task change still clears the old task's details. Real Chrome regression verifies stable row/text-node identity, zero child-list mutations, delayed/failure continuity and retained Inspector scroll position. Race-enabled webui/internal/webuiapp suites passed; final focused Inspector/embedded-asset checks passed after the empty-state adjustment. No inference or full repository validation resumed; deploy under standing authorization.

## Evidence-based job status (2026-10-04)
Active Jobs no longer equates a durable `running` task head with live execution. A content-free read-only observation joins terminal submission outcomes and current task/submission leases. Terminal task/submission evidence takes precedence; absent or expired ownership is explicitly unknown/needs attention. Historical heads are preserved with their recorded state and separate current status/evidence. Fresh live audit found one failed submission, one canceled submission, three unconfirmed heads, and zero active execution leases (one expired unreleased writer lease retained).

Rows and open detail-card status/evidence now update in place. Confirmed-running local chats receive event-triggered reconciliation (bounded to 16 streams); local/remote polling fallback is two seconds plus request latency, with normal error backoff. No claim of zero-latency remote push. Source incompleteness/unavailability remains explicit. Relevant race-enabled telemetry/app/session/CLI tests and Web UI/API tests passed; the new real Chrome automatic row/dialog update regression passed after correcting its selector to target the job dialog rather than the existing approval dialog. No history repair, lease release, inference, scheduled validation, full make check, or GitHub push.

## Dismiss unresolved historical jobs (2026-10-04)
User requested removing the three unresolved historical jobs from the jobs board. Added host/database-scoped, exact-task-sequence dismissal metadata under canonical resources; only unknown execution observations are hidden. A new event or renewed execution makes them visible again. No task events, submissions or leases are modified. Focused dismissal/active-jobs/asset tests passed; no full validation or push.

### 2026-10-04 browser chat smoke QA

A real browser exact-response chat exposed admission rejection: response-contract reminders introduced a second initial user message, which the Codex coordinator correctly rejects. Keep the reminder inside the current user message without mutating the original request. Focused response-contract race tests include coordinator admission without launching inference. Live retest pending. Full make check and push remain stopped by user.

Browser smoke follow-up: coordinator execution failed on the observed transcript_v2 deprecation notice from the pinned Codex CLI. Admit only that exact notice when the feature was verified; retain rejection of unknown notices. New-chat navigation now clears prior submission navigation intent and stops its timer. Focused compatibility tests pass; browser regression and live retests pending.

The live task protocol also emits account/updated during turns. Reuse bounded account-notice validation on checked sessions, discard informational metadata without granting authority. A bounded diagnostic now completed a real coordinator turn; final browser tests pending deployment.

### 2026-10-04 stable chat refresh and follow-up latency

Background history/snapshot reconciliation now reuses keyed message nodes and preserves reading position; chat-list rows retain descriptions and nodes. Loaded content no longer gains transient loading notices; chat titles reserve stable space. Completed task state clears stale submission-running text. Browser regression verifies node identity and scroll anchoring, including delayed/failed refresh. Browser follow-up and session-list reads now borrow the serving store rather than repeatedly opening/checking the full database under a five-second deadline. Focused backend race tests and full WebUI/API race tests with Chrome passed. Live verification pending; full make check/push remain stopped.

Live QA found task-context refresh also cleared controls and feedback before each read, briefly disabling input and moving panels. Preserve current panels while pending, reconcile only changed data, and disable actions on read failure without clearing displayed data. Controls and feedback now borrow the serving store; unchanged control data avoids repeated approval loading. Chrome regression asserts no composer disable flashes and panel retention during refresh.

### Status and model inventory separation (2026-10-04)
Moved the read-only Inspector out of Chats into /status, retaining per-task inspection through the Status link. Model detail rows live only on Models; Status omits individual model health rows. Models now includes permission-scoped remote host inventory, live hostname updates, per-model observations, explicit unknown/unavailable states, and retained disclosure elements across successful refreshes. Remote inventory never dispatches inference. Focused browser coverage exercises separation, permission denial, refresh identity and failed inventory. Full validation and push remain stopped at user request; targeted tests and idle deployment recorded in resources/status-models-*.

### Cron inspection (2026-10-04)
Added /cron with separate local and remote NexusRouter interval schedules and an operating-system schedules panel below. NexusRouter entries report configured enabled state and intervals, never invented execution/next-run timestamps. The remote-only daemon reports no NexusRouter interval supervisors because it starts none. OS inventory reads launchd calendar/interval/startup definitions on macOS, system/user systemd timers on Linux, and readable cron definitions. It excludes commands, arguments and environment values, is bounded, performs no writes, and explicitly reports private-account/permission/runtime-state limitations. Remote OS reads require existing inspect permission, independently of model info. Older hosts are unavailable rather than empty. Targeted tests cover safe projection, authenticated inspection, and browser layout. Full validation/push remain stopped by user; idle deployment evidence is under resources/cron-page-*.

### Cron readability (2026-10-05)
Cron now uses the Routing Grid palette, separate local/remote panels, structured cards with enabled/disabled badges, human-readable intervals and localized next-run times. Stable keyed rows retain scroll and DOM during refresh. OS host lists remain independently scrollable. Presentation-only update; no scheduler policy changes.

### Shared Routing Grid appearance (2026-10-05)
Applied the Routing Grid palette and panel/control styling across Chats, Workboards, Active jobs, Status, Models, Skills, Stats, Settings, dialogs, navigation and browser connection. Preserves existing layout, responsive rules, DOM updates and semantic error/warning colors. CSS-only change; no task execution or settings changes. Targeted browser checks and deployment evidence in resources/shared-theme-*.

### Cron AI usage labels
- Built-in schedule metadata now distinguishes operations that can invoke models (workboards and skill learning) from deterministic maintenance. Cards display capability independently of enabled state; this is not measured token usage.
- Local and remote cards consume the same metadata; older hosts and OS entries without evidence show unknown, never infer no AI from script execution or job names.
- Focused contract and read-only inventory checks; full validation and push remain stopped by user.

### Code and functionality QA (2026-10-05)
- User requested full QA, authorizing a new full check for these changes; stopped review supervisors and scheduled automation remain stopped.
- Reproduced live completed-chat follow-up rejection: application intake writes envelope version 8 while telemetry branch/resume parsers stopped at 7. Shared version constant now keeps readers aligned, preserves legacy versions and rejects future versions. Invalid intake now returns a definitive admission rejection instead of misleading retryable 503/unknown outcome.
- Fixed Status task inspection starvation when refresh overlaps a slow response. Concurrent reads for the same task share the pending operation while task changes retain race protection.
- Cron retains prior observations with a stale warning on transient remote inspection errors; authorization revocation still clears data. OS crontab environment assignments with whitespace around '=' are excluded from schedule metadata.
- Focused regression checks and full-suite/deployment/live QA evidence are recorded under resources/qa-20261005-*; final completion requires successful full check and live retest.

### In-chat tool approvals (2026-10-06)
- Tool requests now appear as stable chat message cards, including exact scope/proposals and inline Allow once, Deny, and Revoke controls. Only a validated, committed server state is presented as recorded; unresolved outcomes continue using existing reconciliation controls. Free-text replies grant no authority.
- Reuses authenticated CSRF-protected, revision-fenced, idempotent approval mutations. Existing transactionally stored records retain attributed decision actor/time and request identity; receipt retry regression verifies decisions are neither lost nor duplicated.
- Browser regression covers inline approval and revocation, stable nodes, no modal dependency and recorded result rendering. Full check from prior QA failed on outdated envelope-version and route-guard test expectations; corrected both to match current contracts. New combined full check required before normal push/deployment.

### Remove redundant approval panel chrome
Removed the separate Tool approvals heading, count badge, divider/padded panel and empty-state notice. Only actual approval messages or a compact inspection error occupy conversation space. Browser regression verifies inline decisions remain usable and an empty approval container has zero height. Prepared in an isolated checkout while the prior rollout remains validation-pinned.

### Logging inventory page
Added authenticated read-only /logging and /api/v1/logging. Cards describe configured runtime/usage stores, detected installation output files, known collector locations, operator QA artifacts and exporter state. Lists record categories and coverage limits, never log contents, credentials, or private exporter endpoints. Existence is explicitly not health; optional/missing stores stay distinguishable. Stable DOM refresh and narrow viewport covered in Chrome; metadata-only/no-file-creation and authentication/GET-only tests cover the server boundary. Remote-native file inventory is not queried: remote records shown here are locally collected replicas.

### Startup recovery validation synchronization
The startup recovery regression closed the dispatcher after an unrelated control submission completed, potentially canceling the independent reconciler before its assertion. Wait for the original submission to reach failed before shutdown, retaining all lease, result and exactly-once provider assertions. Prior full-suite failure evidence remains in resources/logging-page-full-check.*. Corrected full validation pending.

### Approved NexusRouter branding
Saved the selected Grid Runner/Neon Outline artwork under docs/branding and added its transparent N to the top-left website header with fixed dimensions and decorative alt text. Logo edits are isolated from the running recovery validation. Deployment pending.

### DNS logging levels
Settings now persists Off/managed/full DNS logging with active-versus-saved restart semantics. Managed policy transports emit private daily structured resolver records without request paths/headers or fabricated packet/task attribution. Full mode retains managed records and explicitly reports privileged capture as unverified. An operator-run, root-only port-53 capture helper and coverage documentation are included; system-wide plaintext capture is not complete encrypted-DNS/process-attributed monitoring. Live privileged capture remains unqualified because neither host grants administrative access.

## Direct subprocess auditing
NexusRouter entry points now enable private daily launch/exit audit records, and all existing direct runtime subprocess execution sites use the shared logger. Logs include redacted argv and are inventoried on the Logging page. Targeted lifecycle, concurrency, redaction and launch-failure tests cover the audit boundary. Descendants created inside external programs and systemd/launchd remain outside direct-launch coverage and require privileged OS tracing; no complete process-tree claim is made.

## Logging storage measurements
Logging cards expose measured bytes and stored entry counts, with physical-file deduplication in page totals. SQLite size includes WAL, SHM and rollback journals; entry counts sum user-table rows, while text/JSONL counts use lines. External exporters and mixed build artifacts are excluded. Requests use a three-second count budget and a 64 MiB per-text-file scan limit; unknown counts are explicitly partial, never substituted with zero. Fixture and browser tests cover database/text counts, hardlink deduplication, partial measurements and stable card refresh.

## Bounded automatic commander consultation
Added peer discovery and remote assignments through delegate/delegate_batch, sharing the parent's existing call budget and journal. Recorded dispatch, caller-scoped status, deadline and cancellation preserve route identity and prevent automatic duplicate delivery. Consultation protocol v2 authorizes only the destination's configured commander, disallows recursive tools, and admits declared zero-cost models; private/cloud peer boundaries are rechecked. Paid-model aggregate reservations, arbitrary multi-hop cooperation, and shared project state remain unimplemented. Outbound credentials and explicit peer permissions are required on each initiating host.

## Headless settings menu

Added `nexus settings --config PATH` / `nexus config menu` with schema-derived sections
and all configuration fields, staged edits, full config validation on save, private
backups and atomic replacement. Environment overlays are intentionally not persisted.
Runtime service controls and pairing remain separate commands. Structured collections
currently use JSON entry rather than per-row forms. No automatic service restart.

## Chat host mentions

Added leading `@hostname`/`@peer-id` routing with permission-scoped paired-host
lookup, popup selection, arrow/Enter/Tab completion and Escape dismissal. `@local`
uses the existing local chat route. Remote tasks require an explicit permitted
zero-cost local model; use existing recorded dispatch and status/result/cancellation
controls. Unknown hosts and unavailable destinations never fall back to local work.
Recovery identity is preserved in the URL before sending; uncertain dispatch is
not replayed. Remote requests are independent jobs, not resumed local conversations;
existing chat history is not transferred. Full remote conversational history and
persistent destination across separate chats are not implemented.

## Routing Grid controlling commander

Remote cards display the authenticated querying commander's reported hostname and
registered endpoint IP when that peer has dispatch authority. The destination
constructs this metadata from its permission-scoped trust relationship; other
peers are not enumerated. Hostname is authenticated-peer-reported metadata, not
DNS attestation. This labels paired control authority, not ownership of an active
job. Older hosts explicitly show “not reported.”


## Mac memory controls (2026-10-06)
Mac hosts default to a 100% RAM allowance and cancel owned local model requests when measured swap grows more than 4 decimal GB from execution admission. Settings exposes both limits; restart activates changes. One-second polling cancels provider contexts, not shared server processes, and cannot attribute host-wide swap growth to individual processes. Missing production swap observations fail closed. Linux memory policy is unchanged. No real memory exhaustion is induced in QA.

Daemon startup can reconfigure a persisted host policy only in an atomic transaction with zero active reservations. Prior reservations remain intact, and handles holding the previous policy are fenced. A live Mac mini deployment exposed the previous immutable-policy startup conflict; the idle transition fixes settings activation.


### Mac backend-managed Ollama admission
Opt-in `hardware.mac_backend_managed_memory` lets loopback Ollama own Mac model residency/reclamation instead of charging cold RAM against already-reduced free RAM. Physical percentage ceilings, aggregate reservation estimates, concurrency, thermal/swap pressure and per-execution 4 GB default swap-growth cancellation remain. Durable claims record this policy explicitly. Other platforms/providers keep strict admission. Cancellation stops the owned request; it is not a kernel memory cap or authority to unload a shared server. Hermes installed inference path delegates loading to Ollama and configures num_ctx rather than pre-reserving host RAM. Benchmark quality and normal-routing transfer still require live verification.

Backend-managed memory now defaults on for built-in loopback Ollama/OpenAI-compatible local servers, including vLLM, across Mac and Linux. Set `hardware.backend_managed_memory: false` for strict free-RAM admission. Remote endpoints and custom provider factories retain strict accounting. Spark retains its 8 GiB physical reserve and configured percentage cap; backend-managed Linux executions now cancel on swap growth above 5 GiB or lost swap telemetry. Mac retains its configured 4 GB default. Cancellation is request-scoped, not a promise to terminate server-side model loading.

## Dependency inventory page (2026-10-06)
Added authenticated read-only /app/dependencies with bundled Go runtime and transitive build libraries, optional tools discovered on the service PATH, and configured provider/harness executable checks. Stable card refresh and narrow-layout browser coverage, shell manifest review, API authorization/method checks and metadata/cancellation test. Isolated Python packages and remote-host inventories are explicitly unverified, not falsely labeled absent; package presence does not establish GPU compatibility. No automatic installation or model execution.

## Thirty-minute execution default (2026-10-06)
CLI runs, default daemon submissions and default HTTP provider requests now allow 30 minutes. Explicit provider/daemon overrides remain respected; parent cancellation and memory safeguards remain active. Targeted timeout configuration and provider override tests verify behavior; no full suite claimed.

## Muse review: retain swap guard and release failures (2026-10-06)
Confirmed a cleanup error could be masked by swap cancellation. Combined errors with errors.Join while retaining finish-before-release ordering and exactly-once cleanup. Targeted swap guard and cleanup tests passed with race detector; go vet internal/app passed. Deployment deferred while Spark reviews are active.


### 2026-10-07 submission cancellation fixture
Corrected RunSubmission test resource fixture from1000-byte synthetic RAM to64GiB total/56GiB available with known zero swap. Original isolated cancellation test failed before provider admission; same test now passes. All TestRunSubmission tests pass with race detection. No production behavior changed; no deployment needed for this test-only correction.


### 2026-10-07 settings shape validation
Reproduced panic when a config section edited by the settings writer is a YAML sequence instead of a mapping. Reject all seven edited section shapes before mutation. Regression checks rejection and unchanged file contents. Full internal/config tests pass with race detection; go vet and diff checks pass. Deployment pending idle boundary.

### Benchmark objective attribution correction
Added a separate trusted-evaluator correction policy for originally misattributed user feedback. It preserves original and revised records, verdict, scope and all measurements, and retains one sample. Subjective feedback cannot create objective evidence; objective evidence cannot be downgraded. Revision/history/context/observation readers recognize the correction. Targeted race regressions and vet passed. Deployment and the Mac mini269-record import/routing verification are pending; older readers must be upgraded before corrections are written.

### October7 code QA follow-up
Confirmed and fixed settings snapshot/digest inconsistency under concurrent atomic file replacement, and false dirty detection for displayed memory defaults that blocked clean settings refresh. Added snapshot regression and reviewed changed asset digest. Corrected remote integration fixture RAM and missing swap metadata; runtime safeguards unchanged. Configuration,remote,routing,evaluation,and WebUI race suites passed; targeted application ranking/settings boundary tests and vet passed. Not a full repository suite or exhaustive review.

### Browser UI QA — 2026-10-07
Live browser checks completed local chat and explicit Spark/Mac mini mentions with exact expected replies; exercised workboard/card creation, card details/list presentation, model disclosure, status refresh and navigation. Fixed narrow chat-list min-height overflowing its grid row, remote host refresh resetting a still-permitted model selection, and initial Chats flash on non-chat routes. Full webui package race tests passed; this is scoped UI validation, not a full repository gate. Service start/stop, pairing/access changes and destructive operations were not invoked on production for QA.

UI follow-up testing also reproduced a Codex protocol failure: a checked feature deprecation notification can arrive before thread/start responds. Admit only verified, bounded deprecation notices at that boundary; retain rejection of other pre-thread messages and cap notices at 16. Codexbridge race tests and supervised synthetic live text/tool-history imports pass. Broader Codex/continuation tests exposed seven outdated worker fixtures (8 GiB total equaled reserve, swap unknown); corrected test-only capacities and all previously failing cases pass under race. Production memory policy is unchanged. Failed UI follow-up evidence is retained for comparison with the deployed fix.

## 2026-10-07 model-use switches

Added persistent, runtime model-use policy and accessible switches on local/cloud and remote model cards. Local policy rejects new explicit admissions and excludes automatic routing candidates; remote switches restrict this UI host's remote client, without changing peer permissions or stopping active work. Unconfigured discovered models show a disabled control requiring configuration. Policy uses a locked atomic sidecar beside the task database; malformed policy fails closed. Checked configuration/Web UI/remote race suites, focused app routing/health/evaluator tests, explicit denied admission and authenticated mutation tests, and vet. Live browser toggle/persistence verification follows deployment. This is change-scoped validation, not a full repository suite.

## 2026-10-07 dependency host groups

Dependencies now display stable hostname sections for this host and paired hosts with inspection permission. Missing tools use orange vertical accents; unavailable/environment-dependent checks use amber and retain their explicit status. Added a bounded remote dependency inspection endpoint without expanding peer permissions; older/offline hosts show unavailable. Web UI, remote protocol and browser API race suites passed, along with focused visual/refresh, hostname, permission and metadata tests and vet. Live three-host display verification follows deployment.

## 2026-10-07 Routing Grid host IP

Connected Systems cards now show a separate Host IP from the paired endpoint, preserving the distinct controlling commander address. Hostname-based endpoints explicitly report that their IP is not supplied rather than guessing. Web UI race suite passed, including both fixture host IP labels; live verification follows deployment.

## 2026-10-07 inline model switch

Moved model switches beside the model-name header for local, cloud and remote cards. Switches remain separate interactive controls from disclosure buttons; feedback stays below the header. Web UI race suite passed; live layout verification follows deployment.

Model switches now precede each model name visually and in DOM order; targeted Web UI checks and live deployment verification recorded separately.

Remote model cards reuse local card layout classes, left switches, provider subtitles, badges and accessible disclosure buttons. Details update in place and retain expansion during refresh; remote presence is not labeled health.

Remote model inventory now transports the permission-scoped local ModelInspection metadata and displays local-equivalent details and badges. Older hosts explicitly retain unknown details. Host/model identity and contract validation protect the transport boundary.

Cloud catalog discovery uses authenticated configured Codex/API providers with bounded concurrency and timeouts. Discovered models remain unconfigured/access-unverified; no prompts or auto-enablement. Scoped remote projections and local-only mode do not broaden discovery. Partial discovery is labeled.

Models page provides Set as commander for configured enabled chat models, active commander badge, and explicit restart-required save feedback. Uses existing digest-checked settings writer and whole-config validation; other settings saves preserve commander selection.

## 2026-10-11 — Remote admission recovery

Remote serve now queues and reconciles through the dispatcher-owned application service rather than a second SDK service that reopens/revalidates task storage per submission. An authenticated `remote recover-status` operation checks the exact original payload, caller, destination and key without creating work; it repairs an acknowledgement-lost ownership binding or reports not admitted. Unknown lookup/storage failures remain uncertain. Recovery does not select a different model or authorize a new request identity.

Campaign recovery: the unbound request had no exact-key submission; a fresh authorized same-model recovery is progressing. Earlier monitoring incorrectly treated absent port 7788 as remote service failure; the remote router listens on 9443 and was running. Admission audit spanned the fixed 20-second handler timeout. The precise historical database wait/validation timing cannot be reconstructed without additional instrumentation; source establishes the separate-service reopen path.

Validation results and deployment details are recorded in docs/validation/2026-10-11-remote-admission-recovery.md. Linear requirements remain unavailable pending connector reauthentication. This is not a full MVP or exhaustive QA completion.

Remote recovery deployment verified on Spark at an idle boundary (source acce2efc): original expired request now explicitly reports not admitted, router info available, and campaign Qwen batch434 running. Worker resumed with bounded exact-envelope reconciliation; no model/trust changes. Previous executables retained for rollback.

QA checkpoint 2026-10-12 10:02 UTC: primary pass terminal, 629/634 reports delivered with five missing reports and two truncated-report quality gaps. Cross-review 1/140 delivered, second running. Additional schema candidates await reproduction; no exhaustive verification claim. See docs/qa/2026-10-09-spark-nexusrouter-findings.md.

QA campaign terminal2026-10-12 22:42UTC: primary629/634 and cross139/140 reports delivered. Five primary missing, one cross canceled, known truncated-report gaps retained; candidate reproduction remains incomplete. Operational admission recovery fix verified/deployed earlier; no exhaustive MVP validation claim. See docs/qa/2026-10-09-spark-nexusrouter-findings.md.

## Campaign follow-up reliability fixes — 2026-10-12

Reproduced and fixed two campaign candidates: skill regression monitor retained a stale error after successful checks, permanently degrading health and Close; sentence splitting read the first byte of Unicode whitespace, merging visible instructions. Monitor now clears the prior error under its existing lock before recording the latest result, so health can recover. Sentence splitting decodes the next rune. Regression tests failed against the preceding source and pass with the fixes.

Reviewer reported-output overrun allegation was not confirmed: the provider/reviewer boundary already rejects the test overrun before producing measurements. No output-budget relaxation or replay behavior changed. Schema, frontend, configuration/privacy and other campaign hypotheses remain unverified; this checkpoint does not claim exhaustive campaign remediation or complete MVP. Linear requirements remain unavailable pending connector reauthentication. No service deployment performed.

Validation on this source state: go test -race ./responsecontract ./internal/app -run 'TestInstruction|TestSkillRegression|TestWorkboardCandidateReviewer' -count=1 passed (app106.6s); full responsecontract tests passed; go vet and go build ./responsecontract ./internal/app passed; gofmt and git diff --check passed. This is targeted validation, not a full-suite pass. No embedded browser assets changed.

## Further campaign validation — 2026-10-12

Confirmed published model-inspection schema rejected runtime-valid unavailable pages: refresh_interval_ms required zero in the unavailable branch but the base required at least5000. Fixed base to permit zero and retained minimum5000 in available branch. New runtime/schema parity reproduction failed before fix and passes after. Public board block/unblock schema allegation rejected as runtime vulnerability: these actions are excluded from the base public action enum and deliberately proof/worker gated; do not expose them by relaxing public schema. Context WorkingTier quality refinement remains a contract hypothesis (selector explicitly favors smallest accurate safe tier); no unproven policy-floor change. Many earlier model claims were rejected by actual callees or supported Go version; remaining candidate reproduction is incomplete.

Validation: targeted webui inspection/published schema tests, go vet ./webui and go build ./webui passed. Linux ARM64 CGO-disabled cmd/nexus build passed. Earlier a41fba20 monitor/Unicode fixes passed race-enabled targeted app tests, full responsecontract tests and affected static/build checks. No browser executable assets changed, so no layout change or asset manifest update. Targeted validation only, not full make check. Spark read-only aggregate idle checks found zero queued/running submissions and tasks before deployment; router and dedicated Ollama service active.

Deployment verification limitation: uploaded Linux ARM64 artifact for f3661aa5, verified remote SHA2562ea8f80879d068225538732bc4c14ee700cd7191b1fdf2bcaf040af07d6632a5, preserved previous executable, and restarted only nexusrouter-remote.service at confirmed idle boundary. Router and Ollama units active, but authenticated remote info remained unavailable in two checks. Rolled back atomically to previous executable and restarted router; the same remote info failure persists after rollback. Therefore new fixes are NOT retained as deployed, and service health cannot yet be claimed verified. No inference dispatched, no credentials/trust/model changes. Diagnose startup/remote-info failure before retrying deployment; prior binary backup retained.

## ComfyUI connector — 2026-10-13

Implemented explicit-endpoint Go client and `nexus comfy` commands for service/node/queue inspection, API workflow submission, prompt status/wait, output download and exact-ID pending deletion. Private exclusive write-ahead receipts block duplicate dispatch across crashes/concurrent callers; ambiguous delivery remains uncertain rather than retried. Observation deadlines preserve remote work, downloads cannot overwrite files, redirects and unsafe output references are rejected. Documentation and a lightweight image/resize smoke workflow included.

Race-enabled connector/CLI boundary and failure-path tests passed, along with affected vet/build checks and Linux ARM64 executable build. Live Spark ComfyUI tests passed for two color images, image resize, downloads/PNG decoding/pixels, replay blocking and invalid-node rejection. See docs/validation/2026-10-13-comfyui.md. Targeted checks only; no full-suite pass claimed. Linear remains unavailable pending reauthentication.

This is CLI/Go-client control, not automatic model-loop tool registration or web UI integration. Image uploads, automatic uncertain-request reconciliation, shared GPU admission and diffusion model benchmarks remain unimplemented. ComfyUI services, models, trust and existing NexusRouter daemon were unchanged during tests. No complete MVP claim.

Additive installation completed after GitHub backup: separate `nexus-comfy` commands on workstation and Spark, preserving existing `nexus` binaries/services. Spark artifact hash was verified; installed ARM64 command passed info/queue and submit/wait/download of a fourth 24×40 PNG. This does not expose the connector through the running daemon or model loop. See installation evidence in the validation report.

## ComfyUI approved chat and authenticated web controls — 2026-10-13

Added disabled-by-default operator configuration, endpoint/receipt-directory redaction, shared private job service, local model-loop tools and terminal approval previews. Queued browser chat exposes exact workflow/cancellation proposals and waits through existing durable decisions before dispatch. An authenticated ComfyUI page submits API-format graphs, recovers saved references, observes jobs, previews/downloads images and removes specific pending jobs. Browser mutations require the existing signed-in same-origin CSRF authority. Neither caller nor model selects a host/path; cloud/child execution authority stays blocked. Same-key graph repeats observe receipts; different graphs conflict. Disabled configuration encoding preserves previous identity.

Verified race-enabled scope/approval/recovery boundaries, real Chrome layout/interaction, published-schema parity, native/Linux ARM64 builds and live Spark browser-adapter submission/download. See docs/validation/2026-10-13-comfyui-chat-web.md. Two unrelated broad regression failures reproduce on unchanged parent source and remain documented; no safety assertions were weakened. No full make check claim and no complete MVP claim. Linear requires reauthentication. Existing daemon/configuration remains unchanged; opt-in activation needs an idle restart with the updated executable. Shared GPU scheduling, uncertain-delivery auto-reconciliation, uploads and audio/video previews remain gaps.

The `9155d222` executable checkpoint is backed up on GitHub and installed as the separate native/Spark `nexus-comfy` commands, with previous commands retained and ARM64 hash verified. Queue inspection passed from both installations. Existing daemon/configuration was not replaced or restarted; the documented opt-in activation remains an operator deployment step.

## 2026-10-13 — Extensive ComfyUI QA

Reproduced and fixed lost-response uncertainty clearing, stale cancellation targeting, repeated preview replacement, phantom prepared receipt state, weak/unbounded receipt validation and malformed cancellation acknowledgements. Live Spark QA caught and resolved an intermediate compatibility regression with its native empty queue response. Race-enabled component suites, real Chrome, chat/terminal approval regressions, restart recovery, approximately 598k parser fuzz inputs, native/ARM64 builds and isolated live image/rejection/removal tests passed. Evidence and remaining deployment/LLM/GPU/power-loss gaps: [ComfyUI QA](validation/2026-10-13-comfyui-qa.md). This is targeted QA, not a full-suite or complete MVP claim.

## 2026-10-13 — Commanding-host collaboration collection

Implemented durable collection of recorded paired-host model messages plus capture of new commander/worker assignments and replies. The Web UI shows model names, producing hosts, source instances and original timestamps, with saved history retained through unavailable or catching-up host checks. Bilateral explicit history-export grants remain required; ordinary inspection and remote execution authority were not expanded. Restart/cursor/deduplication/echo/privacy tests, real mTLS transport, real Chrome, focused delegation safety, component race suites, vet and native/ARM64 builds passed. Seven broader delegation failures also reproduced on unchanged parent source and remain gaps. Existing daemons have not been upgraded; live physical collection, older delegation backfill, power-loss and live-model qualification remain incomplete. Details: [validation evidence](validation/2026-10-13-collaboration-sync.md) and [feature guide](model-collaboration.md).

## 2026-10-13 — Pending deployment startup recovery

User-authorized deployment activated the commander's ComfyUI controls and supervised private Spark tunnel; real authenticated image/replay verification passed. Spark startup exposed an auxiliary read-only SDK construction failure when local ComfyUI was enabled. Restored its prior router during diagnosis and fixed SDK view scoping without relaxing approval requirements. Race-enabled remote CLI and related app/bridge checks passed; corrected installation and physical synchronization verification completed at source `d1a11669`. Evidence: [deployment report](validation/2026-10-13-pending-deployment.md).


## 2026-10-13 — Pending deployment complete

The commander and Spark remote router now run the verified pending ComfyUI/collaboration application changes at clean source `d1a11669`, with previous binaries/configuration/state retained for rollback. Enabled both features, kept existing trust/credentials/model services, and verified the private tunnel automatically reconnects. Live paired info is available; physical collaboration collection reports Spark synced with zero saved real messages. Authenticated pages/assets, a tiny Spark workflow, PNG retrieval and same-key replay passed after startup settled. Canonical and separate ComfyUI commands are updated on both hosts. Central logging and model-serving PIDs were preserved. This supersedes earlier pending-deployment notes; remaining nondeployment qualification gaps are listed in the [deployment report](validation/2026-10-13-pending-deployment.md).

## 2026-10-14 — Real Spark collaboration

Real Muse/Qwen read/reply/acknowledgement exchange verified 3/3 messages exactly at Spark, commander and authenticated live Chrome, including producing model/host and original times; no duplicate sends/imports. Found and corrected filtered collaboration URL navigation/reload rejection with strict query validation and retained authentication. Full browser-adapter race suite and scoped static checks passed. Qwen's post-publication final confirmation hit the small test context limit; delivery was verified without retry. See [live evidence](validation/2026-10-14-live-collaboration.md). Commander-only browser fix deployed from clean `eecf006d` after GitHub backup and idle/state backup checks. Authenticated real Chrome direct topic navigation/reload passed; fresh API/DOM comparison remained exact 3/3 after restart, without duplicates, and Spark reported synced. Desktop/mobile checks passed; model services were preserved.

## 2026-10-14 — Collaboration context correction

Identified the 4K explicit test allocation plus verbose tool receipts as the earlier post-send overflow trigger. Compact durable send receipts and bounded/paginated collaboration reads now reduce avoidable context growth without changing saved provenance, allocation safeguards or replay authority. App collaboration/context tests and full journal/runtime/provider race suites, static checks and native/ARM64 builds passed. Clean `5b22cfbc` deployed to commander/Spark after GitHub/idle/rollback checks. Real 12-message Muse/Qwen conversation verified exact12/12 source/import/live DOM records, correct model/host/time, no duplicates, zero context overflows. Browser observed incoming messages live. Eleven tasks completed; step6 had confirmed delivery followed by final empty_output, inspected before continuing at7 without replay. This separate model-output gap is retained. Ollama/ComfyUI processes preserved. See [evidence](validation/2026-10-14-long-collaboration.md).

## 2026-10-14 — Generated files in chat

Added immutable, chat-bound generated file snapshots and authenticated preview/download endpoints. Confirmed approved file creations/revisions and chat-owned ComfyUI jobs appear as image/file cards below the conversation, with stable live refresh, reload persistence, downloads and mobile layout. Storage/auth/ownership/replay tests, real approved tool-loop integration, production Chrome assets and an actual tiny Spark image collection passed. Final static/native/ARM64 checks passed and clean `22d68eb6` was deployed to commander/Spark after GitHub/idle/state backups. Authenticated Chrome confirmed deployed assets/chat shell and attachment guards; installed hashes matched and model/ComfyUI processes were preserved. Existing write permissions remain unchanged (commander create/replace tools remain disabled). General binary generation/upload, PDF/document rendering, remote CLI artifact import, automatic GC and recovery before first successful upstream collection remain gaps. See [feature guide](chat-files.md) and [validation](validation/2026-10-14-chat-files.md). Linear still needs reauthentication; this is not a complete MVP claim.

## 2026-10-14 — Enable reviewed document creation in browser chat

Operator-authorized configuration now enables new UTF-8 documents in a dedicated private output directory, with exact per-file review. Found and fixed queued browser creation admission and missing exact create previews; pending-call/digest/schema checks and durable decisions remain mandatory, while queued synchronous-reviewer/replacement/workboard restrictions are preserved. Broader creation/approval/submission and full browser/BFF race checks, vet/source checks and native/ARM64 builds passed. Also fixed the serving presenter allowlist and a fast-tool approval acknowledgement race; durable same-operation recovery now works after the write has finished. Clean `455c3012` deployed on commander after idle/rollback/GitHub checks. Real local Qwen generated Markdown and CSV; real Spark ComfyUI generated two 1024×768 car PNGs. Authenticated Chrome exact approvals, live cards/previews, actual downloads, original-byte/hash comparisons and reload/reopen persistence passed. Both tasks completed and all three approvals were consumed. Earlier partial/no-effect attempts and slow initial client load are recorded honestly in [evidence](validation/2026-10-14-chat-document-creation.md). Creation remains bounded UTF-8 with per-file approval; binary office/PDF generation and uploads remain gaps.

## 2026-10-14 — Persistent compact chat composer

Separated scrollable conversation/files/controls from a bottom composer and pinned the chat shell to the dynamic viewport. Rounded compact input and accessible arrow Send control reduce visual clutter; model suggestions appear above the editor. Chrome checks cover long chats, generated files/downloads/reload, five desktop/tablet/mobile sizes and short viewports with routing details. Draft, focus and reading anchors remain stable on reconciliation. Static/vet/native/ARM64 checks passed; broader browser results and the corrected fixture race are documented in [verification](validation/2026-10-14-pinned-chat-composer.md). Physical mobile keyboards and OS screen readers remain untested. Clean `920ccd77` committed/pushed and deployed on commander after idle/rollback checks. Authenticated Chrome verified the installed input/Send at both scroll ends on desktop and two mobile viewports using the original image chat, without submitting new work.


## 2026-10-14 — Tool approval settings and creative quality ratings

Inline pending actions now say Approve once; spent approvals explain Approval used. Added a default-off auto-approval setting for permitted serving-chat tool calls, with restart activation and durable exact-call actor attribution; existing policy/access/lease/expiry/replay protections remain. Replaced the Web UI's manual cost and binary feedback questions with a 1–10 quality rating. Available task model-cost accounting is automatic and labelled as an estimate or unavailable. Current ratings retain producing model/provider and inferred creative category; bounded subjective opinions guide matching automatic LLM choices, without changing explicit model/workflow selections or inventing reliability/cost facts. Tests cover exact auto creation/off behavior, settings persistence, grade replay/revisions/category isolation, real Chrome score-only submission/reload, and selection of a higher-rated fixture model. Scoped race/static/build checks passed; the full storage race run hit its default 10-minute aggregate limit and is not a full pass. Physical Firefox/mobile keyboard/screen-reader behavior and direct diffusion-checkpoint selection remain outside qualification. Clean `19f03168` was committed/pushed, built natively/ARM64 and deployed on commander after idle/rollback checks. Authenticated Chrome verified installed rating/cost/approval controls and the default-off settings toggle without submitting work or a rating. See [evidence](validation/2026-10-14-chat-approval-quality.md). Linear remains unavailable pending reauthentication.

### Live tool auto-approval — 2026-10-14

Automatic tool approval now changes in the owning Web UI service after a successful Settings save. Pending supported browser proposals observe the current switch, including OFF → ON while waiting; ON → OFF stops subsequent automatic decisions without undoing consumed authority. A mutex serializes live setting changes with durable automatic decisions. Other settings retain restart semantics. Failed validation/configuration conflicts return before live state changes. Cancellation, task state, expiry, exact binding, policy, leases and single consumption remain enforced. No models or tool scopes were enabled by this change.

Validation of the source changes in this checkpoint: native and Linux ARM64 builds; `go run ./cmd/check`; `go vet ./internal/cli ./webui`; race tests for all config, toolgate, approvals and webui packages (16.230s / 111.761s / 1.309s / 39.373s). Focused CLI race checks `TestBrowser|TestServe|TestSettingsMenu|TestCLIApproval|TestApprovalExecution` passed (12.359s), including a two-call chat switching ON then OFF, durable actors, manual approval, and canceled pending work. Embedded assets reviewed, manifest updated. Browser Settings fixture retains restart indication for unrelated changed settings and projects auto-approval as active immediately.

The broader CLI race run failed in existing process fixtures: `startOwnedDaemon` omits HOME, so new subprocess auditing rejects initialization; `TestDaemonLifecycleAcrossCLIProcesses` limits every browser response to 65,536 bytes while the pre-change embedded HTML is already 72,445 bytes (now 72,580). Its isolated reproduction failed at the same bound. These fixtures were not weakened or changed; no full-suite pass is claimed. Linear requirements remain unavailable pending reauthentication. Live installed-service verification follows this checkpoint.

Live approval QA exposed repeated database integrity scans in the initial wait loop; corrected to reuse one existing-database connection per proposal rather than reopen on each 100 ms poll. Initial live tests confirmed immediate ON and OFF authority changes, but pending approval inspection returned 503 under that unnecessary scan load and calls expired without execution. Verification is not complete until the corrected installed service passes the manual-button path. Also recorded an independent existing follow-up gap: resuming a locally pinned chat chooses the configured coordinator, triggering local-history admission denial when that coordinator is cloud. No fallback or privacy bypass was introduced. Corrected controller: focused CLI race suite 12.355s plus vet, formatting/size and both builds passed.

Approval read recovery: production testing confirmed that a transient approval GET 503 could remain stale even after a later GET succeeded, because unchanged task controls did not trigger another read. Added single-flight, lifecycle-managed read-only reconciliation using the existing backoff mechanism. Decisions/submissions are never replayed. Chrome now injects the initial read failure and verifies recovery plus inline approvals; scoped race/browser/manifest checks passed (4.103s), builds/vet/source checks passed. The broader browser run's only failure was Chrome temporary-profile cleanup in the unchanged Settings fixture, recorded in the validation report; no full-package pass claimed for that run.

Installed ON/OFF evidence: a real local-model two-call chat held the first file with OFF, consumed one logged automatic decision and created it after ON, then held the second file with zero decisions after OFF. Commander PID stayed 81363 throughout both settings changes. Final auto-approval OFF. The recovered manual card displayed, but its click produced an unknown outcome and the proposal expired unexecuted; no replay attempted. Production manual-click completion remains a gap on the ~986 MiB database, documented separately from verified hot-switch behavior. Recovery now runs only after failed reads or a queued refresh, avoiding continuous reads of completed chats. Scoped race/browser/manifest checks 4.518s, builds/vet/source checks passed; no broader rerun claimed.

Final hot-approval deployment: `6d9b0c73` installed with idle checks and private backup; real Chrome read-only inspection verified saved/active automatic approval OFF and immediate-save help. Owned session logged out. Immediate ON/OFF controller behavior already verified in the same live chat with unchanged process; final adjustment only limits read retries. Production manual-click timeout remains explicitly open. Final source/evidence backed up to GitHub.

### Chat uploads — 2026-10-15

Added Attach/drag-drop and removable draft file cards; text/code/data, text PDF, Word .docx and PNG/JPEG/GIF processing; real provider image fields; retained original chat-scoped downloads and expandable file context; follow-ups inherit their source model. Originals and request-key binding persist before queue admission, so missing HTTP acknowledgement does not require inference replay. Existing same-origin/session/CSRF, privacy, model selection, tool gates and context limits remain enforced. Unsupported formats, automatic/unsupported image transports, oversized extraction and scanned PDFs are explicit limits in docs/chat-uploads.md.

Scoped race/browser/static/build evidence is in docs/validation/2026-10-15-chat-uploads.md. Complete provider, Web UI and browser backend suites passed; two dispatcher fixture failures reproduce on unmodified HEAD and remain documented, with no full-suite pass claimed. Installed-service inference and original downloads are still pending at this source checkpoint. Main task schema unchanged. Private upload fixtures and browser state remain outside Git; no credentials or runtime databases are included.

Installed upload completion: `0ef1a688` deployed on the commander with private rollback backup and idle checks. Live CSV/PDF/DOCX facts and four byte-exact browser downloads passed. A separate PNG chat identified shape/colors; its Markdown follow-up read the new fact and preserved the configured model through provider-name mapping. Loaded reload/cards/details/preview and narrow pinned composer verified. Fixed image context sizing, response-reminder frame corruption and follow-up model-name mapping discovered during verification. Retained the initial mixed-chat image refusal and model format-correction latency as limitations; no blanket model-accuracy/full-suite claim. See the validation report for exact source checks, prior fixture failures and private evidence locations.

### Scanned PDF and legacy Word uploads — 2026-10-15

Added local English OCR for scanned/image-bearing pages, including mixed native/scanned PDFs, and legacy Word .doc readers (macOS textutil, Linux antiword prerequisite). Existing request binding, privacy, originals/downloads, text bounds and tool permissions stay in force. New document processing uses bounded helpers and an owned process group/workspace, with descendant cleanup after timeout, cancellation or parser failure. Browser selection/help and definitive reader-error recovery updated. Complete affected Web UI/backend and scoped app/CLI race checks passed; native parser read synthetic scanned/mixed PDF and binary DOC facts. Installed chat verification is pending this checkpoint; Linux reader execution and non-English OCR remain gaps. See docs/validation/2026-10-15-document-ocr.md.

Installed document-reader completion: code `db51f7b1` is running on the commander with private backup and matching native build hash. One real Chrome upload of scanned PDF, mixed native/scanned PDF and binary .doc completed successfully with correct undisclosed fixture facts. Owned task content confirms mixed-page OCR/header preservation and uncertainty labeling. All three browser downloads matched original bytes; refreshed cards/details and desktop/narrow pinned composer passed visual checks. Final evidence is in docs/validation/2026-10-15-document-ocr.md. Linux readers and non-English/handwriting/corpus coverage remain explicitly unverified; no full-suite or general OCR-accuracy claim.

### Extensive upload QA and fixes — 2026-10-15

Reproduced and fixed five upload defect categories: native PDF text being replaced by OCR, legal escaped-text frames failing to decode, attachment text credentials evading bytewise redaction/image bytes being damaged by it, transparency losing contrast in JPEG analysis/dark previews, and DOCX explicit line breaks being joined. Added cross-boundary persistence/history/classifier redaction tests, upload/image/filename/byte-limit matrices, fuzzing, browser preview checks and a private 19-case native-reader/DOCX corpus. Corrected synthetic dispatcher fixtures to provide explicit context metadata and disable backend-managed estimation for byte-sized fake RAM profiles; the previously documented queued dispatch/follow-up fixture failures now pass with their assertions intact.

Full affected attachment/document/store/provider/runtime/session/browser suites and scoped application/CLI/persistence regressions passed. The attempted complete telemetry package exceeded its 5-minute package budget during routine database creation; upload-related telemetry boundaries passed separately (193.620s), and no full-suite pass is claimed. Native/Linux ARM64 builds passed. Live installed verification is pending this source checkpoint. Full findings and validation are in docs/validation/2026-10-15-upload-qa.md.

Live QA found a sixth defect after the first five fixes were installed: a native picker finishing during a composer-disable refresh silently dropped the selected files. Corrected draft ingestion to retain explicitly selected files without changing send/authorization gates. Before/after deterministic Chrome regression reproduced then passed; complete Web UI race suite 34.061s and both builds passed. Initial live negative-file recovery, transparent-image recognition, original download and reconnect/no-duplicate checks passed. Continuing installed verification after this correction; source evidence remains in docs/validation/2026-10-15-upload-qa.md.


Final upload QA deployment: `9b12e79f` installed on the commanding Mac after verified builds/checks, idle checks and private rollback backup. Five real local-model operations across three new chats/two follow-ups passed: 13 original byte-exact browser downloads covering text/code/data, native/mixed/scanned PDFs, binary DOC, DOCX and PNG/JPEG/GIF. Both searchable and OCR text plus exact DOCX breaks were checked in the owned saved request; same-name PDF replacement preserved both immutable originals. Malformed DOC/encrypted PDF retained drafts with definitive rejection and no inference. Reconnect, refresh and 390 px pinned composer checks passed without duplicate dispatch; owned sessions cleaned up. Six confirmed upload defects fixed. Linux reader execution, non-English/handwritten OCR, physical assistive-device checks and the complete telemetry suite remain outside this qualification; details in docs/validation/2026-10-15-upload-qa.md. Source fixes backed up at `d1830ab7` and `9b12e79f`; no private fixtures/state committed.

### Spark Linux reader verification — 2026-10-15

Confirmed missing Spark runtime dependencies: Tesseract, English OCR data and antiword; Poppler is present. Actual Linux documenttext tests (native-DOC generator explicitly skipped), cancellation/crash descendant cleanup and candidate native-PDF extraction pass. Scanned PDF/genuine DOC fail closed with exit 2, zero output and clean temporary directories. Clean `5ca30c0b` ARM64 candidate transferred, hash checked and existing Spark configuration validated. Package installation requires the operator's sudo password; requested the package command without collecting credentials. No service stopped or candidate deployed before OCR/DOC qualification. Remaining corpus/install/rollback verification is tracked in docs/validation/2026-10-15-spark-document-readers.md.


Spark reader completion: operator provisioned Tesseract/English data and antiword. Candidate and installed canonical Linux ARM64 build each passed 13/13 native/scanned/mixed PDF, genuine binary DOC and rejection/limit cases with no partial failure output or temporary leftovers. Clean `5ca30c0b` deployed at an idle boundary with private rollback/state backup; router active with zero restarts, configuration unchanged and Ollama PID preserved. Paired authenticated info reports Spark available after startup settled. No new parser-code defect required a fix. Linux reader gap is closed for the tested English corpus; fresh Spark Web UI/LLM upload, non-English/handwriting and full-suite qualification remain unclaimed. Evidence: docs/validation/2026-10-15-spark-document-readers.md.

### Real Spark Web UI document chats — 2026-10-15

Qwen 3.8 27B and Muse Glimmer each completed a real authenticated browser upload of scanned PDF, mixed searchable/scanned PDF and genuine binary DOC on Spark's installed application. Both returned all four undisclosed references; all six actual browser downloads matched original bytes. Saved task provenance confirmed exact Spark Ollama models; one submission each, no replay/fallback. Reload/cards/details and narrow pinned composer checks passed. No new parser/download bug found. Used an isolated temporary Spark loopback Web UI behind SSH because the commander's @Spark task control intentionally does not support attachments; that cross-host feature remains a limitation. Owned QA sessions/service/tunnel/credential cleaned up; production router/Ollama PIDs preserved. See docs/validation/2026-10-15-spark-web-upload.md. Documentation-only checkpoint; diff/check validation, no new application deployment needed.

### Commander @Spark document uploads — 2026-10-15

Added paired remote-task attachment preparation on the commander, sanitized untrusted text transport to the explicit remote model, private immutable original-byte retention and authenticated remote-request Download cards. Bound host/request/task/original files before network dispatch; changed/omitted originals cannot reuse a key. Definite upload rejection retains drafts; unknown delivery preserves recovery identity without replay. Browser fixtures cover payloads, rejection/success and recovery; mTLS/download isolation and concurrent binding checks pass. Full relevant backend/remote race suites and scoped app/CLI pass. Browser gate found/fixed a cancellation-control ordering regression; complete Web UI race rerun passed (33.689s). Source/static/build checks and real commander-to-Spark installation verification follow. Remote images and resumable remote history remain explicit limits. Evidence: docs/validation/2026-10-15-commander-remote-uploads.md.


Candidate @Spark live verification passed expected Qwen scanned/mixed PDF and legacy DOC answers, three exact original downloads, reload recovery and malformed-DOC draft retention without dispatch. Visual QA found the legacy remote-result panel constrained inside the composer; moved results/downloads and New remote task into the conversation area. Full browser race rerun 33.318s passed with a placement assertion; prior backend checks reused. Preparing the clean source checkpoint for deployment; installed verification remains pending.

Completed commander @Spark upload deployment: clean `6df244de` installed with idle checks and private rollback/state backup. Both real deployed commander chats (Qwen 3.8 27B and Muse Glimmer on Spark) returned all expected scanned/mixed PDF and genuine binary DOC references; all six original browser downloads matched bytes. Saved host/request reload restored results/downloads, exact Spark producing models confirmed independently, and no request redispatched. Additional read-only reinspection verified readable mobile download cards with pinned Send. Candidate malformed DOC retained its draft with definitive 422 and no dispatch. Commander-only preparation sends sanitized untrusted text; originals stay on commander. Candidate process/credential and verification sessions cleaned up. Spark router/Ollama PIDs preserved. Remote images, resumable remote history, universal OCR accuracy and storage cleanup remain limits. Full evidence: docs/validation/2026-10-15-commander-remote-uploads.md.

### Commander @Spark image uploads — 2026-10-15

Added bounded image analysis transport, original PNG/JPEG previews/downloads and vision capability checks in browser, fresh commander lookup and receiver admission. Unsupported image-provider declarations rejected; exact model/privacy/cost/context/immutable-byte/recovery protections retained. Read-only Ollama metadata confirms Gemma 4 31B and Qwen 3.5 122B support vision; their existing Spark declarations need that capability added before live verification. Full config/remote/remotecli/webuiapp/store/attachment/provider/browser race gates plus scoped app/CLI checks, source/static and native/ARM64 builds pass. No full-suite/MVP claim. Actual vision chats and deployment follow; evidence in docs/validation/2026-10-15-remote-image-uploads.md.


Completed commander @Spark image uploads: deployed receiver `8b2586b9` with verified installed vision capabilities and commander `7a8bec4e`, using idle checks and private rollback backups. Fixed reproduced multi-image context overflow by sharing a 4 KiB analysis JPEG budget across the batch; originals remain unchanged. Full relevant boundary race suites and scoped app/CLI gates passed; no full-suite/MVP claim. Real installed Web UI chats on Spark Gemma 4 31B and Qwen 3.8 27B each returned all nine expected visual facts. All six original browser downloads matched bytes, both chats showed PNG/JPEG previews and passed reload/mobile/desktop checks. Malformed images and non-vision selection retained drafts without remote execution. Native producing-model records independently verified. Candidate and browser sessions cleaned up; model service preserved. One earlier Gemma cold-load cancellation remains an unresolved diagnostic gap (two later Gemma runs passed); Qwen 122B inference was safely admission-denied by existing memory limits. Fine-detail fidelity, GIF first-frame analysis, remote conversation continuation and storage cleanup remain limits. See docs/validation/2026-10-15-remote-image-uploads.md for actual coverage, failed attempts and deployment evidence. Linear authentication remains unavailable.


### Fixed Conversation heading — 2026-10-15

Moved the Conversation heading and chat state outside the message scroller into the transcript panel's fixed flex header. Existing nonshrinking header and independently pinned composer styles remain in use. Full Web UI suite passed (32.226s), including embedded shell/security/accessibility and browser interactions. The long-conversation browser check now asserts that the visible heading stays above messages and retains its top position at both scroll ends across 1440×1000, 1024×700, 700×700, 390×844 and 390×480 viewports; draft/focus and scroll restoration checks passed. Native build, scoped vet, source formatting/size and diff checks passed. Reviewed embedded manifest: `87eaef25471d4df3580bd88215cbf1e0919f2407fdd32f95f27c48b4208dccac`. Desktop screenshot inspected; expanded routing controls on very short screens remain an existing space constraint. No backend behavior changed or full-suite/MVP claim made. Linear authentication remains unavailable.

Installed commander source `e6b8977a` at an idle boundary with rollback backup `~/.NexusRouter/bin/backups/20261015T201849Z-e6b8977a`. Canonical binary matches the tested build (`d0991bb51f0ecbf0e02557a42f229f0d1b164a50bacec13b54db72e59c8a4131`). Restarted service became ready and an authenticated read confirmed the fixed heading precedes the message scroller in the served page; verification session logged out. Desktop and normal mobile screenshots inspected. Spark/model services were not restarted for this commander-only layout change.

### Additional cloud model configuration — 2026-10-15

Extended the explicit Codex supported-model list at configuration and checked-launch boundaries to the seven cloud models discovered through the existing Codex connection. Additive private configuration retains commander, fallback, existing providers/models and credentials; current route catalog provides context recommendations. Full config/bridge/RPC race suites, scoped static checks and native/ARM64 builds passed. Real isolated NexusRouter text requests passed for all seven with exact committed producing-model provenance and no fallback. Broader application selection exposed an independent OpenAI-compatible delegation-count fixture failure; baseline investigation and deployment verification follow. Inherited 0.1 is a routing planning estimate, not verified billing. See docs/validation/2026-10-15-cloud-model-configuration.md for actual scope and gaps.

Cloud configuration deployed as `ac2f0556` with idle checks, private config/state/binary backup and rollback. All seven additional cloud models now appear configured/enabled/usable in live inventory; installed Models page browser verification confirms active switches and no configuration warning. Existing commander selection remains unchanged. Regression fixture failure reproduces on clean `0697b167` baseline; retained as an existing gap. All seven real model reply/provenance checks passed. No credentials, private config or runtime data committed; Spark services untouched. Complete deployment/coverage evidence is in docs/validation/2026-10-15-cloud-model-configuration.md.


### Manual approval and follow-up reliability — 2026-10-15

Fixed redundant approval database integrity scans on the live dispatcher path while retaining identity/schema/journal and atomic authority checks. Reproduced and fixed a late-proposal discovery race with a failing-before/passing-after Chrome regression. Scoped application/CLI/storage race boundaries, complete affected Web UI/backend race checks, static/source checks and both builds passed. A real local-model candidate against a roughly 983 MiB synthetic database passed reload/manual Allow, Deny and Cancel with exact single/no file effects; an unmentioned follow-up independently retained the producing model. Installed verification remains pending. No full-suite/MVP claim; remote continuation and model configuration UI remain upcoming. See docs/validation/2026-10-15-chat-reliability.md.


Commander approval checkpoint 407688d0 is installed and actual one-click Allow/reload/exact single file effect passed; plain follow-up independently retained its producing local model. Added private server-owned paired conversation snapshots and bound successful-parent continuation, preserving model/host/privacy/request identity and prior/new attachment downloads. Real Qwen 3.8 27B Spark two-turn test passed earlier document/image facts, new attachment, four original downloads and reload with exactly two submissions. Added catalog cloud model registration through existing provider templates with atomic digest checks, disabled-first publication and explicit restart/access/cost-estimate notices. Full affected config/backend/remote/storage/browser race boundaries, scoped CLI tests, static/source checks and both builds passed; no full-suite/MVP claim. Fixed configuration form overflow/hidden-state defects found during QA. Older remote jobs, tool/harness history, context exhaustion/retention cleanup and credential/new-provider UI remain limits. Final deployment verification follows; see docs/validation/2026-10-15-chat-reliability.md. Linear reauthentication remains unavailable.


Completed deployment of b3085bfe to the commander with private idle-boundary rollback/state backup and matching tested binary hash. Installed paired Spark two-turn scanned-PDF/DOC/image/new-text test passed prior/new facts, four exact original downloads, reload, pinned composer and independently verified Qwen/Spark provenance. Exactly two requests; Spark receiver PID/restart count preserved. Real catalog configuration and private restart qualification confirm newly registered model remains disabled/unusable and unrelated settings unchanged; no registration inference or production cloud config edits. Owned candidate/token and browser sessions cleaned up. Startup challenge timeout during large-store initialization remains a performance gap; remote conversations currently use saved request links and are not local-sidebar sessions. Evidence and remaining limits: docs/validation/2026-10-15-chat-reliability.md.


### Spark conversations in the regular sidebar — 2026-10-15

Added bounded private snapshot indexing/backfill, one sidebar entry per Spark conversation root with latest-turn selection, host/model labels, retained rows through local refresh, local/remote switching and normal New chat. Confirmed final responses now have a bounded local immutable display cache; cached history/downloads remain readable without granting offline execution authority. Full affected storage/backend/browser race suites, scoped static/source checks and native/ARM64 builds passed. Real candidate verification passed pre-upgrade sidebar import/offline cached history with eight exact downloads and zero dispatches, plus a new two-turn Spark sidebar conversation with correct retained/new facts, four exact downloads, fresh reopen/reload and independently pinned model/host. Installed verification follows. Older jobs without snapshots, remote pin/rename/search and retention cleanup remain limits. See docs/validation/2026-10-15-spark-chat-sidebar.md; no full-suite/MVP claim.


Spark sidebar completion: source 6d2b9f58 deployed to the commander with idle-boundary rollback/config/state backup, including routes and original uploads/cache. Installed old-chat import/status-outage check passed saved history and eight exact downloads with zero model submissions; installed new two-turn Spark chat passed sidebar-reopened follow-up, retained/new facts, one root/latest head, fresh reopen/reload and four exact downloads. Native Spark events independently confirm the intended model/provider on both successful turns. Canonical binary matches the qualified hash; pairing/configuration/Spark receiver remained unchanged. Candidate/session/token cleanup completed. Details and bounded coverage/remaining limits are in docs/validation/2026-10-15-spark-chat-sidebar.md.

### Remote chat button refinement — 2026-10-15

Scoped remote task/progress buttons now have compact muted surfaces, consistent spacing, visible keyboard focus, distinct cancellation styling and separate status lines. Web UI race suite, desktop/narrow Chrome geometry/interactions, source/static checks and native build passed; embedded manifest reviewed. Source 84fc3944 deployed to the commander after private idle-boundary rollback backup. Installed desktop/narrow status/progress controls and reload passed with zero model submissions; verification session logged out. Evidence/limits: docs/validation/2026-10-15-chat-buttons.md.

### Shared Web UI polish — 2026-10-15

Extended compact muted controls, consistent rounding, panel surfaces, navigation, form fields, dialogs and heading hierarchy across the Web UI. Preserved routing visualization, warning distinctions and send accent. Fixed layout styles exposing an application-hidden upload-list container. Full Web UI race suite and new 15-page/three-width shell, focus, reduced-motion, contrast and hidden-state checks passed; source/static checks and native build passed. Source 8606ca82 deployed with private idle-boundary rollback backup. Installed 15-page desktop/narrow shell and reload checks passed, plus populated Models layout at both widths; no settings saves or work dispatch. Known large-store startup challenge delay remains. Linear requires reauthentication; no full-suite/accessibility-certification claim. Evidence: docs/validation/2026-10-15-shared-ui-polish.md.

### Firefox and responsive UI QA — 2026-10-15

Extensive real Firefox/Chrome QA reproduced two defects: faint form boundaries and Firefox retaining cached CSS during live style refresh. Increased field contrast and added exact same-origin digest-named CSS aliases for stylesheet replacement; failure/recovery tests preserve the old sheet, document, draft and focus. Added 24 repeatable Firefox scenarios using isolated BiDi profiles, expanded 15-page coverage to 320px and chat to short landscape layouts, and checked current color tokens. Full Web UI and application-layer race suites, scoped static/source checks and native build passed. Installed verification caught and resolved an application-handler gap in the initial cache-busting query approach; exact digest filenames retain strict query rejection, covered by a new authenticated asset-boundary integration test. Subsequent installed checks also reproduced ComfyUI overflow from long saved-job references; scoped wrapping fixes and 128-character-reference browser regressions now pass. Final scoped race/accessibility/shell checks passed using the unchanged broader suite results. Final source f0fd9c67 deployed with private idle-boundary rollback/state backup. Installed Firefox passed all 15 pages at 1440/390/320px, populated ComfyUI/Models, authenticated digest CSS, reload, saved Spark history, four byte-exact original downloads and short/narrow composer checks. Owned verification session/profile cleaned up; physical mobile/virtual keyboards/Safari remain untested. Evidence: docs/validation/2026-10-15-firefox-ui-qa.md.

### Conservative automatic cleanup — 2026-10-15

Added a dry-run-first standalone maintenance utility and daily macOS background schedule template. Retains the three newest integrity-checked deployment snapshots, skips recent/in-use/configured artifacts, and removes only explicitly registered native QA binaries older than seven days. Live chat history/uploads/reports/source/archives are outside deletion scope. Private single-worker locking, no-follow descriptor-relative deletion, path/device/ownership/change checks and journaled stop/replan behavior cover failure boundaries. Twenty-one destructive-fixture and failure-path tests passed on Python 3.9/3.14; scripts race tests, static/source checks and live zero-deletion preview passed. Future QA registration/shared-lock workflow documented in AGENTS.md. Installation verification follows; same-user open-after-inventory races and incomplete interrupted old snapshots remain limits. See docs/validation/2026-10-15-automatic-cleanup.md. No product service restart or full-suite claim.

Automatic cleanup enabled after installed-copy qualification: all 21 safety tests passed again, live dry-run selected only a controlled aged native QA copy, and the first launchd run removed exactly that copy with exit 0. Its report, three timestamped rollback snapshots and unmanaged legacy backup file were preserved. Daily 03:30 local schedule confirmed; repeat live preview found zero eligible items. Commander PID/binary unchanged and Web UI responsive. Source checkpoint 943535de pushed before enabling; private runtime receipts retained locally.

### Cleanup controls in Settings — 2026-10-16

Added authenticated last-run inspection, explicit eligible-file preview and preview-bound manual cleanup. The server verifies the installed utility against reviewed embedded source, rejects browser paths/commands, retains CSRF/origin authority, shared locking and safety policy, and records completion separately from interrupted/older receipts. Manual runs survive browser disconnect within a two-minute bound; the UI never replays uncertain deletion and clears preview on reload. Python safety tests, full affected maintenance/scripts/backend/Web UI race suites, scoped CLI race tests, real isolated deletion/open-file/preservation integration, Firefox/Chrome desktop/narrow controls, source/static checks, manifest review and native build passed. Final timeout/cancellation adjustment verified with targeted tests after the broader suite. Deployment verification follows; see docs/validation/2026-10-16-cleanup-settings.md. No full-suite/MVP claim.


Cleanup Settings source 40f92871 deployed after an idle-boundary backup and corrected shutdown/PID/WAL verification. Installed Firefox passed exact single-fixture preview/deletion, report preservation, last-run refresh/reload and empty repeat preview at desktop/narrow widths. Active-worker protection was independently observed during initial fixture setup. Visual inspection identified tight button/panel spacing; scoped flex spacing and a regression now pass Firefox and Chrome/shared-style/shell race checks, with a new qualified build. Final spacing deployment verification follows; details in docs/validation/2026-10-16-cleanup-settings.md.

Cleanup Settings completion: final source a6980f61 deployed with idle-boundary/shared-lock rollback backup. Installed Firefox verified last run, exact one-file preview, manual deletion, preserved report, successful status refresh/reload, empty repeat preview and spaced desktop/390/320px controls. Independent receipt and deployed hashes match; unauthenticated cleanup reads/writes return 401. Existing submission count and daily 03:30 schedule preserved. Owned browser session/profile and temporary build cleaned up. Private verification evidence retained locally; docs/validation/2026-10-16-cleanup-settings.md records checks and limitations.

### Immediate automatic-cleanup schedule controls — 2026-10-16

Added Settings switch, daily/weekly frequency, weekday and local-time controls backed by the commander's cleanup LaunchAgent. Saved changes use existing browser/CSRF authority, bounded explicit fields and stale-state detection, update only the cleanup job and keep manual cleanup available. Shared locking and running-job checks prevent interruption; journaled activation/rollback and explicit pending recovery handle failures, with owned subprocess-tree cancellation. Thirty-seven Python safety tests, full affected maintenance/scripts/backend/Web UI race suites, scoped CLI race tests, separate real macOS QA job lifecycle, Chrome/Firefox desktop/narrow controls, static/source checks and native/ARM64 builds passed. Native QA caught/fixed enabled/disabled-word launchctl compatibility. Deployment verification follows; no reboot/DST/timer-occurrence or full-suite claim. See docs/validation/2026-10-16-cleanup-schedule.md.

Immediate cleanup schedule completion: source 715ddd6b deployed with shared-lock/idle-boundary private rollback backup and matching qualified artifacts. Installed Firefox verified automatic off, manual preview while off, weekly save, on, reload and desktop/390/320px layouts. Independent checks confirm commander PID unchanged during all schedule controls, no cleanup execution, no pending transaction, and restoration of the original enabled daily 03:30 local schedule. Unauthenticated schedule reads/writes return 401; owned browser session/profile cleaned up. Prior startup warm-up latency remains documented. Evidence: docs/validation/2026-10-16-cleanup-schedule.md.


### Web UI and backend bug-finding QA — 2026-10-22

Reproduced and fixed four product defects: cached CSRF grants expiring after other controls rotate them; cleanup recovery disabling/unloading/replacing state before rejecting invalid restore records or noticing a running cleanup; release snapshots rejecting the shipped logo at the generic 1 MiB capture limit; and Settings retaining its initial cleanup-loading label after failure. Dispatch now refreshes bounded same-origin authority without replaying mutations or changing exact bodies/idempotency keys. Recovery validates before mutation; snapshot blobs have a separate 8 MiB bound with the existing 64 MiB aggregate cap. Added real authenticated-browser rotation coverage, adversarial recovery cases and exact binary snapshot regressions; reviewed embedded assets.

Full Web UI Chrome/Firefox, browser authority, web handlers, maintenance, HTTP API, resources, sessions, submissions, approvals, context engine, remote, chat-file storage, document extraction, runtime and worker race suites passed; 39 Python maintenance tests, all embedded JavaScript syntax checks, formatting, full vet and build passed. Corrected incomplete HTTP synthetic swap data and a queue-age timing assertion. Native macOS Word integration passed; mixed PDF OCR callbacks remain synthetic. No fresh live Spark/cloud inference or physical-mobile/Safari qualification.

The untouched full baseline failed release/API/application tests and was stopped after recording application failures; several older application fixtures remain inconsistent with current resource admission, and not all remaining failures are independently triaged. A separate full releasepack run hit the default ten-minute timeout; focused snapshot bounds and the full real CLI race suite passed. This is targeted broad QA evidence, not a full-suite/MVP pass. Production deployment and user data remain unchanged; a future deployment must include the matching qualified schedule helper. Findings, commands and limits: docs/validation/2026-10-22-ui-backend-qa.md.


### In-chat working indicator — 2026-10-22

Added a subtle pulsing status cue pinned above the composer for local and Spark conversations. It distinguishes sending, queued, working, streamed replies, approval waits and unconfirmed connectivity, and clears on terminal states/new chats. Restores from existing status after reload, preserves reduced motion and polite screen-reader announcements, and reveals no internal reasoning. Selected-request ownership prevents old Spark jobs from lighting up a new chat; late terminal observations cannot reactivate the indicator. Queued cancellation is covered before a chat exists. No new dispatch, polling loop, persistence or model/service changes.

Broad Chrome/Firefox and web-handler race regression passed before final ownership/terminal refinements; final focused Chrome/Firefox lifecycle, behavior and asset checks plus full handler race tests, formatting/static checks and native build passed. Test startup-readiness handling was corrected without weakening controls. Desktop, phone and landscape layouts and reduced motion verified with loopback HTTP/SSE fixtures; no fresh real-model/Spark inference, Safari, physical-phone or installed-service qualification. Installed application remains unchanged; source/GitHub checkpoint only. Details: docs/validation/2026-10-22-chat-activity.md.

## 2026-10-25 — Optional Telegram text connector (no account connected)

Implemented a disabled-by-default daemon connector with numeric-user/private-chat
admission, a fixed bounded Bot API transport, local-only explicit model selection,
private durable intake/conversation state, isolated task history, and conservative
outbound receipts that stop uncertain resends. Telegram cannot inherit host tools,
ComfyUI, coding harnesses, approval bypasses, memory or procedural skills. Host
resource reservations remain shared. See [Telegram behavior and recovery](telegram.md).

This is an initial text-only integration, not complete remote/mobile feature
parity. Files, images, voice, streaming, tool approval buttons, Web UI history,
parallel chats and a Settings toggle are not implemented. No bot credential,
account connection, real message, deployment or daemon restart was performed.
Live Telegram validation is intentionally outstanding. Validation evidence is
recorded in `docs/validation/2026-10-25-telegram.md`; broader existing application
fixture failures from the prior QA campaign remain outside this scoped change.

### Reliability review — 2026-11-26

Reviewed source from `b09cc499`, focusing on daemon startup, health reporting,
and Telegram reply delivery. The enabled Telegram worker now appears in daemon
health and reports stopped after a terminal connector error. The reply splitter
skips whitespace-only chunks, which the transport rejects, so blank regions no
longer stop delivery of the remaining text. The send-intent and uncertain-delivery
rules still apply to actual outbound requests.

Reproduced seven fixture failures on the baseline. Updated the dispatcher
heartbeat fixture with valid resource and model discovery data, gave the shared
daemon process fixture a private home for subprocess auditing, and adjusted
the browser test's read bound to accommodate the current embedded shell.

Source checks, full Go vet and build, and focused race tests passed. Linear
required reauthentication, so the checked-in PRD was the requirements reference.
Telegram was exercised with fixtures, without live Bot API delivery. Changes
were prepared as a source checkpoint, with installed services outside this review.

Validation on macOS ARM64 with Go 1.27.4:

- Passed `go run ./cmd/check`, `go vet ./...`, and `go build ./...`.
- Race tests passed for Telegram, configuration, daemon and health packages,
  plus the targeted dispatcher heartbeat and six CLI daemon process cases.
  The two CLI chat tests that failed in the broad race run passed in isolation
  on both baseline and changed source.
- The broad Go test run was not green. With a four-minute package budget,
  application and releasepack timed out, while SDK and browser tests reported
  failures. The SDK manual-profiler admission failure also reproduces on the
  untouched baseline. Isolated browser reruns included a Chrome profile
  cleanup failure, and the Firefox activity case passed in isolation.
  Remaining application, SDK, release and browser findings need separate triage.

### SDK, browser, application and release follow-up — 2026-11-26

Exposed the SDK fallback switch, corrected native harness deadline selection, and repaired resource, restart and browser fixtures. See [follow-up validation](validation/2026-11-26-reliability-followup.md).

### Telegram activity log

The enabled connector records private, append-only activity metadata in
`activity.jsonl` under its state directory. It records authorization decisions,
model outcomes and acknowledged delivery separately from send attempts.
Coverage starts when the updated connector runs. See [Telegram operations](telegram.md#local-activity-log).

Validation passed for source formatting, file length, scoped Go vet,
race-enabled connector, bridge, configuration and health packages, and
race-enabled CLI serve, daemon and configuration tests. The test cases
cover private permissions, rejected updates, normal restart, log failure
before dispatch, and uncertain replies. Linear required reauthentication,
so the checked-in PRD served as the project requirements reference.

The authenticated Logging page can display and filter a bounded Telegram
activity window by event type, time range, and exact update ID. The private
file remains the source of complete history. Tests covered the metadata
projection, permissions, symlinks, malformed records, request validation and
session authorization, plus Chrome and Firefox filter, refresh, revocation
and narrow-layout behavior. Source checks, scoped vet, JavaScript parsing and
the reviewed embedded asset manifest passed. Linear required reauthentication.
