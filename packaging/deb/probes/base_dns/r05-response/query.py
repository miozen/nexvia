import socket,struct,time
for src,q,tcp,qtype,count in [('127.0.0.2','ttlzero.example',False,1,1),('127.0.0.3','positive.example',False,1,1),('127.0.0.2','positive.example',True,1,1),('127.0.0.2','alias.example',False,1,2),('127.0.0.3','v6.example',False,28,1)]:
    name=b''.join(bytes([len(x)])+x.encode() for x in q.split('.'))+b'\0'
    packet=struct.pack('!6H',123,0x100,1,0,0,0)+name+struct.pack('!2H',qtype,1)
    with socket.socket(socket.AF_INET,socket.SOCK_STREAM if tcp else socket.SOCK_DGRAM) as s:
        s.settimeout(3);s.bind((src,0));s.connect(('127.0.0.1',1054))
        if tcp:
            s.sendall(struct.pack('!H',len(packet))+packet); length=struct.unpack('!H',s.recv(2))[0];r=s.recv(length)
        else:s.sendall(packet);r=s.recv(4096)
        assert struct.unpack('!H',r[6:8])[0]==count,(src,q,r.hex())
        print(src,q,'TCP' if tcp else 'UDP','answer received')
