#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 15: Encrypt the connection" {
    Build-Programs

    Title "Creating the certificates"
    Invoke-Program cert-gen
    Start-Servers

    Start-Program secure-chat "-user", "Alice" alice
    Wait-Log alice "Type a message"
    Start-Sleep 1

    "Hello Alice, this is Bob!" | Out-File out/bob.txt
    Start-Program secure-chat "-user", "Bob" bob out/bob.txt
    Wait-Log alice "this is Bob" 1 10

    Show-Log alice
    Show-Log bob
    Check ((Get-Count alice "this is Bob") -gt 0) "Alice received the message."
}
