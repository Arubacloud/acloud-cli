package cmd

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

// splitRouteString splits a route string in format "destination:next-hop"
func splitRouteString(routeStr string) []string {
	return strings.SplitN(routeStr, ":", 2)
}

// validSubnetGatewayModes is the set of gateway modes of a Network V2 subnet.
var validSubnetGatewayModes = []aruba.GatewayMode{
	aruba.GatewayModeAuto,     // server picks the first usable address
	aruba.GatewayModeExplicit, // caller-supplied --gateway-ip
	aruba.GatewayModeNone,     // isolated subnet, cannot be routed
}

// INIT
func init() {
	// Subnet
	networkCmd.AddCommand(subnetCmd)
	subnetCmd.AddCommand(subnetCreateCmd)
	subnetCmd.AddCommand(subnetGetCmd)
	subnetCmd.AddCommand(subnetUpdateCmd)
	subnetCmd.AddCommand(subnetDeleteCmd)
	subnetCmd.AddCommand(subnetListCmd)

	subnetCreateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	subnetCreateCmd.Flags().String("name", "", "Subnet name (required)")
	subnetCreateCmd.Flags().String("cidr", "", "Subnet CIDR inside the VPC address space (required, immutable)")
	subnetCreateCmd.Flags().String("region", "", "Region code (e.g., ITBG-Bergamo)")
	subnetCreateCmd.Flags().String("gateway-mode", "", "Gateway mode: Auto, Explicit or None (default Auto; Explicit when --gateway-ip is set; immutable)")
	subnetCreateCmd.Flags().String("gateway-ip", "", "Explicit gateway IP (immutable)")
	subnetCreateCmd.Flags().String("router-id", "", "ID of the router of the same VPC to connect the subnet to (omit for an isolated subnet)")
	subnetCreateCmd.Flags().StringSlice("dhcp-range", []string{}, "DHCP allocation ranges, format start-end (e.g. '10.0.1.20-10.0.1.240'; immutable)")
	subnetCreateCmd.Flags().StringSlice("dhcp-dns", []string{}, "DNS servers announced by DHCP (e.g. '10.0.0.10,8.8.8.8')")
	subnetCreateCmd.Flags().StringSlice("dhcp-routes", []string{}, "Host routes announced by DHCP, format destination:next-hop (e.g. '10.9.0.0/16:10.0.1.1')")
	subnetCreateCmd.Flags().StringSlice("tags", []string{}, "Subnet tags (optional)")
	subnetCreateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	subnetCreateCmd.MarkFlagRequired("name")
	subnetCreateCmd.MarkFlagRequired("cidr")
	subnetGetCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	subnetUpdateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	subnetUpdateCmd.Flags().StringSlice("tags", []string{}, "New tags (comma-separated, replaces the current tags)")
	subnetUpdateCmd.Flags().String("router-id", "", "Connect the subnet to this router of the same VPC")
	subnetUpdateCmd.Flags().Bool("disconnect-router", false, "Disconnect the subnet from its router")
	subnetUpdateCmd.Flags().StringSlice("dhcp-dns", []string{}, "DNS servers announced by DHCP (replaces the current list)")
	subnetUpdateCmd.Flags().StringSlice("dhcp-routes", []string{}, "Host routes announced by DHCP, format destination:next-hop (replaces the current list)")
	subnetUpdateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	subnetDeleteCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	subnetDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
	subnetDeleteCmd.Flags().Bool("dry-run", false, "Validate resource exists without deleting")
	subnetListCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	subnetListCmd.Flags().Int32("limit", 0, "Maximum number of results to return (0 = no limit)")
	subnetListCmd.Flags().Int32("offset", 0, "Number of results to skip")

	subnetCreateCmd.ValidArgsFunction = completeSubnetCreate
	subnetListCmd.ValidArgsFunction = completeSubnetID
	subnetGetCmd.ValidArgsFunction = completeSubnetID
	subnetUpdateCmd.ValidArgsFunction = completeSubnetID
	subnetDeleteCmd.ValidArgsFunction = completeSubnetID
}

// subnetRef returns the Ref of a Network V2 subnet.
func subnetRef(projectID, vpcID, subnetID string) aruba.Ref {
	return aruba.URI(networkV2Path(projectID, "vpcs", vpcID, "subnets", subnetID))
}

