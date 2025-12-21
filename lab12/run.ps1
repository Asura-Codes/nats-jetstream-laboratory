#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 12: Choose a leader" {
    Build-Programs
    Start-Servers

    Start-Program leader-candidate "-id", "CANDIDATE-1" candidate-1
    Wait-Log candidate-1 "Renewed Lease"
    Start-Program leader-candidate "-id", "CANDIDATE-2" candidate-2
    Wait-Log candidate-2 "Follower" 2

    Title "Stopping the leader. It cannot release the key"
    Stop-Program candidate-1
    Wait-Log candidate-2 "I AM THE LEADER"

    Show-Log candidate-1
    Show-Log candidate-2
    Check ((Get-Count candidate-2 "I AM THE LEADER") -gt 0) "the second candidate took over."
}
