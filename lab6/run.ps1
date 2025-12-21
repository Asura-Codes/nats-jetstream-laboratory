#Requires -Version 7
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 6: Store files" {
    Build-Programs
    Start-Servers

    "Hello, this is a sample text file for blob storage testing." | Out-File out/sample.txt

    Title "Uploading and downloading a file"
    Invoke-Program blob-uploader -file out/sample.txt -name my-text-blob
    Invoke-Program blob-downloader -name my-text-blob -out out/copy.txt

    Check ((Get-FileHash out/sample.txt).Hash -eq (Get-FileHash out/copy.txt).Hash) "both files have the same checksum."
}
