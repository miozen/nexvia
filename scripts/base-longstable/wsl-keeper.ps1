param(
    [Parameter(Mandatory=$true)][string]$Distribution,
    [Parameter(Mandatory=$true)][string]$LinuxScript,
    [Parameter(Mandatory=$true)][string]$Container,
    [Parameter(Mandatory=$true)][string]$LinuxEvidence,
    [Parameter(Mandatory=$true)][string]$WindowsEvidence
)
$ErrorActionPreference = 'Stop'
if (Test-Path -LiteralPath $WindowsEvidence) { throw 'Use a new evidence directory' }
New-Item -ItemType Directory -Path $WindowsEvidence | Out-Null
$begin = [DateTimeOffset]::UtcNow
$watch = [Diagnostics.Stopwatch]::StartNew()
"start=$($begin.ToString('o'))`nhost=$env:COMPUTERNAME`ncontainer=$Container" | Set-Content -LiteralPath (Join-Path $WindowsEvidence 'start.txt')
$code = 3
try {
    # A live Windows-side WSL client keeps the distribution in use even if the
    # Codex window closes. No scheduled task, power plan or WSL config changes.
    & "$env:SystemRoot\System32\wsl.exe" -d $Distribution --exec bash $LinuxScript $Container $LinuxEvidence *> (Join-Path $WindowsEvidence 'wsl.log')
    $code = $LASTEXITCODE
} finally {
    $end = [DateTimeOffset]::UtcNow
    "end=$($end.ToString('o'))`nexit=$code`nwall_seconds=$(($end-$begin).TotalSeconds)`nstopwatch_seconds=$($watch.Elapsed.TotalSeconds)" | Set-Content -LiteralPath (Join-Path $WindowsEvidence 'result.txt')
}
exit $code
