# Performance baseline

Pre-implementation baseline: no runnable application existed, so RAM, CPU, startup, disk, goroutine, or handle numbers could not be measured.

Observed on the 2026-11-20 development machine during successive feature-complete smoke runs: agent working set approximately 10.7–13.7 MB and UI working set approximately 12.7–13.9 MB. The latest optimized binaries were approximately 6.15 MB agent, 5.84 MB UI, and 2.03 MB helper (about 14.02 MB total). The UI size increased when live localhost administration and diagnostics were added; it remains a separate on-demand process.

These are point-in-time build-machine observations, not low-end certification or soak results. Race testing is optional through `POSBRIDGE_RACE=1` because Windows race builds require a C compiler, which is not installed on this machine.

On the Intel Core i5-8250U development machine, the virtual scan benchmark measured approximately 632 ns/op, 600 B/op, and 9 allocations/op. The 1,000-scan test retained only the configured 128 newest events and accounted for 872 dropped-oldest events.

