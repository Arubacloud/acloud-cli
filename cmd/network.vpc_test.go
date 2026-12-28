package cmd

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
)

func vpcV2Item(id, state string) map[string]any {
	return netV2Item(id, "my-vpc", state, map[string]any{
		"addressSpace": map[string]any{"ipv4": map[string]any{
			"cidr":               "10.0.0.0/16",
			"subnetPrefixLength": map[string]any{"min": 20, "max": 28, "default": 24},
		}},
		"billingPlan": map[string]any{"billingPeriod": "Hour"},
		"router":      map[string]any{"uri": netV2Path("vpcs", id, "routers", "rt-001")},
	})
}

// ─── Layer 1: Validate ───────────────────────────────────────────────────────

func validNetworkVPCCreateArgs() NetworkVPCCreateArgs {
	return NetworkVPCCreateArgs{
		ProjectID:     "proj-123",
		Name:          "my-vpc",
		CIDR:          "10.0.0.0/16",
		BillingPeriod: aruba.BillingPeriodHour,
	}
}

func TestNetworkVPCCreateArgs_Validate(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(*NetworkVPCCreateArgs)
		errContains string
	}{
		{name: "valid"},
		{name: "valid with region and prefix", mutate: func(a *NetworkVPCCreateArgs) {
			a.Region = aruba.RegionITBGBergamo
			a.SubnetPrefixMin, a.SubnetPrefixMax, a.SubnetPrefixDefault = 20, 28, 24
		}},
		{name: "short name", mutate: func(a *NetworkVPCCreateArgs) { a.Name = "ab" }, errContains: "--name"},
		{name: "missing cidr", mutate: func(a *NetworkVPCCreateArgs) { a.CIDR = "" }, errContains: "--cidr"},
		{name: "bad region", mutate: func(a *NetworkVPCCreateArgs) { a.Region = "nowhere" }, errContains: "--region"},
		{name: "bad billing period", mutate: func(a *NetworkVPCCreateArgs) { a.BillingPeriod = "Decade" }, errContains: "--billing-period"},
		{name: "partial prefix", mutate: func(a *NetworkVPCCreateArgs) { a.SubnetPrefixMin = 20 }, errContains: "set together"},
		{name: "prefix out of range", mutate: func(a *NetworkVPCCreateArgs) {
			a.SubnetPrefixMin, a.SubnetPrefixMax, a.SubnetPrefixDefault = 20, 33, 24
		}, errContains: "between 1 and 32"},
		{name: "prefix order", mutate: func(a *NetworkVPCCreateArgs) {
			a.SubnetPrefixMin, a.SubnetPrefixMax, a.SubnetPrefixDefault = 24, 20, 22
		}, errContains: "min <= default <= max"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args := validNetworkVPCCreateArgs()
			if tc.mutate != nil {
				tc.mutate(&args)
			}
			checkErr(t, args.Validate(), tc.errContains != "", tc.errContains)
		})
	}
}

func TestNetworkVPCOtherArgs_Validate(t *testing.T) {
	checkErr(t, (&NetworkVPCGetArgs{}).Validate(), true, "VPC ID is required")
	checkErr(t, (&NetworkVPCGetArgs{ID: "vpc-001"}).Validate(), false, "")
	checkErr(t, (&NetworkVPCDeleteArgs{}).Validate(), true, "VPC ID is required")
	checkErr(t, (&NetworkVPCListArgs{}).Validate(), true, "project ID is required")
	checkErr(t, (&NetworkVPCUpdateArgs{ID: "vpc-001"}).Validate(), true, "--tags is required")
	checkErr(t, (&NetworkVPCUpdateArgs{ID: "vpc-001", TagsChanged: true}).Validate(), false, "")
}

// ─── Layer 2: operations ─────────────────────────────────────────────────────

