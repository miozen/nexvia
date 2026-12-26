-- No autonomous authorization refresh exists in the privileged writer.
-- If this response relay fails, stop all sends for this process generation.
local extractor = dofile('/usr/share/nexvia/dns-association/response.lua')
local relay = dofile('/usr/share/nexvia/dns-association/relay.lua')
local path = '/run/nexvia-dns-association/response.sock'
local initialized, failedAt = false, nil

local function fail()
    if not failedAt then
        failedAt = relay.monotonic()
        print('NexVia DNS association unavailable; derived authorization closing')
    end
end

local function initialize()
    if initialized then return true end
    initialized = relay.exchange(path, 'reset')
    if not initialized then fail() end
    return initialized
end

function nexviaObserve(response)
    if response.qtype ~= DNSQType.A and response.qtype ~= DNSQType.AAAA then
        return DNSResponseAction.None
    end
    if not failedAt and initialize() then
        local ok, result = pcall(function()
            return relay.deliver(path, extractor.extract(response))
        end)
        if ok and result then return DNSResponseAction.None end
        fail()
    end
    -- All requests carry a 250ms monotonic deadline, and the kernel gate
    -- lasts at most 2s after publication. Add margin before allowing DNS
    -- without association, so an in-flight request cannot rearm old grants.
    if relay.monotonic() - failedAt >= 3000000000 then
        return DNSResponseAction.None
    end
    return DNSResponseAction.ServFail
end

function maintenance()
    if failedAt then return end
    if initialize() and not relay.exchange(path, 'heartbeat') then fail() end
end

addResponseAction(AllRule(), LuaResponseAction(nexviaObserve))
addCacheHitResponseAction(AllRule(), LuaResponseAction(nexviaObserve))
addSelfAnsweredResponseAction(AllRule(), LuaResponseAction(nexviaObserve))
