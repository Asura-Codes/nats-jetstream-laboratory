#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 23: NATS in the browser" {
    Build-Programs
    Start-Servers
    if (Test-PortInUse 8080) { throw "Port 8080 is in use. Stop the other program and try again." }

    Start-Program web-gateway
    Wait-Log web-gateway "HTTP:"
    Show-Log web-gateway
    Title "Open http://localhost:8080 in a browser. Stop the lab with Ctrl+C"
    while (-not $script:Programs["web-gateway"].HasExited) { Start-Sleep -Milliseconds 200 }
    Show-Log web-gateway
    throw "The web server ended."
}
