#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 28: Continue at a second site" {
    Build-Programs
    Start-Servers
    Wait-Server nats-west "Leafnode connection created"

    Title "Creating the stream and its mirror"
    Invoke-Program failover-cli -mode setup

    Title "Writing orders in the East"
    Invoke-Program failover-cli -mode populate

    Title "Stopping the East"
    Compose stop nats-east

    Title "Switching to the West"
    Invoke-Program failover-cli -mode failover
}
