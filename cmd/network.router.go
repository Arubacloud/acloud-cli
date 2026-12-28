package cmd

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

// validRouterEditions is the set of Network V2 router editions.
var validRouterEditions = []aruba.RouterEdition{
	aruba.RouterEditionBasic,    // "Basic"
	aruba.RouterEditionAdvanced, // "Advanced" (not available in the first release)
}

func init() {
	// Router
	networkCmd.AddCommand(routerCmd)
	routerCmd.AddCommand(routerCreateCmd)
	routerCmd.AddCommand(routerGetCmd)
	routerCmd.AddCommand(routerUpdateCmd)
	routerCmd.AddCommand(routerDeleteCmd)
	routerCmd.AddCommand(routerListCmd)

	routerCreateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	routerCreateCmd.Flags().String("name", "", "Router name (required)")
	routerCreateCmd.Flags().String("region", "", "Region code (e.g., ITBG-Bergamo)")
	routerCreateCmd.Flags().String("edition", string(aruba.RouterEditionBasic), "Router edition: Basic or Advanced (immutable)")
	routerCreateCmd.Flags().StringSlice("tags", []string{}, "Tags (comma-separated)")
	routerCreateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	routerCreateCmd.MarkFlagRequired("name")
	routerGetCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	routerUpdateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	routerUpdateCmd.Flags().StringSlice("tags", []string{}, "New tags (comma-separated, replaces the current tags)")
	routerUpdateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	routerDeleteCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	routerDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
	routerDeleteCmd.Flags().Bool("dry-run", false, "Validate resource exists without deleting")
	routerListCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	routerListCmd.Flags().Int32("limit", 0, "Maximum number of results to return (0 = no limit)")
	routerListCmd.Flags().Int32("offset", 0, "Number of results to skip")

	routerCreateCmd.ValidArgsFunction = completeRouterCreate
	routerListCmd.ValidArgsFunction = completeRouterCreate
	routerGetCmd.ValidArgsFunction = completeRouterID
	routerUpdateCmd.ValidArgsFunction = completeRouterID
	routerDeleteCmd.ValidArgsFunction = completeRouterID
}

// routerRef returns the Ref of a Network V2 router.
func routerRef(projectID, vpcID, routerID string) aruba.Ref {
	return aruba.URI(networkV2Path(projectID, "vpcs", vpcID, "routers", routerID))
}

func completeRouterCreate(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		return completeVPCID(cmd, args, toComplete)
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func completeRouterID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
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
	return completeNetworkV2IDs(cacheKey("router2", projectID, vpcID), toComplete, func(ctx context.Context, c aruba.Client) ([]*aruba.RouterV2, error) {
		return listItems(c.FromNetworkV2().Routers().List(ctx, vpcRef(projectID, vpcID)))
	})
}

type routerGetView struct {
	networkV2View
	Edition, Subnets, InternetGateway string
}

var routerCmd = &cobra.Command{
	Use:   "router",
	Short: "Manage routers",
	Long:  `Perform CRUD operations on Network V2 routers in Aruba Cloud. A VPC has at most one router.`,
}

var routerCreateCmd = &cobra.Command{
	Use:   "create <vpc-id>",
	Short: "Create a new router",
	Long: `Create the router of a Network V2 VPC (at most one per VPC).

Subnets are connected to the router with 'acloud network subnet create/update
--router-id'; the router reaches the Internet through an Internet Gateway
('acloud network internetgateway create'). Only the Basic edition is available
in the first release.`,
	Example: `  acloud network router create <vpc-id> --name my-router
  acloud network router create <vpc-id> --name my-router --tags env=prod --wait`,
	Args: cobra.ExactArgs(1),
	RunE: NetworkRouterCreateRun,
}

var routerGetCmd = &cobra.Command{
	Use:   "get <vpc-id> <router-id>",
	Short: "Get router details",
	Args:  cobra.ExactArgs(2),
	RunE:  NetworkRouterGetRun,
}

