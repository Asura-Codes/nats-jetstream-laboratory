#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 9: Survive the loss of a server" {
    Build-Programs
    Start-Servers

    # Every server must know the two others. Without this check a message can get lost at the start.
    foreach ($port in 8221, 8222, 8223) {
        Wait-Until "the cluster" {
            @((Invoke-RestMethod "http://localhost:$port/routez").routes.remote_name | Sort-Object -Unique).Count -ge 2
        }
    }

    Start-Program chaos-sub
    Wait-Log chaos-sub "Listening"
    Start-Program chaos-pub
    Wait-Log chaos-sub "[RCV]" 5

    Title "Stopping n1, the server of the subscriber"
    Compose stop n1
    Start-Sleep 5

    Title "Starting n1 again"
    Compose start n1
    Start-Sleep 5

    Show-Log chaos-pub
    Show-Log chaos-sub
    Check ((Get-Count chaos-sub "Reconnected to") -gt 0) "the subscriber connected again."
}
