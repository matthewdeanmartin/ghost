# Operator-owned Windows tasks for the Pictures import and weekly model switch.
[CmdletBinding()]
param(
    [ValidateSet('Import','Weekly','Preview','Install')] [string]$Job='Weekly',
    [ValidateRange(1,10000)] [int]$Limit=40,
    [string]$GhostExe,
    [string]$VisionDir=(Join-Path $env:LOCALAPPDATA 'GhostBench/vision/smolvlm2-500m-q8'),
    [string]$ServerExe
)
$ErrorActionPreference='Stop'
$repo=Split-Path $PSScriptRoot
Set-Location -LiteralPath $repo
if (!$GhostExe) { $GhostExe=Join-Path $repo 'ghost.exe' }
$state=$env:GHOST_STATE
if (!$state) {
    $local=Join-Path $repo 'config.local.json'
    if (Test-Path -LiteralPath $local) { $state=(Get-Content -Raw -LiteralPath $local | ConvertFrom-Json).state_dir }
    if (!$state) { $state=Join-Path $env:USERPROFILE '.ghost' }
}
$run=Join-Path $state 'run'
$null=[IO.Directory]::CreateDirectory($run)

function Invoke-Photos([string]$Operation) {
    $out=& $GhostExe photos $Operation --prod --limit $Limit
    if ($LASTEXITCODE -ne 0) { throw "photos $Operation failed ($LASTEXITCODE)" }
    $out
}
if ($Job -eq 'Install') {
    $shell=(Get-Process -Id $PID).Path
    $settings=New-ScheduledTaskSettingsSet -MultipleInstances IgnoreNew -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit ([TimeSpan]::Zero)
    foreach ($mode in 'Import','Weekly') {
        $settings.StartWhenAvailable=($mode -eq 'Import')
        $trigger=if ($mode -eq 'Import') {New-ScheduledTaskTrigger -Daily -At 12:30pm} else {New-ScheduledTaskTrigger -Weekly -DaysOfWeek Sunday -At 2:30pm}
        $argsForJob='-NoProfile -NonInteractive -WindowStyle Hidden -File "{0}" -Job {1} -GhostExe "{2}" -VisionDir "{3}" -Limit {4}' -f $PSCommandPath,$mode,$GhostExe,$VisionDir,$Limit
        if ($ServerExe) { $argsForJob+=' -ServerExe "'+$ServerExe+'"' }
        $action=New-ScheduledTaskAction -Execute $shell -Argument $argsForJob -WorkingDirectory $repo
        Register-ScheduledTask -TaskName "Ghost photos $mode" -Action $action -Trigger $trigger -Settings $settings -User ([Security.Principal.WindowsIdentity]::GetCurrent().Name) -Force | Out-Null
    }
    return
}

