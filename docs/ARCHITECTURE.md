# Architecture

The product uses three processes. `posbridge-agent.exe` owns the localhost server, device registry, adapters, command routing, event routing, sessions, permissions, queues, configuration, and bounded logs. `posbridge-ui.exe` is a pure-Go native Windows process started only for Advanced settings and exits when its window closes. `posbridge-driver-helper.exe` accepts only a separately confirmed, SHA-256-verified INF path, delegates to Windows `pnputil`, and exits.

The agent attempts a minimal Explorer notification icon with Advanced, permission-mode, and Exit actions. If the interactive shell rejects notification icons (as in some managed/headless sessions), the hidden notification window remains active for hardware events and the hardware bridge stays healthy.

The event bus retains only the newest 500 normalized events for the trusted Activity view. WebSocket subscribers have their own bounded drop-oldest queues; activity retention never stores completed print payloads.

The device pipeline is identity → transport → protocol/driver → adapter → capabilities → commands/events → standard API. Core packages do not depend on Windows UI code. Hardware-specific work belongs behind the adapter interface.

All work is event-triggered. There is no discovery loop. Network retry implementations must use cancellable 1/2/5/10/30/60-second backoff. Queue limits are explicit, and subscribers drop their oldest event under pressure rather than growing memory.

Installed Windows printers are enumerated with cached `PRINTER_INFO_4` data at startup and after Windows arrival/removal messages. Windows RAW and ESC/POS TCP jobs each use bounded worker queues. TCP failures set command-driven retry deadlines; they do not create reconnect loops.

