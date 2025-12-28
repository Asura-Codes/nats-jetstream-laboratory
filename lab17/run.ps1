#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 17: A server inside your program" {
    Build-Programs
    Invoke-Program standalone-app
}
