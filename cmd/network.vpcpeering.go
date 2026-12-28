package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

func init() {
	// Peering
	networkCmd.AddCommand(vpcpeeringCmd)

	vpcpeeringCmd.AddCommand(vpcpeeringCreateCmd)
	vpcpeeringCmd.AddCommand(vpcpeeringGetCmd)
	vpcpeeringCmd.AddCommand(vpcpeeringUpdateCmd)
	vpcpeeringCmd.AddCommand(vpcpeeringDeleteCmd)
	vpcpeeringCmd.AddCommand(vpcpeeringListCmd)

	// VPC Peering flags
	vpcpeeringCreateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	vpcpeeringCreateCmd.Flags().String("name", "", "VPC Peering name (required, immutable)")
	vpcpeeringCreateCmd.Flags().String("vpc-id", "", "ID of the first VPC (required)")
	vpcpeeringCreateCmd.Flags().String("peer-vpc-id", "", "ID of the second VPC (required)")
	vpcpeeringCreateCmd.Flags().String("region", "", "Region code (e.g., ITBG-Bergamo)")
	vpcpeeringCreateCmd.Flags().StringSlice("tags", []string{}, "Tags (comma-separated)")
	vpcpeeringCreateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	vpcpeeringCreateCmd.MarkFlagRequired("name")
	vpcpeeringCreateCmd.MarkFlagRequired("vpc-id")
	vpcpeeringCreateCmd.MarkFlagRequired("peer-vpc-id")

	vpcpeeringGetCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")

	vpcpeeringUpdateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	vpcpeeringUpdateCmd.Flags().StringSlice("tags", []string{}, "New tags (comma-separated, replaces the current tags)")
	vpcpeeringUpdateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")

	vpcpeeringDeleteCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	vpcpeeringDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
	vpcpeeringDeleteCmd.Flags().Bool("dry-run", false, "Validate resource exists without deleting")

	vpcpeeringListCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	vpcpeeringListCmd.Flags().Int32("limit", 0, "Maximum number of results to return (0 = no limit)")
	vpcpeeringListCmd.Flags().Int32("offset", 0, "Number of results to skip")

	vpcpeeringGetCmd.ValidArgsFunction = completeVPCPeeringID
	vpcpeeringUpdateCmd.ValidArgsFunction = completeVPCPeeringID
	vpcpeeringDeleteCmd.ValidArgsFunction = completeVPCPeeringID
}

// vpcPeeringRef returns the Ref of a Network V2 VPC peering. V2 peerings
// belong to the project, not to one of the two VPCs.
func vpcPeeringRef(projectID, peeringID string) aruba.Ref {
	return aruba.URI(networkV2Path(projectID, "vpcPeerings", peeringID))
}

func completeVPCPeeringID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	projectID, err := GetProjectID(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeNetworkV2IDs(cacheKey("vpcpeering2", projectID), toComplete, func(ctx context.Context, c aruba.Client) ([]*aruba.VPCPeeringV2, error) {
		return listItems(c.FromNetworkV2().VPCPeerings().List(ctx, projectRef(projectID)))
	})
}

type vpcPeeringGetView struct {
	networkV2View
	VPC1, VPC2 string
}

var vpcpeeringCmd = &cobra.Command{
	Use:   "vpcpeering",
	Short: "Manage VPC peerings",
	Long:  `Perform CRUD operations on Network V2 VPC peerings in Aruba Cloud.`,
}

var vpcpeeringCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new VPC peering",
	Long: `Create a peering between two Network V2 VPCs of the project.

Both VPCs need a router. The name and the two VPCs are immutable: only the tags
can be updated.`,
	Example: `  acloud network vpcpeering create --name my-peering --vpc-id <vpc-id> --peer-vpc-id <peer-vpc-id>`,
	Args:    cobra.NoArgs,
	RunE:    NetworkVPCPeeringCreateRun,
}

var vpcpeeringGetCmd = &cobra.Command{
	Use:   "get <peering-id>",
	Short: "Get VPC peering details",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkVPCPeeringGetRun,
}

var vpcpeeringListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all VPC peerings",
	Args:  cobra.NoArgs,
	RunE:  NetworkVPCPeeringListRun,
}

var vpcpeeringUpdateCmd = &cobra.Command{
	Use:   "update <peering-id>",
	Short: "Update the tags of a VPC peering",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkVPCPeeringUpdateRun,
}

