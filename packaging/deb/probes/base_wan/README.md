# 基础 WAN 来宾探针（WIP）

该探针用于 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 的独立 Debian KVM 来宾实验。每种模式使用新建的来宾和 overlay。Docker 的外部网络必须隔离，管理 SSH 仅在容器内部可达。来宾必须尚未初始化产品配置，执行后销毁整个来宾。

前置条件为已离线安装候选 `nexvia-base` DEB 及 `curl`、`jq`、`isc-dhcp-client`、`bind9-dnsutils`、`pppoe`、`radvd`，并启动基础服务。PPPoE 模式须采用支持 `/dev/ppp` 的标准 Debian 内核。

将三个探针文件放到该来宾的 `/var/tmp/nexvia-wan-probe/` 后，在独立来宾中执行相应命令。

```sh
sudo bash /var/tmp/nexvia-wan-probe/smoke.sh ppp --disposable-debian-kvm
sudo bash /var/tmp/nexvia-wan-probe/smoke.sh pd --disposable-debian-kvm
```

`ppp` 建立两个不同的模拟接入端，使用真实 pppd、CHAP、网络命名空间、HTTP 流量及 nftables 丢包注入，观察正常与严格来源流量的实际出口和恢复。

`pd` 使用仅限来宾内部的 DHCPv6 协议测试对端和真实 networkd、radvd、RA/SLAAC 客户端及 ICMPv6 数据面，验证单前缀通断及双栈独立性。末尾的双 PD 探针用于暴露尚未完成的不同运营商前缀主备切换。退出码 2 表示未实现备用前缀下发，不能作为阶段验收通过依据。
