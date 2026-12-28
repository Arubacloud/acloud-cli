package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

func init() {

	// VPC
	networkCmd.AddCommand(vpcCmd)
	vpcCmd.AddCommand(vpcCreateCmd)
	vpcCmd.AddCommand(vpcGetCmd)
	vpcCmd.AddCommand(vpcUpdateCmd)
	vpcCmd.AddCommand(vpcDeleteCmd)
	vpcCmd.AddCommand(vpcListCmd)

	// Add flags for VPC commands
	vpcCreateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	vpcCreateCmd.Flags().String("name", "", "Name for the VPC (required, immutable)")
	vpcCreateCmd.Flags().String("cidr", "", "IPv4 address space (RFC 1918), e.g. 10.20.0.0/16 (required, immutable)")
	vpcCreateCmd.Flags().String("region", "", "Region code (e.g., ITBG-Bergamo)")
	vpcCreateCmd.Flags().Int("subnet-prefix-min", 0, "Minimum prefix length of the subnets (set together with --subnet-prefix-max and --subnet-prefix-default)")
	vpcCreateCmd.Flags().Int("subnet-prefix-max", 0, "Maximum prefix length of the subnets")
	vpcCreateCmd.Flags().Int("subnet-prefix-default", 0, "Default prefix length of the subnets")
	vpcCreateCmd.Flags().String("billing-period", string(aruba.BillingPeriodHour), "Billing period: Hour, Month, Year (the VPC is ordered at zero price)")
	vpcCreateCmd.Flags().StringSlice("tags", []string{}, "Tags (comma-separated)")
	vpcCreateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	vpcCreateCmd.MarkFlagRequired("name")
	vpcCreateCmd.MarkFlagRequired("cidr")
	vpcGetCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	vpcUpdateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	vpcUpdateCmd.Flags().StringSlice("tags", []string{}, "New tags (comma-separated, replaces the current tags)")
	vpcUpdateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	vpcDeleteCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	vpcDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
	vpcDeleteCmd.Flags().Bool("dry-run", false, "Validate resource exists without deleting")
	vpcListCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	vpcListCmd.Flags().Int32("limit", 0, "Maximum number of results to return (0 = no limit)")
	vpcListCmd.Flags().Int32("offset", 0, "Number of results to skip")

	// Set up auto-completion for resource IDs
	vpcGetCmd.ValidArgsFunction = completeVPCID
	vpcUpdateCmd.ValidArgsFunction = completeVPCID
	vpcDeleteCmd.ValidArgsFunction = completeVPCID
}

// vpcRef returns the Ref of a Network V2 VPC.
func vpcRef(projectID, vpcID string) aruba.Ref {
	return aruba.URI(networkV2Path(projectID, "vpcs", vpcID))
}

// Completion functions for network resources

func completeVPCID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	projectID, err := GetProjectID(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeNetworkV2IDs(cacheKey("vpc2", projectID), toComplete, func(ctx context.Context, c aruba.Client) ([]*aruba.VPCV2, error) {
		return listItems(c.FromNetworkV2().VPCs().List(ctx, projectRef(projectID)))
	})
}

// VPC subcommands
type vpcGetView struct {
	networkV2View
	CIDR, SubnetPrefixLength, BillingPeriod, Router, LinkedResources string
}

var vpcCmd = &cobra.Command{
	Use:   "vpc",
	Short: "Manage VPCs",
	Long:  `Perform CRUD operations on Network V2 VPCs in Aruba Cloud.`,
}

var vpcCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new VPC",
	Long: `Create a new Network V2 Virtual Private Cloud (VPC).

A VPC is the private IPv4 address space of the project. Subnets and the router
are created inside it. The name and the address space are immutable: only the
tags can be updated.`,
	Example: `  acloud network vpc create --name my-vpc --cidr 10.20.0.0/16
  acloud network vpc create --name prod-vpc --cidr 10.30.0.0/16 --region ITBG-Bergamo \
    --subnet-prefix-min 24 --subnet-prefix-max 28 --subnet-prefix-default 24 --tags env=prod`,
	Args: cobra.NoArgs,
	RunE: NetworkVPCCreateRun,
}

var vpcGetCmd = &cobra.Command{
	Use:   "get <vpc-id>",
	Short: "Get VPC details",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkVPCGetRun,
}

var vpcUpdateCmd = &cobra.Command{
	Use:   "update <vpc-id>",
	Short: "Update the tags of a VPC",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkVPCUpdateRun,
}

var vpcDeleteCmd = &cobra.Command{
	Use:   "delete <vpc-id>",
	Short: "Delete a VPC",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkVPCDeleteRun,
}

var vpcListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all VPCs",
	Args:  cobra.NoArgs,
	RunE:  NetworkVPCListRun,
}

// =============================================================================
// Args structs
// =============================================================================

// NetworkVPCCreateArgs holds the typed arguments for creating a VPC.
type NetworkVPCCreateArgs struct {
	ProjectID           string
	Name                string
	CIDR                string
	Region              aruba.Region
	SubnetPrefixMin     int
	SubnetPrefixMax     int
	SubnetPrefixDefault int
	BillingPeriod       aruba.BillingPeriod
	Tags                []string
	Wait                bool
}

// NetworkVPCGetArgs holds the typed arguments for getting a VPC.
type NetworkVPCGetArgs struct {
	ProjectID string
	ID        string
}

// NetworkVPCUpdateArgs holds the typed arguments for updating a VPC.
// Only the tags of a Network V2 VPC are modifiable.
type NetworkVPCUpdateArgs struct {
	ProjectID   string
	ID          string
	Tags        []string
	TagsChanged bool
	Wait        bool
}

// NetworkVPCDeleteArgs holds the typed arguments for deleting a VPC.
type NetworkVPCDeleteArgs struct {
	ProjectID   string
	ID          string
	DryRun      bool
	SkipConfirm bool
}

// NetworkVPCListArgs holds the typed arguments for listing VPCs.
type NetworkVPCListArgs struct {
	ProjectID string
	CallOpts  []aruba.CallOption
}

// =============================================================================
// Constructors
// =============================================================================

