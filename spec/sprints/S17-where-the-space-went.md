# S17 — where the space went

PI1. Planned 2026-12-09, replacing "the disk sensor believes C: is full".

## Why

On 2026-12-09 the ghost wrote two critical letters saying C: had 0.2 GB free.
They were **true**. C: really filled overnight and recovered by mid-morning,
and the sensor has agreed with the operator ever since. The likeliest cause is
on record (see the agent memory on unbounded scans): a runaway console host
during an agent's whole-profile scan grew `pagefile.sys` to about 40 GB.

So the sensor was right, and the letter was still useless. It said *that* the
disk was full, not *what* filled it. Running out of space is a chronic problem
on this machine. The operator's usual tool is WinDirStat; this sprint gives the
ghost a small, safe one of its own.

## Decisions (operator, 2026-12-09)

| Question | Decision |
|---|---|
| What measures | **A Go walker with a budget.** Stdlib, nothing to install. Hard caps on depth, entries and time. |
| When | **Only when a volume is low** (below the disk warning threshold), with a cooldown. There is no nightly baseline, so "what grew" compares with the previous low-space scan, if there was one. |
| Off limits | `C:\Windows`, `Program Files*`, `ProgramData\Microsoft`, `System Volume Information`, `$Recycle.Bin`, `Recovery`, other users' profiles. Not entered: *"we ain't deleting that"*. |
| Hibernation and page files | **Measured, never relitigated.** Reported in one line, and called out only when one changed size since the last scan. |
| Perception | **Go, not the model.** The scan is a Go perception: no model call and no zombie. Its section of the letter is Go's words. |
| Testing | Canary runs only. |

## Shape

- **`internal/diskuse`**: `Scan(ctx, root, Options)`. It returns the largest
  folders, a few levels deep with the top few children at each level, plus
  the system files at the root (pagefile, hiberfil, swapfile). It never
  follows a symlink or junction, and never enters an off-limits path. It stops
  at the first budget it hits and says which one, so a partial answer is
  labelled as partial. It holds only running totals, never a list of every
  file.
- **The `disk_usage` sensor** reads free space itself, scans only the low
  volumes, and compares with the last scan stored in `reading`. It is
  never `Interesting`, so the model never judges it.
- **The letter:** when a scan ran, a Go-written section is added under the
  disk finding, saying where the space is and what grew since the last scan.
- **`ghost space [path]`**: the same scan on demand, from the command line,
  for the operator's own use (the WinDirStat job).

## Done when

- [x] Tests on a temporary tree: sizes add up, off-limits paths are skipped,
      each budget stops the scan and is reported, "what grew" names the
      folder and not its ancestors, an unchanged pagefile is not mentioned
      again. Following links is tested against the real "Application Data"
      junction: creating a symlink needs a privilege this account lacks.
- [x] A canary run on this machine with C: below the threshold produced the
      section: 2.4 million entries, 166 GB measured, 38 s, complete. A third
      run the same hour said "not rescanned", through the store.
- [x] `ghost space` prints the same report; the sensors page shows the latest.
- [x] `go vet`, `go test`, `make check` pass.

## What the first real scan showed (2026-12-09)

- **Speed:** one thread measured 36 GB in 60 s and stopped. Four workers
  measure the whole accessible C: in 40-90 s, so the defaults are four
  workers, 5 million entries and 3 minutes. Memory does not grow with
  entries: only totals are kept.
- **Order matters for a partial scan:** a folder's files are counted before
  its subfolders, because the first scan ran out of time inside `Users`
  before reaching `pagefile.sys`.
- **The gap:** C: uses about 395 GB and the scan accounts for 166 GB. The
  rest is in folders the scan does not enter (by design) or cannot read
  unelevated. The report names the unreadable folders. The best lead is
  `C:\Users\Public\Documents\Hyper-V`, the default home of Hyper-V
  virtual disks, which only an administrator can measure.
- **The pagefile:** 2.0 GB today. On the morning C: filled, it had grown to
  about 40 GB.
