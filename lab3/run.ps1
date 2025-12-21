#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 3: Store messages and skip duplicates" {
    Build-Programs
    Start-Servers

    Title "Creating the stream"
    Invoke-Program stream-admin -stream ORDERS -subjects "orders.>"

    Title "Loading the orders. One of them is in the file twice"
    Invoke-Program csv-loader -file data.csv
}
