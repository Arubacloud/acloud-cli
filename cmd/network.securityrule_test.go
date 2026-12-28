package cmd

import (
	"context"
	"testing"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
)

func securityRuleV2Item(id, state string) map[string]any {
	return netV2Item(id, "allow-https", state, map[string]any{
		"direction": "Ingress",
		"ipVersion": "IPv4",
		"protocol":  "TCP",
		"ports":     map[string]any{"from": 443, "to": 443},
		"remote":    map[string]any{"cidr": "0.0.0.0/0"},
	})
}

var rulesPath = netV2Path("securityGroups", "sg-001", "securityRules")

func validNetworkSecurityRuleCreateArgs() NetworkSecurityRuleCreateArgs {
	return NetworkSecurityRuleCreateArgs{
		ProjectID: "proj-123", SGID: "sg-001", Name: "allow-https",
		Direction: aruba.RuleDirectionIngress, Protocol: aruba.RuleProtocolTCP, IPVersion: aruba.IPVersionIPv4,
		Port: "443", ICMPType: -1, ICMPCode: -1, RemoteCIDR: "0.0.0.0/0",
	}
}

func TestNetworkSecurityRuleCreateArgs_Validate(t *testing.T) {
	tests := []struct {
		name        string
		mutate      func(*NetworkSecurityRuleCreateArgs)
		errContains string
	}{
		{name: "valid"},
		{name: "port range", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.Port = "8000-8080" }},
		{name: "all ports", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.Port = "*" }},
		{name: "icmp", mutate: func(a *NetworkSecurityRuleCreateArgs) {
			a.Protocol, a.Port, a.ICMPType, a.ICMPCode = aruba.RuleProtocolICMP, "", 8, 0
		}},
		{name: "missing sg", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.SGID = "" }, errContains: "securitygroup-id"},
		{name: "bad direction", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.Direction = "Inbound" }, errContains: "--direction"},
		{name: "bad protocol", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.Protocol = "SCTP" }, errContains: "--protocol"},
		{name: "bad ip version", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.IPVersion = "IPv5" }, errContains: "--ip-version"},
		{name: "bad port", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.Port = "https" }, errContains: "--port"},
		{name: "port out of range", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.Port = "0-70000" }, errContains: "1-65535"},
		{name: "reversed range", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.Port = "90-80" }, errContains: "from <= to"},
		{name: "port with icmp", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.Protocol = aruba.RuleProtocolICMP }, errContains: "only valid with --protocol TCP or UDP"},
		{name: "icmp type with tcp", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.ICMPType = 8 }, errContains: "only valid with --protocol ICMP"},
		{name: "icmp out of range", mutate: func(a *NetworkSecurityRuleCreateArgs) {
			a.Protocol, a.Port, a.ICMPType = aruba.RuleProtocolICMP, "", 300
		}, errContains: "between 0 and 255"},
		{name: "two remotes", mutate: func(a *NetworkSecurityRuleCreateArgs) { a.RemoteSecurityGroupID = "sg-002" }, errContains: "mutually exclusive"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args := validNetworkSecurityRuleCreateArgs()
			if tc.mutate != nil {
				tc.mutate(&args)
			}
			checkErr(t, args.Validate(), tc.errContains != "", tc.errContains)
		})
	}
	checkErr(t, (&NetworkSecurityRuleGetArgs{SGID: "sg"}).Validate(), true, "securityrule-id")
	checkErr(t, (&NetworkSecurityRuleDeleteArgs{RuleID: "r"}).Validate(), true, "securitygroup-id")
	checkErr(t, (&NetworkSecurityRuleListArgs{ProjectID: "p"}).Validate(), true, "securitygroup-id")
}

func TestNetworkSecurityRuleCreate_Body(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*NetworkSecurityRuleCreateArgs)
		check  func(*testing.T, map[string]any)
	}{
		{
			name: "tcp single port to cidr",
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, "Ingress", "properties", "direction")
				wantJSON(t, body, "TCP", "properties", "protocol")
				wantJSON(t, body, "IPv4", "properties", "ipVersion")
				wantJSON(t, body, map[string]int{"from": 443, "to": 443}, "properties", "ports")
				wantJSON(t, body, "0.0.0.0/0", "properties", "remote", "cidr")
				if hasJSONKey(body, "properties", "icmp") {
					t.Error("icmp must be omitted for TCP")
				}
			},
		},
		{
			name: "udp range to security group",
			mutate: func(a *NetworkSecurityRuleCreateArgs) {
				a.Protocol, a.Port, a.RemoteCIDR, a.RemoteSecurityGroupID = aruba.RuleProtocolUDP, "5000-5100", "", "sg-002"
				a.Direction = aruba.RuleDirectionEgress
			},
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, "Egress", "properties", "direction")
				wantJSON(t, body, map[string]int{"from": 5000, "to": 5100}, "properties", "ports")
				wantJSON(t, body, netV2Path("securityGroups", "sg-002"), "properties", "remote", "securityGroup", "uri")
			},
		},
		{
			name: "icmp echo",
			mutate: func(a *NetworkSecurityRuleCreateArgs) {
				a.Protocol, a.Port, a.ICMPType, a.ICMPCode = aruba.RuleProtocolICMP, "", 8, 0
			},
			check: func(t *testing.T, body map[string]any) {
				wantJSON(t, body, "ICMP", "properties", "protocol")
				wantJSON(t, body, map[string]int{"type": 8, "code": 0}, "properties", "icmp")
				if hasJSONKey(body, "properties", "ports") {
					t.Error("ports must be omitted for ICMP")
				}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := newArubaTestServer(t)
			rec := &netV2Recorder{}
			srv.OnPost(rulesPath, rec.handler(200, securityRuleV2Item("rule-001", "InCreation")))
			args := validNetworkSecurityRuleCreateArgs()
			if tc.mutate != nil {
				tc.mutate(&args)
			}
			var err error
			out := captureStdout(func() { err = NetworkSecurityRuleCreate(context.Background(), srv.Client(), args) })
			checkErr(t, err, false, "")
			wantOut(t, out, "rule-001")
			rec.assertV2(t)
			tc.check(t, rec.last(t))
		})
	}
}

