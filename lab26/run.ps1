#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 26: Undo a booking that failed halfway" {
    Build-Programs
    Start-Servers

    Start-Program flight-service
    Start-Program hotel-service
    Wait-Log flight-service "Online"
    Wait-Log hotel-service "Online"
    Start-Sleep 1

    Title "First run: the orchestrator crashes after booking the flight"
    $env:CRASH = "true"
    ./saga-orchestrator.exe
    $env:CRASH = $null

    # A trip counts as abandoned when nothing has changed for two seconds. Until then, another program could work on it.
    Start-Sleep 3

    Title "Second run: it cancels the unfinished trip and starts a new one"
    Invoke-Program saga-orchestrator | Tee-Object -Variable output

    Show-Log flight-service
    Check ([bool]($output -match "RECOVERY")) "the second run found the interrupted trip."
}
