#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 8: Users and permissions" {
    Build-Programs
    Start-Servers

    Start-Program bank-vault
    Wait-Log bank-vault "Online"

    Title "The guest tries to withdraw money"
    ./atm-client.exe -user guest -pass guest_pass
    $guest = $LASTEXITCODE

    Title "The teller tries to withdraw money"
    ./atm-client.exe -user teller -pass teller_pass
    $teller = $LASTEXITCODE

    Show-Log bank-vault
    Check ($guest -ne 0) "the guest was refused."
    Check ($teller -eq 0) "the teller got an answer."
}
