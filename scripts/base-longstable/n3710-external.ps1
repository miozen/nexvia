param(
    [Parameter(Mandatory=$true)][int]$InterfaceIndex,
    [Parameter(Mandatory=$true)][string]$OutputDirectory,
    [string]$Gateway = '10.10.10.1',
    [string]$IPv4Probe,
    [string]$IPv6Probe,
    [string]$DNSName,
    [switch]$RequireSSH
)
$ErrorActionPreference = 'Stop'
if (Test-Path -LiteralPath $OutputDirectory) { throw 'Use a new evidence directory' }
New-Item -ItemType Directory -Path $OutputDirectory | Out-Null
$start = [DateTimeOffset]::UtcNow
$watch = [Diagnostics.Stopwatch]::StartNew()
$last = $start
$samples = 0; $anomalies = 0; $gaps = 0; $midpoint = $false; $code = 3
$log = Join-Path $OutputDirectory 'samples.jsonl'
$events = Join-Path $OutputDirectory 'events.jsonl'
function Append-Record($path,$data) {
    $data | ConvertTo-Json -Depth 6 -Compress | Add-Content -LiteralPath $path -Encoding UTF8
}
function Ping-Address([string]$Address) {
    if (-not $Address) { return $null }
    try {
        $route = @(Find-NetRoute -RemoteIPAddress $Address -ErrorAction Stop | Where-Object { $_.InterfaceIndex -eq $InterfaceIndex })
        if ($route.Count -eq 0) { return 'OTHER_INTERFACE' }
        $p = New-Object Net.NetworkInformation.Ping
        try { return $p.Send($Address, 1200).Status.ToString() } finally { $p.Dispose() }
    } catch { return 'PROBE_ERROR' }
}
function Probe-Port([string]$Source,[int]$Port) {
    if (-not $Source) { return 'NO_CLIENT_ADDRESS' }
    $socket = New-Object Net.Sockets.TcpClient([Net.Sockets.AddressFamily]::InterNetwork)
    try {
        $socket.Client.Bind((New-Object Net.IPEndPoint([Net.IPAddress]::Parse($Source),0)))
        $pending = $socket.BeginConnect($Gateway,$Port,$null,$null)
        if (-not $pending.AsyncWaitHandle.WaitOne(1500)) { return 'TIMEOUT' }
        $socket.EndConnect($pending); return 'OK'
    } catch { return 'CONNECT_ERROR' } finally { $socket.Dispose() }
}
Append-Record (Join-Path $OutputDirectory 'start.json') @{utc=$start.ToString('o'); interface=$InterfaceIndex; gateway=$Gateway; ipv4Probe=$IPv4Probe; ipv6Probe=$IPv6Probe; dnsName=$DNSName; durationSeconds=604800; host=$env:COMPUTERNAME}
try {
    while ($true) {
        $tick = $watch.Elapsed.TotalSeconds; $now = [DateTimeOffset]::UtcNow
        $gap = ($now-$last).TotalSeconds; $last = $now
        if ($gap -gt 30 -or $gap -lt 0) {
            $gaps++; Append-Record $events @{utc=$now.ToString('o'); event='HOST_MONITOR_GAP'; seconds=$gap}
        }
        $adapter = Get-NetAdapter -InterfaceIndex $InterfaceIndex -ErrorAction SilentlyContinue
        $addresses = @(Get-NetIPAddress -InterfaceIndex $InterfaceIndex -ErrorAction SilentlyContinue | Select-Object IPAddress,AddressFamily,PrefixLength,PrefixOrigin,AddressState)
        $source = ($addresses | Where-Object { $_.AddressFamily -eq 'IPv4' -and $_.AddressState -eq 'Preferred' -and $_.IPAddress -notlike '169.254.*' } | Select-Object -First 1).IPAddress
        $record = @{utc=$now.ToString('o'); elapsed=$tick; interfaceStatus=[string]$adapter.Status; linkSpeed=[string]$adapter.LinkSpeed; addresses=$addresses; gatewayPing='SKIPPED'; https='SKIPPED'; ssh='SKIPPED'; neighbor=$null}
        if ($adapter.Status -ne 'Up' -or -not $source) { $record.classification='LOCAL_LINK_OR_ADDRESS_UNAVAILABLE' }
        else {
            $record.gatewayPing=Ping-Address $Gateway
            $record.https=Probe-Port $source 443
            $record.ssh=Probe-Port $source 22
            $record.neighbor=@(Get-NetNeighbor -InterfaceIndex $InterfaceIndex -IPAddress $Gateway -ErrorAction SilentlyContinue | Select-Object State,LinkLayerAddress)
            if ($record.gatewayPing -eq 'OTHER_INTERFACE') { $record.classification='LOCAL_ROUTE_CHANGED' }
            elseif ($record.gatewayPing -ne 'Success' -and $record.https -ne 'OK') { $record.classification='GATEWAY_UNREACHABLE_REQUIRES_CORRELATION' }
            elseif ($record.https -ne 'OK') { $record.classification='WEB_PORT_UNAVAILABLE' }
            elseif ($RequireSSH -and $record.ssh -ne 'OK') { $record.classification='SSH_PORT_UNAVAILABLE' }
            elseif ($record.gatewayPing -ne 'Success') { $record.classification='ICMP_UNAVAILABLE' }
            else { $record.classification='LAN_OK' }
            if ($samples % 30 -eq 0) {
                $record.ipv4=Ping-Address $IPv4Probe; $record.ipv6=Ping-Address $IPv6Probe
                $record.lease=Get-CimInstance Win32_NetworkAdapterConfiguration -Filter "InterfaceIndex=$InterfaceIndex" | Select-Object DHCPEnabled,DHCPLeaseObtained,DHCPLeaseExpires,DHCPServer
                if ($DNSName -and ($record.gatewayPing -ne 'OTHER_INTERFACE')) {
                    try { $record.dns=@(Resolve-DnsName -Name $DNSName -Server $Gateway -DnsOnly -QuickTimeout -ErrorAction Stop | Select-Object Name,Type,IPAddress,NameHost) }
                    catch { $record.dns='DNS_ERROR' }
                }
            }
        }
        if ($record.classification -ne 'LAN_OK' -or ($record.ipv4 -and $record.ipv4 -ne 'Success') -or ($record.ipv6 -and $record.ipv6 -ne 'Success') -or $record.dns -eq 'DNS_ERROR') {
            $anomalies++; Append-Record $events $record
        }
        Append-Record $log $record
        $samples++
        if ((Get-Item -LiteralPath $log).Length -gt 134217728) { throw 'Evidence size limit reached' }
        if (-not $midpoint -and $tick -ge 259200 -and ($now-$start).TotalSeconds -ge 259200) {
            Append-Record (Join-Path $OutputDirectory '72h-observation.json') @{utc=$now.ToString('o'); elapsed=$tick; samples=$samples; anomalies=$anomalies; gaps=$gaps}
            $midpoint=$true
        }
        if ($tick -ge 604800 -and ($now-$start).TotalSeconds -ge 604800) {
            $code=0; if (-not $IPv4Probe -or -not $IPv6Probe -or -not $DNSName -or -not $RequireSSH) { $code=2 }; if ($anomalies -gt 0 -or $gaps -gt 0) { $code=1 }; break
        }
        $delay=10-($watch.Elapsed.TotalSeconds-$tick)
        if ($delay -gt 0) { Start-Sleep -Milliseconds ([int]($delay*1000)) }
    }
} finally {
    Append-Record (Join-Path $OutputDirectory 'result.json') @{utc=[DateTimeOffset]::UtcNow.ToString('o'); elapsed=$watch.Elapsed.TotalSeconds; samples=$samples; anomalies=$anomalies; gaps=$gaps; exit=$code; meaning='External evidence only; correlate with the router journal and internal monitor'}
}
exit $code
