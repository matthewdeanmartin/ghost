# Recovering the model server after a GPU loss

Two consecutive managed-laptop logs ended at a new inference with Vulkan device loss. Subsequent requests were refused. The records do not establish a specific power transition. A successful health probe before a turn cannot guarantee the next GPU operation will work.

## What runs

Production on the Windows lenovo profile uses the existing **Ghost model server** task for the standard loopback endpoint. Windows still owns startup and the configured launcher. No re-registration is needed if the task is present and enabled. The local and go-only profiles, Linux observation mode, canary, fixture runs and benchmark clients do not initiate recovery. The photo workflow uses the Git for Windows Bash path when returning from a deliberate model switch.

- The admin site's existing harness check runs shortly after startup and about every five minutes while awake. A refusal leads to a nonblocking attempt to acquire the shared lock. A busy lock leaves the model alone.
- A real production wake checks before work while holding that lock. Both paths honor the battery policy. Neither needs the other to be running.
- A broken non-streaming completion or failed context query can trigger the same recovery during the wake. Only after verifying the expected model name and positive context size does Go replay that interrupted request once. Normal validation and retry limits still apply separately. No replay of slot writes, tools, mail or interactive chat.
- Two refused connections under lock, separated by a second, are required. Slow responses, a busy port, an HTTP error and a timeout alone do not authorize a restart. No process is killed. The task's IgnoreNew setting is an additional duplicate guard.
- A marker in the run directory reserves one launch per 15 minutes across processes. Verification is bounded by 45 seconds after the initial refusal and by the calling context. A missing task, failed launch or failed readiness check leaves the ordinary failure path available. The latest attempt and outcome are visible in **Harness → Model**. An unreadable marker prevents a launch.

For a deliberate offline interval, set `model.disable_recovery` to `true` in the private configuration and restart the production admin site so it reloads configuration. A tool that takes the shared lock throughout a model swap already excludes recovery. A process that keeps listening while hung still needs operator attention.

## Commissioning

After deploying the binary and UI, check the Windows task is enabled, the admin page shows recovery on and the resident matches the machine configuration. After a natural interruption, inspect the latest attempt, live slot and the next completed reflection. A verified model name and context are readiness checks. The next successful inference is the evidence of functioning GPU generation. If crashes continue, preserve the two rotated server logs and compare them with Windows power events before attributing a cause.

Automated tests cover a refused native loopback connection, transient disappearance, cooldown, disabled profiles, cancellation, launch failure, model readiness polling and dropped HTTP requests. They use temporary files, local fixture servers and a fake task starter. They do not disconnect a live model or execute a remote task.
