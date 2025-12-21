#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 7: Build a small service" {
    Build-Programs
    Start-Servers

    Start-Program math-service
    Wait-Log math-service "started."

    Title "Sending requests"
    Invoke-Program math-client -op add -a 10 -b 5
    Invoke-Program math-client -op sub -a 100 -b 1
    Invoke-Program math-client -op add -a 40 -b 2

    Show-Log math-service
}
