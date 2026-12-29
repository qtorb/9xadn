//go:build linux && !js

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func llistaProcessosOS() ([]procesViu, bool) {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil, true
	}
	parcial := false
	var out []procesViu
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		comm, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
		if err != nil {
			parcial = true
			continue
		}
		nom := strings.TrimSpace(string(comm))
		ppid := ppidLinux(pid)
		cami, err := os.Readlink(filepath.Join("/proc", e.Name(), "exe"))
		if err != nil {
			cami = ""
			if !esFilKernelLinux(pid) {
				parcial = true
			}
		}
		out = append(out, procesViu{PID: pid, PPID: ppid, Nom: nom, Cami: cami})
	}
	return out, parcial
}

// esFilKernelLinux: els fils del nucli no tenen /proc/<pid>/exe. Un cmdline
// buit (o el pid 2, kthreadd) els distingeix d'un procés d'usuari que no
// podem inspeccionar.
func esFilKernelLinux(pid int) bool {
	if pid == 2 {
		return true
	}
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	if err != nil {
		return false
	}
	return len(strings.Trim(string(raw), "\x00")) == 0
}

func ppidLinux(pid int) int {
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0
	}
	s := string(raw)
	i := strings.LastIndex(s, ")")
	if i < 0 || i+2 >= len(s) {
		return 0
	}
	camps := strings.Fields(s[i+2:])
	if len(camps) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(camps[1])
	return n
}

func llistaSocketsEscoltaOS() ([]socketLocal, bool) {
	return llistaSocketsLinux(true)
}

func llistaConnexionsOS() ([]socketLocal, bool) {
	return llistaSocketsLinux(false)
}

func llistaSocketsLinux(escolta bool) ([]socketLocal, bool) {
	parcial := false
	inodes := map[string]inodeProc{}
	if m, p := mapaInodesLinux(); p {
		parcial = true
		inodes = m
	} else {
		inodes = m
	}
	var out []socketLocal
	for _, spec := range []struct {
		path string
		ipv6 bool
		udp  bool
	}{
		{"/proc/net/tcp", false, false},
		{"/proc/net/tcp6", true, false},
		{"/proc/net/udp", false, true},
		{"/proc/net/udp6", true, true},
	} {
		raw, err := os.ReadFile(spec.path)
		if err != nil {
			parcial = true
			continue
		}
		socks, p := parseProcNetSockets(string(raw), spec.ipv6, spec.udp, escolta, inodes)
		if p {
			parcial = true
		}
		out = append(out, socks...)
	}
	return out, parcial
}

type inodeProc struct {
	PID  int
	Nom  string
	Cami string
}

func mapaInodesLinux() (map[string]inodeProc, bool) {
	out := map[string]inodeProc{}
	parcial := false
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return out, true
	}
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		fdDir := filepath.Join("/proc", e.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			if !esFilKernelLinux(pid) {
				parcial = true
			}
			continue
		}
		nom := ""
		if comm, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm")); err == nil {
			nom = strings.TrimSpace(string(comm))
		}
		cami, _ := os.Readlink(filepath.Join("/proc", e.Name(), "exe"))
		for _, fd := range fds {
			dest, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}
			if !strings.HasPrefix(dest, "socket:[") || !strings.HasSuffix(dest, "]") {
				continue
			}
			ino := dest[len("socket:[") : len(dest)-1]
			out[ino] = inodeProc{PID: pid, Nom: nom, Cami: cami}
		}
	}
	return out, parcial
}

func parseProcNetSockets(out string, ipv6, udp, escolta bool, inodes map[string]inodeProc) ([]socketLocal, bool) {
	var socks []socketLocal
	linies := strings.Split(out, "\n")
	for i, linia := range linies {
		if i == 0 {
			continue
		}
		camps := strings.Fields(linia)
		if len(camps) < 10 {
			continue
		}
		// camps[9] és l'inode del sòcol a /proc/net/{tcp,udp}{,6}.
		estat := camps[3]
		if udp {
			// UDP no té LISTEN; un sòcol local sense remot es considera en escolta.
		} else if escolta && estat != "0A" {
			continue
		} else if !escolta && estat != "01" {
			continue
		}
		host, port, ok := parseHexAddrPort(camps[1], ipv6)
		if !ok {
			continue
		}
		remotHost, remotPort, _ := parseHexAddrPort(camps[2], ipv6)
		if udp && escolta {
			if remotPort != 0 && remotHost != "0.0.0.0" && remotHost != "::" {
				continue
			}
		}
		if udp && !escolta {
			if remotPort == 0 {
				continue
			}
		}
		ino := camps[9]
		s := socketLocal{
			Proto:    protoNom(udp, ipv6),
			Adreca:   host,
			Port:     port,
			Loopback: esLoopbackAdreca(host),
			Exposat:  esExposatAdreca(host),
		}
		if !escolta {
			s.Adreca = remotHost
			s.Port = remotPort
			s.Loopback = esLoopbackAdreca(remotHost)
			s.Exposat = false
		}
		if inf, ok := inodes[ino]; ok {
			s.PID = inf.PID
			s.Proces = inf.Nom
			s.Cami = inf.Cami
		}
		socks = append(socks, s)
	}
	return socks, false
}

func protoNom(udp, ipv6 bool) string {
	p := "tcp"
	if udp {
		p = "udp"
	}
	if ipv6 {
		return p + "6"
	}
	return p
}
