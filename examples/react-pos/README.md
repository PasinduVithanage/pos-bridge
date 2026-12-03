# React POS integration

Install or link `@terracode/pos-device-bridge`, create one `POSDeviceBridge`, call `connect()` after an explicit user action, then subscribe to `scanner.scan`. The SDK uses WebSocket events and does not poll the device endpoint.

