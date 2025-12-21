#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 4: Share work between workers" {
    Build-Programs
    Start-Servers

    # Without orders, the program only creates the stream.
    Invoke-Program order-placer -count 0
    foreach ($name in "Worker-A", "Worker-B") {
        Start-Program order-worker "-name", $name $name
        Wait-Log $name "Waiting for jobs"
    }

    Title "Placing ten orders. The fifth one is damaged"
    Invoke-Program order-placer -count 10

    Wait-Until "nine finished orders" { (Get-Count Worker-A "Completed") + (Get-Count Worker-B "Completed") -ge 9 }
    Show-Log Worker-A
    Show-Log Worker-B
}
