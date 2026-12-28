//go:build darwin && !js

package main

import (
	"context"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func llistaProcessosOS() ([]procesViu, bool) {
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, true
	}
	parcial := false
	var out []procesViu
	for _, p := range procs {
		nom := unix.ByteSliceToString(p.Proc.P_comm[:])
		pid := int(p.Proc.P_pid)
		ppid := int(p.Eproc.Ppid)
		cami := ""
		if _, ok := coincideixCataleg(nom, ""); ok || esAjudant(nom, "") {
			cami = camiProcesDarwin(pid)
			if cami == "" {
				parcial = true
			}
		}
		out = append(out, procesViu{PID: pid, PPID: ppid, Nom: nom, Cami: cami})
	}
	return out, parcial
}

func camiProcesDarwin(pid int) string {
	out, err := executaOrdre(context.Background(), "lsof", "-nP", "-a", "-p", strconv.Itoa(pid), "-d", "txt", "-Fn")
	if err != nil && out == "" {
		return ""
	}
	for _, linia := range strings.Split(out, "\n") {
		if strings.HasPrefix(linia, "n/") {
			cami := strings.TrimPrefix(linia, "n")
			if cami != "" && !strings.Contains(cami, " (") {
				return cami
			}
		}
	}
	return ""
}

func llistaSocketsEscoltaOS() ([]socketLocal, bool) {
	return llistaSocketsDarwin(true)
}

func llistaConnexionsOS() ([]socketLocal, bool) {
	return llistaSocketsDarwin(false)
}

func llistaSocketsDarwin(escolta bool) ([]socketLocal, bool) {
	args := []string{"-nP", "-iTCP"}
	if escolta {
		args = append(args, "-sTCP:LISTEN")
	} else {
		args = append(args, "-sTCP:ESTABLISHED")
	}
	out, err := executaOrdre(context.Background(), "lsof", args...)
	parcial := err != nil && out == ""
	socks := parseLsofSockets(out, "tcp", escolta)
	udpOut, udpErr := executaOrdre(context.Background(), "lsof", "-nP", "-iUDP")
	if udpErr != nil && udpOut == "" {
		parcial = true
	} else {
		socks = append(socks, parseLsofSockets(udpOut, "udp", escolta)...)
	}
	if len(socks) == 0 {
		ns, nsErr := executaOrdre(context.Background(), "netstat", "-anv", "-p", "tcp")
		if nsErr != nil && ns == "" {
			parcial = true
		} else {
			socks = append(socks, parseNetstatDarwin(ns, escolta)...)
			parcial = true
		}
	}
	return socks, parcial
}

func parseLsofSockets(out, proto string, escolta bool) []socketLocal {
	var socks []socketLocal
	for _, linia := range strings.Split(out, "\n") {
		camps := strings.Fields(linia)
		if len(camps) < 9 || camps[0] == "COMMAND" {
			continue
		}
		nom := camps[0]
		pid, _ := strconv.Atoi(camps[1])
		name := camps[len(camps)-1]
		if name == "(LISTEN)" || strings.HasPrefix(name, "(") {
			if len(camps) >= 2 {
				name = camps[len(camps)-2]
			}
		}
		local, remot := name, ""
		if a, b, ok := strings.Cut(name, "->"); ok {
			local, remot = a, b
		}
		host, port := parteixHostPortLsof(local)
		rh, rp := parteixHostPortLsof(remot)
		s := socketLocal{Proto: proto, PID: pid, Proces: nom, Cami: camiProcesDarwin(pid)}
		if escolta {
			if proto == "tcp" && remot != "" {
				continue
			}
			s.Adreca, s.Port = host, port
			s.Loopback = esLoopbackAdreca(host) || host == "localhost"
			s.Exposat = esExposatAdreca(host) || host == "*"
		} else {
			if remot == "" {
				continue
			}
			s.Adreca, s.Port = rh, rp
			s.Loopback = esLoopbackAdreca(rh)
		}
		if s.Port == 0 {
			continue
		}
		socks = append(socks, s)
	}
	return socks
}

func parteixHostPortLsof(s string) (string, int) {
	s = strings.TrimSpace(s)
	if s == "" || s == "*" {
		return s, 0
	}
	if strings.HasPrefix(s, "[") {
		h, p, err := splitHostPortSafe(s)
		if err != nil {
			return s, 0
		}
		n, _ := strconv.Atoi(p)
		return h, n
	}
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return s, 0
	}
	n, _ := strconv.Atoi(s[i+1:])
	host := s[:i]
	if host == "*" {
		host = "0.0.0.0"
	}
	return host, n
}

func splitHostPortSafe(s string) (string, string, error) {
	return netSplit(s)
}

func parseNetstatDarwin(out string, escolta bool) []socketLocal {
	var socks []socketLocal
	for _, linia := range strings.Split(out, "\n") {
		low := strings.ToLower(linia)
		if escolta && !strings.Contains(low, "listen") {
			continue
		}
		if !escolta && !strings.Contains(low, "established") {
			continue
		}
		camps := strings.Fields(linia)
		if len(camps) < 5 {
			continue
		}
		local := camps[3]
		remot := ""
		if len(camps) > 4 {
			remot = camps[4]
		}
		host, port := parteixHostPortDarwinNetstat(local)
		s := socketLocal{Proto: "tcp", Adreca: host, Port: port, Loopback: esLoopbackAdreca(host), Exposat: esExposatAdreca(host)}
		if !escolta {
			rh, rp := parteixHostPortDarwinNetstat(remot)
			s.Adreca, s.Port = rh, rp
			s.Loopback = esLoopbackAdreca(rh)
			s.Exposat = false
		}
		if s.Port == 0 {
			continue
		}
		socks = append(socks, s)
	}
	return socks
}

func parteixHostPortDarwinNetstat(s string) (string, int) {
	s = strings.TrimSpace(s)
	if s == "*.*" {
		return "", 0
	}
	if strings.HasPrefix(s, "*.") {
		n, _ := strconv.Atoi(strings.TrimPrefix(s, "*."))
		return "0.0.0.0", n
	}
	i := strings.LastIndex(s, ".")
	if i < 0 {
		return s, 0
	}
	n, _ := strconv.Atoi(s[i+1:])
	return s[:i], n
}
