package cmd

import (
	"context"
	"testing"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
)

func internetGatewayV2Item(id, state string) map[string]any {
	return netV2Item(id, "my-igw", state, map[string]any{
		"externalNetwork": map[string]any{"kind": "Platform"},
		"billingPlan":     map[string]any{"billingPeriod": "Hour"},
	})
}

var igwBase = []string{"vpcs", "vpc-001", "routers", "rt-001", "internetGateways"}

func igwPath(extra ...string) string {
	return netV2Path(append(append([]string{}, igwBase...), extra...)...)
}

func validNetworkInternetGatewayCreateArgs() NetworkInternetGatewayCreateArgs {
	return NetworkInternetGatewayCreateArgs{
		ProjectID: "proj-123", VPCID: "vpc-001", RouterID: "rt-001", Name: "my-igw",
		ExternalNetworkKind: aruba.ExternalNetworkKindPlatform, BillingPeriod: aruba.BillingPeriodHour,
	}
}

func TestNetworkInternetGatewayCreateArgs_Validate(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(*NetworkInternetGatewayCreateArgs)
		errContains string
	}{
		{name: "valid"},
		{name: "dedicated", mutate: func(a *NetworkInternetGatewayCreateArgs) {
			a.ExternalNetworkKind, a.ExternalNetworkURI, a.ExternalNetworkIP = "Dedicated", "/dedicated/net-1", "203.0.113.10"
		}},
		{name: "missing router", mutate: func(a *NetworkInternetGatewayCreateArgs) { a.RouterID = "" }, errContains: "router ID is required"},
		{name: "bad kind", mutate: func(a *NetworkInternetGatewayCreateArgs) { a.ExternalNetworkKind = "Shared" }, errContains: "--external-network-kind"},
		{name: "dedicated without uri", mutate: func(a *NetworkInternetGatewayCreateArgs) { a.ExternalNetworkKind = "Dedicated" }, errContains: "requires --external-network-uri"},
		{name: "uri with platform", mutate: func(a *NetworkInternetGatewayCreateArgs) { a.ExternalNetworkURI = "/x" }, errContains: "require --external-network-kind Dedicated"},
		{name: "bad billing", mutate: func(a *NetworkInternetGatewayCreateArgs) { a.BillingPeriod = "Week" }, errContains: "--billing-period"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args := validNetworkInternetGatewayCreateArgs()
			if tc.mutate != nil {
				tc.mutate(&args)
			}
			checkErr(t, args.Validate(), tc.errContains != "", tc.errContains)
		})
	}
	checkErr(t, (&NetworkInternetGatewayGetArgs{VPCID: "v", RouterID: "r"}).Validate(), true, "internet gateway ID is required")
	checkErr(t, (&NetworkInternetGatewayDeleteArgs{VPCID: "v"}).Validate(), true, "router ID is required")
	checkErr(t, (&NetworkInternetGatewayListArgs{VPCID: "v", RouterID: "r"}).Validate(), true, "project ID is required")
	checkErr(t, (&NetworkInternetGatewayUpdateArgs{VPCID: "v", RouterID: "r", GatewayID: "g"}).Validate(), true, "--tags is required")
	checkErr(t, (&NetworkInternetGatewayUpdateArgs{VPCID: "v", RouterID: "r", GatewayID: "g", TagsChanged: true}).Validate(), false, "")
}

func TestNetworkInternetGatewayCreate_Body(t *testing.T) {
	t.Run("platform", func(t *testing.T) {
		srv := newArubaTestServer(t)
		rec := &netV2Recorder{}
		srv.OnPost(igwPath(), rec.handler(200, internetGatewayV2Item("igw-001", "InCreation")))
		var err error
		out := captureStdout(func() {
			err = NetworkInternetGatewayCreate(context.Background(), srv.Client(), validNetworkInternetGatewayCreateArgs())
		})
		checkErr(t, err, false, "")
		wantOut(t, out, "igw-001")
		rec.assertV2(t)
		body := rec.last(t)
		wantJSON(t, body, "Platform", "properties", "externalNetwork", "kind")
		wantJSON(t, body, "Hour", "properties", "billingPlan", "billingPeriod")
	})
	t.Run("dedicated", func(t *testing.T) {
		srv := newArubaTestServer(t)
		rec := &netV2Recorder{}
		srv.OnPost(igwPath(), rec.handler(200, internetGatewayV2Item("igw-001", "InCreation")))
		args := validNetworkInternetGatewayCreateArgs()
		args.ExternalNetworkKind, args.ExternalNetworkURI, args.ExternalNetworkIP = "Dedicated", "/dedicated/net-1", "203.0.113.10"
		var err error
		captureStdout(func() { err = NetworkInternetGatewayCreate(context.Background(), srv.Client(), args) })
		checkErr(t, err, false, "")
		body := rec.last(t)
		wantJSON(t, body, "Dedicated", "properties", "externalNetwork", "kind")
		wantJSON(t, body, "/dedicated/net-1", "properties", "externalNetwork", "uri")
		wantJSON(t, body, "203.0.113.10", "properties", "externalNetwork", "ip")
	})
	t.Run("wait", func(t *testing.T) {
		srv := newArubaTestServer(t)
		srv.OnPost(igwPath(), jsonResponse(200, internetGatewayV2Item("igw-001", "InCreation")))
		srv.OnGet(igwPath("igw-001"), jsonResponse(200, internetGatewayV2Item("igw-001", "Active")))
		args := validNetworkInternetGatewayCreateArgs()
		args.Wait = true
		var err error
		captureStdout(func() { err = NetworkInternetGatewayCreate(waitCtx(t), srv.Client(), args) })
		checkErr(t, err, false, "")
	})
	t.Run("api error", func(t *testing.T) {
		srv := newArubaTestServer(t)
		srv.OnPost(igwPath(), errorResponse(409, "Conflict", "router already has a gateway"))
		checkErr(t, NetworkInternetGatewayCreate(context.Background(), srv.Client(), validNetworkInternetGatewayCreateArgs()), true, "already has a gateway")
	})
}

