#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 10: Connect two regions" {
    Build-Programs
    Start-Servers
    Wait-Server nyc 'Outbound gateway connection to "LON"'
    Wait-Server lon 'Outbound gateway connection to "NYC"'

    Start-Program global-sub "-url", "nats://localhost:5222"
    Wait-Log global-sub "Waiting for global orders"

    Title "Publishing in New York"
    Invoke-Program region-pub -url nats://localhost:4222

    Wait-Log global-sub "[RCV]" 5 5
    Show-Log global-sub
    Check ((Get-Count global-sub "[RCV]") -gt 0) "London received the messages from New York."
}
