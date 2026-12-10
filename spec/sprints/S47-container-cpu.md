# S47 — Container CPU and the decision to write

Built 2026-12-10. The operator asked for a letter when the ghost understands
what is normal and judges a change worth mentioning.

On a tier-1 wake-up, Go takes three local `docker stats --no-stream` samples
a minute apart. One hundred percent is one core. The collector asks for
specific running container IDs and excludes the two count-only lab stacks
before requesting stats. A container needs the same ID in all three samples
to contribute a window.

For each name and image, Go calculates the median and 90th percentile of its
CPU samples from the previous 14 UTC days. It stores today's three values,
the comparison values, and the number of windows and days behind them. Six
windows spread over three earlier days establish the initial baseline. A
new service or changed image builds its own history. Simulations use the
comparison captured in their fixture.

When all three samples exceed the service's historical 90th percentile by
more than one percentage point, the ghost gets the measurements and the rest
of this wake-up's sensor context. It sees up to six candidates, in order of
their smallest observed excess over normal. It can keep quiet or write about
one. Workload intent stays unknown unless the evidence explains it. Both
choices and the exact prompt are recorded under Wakings. Only an accepted
choice to write adds a CPU finding to a letter. The existing heartbeat
continues on its own schedule.

The sample interval, minimum history, and jitter allowance are initial
settings. The tests exercise cold start, transient spikes, a normally busy
worker, a departure below 10%, both mail choices, and rejected decisions.
The first live canary recorded three samples for each of the three healthy
Immich services over 132 seconds. It produced zero CPU findings during
cold start. Judging notification quality takes several days of live history.