func TestNetworkInternetGatewayGetUpdateDeleteList(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnGet(igwPath("igw-001"), rec.handler(200, internetGatewayV2Item("igw-001", "Active")))
	srv.OnPut(igwPath("igw-001"), rec.handler(200, internetGatewayV2Item("igw-001", "Active")))
	srv.OnDelete(igwPath("igw-001"), rec.handler(204, nil))
	srv.OnGet(igwPath(), rec.handler(200, netV2List(internetGatewayV2Item("igw-001", "Active"))))

	var err error
	out := captureStdout(func() {
		err = NetworkInternetGatewayGet(context.Background(), srv.Client(), NetworkInternetGatewayGetArgs{ProjectID: "proj-123", VPCID: "vpc-001", RouterID: "rt-001", GatewayID: "igw-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "igw-001", "Platform", "Hour")

	captureStdout(func() {
		err = NetworkInternetGatewayUpdate(context.Background(), srv.Client(), NetworkInternetGatewayUpdateArgs{
			ProjectID: "proj-123", VPCID: "vpc-001", RouterID: "rt-001", GatewayID: "igw-001", Tags: []string{"k=v"}, TagsChanged: true,
		})
	})
	checkErr(t, err, false, "")
	body := rec.last(t)
	wantJSON(t, body, []string{"k=v"}, "metadata", "tags")
	wantJSON(t, body, "my-igw", "metadata", "name")
	wantJSON(t, body, "Platform", "properties", "externalNetwork", "kind")

	captureStdout(func() {
		err = NetworkInternetGatewayDelete(context.Background(), srv.Client(), NetworkInternetGatewayDeleteArgs{ProjectID: "proj-123", VPCID: "vpc-001", RouterID: "rt-001", GatewayID: "igw-001"})
	})
	checkErr(t, err, false, "")

	out = captureStdout(func() {
		err = NetworkInternetGatewayList(context.Background(), srv.Client(), NetworkInternetGatewayListArgs{ProjectID: "proj-123", VPCID: "vpc-001", RouterID: "rt-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "igw-001")
	rec.assertV2(t)
}

func TestInternetGatewayCmd(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		setupSrv    func(*arubaTestServer, *netV2Recorder)
		wantErr     bool
		errContains string
		check       func(*testing.T, *netV2Recorder, string)
	}{
		{
			name: "create",
			args: []string{"network", "internetgateway", "create", "vpc-001", "rt-001", "--project-id", "proj-123", "--name", "my-igw", "--billing-period", "Month"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnPost(igwPath(), rec.handler(200, internetGatewayV2Item("igw-001", "InCreation")))
			},
			check: func(t *testing.T, rec *netV2Recorder, out string) {
				wantOut(t, out, "igw-001")
				wantJSON(t, rec.last(t), "Month", "properties", "billingPlan", "billingPeriod")
			},
		},
		{
			name:    "create needs router arg",
			args:    []string{"network", "internetgateway", "create", "vpc-001", "--project-id", "proj-123", "--name", "my-igw"},
			wantErr: true,
		},
		{
			name: "get",
			args: []string{"network", "internetgateway", "get", "vpc-001", "rt-001", "igw-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(igwPath("igw-001"), rec.handler(200, internetGatewayV2Item("igw-001", "Active")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) {
				wantOut(t, out, "Internet Gateway Details", "igw-001")
			},
		},
		{
			name:        "update rejects --name",
			args:        []string{"network", "internetgateway", "update", "vpc-001", "rt-001", "igw-001", "--project-id", "proj-123", "--name", "renamed"},
			wantErr:     true,
			errContains: "unknown flag",
		},
		{
			name: "update tags",
			args: []string{"network", "internetgateway", "update", "vpc-001", "rt-001", "igw-001", "--project-id", "proj-123", "--tags", "x=y"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(igwPath("igw-001"), jsonResponse(200, internetGatewayV2Item("igw-001", "Active")))
				srv.OnPut(igwPath("igw-001"), rec.handler(200, internetGatewayV2Item("igw-001", "Active")))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				wantJSON(t, rec.last(t), []string{"x=y"}, "metadata", "tags")
				wantJSON(t, rec.last(t), "my-igw", "metadata", "name")
			},
		},
		{
			name: "delete --dry-run",
			args: []string{"network", "internetgateway", "delete", "vpc-001", "rt-001", "igw-001", "--project-id", "proj-123", "--yes", "--dry-run"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(igwPath("igw-001"), rec.handler(200, internetGatewayV2Item("igw-001", "Active")))
			},
		},
		{
			name: "delete --yes",
			args: []string{"network", "internetgateway", "delete", "vpc-001", "rt-001", "igw-001", "--project-id", "proj-123", "--yes"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnDelete(igwPath("igw-001"), rec.handler(204, nil))
			},
		},
		{
			name: "list empty",
			args: []string{"network", "internetgateway", "list", "vpc-001", "rt-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(igwPath(), rec.handler(200, netV2List()))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "No Internet Gateways found") },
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