func TestNetworkVPCCreate_Body(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnPost(netV2Path("vpcs"), rec.handler(200, vpcV2Item("vpc-001", "InCreation")))

	args := validNetworkVPCCreateArgs()
	args.Region = aruba.RegionITBGBergamo
	args.SubnetPrefixMin, args.SubnetPrefixMax, args.SubnetPrefixDefault = 20, 28, 24
	args.Tags = []string{"env=dev"}
	var err error
	out := captureStdout(func() { err = NetworkVPCCreate(context.Background(), srv.Client(), args) })
	checkErr(t, err, false, "")
	wantOut(t, out, "vpc-001", "10.0.0.0/16")

	rec.assertV2(t)
	body := rec.last(t)
	wantJSON(t, body, "my-vpc", "metadata", "name")
	wantJSON(t, body, "ITBG-Bergamo", "metadata", "location", "value")
	wantJSON(t, body, []string{"env=dev"}, "metadata", "tags")
	wantJSON(t, body, "10.0.0.0/16", "properties", "addressSpace", "ipv4", "cidr")
	wantJSON(t, body, map[string]int{"min": 20, "max": 28, "default": 24}, "properties", "addressSpace", "ipv4", "subnetPrefixLength")
	wantJSON(t, body, "Hour", "properties", "billingPlan", "billingPeriod")
}

func TestNetworkVPCCreate_WithoutRegionOmitsLocation(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnPost(netV2Path("vpcs"), rec.handler(200, vpcV2Item("vpc-001", "InCreation")))
	var err error
	captureStdout(func() { err = NetworkVPCCreate(context.Background(), srv.Client(), validNetworkVPCCreateArgs()) })
	checkErr(t, err, false, "")
	if v := jsonPath(rec.last(t), "metadata", "location", "value"); v != nil && v != "" {
		t.Errorf("location must not be sent without --region, got %v", v)
	}
	if hasJSONKey(rec.last(t), "properties", "addressSpace", "ipv4", "subnetPrefixLength") {
		t.Error("subnetPrefixLength must be omitted when not set")
	}
}

func TestNetworkVPCCreate_Wait(t *testing.T) {
	for _, tc := range []struct {
		state   string
		wantErr bool
	}{{"Active", false}, {"Failed", true}} {
		t.Run(tc.state, func(t *testing.T) {
			srv := newArubaTestServer(t)
			srv.OnPost(netV2Path("vpcs"), jsonResponse(200, vpcV2Item("vpc-w", "InCreation")))
			srv.OnGet(netV2Path("vpcs", "vpc-w"), jsonResponse(200, vpcV2Item("vpc-w", tc.state)))
			args := validNetworkVPCCreateArgs()
			args.Wait = true
			var err error
			captureStdout(func() { err = NetworkVPCCreate(waitCtx(t), srv.Client(), args) })
			checkErr(t, err, tc.wantErr, "")
		})
	}
}

func TestNetworkVPCCreate_APIError(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnPost(netV2Path("vpcs"), errorResponse(400, "Bad Request", "cidr overlaps"))
	var err error
	captureStdout(func() { err = NetworkVPCCreate(context.Background(), srv.Client(), validNetworkVPCCreateArgs()) })
	checkErr(t, err, true, "cidr overlaps")
}

func TestNetworkVPCGet(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnGet(netV2Path("vpcs", "vpc-001"), rec.handler(200, vpcV2Item("vpc-001", "Active")))
	var err error
	out := captureStdout(func() {
		err = NetworkVPCGet(context.Background(), srv.Client(), NetworkVPCGetArgs{ProjectID: "proj-123", ID: "vpc-001"})
	})
	checkErr(t, err, false, "")
	rec.assertV2(t)
	wantOut(t, out, "vpc-001", "my-vpc", "10.0.0.0/16", "min 20, max 28, default 24", "Hour", "rt-001", "Active", "env=test")
}

func TestNetworkVPCGet_NotFound(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnGet(netV2Path("vpcs", "nope"), errorResponse(404, "Not Found", "VPC not found"))
	err := NetworkVPCGet(context.Background(), srv.Client(), NetworkVPCGetArgs{ProjectID: "proj-123", ID: "nope"})
	checkErr(t, err, true, "getting VPC details")
}