func completeSubnetCreate(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		return completeVPCID(cmd, args, toComplete)
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func completeSubnetID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		return completeVPCID(cmd, args, toComplete)
	}
	if len(args) > 1 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	vpcID := args[0]
	projectID, err := GetProjectID(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeNetworkV2IDs(cacheKey("subnet2", projectID, vpcID), toComplete, func(ctx context.Context, c aruba.Client) ([]*aruba.SubnetV2, error) {
		return listItems(c.FromNetworkV2().Subnets().List(ctx, vpcRef(projectID, vpcID)))
	})
}

// Subnet subcommands
type subnetGetView struct {
	networkV2View
	CIDR, GatewayMode, GatewayIP, Router, RouterInterfaceIP, DHCPRanges, DNSServers, HostRoutes string
}

var subnetCmd = &cobra.Command{
	Use:   "subnet",
	Short: "Manage subnets",
	Long:  `Perform CRUD operations on Network V2 subnets in Aruba Cloud.`,
}

var subnetCreateCmd = &cobra.Command{
	Use:   "create <vpc-id>",
	Short: "Create a new subnet",
	Long: `Create a new Network V2 subnet in the specified VPC.

The subnet is routed when --router-id references the router of the same VPC;
without it the subnet is isolated. The CIDR, the gateway and the DHCP ranges
are immutable; name, tags, router connection, DNS servers and host routes can
be updated.

Gateway modes: Auto (default, the server picks the address), Explicit
(--gateway-ip) and None (no default gateway: the subnet cannot be routed).`,
	Example: `  # Isolated subnet, gateway picked by the server
  acloud network subnet create <vpc-id> --name backend --cidr 10.20.1.0/24

  # Routed subnet with explicit gateway, DHCP range and DNS servers
  acloud network subnet create <vpc-id> --name frontend --cidr 10.20.10.0/24 \
    --gateway-ip 10.20.10.1 --router-id <router-id> \
    --dhcp-range 10.20.10.20-10.20.10.240 --dhcp-dns 10.20.0.10`,
	Args: cobra.ExactArgs(1),
	RunE: NetworkSubnetCreateRun,
}

var subnetGetCmd = &cobra.Command{
	Use:   "get <vpc-id> <subnet-id>",
	Short: "Get subnet details",
	Args:  cobra.ExactArgs(2),
	RunE:  NetworkSubnetGetRun,
}

var subnetListCmd = &cobra.Command{
	Use:   "list <vpc-id>",
	Short: "List subnets for a VPC",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkSubnetListRun,
}

var subnetUpdateCmd = &cobra.Command{
	Use:   "update <vpc-id> <subnet-id>",
	Short: "Update a subnet",
	Args:  cobra.ExactArgs(2),
	RunE:  NetworkSubnetUpdateRun,
}

var subnetDeleteCmd = &cobra.Command{
	Use:   "delete <vpc-id> <subnet-id>",
	Short: "Delete a subnet",
	Args:  cobra.ExactArgs(2),
	RunE:  NetworkSubnetDeleteRun,
}

// =============================================================================
// Args structs
// =============================================================================

// NetworkSubnetCreateArgs holds the typed arguments for creating a subnet.
type NetworkSubnetCreateArgs struct {
	ProjectID      string
	VPCID          string
	Name           string
	CIDR           string
	Region         aruba.Region
	GatewayMode    aruba.GatewayMode
	GatewayIP      string
	RouterID       string
	DHCPRanges     []string
	DHCPDNSServers []string
	DHCPRoutes     []string
	Tags           []string
	Wait           bool
}

// NetworkSubnetGetArgs holds the typed arguments for getting a subnet.
type NetworkSubnetGetArgs struct {
	ProjectID string
	VPCID     string
	SubnetID  string
}

// NetworkSubnetUpdateArgs holds the typed arguments for updating a subnet.
type NetworkSubnetUpdateArgs struct {
	ProjectID        string
	VPCID            string
	SubnetID         string
	Tags             []string
	TagsChanged      bool
	RouterID         string
	DisconnectRouter bool
	DHCPDNSServers   []string
	DNSChanged       bool
	DHCPRoutes       []string
	RoutesChanged    bool
	Wait             bool
}

// NetworkSubnetDeleteArgs holds the typed arguments for deleting a subnet.
type NetworkSubnetDeleteArgs struct {
	ProjectID   string
	VPCID       string
	SubnetID    string
	DryRun      bool
	SkipConfirm bool
}

