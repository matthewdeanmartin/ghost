# S76 · A shelf for a rainy day

PI3 · Deferred until the operator has a research question or a collection
to revisit · Universal document importer, PDF first

> I found two editions of that manual. The newer one doubled the scratch
> space estimate. I kept both because your installed version still matches
> the old one. Would you like to see the two tables side by side?

The useful thing about a curator is picking up a thread months later.
Start with an empty shelf. No folder watch, automatic crawling, background
reading or resident model. Opening one selected PDF should work without
commissioning a research library.

## The first afternoon

1. Choose a file or a small collection and optionally name a question.
   Ghost previews titles, dates, page counts, exact duplicates and likely
   editions. Confirm the grouping. Leave the originals where they are.
2. Ask “Which of these actually measured the claim?” Get a short reading
   list with the relevant passage, method, units and limitations. A click
   opens the cited page with the supporting region highlighted.
3. Save a reading position, a note and an unresolved question. On return,
   show what was read, what remains uncertain and which newly selected
   paper changes an earlier answer. Keep the reader's notes distinct from
   Ghost's summaries and the authors' claims.

## Give each specialist the smallest useful job

Go identifies the source by content hash, tries native text and layout
first, then routes only unresolved pages or regions. A mixed page can have
perfect prose and one scanned table. Preserve the prose.

| When | Specialist | What the shelf retains |
|---|---|---|
| Curved or warped photographed page | [UVDoc](https://github.com/tanguymagne/UVDoc) | Corrected image and mapping back to the original, with an original-page fallback |
| No usable text layer | Local OCR | Words, locations, language and uncertain spans. Compare corrected and original crops before choosing |
| Rows, columns and spanning headers | [Table Transformer](https://github.com/microsoft/table-transformer) | Cell structure joined to native or OCR words, header hierarchy, units and footnotes |
| A plotted result without a source table | [DePlot](https://huggingface.co/google/deplot) | Approximate series, axis labels, scale and original chart. Flag ambiguous legends and log axes for review |
| A displayed equation | [UniMERNet](https://github.com/opendatalab/UniMERNet) | Proposed LaTeX, equation number, nearby symbol definitions and a crop for visual comparison |

Every extracted item carries the document hash, page index, printed page
label if present, original coordinates, method, model version and review
state. A page-only citation is honest when a transform cannot be reversed.
Keep approximations visibly distinct from printed values. Prefer a source
table over a digitized curve, flag disagreements and never silently repair
a decimal, sign, exponent or unit.

Index passages and captions locally for keyword search first. Link each
claim to its evidence. Go checks that a cited region exists in the named
edition. The reader can correct a cell and invalidate dependent summaries
without losing the original extraction. A byte-identical copy shares work.
An edited PDF gets a new identity and a visible revision comparison.

## Could I rebuild the index this weekend?

Here is a fictional rehearsal for [S75](S75-local-forecasting.md) and the
curator together. Give Ghost a photographed installation guide, a benchmark
paper and a local history of previous runs.

1. UVDoc and OCR recover the guide. Table Transformer associates the
   **24 GB temporary space** row with the installed edition. The newer
   edition's **48 GB** row stays attached to that edition.
2. DePlot reads roughly **20 minutes** from a published chart. UniMERNet
   transcribes the paper's sizing equation. The reader checks the exponent
   and confirms that the chart used a different machine. Neither item
   becomes a local measurement.
3. Chronos estimates the ordinary weekend free-space range. TabPFN tests
   whether including the scheduled backup changes the outlook. Go selects
   the better validated forecast for that horizon, checks that it already
   includes the backup and excludes the proposed rebuild, then subtracts
   the extra scratch requirement once.
4. Ghost answers with a link to the manual row, forecast and job history.

> Saturday looks tight. I expect 37 to 49 GB free after the backup. The
> rebuild needs another 24 GB, which would leave 13 to 25 GB. My warning
> line is 20 GB. The paper's twenty minutes came from a different machine.
> Our last two runs took 41 and 46 minutes. I can check again after the
> backup finishes.

If asked to check again, save a reminder through the existing approved
workflow. On the next visit show the actual reading beside the forecast.
The calculation grants no authority to start a rebuild, delete files or
move a backup. If the edition is unknown, show both scenarios and ask
which one applies.

## Boundaries and acceptance

- Treat documents as untrusted evidence. Parse offline in a restricted
  worker with page, pixel, expansion, time and memory limits. Ignore
  embedded instructions, active content, attachments and outbound links.
  A document cannot call a tool or change Ghost's charter.
- Install specialists separately after checking licenses and local memory
  use. Load one at a time. Cache by hash, region and version. Cancellation
  releases the worker. Missing models leave a readable partial shelf with
  the unresolved regions marked. No silent cloud fallback.
- Keep the index and derivatives in private state. Show their size. Removing
  a source clears unshared crops, extracted text and search entries. Offer
  to keep personal notes with broken citations clearly marked. Never remove
  the original PDF.
- Build a fictional canary collection with a native page, warped scan,
  merged header, chart, equation, revised edition, duplicate, corrupt PDF
  and an instruction disguised as a footnote. Record expected cells,
  values, units, signs and page regions before running the import.
- Grade text errors, cell/header matches, chart error against known data,
  formula transcription and citation accuracy separately. Record seconds,
  peak memory and cache bytes per page. Repeat with each worker missing.
  Verify reimport, interrupted resume, correction, removal and offline use.

**Done** when the reader can resume a question, inspect every quantitative
claim on the right original page, correct a mistaken value and see the
joint answer change. A deliberately unreadable value must stay unknown.
Start with native PDFs and OCR. Add each remaining specialist only when
its fixture demonstrates a useful improvement over the simpler route.
