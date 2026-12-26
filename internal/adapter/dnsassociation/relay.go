package dnsassociation

import (
	"errors"
	"net/netip"
	"strconv"
	"strings"
)

// Decode accepts the bounded datagram emitted by the ingress response adapter.
// The control plane must independently resolve the authorized LAN and classify
// the domain; neither privilege is selected by the ingress process.
func Decode(payload []byte, identify func(source, listener netip.Addr) (Client, bool), direct func(string) bool) (Response, error) {
	var response Response
	if len(payload) == 0 || len(payload) > 16384 {
		return response, errors.New("invalid DNS association datagram size")
	}
	fields := strings.Split(string(payload), "\t")
	if len(fields) < 4 || len(fields) > 260 || len(fields)%2 != 0 {
		return response, errors.New("invalid DNS association datagram structure")
	}
	source, err := netip.ParseAddr(fields[0])
	if err != nil {
		return response, err
	}
	listener, err := netip.ParseAddr(fields[1])
	if err != nil {
		return response, err
	}
	client, ok := identify(source, listener)
	if !ok {
		return response, errors.New("unknown DNS client identity")
	}
	name := strings.TrimSuffix(strings.ToLower(fields[2]), ".")
	if name == "" || len(name) > 253 || strings.ContainsAny(name, "\x00\r\n\t") {
		return response, errors.New("invalid DNS name")
	}
	qtype, err := strconv.ParseUint(fields[3], 10, 16)
	if err != nil || (qtype != 1 && qtype != 28) {
		return response, errors.New("unsupported DNS association question type")
	}
	response = Response{Client: client, Name: name, Type: uint16(qtype), Direct: direct(name)}
	for idx := 4; idx < len(fields); idx += 2 {
		address, err := netip.ParseAddr(fields[idx])
		if err != nil || address.Zone() != "" || address.Is4() != (qtype == 1) {
			return Response{}, errors.New("invalid DNS answer address")
		}
		ttl, err := strconv.ParseUint(fields[idx+1], 10, 32)
		if err != nil {
			return Response{}, errors.New("invalid DNS answer TTL")
		}
		response.Answers = append(response.Answers, Observation{Address: address, TTL: uint32(ttl)})
	}
	return response, nil
}
