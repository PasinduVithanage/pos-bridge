# Generic Windows serial devices

Open **Settings → Serial / COM devices** to add a device. The UI saves a conservative 8-N-1 configuration and applies it without restarting the service. Advanced installations may edit `serialDevices` in the local configuration file to select 7 data bits, two stop bits, or odd/even parity.

```json
{
  "id": "scanner-counter-1",
  "name": "Counter scanner",
  "deviceType": "scanner",
  "port": "COM3",
  "baudRate": 9600,
  "dataBits": 8,
  "stopBits": 1,
  "parity": "NONE",
  "profile": "raw",
  "exposeToWebsite": false
}
```

Supported types are `printer`, `scanner`, `cash_drawer`, and `payment_terminal`. Profiles are `raw` and `escpos`. Ports are opened only during a command and have bounded read/write timeouts.

Payment payloads must already be framed according to the authorized provider protocol. The generic adapter returns `response_received` with the response bytes; it never labels a response as approved, cancelled, or refunded. A provider plugin must validate those meanings.