var vpcpeeringDeleteCmd = &cobra.Command{
	Use:   "delete <peering-id>",
	Short: "Delete a VPC peering",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkVPCPeeringDeleteRun,
}

// =============================================================================
// Args structs
// =============================================================================

// NetworkVPCPeeringCreateArgs holds the typed arguments for creating a VPC peering.
type NetworkVPCPeeringCreateArgs struct {
	ProjectID string
	Name      string
	VPCID     string
	PeerVPCID string
	Region    aruba.Region
	Tags      []string
	Wait      bool
}

// NetworkVPCPeeringGetArgs holds the typed arguments for getting a VPC peering.
type NetworkVPCPeeringGetArgs struct {
	ProjectID string
	PeeringID string
}

// NetworkVPCPeeringUpdateArgs holds the typed arguments for updating a VPC peering.
// Only the tags of a Network V2 peering are modifiable.
type NetworkVPCPeeringUpdateArgs struct {
	ProjectID   string
	PeeringID   string
	Tags        []string
	TagsChanged bool
	Wait        bool
}

// NetworkVPCPeeringDeleteArgs holds the typed arguments for deleting a VPC peering.
type NetworkVPCPeeringDeleteArgs struct {
	ProjectID   string
	PeeringID   string
	DryRun      bool
	SkipConfirm bool
}

// NetworkVPCPeeringListArgs holds the typed arguments for listing VPC peerings.
type NetworkVPCPeeringListArgs struct {
	ProjectID string
	CallOpts  []aruba.CallOption
}

// =============================================================================
// Constructors
// =============================================================================

