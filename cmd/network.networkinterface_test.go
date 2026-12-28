package cmd

import (
	"context"
	"testing"
)

func networkInterfaceV2Item(id, state string) map[string]any {
	return netV2Item(id, "my-nic", state, map[string]any{
		"subnet":         map[string]any{"uri": netV2Path("vpcs", "vpc-001", "subnets", "sub-001")},
		"privateIp":      "10.0.1.20",
		"portSecurity":   true,
		"securityGroups": []map[string]any{{"uri": netV2Path("securityGroups", "sg-001")}},
	})
}

func validNetworkInterfaceCreateArgs() NetworkNetworkInterfaceCreateArgs {
	return NetworkNetworkInterfaceCreateArgs{ProjectID: "proj-123", Name: "my-nic", VPCID: "vpc-001", SubnetID: "sub-001"}
}

func TestNetworkNetworkInterfaceArgs_Validate(t *testing.T) {
	a := validNetworkInterfaceCreateArgs()
	checkErr(t, a.Validate(), false, "")
	a.VPCID = ""
	checkErr(t, a.Validate(), true, "--vpc-id is required")
	a = validNetworkInterfaceCreateArgs()
	a.SubnetID = ""
	checkErr(t, a.Validate(), true, "--subnet-id is required")
	a = validNetworkInterfaceCreateArgs()
	a.Name = "x"
	checkErr(t, a.Validate(), true, "--name")

	checkErr(t, (&NetworkNetworkInterfaceGetArgs{}).Validate(), true, "network interface ID is required")
	checkErr(t, (&NetworkNetworkInterfaceDeleteArgs{}).Validate(), true, "network interface ID is required")
	checkErr(t, (&NetworkNetworkInterfaceListArgs{}).Validate(), true, "project ID is required")
	checkErr(t, (&NetworkNetworkInterfaceUpdateArgs{ID: "n"}).Validate(), true, "at least one of")
	checkErr(t, (&NetworkNetworkInterfaceUpdateArgs{ID: "n", SecurityGroupsChanged: true, ClearSecurityGroups: true}).Validate(), true, "mutually exclusive")
	checkErr(t, (&NetworkNetworkInterfaceUpdateArgs{ID: "n", PortSecurityChanged: true}).Validate(), false, "")
}

func TestNetworkNetworkInterfaceCreate_Body(t *testing.T) {
	t.Run("full", func(t *testing.T) {
		srv := newArubaTestServer(t)
		rec := &netV2Recorder{}
		srv.OnPost(netV2Path("networkInterfaces"), rec.handler(200, networkInterfaceV2Item("nic-001", "InCreation")))
		args := validNetworkInterfaceCreateArgs()
		args.PrivateIP = "10.0.1.20"
		args.SecurityGroupIDs = []string{"sg-001", "sg-002"}
		args.PortSecurity, args.PortSecurityChanged = true, true
		var err error
		out := captureStdout(func() { err = NetworkNetworkInterfaceCreate(context.Background(), srv.Client(), args) })
		checkErr(t, err, false, "")
		wantOut(t, out, "nic-001", "10.0.1.20")
		rec.assertV2(t)
		body := rec.last(t)
		wantJSON(t, body, netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), "properties", "subnet", "uri")
		wantJSON(t, body, "10.0.1.20", "properties", "privateIp")
		wantJSON(t, body, true, "properties", "portSecurity")
		wantJSON(t, body, []map[string]string{
			{"uri": netV2Path("securityGroups", "sg-001")},
			{"uri": netV2Path("securityGroups", "sg-002")},
		}, "properties", "securityGroups")
	})
	t.Run("minimal omits optional fields", func(t *testing.T) {
		srv := newArubaTestServer(t)
		rec := &netV2Recorder{}
		srv.OnPost(netV2Path("networkInterfaces"), rec.handler(200, networkInterfaceV2Item("nic-001", "InCreation")))
		var err error
		captureStdout(func() {
			err = NetworkNetworkInterfaceCreate(context.Background(), srv.Client(), validNetworkInterfaceCreateArgs())
		})
		checkErr(t, err, false, "")
		body := rec.last(t)
		for _, k := range []string{"privateIp", "portSecurity", "securityGroups"} {
			if hasJSONKey(body, "properties", k) {
				t.Errorf("%s must be omitted when not set", k)
			}
		}
	})
	t.Run("wait and api error", func(t *testing.T) {
		srv := newArubaTestServer(t)
		srv.OnPost(netV2Path("networkInterfaces"), jsonResponse(200, networkInterfaceV2Item("nic-001", "InCreation")))
		srv.OnGet(netV2Path("networkInterfaces", "nic-001"), jsonResponse(200, networkInterfaceV2Item("nic-001", "Active")))
		args := validNetworkInterfaceCreateArgs()
		args.Wait = true
		var err error
		captureStdout(func() { err = NetworkNetworkInterfaceCreate(waitCtx(t), srv.Client(), args) })
		checkErr(t, err, false, "")

		srv2 := newArubaTestServer(t)
		srv2.OnPost(netV2Path("networkInterfaces"), errorResponse(400, "Bad Request", "ip already in use"))
		checkErr(t, NetworkNetworkInterfaceCreate(context.Background(), srv2.Client(), validNetworkInterfaceCreateArgs()), true, "ip already in use")
	})
}

