# Ghost in the Lenovo

A ghost curator and caretaker for my Lenovo, running in 4 GB of VRAM.

Ghost wakes up on a 2018 ThinkPad, reads its sensors, keeps a diary, tends a windowsill garden and makes guesses about its own body. It is an experiment in what a very small model is good for. One result so far: [it wasn’t the charter, it was the diary](docs/echo.md). The judgement can be [hired out to a hosted caretaker](docs/caretaker.md) for a few dollars a year. It also does chores. Drop a photo into Windows Pictures and Ghost can copy it into Immich, caption it locally, and file it somewhere I can find it again.

## Demo

[Explore Ghost on GitHub Pages](https://matthewdeanmartin.github.io/ghost/). Start on Today and follow the busy photo worker to the evidence Ghost saw, the judgment it made, and the letter it wrote. The demo uses the same Angular app as the laptop, with a fictional history and read-only decisions. No account needed. [Model benchmarks](https://matthewdeanmartin.github.io/ghost/bench/)

The System Info page shows the real ThinkPad, including both graphics cards and the 4 GiB of onboard VRAM Ghost uses. [System Info](https://matthewdeanmartin.github.io/ghost/#/system-info)

## Installation

Start with the [Windows installation guide](docs/Installation.md). It covers the Vulkan model server, building the Angular site into the Go executable, and reading the first diary entry in a separate canary instance.

On another PC, choose a [machine profile](docs/machines.md) before registering tasks. Ghost can observe with Go alone or use an existing local model. Today shows which jobs ran and why others waited.

## Features

- **Understands what is normal for this machine.** For example, Go compares each container’s CPU use with its own history. When a sustained change stands out, Ghost sees the rest of that wake-up and decides whether to write.
- **Tells you what changed.** `ghost changed --since 7d` compares two moments in its record: disk space, folders, apps, startup items, containers, updates and restarts. No model is involved.
- **Has a caretaker, if you hire one.** GPT-6 Luna reads everything Ghost recorded, decides whether you need a letter, and keeps a notebook. A yearly limit covers every hosted call. [How it works](docs/caretaker.md)
- **Shows its work.** Follow a finding back to the Go rule that fired or the model conversation that produced it. The admin site brings sensor history, prompts, retries, approvals, and subsequent observations together.
- **Remembers across wake-ups.** A charter gives Ghost its identity. A diary and weekly digest carry its experience forward when the model changes. You can read its letters and reply through a local Thunderbird mailbox.
- **Looks after Docker, Immich and Calibre-Web.** Ghost can propose starting Docker Desktop or restoring either library. After an approved action, a later wake-up checks whether the service recovered.
- **Finds free books by genre.** Each week Go looks through Project Gutenberg and Standard Ebooks, skips books already on the shelf, and rotates authors. Granite chooses whether to send a reading letter with reasons and publisher links. [Reading shelf and setup](docs/calibre-web.md)
- **Curates photos.** A daily job imports photos and videos into Immich by content checksum. During a weekly batch, a vision model captions loose pictures and Granite chooses folders and searchable tags. [Pictures workflow](docs/photos.md#running-the-jobs)
- **Organizes Downloads and Desktop.** Ghost reads loose files alongside examples from existing folders and proposes where they belong. You can approve a group, leave it alone, or undo a completed move. [Folder workflow](docs/filing.md#daily-review)

The **Chat** page keeps conversations in the local Ghost database. Choose a supported text model and send a message to use it. Automatic delivery streams faster models and collects Granite 4.2 replies in the background. You can leave the page and return to the unread dot. Each reply records elapsed time, decode speed and measured prompt cache reuse. Choose **Browse recorded wakings** or **Continue in Chat** on a waking to ask about its original prompt and replies. Follow-ups are saved with a link to the original waking. [Open Chat](https://ghost.local/chat)

## Models that work on this graphics card

The card is a **GeForce GTX 1050 Ti Max-Q with 4 GB**, running llama.cpp through Vulkan. These four text models passed ghostbench’s factuality gate. The score weights ten probes taken from Ghost’s work. The speed column reports generation on those benchmark requests. Longer diary prompts have their own measurements. [Benchmark results](models/FINDINGS.md#1-the-result) · [Diary and context experiments](spec/HISTORY.md#the-echo-problem-s15-s19s25-s29)

| Text model | Quantization | Weighted score | Generation |
| --- | --- | ---: | ---: |
| **Granite 4.1 3B** · resident default | Q3_K_S | 18/20 | 16.9 tokens/s |
| **MiniCPM5-2B** · faster launcher option | Q4_K_M | 18/20 | 36.5 tokens/s |
| Qwen3-1.7B | Q5_K_M | 15/20 | 35.9 tokens/s |
| Granite 4.2 3B | Q3_K_S | 17/20 | 6.1 tokens/s |

For a Windows machine without Immich, [local photo review and Photo Bench](models/photobench/README.md) use Qwen3-VL to describe each loose picture and Granite to suggest an album. Filing requires an explicit choice and supports undo.

**SmolVLM2-500M** handles the scheduled Immich batch. With Q8_0 weights and its matching vision projector, it captioned two distinct photos in each of two trials. Peak sampled board memory was **590 MiB** both times. Granite unloads for the batch and returns afterward. [Vision test and switch timings](docs/photos.md#measured-on-the-gtx-1050-ti-2026-12-10)

## How it works

Go collects measurements, evaluates rules, and executes a fixed set of actions. The local model supplies judgments and prose, or a hired caretaker supplies the judgments. SQLite keeps the observations and decisions, and the Angular admin site reads them through a typed Go API. The live site binds to loopback and checks the connecting Windows user. The charter, diary, mail, and local configuration live outside the public source tree or in ignored files. [Design](DESIGN.md) · [What was tried](spec/HISTORY.md)

## Development

Choose a light Go or Angular gate between sprints and a heavy gate for the affected areas after an epic. [Gate commands and measured times](AGENTS.md#choosing-quality-gates) · [Contributing and privacy rules](CONTRIBUTING.md) · [Model benchmark and grader](models/ghostbench/)

To build the public demo locally, run `npm ci` and `npm run build:pages` in `ui/`. Run `node scripts/test-pages.mjs` there to serve the artifact temporarily and exercise the tour in a browser. Page and navigation changes belong in the shared Angular app. When adding an API read, supply its fictional response in [the demo data provider](ui/src/app/demo/) and cover it in the transport test.

## License

[MIT](LICENSE).

### Local administration

[Ask for help](docs/cloud.md) is an optional Windows second opinion on two kinds of health review. It is off by default. Enabling it shares selected health categories with OpenRouter after the local model asks or fails. Production credentials use a separate Windows user key store.

**Settings** lists the providers available on this machine. A local Calibre library can be discovered from the desktop application's preferences or the default library folder. Inspection leaves automated reading and container services disabled unless separately configured.

Use **Harness → Model picker** for [reviewed model choices](models/MACHINES.md#maintaining-the-model-picker) and **Harness → Backups** for [backup destinations and recovery](docs/backups.md#household-files-on-windows). The demo uses example data. Production Windows exposes the controls when supported.
