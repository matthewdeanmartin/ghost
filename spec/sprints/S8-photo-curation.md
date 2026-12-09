# S8 — Photo curation with a second resident model

## Why this is a separate sprint

It needs a **second model**, which collides with the design goal set in S5:
one model, resident, server never down. The research settles it — there is no
swap:

| | size | notes |
|---|---|---|
| **SmolVLM2-256M-Video-Instruct-GGUF** | ~250 MB + mmproj | official ggml-org, Apache 2.0 |
| VisionPsy2-490M-GGUF | ~464 MB Q4_K_M | newer, less proven |
| MiniCPM-V-4.6 | 0.8B | needs `llama-mtmd-cli` |

Measured headroom on the GTX 1050 Ti: **4096 MiB total, 1350 MiB used by the
resident model, 2666 MiB free.** SmolVLM2-256M plus projector is ~500 MB, so it
runs as a **second llama-server process on its own port, permanently resident.**

Both models stay loaded. **The model-switch cost is zero, not amortised.** This
is the whole reason the sprint is viable.

## The jobs

1. **Caption pass.** New images in the watched folders get one caption each
   from the VLM. Captions are stored; the image is never modified.
2. **Album proposal.** Captions cluster into candidate albums. Clustering is
   **Go** (token overlap, date proximity) — the VLM describes, Go groups, and
   the main model only names the group. Same division as everywhere else.
3. **Nothing moves without approval.** An album is a proposal containing moves,
   each recording its origin. `internal/quiet` cannot delete; that is enforced
   by `TestNothingInThisPackageCanDelete`.

## Open questions to settle first

- **Does a 256M VLM caption well enough to cluster on?** Unknown, and the
  sprint is worthless if not. First task is a **manual spot-check on 20 real
  photos** before any code: if the captions are generic ("a photo of a person")
  they carry no clustering signal and the sprint stops here.
- **EXIF first.** Date and GPS cluster photos better than any caption and cost
  no inference. The VLM should only be asked about images EXIF cannot group.
  Possibly most of the value is EXIF alone — measure that before buying a VLM.
- **Second server lifecycle.** The ghost must still never start or stop a
  server. So the VLM server is registered as its own Task Scheduler entry, and
  the ghost's caption job skips silently when the port is not answering.

## Done when

- Second server resident; `nvidia-smi` confirms both models loaded, total under
  4 GB, with the main model's throughput unchanged (measure, do not assume).
- A caption pass over a real folder, spot-checked for usefulness.
- An album proposal visible on the admin site, approvable, and reversible.
