# 基础 DNS 主备与诊断来宾探针

用于 `BASE-06：基础 DNS、上游切换及线路诊断` 隔离 Debian 验收。在新建、无外网的 `nexvia-base06-*` KVM 来宾上安装基础 DEB，先建立与基础 WAN 探针一致的隔离客户端、WAN 和 DHCP 拓扑。测试进程及 CA 均限定在该来宾。公网格式 DNS 回答仅作为比对值，来宾没有外部网络连通性。

```sh
sudo python3 verify_dns.py
```

探针启动两个真实 dnsmasq 上游，观察主用、实际进程故障、备用和主用恢复，以及 A/AAAA/CNAME 本地解析、私有域不外泄和诊断状态及实际策略出口网关。使用独立 Unbound DoT 服务及来宾临时 CA 验证 TLS、严格禁止明文降级、错误证书名称拒绝和恢复。本探针必须运行于一次性来宾，结束后销毁独立 overlay。

R05 域名关联响应提取预检（不涉及正在运行的来宾）：以仓库根目录执行以下命令，使用 test7 的已校验离线 DEB。仅启动临时无外网容器，验证两客户端同一回答地址、TTL=0/30、UDP/TCP 响应提取。该探针不证明已完成内核授权闭环。

```sh
docker run --pull=never --rm --network none --read-only \
  --hostname nexvia-r05-association-probe \
  --tmpfs /tmp:rw,exec,size=256m \
  -v "$PWD/out/base09/test7/repo/pool/deps:/deps:ro" \
  -v "$PWD/packaging/deb/probes/base_dns/r05-response:/fixture:ro" \
  -v "$PWD/internal/adapter/dnsassociation:/src/internal/adapter/dnsassociation:ro" \
  nexvia-iso-qemu:trixie sh /fixture/run.sh
```

完整响应至内核的定向探针使用同一临时容器名/hostname、不接外网，允许独立容器网络命名空间内的 NET_ADMIN，预先执行 `go test -c -o association.test ./internal/adapter/dnsassociation`、只读挂载测试二进制到 `/fixture-bin/association.test`，设置 `NEXVIA_R05_ISOLATED_PROBE=1` 并使用已有包含 nftables 的 `nexvia-test-network:base09` 镜像。此模式验证 Unix 同步回执、实际客户端关联和 nft 原子提交；正式服务回退、实际流量和候选准入仍以独立 KVM 证据为准。
