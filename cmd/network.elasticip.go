package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

func init() {
	// ElasticIP
	networkCmd.AddCommand(elasticipCmd)

	elasticipCmd.AddCommand(elasticipCreateCmd)
	elasticipCmd.AddCommand(elasticipGetCmd)
	elasticipCmd.AddCommand(elasticipUpdateCmd)
	elasticipCmd.AddCommand(elasticipDeleteCmd)
	elasticipCmd.AddCommand(elasticipListCmd)

	// Add flags for Elastic IP commands
	elasticipCreateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	elasticipCreateCmd.Flags().String("name", "", "Name for the Elastic IP (required)")
	elasticipCreateCmd.Flags().String("region", "", "Region code (e.g., ITBG-Bergamo)")
	elasticipCreateCmd.Flags().String("vpc-id", "", "ID of the VPC of the Internet Gateway (required)")
	elasticipCreateCmd.Flags().String("router-id", "", "ID of the router of the Internet Gateway (required)")
	elasticipCreateCmd.Flags().String("internet-gateway-id", "", "ID of the Internet Gateway the IP is allocated on (required, immutable)")
	elasticipCreateCmd.Flags().String("network-interface-id", "", "ID of the Network Interface to associate (optional)")
	elasticipCreateCmd.Flags().String("billing-period", string(aruba.BillingPeriodHour), "Billing period: Hour, Month, Year")
	elasticipCreateCmd.Flags().StringSlice("tags", []string{}, "Tags (comma-separated)")
	elasticipCreateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	elasticipCreateCmd.MarkFlagRequired("name")
	elasticipCreateCmd.MarkFlagRequired("vpc-id")
	elasticipCreateCmd.MarkFlagRequired("router-id")
	elasticipCreateCmd.MarkFlagRequired("internet-gateway-id")
	elasticipGetCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	elasticipUpdateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	elasticipUpdateCmd.Flags().StringSlice("tags", []string{}, "New tags (comma-separated, replaces the current tags)")
	elasticipUpdateCmd.Flags().String("network-interface-id", "", "Associate the Elastic IP with this Network Interface")
	elasticipUpdateCmd.Flags().Bool("disassociate", false, "Disassociate the Elastic IP from its Network Interface")
	elasticipUpdateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	elasticipDeleteCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	elasticipDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
	elasticipDeleteCmd.Flags().Bool("dry-run", false, "Validate resource exists without deleting")
	elasticipListCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	elasticipListCmd.Flags().Int32("limit", 0, "Maximum number of results to return (0 = no limit)")
	elasticipListCmd.Flags().Int32("offset", 0, "Number of results to skip")

	// Set up auto-completion for resource IDs
	elasticipGetCmd.ValidArgsFunction = completeElasticIPID
	elasticipUpdateCmd.ValidArgsFunction = completeElasticIPID
	elasticipDeleteCmd.ValidArgsFunction = completeElasticIPID
}

// elasticIPRef returns the Ref of a Network V2 Elastic IP.
func elasticIPRef(projectID, eipID string) aruba.Ref {
	return aruba.URI(networkV2Path(projectID, "elasticIps", eipID))
}

func completeElasticIPID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	projectID, err := GetProjectID(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeNetworkV2IDs(cacheKey("elasticip2", projectID), toComplete, func(ctx context.Context, c aruba.Client) ([]*aruba.ElasticIPV2, error) {
		return listItems(c.FromNetworkV2().ElasticIPs().List(ctx, projectRef(projectID)))
	})
}

type elasticIPGetView struct {
	networkV2View
	Address, InternetGateway, Interface, BillingPeriod string
}

var elasticipCmd = &cobra.Command{
	Use:   "elasticip",
	Short: "Manage Elastic IPs",
	Long:  `Perform CRUD operations on Network V2 Elastic IPs in Aruba Cloud.`,
}

var elasticipCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new Elastic IP",
	Long: `Create a Network V2 Elastic IP on an Internet Gateway (paid hourly).

The Internet Gateway is immutable and is identified by --vpc-id, --router-id
and --internet-gateway-id. The IP can be associated with a Network Interface
at creation (--network-interface-id) or later with 'update'.`,
	Example: `  acloud network elasticip create --name my-eip \
    --vpc-id <vpc-id> --router-id <router-id> --internet-gateway-id <igw-id>

  acloud network elasticip create --name web-eip \
    --vpc-id <vpc-id> --router-id <router-id> --internet-gateway-id <igw-id> \
    --network-interface-id <nic-id>`,
	Args: cobra.NoArgs,
	RunE: NetworkElasticIPCreateRun,
}

var elasticipListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all Elastic IPs",
	Args:  cobra.NoArgs,
	RunE:  NetworkElasticIPListRun,
}

var elasticipGetCmd = &cobra.Command{
	Use:   "get <elastic-ip-id>",
	Short: "Get Elastic IP details",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkElasticIPGetRun,
}

var elasticipUpdateCmd = &cobra.Command{
	Use:   "update <elastic-ip-id>",
	Short: "Update an Elastic IP",
	Long: `Update the tags or the association of a Network V2 Elastic IP. The name
and the Internet Gateway cannot be changed.

Without --network-interface-id or --disassociate the current association is
left unchanged.`,
	Example: `  acloud network elasticip update <eip-id> --tags env=prod
  acloud network elasticip update <eip-id> --network-interface-id <nic-id>
  acloud network elasticip update <eip-id> --disassociate`,
	Args: cobra.ExactArgs(1),
	RunE: NetworkElasticIPUpdateRun,
}

var elasticipDeleteCmd = &cobra.Command{
	Use:   "delete <elastic-ip-id>",
	Short: "Delete an Elastic IP",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkElasticIPDeleteRun,
}

// =============================================================================
// Args structs
// =============================================================================

// NetworkElasticIPCreateArgs holds the typed arguments for creating an Elastic IP.
type NetworkElasticIPCreateArgs struct {
	ProjectID          string
	Name               string
	Region             aruba.Region
	VPCID              string
	RouterID           string
	InternetGatewayID  string
	NetworkInterfaceID string
	BillingPeriod      aruba.BillingPeriod
	Tags               []string
	Wait               bool
}

// NetworkElasticIPGetArgs holds the typed arguments for getting an Elastic IP.
type NetworkElasticIPGetArgs struct {
	ProjectID string
	ID        string
}

// NetworkElasticIPUpdateArgs holds the typed arguments for updating an Elastic IP.
type NetworkElasticIPUpdateArgs struct {
	ProjectID          string
	ID                 string
	Tags               []string
	TagsChanged        bool
	NetworkInterfaceID string
	Disassociate       bool
	Wait               bool
}

// NetworkElasticIPDeleteArgs holds the typed arguments for deleting an Elastic IP.
type NetworkElasticIPDeleteArgs struct {
	ProjectID   string
	ID          string
	DryRun      bool
	SkipConfirm bool
}

// NetworkElasticIPListArgs holds the typed arguments for listing Elastic IPs.
type NetworkElasticIPListArgs struct {
	ProjectID string
	CallOpts  []aruba.CallOption
}

// =============================================================================
// Constructors
// =============================================================================

