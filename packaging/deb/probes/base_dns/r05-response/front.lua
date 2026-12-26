setSecurityPollSuffix("")
setLocal("127.0.0.1:1054")
setACL({"127.0.0.0/8"})
newServer({address="127.0.0.1:1053",checkInterval=60,checkName="positive.example.",checkType="A"})
local extractor = dofile("/src/internal/adapter/dnsassociation/response.lua")
local relay = nil
if os.getenv('NEXVIA_R05_ISOLATED_PROBE') == '1' then
    relay = dofile('/src/internal/adapter/dnsassociation/relay.lua')
end
function observe(dr)
  local data = extractor.extract(dr)
  if relay and not relay.deliver('/tmp/r05.sock', data) then
    return DNSResponseAction.ServFail
  end
  for _, entry in ipairs(data.records) do
    print('R05',data.source,data.name,data.name,entry.ttl,entry.address)
  end
  io.stdout:flush()
  return DNSResponseAction.None
end
addResponseAction(AllRule(),LuaResponseAction(observe))
