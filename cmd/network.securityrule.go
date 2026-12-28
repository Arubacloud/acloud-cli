package cmd

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

// validRuleDirections is the set of security rule directions.
var validRuleDirections = []aruba.RuleDirection{
	aruba.RuleDirectionIngress, // traffic flowing into the resource
	aruba.RuleDirectionEgress,  // traffic flowing out of the resource
}

// validRuleProtocols is the set of security rule protocols.
var validRuleProtocols = []aruba.RuleProtocol{
	aruba.RuleProtocolANY,
	aruba.RuleProtocolTCP,
	aruba.RuleProtocolUDP,
	aruba.RuleProtocolICMP,
}

// validRuleIPVersions is the set of security rule IP versions.
var validRuleIPVersions = []aruba.IPVersion{
	aruba.IPVersionIPv4,
	aruba.IPVersionIPv6,
}

func init() {

	// SecurityRule
	networkCmd.AddCommand(securityruleCmd)
	securityruleCmd.AddCommand(securityruleCreateCmd)
	securityruleCmd.AddCommand(securityruleGetCmd)
	securityruleCmd.AddCommand(securityruleDeleteCmd)
	securityruleCmd.AddCommand(securityruleListCmd)

	// SecurityRule flags
	securityruleCreateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	securityruleCreateCmd.Flags().String("name", "", "Security rule name (required)")
	securityruleCreateCmd.Flags().String("region", "", "Region code (e.g., ITBG-Bergamo)")
	securityruleCreateCmd.Flags().StringSlice("tags", []string{}, "Tags (comma-separated)")
	securityruleCreateCmd.Flags().String("direction", "", "Direction: Ingress or Egress (required)")
	securityruleCreateCmd.Flags().String("protocol", "", "Protocol: ANY, TCP, UDP, ICMP (required)")
	securityruleCreateCmd.Flags().String("ip-version", string(aruba.IPVersionIPv4), "IP version: IPv4 or IPv6")
	securityruleCreateCmd.Flags().String("port", "", "TCP/UDP port: a single port (e.g. 443) or a range (e.g. 8000-8080); omit for all ports")
	securityruleCreateCmd.Flags().Int("icmp-type", -1, "ICMP type (only with --protocol ICMP; -1 = any)")
	securityruleCreateCmd.Flags().Int("icmp-code", -1, "ICMP code (only with --protocol ICMP; -1 = any)")
	securityruleCreateCmd.Flags().String("remote-cidr", "", "Remote network in CIDR notation, e.g. 0.0.0.0/0 (alternative to --remote-security-group-id)")
	securityruleCreateCmd.Flags().String("remote-security-group-id", "", "ID of the remote security group (alternative to --remote-cidr)")
	securityruleCreateCmd.MarkFlagRequired("name")
	securityruleCreateCmd.MarkFlagRequired("direction")
	securityruleCreateCmd.MarkFlagRequired("protocol")

	securityruleGetCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")

	securityruleDeleteCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	securityruleDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
	securityruleDeleteCmd.Flags().Bool("dry-run", false, "Validate resource exists without deleting")

	securityruleListCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	securityruleListCmd.Flags().Int32("limit", 0, "Maximum number of results to return (0 = no limit)")
	securityruleListCmd.Flags().Int32("offset", 0, "Number of results to skip")

	// Set up auto-completion for resource IDs
	securityruleCreateCmd.ValidArgsFunction = completeSecurityRuleCreate
	securityruleListCmd.ValidArgsFunction = completeSecurityRuleCreate
	securityruleGetCmd.ValidArgsFunction = completeSecurityRuleID
	securityruleDeleteCmd.ValidArgsFunction = completeSecurityRuleID
}

// securityRuleRef returns the Ref of a Network V2 security rule.
func securityRuleRef(projectID, sgID, ruleID string) aruba.Ref {
	return aruba.URI(networkV2Path(projectID, "securityGroups", sgID, "securityRules", ruleID))
}

func completeSecurityRuleCreate(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		return completeSecurityGroupID(cmd, args, toComplete)
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func completeSecurityRuleID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		return completeSecurityGroupID(cmd, args, toComplete)
	}
	if len(args) > 1 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	sgID := args[0]
	projectID, err := GetProjectID(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeNetworkV2IDs(cacheKey("securityrule2", projectID, sgID), toComplete, func(ctx context.Context, c aruba.Client) ([]*aruba.SecurityRuleV2, error) {
		return listItems(c.FromNetworkV2().SecurityRules().List(ctx, securityGroupRef(projectID, sgID)))
	})
}

