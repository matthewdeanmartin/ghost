# Run interactively as the Windows account that owns the scheduled wake.
# No arguments, environment secrets, command history entries or dotenv files.
$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') { throw 'This key store requires Windows.' }
Add-Type -AssemblyName System.Security
$dir = Join-Path $env:LOCALAPPDATA 'Ghost\secrets'
$null = New-Item -ItemType Directory -Path $dir -Force
$secret = Read-Host 'Dedicated capped OpenRouter key' -AsSecureString
$ptr = [IntPtr]::Zero
$plain = $null
try {
    $ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secret)
    $plain = [byte[]]::new($secret.Length)
    for ($i = 0; $i -lt $plain.Length; $i++) {
        $code = [Runtime.InteropServices.Marshal]::ReadInt16($ptr, 2 * $i)
        if ($code -lt 33 -or $code -gt 126) { throw 'Unexpected key format.' }
        $plain[$i] = [byte]$code
    }
    if ($plain.Length -lt 16 -or $plain.Length -gt 512 -or [Text.Encoding]::ASCII.GetString($plain,0,6) -cne 'sk-or-') {
        throw 'Unexpected key format.'
    }
    $blob = [Security.Cryptography.ProtectedData]::Protect($plain,$null,[Security.Cryptography.DataProtectionScope]::CurrentUser)
    [IO.File]::WriteAllBytes((Join-Path $dir 'advisor.dpapi'),$blob)
} finally {
    if ($plain) { [Array]::Clear($plain, 0, $plain.Length) }
    if ($ptr -ne [IntPtr]::Zero) { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr) }
    $secret.Dispose()
}
Write-Output 'Updated the local advisor credential. Configuration is unchanged.'
