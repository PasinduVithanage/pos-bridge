# Device adapters

Adapters expose a `Device()` descriptor, cancellable `Execute()` method, and `Close()`. Commands are rejected when the device is hidden from websites or lacks the requested capability. Current adapters are virtual test implementations.

Implemented physical adapters: Windows spooler RAW queues, configured ESC/POS TCP printers, printer-attached ESC/POS drawers, and configurable Windows COM devices. COM adapters open the port only for a command and support raw printers, request/response scanners, drawer pulses, and provider-framed payment transport. A transport response is not interpreted as payment approval.

Configured ESC/POS TCP printers expose raw print, raster image, Code 128, QR, feed, and cut capabilities. Direct HID/raw USB and proprietary provider semantics remain separate adapters. Expensive adapters initialize only when matching configuration or hardware exists.

