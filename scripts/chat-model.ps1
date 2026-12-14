# The site invokes this operator control only after acquiring the shared Ghost run lock.
$ErrorActionPreference = 'Stop'
$profiles = @{
    'granite-4.1' = 'granite-4.1-3b-Q3_K_S.gguf'
    'minicpm5' = 'MiniCPM5-2B-Q4_K_M.gguf'
    'qwen3' = 'Qwen_Qwen3-1.7B-Q5_K_M.gguf'
    'granite-4.2' = 'granite-4.2-3b-Q3_K_S.gguf'
}
$hp = $env:GHOST_SWITCH_MACHINE -eq 'hp'
if ($hp) {
    $profiles = @{
        'granite-4.1' = 'granite-4.1-3b-Q3_K_S.gguf'
        'minicpm5' = 'MiniCPM5-2B-Q4_K_M.gguf'
        'minicpm5-15b' = 'MiniCPM5-15B-A2.5B-Q4_K_M.gguf'
    }
}
$target = $env:GHOST_CHAT_PROFILE
if (!$profiles.ContainsKey($target)) { throw 'Unknown chat model' }
$repo = Split-Path $PSScriptRoot
$url = 'http://127.0.0.1:18800'
$bash = Join-Path $env:ProgramFiles 'Git/usr/bin/bash.exe'
if (!$hp -and !(Test-Path -LiteralPath $bash)) { throw 'Git Bash is unavailable' }
$props = Invoke-RestMethod "$url/props" -TimeoutSec 4
$current = [IO.Path]::GetFileName($props.model_path)
if ($current -eq $profiles[$target]) { return }
$previous = $profiles.Keys | Where-Object { $profiles[$_] -eq $current }
if (!$previous -or ($env:GHOST_SWITCH_PREVIOUS -and $previous -ne $env:GHOST_SWITCH_PREVIOUS)) { throw 'Unexpected model on the shared endpoint' }
$modelFile = Join-Path (Split-Path $props.model_path) $profiles[$target]
if (!(Test-Path -LiteralPath $modelFile -PathType Leaf)) { throw 'The selected model weights are missing' }
$listener = Get-NetTCPConnection -State Listen -LocalPort 18800 -LocalAddress 127.0.0.1
$owner = Get-CimInstance Win32_Process -Filter "ProcessId=$($listener.OwningProcess)"
if ($owner.Name -ne 'llama-server.exe' -or !$owner.CommandLine.Contains($current) -or $owner.CommandLine -notmatch '--port\s+18800\b') { throw 'Unexpected model server process' }

if ($hp) {
    $base = Join-Path $env:LOCALAPPDATA 'GhostBench/bee-v1'
    $server = (Get-Item -LiteralPath (Join-Path $base 'cpu-b12977/llama-server.exe')).FullName
    if ($owner.ExecutablePath -ne $server -or [IO.Path]::GetFullPath($props.model_path) -ne (Join-Path $base $current)) {
        throw 'Expected the managed CPU server'
    }
    $task = Get-ScheduledTask -TaskName 'B-G9 local model'
    $sizes = @{'granite-4.1'=1566817600;'minicpm5'=1561318368;'minicpm5-15b'=9115883936}
    if ((Get-Item -LiteralPath $modelFile).Length -ne $sizes[$target]) { throw 'Unexpected model size' }
}
function Start-Profile([string]$key) {
    $env:GHOST_MODEL = $key
    $process = $null
    if ($hp) {
        if ($key -eq 'granite-4.1') {
            Start-ScheduledTask -TaskName 'B-G9 local model'
        } else {
            $path = Join-Path $base $profiles[$key]
            $launch = '-m "{0}" --host 127.0.0.1 --port 18800 -ngl 0 -t 8 -tb 8 -c 2048 -np 1 -b 512 -ub 128 --jinja --reasoning off --no-webui --offline --chat-template-kwargs "{{\"enable_thinking\":false}}"' -f $path
            $process = Start-Process -FilePath $server -ArgumentList $launch -WindowStyle Hidden -PassThru
        }
    } elseif ($key -eq 'granite-4.1' -and (Get-ScheduledTask -TaskName 'Ghost model server' -ErrorAction SilentlyContinue)) {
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
$running = Get-Process -Id $owner.ProcessId
if ($running.Path -ne $owner.ExecutablePath -or $running.HasExited) { throw 'Model process changed' }
if ($hp -and $previous -eq 'granite-4.1' -and $task.State -eq 'Running') {
    Stop-ScheduledTask -TaskName 'B-G9 local model'
    [void]$running.WaitForExit(2500)
}
if (!$running.HasExited) { Stop-Process -InputObject $running }
if (!$running.WaitForExit(12000)) {throw 'Previous model still active'}
try { Start-Profile $target } catch {
    $problem = $_
    Start-Profile $previous
    throw $problem
}
