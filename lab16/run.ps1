#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 16: Read from a copy" {
    Build-Programs
    Start-Servers

    Start-Program replica-reader
    Wait-Log replica-reader "Waiting for"

    Title "Writing ten orders to the original"
    Invoke-Program primary-writer

    Wait-Log replica-reader "[MIRROR READ]" 10
    Show-Log replica-reader
    Check ((Get-Count replica-reader "[MIRROR READ]") -eq 10) "the reader got all ten orders from the copy."
}
