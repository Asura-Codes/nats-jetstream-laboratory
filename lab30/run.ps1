#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 30: Send again without a duplicate" {
    Build-Programs
    Start-Servers

    Title "Sending the same reservation twice"
    Invoke-Program stock-reserver

    Title "Reading the stream"
    Invoke-Program warehouse-worker
}
