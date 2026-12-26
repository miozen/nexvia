set -eu
[ "$(hostname)" = nexvia-r05-association-probe ] || exit 2
mkdir /tmp/probe
for p in /deps/dnsdist_*.deb /deps/dnsmasq-base_*.deb /deps/lib*.deb; do dpkg-deb -x "$p" /tmp/probe; done
export LD_LIBRARY_PATH=/tmp/probe/usr/lib/x86_64-linux-gnu:/tmp/probe/lib/x86_64-linux-gnu
/tmp/probe/usr/sbin/dnsmasq -k --pid-file=/tmp/dnsmasq.pid --port=1053 --listen-address=127.0.0.1 --bind-interfaces --no-resolv --conf-file=/dev/null --local-ttl=0 --address=/ttlzero.example/8.8.4.11 --host-record=positive.example,8.8.4.11,30 --cname=alias.example,positive.example,10 --host-record=v6.example,2001:db8::11,20 >/tmp/dm.log 2>&1 &
/tmp/probe/usr/bin/dnsdist --supervised -C /fixture/front.lua >/tmp/front.log 2>&1 &
trap 'cat /tmp/dm.log /tmp/front.log' EXIT
if [ "${NEXVIA_R05_ISOLATED_PROBE:-}" = 1 ]; then
  /fixture-bin/association.test -test.run '^TestLiveRelay$' -test.v >/tmp/relay.log 2>&1 &
  relay_pid=$!
  trap 'cat /tmp/dm.log /tmp/front.log /tmp/relay.log' EXIT
  for i in 1 2 3 4 5 6 7 8 9 10; do
    [ -S /tmp/r05.sock ] && break
    sleep 0.2
  done
  test -S /tmp/r05.sock
fi
sleep 2
python3 /fixture/query.py
sleep 1
grep -Eq "R05[[:space:]]+127.0.0.2[[:space:]]+ttlzero.example.[[:space:]]+ttlzero.example.[[:space:]]+0[[:space:]]+8.8.4.11" /tmp/front.log
grep -Eq "R05[[:space:]]+127.0.0.3[[:space:]]+positive.example.[[:space:]]+positive.example.[[:space:]]+30[[:space:]]+8.8.4.11" /tmp/front.log
grep -Eq "R05[[:space:]]+127.0.0.2[[:space:]]+positive.example.[[:space:]]+positive.example.[[:space:]]+30[[:space:]]+8.8.4.11" /tmp/front.log

grep -Eq "R05[[:space:]]+127.0.0.2[[:space:]]+alias.example.[[:space:]]+alias.example.[[:space:]]+10[[:space:]]+8.8.4.11" /tmp/front.log
grep -Eq "R05[[:space:]]+127.0.0.3[[:space:]]+v6.example.[[:space:]]+v6.example.[[:space:]]+20[[:space:]]+2001:db8::11" /tmp/front.log

if [ "${NEXVIA_R05_ISOLATED_PROBE:-}" = 1 ]; then
  wait "$relay_pid"
fi
