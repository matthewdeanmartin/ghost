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
set -euo pipefail
S=/e/github/gobbonet/llama-cpp/llama-server.exe
M=/e/github/GobboNet/models/MiniCPM5-2B-Q4_K_M.gguf
exec "$S" -m "$M" \
  --host 127.0.0.1 --port 18800 \
  --ctx-size 8192 \
  --batch-size 512 --ubatch-size 128 \
  --device Vulkan1 -ngl 99 \
  --jinja --chat-template-kwargs '{"enable_thinking":false}'
