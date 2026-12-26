-- Synchronous, bounded response handoff to a policy-only local Unix socket.
-- The ingress process does not receive CAP_NET_ADMIN or a control-plane token.
local ffi = require('ffi')
ffi.cdef[[
int socket(int domain, int type, int protocol);
int connect(int fd, const void *addr, unsigned int addrlen);
long send(int fd, const void *buf, unsigned long len, int flags);
long recv(int fd, void *buf, unsigned long len, int flags);
int close(int fd);
int setsockopt(int fd, int level, int optname, const void *optval, unsigned int optlen);
struct nx_dns_sockaddr_un { unsigned short family; char path[108]; };
struct nx_dns_timeval { long sec; long usec; };
struct nx_dns_timespec { long sec; long nsec; };
int clock_gettime(int clockid, void *tp);
]]
local M = {}

local function field(value)
    if type(value) ~= 'string' or value:find('[%z\r\n\t]') then
        error('invalid response field')
    end
    return value
end

function M.monotonic()
    local ts = ffi.new('struct nx_dns_timespec')
    if ffi.C.clock_gettime(1, ts) ~= 0 then error('monotonic clock unavailable') end
    return tonumber(ts.sec) * 1000000000 + tonumber(ts.nsec)
end

function M.exchange(path, message)
    -- SOCK_SEQPACKET preserves a single bounded request and response. No
    -- shell execution, network connection or DNS lookup is involved.
    if #path >= 108 then return false end
    local payload = string.format('%.0f', M.monotonic() + 250000000) .. '\t' .. message
    if #payload > 16464 then return false end
    local address = ffi.new('struct nx_dns_sockaddr_un')
    address.family = 1 -- AF_UNIX
    ffi.copy(address.path, path, #path)
    local fd = ffi.C.socket(1, 5 + 524288, 0) -- SOCK_SEQPACKET | SOCK_CLOEXEC
    if fd < 0 then return false end
    local timeout = ffi.new('struct nx_dns_timeval', {0, 250000})
    local ok = ffi.C.setsockopt(fd, 1, 20, timeout, ffi.sizeof(timeout)) == 0 and
               ffi.C.setsockopt(fd, 1, 21, timeout, ffi.sizeof(timeout)) == 0 and
               ffi.C.connect(fd, address, ffi.sizeof(address)) == 0
    local result = ffi.new('char[1]')
    if ok then
        ok = ffi.C.send(fd, payload, #payload, 16384) == #payload and
             ffi.C.recv(fd, result, 1, 0) == 1 and result[0] == 49 -- '1'
    end
    ffi.C.close(fd)
    return ok
end

function M.deliver(path, data)
    if #data.records > 128 then return false end
    local fields = {field(data.source), field(data.listener), field(data.name), tostring(data.qtype)}
    for _, entry in ipairs(data.records) do
        table.insert(fields, field(entry.address))
        table.insert(fields, tostring(entry.ttl))
    end
    return M.exchange(path, table.concat(fields, '\t'))
end

return M
