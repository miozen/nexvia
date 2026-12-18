# LAN、DHCP 与 VLAN 来宾探针

用于 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 隔离 Debian 验收。使用新建、无外网的 `nexvia-base04-*` KVM 来宾，安装候选基础 DEB、`isc-dhcp-client`、`curl`、`jq` 和 `bind9-dnsutils`。先初始化默认 LAN1（10.10.10.1/24）与隔离 WAN，管理客户端位于 `baseclient` 网络命名空间，与基础 WAN 探针的初始化拓扑相同。

```sh
sudo python3 verify_lan.py
```

探针建立独立客户端、同桥多口、Tagged/Access/Hybrid VLAN，通过真实 DHCP、ICMP、租约文件、网络及 DHCP 服务重启及内核状态检验配置效果。另验证按 LAN 的 DHCP 开关、MAC 拒绝、扩展网段网关、排除地址池和过期 VLAN 的删除。执行完成后销毁一次性来宾；失败退出非零。
