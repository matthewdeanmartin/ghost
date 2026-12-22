#!/usr/bin/env bash
# The llama-server the ghost talks to. ONE model, resident, never taken down.
#
# THIS FILE EXISTS BECAUSE THE COMMAND LIVED NOWHERE RECOVERABLE. It was in a
# running process and in a note inside a skill file. Stopping the server to
# measure something meant possibly not being able to bring it back, which is a
# bad position to be in for a service whose whole design goal is to stay up.
#
# --ctx-size 8192, and the history matters:
#
# A previous note said "raising ctx-size to 4096 on a 1,600 MiB model kills the
# load; leave it at 2048". The observation was real but the diagnosis was
# wrong. This model is GQA with only 2 KV heads, so its KV cache costs 43 KB
# per token -- 8192 tokens is 336 MiB, measured at 1697 MiB total against 4096
# available, with 2319 MiB still free.
#
# 16384 DOES fail, with "device lost on Vulkan1" -- a driver fault at a larger
# allocation, not an out-of-memory. VRAM was never the binding constraint;
# 2048 was costing a factor of four for no reason.
#
# The model's own trained context is 131072. 8192 is this machine's Vulkan
# ceiling, not the model's.
#
# WHICH MODEL: GHOST_MODEL, default granite-4.1 (S20, 2026-12-09).
#
# The operator: "after we are done benching, the best granite will be
# default for a while". The life bench (spec/HISTORY.md, S20) found Granite 4.1
# the better Granite. Its KV cache is far larger per token than MiniCPM's, so
# on this card it loads at 2048 with a full-precision cache and at 5120 with
# an 8-bit one (flash attention on); 6144 and up fail with "device lost".
# The 8-bit cache did not cost correctness: 9/10 at no life, as at 2048 f16.
#
#   GHOST_MODEL=minicpm5 ./start-model.sh   -- the previous default, ctx 8192
set -euo pipefail
# Task Scheduler starts a non-login bash. Resolve Git's utilities there too.
export PATH="/usr/bin:$PATH"
LOG="${GHOST_STATE:-$HOME/.ghost}/run/llama-server.log"
mkdir -p "$(dirname "$LOG")"
[ -f "$LOG" ] && mv -f "$LOG" "$LOG.1"
exec >"$LOG" 2>&1 </dev/null
echo "Starting model server at $(date -Iseconds)"
S=/e/github/gobbonet/llama-cpp/llama-server.exe
DEVICE=Vulkan1
case "${GHOST_MODEL:-granite-4.1}" in
  granite-4.1)
    M=/e/github/GobboNet/models/granite-4.1-3b-Q3_K_S.gguf
    CTX=5120; KV=(-fa on -ctk q8_0 -ctv q8_0) ;;
  minicpm5)
    M=/e/github/GobboNet/models/MiniCPM5-2B-Q4_K_M.gguf
    CTX=8192; KV=() ;;
  granite-4.2)
    M=/e/github/GobboNet/models/granite-4.2-3b-Q3_K_S.gguf
    CTX=2048; KV=(-fa on -ctk q8_0 -ctv q8_0) ;;
  qwen3)
    M=/e/github/GobboNet/models/Qwen_Qwen3-1.7B-Q5_K_M.gguf
    CTX=4096; KV=() ;;
  *) echo "unknown GHOST_MODEL '${GHOST_MODEL}'" >&2; exit 1 ;;
esac

# THE DEVICE IS PINNED BY POSITION, SO CHECK WHAT IS AT THAT POSITION.
#
# Vulkan numbers devices in driver enumeration order. On this laptop today
# Vulkan0 is the Intel UHD 630 that drives the screen and Vulkan1 is the
# GTX 1050 Ti. A driver update can reorder them, and then --device Vulkan1
# silently puts the model on the display GPU -- sharing it with the desktop,
# with 16 GB of "VRAM" that is really system RAM, invalidating every 4 GB
# constraint in this repo. Refuse rather than run on the wrong card.
# The ghost's model_gpu sensor checks the same thing every run, from the
# other side (nvidia-smi), so a wrong card is caught even if this is bypassed.
name=$("$S" --list-devices 2>&1 | grep -E "^\s*${DEVICE}:" || true)
case "$name" in
  *NVIDIA*) echo "device ok: $name" ;;
  *) echo "REFUSING TO START: $DEVICE is not the NVIDIA card: '${name:-not listed}'" >&2
     "$S" --list-devices >&2 || true
     exit 1 ;;
esac

# OUTPUT GOES TO A FILE, NEVER TO A CONSOLE.
#
# On 2026-12-09 a console host (OpenConsole.exe) attached to a long-lived bash
# grew to 70 GB of committed memory overnight, exhausted the commit limit and
# took the graphics stack and the machine down (System event 2004 at 09:04).
# A server that lives for days and logs every request is exactly the shape of
# process that must not be attached to a console nobody is reading.
# THE WARM CACHE (S20). One slot, so the whole context is one conversation's,
# and a folder the server may save that slot's KV cache to and restore it
# from, through /slots/0?action=save|restore. The flag only enables those
# endpoints: nothing is saved until a client asks. --cache-reuse lets a
# prompt reuse a matching chunk after an earlier part changed.
#
# --cache-ram CAPS THE HOST-MEMORY PROMPT CACHE (S22). The server keeps old
# prompts' KV in system RAM so a later request can restore a matching
# prefix; that is what lets the reflection's charter survive the
# perception calls that run between two reflections in one slot. Its
# default is 8 GiB, on a laptop whose commit limit has already been
# exhausted once (2026-12-09). 1 GiB holds about two of Granite's full
# 5120-token contexts at 8-bit (estimated ~87 KB a token), far more of
# the ~1,500-token prompts the ghost actually sends.
SLOTS="${GHOST_STATE:-$HOME/.ghost}/run/slots"
mkdir -p "$SLOTS"
echo "ghost-launch $(date -u +%Y-%m-%dT%H:%M:%SZ) Vulkan 99"
echo "model $M, ctx $CTX ${KV[*]}"
exec "$S" -m "$M" \
  --host 127.0.0.1 --port 18800 \
  --ctx-size "$CTX" "${KV[@]}" \
  -np 1 --slot-save-path "$SLOTS" --cache-reuse 256 --cache-ram 1024 \
  --batch-size 512 --ubatch-size 128 \
  --device "$DEVICE" -ngl 99 \
  --jinja --chat-template-kwargs '{"enable_thinking":false}'
