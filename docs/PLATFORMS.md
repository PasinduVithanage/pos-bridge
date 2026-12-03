# Platform support

## Windows

Windows uses Winspool RAW queues, configured TCP/COM adapters, the native tray, Windows driver discovery, and the Edge application-mode dashboard.

## Linux

Linux AMD64 and ARM64 builds use CUPS (`lpstat` and `lp`) for printer discovery and printing, `stty -F` plus `/dev` for serial devices, and `xdg-open` for the dashboard. Install CUPS client commands and ensure the user belongs to the groups required to access the configured serial device. RAW jobs use `lp -o raw`; PDF, image, and document jobs use the configured CUPS filters.

## macOS

macOS Intel and Apple Silicon builds use the system CUPS commands, `stty -f` plus `/dev` for serial devices, and `open` for the dashboard. macOS may require user approval for removable-device access. Printing support depends on the installed queue and its driver/filter capabilities.

The macOS/Linux agent currently runs without a native tray icon. Start it through the launcher or an OS login service. Cross-compilation verifies the binaries; release certification still requires execution and hardware tests on each target operating system.
