package cmd

import (
	"context"
	"testing"
)

func subnetV2Item(id, state string) map[string]any {
	return netV2Item(id, "my-subnet", state, map[string]any{
		"cidr":            "10.0.1.0/24",
		"gateway":         map[string]any{"mode": "Auto", "ip": "10.0.1.1"},
		"router":          map[string]any{"uri": netV2Path("vpcs", "vpc-001", "routers", "rt-001")},
		"routerInterface": map[string]any{"ip": "10.0.1.1"},
		"dhcp": map[string]any{
			"allocationRanges": []map[string]any{{"start": "10.0.1.10", "end": "10.0.1.100"}},
			"dnsServers":       []string{"1.1.1.1"},
			"hostRoutes":       []map[string]any{{"destination": "192.168.0.0/24", "nextHop": "10.0.1.254"}},
		},
	})
}

// ─── Layer 1: Validate ───────────────────────────────────────────────────────

func validNetworkSubnetCreateArgs() NetworkSubnetCreateArgs {
	return NetworkSubnetCreateArgs{ProjectID: "proj-123", VPCID: "vpc-001", Name: "my-subnet", CIDR: "10.0.1.0/24"}
}

func TestNetworkSubnetCreateArgs_Validate(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(*NetworkSubnetCreateArgs)
		errContains string
	}{
		{name: "valid"},
		{name: "explicit gateway", mutate: func(a *NetworkSubnetCreateArgs) { a.GatewayMode, a.GatewayIP = "Explicit", "10.0.1.1" }},
		{name: "ip implies explicit", mutate: func(a *NetworkSubnetCreateArgs) { a.GatewayIP = "10.0.1.1" }},
		{name: "missing vpc", mutate: func(a *NetworkSubnetCreateArgs) { a.VPCID = "" }, errContains: "VPC ID is required"},
		{name: "missing cidr", mutate: func(a *NetworkSubnetCreateArgs) { a.CIDR = "" }, errContains: "--cidr"},
		{name: "bad mode", mutate: func(a *NetworkSubnetCreateArgs) { a.GatewayMode = "Manual" }, errContains: "--gateway-mode"},
		{name: "explicit without ip", mutate: func(a *NetworkSubnetCreateArgs) { a.GatewayMode = "Explicit" }, errContains: "requires --gateway-ip"},
		{name: "ip with auto", mutate: func(a *NetworkSubnetCreateArgs) { a.GatewayMode, a.GatewayIP = "Auto", "10.0.1.1" }, errContains: "--gateway-ip requires"},
		{name: "none with router", mutate: func(a *NetworkSubnetCreateArgs) { a.GatewayMode, a.RouterID = "None", "rt-001" }, errContains: "--router-id cannot"},
		{name: "bad range", mutate: func(a *NetworkSubnetCreateArgs) { a.DHCPRanges = []string{"10.0.1.10"} }, errContains: "--dhcp-range"},
		{name: "bad route", mutate: func(a *NetworkSubnetCreateArgs) { a.DHCPRoutes = []string{"nohop"} }, errContains: "--dhcp-routes"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args := validNetworkSubnetCreateArgs()
			if tc.mutate != nil {
				tc.mutate(&args)
			}
			checkErr(t, args.Validate(), tc.errContains != "", tc.errContains)
		})
	}
}

func TestNetworkSubnetOtherArgs_Validate(t *testing.T) {
	checkErr(t, (&NetworkSubnetGetArgs{VPCID: "v"}).Validate(), true, "subnet ID is required")
	checkErr(t, (&NetworkSubnetGetArgs{SubnetID: "s"}).Validate(), true, "VPC ID is required")
	checkErr(t, (&NetworkSubnetDeleteArgs{VPCID: "v"}).Validate(), true, "subnet ID is required")
	checkErr(t, (&NetworkSubnetListArgs{ProjectID: "p"}).Validate(), true, "VPC ID is required")
	base := NetworkSubnetUpdateArgs{VPCID: "v", SubnetID: "s"}
	checkErr(t, base.Validate(), true, "at least one of")
	u := base
	u.RouterID, u.DisconnectRouter = "rt", true
	checkErr(t, u.Validate(), true, "mutually exclusive")
	u = base
	u.RoutesChanged, u.DHCPRoutes = true, []string{"bad"}
	checkErr(t, u.Validate(), true, "--dhcp-routes")
	u = base
	u.DNSChanged = true
	checkErr(t, u.Validate(), false, "")
}

