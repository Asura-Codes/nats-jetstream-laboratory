#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 18: Users without a password list" {
    $keys = "operator.jwt", "user.creds", "resolver.conf", "resolver"
    Remove-Item $keys -Recurse -Force -ErrorAction SilentlyContinue
    Build-Programs

    Title "Creating the operator, the account and the user"
    Invoke-Program jwt-gen
    Start-Servers

    Title "Connecting with user.creds"
    Invoke-Program creds-check

    Compose down
    Remove-Item $keys -Recurse -Force -ErrorAction SilentlyContinue
}
