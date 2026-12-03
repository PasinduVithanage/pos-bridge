$processes = Get-Process posbridge-agent,posbridge-ui,posbridge-driver-helper -ErrorAction SilentlyContinue
if ($processes) { $processes | Stop-Process; Write-Host 'POS Device Bridge development processes stopped.' } else { Write-Host 'No POS Device Bridge development processes are running.' }

