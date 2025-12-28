#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 20: Calculate a balance from events" {
    Build-Programs
    Start-Servers

    Title "Writing the bookings"
    Invoke-Program ledger-writer

    Title "Reading them from the start"
    Invoke-Program balance-viewer
}
