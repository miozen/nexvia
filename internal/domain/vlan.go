package domain

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

func (v VLANConfig) InterfaceName() string {
	return fmt.Sprintf("%s.%d", v.ParentIface, v.VID)
}

// NativeVLANs describes the existing native physical-port mapping.
// Tagged VLANs continue to be terminated by Linux VLAN devices.
func (c BaseConfig) NativeVLANs() map[string]int {
	native := map[string]int{}
	for _, v := range c.VLANs {
		if v.Disabled {
			continue
		}
		if v.Mode == "access" {
			native[v.ParentIface] = v.VID
		}
		if v.PVID != 0 {
			native[v.ParentIface] = v.PVID
		}
	}
	return native
}

func vlanLikeInterface(name string) bool {
	i := strings.LastIndexByte(name, '.')
	if i <= 0 {
		return false
	}
	vid, err := strconv.Atoi(name[i+1:])
	return err == nil && vid >= 1 && vid <= 4094
}

func (c BaseConfig) validateVLANs(wans map[string]string, lans, bridges map[string]bool, members map[string]string) error {
	byIface := map[string]VLANConfig{}
	native := map[string]int{}
	for _, v := range c.VLANs {
		key := v.InterfaceName()
		if !ifaceNameRe.MatchString(v.ParentIface) || !ifaceNameRe.MatchString(key) || v.ParentIface == "lo" || bridges[v.ParentIface] || vlanLikeInterface(v.ParentIface) {
			return fmt.Errorf("invalid VLAN parent or generated interface %q", key)
		}
		if v.VID < 1 || v.VID > 4094 {
			return fmt.Errorf("invalid VLAN VID %d", v.VID)
		}
		if _, ok := byIface[key]; ok {
			return fmt.Errorf("duplicate VLAN %s", key)
		}
		byIface[key] = v
		if strings.ContainsAny(v.Name+v.Remark, "\r\n\x00") || utf8.RuneCountInString(v.Name) > 64 || utf8.RuneCountInString(v.Remark) > 256 {
			return fmt.Errorf("invalid VLAN name or remark for %s", key)
		}
		if v.Mode != "" && v.Mode != "access" && v.Mode != "trunk" {
			return fmt.Errorf("invalid VLAN mode %q", v.Mode)
		}
		if v.LANName != "" && !lans[v.LANName] {
			return fmt.Errorf("VLAN %s references unknown LAN %q", key, v.LANName)
		}
		if bridges[key] || members[key] != "" {
			return fmt.Errorf("VLAN %s conflicts with a LAN bridge or member; use VLAN LAN binding", key)
		}
		if v.Mode == "access" && v.PVID != 0 && v.PVID != v.VID {
			return fmt.Errorf("access VLAN %s must use its VID as PVID", key)
		}
		if v.PVID < 0 || v.PVID > 4094 {
			return fmt.Errorf("invalid VLAN PVID %d", v.PVID)
		}
		if v.Disabled {
			if wans[key] != "" {
				return fmt.Errorf("VLAN %s is still referenced by WAN %s", key, wans[key])
			}
			continue
		}
		if wans[v.ParentIface] != "" {
			return fmt.Errorf("VLAN conflict: parent %s is assigned to WAN %s", v.ParentIface, wans[v.ParentIface])
		}
		if wans[key] != "" && v.LANName != "" {
			return fmt.Errorf("VLAN %s cannot belong to both WAN and LAN", key)
		}
		pvid := v.PVID
		if v.Mode == "access" {
			pvid = v.VID
		}
		if pvid != 0 {
			if prev, ok := native[v.ParentIface]; ok && prev != pvid {
				return fmt.Errorf("VLAN PVID conflict on %s: %d vs %d", v.ParentIface, prev, pvid)
			}
			native[v.ParentIface] = pvid
		}
	}
	for parent, vid := range native {
		key := fmt.Sprintf("%s.%d", parent, vid)
		v, ok := byIface[key]
		if !ok || v.Disabled || v.LANName == "" || wans[key] != "" {
			return fmt.Errorf("PVID %d on %s requires an enabled LAN VLAN", vid, parent)
		}
		if member := members[parent]; member != "" && member != v.LANName {
			return fmt.Errorf("native VLAN %s conflicts with LAN %q", key, member)
		}
	}
	for iface, wan := range wans {
		if vlanLikeInterface(iface) {
			v, ok := byIface[iface]
			if !ok || v.Disabled || v.LANName != "" || native[v.ParentIface] == v.VID {
				return fmt.Errorf("WAN %s requires an enabled unbound tagged VLAN %s", wan, iface)
			}
		}
	}
	for _, r := range c.StaticRoutes {
		if vlanLikeInterface(r.Interface) && wans[r.Interface] == "" {
			return fmt.Errorf("static route references VLAN %s without a WAN binding; use its LAN bridge", r.Interface)
		}
	}
	for _, n := range c.Security.StaticNeighbors {
		if vlanLikeInterface(n.Interface) && wans[n.Interface] == "" {
			return fmt.Errorf("static neighbor references VLAN %s without a WAN binding; use its LAN bridge", n.Interface)
		}
	}
	return nil
}

func managementVLANChanged(prev, next BaseConfig, oldLAN, newLAN LANConfig) bool {
	// Include the entire port topology for any physical port carrying
	// management, since native membership changes can cut that path.
	ports := map[string]bool{}
	for _, l := range []LANConfig{oldLAN, newLAN} {
		for _, m := range l.Members {
			ports[m] = true
		}
	}
	for _, c := range []BaseConfig{prev, next} {
		for _, v := range c.VLANs {
			if !v.Disabled && (v.LANName == oldLAN.Name || v.LANName == newLAN.Name) {
				ports[v.ParentIface] = true
			}
		}
	}
	topology := func(c BaseConfig) string {
		var rows []string
		native := c.NativeVLANs()
		for _, v := range c.VLANs {
			if v.Disabled || !ports[v.ParentIface] {
				continue
			}
			rows = append(rows, fmt.Sprintf("%s|%s|%t", v.InterfaceName(), v.LANName, native[v.ParentIface] == v.VID))
		}
		sort.Strings(rows)
		return strings.Join(rows, "\n")
	}
	return topology(prev) != topology(next)
}
