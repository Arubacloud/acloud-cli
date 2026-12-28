package cmd

import (
	"context"
	"testing"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
)

func routerV2Item(id, state string) map[string]any {
	return netV2Item(id, "my-router", state, map[string]any{
		"edition":         "Basic",
		"subnets":         []map[string]any{{"uri": netV2Path("vpcs", "vpc-001", "subnets", "sub-001")}},
		"internetGateway": map[string]any{"uri": netV2Path("vpcs", "vpc-001", "routers", id, "internetGateways", "igw-001")},
	})
}

func TestNetworkRouterArgs_Validate(t *testing.T) {
	valid := NetworkRouterCreateArgs{ProjectID: "proj-123", VPCID: "vpc-001", Name: "my-router", Edition: aruba.RouterEditionBasic}
	checkErr(t, valid.Validate(), false, "")
	c := valid
	c.VPCID = ""
	checkErr(t, c.Validate(), true, "VPC ID is required")
	c = valid
	c.Edition = "Premium"
	checkErr(t, c.Validate(), true, "--edition")
	c = valid
	c.Region = "nowhere"
	checkErr(t, c.Validate(), true, "--region")

	checkErr(t, (&NetworkRouterGetArgs{VPCID: "v"}).Validate(), true, "router ID is required")
	checkErr(t, (&NetworkRouterDeleteArgs{RouterID: "r"}).Validate(), true, "VPC ID is required")
	checkErr(t, (&NetworkRouterListArgs{ProjectID: "p"}).Validate(), true, "VPC ID is required")
	checkErr(t, (&NetworkRouterUpdateArgs{VPCID: "v", RouterID: "r"}).Validate(), true, "--tags is required")
	checkErr(t, (&NetworkRouterUpdateArgs{VPCID: "v", RouterID: "r", TagsChanged: true}).Validate(), false, "")
}

func TestNetworkRouterCreate_Body(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnPost(netV2Path("vpcs", "vpc-001", "routers"), rec.handler(200, routerV2Item("rt-001", "InCreation")))
	srv.OnGet(netV2Path("vpcs", "vpc-001", "routers", "rt-001"), jsonResponse(200, routerV2Item("rt-001", "Active")))
	args := NetworkRouterCreateArgs{ProjectID: "proj-123", VPCID: "vpc-001", Name: "my-router", Edition: aruba.RouterEditionAdvanced, Tags: []string{"a=b"}, Wait: true}
	var err error
	out := captureStdout(func() { err = NetworkRouterCreate(waitCtx(t), srv.Client(), args) })
	checkErr(t, err, false, "")
	wantOut(t, out, "rt-001")
	rec.assertV2(t)
	body := rec.last(t)
	wantJSON(t, body, "my-router", "metadata", "name")
	wantJSON(t, body, "Advanced", "properties", "edition")
	wantJSON(t, body, []string{"a=b"}, "metadata", "tags")
}

func TestNetworkRouterCreate_APIError(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnPost(netV2Path("vpcs", "vpc-001", "routers"), errorResponse(409, "Conflict", "VPC already has a router"))
	err := NetworkRouterCreate(context.Background(), srv.Client(), NetworkRouterCreateArgs{ProjectID: "proj-123", VPCID: "vpc-001", Name: "my-router", Edition: "Basic"})
	checkErr(t, err, true, "already has a router")
}

