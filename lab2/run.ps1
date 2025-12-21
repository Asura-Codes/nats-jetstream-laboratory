#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 2: Publish and subscribe" {
    Build-Programs
    Start-Servers

    Start-Program log-archiver "-sub", "logs.>"
    Wait-Log log-archiver "Listening"

    Title "Publishing five messages"
    Invoke-Program log-emitter -count 5 -region us-west

    Wait-Log log-archiver "[RCV]" 5 5
    Show-Log log-archiver
    Check ((Get-Count log-archiver "[RCV]") -gt 0) "the subscriber received messages."
}
