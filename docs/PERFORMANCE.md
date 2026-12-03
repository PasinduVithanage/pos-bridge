# Performance

The agent has no ticker, heartbeat, discovery loop, or resident graphical framework. It wakes for network requests and event/command activity. The UI is a separate native process. Logs rotate at 5 MiB with four retained files. Event queues, sessions, WebSockets, and virtual work are bounded.

Performance targets remain targets until measured on representative Windows 10/11 hardware. Soak plans cover one hour idle, 1,000 scans, 500 print jobs, 1,000 reconnects, offline backoff, repeated arrival/removal, UI open/close, and a 24-hour run.

Automated bounded-load tests now execute 1,000 virtual scans, 500 print jobs, and 1,000 session creations. Offline TCP tests verify backoff without a background retry worker.

