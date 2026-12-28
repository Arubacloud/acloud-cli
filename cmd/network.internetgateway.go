package cmd

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

// validExternalNetworkKinds is the set of external networks of an Internet Gateway.
var validExternalNetworkKinds = []aruba.ExternalNetworkKind{
	aruba.ExternalNetworkKindPlatform,  // "Platform" (default)
	aruba.ExternalNetworkKindDedicated, // "Dedicated" (not available in the first release)
}

func init() {
	// Internet Gateway
	networkCmd.AddCommand(internetgatewayCmd)
	internetgatewayCmd.AddCommand(internetgatewayCreateCmd)
	internetgatewayCmd.AddCommand(internetgatewayGetCmd)
	internetgatewayCmd.AddCommand(internetgatewayUpdateCmd)
	internetgatewayCmd.AddCommand(internetgatewayDeleteCmd)
	internetgatewayCmd.AddCommand(internetgatewayListCmd)

	internetgatewayCreateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	internetgatewayCreateCmd.Flags().String("name", "", "Internet Gateway name (required)")
	internetgatewayCreateCmd.Flags().String("region", "", "Region code (e.g., ITBG-Bergamo)")
	internetgatewayCreateCmd.Flags().String("external-network-kind", string(aruba.ExternalNetworkKindPlatform), "External network: Platform or Dedicated (immutable)")
	internetgatewayCreateCmd.Flags().String("external-network-uri", "", "URI of the Dedicated Network (only with --external-network-kind Dedicated)")
	internetgatewayCreateCmd.Flags().String("external-network-ip", "", "Gateway IP on the Dedicated Network (only with --external-network-kind Dedicated)")
	internetgatewayCreateCmd.Flags().String("billing-period", string(aruba.BillingPeriodHour), "Billing period: Hour, Month, Year")
	internetgatewayCreateCmd.Flags().StringSlice("tags", []string{}, "Tags (comma-separated)")
	internetgatewayCreateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	internetgatewayCreateCmd.MarkFlagRequired("name")
	internetgatewayGetCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	internetgatewayUpdateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	internetgatewayUpdateCmd.Flags().StringSlice("tags", []string{}, "New tags (comma-separated, replaces the current tags)")
	internetgatewayUpdateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	internetgatewayDeleteCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	internetgatewayDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
	internetgatewayDeleteCmd.Flags().Bool("dry-run", false, "Validate resource exists without deleting")
	internetgatewayListCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	internetgatewayListCmd.Flags().Int32("limit", 0, "Maximum number of results to return (0 = no limit)")
	internetgatewayListCmd.Flags().Int32("offset", 0, "Number of results to skip")

	internetgatewayCreateCmd.ValidArgsFunction = completeRouterID
	internetgatewayListCmd.ValidArgsFunction = completeRouterID
	internetgatewayGetCmd.ValidArgsFunction = completeInternetGatewayID
	internetgatewayUpdateCmd.ValidArgsFunction = completeInternetGatewayID
	internetgatewayDeleteCmd.ValidArgsFunction = completeInternetGatewayID
}

// internetGatewayRef returns the Ref of a Network V2 Internet Gateway.
func internetGatewayRef(projectID, vpcID, routerID, gatewayID string) aruba.Ref {
	return aruba.URI(networkV2Path(projectID, "vpcs", vpcID, "routers", routerID, "internetGateways", gatewayID))
}

// completeInternetGatewayID completes <vpc-id> <router-id> <internet-gateway-id>.
func completeInternetGatewayID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) < 2 {
		return completeRouterID(cmd, args, toComplete)
	}
	if len(args) > 2 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	vpcID, routerID := args[0], args[1]
	projectID, err := GetProjectID(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeNetworkV2IDs(cacheKey("internetgateway2", projectID, vpcID, routerID), toComplete, func(ctx context.Context, c aruba.Client) ([]*aruba.InternetGatewayV2, error) {
		return listItems(c.FromNetworkV2().InternetGateways().List(ctx, routerRef(projectID, vpcID, routerID)))
	})
}

type internetGatewayGetView struct {
	networkV2View
	ExternalNetwork, BillingPeriod string
}

var internetgatewayCmd = &cobra.Command{
	Use:   "internetgateway",
	Short: "Manage Internet Gateways",
	Long:  `Perform CRUD operations on Network V2 Internet Gateways in Aruba Cloud. A router has at most one Internet Gateway.`,
}

