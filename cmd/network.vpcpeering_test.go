package cmd

import (
	"context"
	"testing"
)

func vpcPeeringV2Item(id, state string) map[string]any {
	return netV2Item(id, "my-peering", state, map[string]any{
		"vpc1": map[string]any{"uri": netV2Path("vpcs", "vpc-001")},
		"vpc2": map[string]any{"uri": netV2Path("vpcs", "vpc-002")},
	})
}

func TestNetworkVPCPeeringArgs_Validate(t *testing.T) {
	valid := NetworkVPCPeeringCreateArgs{ProjectID: "proj-123", Name: "my-peering", VPCID: "vpc-001", PeerVPCID: "vpc-002"}
	checkErr(t, valid.Validate(), false, "")
	c := valid
	c.PeerVPCID = ""
	checkErr(t, c.Validate(), true, "--peer-vpc-id")
	c = valid
	c.VPCID = ""
	checkErr(t, c.Validate(), true, "--vpc-id")
	c = valid
	c.PeerVPCID = "vpc-001"
	checkErr(t, c.Validate(), true, "must be different")
	c = valid
	c.Name = "x"
	checkErr(t, c.Validate(), true, "--name")

	checkErr(t, (&NetworkVPCPeeringGetArgs{}).Validate(), true, "peering-id")
	checkErr(t, (&NetworkVPCPeeringDeleteArgs{}).Validate(), true, "peering-id")
	checkErr(t, (&NetworkVPCPeeringListArgs{}).Validate(), true, "project ID is required")
	checkErr(t, (&NetworkVPCPeeringUpdateArgs{PeeringID: "p"}).Validate(), true, "--tags is required")
	checkErr(t, (&NetworkVPCPeeringUpdateArgs{PeeringID: "p", TagsChanged: true}).Validate(), false, "")
}