// NewNetworkElasticIPCreateArgsFromCobraCommand parses and validates args for create.
func NewNetworkElasticIPCreateArgsFromCobraCommand(cmd *cobra.Command) (*NetworkElasticIPCreateArgs, error) {
	args := &NetworkElasticIPCreateArgs{}
	if err := args.ParseFromCobraCommand(cmd); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkElasticIPGetArgsFromCobraCommand parses and validates args for get.
func NewNetworkElasticIPGetArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkElasticIPGetArgs, error) {
	args := &NetworkElasticIPGetArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkElasticIPUpdateArgsFromCobraCommand parses and validates args for update.
func NewNetworkElasticIPUpdateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkElasticIPUpdateArgs, error) {
	args := &NetworkElasticIPUpdateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkElasticIPDeleteArgsFromCobraCommand parses and validates args for delete.
func NewNetworkElasticIPDeleteArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkElasticIPDeleteArgs, error) {
	args := &NetworkElasticIPDeleteArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkElasticIPListArgsFromCobraCommand parses and validates args for list.
func NewNetworkElasticIPListArgsFromCobraCommand(cmd *cobra.Command) (*NetworkElasticIPListArgs, error) {
	args := &NetworkElasticIPListArgs{}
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
func (a *NetworkElasticIPCreateArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if a.Name, err = cmd.Flags().GetString("name"); err != nil {
		errs = append(errs, err)
	}
	if s, err := cmd.Flags().GetString("region"); err == nil {
		a.Region = aruba.Region(s)
	} else {
		errs = append(errs, err)
	}
	if a.VPCID, err = cmd.Flags().GetString("vpc-id"); err != nil {
		errs = append(errs, err)
	}
	if a.RouterID, err = cmd.Flags().GetString("router-id"); err != nil {
		errs = append(errs, err)
	}
	if a.InternetGatewayID, err = cmd.Flags().GetString("internet-gateway-id"); err != nil {
		errs = append(errs, err)
	}
	if a.NetworkInterfaceID, err = cmd.Flags().GetString("network-interface-id"); err != nil {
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
func (a *NetworkElasticIPGetArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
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
func (a *NetworkElasticIPUpdateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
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
	if a.NetworkInterfaceID, err = cmd.Flags().GetString("network-interface-id"); err != nil {
		errs = append(errs, err)
	}
	if a.Disassociate, err = cmd.Flags().GetBool("disassociate"); err != nil {
		errs = append(errs, err)
	}
	if a.Wait, err = cmd.Flags().GetBool("wait"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the delete args struct.
func (a *NetworkElasticIPDeleteArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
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
func (a *NetworkElasticIPListArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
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
func (a *NetworkElasticIPCreateArgs) Validate() error {
	var errs []error
	if err := validateNetworkV2Name(a.Name); err != nil {
		errs = append(errs, err)
	}
	if err := validateNetworkV2Region(a.Region); err != nil {
		errs = append(errs, err)
	}
	if err := validateNetworkV2BillingPeriod(a.BillingPeriod); err != nil {
		errs = append(errs, err)
	}
	if a.VPCID == "" {
		errs = append(errs, errors.New("--vpc-id is required"))
	}
	if a.RouterID == "" {
		errs = append(errs, errors.New("--router-id is required"))
	}
	if a.InternetGatewayID == "" {
		errs = append(errs, errors.New("--internet-gateway-id is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the get args for correctness.
func (a *NetworkElasticIPGetArgs) Validate() error {
	if a.ID == "" {
		return errors.New("elastic IP ID is required")
	}
	return nil
}

// Validate checks the update args for correctness.
func (a *NetworkElasticIPUpdateArgs) Validate() error {
	var errs []error
	if a.ID == "" {
		errs = append(errs, errors.New("elastic IP ID is required"))
	}
	if !a.TagsChanged && a.NetworkInterfaceID == "" && !a.Disassociate {
		errs = append(errs, errors.New("at least one of --tags, --network-interface-id or --disassociate must be provided"))
	}
	if a.NetworkInterfaceID != "" && a.Disassociate {
		errs = append(errs, errors.New("--network-interface-id and --disassociate are mutually exclusive"))
	}
	return errors.Join(errs...)
}

// Validate checks the delete args for correctness.
func (a *NetworkElasticIPDeleteArgs) Validate() error {
	if a.ID == "" {
		return errors.New("elastic IP ID is required")
	}
	return nil
}

// Validate checks the list args for correctness.
func (a *NetworkElasticIPListArgs) Validate() error {
	if a.ProjectID == "" {
		return errors.New("project ID is required")
	}
	return nil
}

// =============================================================================
// Operation functions
// =============================================================================

// NetworkElasticIPCreate creates an Elastic IP using the provided args and client.
func NetworkElasticIPCreate(ctx context.Context, client aruba.Client, args NetworkElasticIPCreateArgs) error {
	eip := aruba.NewElasticIPV2().
		InProject(projectRef(args.ProjectID)).
		Named(args.Name).
		ViaInternetGateway(internetGatewayRef(args.ProjectID, args.VPCID, args.RouterID, args.InternetGatewayID)).
		BilledBy(args.BillingPeriod).
		RetaggedAs(args.Tags...)
	if args.Region != "" {
		eip.InRegion(args.Region)
	}
	if args.NetworkInterfaceID != "" {
		eip.AssociatedWith(networkInterfaceRef(args.ProjectID, args.NetworkInterfaceID))
	}

	created, err := client.FromNetworkV2().ElasticIPs().Create(ctx, eip)
	if err != nil {
		return fmt.Errorf("creating Elastic IP: %w", apiErrFromV2(err))
	}
	if created == nil || created.Raw() == nil {
		fmt.Println(msgCreatedAsync("Elastic IP", args.Name))
		return nil
	}
	fmt.Printf("\n%s\n", msgCreated("Elastic IP", args.Name))
	printNetworkV2Summary(created)
	if addr := created.Address(); addr != "" {
		fmt.Printf("Address: %s\n", addr)
	}
	if args.Wait && created.ID() != "" {
		ref := elasticIPRef(args.ProjectID, created.ID())
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.ElasticIPV2, error) {
			return client.FromNetworkV2().ElasticIPs().Get(ctx, ref)
		}, "Elastic IP", args.Name)
	}
	return nil
}

// NetworkElasticIPGet retrieves and displays an Elastic IP's details.
func NetworkElasticIPGet(ctx context.Context, client aruba.Client, args NetworkElasticIPGetArgs) error {
	eip, err := client.FromNetworkV2().ElasticIPs().Get(ctx, elasticIPRef(args.ProjectID, args.ID))
	if err != nil {
		return fmt.Errorf("getting Elastic IP details: %w", apiErrFromV2(err))
	}
	if eip == nil || eip.Raw() == nil {
		fmt.Println("Elastic IP not found or no data returned.")
		return nil
	}
	format := resolveOutputFormat()
	if format == OutputFormatJSON || format == OutputFormatYAML {
		PrintOutput(eip, nil, nil)
		return nil
	}
	return renderGet(elasticIPGetTmpl, elasticIPGetView{
		networkV2View:   newNetworkV2View(eip),
		Address:         eip.Address(),
		InternetGateway: eip.InternetGatewayURI(),
		Interface:       eip.AssociatedInterfaceURI(),
		BillingPeriod:   string(eip.BillingPeriod()),
	})
}

// NetworkElasticIPUpdate updates an Elastic IP (GET, modify, PUT of the full
// body). The association is changed only when --network-interface-id or
// --disassociate is given: an update of the tags keeps it as it is.
func NetworkElasticIPUpdate(ctx context.Context, client aruba.Client, args NetworkElasticIPUpdateArgs) error {
	ref := elasticIPRef(args.ProjectID, args.ID)
	eip, err := client.FromNetworkV2().ElasticIPs().Get(ctx, ref)
	if err != nil {
		return fmt.Errorf("getting Elastic IP details: %w", apiErrFromV2(err))
	}
	if eip == nil || eip.Raw() == nil {
		return fmt.Errorf("elastic IP not found")
	}
	if eip.State() == StateInCreation {
		return fmt.Errorf("cannot update Elastic IP while it is in 'InCreation' state. Please wait until the Elastic IP is fully created")
	}
	if args.TagsChanged {
		eip.RetaggedAs(args.Tags...)
	}
	switch {
	case args.NetworkInterfaceID != "":
		eip.AssociatedWith(networkInterfaceRef(args.ProjectID, args.NetworkInterfaceID))
	case args.Disassociate:
		eip.Disassociated()
	}

	updated, err := client.FromNetworkV2().ElasticIPs().Update(ctx, eip)
	if err != nil {
		return fmt.Errorf("updating Elastic IP: %w", apiErrFromV2(err))
	}
	if updated == nil || updated.Raw() == nil {
		fmt.Println(msgUpdatedAsync("Elastic IP", args.ID))
		return nil
	}
	fmt.Printf("\n%s\n", msgUpdated("Elastic IP", args.ID))
	printNetworkV2Summary(updated)
	if args.Wait {
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.ElasticIPV2, error) {
			return client.FromNetworkV2().ElasticIPs().Get(ctx, ref)
		}, "Elastic IP", args.ID)
	}
	return nil
}

// NetworkElasticIPDelete deletes an Elastic IP.
func NetworkElasticIPDelete(ctx context.Context, client aruba.Client, args NetworkElasticIPDeleteArgs) error {
	if err := client.FromNetworkV2().ElasticIPs().Delete(ctx, elasticIPRef(args.ProjectID, args.ID)); err != nil {
		return fmt.Errorf("deleting Elastic IP: %w", apiErrFromV2(err))
	}
	fmt.Println(msgDeleted("Elastic IP", args.ID))
	return nil
}

// NetworkElasticIPList lists the Elastic IPs of a project.
func NetworkElasticIPList(ctx context.Context, client aruba.Client, args NetworkElasticIPListArgs) error {
	list, err := client.FromNetworkV2().ElasticIPs().List(ctx, projectRef(args.ProjectID), args.CallOpts...)
	if err != nil {
		return fmt.Errorf("listing Elastic IPs: %w", apiErrFromV2(err))
	}
	if list == nil || len(list.Items()) == 0 {
		fmt.Println("No Elastic IPs found")
		return nil
	}
	renderList(list, networkV2Columns(
		ListColumn[*aruba.ElasticIPV2]{TableColumn: TableColumn{Header: "ADDRESS", Width: 16}, Value: func(e *aruba.ElasticIPV2) string { return e.Address() }},
		ListColumn[*aruba.ElasticIPV2]{TableColumn: TableColumn{Header: "INTERFACE", Width: 26}, Value: func(e *aruba.ElasticIPV2) string {
			if uri := e.AssociatedInterfaceURI(); uri != "" {
				return extractIDFromURI(uri)
			}
			return ""
		}},
	), list.Items(), func(e *aruba.ElasticIPV2) bool { return e.Raw() != nil })
	return nil
}

// =============================================================================
// Run wiring functions
// =============================================================================

// NetworkElasticIPCreateRun is the Cobra RunE handler for Elastic IP create.
func NetworkElasticIPCreateRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkElasticIPCreateArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkElasticIPCreate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkElasticIPGetRun is the Cobra RunE handler for Elastic IP get.
func NetworkElasticIPGetRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkElasticIPGetArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkElasticIPGet(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkElasticIPUpdateRun is the Cobra RunE handler for Elastic IP update.
func NetworkElasticIPUpdateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkElasticIPUpdateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkElasticIPUpdate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkElasticIPDeleteRun is the Cobra RunE handler for Elastic IP delete.
// confirmDelete and --dry-run live here; the operation function is I/O-pure.
func NetworkElasticIPDeleteRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkElasticIPDeleteArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	if !args.SkipConfirm {
		ok, err := confirmDelete("Elastic IP", args.ID)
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
		if _, err := client.FromNetworkV2().ElasticIPs().Get(ctx, elasticIPRef(args.ProjectID, args.ID)); err != nil {
			return fmt.Errorf("dry-run: Elastic IP not found or inaccessible: %w", apiErrFromV2(err))
		}
		fmt.Println(msgDryRun("Elastic IP", args.ID))
		return nil
	}

	if err := NetworkElasticIPDelete(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkElasticIPListRun is the Cobra RunE handler for Elastic IP list.
func NetworkElasticIPListRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkElasticIPListArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkElasticIPList(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}
