param(
    [Parameter(Mandatory=$true)][int]$InterfaceIndex,
    [Parameter(Mandatory=$true)][string]$OutputDirectory,
    [string]$Gateway = '10.10.10.1',
    [string]$IPv4Probe,
    [string]$IPv6Probe,
    [string]$IPv6Gateway,
    [string]$GatewayMac,
    [string]$DNSName,
    [switch]$RequireSSH
)
$ErrorActionPreference = 'Stop'
if (Test-Path -LiteralPath $OutputDirectory) { throw 'Use a new evidence directory' }
New-Item -ItemType Directory -Path $OutputDirectory | Out-Null
$start = [DateTimeOffset]::UtcNow
$watch = [Diagnostics.Stopwatch]::StartNew()
$last = $start
$lastTick = 0.0; $previousClassification = ''; $previousNetwork = ''
$samples = 0; $anomalies = 0; $gaps = 0; $midpoint = $false; $code = 3
$log = Join-Path $OutputDirectory 'samples.jsonl'
$events = Join-Path $OutputDirectory 'events.jsonl'
function Append-Record($path,$data) {
    $data | ConvertTo-Json -Depth 6 -Compress | Add-Content -LiteralPath $path -Encoding UTF8
}
function Ping-Address([string]$Address) {
    if (-not $Address) { return $null }
    try {
        $route = @(Find-NetRoute -RemoteIPAddress $Address -ErrorAction Stop | Where-Object { $_.InterfaceIndex -eq $InterfaceIndex -and $_.PSObject.Properties['NextHop'] })
        if ($route.Count -eq 0) { return 'OTHER_INTERFACE' }
        $nextHop = [string]$route[0].NextHop
        if ($Address -eq $Gateway) {
            if ($nextHop -ne '0.0.0.0') { return 'OTHER_GATEWAY' }
        } elseif ([Net.IPAddress]::Parse($Address).AddressFamily -eq [Net.Sockets.AddressFamily]::InterNetwork) {
            if ($nextHop -ne $Gateway) { return 'OTHER_GATEWAY' }
        } else {
            if (-not $IPv6Gateway) { return 'IPV6_GATEWAY_UNVERIFIED' }
            if (($nextHop -split '%')[0] -ne ($IPv6Gateway -split '%')[0]) { return 'OTHER_GATEWAY' }
        }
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
Append-Record (Join-Path $OutputDirectory 'start.json') @{utc=$start.ToString('o'); interface=$InterfaceIndex; gateway=$Gateway; ipv4Probe=$IPv4Probe; ipv6Probe=$IPv6Probe; ipv6Gateway=$IPv6Gateway; gatewayMac=$GatewayMac; dnsName=$DNSName; durationSeconds=604800; host=$env:COMPUTERNAME}
try {
    while ($true) {
        $tick = $watch.Elapsed.TotalSeconds; $now = [DateTimeOffset]::UtcNow
        $gap = ($now-$last).TotalSeconds; $last = $now
        $monotonicGap = $tick-$lastTick; $lastTick=$tick
        if ($gap -gt 30 -or $gap -lt 0 -or $monotonicGap -gt 30) {
            $gaps++; Append-Record $events @{utc=$now.ToString('o'); event='HOST_MONITOR_GAP'; seconds=$gap; monotonicSeconds=$monotonicGap}
        }
        $adapter = Get-NetAdapter -InterfaceIndex $InterfaceIndex -ErrorAction SilentlyContinue
        $addresses = @(Get-NetIPAddress -InterfaceIndex $InterfaceIndex -ErrorAction SilentlyContinue | Select-Object IPAddress,AddressFamily,PrefixLength,PrefixOrigin,AddressState)
        $source = ($addresses | Where-Object { $_.AddressFamily -eq 'IPv4' -and $_.AddressState -eq 'Preferred' -and $_.IPAddress -notlike '169.254.*' } | Select-Object -First 1).IPAddress
        $record = @{utc=$now.ToString('o'); elapsed=$tick; interfaceStatus=[string]$adapter.Status; linkSpeed=[string]$adapter.LinkSpeed; addresses=$addresses; gatewayPing='SKIPPED'; https='SKIPPED'; ssh='SKIPPED'; neighbor=$null}
        if ($adapter.Status -ne 'Up' -or -not $source) { $record.classification='LOCAL_LINK_OR_ADDRESS_UNAVAILABLE' }
        else {
            $record.gatewayPing=Ping-Address $Gateway
            $record.https=Probe-Port $source 443
            if ($RequireSSH) { $record.ssh=Probe-Port $source 22 }
            $record.neighbor=@(Get-NetNeighbor -InterfaceIndex $InterfaceIndex -IPAddress $Gateway -ErrorAction SilentlyContinue | Select-Object State,LinkLayerAddress)
            if ($record.gatewayPing -in @('OTHER_INTERFACE','OTHER_GATEWAY')) { $record.classification='LOCAL_ROUTE_CHANGED' }
            elseif ($record.gatewayPing -ne 'Success' -and $record.https -ne 'OK') { $record.classification='GATEWAY_UNREACHABLE_REQUIRES_CORRELATION' }
            elseif ($record.https -ne 'OK') { $record.classification='WEB_PORT_UNAVAILABLE' }
            elseif ($RequireSSH -and $record.ssh -ne 'OK') { $record.classification='SSH_PORT_UNAVAILABLE' }
            elseif ($record.gatewayPing -ne 'Success') { $record.classification='ICMP_UNAVAILABLE' }
            else { $record.classification='LAN_OK' }
            if ($GatewayMac -and $record.neighbor.Count -gt 0 -and -not ($record.neighbor | Where-Object { ([string]$_.LinkLayerAddress -replace '[:-]','') -eq ($GatewayMac -replace '[:-]','') })) {
                $record.classification='GATEWAY_IDENTITY_MISMATCH'
            }
            if ($samples % 3 -eq 0 -and $record.classification -notin @('LOCAL_ROUTE_CHANGED','GATEWAY_IDENTITY_MISMATCH')) {
                $record.ipv4=Ping-Address $IPv4Probe; $record.ipv6=Ping-Address $IPv6Probe
                $record.lease=Get-CimInstance Win32_NetworkAdapterConfiguration -Filter "InterfaceIndex=$InterfaceIndex" | Select-Object DHCPEnabled,DHCPLeaseObtained,DHCPLeaseExpires,DHCPServer
                if ($DNSName -and ($record.gatewayPing -notin @('OTHER_INTERFACE','PROBE_ERROR'))) {
                    try { $record.dns=@(Resolve-DnsName -Name $DNSName -Server $Gateway -DnsOnly -QuickTimeout -ErrorAction Stop | Select-Object Name,Type,IPAddress,NameHost) }
                    catch { $record.dns='DNS_ERROR' }
                }
            }
        }
        if ($record.classification -ne 'LAN_OK' -or ($record.ipv4 -and $record.ipv4 -ne 'Success') -or ($record.ipv6 -and $record.ipv6 -ne 'Success') -or $record.dns -eq 'DNS_ERROR') {
            $anomalies++; Append-Record $events $record
        }
        if ($record.classification -ne $previousClassification) {
            Append-Record $events @{utc=$now.ToString('o'); event='LAN_STATE_TRANSITION'; previous=$previousClassification; current=$record.classification}
            $previousClassification=$record.classification
        }
        if ($record.ContainsKey('ipv4')) {
            $network = "$($record.ipv4)|$($record.ipv6)|$(if ($record.dns -eq 'DNS_ERROR') {'DNS_ERROR'} elseif ($record.dns) {'DNS_OK'} else {'DNS_NOT_TESTED'})"
            if ($network -ne $previousNetwork) {
                Append-Record $events @{utc=$now.ToString('o'); event='NETWORK_STATE_TRANSITION'; previous=$previousNetwork; current=$network}
                $previousNetwork=$network
            }
        }
        Append-Record $log $record
        $samples++
        if (((Get-Item -LiteralPath $log).Length + $(if (Test-Path -LiteralPath $events) { (Get-Item -LiteralPath $events).Length } else { 0 })) -gt 134217728) { throw 'Evidence size limit reached' }
        if (-not $midpoint -and $tick -ge 259200 -and ($now-$start).TotalSeconds -ge 259200) {
            Append-Record (Join-Path $OutputDirectory '72h-observation.json') @{utc=$now.ToString('o'); elapsed=$tick; samples=$samples; anomalies=$anomalies; gaps=$gaps}
            $midpoint=$true
        }
        if ($tick -ge 604800 -and ($now-$start).TotalSeconds -ge 604800) {
            $code=0; if (-not $IPv4Probe -or -not $IPv6Probe -or -not $IPv6Gateway -or -not $DNSName -or -not $RequireSSH) { $code=2 }; if ($anomalies -gt 0 -or $gaps -gt 0) { $code=1 }; break
        }
        $delay=10-($watch.Elapsed.TotalSeconds-$tick)
        if ($delay -gt 0) { Start-Sleep -Milliseconds ([int]($delay*1000)) }
    }
} finally {
    Append-Record (Join-Path $OutputDirectory 'result.json') @{utc=[DateTimeOffset]::UtcNow.ToString('o'); elapsed=$watch.Elapsed.TotalSeconds; samples=$samples; anomalies=$anomalies; gaps=$gaps; exit=$code; meaning='External evidence only; correlate with the router journal and internal monitor'}
}
exit $code
