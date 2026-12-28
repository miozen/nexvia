package adapter

import (
	"context"
	"encoding/json"
	"strconv"
)

func readInterfaceTopology(ctx context.Context, runner CommandRunner, ifaces []InterfaceSnapshot) {
	raw, err := runner.Run(ctx, "ip", "-d", "-j", "link", "show")
	if err != nil {
		return
	}
	var links []struct {
		Index     int    `json:"ifindex"`
		Name      string `json:"ifname"`
		Link      string `json:"link"`
		LinkIndex int    `json:"link_index"`
		Master    string `json:"master"`
		Info      struct {
			Kind string `json:"info_kind"`
			Data struct {
				ID        *int `json:"id"`
				Filtering *int `json:"vlan_filtering"`
			} `json:"info_data"`
		} `json:"linkinfo"`
	}
	if json.Unmarshal(raw, &links) != nil {
		return
	}
	names := map[int]string{}
	for _, l := range links {
		names[l.Index] = l.Name
	}
	byName := map[string]int{}
	for i, s := range ifaces {
		byName[s.Name] = i
	}
	for _, l := range links {
		i, ok := byName[l.Name]
		if !ok {
			continue
		}
		s := &ifaces[i]
		s.TopologyKnown = true
		s.Kind = l.Info.Kind
		s.Parent = l.Link
		if s.Parent == "" {
			s.Parent = names[l.LinkIndex]
		}
		if index, err := strconv.Atoi(l.Master); err == nil {
			s.Master = names[index]
		} else {
			s.Master = l.Master
		}
		if s.Kind == "vlan" {
			s.VLANID = l.Info.Data.ID
		}
		if s.Kind == "bridge" {
			s.VLANFiltering = l.Info.Data.Filtering
		}
	}
}
