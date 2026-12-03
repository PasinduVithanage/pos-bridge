# Current architecture baseline

Initial inspection on 2026-11-20 found an uncommitted Go module with no source files, no assets, no tests, and several empty malformed `*mkdir` directories from an earlier attempt. Those unrelated empty directories were preserved. Go 1.25.5 and Git 2.52.0 were available; CGO, GCC, Clang, and Python were unavailable.

The implemented baseline is standard-library-only and isolates Win32 calls in `ui/dashboard/window_windows.go`. It avoids Fyne because the available machine lacks the required C compiler and because a native UI better fits the memory/storage constraint.

