# Emit only these public hardware fields. Never serialize a CIM object or a DxDiag report.
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
$machine = Get-CimInstance Win32_ComputerSystem
$os = Get-CimInstance Win32_OperatingSystem
$bios = Get-CimInstance Win32_BIOS
$memory = @(Get-CimInstance Win32_PhysicalMemory)
$video = @(Get-CimInstance Win32_VideoController)

# DxDiag distinguishes dedicated and shared graphics memory, including on integrated GPUs.
# Win32_VideoController.AdapterRAM is a 32-bit value and can truncate even a 4 GiB card.
$adapters = @()
$report = Join-Path ([IO.Path]::GetTempPath()) ('ghost-display-' + [guid]::NewGuid() + '.xml')
try {
    $proc = Start-Process "$env:SystemRoot\System32\dxdiag.exe" -ArgumentList @('/whql:off', '/x', ('"' + $report + '"')) -WindowStyle Hidden -PassThru
    if (-not $proc.WaitForExit(90000)) { $proc.Kill(); $proc.WaitForExit(); throw 'DxDiag timed out' }
    [xml]$xml = Get-Content -Raw -LiteralPath $report
    $adapters = @($xml.SelectNodes('//DisplayDevices/DisplayDevice'))
} catch {
    [Console]::Error.WriteLine('DxDiag unavailable. Using Windows video controller inventory.')
} finally {
    if (Test-Path -LiteralPath $report) { Remove-Item -LiteralPath $report }
}

$boardMemory = @{}
if (Get-Command nvidia-smi.exe -ErrorAction SilentlyContinue) {
    $rows = & nvidia-smi.exe --query-gpu=name,memory.total --format=csv,noheader,nounits 2>$null
    if ($LASTEXITCODE -eq 0) {
        foreach ($row in $rows) {
            if ($row -match '^(.+),\s*(\d+)$') { $boardMemory[$Matches[1]] = $Matches[2] + ' MiB' }
        }
    }
}

$graphics = @(foreach ($card in $video) {
    $dx = $adapters | Where-Object CardName -eq $card.Name | Select-Object -First 1
    [ordered]@{
        name = $card.Name
        vendor = $card.AdapterCompatibility
        driver = $card.DriverVersion
        driverModel = [string]$dx.DriverModel
        boardMemory = [string]$boardMemory[$card.Name]
        dedicated = [string]$dx.DedicatedMemory
        shared = [string]$dx.SharedMemory
        featureLevel = ([string]$dx.FeatureLevels -split ',')[0]
    }
})
$displays = @(foreach ($dx in $adapters) {
    if ($dx.CurrentMode -match '\d+\s*x\s*\d+') {
        [ordered]@{ adapter = $dx.CardName; mode = $dx.CurrentMode }
    }
})
if (-not $displays.Count) {
    $displays = @(foreach ($card in $video) {
        if ($card.CurrentHorizontalResolution -and $card.CurrentVerticalResolution) {
            $mode = "$($card.CurrentHorizontalResolution) x $($card.CurrentVerticalResolution)"
            if ($card.CurrentRefreshRate -gt 1) { $mode += " ($($card.CurrentRefreshRate) Hz)" }
            [ordered]@{ adapter = $card.Name; mode = $mode }
        }
    })
}

$memoryTypes = @{ 24 = 'DDR3'; 26 = 'DDR4'; 30 = 'LPDDR4'; 34 = 'DDR5'; 35 = 'LPDDR5' }
$allPartitions = @(Get-Partition | Sort-Object PartitionNumber)
$disks = @(foreach ($disk in (Get-Disk | Sort-Object Number)) {
    $partitions = @(foreach ($part in ($allPartitions | Where-Object DiskNumber -eq $disk.Number)) {
        $letter = if ($part.DriveLetter -match '[A-Za-z]') { "$($part.DriveLetter):" } else { '' }
        $volume = $part | Get-Volume -ErrorAction SilentlyContinue | Select-Object -First 1
        [ordered]@{
            number = $part.PartitionNumber; type = $part.Type; letter = $letter
            filesystem = [string]$volume.FileSystem; bytes = $part.Size
        }
    })
    [ordered]@{
        number = $disk.Number; model = $disk.FriendlyName; bus = [string]$disk.BusType
        layout = [string]$disk.PartitionStyle; bytes = $disk.Size; partitions = $partitions
    }
})
[ordered]@{
    captured = [DateTime]::UtcNow.ToString('yyyy-MM-dd')
    manufacturer = $machine.Manufacturer; family = $machine.SystemFamily; model = $machine.Model
    os = "$($os.Caption) ($($os.OSArchitecture), build $($os.BuildNumber))"
    bios = "$($bios.Manufacturer) $($bios.SMBIOSBIOSVersion)".Trim()
    biosDate = if ($bios.ReleaseDate) { $bios.ReleaseDate.ToUniversalTime().ToString('yyyy-MM-dd') } else { '' }
    processors = @(foreach ($cpu in (Get-CimInstance Win32_Processor)) {
        [ordered]@{ name = $cpu.Name.Trim(); cores = $cpu.NumberOfCores; threads = $cpu.NumberOfLogicalProcessors }
    })
    memory = @(foreach ($stick in $memory) {
        [ordered]@{ bytes = $stick.Capacity; type = [string]$memoryTypes[[int]$stick.SMBIOSMemoryType]; speed = $stick.ConfiguredClockSpeed }
    })
    graphics = $graphics; displays = $displays; disks = $disks
} | ConvertTo-Json -Depth 6
