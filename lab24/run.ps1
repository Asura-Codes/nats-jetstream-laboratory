#Requires -Version 7
param([switch]$Keep) # -Keep: look at the trace in the browser before the lab ends
. "$PSScriptRoot/../lab.ps1"

Invoke-Lab "Lab 24: Follow an order through two programs" {
    Build-Programs
    Start-Servers
    Wait-Until "Jaeger" { (Invoke-WebRequest http://localhost:16686 -SkipHttpErrorCheck -ErrorAction Ignore).StatusCode -eq 200 }

    Start-Program inventory-worker
    Wait-Log inventory-worker "Waiting for orders"

    Title "Placing an order"
    Invoke-Program checkout-api
    Wait-Log inventory-worker "Processing"
    Show-Log inventory-worker

    # The programs send their steps to Jaeger with a delay of a few seconds.
    $steps = @()
    for ($i = 0; $i -lt 40 -and $steps.Count -lt 2; $i++) {
        Start-Sleep -Milliseconds 500
        $trace = (Invoke-RestMethod "http://localhost:16686/api/traces?service=checkout-api").data | Select-Object -First 1
        $steps = @($trace.spans | Where-Object { $_ })
    }
    Title "Trace in Jaeger"
    foreach ($step in $steps) {
        Write-Host "$($trace.processes.($step.processID).serviceName) : $($step.operationName) (TraceID: $($step.traceID))"
    }
    if ($Keep) { Read-Host "`nOpen http://localhost:16686 in a browser. Press Enter to stop the lab" | Out-Null }
    Check ($steps.Count -eq 2) "both steps are in one trace."
}
