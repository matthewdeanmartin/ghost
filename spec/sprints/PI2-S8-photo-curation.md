# Photo curation behind a weekly model switch (PI3, formerly S8)

## Why this is a separate sprint

Granite and the vision model take turns on the 4 GB card. The operator
confirmed this choice on 2026-12-10. A weekly batch with pictures queued
justifies unloading Granite while the specialist works. The switch window
ends when Granite is back on the card and answers a text request.

## Measuring a candidate on this laptop

Use the Q8_0 weights and matching Q8_0 vision projector from
[SmolVLM2-500M-Video-Instruct-GGUF](https://huggingface.co/ggml-org/SmolVLM2-500M-Video-Instruct-GGUF/tree/ccd7aae53bcb1997355c2f094959e72b3642ce17).
Stage both files before the window. Hold Ghost's normal run lock, verify
its inference slot is idle, and identify the Granite process by the endpoint
it serves. Record dedicated memory with Granite unloaded. Sample the same
card every 200 ms through model load, image encoding and caption generation:

```
nvidia-smi --query-gpu=memory.used --format=csv,noheader,nounits -lms 200
```

Use a temporary loopback llama-server with the model, its `--mmproj`,
GPU projector offload, 2048 tokens of context, one slot, batch size 256 and
microbatch size 128. Check the selected Vulkan device by name and confirm
`/props` reports vision. Send each image as an `image_url` data URL to
`/v1/chat/completions`. Give the two pictures neutral filenames and the
same question: “Describe the main subject and setting of this photo in one
sentence.” The public [astronaut](https://github.com/scikit-image/scikit-image/blob/v0.20.0/skimage/data/astronaut.png)
and [coffee](https://github.com/scikit-image/scikit-image/blob/v0.20.0/skimage/data/coffee.png)
photos have distinct subjects. Check the answers against both pictures.
Stop the vision process, restore Granite with its usual launcher, then
verify its model identity, health and a fresh text reply before releasing
the lock.

### Measured on the GTX 1050 Ti, 2026-12-10

Two operator-authorized switches used the same weights, images and prompt,
with greedy decoding and a 64-token reply limit. Both started at 0 MiB of
reported NVIDIA memory after unloading Granite. Both peaked at **590 MiB
of 4096 MiB** sampled across the board. The second run also verified the
vision server's PID in the NVIDIA compute-process list.

| Trial | Vision ready | Astronaut caption | Coffee caption | Granite healthy again, measured from unload |
|---|---:|---:|---:|---:|
| First | 3.39 s | 3.16 s | 1.32 s | 50.21 s including launcher recovery |
| Repeat | 2.79 s | 3.02 s | 4.16 s | 18.66 s |

Both trials produced identical captions. The astronaut caption picked out
the orange suit and US flag, calling the shuttle model behind her a rocket.
The coffee caption picked out the red cup, wooden table and spoon. These
are two public examples. Album usefulness still needs the 20-photo trial.

On the first restore the model-server scheduled task returned success while
the endpoint stayed down. Invoking `start-model.sh` directly via Git Bash
brought Granite back. The repeat used that launcher directly and restored
Granite in 7.09 s. Both restores returned a fresh text reply. After the
repeat the Granite endpoint's PID was back on NVIDIA and the temporary
vision endpoint was closed.

## Running the jobs

S49 runs daily at 12:30 local time. It resolves the signed-in user's Windows
Pictures known folder, recursively reads the image and video formats the local
Immich server advertises and checks SHA-1 with Immich. It streams missing
assets into the laptop user's upload library. Source files stay in Pictures and a
rename does not create another Immich asset. A match in Immich's trash stays
there. Other file types are left alone.

S50 runs Sundays at 14:30 local time, with up to 40 new pictures per window.
It captions an Immich preview of each eligible loose image, keyed by its
content hash in the private `photos.db`. Once Granite is resident again it
reads the caption, selects a Go-defined folder or chooses to leave the image
in place, and supplies up to three searchable subject tags. Go owns the
paths under `Pictures/Curated`. The original filename is retained. Existing
subfolders stay intact and pictures with XMP, AAE or a companion video stay
together. The journal records intent before moving, refuses collisions, and
remembers undo. The daily import also delivers outstanding tags to Immich.
Old S8 album proposals remain a separate future idea.

Keep the Immich key in the operator's private `.env` beside `config.json`
as `IMMICH_API_KEY`, or set that environment variable. The key needs access
to checksum checks, upload, preview reads, and tag creation and assignment.
Use the validated loopback Immich URL from Ghost's config. Install the two
Task Scheduler tasks from PowerShell with `.\scripts\photos.ps1 -Job Install`.
They run as the signed-in user, with catch-up when available. The weekly
operator script takes Ghost's run lock, checks for work before unloading
Granite, and restores and probes Granite in a finally block. Its weights and
projector come from the benchmark cache; supply `-VisionDir` to use another
location when installing. Job summaries live in the private state run folder.

The first live batch verified a recursive import, a 20-picture caption
preview, reversible moves and matching tags read back from Immich. A run
through the daily Windows task after the moves created zero new assets.
Hashes of every source file and the existing subfolder layout matched the
pre-move snapshot. An injected caption-command failure also exercised the
weekly script's recovery: vision exited and Granite answered a text request.

```powershell
.\ghost.exe photos import --prod
.\scripts\photos.ps1 -Job Preview -Limit 20
.\ghost.exe photos status --prod
.\ghost.exe photos undo --prod --run BATCH_ID
```

Immich's **Tags** view shows the labels under **Ghost**. Enable Tags in the
account's feature settings if the view is hidden. Explorer and Windows Search
can use `System.Keywords` on formats with a suitable property handler, such
as JPEG and TIFF. Storing these labels in Immich keeps the file bytes stable
for deduplication across formats. [Immich tags](https://docs.immich.app/features/tags/)
and [Windows photo keywords](https://learn.microsoft.com/en-us/windows/win32/wic/-wic-photoprop-system-keywords).
