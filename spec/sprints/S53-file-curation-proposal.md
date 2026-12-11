# S53 proposal · Help me find the files for one thing

The first experiment is a read-only conversation about a small pile of files. Success is the laptop user opening one proposed group and saying, “Yes, those are the things I would look for together.”

Give Ghost its household charter, the laptop user's earlier corrections, the names of nearby folders the laptop user created, and a handful of numbered files. Let it ask for more evidence about a file when that might change its decision. An inspection can return a document title, a small passage, spreadsheet headings or a local image caption. Go uses the file format to choose a reader. The existing vision worker can take the GPU for a caption batch and return it to Granite. Cache evidence for unchanged content.

Granite chooses the members, suggests a recognizable name or an existing folder, and points to specific evidence for the relationship. It can split a pile, leave individual files where they are, ask one question when the answer would matter, or finish with nothing to propose. An order confirmation PDF and a screenshot of its seating chart might belong together. Two invoices from unrelated jobs might belong apart. An unlabeled wheel diagram is weak evidence that it belongs with a bicycle repair invoice.

Show one proposal with the actual files, its reason and what Ghost is unsure about. Let the laptop user accept it, remove a member, rename it or dismiss it. Keep corrections locally for the next review. The preview uses no move actuator. A later implementation could give Go an approved manifest of file IDs and a validated destination, recheck the files, and use the existing no-overwrite move journal and undo.

## First trial

The manual preview and repeatable [harness benchmark](../HARNESSBENCH.md) now
run on supplied fictional evidence, including existing folder descriptions.
The benchmark compares one call per file with one call per pile. It freezes the
voice and user preferences for repeatability.

## Daily review

Set `tidy.enabled` and `tidy.dir` for Downloads. Set `desktop.mode` to
`review` and `desktop.dir` for Desktop. Each area accepts a short
`preference` in the laptop user's own words. Desktop also supports a read-only
`preview`. Canary runs preview both areas. A wake reviews up to five eligible
loose files per area daily and rotates through larger piles and folder examples.
Desktop skips shortcuts and files touched in the last fortnight. Downloads
uses its configured minimum age. Both skip partial downloads.

Ghost sees bounded text or Word excerpts, filenames, and sample members of
existing folders. For other formats it sees filename and size. The short prompt
can choose an existing folder, propose a shared new folder, or leave a file
loose. Each group goes to Approvals. An approved move rechecks the source
fingerprint, preserves the filename and refuses collisions. The Files pages
show the move journal and the undo command. Interactive changes to a proposal,
learning from corrections, image captions and PDF evidence remain open.

A five-card dry run on the laptop's Granite 4.1 3B exposed a specific failure. It paired a theatre ticket with an unlabeled wheel diagram, calling it a venue layout. The real seating chart named the theatre and showed the seats from the ticket. Its shuffled retry timed out at 50 seconds. Both requests used fictional descriptions. For the next experiment, let Ghost reopen a card and require a short supporting excerpt from each chosen card. The harness can verify that the cited text actually belongs to the selected file. The laptop user judges whether the connection makes sense.

Use a small user-chosen pile containing a mixed-format project, unrelated files of the same type and some ambiguous leftovers. Preview it twice with the cards in a different order. Include a pile with nothing worth grouping. Look at each proposed relationship, each unsupported claim, and what Ghost chose to leave alone. Record whether the laptop user would use the folder to retrieve the files. If it groups by file type, invents a connection, or needs the laptop user to redo most of the work, stop there and inspect the conversations before building automation.
