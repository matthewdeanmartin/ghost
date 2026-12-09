# S8 (PI2) — Photo curation behind a weekly model switch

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

**The operator rejected this, and was right to.** Two models fitting in 4 GB is
arithmetically true and operationally worse: both sit near the card's limit,
the main model's KV cache has less room, and a second resident server is a
second thing that can be down.

So: **one model resident, with a weekly switch window.** A ~30 s switch
amortised over a queue of hundreds of images is noise; the same switch to
caption one photo would be absurd. Hence the two conditions -- weekly, and only
if there are pictures.

This also moves the sprint to **PI2**. It is useful, not load-bearing, and it
would have distorted the VRAM budget of the thing that actually matters.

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
- **The switch is operator-owned.** The ghost still never starts or stops a
  server. The weekly swap is a scheduled operator event; the ghost checks which
  model is loaded and SKIPS the job when it is the wrong one.
- **Switching back is part of the job, not a follow-up.** A job that leaves the
  VLM resident has broken fault detection for six days to gain album names.
- **Time a real switch, twice, before relying on the window.** The tens-of-
  seconds figure is an estimate and the whole plan rests on it.

## Done when

- Second server resident; `nvidia-smi` confirms both models loaded, total under
  4 GB, with the main model's throughput unchanged (measure, do not assume).
- A caption pass over a real folder, spot-checked for usefulness.
- An album proposal visible on the admin site, approvable, and reversible.
