package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
)

var testIGWURI = netV2Path("vpcs", "vpc-001", "routers", "rt-001", "internetGateways", "igw-001")

func elasticIPV2Item(id, state string, associated bool) map[string]any {
	props := map[string]any{
		"internetGateway": map[string]any{"uri": testIGWURI},
		"address":         "203.0.113.5",
		"billingPlan":     map[string]any{"billingPeriod": "Hour"},
	}
	if associated {
		props["association"] = map[string]any{"interface": map[string]any{"uri": netV2Path("networkInterfaces", "nic-001")}}
	}
	return netV2Item(id, "my-eip", state, props)
}

func validNetworkElasticIPCreateArgs() NetworkElasticIPCreateArgs {
	return NetworkElasticIPCreateArgs{
		ProjectID: "proj-123", Name: "my-eip", VPCID: "vpc-001", RouterID: "rt-001", InternetGatewayID: "igw-001",
		BillingPeriod: aruba.BillingPeriodHour,
	}
}

func TestNetworkElasticIPArgs_Validate(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(*NetworkElasticIPCreateArgs)
		errContains string
	}{
		{name: "valid"},
		{name: "with interface", mutate: func(a *NetworkElasticIPCreateArgs) { a.NetworkInterfaceID = "nic-001" }},
		{name: "missing vpc", mutate: func(a *NetworkElasticIPCreateArgs) { a.VPCID = "" }, errContains: "--vpc-id"},
		{name: "missing router", mutate: func(a *NetworkElasticIPCreateArgs) { a.RouterID = "" }, errContains: "--router-id"},
		{name: "missing gateway", mutate: func(a *NetworkElasticIPCreateArgs) { a.InternetGatewayID = "" }, errContains: "--internet-gateway-id"},
		{name: "bad billing", mutate: func(a *NetworkElasticIPCreateArgs) { a.BillingPeriod = "Week" }, errContains: "--billing-period"},
		{name: "bad region", mutate: func(a *NetworkElasticIPCreateArgs) { a.Region = "nowhere" }, errContains: "--region"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args := validNetworkElasticIPCreateArgs()
			if tc.mutate != nil {
				tc.mutate(&args)
			}
			checkErr(t, args.Validate(), tc.errContains != "", tc.errContains)
		})
	}
	checkErr(t, (&NetworkElasticIPGetArgs{}).Validate(), true, "elastic IP ID is required")
	checkErr(t, (&NetworkElasticIPDeleteArgs{}).Validate(), true, "elastic IP ID is required")
	checkErr(t, (&NetworkElasticIPListArgs{}).Validate(), true, "project ID is required")
	checkErr(t, (&NetworkElasticIPUpdateArgs{ID: "e"}).Validate(), true, "at least one of")
	checkErr(t, (&NetworkElasticIPUpdateArgs{ID: "e", NetworkInterfaceID: "n", Disassociate: true}).Validate(), true, "mutually exclusive")
	checkErr(t, (&NetworkElasticIPUpdateArgs{ID: "e", Disassociate: true}).Validate(), false, "")
}

func TestNetworkElasticIPCreate_Body(t *testing.T) {
	t.Run("without association", func(t *testing.T) {
		srv := newArubaTestServer(t)
		rec := &netV2Recorder{}
		srv.OnPost(netV2Path("elasticIps"), rec.handler(200, elasticIPV2Item("eip-001", "InCreation", false)))
		var err error
		out := captureStdout(func() {
			err = NetworkElasticIPCreate(context.Background(), srv.Client(), validNetworkElasticIPCreateArgs())
		})
		checkErr(t, err, false, "")
		wantOut(t, out, "eip-001", "203.0.113.5")
		rec.assertV2(t)
		body := rec.last(t)
		wantJSON(t, body, testIGWURI, "properties", "internetGateway", "uri")
		wantJSON(t, body, "Hour", "properties", "billingPlan", "billingPeriod")
		if hasJSONKey(body, "properties", "association") {
			t.Error("association must be omitted when --network-interface-id is not set")
		}
	})
	t.Run("with association", func(t *testing.T) {
		srv := newArubaTestServer(t)
		rec := &netV2Recorder{}
		srv.OnPost(netV2Path("elasticIps"), rec.handler(200, elasticIPV2Item("eip-001", "InCreation", true)))
		args := validNetworkElasticIPCreateArgs()
		args.NetworkInterfaceID = "nic-001"
		var err error
		captureStdout(func() { err = NetworkElasticIPCreate(context.Background(), srv.Client(), args) })
		checkErr(t, err, false, "")
		wantJSON(t, rec.last(t), netV2Path("networkInterfaces", "nic-001"), "properties", "association", "interface", "uri")
	})
	t.Run("wait and api error", func(t *testing.T) {
		srv := newArubaTestServer(t)
		srv.OnPost(netV2Path("elasticIps"), jsonResponse(200, elasticIPV2Item("eip-001", "InCreation", false)))
		srv.OnGet(netV2Path("elasticIps", "eip-001"), jsonResponse(200, elasticIPV2Item("eip-001", "Active", false)))
		args := validNetworkElasticIPCreateArgs()
		args.Wait = true
		var err error
		captureStdout(func() { err = NetworkElasticIPCreate(waitCtx(t), srv.Client(), args) })
		checkErr(t, err, false, "")

		srv2 := newArubaTestServer(t)
		srv2.OnPost(netV2Path("elasticIps"), errorResponse(400, "Bad Request", "gateway not active"))
		checkErr(t, NetworkElasticIPCreate(context.Background(), srv2.Client(), validNetworkElasticIPCreateArgs()), true, "gateway not active")
	})
}

