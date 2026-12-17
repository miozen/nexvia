import ipaddress, os, socket, struct, subprocess, sys

if (os.geteuid() != 0 or not socket.gethostname().startswith("nexvia-base03-")
    or subprocess.check_output(["systemd-detect-virt", "--vm"], text=True).strip() not in ("kvm", "qemu")):
    sys.exit("Use only inside the disposable Debian WAN fixture")

backup = len(sys.argv)>1 and sys.argv[1] == "backup"
iface=sys.argv[2] if len(sys.argv)>2 else ("wansrv2" if backup else "wansrv")
idx=socket.if_nametoindex(iface)
sock=socket.socket(socket.AF_INET6,socket.SOCK_DGRAM)
sock.setsockopt(socket.SOL_SOCKET,socket.SO_BINDTODEVICE,iface.encode()+b"\0")
sock.setsockopt(socket.IPPROTO_IPV6,socket.IPV6_JOIN_GROUP,ipaddress.IPv6Address("ff02::1:2").packed+struct.pack("@I",idx))
sock.bind(("::",547))
server=bytes.fromhex("00030001020000004401" if backup else "00030001020000003301")
prefix=ipaddress.IPv6Address("2001:db8:440::" if backup else "2001:db8:330::").packed
address=ipaddress.IPv6Address("2001:db8:220::100" if backup else "2001:db8:110::100").packed
def option(tag,body):
    return struct.pack("!HH",tag,len(body))+body
def options(message):
    pos=0
    while pos+4<=len(message):
        kind,size=struct.unpack_from("!HH",message,pos); pos+=4
        if pos+size>len(message): return
        yield kind,message[pos:pos+size]
        pos+=size
print("PD fixture listening",iface,flush=True)
while True:
    data,peer=sock.recvfrom(4096)
    if len(data)<4 or data[0] not in (1,3,5,6): continue
    req=dict(options(data[4:]))
    if 1 not in req or (2 in req and req[2]!=server): continue
    reply=bytes([2 if data[0]==1 else 7])+data[1:4]+option(1,req[1])+option(2,server)
    if 25 in req and len(req[25])>=4:
        delegated=struct.pack("!IIB",300,600,56)+prefix
        reply+=option(25,req[25][:4]+struct.pack("!II",60,120)+option(26,delegated))
    if 3 in req and len(req[3])>=4:
        assigned=address+struct.pack("!II",300,600)
        reply+=option(3,req[3][:4]+struct.pack("!II",60,120)+option(5,assigned))
    sock.sendto(reply,peer)
    print("DHCPv6 type",data[0],"reply",reply[0],"IA_PD",25 in req,flush=True)