var routerListCmd = &cobra.Command{
	Use:   "list <vpc-id>",
	Short: "List the routers of a VPC",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkRouterListRun,
}

var routerUpdateCmd = &cobra.Command{
	Use:   "update <vpc-id> <router-id>",
	Short: "Update the tags of a router",
	Args:  cobra.ExactArgs(2),
	RunE:  NetworkRouterUpdateRun,
}

var routerDeleteCmd = &cobra.Command{
	Use:   "delete <vpc-id> <router-id>",
	Short: "Delete a router",
	Args:  cobra.ExactArgs(2),
	RunE:  NetworkRouterDeleteRun,
}

// =============================================================================
// Args structs
// =============================================================================

// NetworkRouterCreateArgs holds the typed arguments for creating a router.
type NetworkRouterCreateArgs struct {
	ProjectID string
	VPCID     string
	Name      string
	Region    aruba.Region
	Edition   aruba.RouterEdition
	Tags      []string
	Wait      bool
}

// NetworkRouterGetArgs holds the typed arguments for getting a router.
type NetworkRouterGetArgs struct {
	ProjectID string
	VPCID     string
	RouterID  string
}

// NetworkRouterUpdateArgs holds the typed arguments for updating a router.
type NetworkRouterUpdateArgs struct {
	ProjectID   string
	VPCID       string
	RouterID    string
	Tags        []string
	TagsChanged bool
	Wait        bool
}

// NetworkRouterDeleteArgs holds the typed arguments for deleting a router.
type NetworkRouterDeleteArgs struct {
	ProjectID   string
	VPCID       string
	RouterID    string
	DryRun      bool
	SkipConfirm bool
}

// NetworkRouterListArgs holds the typed arguments for listing routers.
type NetworkRouterListArgs struct {
	ProjectID string
	VPCID     string
	CallOpts  []aruba.CallOption
}

// =============================================================================
// Constructors
// =============================================================================