// NewNetworkVPCPeeringCreateArgsFromCobraCommand parses and validates args for create.
func NewNetworkVPCPeeringCreateArgsFromCobraCommand(cmd *cobra.Command) (*NetworkVPCPeeringCreateArgs, error) {
	args := &NetworkVPCPeeringCreateArgs{}
	if err := args.ParseFromCobraCommand(cmd); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkVPCPeeringGetArgsFromCobraCommand parses and validates args for get.
func NewNetworkVPCPeeringGetArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkVPCPeeringGetArgs, error) {
	args := &NetworkVPCPeeringGetArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkVPCPeeringUpdateArgsFromCobraCommand parses and validates args for update.
func NewNetworkVPCPeeringUpdateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkVPCPeeringUpdateArgs, error) {
	args := &NetworkVPCPeeringUpdateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkVPCPeeringDeleteArgsFromCobraCommand parses and validates args for delete.
func NewNetworkVPCPeeringDeleteArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkVPCPeeringDeleteArgs, error) {
	args := &NetworkVPCPeeringDeleteArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkVPCPeeringListArgsFromCobraCommand parses and validates args for list.
func NewNetworkVPCPeeringListArgsFromCobraCommand(cmd *cobra.Command) (*NetworkVPCPeeringListArgs, error) {
	args := &NetworkVPCPeeringListArgs{}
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
func (a *NetworkVPCPeeringCreateArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if a.Name, err = cmd.Flags().GetString("name"); err != nil {
		errs = append(errs, err)
	}
	if a.VPCID, err = cmd.Flags().GetString("vpc-id"); err != nil {
		errs = append(errs, err)
	}
	if a.PeerVPCID, err = cmd.Flags().GetString("peer-vpc-id"); err != nil {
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
	if a.Wait, err = cmd.Flags().GetBool("wait"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the get args struct.
func (a *NetworkVPCPeeringGetArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 0 {
		a.PeeringID = cobraArgs[0]
	}
	return nil
}

// ParseFromCobraCommand reads Cobra flags and positional args into the update args struct.
func (a *NetworkVPCPeeringUpdateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 0 {
		a.PeeringID = cobraArgs[0]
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
func (a *NetworkVPCPeeringDeleteArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 0 {
		a.PeeringID = cobraArgs[0]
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
func (a *NetworkVPCPeeringListArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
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
func (a *NetworkVPCPeeringCreateArgs) Validate() error {
	var errs []error
	if err := validateNetworkV2Name(a.Name); err != nil {
		errs = append(errs, err)
	}
	if err := validateNetworkV2Region(a.Region); err != nil {
		errs = append(errs, err)
	}
	if a.VPCID == "" {
		errs = append(errs, errors.New("--vpc-id is required"))
	}
	if a.PeerVPCID == "" {
		errs = append(errs, errors.New("--peer-vpc-id is required"))
	}
	if a.VPCID != "" && a.VPCID == a.PeerVPCID {
		errs = append(errs, errors.New("--vpc-id and --peer-vpc-id must be different VPCs"))
	}
	return errors.Join(errs...)
}

// Validate checks the get args for correctness.
func (a *NetworkVPCPeeringGetArgs) Validate() error {
	if a.PeeringID == "" {
		return errors.New("peering-id argument is required")
	}
	return nil
}

// Validate checks the update args for correctness.
func (a *NetworkVPCPeeringUpdateArgs) Validate() error {
	var errs []error
	if a.PeeringID == "" {
		errs = append(errs, errors.New("peering-id argument is required"))
	}
	if !a.TagsChanged {
		errs = append(errs, errors.New("--tags is required (the name and the VPCs of a peering are immutable)"))
	}
	return errors.Join(errs...)
}

// Validate checks the delete args for correctness.
func (a *NetworkVPCPeeringDeleteArgs) Validate() error {
	if a.PeeringID == "" {
		return errors.New("peering-id argument is required")
	}
	return nil
}

// Validate checks the list args for correctness.
func (a *NetworkVPCPeeringListArgs) Validate() error {
	if a.ProjectID == "" {
		return errors.New("project ID is required")
	}
	return nil
}

// =============================================================================
// Operation functions
// =============================================================================

// NetworkVPCPeeringCreate creates a VPC peering using the provided args and client.
func NetworkVPCPeeringCreate(ctx context.Context, client aruba.Client, args NetworkVPCPeeringCreateArgs) error {
	peering := aruba.NewVPCPeeringV2().
		InProject(projectRef(args.ProjectID)).
		Named(args.Name).
		Between(vpcRef(args.ProjectID, args.VPCID), vpcRef(args.ProjectID, args.PeerVPCID)).
		RetaggedAs(args.Tags...)
	if args.Region != "" {
		peering.InRegion(args.Region)
	}

	created, err := client.FromNetworkV2().VPCPeerings().Create(ctx, peering)
	if err != nil {
		return fmt.Errorf("creating VPC peering: %w", apiErrFromV2(err))
	}
	if created == nil || created.Raw() == nil {
		fmt.Println(msgCreatedAsync("VPC peering", args.Name))
		return nil
	}
	fmt.Printf("\n%s\n", msgCreated("VPC peering", args.Name))
	printNetworkV2Summary(created)
	if args.Wait && created.ID() != "" {
		ref := vpcPeeringRef(args.ProjectID, created.ID())
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.VPCPeeringV2, error) {
			return client.FromNetworkV2().VPCPeerings().Get(ctx, ref)
		}, "VPC peering", args.Name)
	}
	return nil
}

// NetworkVPCPeeringGet retrieves and displays a VPC peering's details.
func NetworkVPCPeeringGet(ctx context.Context, client aruba.Client, args NetworkVPCPeeringGetArgs) error {
	peering, err := client.FromNetworkV2().VPCPeerings().Get(ctx, vpcPeeringRef(args.ProjectID, args.PeeringID))
	if err != nil {
		return fmt.Errorf("getting VPC peering details: %w", apiErrFromV2(err))
	}
	if peering == nil || peering.Raw() == nil {
		fmt.Println("VPC peering not found or no data returned.")
		return nil
	}
	format := resolveOutputFormat()
	if format == OutputFormatJSON || format == OutputFormatYAML {
		PrintOutput(peering, nil, nil)
		return nil
	}
	return renderGet(vpcPeeringGetTmpl, vpcPeeringGetView{
		networkV2View: newNetworkV2View(peering),
		VPC1:          peering.VPC1URI(),
		VPC2:          peering.VPC2URI(),
	})
}

// NetworkVPCPeeringUpdate replaces the tags of a VPC peering (GET, modify, PUT).
func NetworkVPCPeeringUpdate(ctx context.Context, client aruba.Client, args NetworkVPCPeeringUpdateArgs) error {
	ref := vpcPeeringRef(args.ProjectID, args.PeeringID)
	peering, err := client.FromNetworkV2().VPCPeerings().Get(ctx, ref)
	if err != nil {
		return fmt.Errorf("getting VPC peering details: %w", apiErrFromV2(err))
	}
	if peering == nil || peering.Raw() == nil {
		return fmt.Errorf("VPC peering not found")
	}
	peering.RetaggedAs(args.Tags...)

	updated, err := client.FromNetworkV2().VPCPeerings().Update(ctx, peering)
	if err != nil {
		return fmt.Errorf("updating VPC peering: %w", apiErrFromV2(err))
	}
	if updated == nil || updated.Raw() == nil {
		fmt.Println(msgUpdatedAsync("VPC peering", args.PeeringID))
		return nil
	}
	fmt.Printf("\n%s\n", msgUpdated("VPC peering", args.PeeringID))
	printNetworkV2Summary(updated)
	if args.Wait {
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.VPCPeeringV2, error) {
			return client.FromNetworkV2().VPCPeerings().Get(ctx, ref)
		}, "VPC peering", args.PeeringID)
	}
	return nil
}

// NetworkVPCPeeringDelete deletes a VPC peering.
func NetworkVPCPeeringDelete(ctx context.Context, client aruba.Client, args NetworkVPCPeeringDeleteArgs) error {
	if err := client.FromNetworkV2().VPCPeerings().Delete(ctx, vpcPeeringRef(args.ProjectID, args.PeeringID)); err != nil {
		return fmt.Errorf("deleting VPC peering: %w", apiErrFromV2(err))
	}
	fmt.Println(msgDeleted("VPC peering", args.PeeringID))
	return nil
}

// NetworkVPCPeeringList lists the VPC peerings of a project.
func NetworkVPCPeeringList(ctx context.Context, client aruba.Client, args NetworkVPCPeeringListArgs) error {
	list, err := client.FromNetworkV2().VPCPeerings().List(ctx, projectRef(args.ProjectID), args.CallOpts...)
	if err != nil {
		return fmt.Errorf("listing VPC peerings: %w", apiErrFromV2(err))
	}
	if list == nil || len(list.Items()) == 0 {
		fmt.Println("No VPC peerings found")
		return nil
	}
	renderList(list, networkV2Columns(
		ListColumn[*aruba.VPCPeeringV2]{TableColumn: TableColumn{Header: "VPC 1", Width: 26}, Value: func(p *aruba.VPCPeeringV2) string { return extractIDFromURI(p.VPC1URI()) }},
		ListColumn[*aruba.VPCPeeringV2]{TableColumn: TableColumn{Header: "VPC 2", Width: 26}, Value: func(p *aruba.VPCPeeringV2) string { return extractIDFromURI(p.VPC2URI()) }},
	), list.Items(), func(p *aruba.VPCPeeringV2) bool { return p.Raw() != nil })
	return nil
}

// =============================================================================
// Run wiring functions
// =============================================================================

// NetworkVPCPeeringCreateRun is the Cobra RunE handler for VPC peering create.
func NetworkVPCPeeringCreateRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkVPCPeeringCreateArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkVPCPeeringCreate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkVPCPeeringGetRun is the Cobra RunE handler for VPC peering get.
func NetworkVPCPeeringGetRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkVPCPeeringGetArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkVPCPeeringGet(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkVPCPeeringUpdateRun is the Cobra RunE handler for VPC peering update.
func NetworkVPCPeeringUpdateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkVPCPeeringUpdateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkVPCPeeringUpdate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkVPCPeeringDeleteRun is the Cobra RunE handler for VPC peering delete.
// confirmDelete and --dry-run live here; the operation function is I/O-pure.
func NetworkVPCPeeringDeleteRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkVPCPeeringDeleteArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	if !args.SkipConfirm {
		ok, err := confirmDelete("VPC peering", args.PeeringID)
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
		if _, err := client.FromNetworkV2().VPCPeerings().Get(ctx, vpcPeeringRef(args.ProjectID, args.PeeringID)); err != nil {
			return fmt.Errorf("dry-run: VPC peering not found or inaccessible: %w", apiErrFromV2(err))
		}
		fmt.Println(msgDryRun("VPC peering", args.PeeringID))
		return nil
	}

	if err := NetworkVPCPeeringDelete(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkVPCPeeringListRun is the Cobra RunE handler for VPC peering list.
func NetworkVPCPeeringListRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkVPCPeeringListArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkVPCPeeringList(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}