func TestNetworkVPCUpdate_ReplacesOnlyTags(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnGet(netV2Path("vpcs", "vpc-001"), jsonResponse(200, vpcV2Item("vpc-001", "Active")))
	srv.OnPut(netV2Path("vpcs", "vpc-001"), rec.handler(200, vpcV2Item("vpc-001", "Active")))

	var err error
	captureStdout(func() {
		err = NetworkVPCUpdate(context.Background(), srv.Client(), NetworkVPCUpdateArgs{
			ProjectID: "proj-123", ID: "vpc-001", Tags: []string{"env=prod"}, TagsChanged: true,
		})
	})
	checkErr(t, err, false, "")
	rec.assertV2(t)
	body := rec.last(t)
	wantJSON(t, body, []string{"env=prod"}, "metadata", "tags")
	wantJSON(t, body, "my-vpc", "metadata", "name")
	wantJSON(t, body, "10.0.0.0/16", "properties", "addressSpace", "ipv4", "cidr")
}

func TestNetworkVPCUpdate_InCreationRejected(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnGet(netV2Path("vpcs", "vpc-001"), jsonResponse(200, vpcV2Item("vpc-001", "InCreation")))
	err := NetworkVPCUpdate(context.Background(), srv.Client(), NetworkVPCUpdateArgs{
		ProjectID: "proj-123", ID: "vpc-001", TagsChanged: true,
	})
	checkErr(t, err, true, "InCreation")
}

func TestNetworkVPCUpdate_Wait(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnGet(netV2Path("vpcs", "vpc-001"), jsonResponse(200, vpcV2Item("vpc-001", "Failed")))
	srv.OnPut(netV2Path("vpcs", "vpc-001"), jsonResponse(200, vpcV2Item("vpc-001", "Updating")))
	var err error
	captureStdout(func() {
		err = NetworkVPCUpdate(waitCtx(t), srv.Client(), NetworkVPCUpdateArgs{
			ProjectID: "proj-123", ID: "vpc-001", TagsChanged: true, Wait: true,
		})
	})
	checkErr(t, err, true, "")
}

