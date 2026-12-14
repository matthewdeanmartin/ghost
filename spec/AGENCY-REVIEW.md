# Where Ghost makes a decision

This review follows model replies through their consumers. The effect of
choosing silence is local to a task. An independently due heartbeat, weekly
letter or fault notice can still arrive that day.

The runbook classifies Immich and Calibre-Web recovery as reversible service
maintenance. Immich runs `docker compose up -d` in its configured project.
Calibre-Web recreates its service from the installed image with its existing
library and configuration mounts. A Docker Desktop engine restart has a
wider availability impact because all containers in its VM stop together.
The approval paths below describe who initiates recovery; the reversible
classification describes its effect on stored data.

| Reply or decision | What can happen | Where the boundary is checked |
| --- | --- | --- |
| [Ask for help](sprints/S64-ask-for-help.md) | A literal `ask_help` or a failed local review can request an urgency classification on eligible harness or model GPU readings. | Disabled by default. Go selects only fixed observations and validates a priority enum. One attempt per day, with no repair authority. [Preflight](../src/internal/advisor/brief.go) |
| Generic sensor mail | A short note enters the letter or the reading stays in the transcript. Go supplies its sensor and severity. An optional offered ID can create a pending service proposal. | Both the runbook entry kind and its compiled action must match. A name that resembles a command grants nothing. [Parser and tests](../src/internal/finding/mail_test.go) · [Scheduled consumer](../src/internal/ghost/run.go) |
| GPU and container CPU | The assessment and delivery choice determine whether a measured episode or container gets a note. The selected row refers to evidence from that review. | The result routes to correspondence. A model response has no GPU placement or container-control interface. [GPU](../src/internal/gpureview/review.go) · [CPU](../src/internal/ghost/container_cpu.go) |
| Managed service inventory | Go records per-service counts on demand. Inventory has no model or action consumer. | Service checks use the local endpoint and container health. A count discrepancy alone sends no mail or repair proposal. [Routing tests](../src/internal/ghost/inventory_test.go) |
| Service actions | A model-selected start or restart waits for approval. Starting Docker, bringing Immich back and recreating Calibre-Web use their respective Go implementations. Restarting Docker Desktop interrupts containers in its VM. A recognized Go fault rule has a separate paced recovery path. | Compiled action allowlist, approval and execution-time checks. A model-selected Docker Desktop restart must still have a measured engine fault. [Dispatch and regression tests](../src/internal/ghost/dockerdesktop_test.go) · [Actions](../src/internal/runbook/actions.go) |
| Downloads and Desktop | A destination chooses an existing folder, a proposed group, or leaves a file loose. Approval of a group permits real moves. | Go rechecks the source and evidence, confines paths and refuses existing destinations. The journal supports undo. [Apply tests](../src/internal/tidy/curation_test.go) · [Deletion and overwrite boundary](../src/internal/tidy/tidy_nodelete_test.go) |
| Pictures and Immich | Caption text supplies evidence. A category can move a loose picture directly during an enabled apply run. Tags enter the local catalogue and can be published to the corresponding Immich asset. Scheduled upload copies eligible files. | The parser restricts categories and tags. The destination is constructed in Go and uses a no-replace move. Import has its own copy and deduplication path. Existing folders and tags deserve richer context in a future filing experiment. [Classification](../src/internal/photos/curate.go) · [Move](../src/internal/tidy/tidy.go) · [Import](../src/internal/photos/import.go) |
| Books and lab ideas | A numbered book choice and its reason become a recommendation with a catalogue URL. An idea with a reason and cost goes into the idea list and letter. Either conversation can stay quiet. | Go resolves book IDs and links. An idea records text for consideration. It cannot install what it suggests. The separate catalogue job still ranks eligible entries deterministically. [Books](../src/internal/ghost/books.go) · [Ideas](../src/internal/quiet/idea.go) · [Catalogue](../src/internal/quiet/suggest.go) |
| Reflection and incoming mail | The note goes to the overview and, when due, the letter. The diary is appended for later wakings. A reminder can be created or marked resolved. Replies from the configured address appear as quoted data. | Only shown, open reminder IDs can be retired. Prior entries survive. The mail recipient is configured outside the model. [Memory tests](../src/internal/ghost/notes_test.go) · [Incoming mail tests](../src/internal/ghost/inbox_test.go) |
| Weekly reckoning | The note enters the weekly letter. The digest replaces current recall and is also appended to the archive. The optional charter sentence becomes a proposal. | Applying an approved addition rechecks expiration and the charter hash, then appends under the learned section. A new hand edit invalidates the pending change. [Application tests](../src/internal/ghost/charter_test.go) |
| Maintenance and commands | A configured backup can copy and commit the resulting memory documents. Mail transport, ordinary imports and expert recovery run on their own schedules. | Model prose never supplies executable shell arguments. Go chooses the operations and configuration supplies the endpoints. [Command boundary tests](../src/boundary_test.go) · [Backup](../src/internal/ghost/backup.go) |

A future review should test the same utilization during both an expected job
and an unexplained slowdown, and a photo of the same subject in two different
projects. Those pairs test judgment about context. A format check alone
cannot answer either question.

Two questions remain open in curation. The deterministic catalogue job picks
the first eligible ID after sorting. Its saved reason comes from the catalogue.
Its trigger can also miss a process-only change. Pictures has a real filing
decision, but the classifier sees one caption and fixed categories. It cannot
use a neighboring picture or a correction to infer which project the person
has in mind. These are places to improve the evidence and decision before
spending more inference time.