$log=Join-Path $run "photos-$Job.log"
# Only job summaries go here. Private filenames in errors stay in local state.
function Write-Result($message) {
    Add-Content -LiteralPath $log -Value ("{0:o} {1}" -f [DateTime]::Now,$message)
    Write-Output $message
}
function Wait-Model([string]$url,[string]$expected,[bool]$vision,[Diagnostics.Process]$process) {
    $wait=[Diagnostics.Stopwatch]::StartNew()
    while ($wait.Elapsed.TotalSeconds -lt 90) {
        try {
            $props=Invoke-RestMethod "$url/props" -TimeoutSec 3
            $health=Invoke-RestMethod "$url/health" -TimeoutSec 3
            if ($health.status -eq 'ok' -and [IO.Path]::GetFileName($props.model_path) -eq $expected -and $props.modalities.vision -eq $vision) {return}
        } catch {}
        if ($process -and $process.HasExited) {throw "$expected exited before serving"}
        Start-Sleep -Milliseconds 350
    }
    throw "$expected did not become ready"
}
function Invoke-CaptionWindow {
    $url='http://127.0.0.1:18800'
    $props=Invoke-RestMethod "$url/props" -TimeoutSec 5
    $name=[IO.Path]::GetFileName($props.model_path)
    if ($name -ne 'granite-4.1-3b-Q3_K_S.gguf') {throw 'Expected resident Granite'}
    $slots=Invoke-RestMethod "$url/slots" -TimeoutSec 5
    if (@($slots | Where-Object is_processing).Count) {throw 'Resident model is busy'}
    $listener=Get-NetTCPConnection -State Listen -LocalPort 18800
    $owner=Get-CimInstance Win32_Process -Filter "ProcessId=$($listener.OwningProcess)"
    if ($owner.Name -ne 'llama-server.exe' -or $owner.CommandLine -notmatch 'granite-4\.1-3b-Q3_K_S\.gguf' -or $owner.CommandLine -notmatch '--port\s+18800\b') {throw 'Unexpected Granite endpoint owner'}
    if (Get-NetTCPConnection -State Listen -LocalPort 18802 -ErrorAction SilentlyContinue) {throw 'Vision port already in use'}
    if (!$ServerExe) {$ServerExe=$owner.ExecutablePath}
    $bash=Join-Path $env:ProgramFiles 'Git/usr/bin/bash.exe'
    if (!(Test-Path -LiteralPath $bash -PathType Leaf)) {throw 'Git Bash is required to restore the resident model'}
    $weights='SmolVLM2-500M-Video-Instruct-Q8_0.gguf'
    $model=(Get-Item -LiteralPath (Join-Path $VisionDir $weights)).FullName
    $projector=(Get-Item -LiteralPath (Join-Path $VisionDir "mmproj-$weights")).FullName
    $oldDevices=$env:GGML_VK_VISIBLE_DEVICES
    $restore=$false
    $vision=$null
    try {
        $env:GGML_VK_VISIBLE_DEVICES='1'
        $devices=(& $ServerExe --list-devices 2>&1 | Out-String)
        if ($devices -notmatch 'Vulkan0:\s+NVIDIA GeForce GTX 1050 Ti'){throw 'Vision device did not resolve to this laptop NVIDIA card'}
        # Device discovery can take time. Honour a pause before unloading Granite.
        if ((Invoke-Photos curation-enabled) -eq 'false') {return}
        Stop-Process -Id $owner.ProcessId
        $restore=$true
        Wait-Process -Id $owner.ProcessId -Timeout 12 -ErrorAction SilentlyContinue
        if (Get-Process -Id $owner.ProcessId -ErrorAction SilentlyContinue){throw 'Granite has not unloaded'}
        $argsForVision='--host 127.0.0.1 --port 18802 -m "{0}" --mmproj "{1}" --mmproj-offload --device Vulkan0 -ngl 99 -c 2048 -np 1 --batch-size 256 --ubatch-size 128' -f $model,$projector
        $vision=Start-Process -FilePath $ServerExe -ArgumentList $argsForVision -WindowStyle Hidden -RedirectStandardOutput (Join-Path $run 'photos-vision.out') -RedirectStandardError (Join-Path $run 'photos-vision.err') -PassThru
        Wait-Model 'http://127.0.0.1:18802' $weights $true $vision
        Write-Result ("Captioned {0} pictures" -f (Invoke-Photos caption))
    } finally {
        $env:GGML_VK_VISIBLE_DEVICES=$oldDevices
        try {
            if ($vision -and !$vision.HasExited) {$vision.Kill();$vision.WaitForExit()}
        } finally {
            if ($restore) {
                $null=Start-Process -FilePath $bash -ArgumentList './start-model.sh' -WorkingDirectory $repo -WindowStyle Hidden -RedirectStandardOutput (Join-Path $run 'photos-restore.out') -RedirectStandardError (Join-Path $run 'photos-restore.err') -PassThru
                Wait-Model $url $name $false $null
                $body=@{messages=@(@{role='user';content='Reply with ready.'});temperature=0;max_tokens=12} | ConvertTo-Json -Depth 4
                $reply=Invoke-RestMethod "$url/v1/chat/completions" -Method Post -ContentType application/json -Body $body -TimeoutSec 60
                if (!$reply.choices[0].message.content.Trim()){throw 'Granite restored an empty reply'}
                Write-Result 'Granite restored and answered'
            }
        }
    }
}

function Invoke-Curation {
    if ((Invoke-Photos curation-enabled) -eq 'false') {
        Write-Result 'Photo curation is off in Ghost Settings'
        return
    }
    $lock=[IO.File]::Open((Join-Path $run 'ghost.lock'),'OpenOrCreate','ReadWrite','None')
    try {
        if ([int](Invoke-Photos pending) -gt 0 -and (Invoke-Photos curation-enabled) -eq 'true') {
            Invoke-CaptionWindow
        }
        $step=if ($Job -eq 'Preview') {'preview'} else {'curate'}
        Write-Result (Invoke-Photos $step)
    } finally {$lock.Dispose()}
}

try {
    if ($Job -eq 'Import') {Write-Result (Invoke-Photos import);return}
    try {Invoke-Curation}
    finally {
        if ($Job -eq 'Weekly') {Write-Result (Invoke-Photos import)}
    }
} catch {
    Add-Content -LiteralPath $log -Value ("{0:o} {1}" -f [DateTime]::Now,$_.Exception.Message)
    throw
}
