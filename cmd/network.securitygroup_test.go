package cmd

import (
	"context"
	"testing"
)

func securityGroupV2Item(id, state string) map[string]any {
	return netV2Item(id, "my-sg", state, map[string]any{"stateful": true})
}

func TestNetworkSecurityGroupArgs_Validate(t *testing.T) {
	checkErr(t, (&NetworkSecurityGroupCreateArgs{ProjectID: "p", Name: "my-sg"}).Validate(), false, "")
	checkErr(t, (&NetworkSecurityGroupCreateArgs{ProjectID: "p", Name: "s"}).Validate(), true, "--name")
	checkErr(t, (&NetworkSecurityGroupCreateArgs{ProjectID: "p", Name: "my-sg", Region: "nowhere"}).Validate(), true, "--region")
	checkErr(t, (&NetworkSecurityGroupGetArgs{}).Validate(), true, "securitygroup-id")
	checkErr(t, (&NetworkSecurityGroupDeleteArgs{}).Validate(), true, "securitygroup-id")
	checkErr(t, (&NetworkSecurityGroupListArgs{}).Validate(), true, "project ID is required")
	checkErr(t, (&NetworkSecurityGroupUpdateArgs{SGID: "sg"}).Validate(), true, "at least one of")
	checkErr(t, (&NetworkSecurityGroupUpdateArgs{SGID: "sg", TagsChanged: true}).Validate(), false, "")
}

