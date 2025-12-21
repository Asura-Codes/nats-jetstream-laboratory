#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 13: Collect data from branches" {
    Build-Programs
    Start-Servers
    Wait-Server leaf "Leafnode connection created"

    Start-Program hq-aggregator
    Wait-Log hq-aggregator "Connected to HQ Hub"
    Start-Sleep 1

    Title "Reporting sales in the branch"
    Invoke-Program branch-reporter -url nats://localhost:4223 -id branch-alpha

    Wait-Log hq-aggregator "[HQ RCV]" 5 5
    Show-Log hq-aggregator
    Check ((Get-Count hq-aggregator "branch-alpha") -eq 5) "the head office has all five sales."
}
