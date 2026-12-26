-- Extract only addresses reached through the answer's actual CNAME chain.
-- dnsdist 2.1 supplies packet parsing, including compressed DNS names.
local M = {}

function M.extract(response)
    local packet = response:getContent()
    local overlay = newDNSPacketOverlay(packet)
    local result = {
        source = response.remoteaddr:toString(),
        listener = response.localaddr:toString(),
        name = overlay.qname:toString():lower(),
        qtype = overlay.qtype,
        records = {}
    }
    if response.rcode ~= DNSRCode.NOERROR or overlay.qclass ~= DNSClass.IN or
       (overlay.qtype ~= DNSQType.A and overlay.qtype ~= DNSQType.AAAA) then
        return result
    end

    local aliases, addresses = {}, {}
    for idx = 0, overlay:getRecordsCountInSection(DNSSection.Answer) - 1 do
        local record = overlay:getRecord(idx)
        local name = record.name:toString():lower()
        if record.class == DNSClass.IN then
            if record.type == DNSQType.CNAME then
                local target = parseCNAMERecord(packet, record):toString():lower()
                local previous = aliases[name]
                if previous and previous.name ~= target then
                    error("conflicting CNAME targets")
                end
                aliases[name] = {name = target, ttl = math.min(record.ttl, previous and previous.ttl or record.ttl)}
            elseif record.type == overlay.qtype then
                local address = parseAddressRecord(packet, record)
                if address then
                    addresses[name] = addresses[name] or {}
                    table.insert(addresses[name], {address = address:toString(), ttl = record.ttl})
                end
            end
        end
    end

    local name, chainTTL, seen = result.name, math.huge, {}
    while aliases[name] do
        if seen[name] or addresses[name] then
            error("invalid CNAME chain")
        end
        seen[name] = true
        chainTTL = math.min(chainTTL, aliases[name].ttl)
        name = aliases[name].name
    end
    for _, entry in ipairs(addresses[name] or {}) do
        table.insert(result.records, {address = entry.address, ttl = math.min(chainTTL, entry.ttl)})
    end
    return result
end

return M
