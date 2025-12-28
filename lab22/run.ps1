#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 22: Copy a stream to three servers" {
    Build-Programs
    Start-Servers

    Start-Program resilient-pub
    Wait-Log resilient-pub "[PUB]" 5 60

    # The last line names the server that the publisher uses: port 4221 is nats-1, 4222 is nats-2, 4223 is nats-3.
    $port = [regex]::Match((Read-Log resilient-pub | Select-Object -Last 1), "422(\d)").Groups[1].Value
    Title "Stopping nats-$port, the server of the publisher"
    Compose stop "nats-$port"
    $before = Get-Count resilient-pub "[PUB]"
    Wait-Log resilient-pub "[PUB]" ($before + 5)

    Show-Log resilient-pub
    Check ((Get-Count resilient-pub "[PUB]") -gt $before) "the stream still accepts messages."
}
