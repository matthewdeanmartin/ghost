# Mini PC candidates · 13 December 2026

The [S62 download plan](../../spec/sprints/S62-larger-models.md) uses
[pinned files, exact sizes and publisher hashes](candidates.json).

For subsequent trials see the [HP record](../hp-mini/README.md) and
[scaling report](SCALING.md). The original research below predates downloads.

These five files each fit below the cached GPT-OSS 20B
weight file (12.11 GB). Sizes below are decimal download sizes. Peak
resident memory depends on runtime, buffers and context. None of these
files was downloaded or scored in this round.

| Candidate | GGUF | What to test |
| --- | --- | --- |
| [LFM2.5 8B A1B](https://huggingface.co/LiquidAI/LFM2.5-8B-A1B) | [Q4_K_M · 5.16 GB](https://huggingface.co/LiquidAI/LFM2.5-8B-A1B-GGUF/tree/main) | First choice. A hybrid mixture of experts with 8.3B total and 1.5B active parameters. Check whether routing improves on LFM2 without repeating its backup fabrication. |
| [MiniCPM5 15B A2.5B](https://huggingface.co/openbmb/MiniCPM5-15B-A2.5B-GGUF) | [Q4_K_M · 9.12 GB](https://huggingface.co/openbmb/MiniCPM5-15B-A2.5B-GGUF/tree/main) | Larger MoE sibling of the 2B candidate. The card calls for llama.cpp b12847 or later. Keep b12774 for the old runs and rerun a control on the new build. |
| [Gemma 4 E2B IT](https://huggingface.co/google/gemma-4-E2B-it) | [Q4_K_M · 3.11 GB](https://huggingface.co/unsloth/gemma-4-E2B-it-GGUF/tree/main) | Per-layer embeddings, 5.1B including embeddings and 2.3B effective. Compare text-only summaries with Gemma 3 1B. |
| [Nemotron 3 Nano 4B](https://huggingface.co/blog/nvidia/nemotron-3-nano-4b) | [Q8_0 · 4.23 GB](https://huggingface.co/ggml-org/Nemotron-3-Nano-4B-GGUF/tree/main) | Hybrid Mamba and Transformer model. Measure prompt processing separately from answer length. |
| [Qwen3.5 4B](https://huggingface.co/Qwen/Qwen3.5-4B) | [Q4_K_M · 2.74 GB](https://huggingface.co/unsloth/Qwen3.5-4B-GGUF/tree/main) | Gated DeltaNet and gated attention. Compare with 0.8B and 2B on evidence changes and total task time. |

## Machine constraints

The [i7-12700T](https://www.intel.com/content/www/us/en/products/sku/134596/intel-core-i712700t-processor-25m-cache-up-to-4-70-ghz/specifications.html)
has a UHD 770 with 32 execution units. Windows and Vulkan both detected
the integrated GPU. It [shares system memory](https://www.intel.com/content/www/us/en/support/articles/000020962/graphics.html).
The CPU-only build ran four threads with GPU offload set to zero.

Keep one third of visible RAM as the model budget, about 21.2 GiB here.
Use resident peak and available system memory together. The CPU process
meter alone cannot establish GPU memory use. Before changing backends,
compare one fixed GGUF on CPU and Vulkan with the same runtime revision,
context and workload. Include a normal desktop task to check responsiveness.
Retest at the actual Ghost context before treating a Bee result as a fit.