func TestNetworkVPCDeleteAndList(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnDelete(netV2Path("vpcs", "vpc-001"), rec.handler(204, nil))
	srv.OnGet(netV2Path("vpcs"), rec.handler(200, netV2List(vpcV2Item("vpc-001", "Active"), vpcV2Item("vpc-002", "Active"))))

	var err error
	out := captureStdout(func() {
		err = NetworkVPCDelete(context.Background(), srv.Client(), NetworkVPCDeleteArgs{ProjectID: "proj-123", ID: "vpc-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "vpc-001")

	out = captureStdout(func() {
		err = NetworkVPCList(context.Background(), srv.Client(), NetworkVPCListArgs{ProjectID: "proj-123"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "vpc-001", "vpc-002", "10.0.0.0/16", "CIDR")
	rec.assertV2(t)
}

func TestNetworkVPCList_EmptyAndError(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnGet(netV2Path("vpcs"), jsonResponse(200, netV2List()))
	out := captureStdout(func() {
		_ = NetworkVPCList(context.Background(), srv.Client(), NetworkVPCListArgs{ProjectID: "proj-123"})
	})
	wantOut(t, out, "No VPCs found")

	srv2 := newArubaTestServer(t)
	srv2.OnGet(netV2Path("vpcs"), errorResponse(500, "Internal Server Error", "boom"))
	checkErr(t, NetworkVPCList(context.Background(), srv2.Client(), NetworkVPCListArgs{ProjectID: "proj-123"}), true, "listing VPCs")
}

// ─── Layer 3: Cobra commands ─────────────────────────────────────────────────

func TestVPCCmd(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		setupSrv    func(*arubaTestServer)
		errContains string
		wantErr     bool
		assertOut   func(*testing.T, string)
	}{
		{
			name: "create",
			args: []string{"network", "vpc", "create", "--project-id", "proj-123", "--name", "my-vpc", "--cidr", "10.0.0.0/16",
				"--subnet-prefix-min", "20", "--subnet-prefix-max", "28", "--subnet-prefix-default", "24", "--tags", "a=b"},
			setupSrv: func(srv *arubaTestServer) {
				srv.OnPost(netV2Path("vpcs"), jsonResponse(200, vpcV2Item("vpc-001", "InCreation")))
			},
			assertOut: func(t *testing.T, out string) { wantOut(t, out, "vpc-001") },
		},
		{
			name:        "create missing cidr",
			args:        []string{"network", "vpc", "create", "--project-id", "proj-123", "--name", "my-vpc"},
			wantErr:     true,
			errContains: "cidr",
		},
		{
			name:        "create invalid billing period",
			args:        []string{"network", "vpc", "create", "--project-id", "proj-123", "--name", "my-vpc", "--cidr", "10.0.0.0/16", "--billing-period", "Week"},
			wantErr:     true,
			errContains: "--billing-period",
		},
		{
			name: "get json",
			args: []string{"network", "vpc", "get", "vpc-001", "--project-id", "proj-123", "--output", "json"},
			setupSrv: func(srv *arubaTestServer) {
				srv.OnGet(netV2Path("vpcs", "vpc-001"), jsonResponse(200, vpcV2Item("vpc-001", "Active")))
			},
			assertOut: func(t *testing.T, out string) {
				var doc map[string]any
				if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &doc); err != nil {
					t.Fatalf("invalid JSON: %v\n%s", err, out)
				}
				wantJSON(t, doc, "vpc-001", "metadata", "id")
			},
		},
		{
			name: "update tags",
			args: []string{"network", "vpc", "update", "vpc-001", "--project-id", "proj-123", "--tags", "env=prod"},
			setupSrv: func(srv *arubaTestServer) {
				srv.OnGet(netV2Path("vpcs", "vpc-001"), jsonResponse(200, vpcV2Item("vpc-001", "Active")))
				srv.OnPut(netV2Path("vpcs", "vpc-001"), jsonResponse(200, vpcV2Item("vpc-001", "Active")))
			},
		},
		{
			name:        "update without tags",
			args:        []string{"network", "vpc", "update", "vpc-001", "--project-id", "proj-123"},
			wantErr:     true,
			errContains: "--tags is required",
		},
		{
			name:        "update rejects --name",
			args:        []string{"network", "vpc", "update", "vpc-001", "--project-id", "proj-123", "--name", "x"},
			wantErr:     true,
			errContains: "unknown flag",
		},
		{
			name: "delete --yes",
			args: []string{"network", "vpc", "delete", "vpc-001", "--project-id", "proj-123", "--yes"},
			setupSrv: func(srv *arubaTestServer) {
				srv.OnDelete(netV2Path("vpcs", "vpc-001"), jsonResponse(204, nil))
			},
		},
		{
			name: "delete --dry-run",
			args: []string{"network", "vpc", "delete", "vpc-001", "--project-id", "proj-123", "--yes", "--dry-run"},
			setupSrv: func(srv *arubaTestServer) {
				srv.OnGet(netV2Path("vpcs", "vpc-001"), jsonResponse(200, vpcV2Item("vpc-001", "Active")))
			},
			assertOut: func(t *testing.T, out string) { wantOut(t, out, "vpc-001") },
		},
		{
			name: "delete --dry-run not found",
			args: []string{"network", "vpc", "delete", "vpc-404", "--project-id", "proj-123", "--yes", "--dry-run"},
			setupSrv: func(srv *arubaTestServer) {
				srv.OnGet(netV2Path("vpcs", "vpc-404"), errorResponse(404, "Not Found", "missing"))
			},
			wantErr:     true,
			errContains: "dry-run",
		},
		{
			name: "list",
			args: []string{"network", "vpc", "list", "--project-id", "proj-123", "--limit", "10"},
			setupSrv: func(srv *arubaTestServer) {
				srv.OnGet(netV2Path("vpcs"), jsonResponse(200, netV2List(vpcV2Item("vpc-001", "Active"))))
			},
			assertOut: func(t *testing.T, out string) { wantOut(t, out, "vpc-001") },
		},
		{
			name:    "get requires one arg",
			args:    []string{"network", "vpc", "get", "--project-id", "proj-123"},
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newArubaTestServer(t)
			if tc.setupSrv != nil {
				tc.setupSrv(srv)
			}
			out, err := runCmdCapture(srv.Client(), tc.args)
			checkErr(t, err, tc.wantErr, tc.errContains)
			if tc.assertOut != nil {
				tc.assertOut(t, out)
			}
		})
	}
}