// NetworkSubnetListArgs holds the typed arguments for listing subnets.
type NetworkSubnetListArgs struct {
	ProjectID string
	VPCID     string
	CallOpts  []aruba.CallOption
}

// =============================================================================
// Constructors
// =============================================================================

// NewNetworkSubnetCreateArgsFromCobraCommand parses and validates args for create.
func NewNetworkSubnetCreateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSubnetCreateArgs, error) {
	args := &NetworkSubnetCreateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSubnetGetArgsFromCobraCommand parses and validates args for get.
func NewNetworkSubnetGetArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSubnetGetArgs, error) {
	args := &NetworkSubnetGetArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSubnetUpdateArgsFromCobraCommand parses and validates args for update.
func NewNetworkSubnetUpdateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSubnetUpdateArgs, error) {
	args := &NetworkSubnetUpdateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSubnetDeleteArgsFromCobraCommand parses and validates args for delete.
func NewNetworkSubnetDeleteArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSubnetDeleteArgs, error) {
	args := &NetworkSubnetDeleteArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSubnetListArgsFromCobraCommand parses and validates args for list.
func NewNetworkSubnetListArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSubnetListArgs, error) {
	args := &NetworkSubnetListArgs{}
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
func (a *NetworkSubnetCreateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 0 {
		a.VPCID = cobraArgs[0]
	}
	if a.Name, err = cmd.Flags().GetString("name"); err != nil {
		errs = append(errs, err)
	}
	if a.CIDR, err = cmd.Flags().GetString("cidr"); err != nil {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("region"); err == nil {
		a.Region = aruba.Region(s)
	} else {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("gateway-mode"); err == nil {
		a.GatewayMode = aruba.GatewayMode(s)
	} else {
		errs = append(errs, err)
	}
	if a.GatewayIP, err = cmd.Flags().GetString("gateway-ip"); err != nil {
		errs = append(errs, err)
	}
	if a.RouterID, err = cmd.Flags().GetString("router-id"); err != nil {
		errs = append(errs, err)
	}
	if a.DHCPRanges, err = cmd.Flags().GetStringSlice("dhcp-range"); err != nil {
		errs = append(errs, err)
	}
	if a.DHCPDNSServers, err = cmd.Flags().GetStringSlice("dhcp-dns"); err != nil {
		errs = append(errs, err)
	}
	if a.DHCPRoutes, err = cmd.Flags().GetStringSlice("dhcp-routes"); err != nil {
		errs = append(errs, err)
	}
	if a.Tags, err = cmd.Flags().GetStringSlice("tags"); err != nil {
		errs = append(errs, err)
	}
	if a.Wait, err = cmd.Flags().GetBool("wait"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the get args struct.
func (a *NetworkSubnetGetArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 1 {
		a.VPCID, a.SubnetID = cobraArgs[0], cobraArgs[1]
	}
	return nil
}

// ParseFromCobraCommand reads Cobra flags and positional args into the update args struct.
func (a *NetworkSubnetUpdateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 1 {
		a.VPCID, a.SubnetID = cobraArgs[0], cobraArgs[1]
	}
	if a.Tags, err = cmd.Flags().GetStringSlice("tags"); err != nil {
		errs = append(errs, err)
	}
	a.TagsChanged = cmd.Flags().Changed("tags")
	if a.RouterID, err = cmd.Flags().GetString("router-id"); err != nil {
		errs = append(errs, err)
	}
	if a.DisconnectRouter, err = cmd.Flags().GetBool("disconnect-router"); err != nil {
		errs = append(errs, err)
	}
	if a.DHCPDNSServers, err = cmd.Flags().GetStringSlice("dhcp-dns"); err != nil {
		errs = append(errs, err)
	}
	a.DNSChanged = cmd.Flags().Changed("dhcp-dns")
	if a.DHCPRoutes, err = cmd.Flags().GetStringSlice("dhcp-routes"); err != nil {
		errs = append(errs, err)
	}
	a.RoutesChanged = cmd.Flags().Changed("dhcp-routes")
	if a.Wait, err = cmd.Flags().GetBool("wait"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the delete args struct.
func (a *NetworkSubnetDeleteArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 1 {
		a.VPCID, a.SubnetID = cobraArgs[0], cobraArgs[1]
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
func (a *NetworkSubnetListArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 0 {
		a.VPCID = cobraArgs[0]
	}
	a.CallOpts = listOpts(cmd)
	return nil
}

// =============================================================================
// Validate methods
// =============================================================================

// validateSubnetRoutes checks the destination:next-hop format of --dhcp-routes.
func validateSubnetRoutes(routes []string) error {
	for _, r := range routes {
		parts := splitRouteString(r)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("--dhcp-routes %q: expected destination:next-hop", r)
		}
	}
	return nil
}

// Validate checks the create args for correctness.
func (a *NetworkSubnetCreateArgs) Validate() error {
	var errs []error

	if a.VPCID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if err := validateNetworkV2Name(a.Name); err != nil {
		errs = append(errs, err)
	}
	if a.CIDR == "" {
		errs = append(errs, errors.New("--cidr is required"))
	}
	if err := validateNetworkV2Region(a.Region); err != nil {
		errs = append(errs, err)
	}
	if a.GatewayMode != "" && !slices.Contains(validSubnetGatewayModes, a.GatewayMode) {
		errs = append(errs, fmt.Errorf("--gateway-mode %q: must be one of %v", a.GatewayMode, validSubnetGatewayModes))
	}
	if a.GatewayIP != "" && a.GatewayMode != "" && a.GatewayMode != aruba.GatewayModeExplicit {
		errs = append(errs, errors.New("--gateway-ip requires --gateway-mode Explicit (or no --gateway-mode)"))
	}
	if a.GatewayMode == aruba.GatewayModeExplicit && a.GatewayIP == "" {
		errs = append(errs, errors.New("--gateway-mode Explicit requires --gateway-ip"))
	}
	if a.GatewayMode == aruba.GatewayModeNone && a.RouterID != "" {
		errs = append(errs, errors.New("--router-id cannot be used with --gateway-mode None (a subnet without gateway cannot be routed)"))
	}
	for _, r := range a.DHCPRanges {
		start, end, ok := strings.Cut(r, "-")
		if !ok || start == "" || end == "" {
			errs = append(errs, fmt.Errorf("--dhcp-range %q: expected start-end", r))
		}
	}
	if err := validateSubnetRoutes(a.DHCPRoutes); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// Validate checks the get args for correctness.
func (a *NetworkSubnetGetArgs) Validate() error {
	var errs []error
	if a.VPCID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if a.SubnetID == "" {
		errs = append(errs, errors.New("subnet ID is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the update args for correctness.
func (a *NetworkSubnetUpdateArgs) Validate() error {
	var errs []error
	if a.VPCID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if a.SubnetID == "" {
		errs = append(errs, errors.New("subnet ID is required"))
	}
	if !a.TagsChanged && a.RouterID == "" && !a.DisconnectRouter && !a.DNSChanged && !a.RoutesChanged {
		errs = append(errs, errors.New("at least one of --tags, --router-id, --disconnect-router, --dhcp-dns or --dhcp-routes must be provided"))
	}
	if a.RouterID != "" && a.DisconnectRouter {
		errs = append(errs, errors.New("--router-id and --disconnect-router are mutually exclusive"))
	}
	if err := validateSubnetRoutes(a.DHCPRoutes); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// Validate checks the delete args for correctness.
func (a *NetworkSubnetDeleteArgs) Validate() error {
	var errs []error
	if a.VPCID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if a.SubnetID == "" {
		errs = append(errs, errors.New("subnet ID is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the list args for correctness.
func (a *NetworkSubnetListArgs) Validate() error {
	var errs []error
	if a.ProjectID == "" {
		errs = append(errs, errors.New("project ID is required"))
	}
	if a.VPCID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	return errors.Join(errs...)
}

// =============================================================================
// Operation functions
// =============================================================================

// applySubnetHostRoutes appends the destination:next-hop routes to s.
func applySubnetHostRoutes(s *aruba.SubnetV2, routes []string) {
	for _, r := range routes {
		if parts := splitRouteString(r); len(parts) == 2 {
			s.WithHostRoute(parts[0], parts[1])
		}
	}
}

// NetworkSubnetCreate creates a subnet using the provided args and client.
func NetworkSubnetCreate(ctx context.Context, client aruba.Client, args NetworkSubnetCreateArgs) error {
	subnet := aruba.NewSubnetV2().
		InVPC(vpcRef(args.ProjectID, args.VPCID)).
		Named(args.Name).
		WithCIDR(args.CIDR).
		RetaggedAs(args.Tags...)
	if args.Region != "" {
		subnet.InRegion(args.Region)
	}
	switch {
	case args.GatewayIP != "":
		subnet.WithGatewayIP(args.GatewayIP)
	case args.GatewayMode == aruba.GatewayModeNone:
		subnet.WithoutGateway()
	default:
		subnet.WithAutoGateway()
	}
	if args.RouterID != "" {
		subnet.RoutedBy(routerRef(args.ProjectID, args.VPCID, args.RouterID))
	}
	for _, r := range args.DHCPRanges {
		if start, end, ok := strings.Cut(r, "-"); ok {
			subnet.WithDHCPRange(start, end)
		}
	}
	if len(args.DHCPDNSServers) > 0 {
		subnet.WithDNSServers(args.DHCPDNSServers...)
	}
	applySubnetHostRoutes(subnet, args.DHCPRoutes)

	created, err := client.FromNetworkV2().Subnets().Create(ctx, subnet)
	if err != nil {
		return fmt.Errorf("creating subnet: %w", apiErrFromV2(err))
	}
	if created == nil || created.Raw() == nil {
		fmt.Println(msgCreatedAsync("Subnet", args.Name))
		return nil
	}
	fmt.Printf("\n%s\n", msgCreated("Subnet", args.Name))
	printNetworkV2Summary(created)
	fmt.Printf("CIDR:    %s\n", created.CIDR())
	if args.Wait && created.ID() != "" {
		ref := subnetRef(args.ProjectID, args.VPCID, created.ID())
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.SubnetV2, error) {
			return client.FromNetworkV2().Subnets().Get(ctx, ref)
		}, "Subnet", args.Name)
	}
	return nil
}

// NetworkSubnetGet retrieves and displays a subnet's details.
func NetworkSubnetGet(ctx context.Context, client aruba.Client, args NetworkSubnetGetArgs) error {
	subnet, err := client.FromNetworkV2().Subnets().Get(ctx, subnetRef(args.ProjectID, args.VPCID, args.SubnetID))
	if err != nil {
		return fmt.Errorf("getting subnet details: %w", apiErrFromV2(err))
	}
	if subnet == nil || subnet.Raw() == nil {
		fmt.Println("Subnet not found or no data returned.")
		return nil
	}
	format := resolveOutputFormat()
	if format == OutputFormatJSON || format == OutputFormatYAML {
		PrintOutput(subnet, nil, nil)
		return nil
	}
	var ranges, routes []string
	for _, r := range subnet.DHCPRanges() {
		ranges = append(ranges, r[0]+"-"+r[1])
	}
	for _, r := range subnet.HostRoutes() {
		routes = append(routes, r[0]+":"+r[1])
	}
	return renderGet(subnetGetTmpl, subnetGetView{
		networkV2View:     newNetworkV2View(subnet),
		CIDR:              subnet.CIDR(),
		GatewayMode:       string(subnet.GatewayMode()),
		GatewayIP:         subnet.GatewayIP(),
		Router:            subnet.RouterURI(),
		RouterInterfaceIP: subnet.RouterInterfaceIP(),
		DHCPRanges:        formatNetworkV2List(ranges),
		DNSServers:        formatNetworkV2List(subnet.DNSServers()),
		HostRoutes:        formatNetworkV2List(routes),
	})
}

// NetworkSubnetUpdate updates the modifiable fields of a subnet (GET, modify,
// PUT of the full body): tags, router connection, DNS servers and host routes.
// The name is immutable and is sent back unchanged.
func NetworkSubnetUpdate(ctx context.Context, client aruba.Client, args NetworkSubnetUpdateArgs) error {
	subnet, err := client.FromNetworkV2().Subnets().Get(ctx, subnetRef(args.ProjectID, args.VPCID, args.SubnetID))
	if err != nil {
		return fmt.Errorf("getting subnet details: %w", apiErrFromV2(err))
	}
	if subnet == nil || subnet.Raw() == nil {
		return fmt.Errorf("subnet not found")
	}
	if subnet.State() == StateInCreation {
		return fmt.Errorf("cannot update subnet while it is in 'InCreation' state. Please wait until the subnet is fully created")
	}

	if args.TagsChanged {
		subnet.RetaggedAs(args.Tags...)
	}
	switch {
	case args.RouterID != "":
		subnet.RoutedBy(routerRef(args.ProjectID, args.VPCID, args.RouterID))
	case args.DisconnectRouter:
		subnet.NotRouted()
	}
	if args.DNSChanged {
		subnet.ReplaceDNSServers(args.DHCPDNSServers...)
	}
	if args.RoutesChanged {
		subnet.WithoutHostRoutes()
		applySubnetHostRoutes(subnet, args.DHCPRoutes)
	}

	updated, err := client.FromNetworkV2().Subnets().Update(ctx, subnet)
	if err != nil {
		return fmt.Errorf("updating subnet: %w", apiErrFromV2(err))
	}
	if updated == nil || updated.Raw() == nil {
		fmt.Println(msgUpdatedAsync("Subnet", args.SubnetID))
		return nil
	}
	fmt.Printf("\n%s\n", msgUpdated("Subnet", args.SubnetID))
	printNetworkV2Summary(updated)
	if args.Wait {
		ref := subnetRef(args.ProjectID, args.VPCID, args.SubnetID)
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.SubnetV2, error) {
			return client.FromNetworkV2().Subnets().Get(ctx, ref)
		}, "Subnet", args.SubnetID)
	}
	return nil
}

// NetworkSubnetDelete deletes a subnet.
func NetworkSubnetDelete(ctx context.Context, client aruba.Client, args NetworkSubnetDeleteArgs) error {
	if err := client.FromNetworkV2().Subnets().Delete(ctx, subnetRef(args.ProjectID, args.VPCID, args.SubnetID)); err != nil {
		return fmt.Errorf("deleting subnet: %w", apiErrFromV2(err))
	}
	fmt.Println(msgDeleted("Subnet", args.SubnetID))
	return nil
}

// NetworkSubnetList lists the subnets of a VPC.
func NetworkSubnetList(ctx context.Context, client aruba.Client, args NetworkSubnetListArgs) error {
	list, err := client.FromNetworkV2().Subnets().List(ctx, vpcRef(args.ProjectID, args.VPCID), args.CallOpts...)
	if err != nil {
		return fmt.Errorf("listing subnets: %w", apiErrFromV2(err))
	}
	if list == nil || len(list.Items()) == 0 {
		fmt.Println("No subnets found")
		return nil
	}
	renderList(list, networkV2Columns(
		ListColumn[*aruba.SubnetV2]{TableColumn: TableColumn{Header: "CIDR", Width: 18}, Value: func(s *aruba.SubnetV2) string { return s.CIDR() }},
		ListColumn[*aruba.SubnetV2]{TableColumn: TableColumn{Header: "GATEWAY", Width: 16}, Value: func(s *aruba.SubnetV2) string {
			if ip := s.GatewayIP(); ip != "" {
				return ip
			}
			return string(s.GatewayMode())
		}},
		ListColumn[*aruba.SubnetV2]{TableColumn: TableColumn{Header: "ROUTED", Width: 8}, Value: func(s *aruba.SubnetV2) string {
			return fmt.Sprintf("%t", s.RouterURI() != "")
		}},
	), list.Items(), func(s *aruba.SubnetV2) bool { return s.Raw() != nil })
	return nil
}

// =============================================================================
// Run wiring functions
// =============================================================================

// NetworkSubnetCreateRun is the Cobra RunE handler for subnet create.
func NetworkSubnetCreateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSubnetCreateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSubnetCreate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSubnetGetRun is the Cobra RunE handler for subnet get.
func NetworkSubnetGetRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSubnetGetArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSubnetGet(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSubnetUpdateRun is the Cobra RunE handler for subnet update.
func NetworkSubnetUpdateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSubnetUpdateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSubnetUpdate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSubnetDeleteRun is the Cobra RunE handler for subnet delete.
// confirmDelete and --dry-run live here; the operation function is I/O-pure.
func NetworkSubnetDeleteRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSubnetDeleteArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	if !args.SkipConfirm {
		ok, err := confirmDelete("subnet", args.SubnetID)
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
		if _, err := client.FromNetworkV2().Subnets().Get(ctx, subnetRef(args.ProjectID, args.VPCID, args.SubnetID)); err != nil {
			return fmt.Errorf("dry-run: subnet not found or inaccessible: %w", apiErrFromV2(err))
		}
		fmt.Println(msgDryRun("subnet", args.SubnetID))
		return nil
	}

	if err := NetworkSubnetDelete(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSubnetListRun is the Cobra RunE handler for subnet list.
func NetworkSubnetListRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSubnetListArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSubnetList(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}
