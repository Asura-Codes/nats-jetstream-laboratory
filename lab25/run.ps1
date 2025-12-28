#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 25: Save data and event together" {
    Remove-Item db.json -ErrorAction SilentlyContinue
    Build-Programs
    Start-Servers

    Title "Saving a user and an event"
    Invoke-Program transactional-app

    Title "First run of the relay: it crashes after publishing"
    $env:CRASH = "true"
    ./cdc-relay.exe
    $env:CRASH = $null

    Title "Second run of the relay"
    Start-Program cdc-relay
    Wait-Log cdc-relay "DB Updated"
    Show-Log cdc-relay

    Title "Content of db.json"
    Get-Content db.json
    Check ((Get-Count cdc-relay "Published to NATS") -eq 1) "the event was published a second time."
}
