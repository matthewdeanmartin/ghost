# The site invokes this operator control only after acquiring the shared Ghost run lock.
$ErrorActionPreference = 'Stop'
$profiles = @{
    'granite-4.1' = 'granite-4.1-3b-Q3_K_S.gguf'
    'minicpm5' = 'MiniCPM5-2B-Q4_K_M.gguf'
    'qwen3' = 'Qwen_Qwen3-1.7B-Q5_K_M.gguf'
    'granite-4.2' = 'granite-4.2-3b-Q3_K_S.gguf'
}
$target = $env:GHOST_CHAT_PROFILE
if (!$profiles.ContainsKey($target)) { throw 'Unknown chat model' }
$repo = Split-Path $PSScriptRoot
$url = 'http://127.0.0.1:18800'
$bash = Join-Path $env:ProgramFiles 'Git/usr/bin/bash.exe'
if (!(Test-Path -LiteralPath $bash)) { throw 'Git Bash is unavailable' }
$props = Invoke-RestMethod "$url/props" -TimeoutSec 4
$current = [IO.Path]::GetFileName($props.model_path)
if ($current -eq $profiles[$target]) { return }
$previous = $profiles.Keys | Where-Object { $profiles[$_] -eq $current }
if (!$previous) { throw 'Unexpected model on the shared endpoint' }
$modelFile = Join-Path (Split-Path $props.model_path) $profiles[$target]
if (!(Test-Path -LiteralPath $modelFile -PathType Leaf)) { throw 'The selected model weights are missing' }
$listener = Get-NetTCPConnection -State Listen -LocalPort 18800 -LocalAddress 127.0.0.1
$owner = Get-CimInstance Win32_Process -Filter "ProcessId=$($listener.OwningProcess)"
if ($owner.Name -ne 'llama-server.exe' -or !$owner.CommandLine.Contains($current) -or $owner.CommandLine -notmatch '--port\s+18800\b') { throw 'Unexpected model server process' }

function Start-Profile([string]$key) {
    $env:GHOST_MODEL = $key
    $process = $null
    if ($key -eq 'granite-4.1' -and (Get-ScheduledTask -TaskName 'Ghost model server' -ErrorAction SilentlyContinue)) {
        # Return the normal resident to its independent sign-in task. Subsequent
        # restarts of the site must leave the shared model alive.
        Start-ScheduledTask -TaskName 'Ghost model server'
    } else {
        $process = Start-Process -FilePath $bash -ArgumentList './start-model.sh' -WorkingDirectory $repo -WindowStyle Hidden -PassThru
    }
    try {
        $timer = [Diagnostics.Stopwatch]::StartNew()
        while ($timer.Elapsed.TotalSeconds -lt 75) {
            try {
                $state = Invoke-RestMethod "$url/props" -TimeoutSec 2
                if ([IO.Path]::GetFileName($state.model_path) -eq $profiles[$key]) {return}
            } catch {}
            if ($process -and $process.HasExited) {throw "Launcher exited while loading $key"}
            Start-Sleep -Milliseconds 350
        }
        throw "Timed out loading $key"
    } catch {
        if ($process -and !$process.HasExited) { $process.Kill(); $process.WaitForExit() }
        throw
    }
}
$slots = @(Invoke-RestMethod "$url/slots" -TimeoutSec 3)
$slots = @($slots | ForEach-Object { $_ })
if (!$slots.Count -or @($slots | Where-Object { $_.is_processing -ne $false }).Count) { throw 'Shared model is busy. Try again after it finishes.' }
Stop-Process -Id $owner.ProcessId -ErrorAction Stop
Wait-Process -Id $owner.ProcessId -Timeout 12 -ErrorAction SilentlyContinue
try { Start-Profile $target } catch {
    $problem = $_
    Start-Profile $previous
    throw $problem
}