var internetgatewayCreateCmd = &cobra.Command{
	Use:   "create <vpc-id> <router-id>",
	Short: "Create a new Internet Gateway",
	Long: `Create the Internet Gateway of a Network V2 router (at most one per router,
paid hourly). Elastic IPs are allocated on the Internet Gateway.

The external network is immutable: Platform (default) or Dedicated (not
available in the first release). Name and tags can be updated.`,
	Example: `  acloud network internetgateway create <vpc-id> <router-id> --name my-igw
  acloud network internetgateway create <vpc-id> <router-id> --name my-igw --tags env=prod --wait`,
	Args: cobra.ExactArgs(2),
	RunE: NetworkInternetGatewayCreateRun,
}

var internetgatewayGetCmd = &cobra.Command{
	Use:   "get <vpc-id> <router-id> <internet-gateway-id>",
	Short: "Get Internet Gateway details",
	Args:  cobra.ExactArgs(3),
	RunE:  NetworkInternetGatewayGetRun,
}

var internetgatewayListCmd = &cobra.Command{
	Use:   "list <vpc-id> <router-id>",
	Short: "List the Internet Gateways of a router",
	Args:  cobra.ExactArgs(2),
	RunE:  NetworkInternetGatewayListRun,
}

var internetgatewayUpdateCmd = &cobra.Command{
	Use:   "update <vpc-id> <router-id> <internet-gateway-id>",
	Short: "Update the tags of an Internet Gateway",
	Args:  cobra.ExactArgs(3),
	RunE:  NetworkInternetGatewayUpdateRun,
}

var internetgatewayDeleteCmd = &cobra.Command{
	Use:   "delete <vpc-id> <router-id> <internet-gateway-id>",
	Short: "Delete an Internet Gateway",
	Args:  cobra.ExactArgs(3),
	RunE:  NetworkInternetGatewayDeleteRun,
}

// =============================================================================
// Args structs
// =============================================================================

// NetworkInternetGatewayCreateArgs holds the typed arguments for creating an Internet Gateway.
type NetworkInternetGatewayCreateArgs struct {
	ProjectID           string
	VPCID               string
	RouterID            string
	Name                string
	Region              aruba.Region
	ExternalNetworkKind aruba.ExternalNetworkKind
	ExternalNetworkURI  string
	ExternalNetworkIP   string
	BillingPeriod       aruba.BillingPeriod
	Tags                []string
	Wait                bool
}

// NetworkInternetGatewayGetArgs holds the typed arguments for getting an Internet Gateway.
type NetworkInternetGatewayGetArgs struct {
	ProjectID string
	VPCID     string
	RouterID  string
	GatewayID string
}

// NetworkInternetGatewayUpdateArgs holds the typed arguments for updating an Internet Gateway.
type NetworkInternetGatewayUpdateArgs struct {
	ProjectID   string
	VPCID       string
	RouterID    string
	GatewayID   string
	Tags        []string
	TagsChanged bool
	Wait        bool
}

// NetworkInternetGatewayDeleteArgs holds the typed arguments for deleting an Internet Gateway.
type NetworkInternetGatewayDeleteArgs struct {
	ProjectID   string
	VPCID       string
	RouterID    string
	GatewayID   string
	DryRun      bool
	SkipConfirm bool
}

// NetworkInternetGatewayListArgs holds the typed arguments for listing Internet Gateways.
type NetworkInternetGatewayListArgs struct {
	ProjectID string
	VPCID     string
	RouterID  string
	CallOpts  []aruba.CallOption
}

// =============================================================================
// Constructors
// =============================================================================