func TestNetworkVPCPeeringCreate(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnPost(netV2Path("vpcPeerings"), rec.handler(200, vpcPeeringV2Item("peer-001", "InCreation")))
	srv.OnGet(netV2Path("vpcPeerings", "peer-001"), jsonResponse(200, vpcPeeringV2Item("peer-001", "Active")))
	var err error
	out := captureStdout(func() {
		err = NetworkVPCPeeringCreate(waitCtx(t), srv.Client(), NetworkVPCPeeringCreateArgs{
			ProjectID: "proj-123", Name: "my-peering", VPCID: "vpc-001", PeerVPCID: "vpc-002", Wait: true,
		})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "peer-001")
	rec.assertV2(t)
	body := rec.last(t)
	wantJSON(t, body, netV2Path("vpcs", "vpc-001"), "properties", "vpc1", "uri")
	wantJSON(t, body, netV2Path("vpcs", "vpc-002"), "properties", "vpc2", "uri")

	srv2 := newArubaTestServer(t)
	srv2.OnPost(netV2Path("vpcPeerings"), errorResponse(400, "Bad Request", "VPC has no router"))
	err = NetworkVPCPeeringCreate(context.Background(), srv2.Client(), NetworkVPCPeeringCreateArgs{ProjectID: "proj-123", Name: "my-peering", VPCID: "vpc-001", PeerVPCID: "vpc-002"})
	checkErr(t, err, true, "no router")
}

func TestNetworkVPCPeeringGetUpdateDeleteList(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnGet(netV2Path("vpcPeerings", "peer-001"), rec.handler(200, vpcPeeringV2Item("peer-001", "Active")))
	srv.OnPut(netV2Path("vpcPeerings", "peer-001"), rec.handler(200, vpcPeeringV2Item("peer-001", "Active")))
	srv.OnDelete(netV2Path("vpcPeerings", "peer-001"), rec.handler(204, nil))
	srv.OnGet(netV2Path("vpcPeerings"), rec.handler(200, netV2List(vpcPeeringV2Item("peer-001", "Active"))))

	var err error
	out := captureStdout(func() {
		err = NetworkVPCPeeringGet(context.Background(), srv.Client(), NetworkVPCPeeringGetArgs{ProjectID: "proj-123", PeeringID: "peer-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "VPC Peering Details", "peer-001", "vpc-001", "vpc-002")

	captureStdout(func() {
		err = NetworkVPCPeeringUpdate(context.Background(), srv.Client(), NetworkVPCPeeringUpdateArgs{
			ProjectID: "proj-123", PeeringID: "peer-001", Tags: []string{"k=v"}, TagsChanged: true,
		})
	})
	checkErr(t, err, false, "")
	body := rec.last(t)
	wantJSON(t, body, []string{"k=v"}, "metadata", "tags")
	wantJSON(t, body, "my-peering", "metadata", "name")
	wantJSON(t, body, netV2Path("vpcs", "vpc-002"), "properties", "vpc2", "uri")

	captureStdout(func() {
		err = NetworkVPCPeeringDelete(context.Background(), srv.Client(), NetworkVPCPeeringDeleteArgs{ProjectID: "proj-123", PeeringID: "peer-001"})
	})
	checkErr(t, err, false, "")

	out = captureStdout(func() {
		err = NetworkVPCPeeringList(context.Background(), srv.Client(), NetworkVPCPeeringListArgs{ProjectID: "proj-123"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "peer-001", "vpc-001", "vpc-002")
	rec.assertV2(t)
}

func TestVPCPeeringCmd(t *testing.T) {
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
			args: []string{"network", "vpcpeering", "create", "--project-id", "proj-123", "--name", "my-peering", "--vpc-id", "vpc-001", "--peer-vpc-id", "vpc-002"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnPost(netV2Path("vpcPeerings"), rec.handler(200, vpcPeeringV2Item("peer-001", "InCreation")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "peer-001") },
		},
		{
			name:        "create requires peer",
			args:        []string{"network", "vpcpeering", "create", "--project-id", "proj-123", "--name", "my-peering", "--vpc-id", "vpc-001"},
			wantErr:     true,
			errContains: "peer-vpc-id",
		},
		{
			name: "update tags",
			args: []string{"network", "vpcpeering", "update", "peer-001", "--project-id", "proj-123", "--tags", "k=v"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcPeerings", "peer-001"), jsonResponse(200, vpcPeeringV2Item("peer-001", "Active")))
				srv.OnPut(netV2Path("vpcPeerings", "peer-001"), rec.handler(200, vpcPeeringV2Item("peer-001", "Active")))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				wantJSON(t, rec.last(t), []string{"k=v"}, "metadata", "tags")
			},
		},
		{
			name:        "update rejects --name",
			args:        []string{"network", "vpcpeering", "update", "peer-001", "--project-id", "proj-123", "--name", "x"},
			wantErr:     true,
			errContains: "unknown flag",
		},
		{
			name: "get",
			args: []string{"network", "vpcpeering", "get", "peer-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcPeerings", "peer-001"), rec.handler(200, vpcPeeringV2Item("peer-001", "Active")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "peer-001") },
		},
		{
			name: "delete --yes",
			args: []string{"network", "vpcpeering", "delete", "peer-001", "--project-id", "proj-123", "--yes"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnDelete(netV2Path("vpcPeerings", "peer-001"), rec.handler(204, nil))
			},
		},
		{
			name: "delete --dry-run",
			args: []string{"network", "vpcpeering", "delete", "peer-001", "--project-id", "proj-123", "--yes", "--dry-run"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcPeerings", "peer-001"), rec.handler(200, vpcPeeringV2Item("peer-001", "Active")))
			},
		},
		{
			name: "list empty",
			args: []string{"network", "vpcpeering", "list", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("vpcPeerings"), rec.handler(200, netV2List()))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "No VPC peerings found") },
		},
		{
			name:    "vpcpeeringroute is gone",
			args:    []string{"network", "vpcpeeringroute", "list", "vpc-001", "peer-001", "--project-id", "proj-123"},
			wantErr: true,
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