func TestNetworkSecurityGroupCreate(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnPost(netV2Path("securityGroups"), rec.handler(200, securityGroupV2Item("sg-001", "InCreation")))
	srv.OnGet(netV2Path("securityGroups", "sg-001"), jsonResponse(200, securityGroupV2Item("sg-001", "Active")))
	var err error
	out := captureStdout(func() {
		err = NetworkSecurityGroupCreate(waitCtx(t), srv.Client(), NetworkSecurityGroupCreateArgs{
			ProjectID: "proj-123", Name: "my-sg", Tags: []string{"a=b"}, Wait: true,
		})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "sg-001")
	rec.assertV2(t)
	wantJSON(t, rec.last(t), "my-sg", "metadata", "name")
	wantJSON(t, rec.last(t), []string{"a=b"}, "metadata", "tags")

	srv2 := newArubaTestServer(t)
	srv2.OnPost(netV2Path("securityGroups"), errorResponse(400, "Bad Request", "quota exceeded"))
	checkErr(t, NetworkSecurityGroupCreate(context.Background(), srv2.Client(), NetworkSecurityGroupCreateArgs{ProjectID: "proj-123", Name: "my-sg"}), true, "quota exceeded")
}

func TestNetworkSecurityGroupGetUpdateDeleteList(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnGet(netV2Path("securityGroups", "sg-001"), rec.handler(200, securityGroupV2Item("sg-001", "Active")))
	srv.OnPut(netV2Path("securityGroups", "sg-001"), rec.handler(200, securityGroupV2Item("sg-001", "Active")))
	srv.OnDelete(netV2Path("securityGroups", "sg-001"), rec.handler(204, nil))
	srv.OnGet(netV2Path("securityGroups"), rec.handler(200, netV2List(securityGroupV2Item("sg-001", "Active"))))

	var err error
	out := captureStdout(func() {
		err = NetworkSecurityGroupGet(context.Background(), srv.Client(), NetworkSecurityGroupGetArgs{ProjectID: "proj-123", SGID: "sg-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "Security Group Details", "sg-001", "true")

	captureStdout(func() {
		err = NetworkSecurityGroupUpdate(context.Background(), srv.Client(), NetworkSecurityGroupUpdateArgs{ProjectID: "proj-123", SGID: "sg-001", Name: "renamed"})
	})
	checkErr(t, err, false, "")
	wantJSON(t, rec.last(t), "renamed", "metadata", "name")
	wantJSON(t, rec.last(t), []string{"env=test"}, "metadata", "tags")

	captureStdout(func() {
		err = NetworkSecurityGroupDelete(context.Background(), srv.Client(), NetworkSecurityGroupDeleteArgs{ProjectID: "proj-123", SGID: "sg-001"})
	})
	checkErr(t, err, false, "")

	out = captureStdout(func() {
		err = NetworkSecurityGroupList(context.Background(), srv.Client(), NetworkSecurityGroupListArgs{ProjectID: "proj-123"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "sg-001")
	rec.assertV2(t)
}

func TestNetworkSecurityGroupUpdate_StateChecks(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnGet(netV2Path("securityGroups", "sg-001"), jsonResponse(200, securityGroupV2Item("sg-001", "InCreation")))
	checkErr(t, NetworkSecurityGroupUpdate(context.Background(), srv.Client(), NetworkSecurityGroupUpdateArgs{ProjectID: "proj-123", SGID: "sg-001", Name: "abc"}), true, "InCreation")

	srv2 := newArubaTestServer(t)
	srv2.OnGet(netV2Path("securityGroups", "sg-001"), jsonResponse(200, securityGroupV2Item("sg-001", "Failed")))
	srv2.OnPut(netV2Path("securityGroups", "sg-001"), jsonResponse(200, securityGroupV2Item("sg-001", "Updating")))
	var err error
	captureStdout(func() {
		err = NetworkSecurityGroupUpdate(waitCtx(t), srv2.Client(), NetworkSecurityGroupUpdateArgs{ProjectID: "proj-123", SGID: "sg-001", Name: "abc", Wait: true})
	})
	checkErr(t, err, true, "")
}

func TestSecurityGroupCmd(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		setupSrv    func(*arubaTestServer, *netV2Recorder)
		wantErr     bool
		errContains string
		check       func(*testing.T, *netV2Recorder, string)
	}{
		{
			name: "create is project scoped",
			args: []string{"network", "securitygroup", "create", "--project-id", "proj-123", "--name", "my-sg"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnPost(netV2Path("securityGroups"), rec.handler(200, securityGroupV2Item("sg-001", "InCreation")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "sg-001") },
		},
		{
			name:    "create rejects a positional vpc",
			args:    []string{"network", "securitygroup", "create", "vpc-001", "--project-id", "proj-123", "--name", "my-sg"},
			wantErr: true,
		},
		{
			name: "update tags",
			args: []string{"network", "securitygroup", "update", "sg-001", "--project-id", "proj-123", "--tags", "x=y"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("securityGroups", "sg-001"), jsonResponse(200, securityGroupV2Item("sg-001", "Active")))
				srv.OnPut(netV2Path("securityGroups", "sg-001"), rec.handler(200, securityGroupV2Item("sg-001", "Active")))
			},
			check: func(t *testing.T, rec *netV2Recorder, _ string) {
				wantJSON(t, rec.last(t), []string{"x=y"}, "metadata", "tags")
			},
		},
		{
			name: "get",
			args: []string{"network", "securitygroup", "get", "sg-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("securityGroups", "sg-001"), rec.handler(200, securityGroupV2Item("sg-001", "Active")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "sg-001") },
		},
		{
			name: "delete --yes",
			args: []string{"network", "securitygroup", "delete", "sg-001", "--project-id", "proj-123", "--yes"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnDelete(netV2Path("securityGroups", "sg-001"), rec.handler(204, nil))
			},
		},
		{
			name: "delete --dry-run",
			args: []string{"network", "securitygroup", "delete", "sg-001", "--project-id", "proj-123", "--yes", "--dry-run"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("securityGroups", "sg-001"), rec.handler(200, securityGroupV2Item("sg-001", "Active")))
			},
		},
		{
			name: "list empty",
			args: []string{"network", "securitygroup", "list", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(netV2Path("securityGroups"), rec.handler(200, netV2List()))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "No security groups found") },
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
