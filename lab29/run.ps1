#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 29: Create resources for new customers" {
    Build-Programs
    Start-Servers
    if (Test-PortInUse 8080) { throw "Port 8080 is in use. Stop the other program and try again." }

    Start-Program control-plane-api
    Wait-Until "the API" { Test-PortInUse 8080 }

    Title "Signing up a customer"
    Invoke-Program tenant-simulator
    Show-Log control-plane-api
}
