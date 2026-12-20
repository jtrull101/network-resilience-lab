//go:build kvm

package reference

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	destination       = "192.0.2.100"
	source            = "192.0.2.1"
	routeGroup        = 0x40 // RTMGRP_IPV4_ROUTE
	convergenceBudget = 20 * time.Second
)

// TestRouting exercises the same FRR daemons inside each backend's two namespaces.
func TestRouting(t *testing.T) {
	t.Parallel()
	if os.Args[0] == "/usr/local/bin/observer" {
		if os.Getenv("LAB_BROKER") == "1" {
			serveTelemetry(t)
			return
		}
		for _, link := range circuits() {
			if os.Getenv("LAB_RECEIVER") == link.name {
				serveFlow(t, link)
				return
			}
		}
		if os.Getenv("LAB_CALIBRATE") == "1" {
			for _, link := range circuits() {
				calibrate(t, link)
			}
			return
		}
		observe(t)
		return
	}
	for _, engine := range []string{"reference", "mininet", "core", "containerlab"} {
		for _, protocol := range []string{"ospf", "bgp"} {
			t.Run(engine+"/"+protocol, func(t *testing.T) { t.Parallel(); executeTrial(t, engine, nil, 1, trialOptions{protocol: protocol}) })
		}
	}
}

// command runs a bounded guest operation and preserves diagnostics on failure.
func command(t *testing.T, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), convergenceBudget)
	defer cancel()
	out, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v %s", args, err, out)
	}
	return string(out)
}

// waitRoute subscribes before inspecting state, then blocks on kernel route changes.
func waitRoute(t *testing.T, protocol, path string) {
	t.Helper()
	fd, err := syscall.Socket(syscall.AF_NETLINK, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, syscall.NETLINK_ROUTE)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := syscall.Close(fd); err != nil {
			t.Error(err)
		}
	}()
	if err = syscall.Bind(fd, &syscall.SockaddrNetlink{Family: syscall.AF_NETLINK, Groups: routeGroup}); err != nil {
		t.Fatal(err)
	}
	limit := time.Now().Add(convergenceBudget)
	buf := make([]byte, 65536)
	for {
		route := command(t, "ip", "-4", "route", "show", "exact", destination+"/32", "proto", protocol)
		if strings.Contains(route, "dev "+path+" ") && !strings.Contains(route, "linkdown") {
			fmt.Println("FIB", strings.TrimSpace(route))
			return
		}
		left := time.Until(limit)
		if left <= 0 {
			t.Fatalf("missing %s route on %s: %s", protocol, path, route)
		}
		timeout := syscall.NsecToTimeval(left.Nanoseconds())
		if err = syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &timeout); err != nil {
			t.Fatal(err)
		}
		if _, _, err = syscall.Recvfrom(fd, buf, 0); err != nil {
			if err == syscall.EINTR {
				continue
			}
			t.Fatalf("waiting for %s on %s: %v; routes %s", protocol, path, err, command(t, "ip", "route"))
		}
	}
}

// observe runs inside the plant namespace. The guest trap restores the link on failure.
func observe(t *testing.T) {
	protocol := command(t, "cat", "/mnt/protocol")
	if protocol != "ospf" && protocol != "bgp" {
		t.Fatal("unknown routing protocol")
	}
	waitRoute(t, protocol, "wan1")
	validatePhase(t, "baseline")
	checkPeers(t, protocol)
	transition(t, protocol, "down", "wan2")
	validatePhase(t, "outage")
	transition(t, protocol, "up", "wan1")
	validatePhase(t, "recovery")
	checkPeers(t, protocol)
	if _, err := os.Stat("/mnt/telemetry"); err == nil {
		runTelemetry(t, protocol)
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

// validatePhase requires positive delivery and an explicit policy denial.
func validatePhase(t *testing.T, phase string) {
	t.Helper()
	fmt.Print(command(t, "bash", "/mnt/load"))
	checkManagement(t)
	fmt.Println("LAB-PASS", phase)
}

// checkManagement requires both the policy and an actual denied lookup.
func checkManagement(t *testing.T) {
	t.Helper()
	if !strings.Contains(command(t, "ip", "route", "show", "type", "prohibit"), "prohibit 192.0.2.101") {
		t.Fatal("lost management policy")
	}
	out, err := exec.CommandContext(t.Context(), "ip", "route", "get", "192.0.2.101").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "Permission denied") {
		t.Fatalf("expected policy denial: %v %s", err, out)
	}
}

// checkPeers rejects runs that never established a usable backup adjacency.
func checkPeers(t *testing.T, protocol string) {
	t.Helper()
	show := "show ip ospf neighbor"
	if protocol == "bgp" {
		show = "show bgp ipv4 unicast " + destination + "/32"
	}
	output := command(t, "vtysh", "-N", "plant", "-d", protocol+"d", "-c", show)
	fmt.Print(output)
	if !strings.Contains(output, "10.0.1.2") || !strings.Contains(output, "10.0.2.2") {
		t.Fatal("missing redundant path")
	}
	if protocol == "ospf" && strings.Count(output, "Full") != 2 {
		t.Fatal("expected two full OSPF adjacencies")
	}
	if protocol == "bgp" && strings.Count(output, "valid, external") != 2 {
		t.Fatal("expected two valid external routes")
	}
}

// TestWANReplay changes only the carrier representation across identical reference guests.
func TestWANReplay(t *testing.T) {
	t.Parallel()
	for _, tc := range wanCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			plan, err := compileWAN(wanSnapshot, tc.primary, tc.backup)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("PLAN %+v", plan)
			executeTrial(t, "reference", nil, 1, trialOptions{plan: &plan})
		})
	}
}
