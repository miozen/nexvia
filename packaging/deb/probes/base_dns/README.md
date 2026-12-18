# 基础 DNS 主备与诊断来宾探针

用于 `BASE-06：基础 DNS、上游切换及线路诊断` 隔离 Debian 验收。在新建、无外网的 `nexvia-base06-*` KVM 来宾上安装基础 DEB，先建立与基础 WAN 探针一致的隔离客户端、WAN 和 DHCP 拓扑。测试进程及 CA 均限定在该来宾。公网格式 DNS 回答仅作为比对值，来宾没有外部网络连通性。

```sh
sudo python3 verify_dns.py
```

探针启动两个真实 dnsmasq 上游，观察主用、实际进程故障、备用和主用恢复，以及 A/AAAA/CNAME 本地解析、私有域不外泄和诊断状态及实际策略出口网关。使用独立 Unbound DoT 服务及来宾临时 CA 验证 TLS、严格禁止明文降级、错误证书名称拒绝和恢复。本探针必须运行于一次性来宾，结束后销毁独立 overlay。