// NewNetworkInternetGatewayCreateArgsFromCobraCommand parses and validates args for create.
func NewNetworkInternetGatewayCreateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkInternetGatewayCreateArgs, error) {
	args := &NetworkInternetGatewayCreateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkInternetGatewayGetArgsFromCobraCommand parses and validates args for get.
func NewNetworkInternetGatewayGetArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkInternetGatewayGetArgs, error) {
	args := &NetworkInternetGatewayGetArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkInternetGatewayUpdateArgsFromCobraCommand parses and validates args for update.
func NewNetworkInternetGatewayUpdateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkInternetGatewayUpdateArgs, error) {
	args := &NetworkInternetGatewayUpdateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkInternetGatewayDeleteArgsFromCobraCommand parses and validates args for delete.
func NewNetworkInternetGatewayDeleteArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkInternetGatewayDeleteArgs, error) {
	args := &NetworkInternetGatewayDeleteArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkInternetGatewayListArgsFromCobraCommand parses and validates args for list.
func NewNetworkInternetGatewayListArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkInternetGatewayListArgs, error) {
	args := &NetworkInternetGatewayListArgs{}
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
func (a *NetworkInternetGatewayCreateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 1 {
		a.VPCID, a.RouterID = cobraArgs[0], cobraArgs[1]
	}
	if a.Name, err = cmd.Flags().GetString("name"); err != nil {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("region"); err == nil {
		a.Region = aruba.Region(s)
	} else {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("external-network-kind"); err == nil {
		a.ExternalNetworkKind = aruba.ExternalNetworkKind(s)
	} else {
		errs = append(errs, err)
	}
	if a.ExternalNetworkURI, err = cmd.Flags().GetString("external-network-uri"); err != nil {
		errs = append(errs, err)
	}
	if a.ExternalNetworkIP, err = cmd.Flags().GetString("external-network-ip"); err != nil {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("billing-period"); err == nil {
		a.BillingPeriod = aruba.BillingPeriod(s)
	} else {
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
func (a *NetworkInternetGatewayGetArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 2 {
		a.VPCID, a.RouterID, a.GatewayID = cobraArgs[0], cobraArgs[1], cobraArgs[2]
	}
	return nil
}

// ParseFromCobraCommand reads Cobra flags and positional args into the update args struct.
func (a *NetworkInternetGatewayUpdateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 2 {
		a.VPCID, a.RouterID, a.GatewayID = cobraArgs[0], cobraArgs[1], cobraArgs[2]
	}
	if a.Tags, err = cmd.Flags().GetStringSlice("tags"); err != nil {
		errs = append(errs, err)
	}
	a.TagsChanged = cmd.Flags().Changed("tags")
	if a.Wait, err = cmd.Flags().GetBool("wait"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the delete args struct.
func (a *NetworkInternetGatewayDeleteArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 2 {
		a.VPCID, a.RouterID, a.GatewayID = cobraArgs[0], cobraArgs[1], cobraArgs[2]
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
func (a *NetworkInternetGatewayListArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 1 {
		a.VPCID, a.RouterID = cobraArgs[0], cobraArgs[1]
	}
	a.CallOpts = listOpts(cmd)
	return nil
}

// =============================================================================
// Validate methods
// =============================================================================

// validateInternetGatewayParents checks the VPC and router IDs.
func validateInternetGatewayParents(vpcID, routerID string) []error {
	var errs []error
	if vpcID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if routerID == "" {
		errs = append(errs, errors.New("router ID is required"))
	}
	return errs
}

// Validate checks the create args for correctness.
func (a *NetworkInternetGatewayCreateArgs) Validate() error {
	errs := validateInternetGatewayParents(a.VPCID, a.RouterID)
	if err := validateNetworkV2Name(a.Name); err != nil {
		errs = append(errs, err)
	}
	if err := validateNetworkV2Region(a.Region); err != nil {
		errs = append(errs, err)
	}
	if err := validateNetworkV2BillingPeriod(a.BillingPeriod); err != nil {
		errs = append(errs, err)
	}
	if !slices.Contains(validExternalNetworkKinds, a.ExternalNetworkKind) {
		errs = append(errs, fmt.Errorf("--external-network-kind %q: must be one of %v", a.ExternalNetworkKind, validExternalNetworkKinds))
	}
	if a.ExternalNetworkKind == aruba.ExternalNetworkKindDedicated && a.ExternalNetworkURI == "" {
		errs = append(errs, errors.New("--external-network-kind Dedicated requires --external-network-uri"))
	}
	if a.ExternalNetworkKind != aruba.ExternalNetworkKindDedicated && (a.ExternalNetworkURI != "" || a.ExternalNetworkIP != "") {
		errs = append(errs, errors.New("--external-network-uri and --external-network-ip require --external-network-kind Dedicated"))
	}
	return errors.Join(errs...)
}

// Validate checks the get args for correctness.
func (a *NetworkInternetGatewayGetArgs) Validate() error {
	errs := validateInternetGatewayParents(a.VPCID, a.RouterID)
	if a.GatewayID == "" {
		errs = append(errs, errors.New("internet gateway ID is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the update args for correctness.
func (a *NetworkInternetGatewayUpdateArgs) Validate() error {
	errs := validateInternetGatewayParents(a.VPCID, a.RouterID)
	if a.GatewayID == "" {
		errs = append(errs, errors.New("internet gateway ID is required"))
	}
	if !a.TagsChanged {
		errs = append(errs, errors.New("--tags is required (the name and the external network of an internet gateway are immutable)"))
	}
	return errors.Join(errs...)
}

// Validate checks the delete args for correctness.
func (a *NetworkInternetGatewayDeleteArgs) Validate() error {
	errs := validateInternetGatewayParents(a.VPCID, a.RouterID)
	if a.GatewayID == "" {
		errs = append(errs, errors.New("internet gateway ID is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the list args for correctness.
func (a *NetworkInternetGatewayListArgs) Validate() error {
	errs := validateInternetGatewayParents(a.VPCID, a.RouterID)
	if a.ProjectID == "" {
		errs = append(errs, errors.New("project ID is required"))
	}
	return errors.Join(errs...)
}

// =============================================================================
// Operation functions
// =============================================================================

// internetGatewayExternalNetwork renders the external network of g.
func internetGatewayExternalNetwork(g *aruba.InternetGatewayV2) string {
	out := string(g.ExternalNetworkKind())
	if uri := g.ExternalNetworkURI(); uri != "" {
		out += " " + uri
	}
	if ip := g.ExternalNetworkIP(); ip != "" {
		out += " (" + ip + ")"
	}
	return out
}

// NetworkInternetGatewayCreate creates an Internet Gateway using the provided args and client.
func NetworkInternetGatewayCreate(ctx context.Context, client aruba.Client, args NetworkInternetGatewayCreateArgs) error {
	gateway := aruba.NewInternetGatewayV2().
		InRouter(routerRef(args.ProjectID, args.VPCID, args.RouterID)).
		Named(args.Name).
		BilledBy(args.BillingPeriod).
		RetaggedAs(args.Tags...)
	if args.Region != "" {
		gateway.InRegion(args.Region)
	}
	if args.ExternalNetworkKind == aruba.ExternalNetworkKindDedicated {
		gateway.OnDedicatedNetwork(aruba.URI(args.ExternalNetworkURI), args.ExternalNetworkIP)
	} else {
		gateway.OnPlatformNetwork()
	}

	created, err := client.FromNetworkV2().InternetGateways().Create(ctx, gateway)
	if err != nil {
		return fmt.Errorf("creating Internet Gateway: %w", apiErrFromV2(err))
	}
	if created == nil || created.Raw() == nil {
		fmt.Println(msgCreatedAsync("Internet Gateway", args.Name))
		return nil
	}
	fmt.Printf("\n%s\n", msgCreated("Internet Gateway", args.Name))
	printNetworkV2Summary(created)
	if args.Wait && created.ID() != "" {
		ref := internetGatewayRef(args.ProjectID, args.VPCID, args.RouterID, created.ID())
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.InternetGatewayV2, error) {
			return client.FromNetworkV2().InternetGateways().Get(ctx, ref)
		}, "Internet Gateway", args.Name)
	}
	return nil
}

// NetworkInternetGatewayGet retrieves and displays an Internet Gateway's details.
func NetworkInternetGatewayGet(ctx context.Context, client aruba.Client, args NetworkInternetGatewayGetArgs) error {
	gateway, err := client.FromNetworkV2().InternetGateways().Get(ctx, internetGatewayRef(args.ProjectID, args.VPCID, args.RouterID, args.GatewayID))
	if err != nil {
		return fmt.Errorf("getting Internet Gateway details: %w", apiErrFromV2(err))
	}
	if gateway == nil || gateway.Raw() == nil {
		fmt.Println("Internet Gateway not found or no data returned.")
		return nil
	}
	format := resolveOutputFormat()
	if format == OutputFormatJSON || format == OutputFormatYAML {
		PrintOutput(gateway, nil, nil)
		return nil
	}
	return renderGet(internetGatewayGetTmpl, internetGatewayGetView{
		networkV2View:   newNetworkV2View(gateway),
		ExternalNetwork: internetGatewayExternalNetwork(gateway),
		BillingPeriod:   string(gateway.BillingPeriod()),
	})
}

// NetworkInternetGatewayUpdate replaces the tags of an Internet Gateway (GET,
// modify, PUT). The name and the external network are sent back unchanged.
func NetworkInternetGatewayUpdate(ctx context.Context, client aruba.Client, args NetworkInternetGatewayUpdateArgs) error {
	ref := internetGatewayRef(args.ProjectID, args.VPCID, args.RouterID, args.GatewayID)
	gateway, err := client.FromNetworkV2().InternetGateways().Get(ctx, ref)
	if err != nil {
		return fmt.Errorf("getting Internet Gateway details: %w", apiErrFromV2(err))
	}
	if gateway == nil || gateway.Raw() == nil {
		return fmt.Errorf("internet gateway not found")
	}
	if args.TagsChanged {
		gateway.RetaggedAs(args.Tags...)
	}

	updated, err := client.FromNetworkV2().InternetGateways().Update(ctx, gateway)
	if err != nil {
		return fmt.Errorf("updating Internet Gateway: %w", apiErrFromV2(err))
	}
	if updated == nil || updated.Raw() == nil {
		fmt.Println(msgUpdatedAsync("Internet Gateway", args.GatewayID))
		return nil
	}
	fmt.Printf("\n%s\n", msgUpdated("Internet Gateway", args.GatewayID))
	printNetworkV2Summary(updated)
	if args.Wait {
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.InternetGatewayV2, error) {
			return client.FromNetworkV2().InternetGateways().Get(ctx, ref)
		}, "Internet Gateway", args.GatewayID)
	}
	return nil
}

// NetworkInternetGatewayDelete deletes an Internet Gateway.
func NetworkInternetGatewayDelete(ctx context.Context, client aruba.Client, args NetworkInternetGatewayDeleteArgs) error {
	if err := client.FromNetworkV2().InternetGateways().Delete(ctx, internetGatewayRef(args.ProjectID, args.VPCID, args.RouterID, args.GatewayID)); err != nil {
		return fmt.Errorf("deleting Internet Gateway: %w", apiErrFromV2(err))
	}
	fmt.Println(msgDeleted("Internet Gateway", args.GatewayID))
	return nil
}

// NetworkInternetGatewayList lists the Internet Gateways of a router.
func NetworkInternetGatewayList(ctx context.Context, client aruba.Client, args NetworkInternetGatewayListArgs) error {
	list, err := client.FromNetworkV2().InternetGateways().List(ctx, routerRef(args.ProjectID, args.VPCID, args.RouterID), args.CallOpts...)
	if err != nil {
		return fmt.Errorf("listing Internet Gateways: %w", apiErrFromV2(err))
	}
	if list == nil || len(list.Items()) == 0 {
		fmt.Println("No Internet Gateways found")
		return nil
	}
	renderList(list, networkV2Columns(
		ListColumn[*aruba.InternetGatewayV2]{TableColumn: TableColumn{Header: "EXTERNAL NETWORK", Width: 18}, Value: func(g *aruba.InternetGatewayV2) string {
			return string(g.ExternalNetworkKind())
		}},
	), list.Items(), func(g *aruba.InternetGatewayV2) bool { return g.Raw() != nil })
	return nil
}

// =============================================================================
// Run wiring functions
// =============================================================================

// NetworkInternetGatewayCreateRun is the Cobra RunE handler for Internet Gateway create.
func NetworkInternetGatewayCreateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkInternetGatewayCreateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkInternetGatewayCreate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkInternetGatewayGetRun is the Cobra RunE handler for Internet Gateway get.
func NetworkInternetGatewayGetRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkInternetGatewayGetArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkInternetGatewayGet(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkInternetGatewayUpdateRun is the Cobra RunE handler for Internet Gateway update.
func NetworkInternetGatewayUpdateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkInternetGatewayUpdateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkInternetGatewayUpdate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkInternetGatewayDeleteRun is the Cobra RunE handler for Internet Gateway delete.
// confirmDelete and --dry-run live here; the operation function is I/O-pure.
func NetworkInternetGatewayDeleteRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkInternetGatewayDeleteArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	if !args.SkipConfirm {
		ok, err := confirmDelete("Internet Gateway", args.GatewayID)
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
		if _, err := client.FromNetworkV2().InternetGateways().Get(ctx, internetGatewayRef(args.ProjectID, args.VPCID, args.RouterID, args.GatewayID)); err != nil {
			return fmt.Errorf("dry-run: Internet Gateway not found or inaccessible: %w", apiErrFromV2(err))
		}
		fmt.Println(msgDryRun("Internet Gateway", args.GatewayID))
		return nil
	}

	if err := NetworkInternetGatewayDelete(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkInternetGatewayListRun is the Cobra RunE handler for Internet Gateway list.
func NetworkInternetGatewayListRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkInternetGatewayListArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkInternetGatewayList(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}