func TestNetworkSecurityRuleCreate_APIError(t *testing.T) {
	srv := newArubaTestServer(t)
	srv.OnPost(rulesPath, errorResponse(409, "Conflict", "duplicate rule"))
	checkErr(t, NetworkSecurityRuleCreate(context.Background(), srv.Client(), validNetworkSecurityRuleCreateArgs()), true, "duplicate rule")
}

func TestNetworkSecurityRuleGetDeleteList(t *testing.T) {
	srv := newArubaTestServer(t)
	rec := &netV2Recorder{}
	srv.OnGet(rulesPath+"/rule-001", rec.handler(200, securityRuleV2Item("rule-001", "Active")))
	srv.OnDelete(rulesPath+"/rule-001", rec.handler(204, nil))
	srv.OnGet(rulesPath, rec.handler(200, netV2List(securityRuleV2Item("rule-001", "Active"))))

	var err error
	out := captureStdout(func() {
		err = NetworkSecurityRuleGet(context.Background(), srv.Client(), NetworkSecurityRuleGetArgs{ProjectID: "proj-123", SGID: "sg-001", RuleID: "rule-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "Security Rule Details", "rule-001", "Ingress", "TCP", "443", "0.0.0.0/0")

	captureStdout(func() {
		err = NetworkSecurityRuleDelete(context.Background(), srv.Client(), NetworkSecurityRuleDeleteArgs{ProjectID: "proj-123", SGID: "sg-001", RuleID: "rule-001"})
	})
	checkErr(t, err, false, "")

	out = captureStdout(func() {
		err = NetworkSecurityRuleList(context.Background(), srv.Client(), NetworkSecurityRuleListArgs{ProjectID: "proj-123", SGID: "sg-001"})
	})
	checkErr(t, err, false, "")
	wantOut(t, out, "rule-001", "Ingress", "443")
	rec.assertV2(t)
}

func TestSecurityRuleCmd(t *testing.T) {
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
			args: []string{"network", "securityrule", "create", "sg-001", "--project-id", "proj-123", "--name", "allow-ssh",
				"--direction", "Ingress", "--protocol", "TCP", "--port", "22", "--remote-cidr", "10.0.0.0/8"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnPost(rulesPath, rec.handler(200, securityRuleV2Item("rule-001", "InCreation")))
			},
			check: func(t *testing.T, rec *netV2Recorder, out string) {
				wantOut(t, out, "rule-001")
				wantJSON(t, rec.last(t), map[string]int{"from": 22, "to": 22}, "properties", "ports")
				wantJSON(t, rec.last(t), "IPv4", "properties", "ipVersion")
			},
		},
		{
			name:        "create without direction",
			args:        []string{"network", "securityrule", "create", "sg-001", "--project-id", "proj-123", "--name", "allow-ssh", "--protocol", "TCP"},
			wantErr:     true,
			errContains: "direction",
		},
		{
			name:        "no update command",
			args:        []string{"network", "securityrule", "update", "sg-001", "rule-001", "--project-id", "proj-123"},
			wantErr:     true,
			errContains: "unknown",
		},
		{
			name: "get",
			args: []string{"network", "securityrule", "get", "sg-001", "rule-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(rulesPath+"/rule-001", rec.handler(200, securityRuleV2Item("rule-001", "Active")))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "rule-001") },
		},
		{
			name: "delete --yes",
			args: []string{"network", "securityrule", "delete", "sg-001", "rule-001", "--project-id", "proj-123", "--yes"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnDelete(rulesPath+"/rule-001", rec.handler(204, nil))
			},
		},
		{
			name: "delete --dry-run",
			args: []string{"network", "securityrule", "delete", "sg-001", "rule-001", "--project-id", "proj-123", "--yes", "--dry-run"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(rulesPath+"/rule-001", rec.handler(200, securityRuleV2Item("rule-001", "Active")))
			},
		},
		{
			name: "list empty",
			args: []string{"network", "securityrule", "list", "sg-001", "--project-id", "proj-123"},
			setupSrv: func(srv *arubaTestServer, rec *netV2Recorder) {
				srv.OnGet(rulesPath, rec.handler(200, netV2List()))
			},
			check: func(t *testing.T, _ *netV2Recorder, out string) { wantOut(t, out, "No security rules found") },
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
