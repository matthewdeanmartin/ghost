# Manual CPU preview. Keep the resident text model running.
[CmdletBinding()]
param(
    [ValidateSet('qwen','smol')][string]$Vision='qwen',
    [ValidateRange(1,40)][int]$Limit=10,
    [string]$Cache=(Join-Path $env:LOCALAPPDATA 'GhostBench'),
    [string]$GhostExe=(Join-Path (Split-Path $PSScriptRoot) 'ghost-photo.exe')
)
$ErrorActionPreference='Stop'
$server=Join-Path $Cache 'bee-v1/cpu-b12977/llama-server.exe'
if($Vision -eq 'qwen'){
    $dir=Join-Path $Cache 'vision/qwen3-vl-2b'
    $weights='Qwen3VL-2B-Instruct-Q4_K_M.gguf'
    $projection='mmproj-Qwen3VL-2B-Instruct-Q8_0.gguf'
} else {
    $dir=Join-Path $Cache 'vision/smolvlm2-500m-q8'
    $weights='SmolVLM2-500M-Video-Instruct-Q8_0.gguf'
    $projection="mmproj-$weights"
}
$model=(Get-Item -LiteralPath (Join-Path $dir $weights)).FullName
$projector=(Get-Item -LiteralPath (Join-Path $dir $projection)).FullName
$enabled=& $GhostExe photos curation-enabled --prod
if($LASTEXITCODE -ne 0 -or $enabled -ne 'true'){throw 'Photo review is unavailable or paused'}
if(Get-NetTCPConnection -State Listen -LocalPort 18802 -ErrorAction SilentlyContinue){throw 'Review port is occupied'}
$props=Invoke-RestMethod 'http://127.0.0.1:18800/props' -TimeoutSec 3
if([IO.Path]::GetFileName($props.model_path) -ne 'granite-4.1-3b-Q3_K_S.gguf'){throw 'Expected the local Granite server'}
$launch='--host 127.0.0.1 --port 18802 -m "{0}" --mmproj "{1}" --offline --no-webui --no-mmproj-offload -ngl 0 -t 8 -tb 8 -c 4096 -np 1 -b 512 -ub 128 --jinja --reasoning off' -f $model,$projector
$proc=Start-Process -FilePath $server -ArgumentList $launch -WindowStyle Hidden -PassThru
try {
    $watch=[Diagnostics.Stopwatch]::StartNew()
    do {
        if($proc.HasExited -or $watch.Elapsed.TotalSeconds -gt 90){throw 'Vision startup failed'}
        Start-Sleep -Milliseconds 400
        try {$health=Invoke-RestMethod 'http://127.0.0.1:18802/health' -TimeoutSec 3}
        catch {$health=$null}
    } while($health.status -ne 'ok')
    $listener=Get-NetTCPConnection -State Listen -LocalPort 18802
    if($listener.OwningProcess -ne $proc.Id -or $proc.HasExited){throw 'Unexpected vision listener'}
    & $GhostExe photos review --vision $Vision --prod --limit $Limit
    if($LASTEXITCODE -ne 0){throw 'Review incomplete. See photos reviews --prod for completed items.'}
} finally {
    if(!$proc.HasExited){Stop-Process -InputObject $proc; $proc.WaitForExit()}
}
