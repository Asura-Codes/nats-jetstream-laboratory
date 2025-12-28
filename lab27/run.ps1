#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 27: Divide data between servers" {
    Build-Programs
    Start-Servers
    Wait-Until "the cluster" {
        $cluster = (Invoke-RestMethod http://localhost:8222/jsz).meta_cluster
        $cluster.leader -and $cluster.cluster_size -eq 3
    }
    Start-Sleep 2

    Title "Sending 20 clicks"
    Invoke-Program click-router

    foreach ($n in 0, 1, 2) { Start-Program shard-processor "-partition", "$n" "processor-$n" }
    Start-Sleep 5
    foreach ($n in 0, 1, 2) { Show-Log "processor-$n" }

    $total = 0
    foreach ($n in 0, 1, 2) { $total += Get-Count "processor-$n" "Processing:" }
    Check ($total -eq 20) "the processors handled 20 clicks."
}