// NewNetworkRouterCreateArgsFromCobraCommand parses and validates args for create.
func NewNetworkRouterCreateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkRouterCreateArgs, error) {
	args := &NetworkRouterCreateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkRouterGetArgsFromCobraCommand parses and validates args for get.
func NewNetworkRouterGetArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkRouterGetArgs, error) {
	args := &NetworkRouterGetArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkRouterUpdateArgsFromCobraCommand parses and validates args for update.
func NewNetworkRouterUpdateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkRouterUpdateArgs, error) {
	args := &NetworkRouterUpdateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkRouterDeleteArgsFromCobraCommand parses and validates args for delete.
func NewNetworkRouterDeleteArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkRouterDeleteArgs, error) {
	args := &NetworkRouterDeleteArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkRouterListArgsFromCobraCommand parses and validates args for list.
func NewNetworkRouterListArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkRouterListArgs, error) {
	args := &NetworkRouterListArgs{}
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
func (a *NetworkRouterCreateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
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
	if s, err := cmd.Flags().GetString("region"); err == nil {
		a.Region = aruba.Region(s)
	} else {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("edition"); err == nil {
		a.Edition = aruba.RouterEdition(s)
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
func (a *NetworkRouterGetArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 1 {
		a.VPCID, a.RouterID = cobraArgs[0], cobraArgs[1]
	}
	return nil
}

// ParseFromCobraCommand reads Cobra flags and positional args into the update args struct.
func (a *NetworkRouterUpdateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 1 {
		a.VPCID, a.RouterID = cobraArgs[0], cobraArgs[1]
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
func (a *NetworkRouterDeleteArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 1 {
		a.VPCID, a.RouterID = cobraArgs[0], cobraArgs[1]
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
func (a *NetworkRouterListArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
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

// Validate checks the create args for correctness.
func (a *NetworkRouterCreateArgs) Validate() error {
	var errs []error
	if a.VPCID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if err := validateNetworkV2Name(a.Name); err != nil {
		errs = append(errs, err)
	}
	if err := validateNetworkV2Region(a.Region); err != nil {
		errs = append(errs, err)
	}
	if !slices.Contains(validRouterEditions, a.Edition) {
		errs = append(errs, fmt.Errorf("--edition %q: must be one of %v", a.Edition, validRouterEditions))
	}
	return errors.Join(errs...)
}

// Validate checks the get args for correctness.
func (a *NetworkRouterGetArgs) Validate() error {
	var errs []error
	if a.VPCID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if a.RouterID == "" {
		errs = append(errs, errors.New("router ID is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the update args for correctness.
func (a *NetworkRouterUpdateArgs) Validate() error {
	var errs []error
	if a.VPCID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if a.RouterID == "" {
		errs = append(errs, errors.New("router ID is required"))
	}
	if !a.TagsChanged {
		errs = append(errs, errors.New("--tags is required (the name and the edition of a router are immutable)"))
	}
	return errors.Join(errs...)
}

// Validate checks the delete args for correctness.
func (a *NetworkRouterDeleteArgs) Validate() error {
	var errs []error
	if a.VPCID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if a.RouterID == "" {
		errs = append(errs, errors.New("router ID is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the list args for correctness.
func (a *NetworkRouterListArgs) Validate() error {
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

// NetworkRouterCreate creates a router using the provided args and client.
func NetworkRouterCreate(ctx context.Context, client aruba.Client, args NetworkRouterCreateArgs) error {
	router := aruba.NewRouterV2().
		InVPC(vpcRef(args.ProjectID, args.VPCID)).
		Named(args.Name).
		OfEdition(args.Edition).
		RetaggedAs(args.Tags...)
	if args.Region != "" {
		router.InRegion(args.Region)
	}

	created, err := client.FromNetworkV2().Routers().Create(ctx, router)
	if err != nil {
		return fmt.Errorf("creating router: %w", apiErrFromV2(err))
	}
	if created == nil || created.Raw() == nil {
		fmt.Println(msgCreatedAsync("Router", args.Name))
		return nil
	}
	fmt.Printf("\n%s\n", msgCreated("Router", args.Name))
	printNetworkV2Summary(created)
	if args.Wait && created.ID() != "" {
		ref := routerRef(args.ProjectID, args.VPCID, created.ID())
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.RouterV2, error) {
			return client.FromNetworkV2().Routers().Get(ctx, ref)
		}, "Router", args.Name)
	}
	return nil
}

// NetworkRouterGet retrieves and displays a router's details.
func NetworkRouterGet(ctx context.Context, client aruba.Client, args NetworkRouterGetArgs) error {
	router, err := client.FromNetworkV2().Routers().Get(ctx, routerRef(args.ProjectID, args.VPCID, args.RouterID))
	if err != nil {
		return fmt.Errorf("getting router details: %w", apiErrFromV2(err))
	}
	if router == nil || router.Raw() == nil {
		fmt.Println("Router not found or no data returned.")
		return nil
	}
	format := resolveOutputFormat()
	if format == OutputFormatJSON || format == OutputFormatYAML {
		PrintOutput(router, nil, nil)
		return nil
	}
	return renderGet(routerGetTmpl, routerGetView{
		networkV2View:   newNetworkV2View(router),
		Edition:         string(router.Edition()),
		Subnets:         formatNetworkV2List(router.SubnetURIs()),
		InternetGateway: router.InternetGatewayURI(),
	})
}

// NetworkRouterUpdate replaces the tags of a router (GET, modify, PUT). The
// name and the edition are immutable and are sent back unchanged.
func NetworkRouterUpdate(ctx context.Context, client aruba.Client, args NetworkRouterUpdateArgs) error {
	router, err := client.FromNetworkV2().Routers().Get(ctx, routerRef(args.ProjectID, args.VPCID, args.RouterID))
	if err != nil {
		return fmt.Errorf("getting router details: %w", apiErrFromV2(err))
	}
	if router == nil || router.Raw() == nil {
		return fmt.Errorf("router not found")
	}
	if args.TagsChanged {
		router.RetaggedAs(args.Tags...)
	}

	updated, err := client.FromNetworkV2().Routers().Update(ctx, router)
	if err != nil {
		return fmt.Errorf("updating router: %w", apiErrFromV2(err))
	}
	if updated == nil || updated.Raw() == nil {
		fmt.Println(msgUpdatedAsync("Router", args.RouterID))
		return nil
	}
	fmt.Printf("\n%s\n", msgUpdated("Router", args.RouterID))
	printNetworkV2Summary(updated)
	if args.Wait {
		ref := routerRef(args.ProjectID, args.VPCID, args.RouterID)
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.RouterV2, error) {
			return client.FromNetworkV2().Routers().Get(ctx, ref)
		}, "Router", args.RouterID)
	}
	return nil
}

// NetworkRouterDelete deletes a router.
func NetworkRouterDelete(ctx context.Context, client aruba.Client, args NetworkRouterDeleteArgs) error {
	if err := client.FromNetworkV2().Routers().Delete(ctx, routerRef(args.ProjectID, args.VPCID, args.RouterID)); err != nil {
		return fmt.Errorf("deleting router: %w", apiErrFromV2(err))
	}
	fmt.Println(msgDeleted("Router", args.RouterID))
	return nil
}

// NetworkRouterList lists the routers of a VPC.
func NetworkRouterList(ctx context.Context, client aruba.Client, args NetworkRouterListArgs) error {
	list, err := client.FromNetworkV2().Routers().List(ctx, vpcRef(args.ProjectID, args.VPCID), args.CallOpts...)
	if err != nil {
		return fmt.Errorf("listing routers: %w", apiErrFromV2(err))
	}
	if list == nil || len(list.Items()) == 0 {
		fmt.Println("No routers found")
		return nil
	}
	renderList(list, networkV2Columns(
		ListColumn[*aruba.RouterV2]{TableColumn: TableColumn{Header: "EDITION", Width: 10}, Value: func(r *aruba.RouterV2) string { return string(r.Edition()) }},
		ListColumn[*aruba.RouterV2]{TableColumn: TableColumn{Header: "SUBNETS", Width: 8}, Value: func(r *aruba.RouterV2) string { return fmt.Sprintf("%d", len(r.SubnetURIs())) }},
	), list.Items(), func(r *aruba.RouterV2) bool { return r.Raw() != nil })
	return nil
}

// =============================================================================
// Run wiring functions
// =============================================================================

// NetworkRouterCreateRun is the Cobra RunE handler for router create.
func NetworkRouterCreateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkRouterCreateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkRouterCreate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkRouterGetRun is the Cobra RunE handler for router get.
func NetworkRouterGetRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkRouterGetArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkRouterGet(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkRouterUpdateRun is the Cobra RunE handler for router update.
func NetworkRouterUpdateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkRouterUpdateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkRouterUpdate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkRouterDeleteRun is the Cobra RunE handler for router delete.
// confirmDelete and --dry-run live here; the operation function is I/O-pure.
func NetworkRouterDeleteRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkRouterDeleteArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	if !args.SkipConfirm {
		ok, err := confirmDelete("router", args.RouterID)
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
		if _, err := client.FromNetworkV2().Routers().Get(ctx, routerRef(args.ProjectID, args.VPCID, args.RouterID)); err != nil {
			return fmt.Errorf("dry-run: router not found or inaccessible: %w", apiErrFromV2(err))
		}
		fmt.Println(msgDryRun("router", args.RouterID))
		return nil
	}

	if err := NetworkRouterDelete(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkRouterListRun is the Cobra RunE handler for router list.
func NetworkRouterListRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkRouterListArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkRouterList(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}
