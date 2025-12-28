#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 21: Share a service between accounts" {
    $keys = "operator.jwt", "provider.creds", "consumer.creds", "resolver.conf", "resolver"
    Remove-Item $keys -Recurse -Force -ErrorAction SilentlyContinue
    Build-Programs

    Title "Creating the accounts"
    Invoke-Program security-setup
    Start-Servers

    Start-Program weather-service
    Wait-Log weather-service "online"
    Start-Sleep 1

    Title "Asking the service from the other account"
    Invoke-Program consumer-app
    Show-Log weather-service

    Stop-Program weather-service
    Compose down
    Remove-Item $keys -Recurse -Force -ErrorAction SilentlyContinue
}