// ─── Layer 2: operations ─────────────────────────────────────────────────────

func TestNetworkSubnetCreate_Body(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*NetworkSubnetCreateArgs)
		check  func(*testing.T, map[string]any)
	}{
		{
			name: "auto gateway with router and dhcp",
			mutate: func(a *NetworkSubnetCreateArgs) {
				a.RouterID = "rt-001"
				a.DHCPRanges = []string{"10.0.1.10-10.0.1.100"}
				a.DHCPDNSServers = []string{"1.1.1.1", "8.8.8.8"}
				a.DHCPRoutes = []string{"192.168.0.0/24:10.0.1.254"}
			},
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, "10.0.1.0/24", "properties", "cidr")
				wantJSON(t, body, "Auto", "properties", "gateway", "mode")
				wantJSON(t, body, netV2Path("vpcs", "vpc-001", "routers", "rt-001"), "properties", "router", "uri")
				wantJSON(t, body, []map[string]string{{"start": "10.0.1.10", "end": "10.0.1.100"}}, "properties", "dhcp", "allocationRanges")
				wantJSON(t, body, []string{"1.1.1.1", "8.8.8.8"}, "properties", "dhcp", "dnsServers")
				wantJSON(t, body, []map[string]string{{"destination": "192.168.0.0/24", "nextHop": "10.0.1.254"}}, "properties", "dhcp", "hostRoutes")
			},
		},
		{
			name:   "explicit gateway",
			mutate: func(a *NetworkSubnetCreateArgs) { a.GatewayIP = "10.0.1.1" },
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, "Explicit", "properties", "gateway", "mode")
				wantJSON(t, body, "10.0.1.1", "properties", "gateway", "ip")
				if hasJSONKey(body, "properties", "router") {
					t.Error("router must be omitted when --router-id is not set")
				}
			},
		},
		{
			name:   "no gateway",
			mutate: func(a *NetworkSubnetCreateArgs) { a.GatewayMode = "None" },
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, "None", "properties", "gateway", "mode")
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newArubaTestServer(t)
			rec := &netV2Recorder{}
			srv.OnPost(netV2Path("vpcs", "vpc-001", "subnets"), rec.handler(200, subnetV2Item("sub-001", "InCreation")))
			args := validNetworkSubnetCreateArgs()
			tc.mutate(&args)
			var err error
			out := captureStdout(func() { err = NetworkSubnetCreate(context.Background(), srv.Client(), args) })
			checkErr(t, err, false, "")
			wantOut(t, out, "sub-001")
			rec.assertV2(t)
			tc.check(t, rec.last(t))
		})
	}
}

func TestNetworkSubnetCreate_WaitAndError(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnPost(netV2Path("vpcs", "vpc-001", "subnets"), jsonResponse(200, subnetV2Item("sub-001", "InCreation")))
	srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), jsonResponse(200, subnetV2Item("sub-001", "Active")))
	args := validNetworkSubnetCreateArgs()
	args.Wait = true
	var err error
	captureStdout(func() { err = NetworkSubnetCreate(waitCtx(t), srv.Client(), args) })
	checkErr(t, err, false, "")

	srv2 := newArubaTestServer(t)
	srv2.OnPost(netV2Path("vpcs", "vpc-001", "subnets"), errorResponse(400, "Bad Request", "cidr outside vpc"))
	checkErr(t, NetworkSubnetCreate(context.Background(), srv2.Client(), validNetworkSubnetCreateArgs()), true, "cidr outside vpc")
}