type securityRuleGetView struct {
	networkV2View
	Direction, IPVersion, Protocol, Ports, ICMP, Remote string
}

var securityruleCmd = &cobra.Command{
	Use:   "securityrule",
	Short: "Manage security rules",
	Long: `Create, list, inspect and delete the rules of a Network V2 security group.

Security rules are immutable: to change a rule, delete it and create a new one.`,
}

var securityruleCreateCmd = &cobra.Command{
	Use:   "create <securitygroup-id>",
	Short: "Create a new security rule",
	Long: `Create a new rule in a Network V2 security group.

Rules are immutable. --port applies to TCP and UDP, --icmp-type/--icmp-code to
ICMP. The remote side is either a CIDR (--remote-cidr) or another security
group of the project (--remote-security-group-id).`,
	Example: `  # Allow inbound HTTPS from anywhere
  acloud network securityrule create <sg-id> --name allow-https \
    --direction Ingress --protocol TCP --port 443 --remote-cidr 0.0.0.0/0

  # Allow all traffic from another security group
  acloud network securityrule create <sg-id> --name from-web \
    --direction Ingress --protocol ANY --remote-security-group-id <other-sg-id>`,
	Args: cobra.ExactArgs(1),
	RunE: NetworkSecurityRuleCreateRun,
}

var securityruleGetCmd = &cobra.Command{
	Use:   "get <securitygroup-id> <securityrule-id>",
	Short: "Get security rule details",
	Args:  cobra.ExactArgs(2),
	RunE:  NetworkSecurityRuleGetRun,
}

var securityruleListCmd = &cobra.Command{
	Use:   "list <securitygroup-id>",
	Short: "List the rules of a security group",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkSecurityRuleListRun,
}

var securityruleDeleteCmd = &cobra.Command{
	Use:   "delete <securitygroup-id> <securityrule-id>",
	Short: "Delete a security rule",
	Args:  cobra.ExactArgs(2),
	RunE:  NetworkSecurityRuleDeleteRun,
}

// =============================================================================
// Args structs
// =============================================================================

// NetworkSecurityRuleCreateArgs holds the typed arguments for creating a security rule.
type NetworkSecurityRuleCreateArgs struct {
	ProjectID             string
	SGID                  string
	Name                  string
	Region                aruba.Region
	Tags                  []string
	Direction             aruba.RuleDirection
	Protocol              aruba.RuleProtocol
	IPVersion             aruba.IPVersion
	Port                  string
	ICMPType              int
	ICMPCode              int
	RemoteCIDR            string
	RemoteSecurityGroupID string
}

// NetworkSecurityRuleGetArgs holds the typed arguments for getting a security rule.
type NetworkSecurityRuleGetArgs struct {
	ProjectID string
	SGID      string
	RuleID    string
}

// NetworkSecurityRuleDeleteArgs holds the typed arguments for deleting a security rule.
type NetworkSecurityRuleDeleteArgs struct {
	ProjectID   string
	SGID        string
	RuleID      string
	DryRun      bool
	SkipConfirm bool
}

// NetworkSecurityRuleListArgs holds the typed arguments for listing security rules.
type NetworkSecurityRuleListArgs struct {
	ProjectID string
	SGID      string
	CallOpts  []aruba.CallOption
}

// =============================================================================
// Constructors
// =============================================================================