func TestNetworkNetworkInterfaceUpdate(t *testing.T) {
	tests := []struct {
		name  string
		args  NetworkNetworkInterfaceUpdateArgs
		check func(*testing.T, map[string]any)
	}{
		{
			name: "tags keep security groups and subnet",
			args: NetworkNetworkInterfaceUpdateArgs{Tags: []string{"k=v"}, TagsChanged: true},
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, []string{"k=v"}, "metadata", "tags")
				wantJSON(t, body, "my-nic", "metadata", "name")
				wantJSON(t, body, []map[string]string{{"uri": netV2Path("securityGroups", "sg-001")}}, "properties", "securityGroups")
				wantJSON(t, body, netV2Path("vpcs", "vpc-001", "subnets", "sub-001"), "properties", "subnet", "uri")
			},
		},
		{
			name: "replace security groups",
			args: NetworkNetworkInterfaceUpdateArgs{SecurityGroupIDs: []string{"sg-009"}, SecurityGroupsChanged: true},
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, []map[string]string{{"uri": netV2Path("securityGroups", "sg-009")}}, "properties", "securityGroups")
			},
		},
		{
			name: "clear security groups and disable port security",
			args: NetworkNetworkInterfaceUpdateArgs{ClearSecurityGroups: true, PortSecurityChanged: true},
			check: func(t *testing.T, body map[string]any) {
				if sgs, ok := jsonPath(body, "properties", "securityGroups").([]any); ok && len(sgs) > 0 {
					t.Errorf("security groups must be cleared, got %v", sgs)
				}
				wantJSON(t, body, false, "properties", "portSecurity")
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newArubaTestServer(t)
			rec := &netV2Recorder{}
			srv.OnGet(netV2Path("networkInterfaces", "nic-001"), jsonResponse(200, networkInterfaceV2Item("nic-001", "Active")))
			srv.OnPut(netV2Path("networkInterfaces", "nic-001"), rec.handler(200, networkInterfaceV2Item("nic-001", "Active")))
			args := tc.args
			args.ProjectID, args.ID = "proj-123", "nic-001"
			var err error
			captureStdout(func() { err = NetworkNetworkInterfaceUpdate(context.Background(), srv.Client(), args) })
			checkErr(t, err, false, "")
			rec.assertV2(t)
			tc.check(t, rec.last(t))
		})
	}
}