func TestNetworkSubnetGet(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), jsonResponse(200, subnetV2Item("sub-001", "Active")))
	var err error
	out := captureStdout(func() {
		err = NetworkSubnetGet(context.Background(), srv.Client(), NetworkSubnetGetArgs{ProjectID: "proj-123", VPCID: "vpc-001", SubnetID: "sub-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "sub-001", "10.0.1.0/24", "Auto", "rt-001", "10.0.1.10-10.0.1.100", "1.1.1.1", "192.168.0.0/24:10.0.1.254")
}

func TestNetworkSubnetUpdate(t *testing.T) {
	tests := []struct {
		name  string
		args  NetworkSubnetUpdateArgs
		check func(*testing.T, map[string]any)
	}{
		{
			name: "tags keep the rest",
			args: NetworkSubnetUpdateArgs{Tags: []string{"x=y"}, TagsChanged: true},
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, "my-subnet", "metadata", "name")
				wantJSON(t, body, []string{"x=y"}, "metadata", "tags")
				wantJSON(t, body, netV2Path("vpcs", "vpc-001", "routers", "rt-001"), "properties", "router", "uri")
				wantJSON(t, body, []string{"1.1.1.1"}, "properties", "dhcp", "dnsServers")
				wantJSON(t, body, "10.0.1.0/24", "properties", "cidr")
			},
		},
		{
			name: "disconnect router",
			args: NetworkSubnetUpdateArgs{DisconnectRouter: true},
			check: func(t *testing.T, body map[string]any) {
				if uri := jsonPath(body, "properties", "router", "uri"); uri != nil && uri != "" {
					t.Errorf("router must be removed, got %v", uri)
				}
			},
		},
		{
			name: "connect another router",
			args: NetworkSubnetUpdateArgs{RouterID: "rt-002"},
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, netV2Path("vpcs", "vpc-001", "routers", "rt-002"), "properties", "router", "uri")
			},
		},
		{
			name: "replace dns and routes",
			args: NetworkSubnetUpdateArgs{DNSChanged: true, DHCPDNSServers: []string{"9.9.9.9"}, RoutesChanged: true, DHCPRoutes: []string{"172.16.0.0/16:10.0.1.253"}},
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, []string{"9.9.9.9"}, "properties", "dhcp", "dnsServers")
				wantJSON(t, body, []map[string]string{{"destination": "172.16.0.0/16", "nextHop": "10.0.1.253"}}, "properties", "dhcp", "hostRoutes")
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newArubaTestServer(t)
			rec := &netV2Recorder{}
			srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), jsonResponse(200, subnetV2Item("sub-001", "Active")))
			srv.OnPut(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), rec.handler(200, subnetV2Item("sub-001", "Active")))
			args := tc.args
			args.ProjectID, args.VPCID, args.SubnetID = "proj-123", "vpc-001", "sub-001"
			var err error
			captureStdout(func() { err = NetworkSubnetUpdate(context.Background(), srv.Client(), args) })
			checkErr(t, err, false, "")
			rec.assertV2(t)
			tc.check(t, rec.last(t))
		})
	}
}

func TestNetworkSubnetUpdate_InCreationAndWait(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), jsonResponse(200, subnetV2Item("sub-001", "InCreation")))
	err := NetworkSubnetUpdate(context.Background(), srv.Client(), NetworkSubnetUpdateArgs{ProjectID: "proj-123", VPCID: "vpc-001", SubnetID: "sub-001", TagsChanged: true})
	checkErr(t, err, true, "InCreation")

	srv2 := newArubaTestServer(t)
	srv2.OnGet(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), jsonResponse(200, subnetV2Item("sub-001", "Failed")))
	srv2.OnPut(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), jsonResponse(200, subnetV2Item("sub-001", "Updating")))
	captureStdout(func() {
		err = NetworkSubnetUpdate(waitCtx(t), srv2.Client(), NetworkSubnetUpdateArgs{ProjectID: "proj-123", VPCID: "vpc-001", SubnetID: "sub-001", TagsChanged: true, Wait: true})
	})
	checkErr(t, err, true, "")
}

