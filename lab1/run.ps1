#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 1: Start a server and connect" {
    Build-Programs
    Start-Servers

    Title "Connecting"
    Invoke-Program connectivity-check
}