// TestNetworkElasticIPUpdate_Association pins the association semantics of
// the update: an omitted association keeps it, --disassociate sends an
// explicit null, --network-interface-id sets the new interface.
func TestNetworkElasticIPUpdate_Association(t *testing.T) {
	tests := []struct {
		name  string
		args  NetworkElasticIPUpdateArgs
		check func(*testing.T, map[string]any, string)
	}{
		{
			name: "tags-only update never disassociates",
			args: NetworkElasticIPUpdateArgs{Tags: []string{"k=v"}, TagsChanged: true},
			check: func(t *testing.T, body map[string]any, raw string) {
				wantJSON(t, body, []string{"k=v"}, "metadata", "tags")
				wantJSON(t, body, "my-eip", "metadata", "name")
				if strings.Contains(raw, `"association":null`) {
					t.Errorf("tags-only update must not send association:null: %s", raw)
				}
				// The full PUT body carries the current association unchanged.
				wantJSON(t, body, netV2Path("networkInterfaces", "nic-001"), "properties", "association", "interface", "uri")
				wantJSON(t, body, testIGWURI, "properties", "internetGateway", "uri")
			},
		},
		{
			name: "--disassociate sends association null",
			args: NetworkElasticIPUpdateArgs{Disassociate: true},
			check: func(t *testing.T, body map[string]any, raw string) {
				if !hasJSONKey(body, "properties", "association") || jsonPath(body, "properties", "association") != nil {
					t.Errorf("expected association:null, got %s", raw)
				}
			},
		},
		{
			name: "--network-interface-id associates",
			args: NetworkElasticIPUpdateArgs{NetworkInterfaceID: "nic-002"},
			check: func(t *testing.T, body map[string]any, _ string) {
				wantJSON(t, body, netV2Path("networkInterfaces", "nic-002"), "properties", "association", "interface", "uri")
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newArubaTestServer(t)
			rec := &netV2Recorder{}
			srv.OnGet(netV2Path("elasticIps", "eip-001"), jsonResponse(200, elasticIPV2Item("eip-001", "Active", true)))
			srv.OnPut(netV2Path("elasticIps", "eip-001"), rec.handler(200, elasticIPV2Item("eip-001", "Active", true)))
			args := tc.args
			args.ProjectID, args.ID = "proj-123", "eip-001"
			var err error
			captureStdout(func() { err = NetworkElasticIPUpdate(context.Background(), srv.Client(), args) })
			checkErr(t, err, false, "")
			rec.assertV2(t)
			tc.check(t, rec.last(t), rec.lastRaw(t))
		})
	}
}

func TestNetworkElasticIPUpdate_StateChecks(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnGet(netV2Path("elasticIps", "eip-001"), jsonResponse(200, elasticIPV2Item("eip-001", "InCreation", false)))
	checkErr(t, NetworkElasticIPUpdate(context.Background(), srv.Client(), NetworkElasticIPUpdateArgs{ProjectID: "proj-123", ID: "eip-001", TagsChanged: true}), true, "InCreation")

	srv2 := newArubaTestServer(t)
	srv2.OnGet(netV2Path("elasticIps", "eip-001"), jsonResponse(200, elasticIPV2Item("eip-001", "Failed", false)))
	srv2.OnPut(netV2Path("elasticIps", "eip-001"), jsonResponse(200, elasticIPV2Item("eip-001", "Updating", false)))
	var err error
	captureStdout(func() {
		err = NetworkElasticIPUpdate(waitCtx(t), srv2.Client(), NetworkElasticIPUpdateArgs{ProjectID: "proj-123", ID: "eip-001", TagsChanged: true, Wait: true})
	})
	checkErr(t, err, true, "")
}