// NewNetworkSecurityRuleCreateArgsFromCobraCommand parses and validates args for create.
func NewNetworkSecurityRuleCreateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSecurityRuleCreateArgs, error) {
	args := &NetworkSecurityRuleCreateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSecurityRuleGetArgsFromCobraCommand parses and validates args for get.
func NewNetworkSecurityRuleGetArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSecurityRuleGetArgs, error) {
	args := &NetworkSecurityRuleGetArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSecurityRuleDeleteArgsFromCobraCommand parses and validates args for delete.
func NewNetworkSecurityRuleDeleteArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSecurityRuleDeleteArgs, error) {
	args := &NetworkSecurityRuleDeleteArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSecurityRuleListArgsFromCobraCommand parses and validates args for list.
func NewNetworkSecurityRuleListArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSecurityRuleListArgs, error) {
	args := &NetworkSecurityRuleListArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// =============================================================================
// ParseFromCobraCommand methods
// =============================================================================

// ParseFromCobraCommand reads Cobra flags and positional args into the create args struct.
func (a *NetworkSecurityRuleCreateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 0 {
		a.SGID = cobraArgs[0]
	}
	if a.Name, err = cmd.Flags().GetString("name"); err != nil {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("region"); err == nil {
		a.Region = aruba.Region(s)
	} else {
		errs = append(errs, err)
	}
	if a.Tags, err = cmd.Flags().GetStringSlice("tags"); err != nil {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("direction"); err == nil {
		a.Direction = aruba.RuleDirection(s)
	} else {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("protocol"); err == nil {
		a.Protocol = aruba.RuleProtocol(s)
	} else {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("ip-version"); err == nil {
		a.IPVersion = aruba.IPVersion(s)
	} else {
		errs = append(errs, err)
	}
	if a.Port, err = cmd.Flags().GetString("port"); err != nil {
		errs = append(errs, err)
	}
	if a.ICMPType, err = cmd.Flags().GetInt("icmp-type"); err != nil {
		errs = append(errs, err)
	}
	if a.ICMPCode, err = cmd.Flags().GetInt("icmp-code"); err != nil {
		errs = append(errs, err)
	}
	if a.RemoteCIDR, err = cmd.Flags().GetString("remote-cidr"); err != nil {
		errs = append(errs, err)
	}
	if a.RemoteSecurityGroupID, err = cmd.Flags().GetString("remote-security-group-id"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the get args struct.
func (a *NetworkSecurityRuleGetArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 1 {
		a.SGID, a.RuleID = cobraArgs[0], cobraArgs[1]
	}
	return nil
}

// ParseFromCobraCommand reads Cobra flags and positional args into the delete args struct.
func (a *NetworkSecurityRuleDeleteArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 1 {
		a.SGID, a.RuleID = cobraArgs[0], cobraArgs[1]
	}
	if a.DryRun, err = cmd.Flags().GetBool("dry-run"); err != nil {
		errs = append(errs, err)
	}
	if a.SkipConfirm, err = cmd.Flags().GetBool("yes"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the list args struct.
func (a *NetworkSecurityRuleListArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 0 {
		a.SGID = cobraArgs[0]
	}
	a.CallOpts = listOpts(cmd)
	return nil
}

// =============================================================================
// Validate methods
// =============================================================================

// parseSecurityRulePort parses "443" or "8000-8080" into a port range.
// ok is false when port is empty or "*" (all ports).
func parseSecurityRulePort(port string) (from, to int, ok bool, err error) {
	if port == "" || port == "*" {
		return 0, 0, false, nil
	}
	lo, hi, isRange := strings.Cut(port, "-")
	if !isRange {
		hi = lo
	}
	if from, err = strconv.Atoi(strings.TrimSpace(lo)); err != nil {
		return 0, 0, false, fmt.Errorf("--port %q: expected a port or a from-to range", port)
	}
	if to, err = strconv.Atoi(strings.TrimSpace(hi)); err != nil {
		return 0, 0, false, fmt.Errorf("--port %q: expected a port or a from-to range", port)
	}
	if from < 1 || to > 65535 || from > to {
		return 0, 0, false, fmt.Errorf("--port %q: ports must be within 1-65535 and from <= to", port)
	}
	return from, to, true, nil
}

// Validate checks the create args for correctness.
func (a *NetworkSecurityRuleCreateArgs) Validate() error {
	var errs []error

	if a.SGID == "" {
		errs = append(errs, errors.New("securitygroup-id argument is required"))
	}
	if err := validateNetworkV2Name(a.Name); err != nil {
		errs = append(errs, err)
	}
	if err := validateNetworkV2Region(a.Region); err != nil {
		errs = append(errs, err)
	}
	if !slices.Contains(validRuleDirections, a.Direction) {
		errs = append(errs, fmt.Errorf("--direction %q: must be one of %v", a.Direction, validRuleDirections))
	}
	if !slices.Contains(validRuleProtocols, a.Protocol) {
		errs = append(errs, fmt.Errorf("--protocol %q: must be one of %v", a.Protocol, validRuleProtocols))
	}
	if !slices.Contains(validRuleIPVersions, a.IPVersion) {
		errs = append(errs, fmt.Errorf("--ip-version %q: must be one of %v", a.IPVersion, validRuleIPVersions))
	}
	if _, _, hasPorts, err := parseSecurityRulePort(a.Port); err != nil {
		errs = append(errs, err)
	} else if hasPorts && a.Protocol != aruba.RuleProtocolTCP && a.Protocol != aruba.RuleProtocolUDP {
		errs = append(errs, errors.New("--port is only valid with --protocol TCP or UDP"))
	}
	if (a.ICMPType >= 0 || a.ICMPCode >= 0) && a.Protocol != aruba.RuleProtocolICMP {
		errs = append(errs, errors.New("--icmp-type and --icmp-code are only valid with --protocol ICMP"))
	}
	if a.ICMPType > 255 || a.ICMPCode > 255 {
		errs = append(errs, errors.New("--icmp-type and --icmp-code must be between 0 and 255"))
	}
	if a.RemoteCIDR != "" && a.RemoteSecurityGroupID != "" {
		errs = append(errs, errors.New("--remote-cidr and --remote-security-group-id are mutually exclusive"))
	}

	return errors.Join(errs...)
}

// Validate checks the get args for correctness.
func (a *NetworkSecurityRuleGetArgs) Validate() error {
	var errs []error
	if a.SGID == "" {
		errs = append(errs, errors.New("securitygroup-id argument is required"))
	}
	if a.RuleID == "" {
		errs = append(errs, errors.New("securityrule-id argument is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the delete args for correctness.
func (a *NetworkSecurityRuleDeleteArgs) Validate() error {
	var errs []error
	if a.SGID == "" {
		errs = append(errs, errors.New("securitygroup-id argument is required"))
	}
	if a.RuleID == "" {
		errs = append(errs, errors.New("securityrule-id argument is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the list args for correctness.
func (a *NetworkSecurityRuleListArgs) Validate() error {
	var errs []error
	if a.ProjectID == "" {
		errs = append(errs, errors.New("project ID is required"))
	}
	if a.SGID == "" {
		errs = append(errs, errors.New("securitygroup-id argument is required"))
	}
	return errors.Join(errs...)
}

// =============================================================================
// Operation functions
// =============================================================================

// securityRulePorts renders the port range of r ("" when the rule has none).
func securityRulePorts(r *aruba.SecurityRuleV2) string {
	from, to, ok := r.Ports()
	switch {
	case !ok:
		return ""
	case from == to:
		return strconv.Itoa(from)
	default:
		return fmt.Sprintf("%d-%d", from, to)
	}
}

// securityRuleRemote renders the remote side of r.
func securityRuleRemote(r *aruba.SecurityRuleV2) string {
	if cidr := r.RemoteCIDR(); cidr != "" {
		return cidr
	}
	return r.RemoteSecurityGroupURI()
}

// NetworkSecurityRuleCreate creates a security rule using the provided args and client.
func NetworkSecurityRuleCreate(ctx context.Context, client aruba.Client, args NetworkSecurityRuleCreateArgs) error {
	rule := aruba.NewSecurityRuleV2().
		InSecurityGroup(securityGroupRef(args.ProjectID, args.SGID)).
		Named(args.Name).
		Tagged(args.Tags...).
		WithDirection(args.Direction).
		WithIPVersion(args.IPVersion).
		WithProtocol(args.Protocol)
	if args.Region != "" {
		rule.InRegion(args.Region)
	}
	if from, to, ok, err := parseSecurityRulePort(args.Port); err != nil {
		return err
	} else if ok {
		rule.WithPorts(from, to)
	}
	if args.ICMPType >= 0 || args.ICMPCode >= 0 {
		rule.WithICMP(args.ICMPType, args.ICMPCode)
	}
	switch {
	case args.RemoteCIDR != "":
		rule.TargetingCIDR(args.RemoteCIDR)
	case args.RemoteSecurityGroupID != "":
		rule.TargetingSecurityGroup(securityGroupRef(args.ProjectID, args.RemoteSecurityGroupID))
	}

	created, err := client.FromNetworkV2().SecurityRules().Create(ctx, rule)
	if err != nil {
		return fmt.Errorf("creating security rule: %w", apiErrFromV2(err))
	}
	if created == nil || created.Raw() == nil {
		fmt.Println(msgCreatedAsync("Security rule", args.Name))
		return nil
	}
	fmt.Printf("\n%s\n", msgCreated("Security rule", args.Name))
	printNetworkV2Summary(created)
	return nil
}

// NetworkSecurityRuleGet retrieves and displays a security rule's details.
func NetworkSecurityRuleGet(ctx context.Context, client aruba.Client, args NetworkSecurityRuleGetArgs) error {
	rule, err := client.FromNetworkV2().SecurityRules().Get(ctx, securityRuleRef(args.ProjectID, args.SGID, args.RuleID))
	if err != nil {
		return fmt.Errorf("getting security rule details: %w", apiErrFromV2(err))
	}
	if rule == nil || rule.Raw() == nil {
		fmt.Println("Security rule not found or no data returned.")
		return nil
	}
	format := resolveOutputFormat()
	if format == OutputFormatJSON || format == OutputFormatYAML {
		PrintOutput(rule, nil, nil)
		return nil
	}
	view := securityRuleGetView{
		networkV2View: newNetworkV2View(rule),
		Direction:     string(rule.Direction()),
		IPVersion:     string(rule.IPVersion()),
		Protocol:      string(rule.Protocol()),
		Ports:         securityRulePorts(rule),
		Remote:        securityRuleRemote(rule),
	}
	if icmpType, icmpCode, ok := rule.ICMP(); ok {
		view.ICMP = fmt.Sprintf("type %d, code %d", icmpType, icmpCode)
	}
	return renderGet(securityRuleGetTmpl, view)
}

// NetworkSecurityRuleDelete deletes a security rule.
func NetworkSecurityRuleDelete(ctx context.Context, client aruba.Client, args NetworkSecurityRuleDeleteArgs) error {
	if err := client.FromNetworkV2().SecurityRules().Delete(ctx, securityRuleRef(args.ProjectID, args.SGID, args.RuleID)); err != nil {
		return fmt.Errorf("deleting security rule: %w", apiErrFromV2(err))
	}
	fmt.Println(msgDeleted("Security rule", args.RuleID))
	return nil
}

// NetworkSecurityRuleList lists the rules of a security group.
func NetworkSecurityRuleList(ctx context.Context, client aruba.Client, args NetworkSecurityRuleListArgs) error {
	list, err := client.FromNetworkV2().SecurityRules().List(ctx, securityGroupRef(args.ProjectID, args.SGID), args.CallOpts...)
	if err != nil {
		return fmt.Errorf("listing security rules: %w", apiErrFromV2(err))
	}
	if list == nil || len(list.Items()) == 0 {
		fmt.Println("No security rules found")
		return nil
	}
	renderList(list, networkV2Columns(
		ListColumn[*aruba.SecurityRuleV2]{TableColumn: TableColumn{Header: "DIRECTION", Width: 10}, Value: func(r *aruba.SecurityRuleV2) string { return string(r.Direction()) }},
		ListColumn[*aruba.SecurityRuleV2]{TableColumn: TableColumn{Header: "PROTOCOL", Width: 9}, Value: func(r *aruba.SecurityRuleV2) string { return string(r.Protocol()) }},
		ListColumn[*aruba.SecurityRuleV2]{TableColumn: TableColumn{Header: "PORTS", Width: 12}, Value: securityRulePorts},
		ListColumn[*aruba.SecurityRuleV2]{TableColumn: TableColumn{Header: "REMOTE", Width: 20}, Value: securityRuleRemote},
	), list.Items(), func(r *aruba.SecurityRuleV2) bool { return r.Raw() != nil })
	return nil
}

// =============================================================================
// Run wiring functions
// =============================================================================

// NetworkSecurityRuleCreateRun is the Cobra RunE handler for security rule create.
func NetworkSecurityRuleCreateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSecurityRuleCreateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSecurityRuleCreate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSecurityRuleGetRun is the Cobra RunE handler for security rule get.
func NetworkSecurityRuleGetRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSecurityRuleGetArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSecurityRuleGet(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSecurityRuleDeleteRun is the Cobra RunE handler for security rule delete.
// confirmDelete and --dry-run live here; the operation function is I/O-pure.
func NetworkSecurityRuleDeleteRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSecurityRuleDeleteArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	if !args.SkipConfirm {
		ok, err := confirmDelete("security rule", args.RuleID)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if args.DryRun {
		if _, err := client.FromNetworkV2().SecurityRules().Get(ctx, securityRuleRef(args.ProjectID, args.SGID, args.RuleID)); err != nil {
			return fmt.Errorf("dry-run: security rule not found or inaccessible: %w", apiErrFromV2(err))
		}
		fmt.Println(msgDryRun("security rule", args.RuleID))
		return nil
	}

	if err := NetworkSecurityRuleDelete(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSecurityRuleListRun is the Cobra RunE handler for security rule list.
func NetworkSecurityRuleListRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSecurityRuleListArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSecurityRuleList(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}
