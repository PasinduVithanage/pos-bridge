# Windows pixel printing

Windows printer queues expose `PRINT_PDF`, `PRINT_HTML`, `PRINT_IMAGE`, and `PRINT_DOCUMENT` in addition to RAW `PRINT`. Pixel jobs use the packaged Microsoft Edge WebView2 renderer and the selected Windows printer driver.

The Windows WebView2 Runtime must be installed. It is normally included with current Windows and Microsoft Edge installations. The portable package must keep these files beside `posbridge-agent.exe`:

- `posbridge-pixel-print.exe`
- `Microsoft.Web.WebView2.Core.dll`
- `Microsoft.Web.WebView2.WinForms.dll`
- `WebView2Loader.dll`

## Command example

```json
{
  "deviceId": "windows-printer-...",
  "capability": "PRINT_HTML",
  "action": "print_invoice",
  "payload": {
    "text": "<!doctype html><html><body><h1>Invoice</h1></body></html>",
    "documentName": "Invoice 1042",
    "options": {
      "pageWidthInches": 8.27,
      "pageHeightInches": 11.69,
      "marginTopInches": 0.25,
      "marginRightInches": 0.25,
      "marginBottomInches": 0.25,
      "marginLeftInches": 0.25,
      "orientation": "portrait",
      "duplex": "long_edge",
      "colorMode": "color",
      "copies": 1,
      "scaleFactor": 1,
      "pagesPerSide": 1,
      "pageRanges": "1-3",
      "printBackgrounds": true,
      "headerAndFooter": false
    }
  }
}
```

For PDF and image jobs, send `dataBase64`. `PRINT_DOCUMENT` additionally requires `format` (`pdf`, `html`, `png`, `jpg`, `jpeg`, `gif`, `bmp`, or `webp`). Driver-unsupported duplex, color, or media settings are reported by WebView2 instead of being silently presented as successful.
