#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 14: Watch the server" {
    Build-Programs
    Start-Servers

    Start-Program sys-monitor "-url", "nats://admin:password@localhost:4222"
    Wait-Log sys-monitor "Monitoring"
    Start-Sleep 1

    Title "Connecting and disconnecting a client"
    Invoke-Program trigger

    Wait-Log sys-monitor ".DISCONNECT" 1 5
    Show-Log sys-monitor
    Check ((Get-Count sys-monitor ".CONNECT") -gt 0) "the server reported the new client."
}