func TestNetworkRouterGetUpdateDeleteList(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	path := netV2Path("vpcs", "vpc-001", "routers", "rt-001")
	srv.OnGet(path, rec.handler(200, routerV2Item("rt-001", "Active")))
	srv.OnPut(path, rec.handler(200, routerV2Item("rt-001", "Active")))
	srv.OnDelete(path, rec.handler(204, nil))
	srv.OnGet(netV2Path("vpcs", "vpc-001", "routers"), rec.handler(200, netV2List(routerV2Item("rt-001", "Active"))))

	var err error
	out := captureStdout(func() {
		err = NetworkRouterGet(context.Background(), srv.Client(), NetworkRouterGetArgs{ProjectID: "proj-123", VPCID: "vpc-001", RouterID: "rt-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "Router Details", "rt-001", "Basic", "sub-001", "igw-001")

	captureStdout(func() {
		err = NetworkRouterUpdate(context.Background(), srv.Client(), NetworkRouterUpdateArgs{
			ProjectID: "proj-123", VPCID: "vpc-001", RouterID: "rt-001", Tags: []string{"k=v"}, TagsChanged: true,
		})
	})
	checkErr(t, err, false, "")
	body := rec.last(t)
	wantJSON(t, body, "my-router", "metadata", "name")
	wantJSON(t, body, []string{"k=v"}, "metadata", "tags")
	wantJSON(t, body, "Basic", "properties", "edition")

	captureStdout(func() {
		err = NetworkRouterDelete(context.Background(), srv.Client(), NetworkRouterDeleteArgs{ProjectID: "proj-123", VPCID: "vpc-001", RouterID: "rt-001"})
	})
	checkErr(t, err, false, "")

	out = captureStdout(func() {
		err = NetworkRouterList(context.Background(), srv.Client(), NetworkRouterListArgs{ProjectID: "proj-123", VPCID: "vpc-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "rt-001", "EDITION", "Basic")
	rec.assertV2(t)
}

func TestNetworkRouterUpdate_WaitFailure(t *testing.T) {
	srv := newArubaTestServer(t)
	path := netV2Path("vpcs", "vpc-001", "routers", "rt-001")
	srv.OnGet(path, jsonResponse(200, routerV2Item("rt-001", "Failed")))
	srv.OnPut(path, jsonResponse(200, routerV2Item("rt-001", "Updating")))
	var err error
	captureStdout(func() {
		err = NetworkRouterUpdate(waitCtx(t), srv.Client(), NetworkRouterUpdateArgs{ProjectID: "proj-123", VPCID: "vpc-001", RouterID: "rt-001", TagsChanged: true, Wait: true})
	})
	checkErr(t, err, true, "")
}

func TestRouterCmd(t *testing.T) {
	path := netV2Path("vpcs", "vpc-001", "routers", "rt-001")
	tests := []struct {
		name        string
		args        []string
		setupSrv    func(*arubaTestServer, *netV2Recorder)
		wantErr     bool
		errContains string
		check       func(*testing.T, *netV2Recorder, string)
	}{
		{
			name: "create default edition",
			args: []string{"network", "router", "create", "vpc-001", "--project-id", "proj-123", "--name", "my-router"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnPost(netV2Path("vpcs", "vpc-001", "routers"), rec.handler(200, routerV2Item("rt-001", "InCreation")))
			},
			check: func(t *testing.T, rec *netV2Recorder, out string) {
				wantOut(t, out, "rt-001")
				wantJSON(t, rec.last(t), "Basic", "properties", "edition")
			},
		},
		{
			name:        "create invalid edition",
			args:        []string{"network", "router", "create", "vpc-001", "--project-id", "proj-123", "--name", "my-router", "--edition", "Gold"},
			wantErr:     true,
			errContains: "--edition",
		},
		{
			name:    "create without vpc",
			args:    []string{"network", "router", "create", "--project-id", "proj-123", "--name", "my-router"},
			wantErr: true,
		},
		{
			name: "get yaml",
			args: []string{"network", "router", "get", "vpc-001", "rt-001", "--project-id", "proj-123", "--output", "yaml"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(path, rec.handler(200, routerV2Item("rt-001", "Active")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "rt-001", "edition") },
		},
		{
			name: "update tags",
			args: []string{"network", "router", "update", "vpc-001", "rt-001", "--project-id", "proj-123", "--tags", "x=y"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(path, jsonResponse(200, routerV2Item("rt-001", "Active")))
				srv.OnPut(path, rec.handler(200, routerV2Item("rt-001", "Active")))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				wantJSON(t, rec.last(t), []string{"x=y"}, "metadata", "tags")
			},
		},
		{
			name:        "update rejects --name",
			args:        []string{"network", "router", "update", "vpc-001", "rt-001", "--project-id", "proj-123", "--name", "renamed"},
			wantErr:     true,
			errContains: "unknown flag",
		},
		{
			name: "delete --yes",
			args: []string{"network", "router", "delete", "vpc-001", "rt-001", "--project-id", "proj-123", "--yes"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnDelete(path, rec.handler(204, nil))
			},
		},
		{
			name: "delete --dry-run",
			args: []string{"network", "router", "delete", "vpc-001", "rt-001", "--project-id", "proj-123", "--yes", "--dry-run"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(path, rec.handler(200, routerV2Item("rt-001", "Active")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "rt-001") },
		},
		{
			name: "list empty",
			args: []string{"network", "router", "list", "vpc-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcs", "vpc-001", "routers"), rec.handler(200, netV2List()))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "No routers found") },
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
