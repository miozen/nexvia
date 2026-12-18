# 一级分流、防火墙与 NAT 来宾探针

用于 `BASE-05：一级分流、对象、防火墙及 NAT` 的离线 Debian 集成验证。在一次性 `nexvia-base05-*` KVM 来宾安装候选基础 DEB 后，按基础 WAN 探针建立隔离的 `baseclient`、`basewan` 命名空间和 HTTP 上游（10.90.0.1:18080）。通过管理事务确认增加 LAN 服务端和 WAN 静态地址。

```sh
sudo python3 verify_policy.py
```

探针对实际连接及目标服务日志进行断言，覆盖 ACL 顺序和空对象、自动 NAT、NAT 豁免、静态和动态 WAN 端口转发及回流、禁止绕过 DNAT 和管理地址误映射，内核 IP 地址集导入和回退，以及可选代理缺席时 CN 与非 CN 流量的实际直连。结束后销毁一次性来宾。
