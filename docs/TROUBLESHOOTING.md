# Troubleshooting

- Port 17321 busy: run `Get-NetTCPConnection -LocalPort 17321`, stop the conflicting development process, or choose a validated loopback address in configuration.
- Browser receives 403: the exact browser origin is not approved. Do not weaken this to wildcard CORS.
- Browser receives 401: create a new session and keep the same Origin.
- UI theme appears unchanged immediately: close and reopen the lightweight UI process; the saved preference applies on startup.
- Driver helper rejects a package: it requires explicit confirmation, an INF file, and the matching SHA-256. Never bypass verification.
- Website session returns `approval required`: open Advanced → Website Access and approve the pending origin once, then retry the browser connection.
- A physical printer does not appear: use Scan Devices or reconnect it; discovery runs on startup and Windows device-change messages, never on a polling timer.
- Logs/config: `%AppData%\POS Device Bridge` (resolved through the Windows user configuration directory). Development scripts use the ignored repository `.posbridge` directory through `POSBRIDGE_CONFIG_DIR` so managed workspaces do not require external writes.

