# Local photo review and Photo Bench

For a Windows machine with Granite already running, the manual review works independently of Immich and Calibre. The weekly Immich job still has its own model, taxonomy, tags and move policy. No new task is scheduled.

## Try a review

Use PowerShell at the repository root. Build once if the side-by-side binary is missing. The production switch selects the real Windows Pictures folder. Review reads private images and writes private records to photos.db. Keep the command output local.

```powershell
Push-Location src
go build -o ..\ghost-photo.exe ./cmd/ghost
Pop-Location
.\scripts\review-photos.ps1 -Limit 10
.\ghost-photo.exe photos reviews --prod --limit 10
```

The launcher checks the photo curation switch, leaves Granite on loopback port 18800 and temporarily starts CPU vision on 18802. Use `-Vision smol` to compare. The default is Qwen. Each pass looks at up to 40 new items. Unchanged items already reviewed under the same model and recipe are skipped.

Only loose JPEG and PNG images in the Pictures root qualify. Subfolders, companion sets and previous moves are excluded. Go decodes up to 32 MiB and 40 megapixels and sends a JPEG up to 768 pixels on its long side. Orientation metadata is currently ignored. The models receive no filename or EXIF. Text visible in the pixels can still appear in a caption.

Granite chooses Screenshots, Memes, Running, Family, Scenery, Other or keep. The prompt asks for explicit family relationships. A model can still invent details. Keep means leave it alone. For Other, Granite may propose a short subject using words from the caption. This suggestion is display text only.

Review leaves the originals in place. Look at the image before filing. For example, if item 42 belongs in Screenshots, the first command below moves it to Pictures/Curated/Screenshots. The second reverses that move.

```powershell
.\ghost-photo.exe photos file-reviewed --prod --item 42 --folder screenshots
.\ghost-photo.exe photos undo --prod --run review-42
```

The ID and destination are operator choices. Go rechecks the hash, companions and destination, records the move and refuses to overwrite files. An undone picture stays out of subsequent filing. Reviews remain in the private history.

## HP Mini trials

Local workflow with the original letter prompt (v2), running both models on CPU

| Vision model with Granite | Subject word | Folder | Screenshots | Memes | Ordinary called clutter | Mean per image |
| --- | --- | --- | --- | --- | --- | --- |
| SmolVLM2 500M | 14/20 | 13/20 | 2/4 | 0/4 | 1/12 | 3.66 s |
| Qwen3-VL 2B | 20/20 | 17/20 | 4/4 | 1/4 | 0/12 | 6.63 s |

The lost meme hits between Qwen replay and the local run matter. Thumbnail conversion changed the descriptions. Even when the description mentioned humor, Granite could still choose Other.

V3 used “meme, captioned emoji, reaction graphic or visual joke” and the example “An emoji with a funny caption”. This improved meme recall but introduced false positives, including a motorcycle called a screenshot. V4 kept the v2 example “A reaction image with a punchline” and only appended “, including captioned emoji” to the original definition “meme with a visual punchline or funny text”.

**The manual review defaults to Qwen plus Granite v4.** Replaying the actual thumbnail captions gave the following scores. The v3 and v4 files measure only the new Granite decision. These are prompt comparisons on saved inputs, with no second vision pass.

| Vision captions | Granite prompt | Folder | Screenshots | Memes | Ordinary called clutter |
| --- | --- | --- | --- | --- | --- |
| Smol | v3 | 14/20 | 2/4 | 2/4 | 2/12 |
| Qwen | v3 | 18/20 | 4/4 | 3/4 | 1/12 |
| Smol | v4 | 16/20 | 2/4 | 2/4 | 0/12 |
| Qwen | v4 | 18/20 | 4/4 | 3/4 | 0/12 |

The v4 Qwen misses were the pizza-after-a-5K meme (Other) and the printed page (keep). Prefer manual review until there is evidence from a wider mix of images.

The old task combined folder selection and tags on 12 public images. Under the strict completion check, four Smol replies and one Qwen reply hit the token cap. The old prompt produced acceptable folders on 2/12 with Smol and 1/12 with Qwen. That taxonomy has different targets.

The album experiment uses 12 [scikit-image examples](https://github.com/scikit-image/scikit-image/tree/v0.20.0/skimage/data), four mock app captures and four original emoji jokes. The ordinary cases test false positives. Three accept either Other or keep. A subject hit only means an expected word appeared. It does not establish that the details are true. There are no positive Family, Scenery or Running photographs here. A running app and a post-race joke test the boundaries. These are development examples used for tuning. Real-world accuracy needs a fresh, privately labeled sample.

With the same short Qwen captions, changing Granite from full folder names to one letter with examples raised accepted answers from 5/20 to 19/20. Asking Qwen to pick the folder directly got 16/20, including all four memes and two screenshots. Replay reuses recorded caption times. Direct omits captioning altogether. Local runs include JPEG conversion, both models, optional name generation and database work. Times exclude server startup, vary with CPU load and are indicative. Raw suggestions in the Smol local trial predate the word check, which now hides invented labels such as “horsemute”.

## Reproduce the experiment

Use a cache with `bee-v1/cpu-b12977/llama-server.exe`, `bee-v1/granite-4.1-3b-Q3_K_S.gguf` and the following model pairs. The runner never downloads weights.

* `vision/qwen3-vl-2b` contains the [Qwen3-VL 2B Instruct](https://huggingface.co/Qwen/Qwen3-VL-2B-Instruct-GGUF/tree/52d6c8ffea26cc873ac5ad116f8631268d7eb503) Q4_K_M weights and Q8_0 projector.
* `vision/smolvlm2-500m-q8` contains the [SmolVLM2 500M Video Instruct](https://huggingface.co/ggml-org/SmolVLM2-500M-Video-Instruct-GGUF/tree/ccd7aae53bcb1997355c2f094959e72b3642ce17) Q8_0 weights and Q8_0 projector.

See [run.py](run.py) for exact filenames. Each invocation requires a fresh output directory, free ports 18931 and 18802, and Go. It checks fixture hashes against [cases.json](cases.json) and fetches missing public samples if absent from vision/public-v1. The mock PNGs are frozen. Render alternatives with `node ui/scripts/photo-fixtures.mjs <scratch-directory>` on Windows with Edge and the UI dependencies installed. Fonts can change the hashes.

```powershell
$cache = Join-Path $env:LOCALAPPDATA GhostBench
python -X utf8 models/photobench/score.py
python -X utf8 models/photobench/run.py $cache "$cache/vision/trial" --local
python -X utf8 models/photobench/score.py "$cache/vision/trial"
```

Use `--model qwen` or `--model smol` to select one. Omit `--local` for the original task, or substitute `--albums` for the first album prompt, `--direct` for visual classification or `--replay qwen-local` or `--replay smol-local` for the current Granite prompt on frozen local captions. Plain `--replay` uses the earlier Qwen captions. A truncated reply counts as a miss. Infrastructure errors fail the run. Only public examples belong in [results](results).
