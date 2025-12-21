#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 5: Change settings while a program runs" {
    Build-Programs
    Start-Servers

    Start-Program app-node
    Wait-Log app-node "Online"

    Title "Changing the settings"
    Invoke-Program config-admin -op put -key app.theme -val light
    Invoke-Program config-admin -op put -key app.features.beta -val true
    Invoke-Program config-admin -op delete -key app.theme

    Wait-Log app-node "[CONFIG UPDATE]" 3 5
    Show-Log app-node
    Check ((Get-Count app-node "[CONFIG UPDATE]") -gt 0) "the program saw the changes."
}