func TestNetworkSubnetDeleteAndList(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnDelete(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), rec.handler(204, nil))
	srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets"), rec.handler(200, netV2List(subnetV2Item("sub-001", "Active"))))
	var err error
	captureStdout(func() {
		err = NetworkSubnetDelete(context.Background(), srv.Client(), NetworkSubnetDeleteArgs{ProjectID: "proj-123", VPCID: "vpc-001", SubnetID: "sub-001"})
	})
	checkErr(t, err, false, "")
	out := captureStdout(func() {
		err = NetworkSubnetList(context.Background(), srv.Client(), NetworkSubnetListArgs{ProjectID: "proj-123", VPCID: "vpc-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "sub-001", "10.0.1.0/24")
	rec.assertV2(t)

	srv2 := newArubaTestServer(t)
	srv2.OnGet(netV2Path("vpcs", "vpc-001", "subnets"), jsonResponse(200, netV2List()))
	out = captureStdout(func() {
		_ = NetworkSubnetList(context.Background(), srv2.Client(), NetworkSubnetListArgs{ProjectID: "proj-123", VPCID: "vpc-001"})
	})
	wantOut(t, out, "No subnets found")
}

// ─── Layer 3: Cobra commands ─────────────────────────────────────────────────

func TestSubnetCmd(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		setupSrv    func(*arubaTestServer, *netV2Recorder)
		wantErr     bool
		errContains string
		check       func(*testing.T, *netV2Recorder, string)
	}{
		{
			name: "create with flags",
			args: []string{"network", "subnet", "create", "vpc-001", "--project-id", "proj-123", "--name", "my-subnet", "--cidr", "10.0.1.0/24",
				"--gateway-ip", "10.0.1.1", "--router-id", "rt-001", "--dhcp-range", "10.0.1.10-10.0.1.100", "--dhcp-dns", "1.1.1.1", "--dhcp-routes", "0.0.0.0/0:10.0.1.254"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnPost(netV2Path("vpcs", "vpc-001", "subnets"), rec.handler(200, subnetV2Item("sub-001", "InCreation")))
			},
			check: func(t *testing.T, rec *netV2Recorder, out string) {
				wantOut(t, out, "sub-001")
				wantJSON(t, rec.last(t), "Explicit", "properties", "gateway", "mode")
			},
		},
		{
			name:    "create requires vpc arg",
			args:    []string{"network", "subnet", "create", "--project-id", "proj-123", "--name", "my-subnet", "--cidr", "10.0.1.0/24"},
			wantErr: true,
		},
		{
			name: "get",
			args: []string{"network", "subnet", "get", "vpc-001", "sub-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), rec.handler(200, subnetV2Item("sub-001", "Active")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "Subnet Details", "10.0.1.0/24") },
		},
		{
			name: "update disconnect router",
			args: []string{"network", "subnet", "update", "vpc-001", "sub-001", "--project-id", "proj-123", "--disconnect-router"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), jsonResponse(200, subnetV2Item("sub-001", "Active")))
				srv.OnPut(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), rec.handler(200, subnetV2Item("sub-001", "Active")))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				if uri := jsonPath(rec.last(t), "properties", "router", "uri"); uri != nil && uri != "" {
					t.Errorf("router must be removed, got %v", uri)
				}
			},
		},
		{
			name: "update clears dns with empty value",
			args: []string{"network", "subnet", "update", "vpc-001", "sub-001", "--project-id", "proj-123", "--dhcp-dns", ""},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), jsonResponse(200, subnetV2Item("sub-001", "Active")))
				srv.OnPut(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), rec.handler(200, subnetV2Item("sub-001", "Active")))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				if dns, ok := jsonPath(rec.last(t), "properties", "dhcp", "dnsServers").([]any); ok && len(dns) > 0 {
					t.Errorf("dns servers must be cleared, got %v", dns)
				}
			},
		},
		{
			name:        "update rejects --name",
			args:        []string{"network", "subnet", "update", "vpc-001", "sub-001", "--project-id", "proj-123", "--name", "renamed"},
			wantErr:     true,
			errContains: "unknown flag",
		},
		{
			name:        "update router flags are exclusive",
			args:        []string{"network", "subnet", "update", "vpc-001", "sub-001", "--project-id", "proj-123", "--router-id", "rt-002", "--disconnect-router"},
			wantErr:     true,
			errContains: "mutually exclusive",
		},
		{
			name: "delete --yes",
			args: []string{"network", "subnet", "delete", "vpc-001", "sub-001", "--project-id", "proj-123", "-y"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnDelete(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), rec.handler(204, nil))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				if rec.count() != 1 {
					t.Errorf("expected one DELETE, got %d", rec.count())
				}
			},
		},
		{
			name: "delete --dry-run",
			args: []string{"network", "subnet", "delete", "vpc-001", "sub-001", "--project-id", "proj-123", "-y", "--dry-run"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), rec.handler(200, subnetV2Item("sub-001", "Active")))
			},
		},
		{
			name: "list",
			args: []string{"network", "subnet", "list", "vpc-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcs", "vpc-001", "subnets"), rec.handler(200, netV2List(subnetV2Item("sub-001", "Active"))))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "sub-001") },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newArubaTestServer(t)
			rec := &netV2Recorder{}
			if tc.setupSrv != nil {
				tc.setupSrv(srv, rec)
			}
			out, err := runCmdCapture(srv.Client(), tc.args)
			checkErr(t, err, tc.wantErr, tc.errContains)
			if tc.check != nil {
				tc.check(t, rec, out)
			}
		})
	}
}