func TestNetworkElasticIPGetDeleteList(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnGet(netV2Path("elasticIps", "eip-001"), rec.handler(200, elasticIPV2Item("eip-001", "Active", true)))
	srv.OnDelete(netV2Path("elasticIps", "eip-001"), rec.handler(204, nil))
	srv.OnGet(netV2Path("elasticIps"), rec.handler(200, netV2List(elasticIPV2Item("eip-001", "Active", true))))

	var err error
	out := captureStdout(func() {
		err = NetworkElasticIPGet(context.Background(), srv.Client(), NetworkElasticIPGetArgs{ProjectID: "proj-123", ID: "eip-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "Elastic IP Details", "203.0.113.5", "igw-001", "nic-001", "Hour")

	captureStdout(func() {
		err = NetworkElasticIPDelete(context.Background(), srv.Client(), NetworkElasticIPDeleteArgs{ProjectID: "proj-123", ID: "eip-001"})
	})
	checkErr(t, err, false, "")

	out = captureStdout(func() {
		err = NetworkElasticIPList(context.Background(), srv.Client(), NetworkElasticIPListArgs{ProjectID: "proj-123"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "eip-001", "203.0.113.5", "nic-001")
	rec.assertV2(t)
}

func TestElasticIPCmd(t *testing.T) {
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
			args: []string{"network", "elasticip", "create", "--project-id", "proj-123", "--name", "my-eip",
				"--vpc-id", "vpc-001", "--router-id", "rt-001", "--internet-gateway-id", "igw-001", "--network-interface-id", "nic-001"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnPost(netV2Path("elasticIps"), rec.handler(200, elasticIPV2Item("eip-001", "InCreation", true)))
			},
			check: func(t *testing.T, rec *netV2Recorder, out string) {
				wantOut(t, out, "eip-001")
				wantJSON(t, rec.last(t), testIGWURI, "properties", "internetGateway", "uri")
			},
		},
		{
			name:        "create requires gateway",
			args:        []string{"network", "elasticip", "create", "--project-id", "proj-123", "--name", "my-eip", "--vpc-id", "vpc-001", "--router-id", "rt-001"},
			wantErr:     true,
			errContains: "internet-gateway-id",
		},
		{
			name: "update tags keeps association",
			args: []string{"network", "elasticip", "update", "eip-001", "--project-id", "proj-123", "--tags", "k=v"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("elasticIps", "eip-001"), jsonResponse(200, elasticIPV2Item("eip-001", "Active", true)))
				srv.OnPut(netV2Path("elasticIps", "eip-001"), rec.handler(200, elasticIPV2Item("eip-001", "Active", true)))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				if strings.Contains(rec.lastRaw(t), `"association":null`) {
					t.Errorf("tags-only update must not disassociate: %s", rec.lastRaw(t))
				}
			},
		},
		{
			name: "update --disassociate",
			args: []string{"network", "elasticip", "update", "eip-001", "--project-id", "proj-123", "--disassociate"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("elasticIps", "eip-001"), jsonResponse(200, elasticIPV2Item("eip-001", "Active", true)))
				srv.OnPut(netV2Path("elasticIps", "eip-001"), rec.handler(200, elasticIPV2Item("eip-001", "Active", false)))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				if !strings.Contains(rec.lastRaw(t), `"association":null`) {
					t.Errorf("--disassociate must send association:null: %s", rec.lastRaw(t))
				}
			},
		},
		{
			name:        "update rejects --name",
			args:        []string{"network", "elasticip", "update", "eip-001", "--project-id", "proj-123", "--name", "renamed"},
			wantErr:     true,
			errContains: "unknown flag",
		},
		{
			name:        "update exclusive flags",
			args:        []string{"network", "elasticip", "update", "eip-001", "--project-id", "proj-123", "--disassociate", "--network-interface-id", "nic-1"},
			wantErr:     true,
			errContains: "mutually exclusive",
		},
		{
			name: "get json",
			args: []string{"network", "elasticip", "get", "eip-001", "--project-id", "proj-123", "-o", "json"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("elasticIps", "eip-001"), rec.handler(200, elasticIPV2Item("eip-001", "Active", false)))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, `"address"`) },
		},
		{
			name: "delete --yes",
			args: []string{"network", "elasticip", "delete", "eip-001", "--project-id", "proj-123", "--yes"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnDelete(netV2Path("elasticIps", "eip-001"), rec.handler(204, nil))
			},
		},
		{
			name: "delete --dry-run",
			args: []string{"network", "elasticip", "delete", "eip-001", "--project-id", "proj-123", "--yes", "--dry-run"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("elasticIps", "eip-001"), rec.handler(200, elasticIPV2Item("eip-001", "Active", false)))
			},
		},
		{
			name: "list empty",
			args: []string{"network", "elasticip", "list", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("elasticIps"), rec.handler(200, netV2List()))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "No Elastic IPs found") },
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