func TestNetworkNetworkInterfaceGetDeleteList(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnGet(netV2Path("networkInterfaces", "nic-001"), rec.handler(200, networkInterfaceV2Item("nic-001", "Active")))
	srv.OnDelete(netV2Path("networkInterfaces", "nic-001"), rec.handler(204, nil))
	srv.OnGet(netV2Path("networkInterfaces"), rec.handler(200, netV2List(networkInterfaceV2Item("nic-001", "Active"))))

	var err error
	out := captureStdout(func() {
		err = NetworkNetworkInterfaceGet(context.Background(), srv.Client(), NetworkNetworkInterfaceGetArgs{ProjectID: "proj-123", ID: "nic-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "nic-001", "10.0.1.20", "sub-001", "sg-001", "true")

	captureStdout(func() {
		err = NetworkNetworkInterfaceDelete(context.Background(), srv.Client(), NetworkNetworkInterfaceDeleteArgs{ProjectID: "proj-123", ID: "nic-001"})
	})
	checkErr(t, err, false, "")

	out = captureStdout(func() {
		err = NetworkNetworkInterfaceList(context.Background(), srv.Client(), NetworkNetworkInterfaceListArgs{ProjectID: "proj-123"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "nic-001", "10.0.1.20")
	rec.assertV2(t)
}

func TestNetworkInterfaceCmd(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		setupSrv    func(*arubaTestServer, *netV2Recorder)
		wantErr     bool
		errContains string
		check       func(*testing.T, *netV2Recorder, string)
	}{
		{
			name: "create with port security off",
			args: []string{"network", "networkinterface", "create", "--project-id", "proj-123", "--name", "my-nic",
				"--vpc-id", "vpc-001", "--subnet-id", "sub-001", "--security-group-id", "sg-001", "--port-security=false"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnPost(netV2Path("networkInterfaces"), rec.handler(200, networkInterfaceV2Item("nic-001", "InCreation")))
			},
			check: func(t *testing.T, rec *netV2Recorder, out string) {
				wantOut(t, out, "nic-001")
				wantJSON(t, rec.last(t), false, "properties", "portSecurity")
			},
		},
		{
			name:        "create requires subnet",
			args:        []string{"network", "networkinterface", "create", "--project-id", "proj-123", "--name", "my-nic", "--vpc-id", "vpc-001"},
			wantErr:     true,
			errContains: "subnet-id",
		},
		{
			name: "update clear security groups",
			args: []string{"network", "networkinterface", "update", "nic-001", "--project-id", "proj-123", "--clear-security-groups"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("networkInterfaces", "nic-001"), jsonResponse(200, networkInterfaceV2Item("nic-001", "Active")))
				srv.OnPut(netV2Path("networkInterfaces", "nic-001"), rec.handler(200, networkInterfaceV2Item("nic-001", "Active")))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				if sgs, ok := jsonPath(rec.last(t), "properties", "securityGroups").([]any); ok && len(sgs) > 0 {
					t.Errorf("security groups must be cleared, got %v", sgs)
				}
			},
		},
		{
			name:        "update rejects --name",
			args:        []string{"network", "networkinterface", "update", "nic-001", "--project-id", "proj-123", "--name", "renamed"},
			wantErr:     true,
			errContains: "unknown flag",
		},
		{
			name:        "update exclusive flags",
			args:        []string{"network", "networkinterface", "update", "nic-001", "--project-id", "proj-123", "--clear-security-groups", "--security-group-id", "sg-1"},
			wantErr:     true,
			errContains: "mutually exclusive",
		},
		{
			name: "get",
			args: []string{"network", "networkinterface", "get", "nic-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("networkInterfaces", "nic-001"), rec.handler(200, networkInterfaceV2Item("nic-001", "Active")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "Network Interface Details") },
		},
		{
			name: "delete --yes",
			args: []string{"network", "networkinterface", "delete", "nic-001", "--project-id", "proj-123", "--yes"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnDelete(netV2Path("networkInterfaces", "nic-001"), rec.handler(204, nil))
			},
		},
		{
			name: "delete --dry-run",
			args: []string{"network", "networkinterface", "delete", "nic-001", "--project-id", "proj-123", "--yes", "--dry-run"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("networkInterfaces", "nic-001"), rec.handler(200, networkInterfaceV2Item("nic-001", "Active")))
			},
		},
		{
			name: "list empty",
			args: []string{"network", "networkinterface", "list", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("networkInterfaces"), rec.handler(200, netV2List()))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "No network interfaces found") },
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
