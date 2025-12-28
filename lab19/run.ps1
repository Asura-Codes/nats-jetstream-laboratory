#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 19: Receive MQTT messages" {
    Build-Programs
    Start-Servers

    Start-Program central-processor
    Wait-Log central-processor "Listening"
    Start-Sleep 1

    Title "Sending ten values with MQTT"
    Invoke-Program meter-simulator

    Wait-Log central-processor "[NATS RCV]" 10 5
    Show-Log central-processor
    Check ((Get-Count central-processor "[NATS RCV]") -eq 10) "all ten values arrived."
}