// NewNetworkVPCCreateArgsFromCobraCommand parses and validates args for create.
func NewNetworkVPCCreateArgsFromCobraCommand(cmd *cobra.Command) (*NetworkVPCCreateArgs, error) {
	args := &NetworkVPCCreateArgs{}
	if err := args.ParseFromCobraCommand(cmd); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkVPCGetArgsFromCobraCommand parses and validates args for get.
func NewNetworkVPCGetArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkVPCGetArgs, error) {
	args := &NetworkVPCGetArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkVPCUpdateArgsFromCobraCommand parses and validates args for update.
func NewNetworkVPCUpdateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkVPCUpdateArgs, error) {
	args := &NetworkVPCUpdateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkVPCDeleteArgsFromCobraCommand parses and validates args for delete.
func NewNetworkVPCDeleteArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkVPCDeleteArgs, error) {
	args := &NetworkVPCDeleteArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkVPCListArgsFromCobraCommand parses and validates args for list.
func NewNetworkVPCListArgsFromCobraCommand(cmd *cobra.Command) (*NetworkVPCListArgs, error) {
	args := &NetworkVPCListArgs{}
	if err := args.ParseFromCobraCommand(cmd); err != nil {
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

// ParseFromCobraCommand reads Cobra flags into the create args struct.
func (a *NetworkVPCCreateArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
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
	if a.SubnetPrefixMin, err = cmd.Flags().GetInt("subnet-prefix-min"); err != nil {
		errs = append(errs, err)
	}
	if a.SubnetPrefixMax, err = cmd.Flags().GetInt("subnet-prefix-max"); err != nil {
		errs = append(errs, err)
	}
	if a.SubnetPrefixDefault, err = cmd.Flags().GetInt("subnet-prefix-default"); err != nil {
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
func (a *NetworkVPCGetArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 0 {
		a.ID = cobraArgs[0]
	}
	return nil
}

// ParseFromCobraCommand reads Cobra flags and positional args into the update args struct.
func (a *NetworkVPCUpdateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 0 {
		a.ID = cobraArgs[0]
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
func (a *NetworkVPCDeleteArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 0 {
		a.ID = cobraArgs[0]
	}
	if a.DryRun, err = cmd.Flags().GetBool("dry-run"); err != nil {
		errs = append(errs, err)
	}
	if a.SkipConfirm, err = cmd.Flags().GetBool("yes"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags into the list args struct.
func (a *NetworkVPCListArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	a.CallOpts = listOpts(cmd)
	return nil
}

// =============================================================================
// Validate methods
// =============================================================================

// Validate checks the create args for correctness.
func (a *NetworkVPCCreateArgs) Validate() error {
	var errs []error

	if err := validateNetworkV2Name(a.Name); err != nil {
		errs = append(errs, err)
	}
	if a.CIDR == "" {
		errs = append(errs, errors.New("--cidr is required"))
	}
	if err := validateNetworkV2Region(a.Region); err != nil {
		errs = append(errs, err)
	}
	if err := validateNetworkV2BillingPeriod(a.BillingPeriod); err != nil {
		errs = append(errs, err)
	}
	set := 0
	for _, v := range []int{a.SubnetPrefixMin, a.SubnetPrefixMax, a.SubnetPrefixDefault} {
		if v < 0 || v > 32 {
			errs = append(errs, errors.New("subnet prefix lengths must be between 1 and 32"))
			break
		}
		if v > 0 {
			set++
		}
	}
	switch {
	case set != 0 && set != 3:
		errs = append(errs, errors.New("--subnet-prefix-min, --subnet-prefix-max and --subnet-prefix-default must be set together"))
	case set == 3 && (a.SubnetPrefixMin > a.SubnetPrefixMax ||
		a.SubnetPrefixDefault < a.SubnetPrefixMin || a.SubnetPrefixDefault > a.SubnetPrefixMax):
		errs = append(errs, errors.New("subnet prefix lengths must satisfy min <= default <= max"))
	}

	return errors.Join(errs...)
}

// Validate checks the get args for correctness.
func (a *NetworkVPCGetArgs) Validate() error {
	if a.ID == "" {
		return errors.New("VPC ID is required")
	}
	return nil
}

// Validate checks the update args for correctness.
func (a *NetworkVPCUpdateArgs) Validate() error {
	var errs []error
	if a.ID == "" {
		errs = append(errs, errors.New("VPC ID is required"))
	}
	if !a.TagsChanged {
		errs = append(errs, errors.New("--tags is required (the name and the address space of a VPC are immutable)"))
	}
	return errors.Join(errs...)
}

// Validate checks the delete args for correctness.
func (a *NetworkVPCDeleteArgs) Validate() error {
	if a.ID == "" {
		return errors.New("VPC ID is required")
	}
	return nil
}

// Validate checks the list args for correctness.
func (a *NetworkVPCListArgs) Validate() error {
	if a.ProjectID == "" {
		return errors.New("project ID is required")
	}
	return nil
}

// =============================================================================
// Operation functions
// =============================================================================

// NetworkVPCCreate creates a VPC using the provided args and client.
func NetworkVPCCreate(ctx context.Context, client aruba.Client, args NetworkVPCCreateArgs) error {
	vpc := aruba.NewVPCV2().
		InProject(projectRef(args.ProjectID)).
		Named(args.Name).
		WithCIDR(args.CIDR).
		BilledBy(args.BillingPeriod).
		RetaggedAs(args.Tags...)
	if args.Region != "" {
		vpc.InRegion(args.Region)
	}
	if args.SubnetPrefixMin > 0 {
		vpc.WithSubnetPrefixLength(args.SubnetPrefixMin, args.SubnetPrefixMax, args.SubnetPrefixDefault)
	}

	created, err := client.FromNetworkV2().VPCs().Create(ctx, vpc)
	if err != nil {
		return fmt.Errorf("creating VPC: %w", apiErrFromV2(err))
	}

	if created == nil || created.Raw() == nil {
		fmt.Println(msgCreatedAsync("VPC", args.Name))
		return nil
	}
	fmt.Printf("\n%s\n", msgCreated("VPC", args.Name))
	printNetworkV2Summary(created)
	fmt.Printf("CIDR:    %s\n", created.CIDR())
	if args.Wait && created.ID() != "" {
		ref := vpcRef(args.ProjectID, created.ID())
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.VPCV2, error) {
			return client.FromNetworkV2().VPCs().Get(ctx, ref)
		}, "VPC", args.Name)
	}
	return nil
}

// NetworkVPCGet retrieves and displays a VPC's details.
func NetworkVPCGet(ctx context.Context, client aruba.Client, args NetworkVPCGetArgs) error {
	vpc, err := client.FromNetworkV2().VPCs().Get(ctx, vpcRef(args.ProjectID, args.ID))
	if err != nil {
		return fmt.Errorf("getting VPC details: %w", apiErrFromV2(err))
	}
	if vpc == nil || vpc.Raw() == nil {
		fmt.Println("VPC not found or no data returned.")
		return nil
	}
	format := resolveOutputFormat()
	if format == OutputFormatJSON || format == OutputFormatYAML {
		PrintOutput(vpc, nil, nil)
		return nil
	}
	view := vpcGetView{
		networkV2View:   newNetworkV2View(vpc),
		CIDR:            vpc.CIDR(),
		BillingPeriod:   string(vpc.BillingPeriod()),
		Router:          vpc.RouterURI(),
		LinkedResources: fmt.Sprintf("%d", len(vpc.LinkedResources())),
	}
	if minLen, maxLen, defLen := vpc.SubnetPrefixLength(); minLen+maxLen+defLen > 0 {
		view.SubnetPrefixLength = fmt.Sprintf("min %d, max %d, default %d", minLen, maxLen, defLen)
	}
	return renderGet(vpcGetTmpl, view)
}

// NetworkVPCUpdate replaces the tags of a VPC (GET, modify, PUT of the full body).
func NetworkVPCUpdate(ctx context.Context, client aruba.Client, args NetworkVPCUpdateArgs) error {
	vpc, err := client.FromNetworkV2().VPCs().Get(ctx, vpcRef(args.ProjectID, args.ID))
	if err != nil {
		return fmt.Errorf("getting VPC details: %w", apiErrFromV2(err))
	}
	if vpc == nil || vpc.Raw() == nil {
		return fmt.Errorf("VPC not found")
	}
	if vpc.State() == StateInCreation {
		return fmt.Errorf("cannot update VPC while it is in 'InCreation' state. Please wait until the VPC is fully created")
	}

	vpc.RetaggedAs(args.Tags...)

	updated, err := client.FromNetworkV2().VPCs().Update(ctx, vpc)
	if err != nil {
		return fmt.Errorf("updating VPC: %w", apiErrFromV2(err))
	}
	if updated == nil || updated.Raw() == nil {
		fmt.Println(msgUpdatedAsync("VPC", args.ID))
		return nil
	}
	fmt.Printf("\n%s\n", msgUpdated("VPC", args.ID))
	printNetworkV2Summary(updated)
	if args.Wait {
		ref := vpcRef(args.ProjectID, args.ID)
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.VPCV2, error) {
			return client.FromNetworkV2().VPCs().Get(ctx, ref)
		}, "VPC", args.ID)
	}
	return nil
}

// NetworkVPCDelete deletes a VPC.
func NetworkVPCDelete(ctx context.Context, client aruba.Client, args NetworkVPCDeleteArgs) error {
	if err := client.FromNetworkV2().VPCs().Delete(ctx, vpcRef(args.ProjectID, args.ID)); err != nil {
		return fmt.Errorf("deleting VPC: %w", apiErrFromV2(err))
	}
	fmt.Println(msgDeleted("VPC", args.ID))
	return nil
}

// NetworkVPCList lists all VPCs in a project.
func NetworkVPCList(ctx context.Context, client aruba.Client, args NetworkVPCListArgs) error {
	list, err := client.FromNetworkV2().VPCs().List(ctx, projectRef(args.ProjectID), args.CallOpts...)
	if err != nil {
		return fmt.Errorf("listing VPCs: %w", apiErrFromV2(err))
	}
	if list == nil || len(list.Items()) == 0 {
		fmt.Println("No VPCs found")
		return nil
	}
	renderList(list, networkV2Columns(
		ListColumn[*aruba.VPCV2]{TableColumn: TableColumn{Header: "CIDR", Width: 18}, Value: func(v *aruba.VPCV2) string { return v.CIDR() }},
		ListColumn[*aruba.VPCV2]{TableColumn: TableColumn{Header: "REGION", Width: 15}, Value: func(v *aruba.VPCV2) string { return string(v.Region()) }},
	), list.Items(), func(v *aruba.VPCV2) bool { return v.Raw() != nil })
	return nil
}

// =============================================================================
// Run wiring functions
// =============================================================================

// NetworkVPCCreateRun is the Cobra RunE handler for VPC create.
func NetworkVPCCreateRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkVPCCreateArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkVPCCreate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkVPCGetRun is the Cobra RunE handler for VPC get.
func NetworkVPCGetRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkVPCGetArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkVPCGet(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkVPCUpdateRun is the Cobra RunE handler for VPC update.
func NetworkVPCUpdateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkVPCUpdateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkVPCUpdate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkVPCDeleteRun is the Cobra RunE handler for VPC delete.
// confirmDelete and --dry-run live here; the operation function is I/O-pure.
func NetworkVPCDeleteRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkVPCDeleteArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	if !args.SkipConfirm {
		ok, err := confirmDelete("VPC", args.ID)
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
		if _, err := client.FromNetworkV2().VPCs().Get(ctx, vpcRef(args.ProjectID, args.ID)); err != nil {
			return fmt.Errorf("dry-run: VPC not found or inaccessible: %w", apiErrFromV2(err))
		}
		fmt.Println(msgDryRun("VPC", args.ID))
		return nil
	}

	if err := NetworkVPCDelete(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkVPCListRun is the Cobra RunE handler for VPC list.
func NetworkVPCListRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkVPCListArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkVPCList(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}
