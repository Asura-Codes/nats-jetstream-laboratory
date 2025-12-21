#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 11: A device that works offline" {
    Build-Programs
    Start-Servers

    Start-Program hub-monitor
    Start-Program sensor-node "-hub", "nats://localhost:7422"
    Wait-Log hub-monitor "sensors.temp" 3

    Title "Stopping the hub for five seconds"
    Compose stop hub
    Start-Sleep 5

    Title "Starting the hub again"
    $before = Get-Count hub-monitor "sensors.temp"
    Compose start hub
    Wait-Log hub-monitor "sensors.temp" ($before + 2) 90

    Show-Log sensor-node
    Show-Log hub-monitor
    Check ((Get-Count hub-monitor "sensors.temp") -gt $before) "the sensor reaches the hub again."
}
