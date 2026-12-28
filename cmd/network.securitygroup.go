package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

type securityGroupGetView struct {
	networkV2View
	Stateful string
}

// securityGroupRef returns the Ref of a Network V2 Security Group. V2 Security
// Groups belong to the project, not to a VPC.
func securityGroupRef(projectID, sgID string) aruba.Ref {
	return aruba.URI(networkV2Path(projectID, "securityGroups", sgID))
}

func init() {
	// SecurityGroup
	networkCmd.AddCommand(securitygroupCmd)
	securitygroupCmd.AddCommand(securitygroupCreateCmd)
	securitygroupCmd.AddCommand(securitygroupGetCmd)
	securitygroupCmd.AddCommand(securitygroupUpdateCmd)
	securitygroupCmd.AddCommand(securitygroupDeleteCmd)
	securitygroupCmd.AddCommand(securitygroupListCmd)

	// SecurityGroup flags
	securitygroupCreateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	securitygroupCreateCmd.Flags().String("name", "", "Security group name (required)")
	securitygroupCreateCmd.Flags().String("region", "", "Region code (e.g., ITBG-Bergamo)")
	securitygroupCreateCmd.Flags().StringSlice("tags", []string{}, "Tags (comma-separated)")
	securitygroupCreateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	securitygroupCreateCmd.MarkFlagRequired("name")
	securitygroupGetCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	securitygroupUpdateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	securitygroupUpdateCmd.Flags().String("name", "", "New name for the security group")
	securitygroupUpdateCmd.Flags().StringSlice("tags", []string{}, "New tags (comma-separated, replaces the current tags)")
	securitygroupUpdateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	securitygroupDeleteCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	securitygroupDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
	securitygroupDeleteCmd.Flags().Bool("dry-run", false, "Validate resource exists without deleting")
	securitygroupListCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	securitygroupListCmd.Flags().Int32("limit", 0, "Maximum number of results to return (0 = no limit)")
	securitygroupListCmd.Flags().Int32("offset", 0, "Number of results to skip")

	securitygroupGetCmd.ValidArgsFunction = completeSecurityGroupID
	securitygroupUpdateCmd.ValidArgsFunction = completeSecurityGroupID
	securitygroupDeleteCmd.ValidArgsFunction = completeSecurityGroupID
}

func completeSecurityGroupID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	projectID, err := GetProjectID(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeNetworkV2IDs(cacheKey("securitygroup2", projectID), toComplete, func(ctx context.Context, c aruba.Client) ([]*aruba.SecurityGroupV2, error) {
		return listItems(c.FromNetworkV2().SecurityGroups().List(ctx, projectRef(projectID)))
	})
}

var securitygroupCmd = &cobra.Command{
	Use:   "securitygroup",
	Short: "Manage security groups",
	Long:  `Perform CRUD operations on Network V2 security groups in Aruba Cloud. Security groups belong to the project, not to a VPC.`,
}

var securitygroupCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new security group",
	Long: `Create a new Network V2 security group in the project.

Security groups are project-level (not tied to a VPC) and are attached to
Network Interfaces. Rules are managed with 'acloud network securityrule'.`,
	Example: `  acloud network securitygroup create --name my-sg
  acloud network securitygroup create --name web-sg --tags env=prod,tier=web`,
	Args: cobra.NoArgs,
	RunE: NetworkSecurityGroupCreateRun,
}

var securitygroupGetCmd = &cobra.Command{
	Use:   "get <securitygroup-id>",
	Short: "Get security group details",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkSecurityGroupGetRun,
}

var securitygroupListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all security groups",
	Args:  cobra.NoArgs,
	RunE:  NetworkSecurityGroupListRun,
}

var securitygroupUpdateCmd = &cobra.Command{
	Use:   "update <securitygroup-id>",
	Short: "Update a security group",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkSecurityGroupUpdateRun,
}

var securitygroupDeleteCmd = &cobra.Command{
	Use:   "delete <securitygroup-id>",
	Short: "Delete a security group",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkSecurityGroupDeleteRun,
}

// =============================================================================
// Args structs
// =============================================================================

// NetworkSecurityGroupCreateArgs holds the typed arguments for creating a security group.
type NetworkSecurityGroupCreateArgs struct {
	ProjectID string
	Name      string
	Region    aruba.Region
	Tags      []string
	Wait      bool
}

// NetworkSecurityGroupGetArgs holds the typed arguments for getting a security group.
type NetworkSecurityGroupGetArgs struct {
	ProjectID string
	SGID      string
}

// NetworkSecurityGroupUpdateArgs holds the typed arguments for updating a security group.
type NetworkSecurityGroupUpdateArgs struct {
	ProjectID   string
	SGID        string
	Name        string
	Tags        []string
	TagsChanged bool
	Wait        bool
}

// NetworkSecurityGroupDeleteArgs holds the typed arguments for deleting a security group.
type NetworkSecurityGroupDeleteArgs struct {
	ProjectID   string
	SGID        string
	DryRun      bool
	SkipConfirm bool
}

// NetworkSecurityGroupListArgs holds the typed arguments for listing security groups.
type NetworkSecurityGroupListArgs struct {
	ProjectID string
	CallOpts  []aruba.CallOption
}

// =============================================================================
// Constructors
// =============================================================================

// NewNetworkSecurityGroupCreateArgsFromCobraCommand parses and validates args for create.
func NewNetworkSecurityGroupCreateArgsFromCobraCommand(cmd *cobra.Command) (*NetworkSecurityGroupCreateArgs, error) {
	args := &NetworkSecurityGroupCreateArgs{}
	if err := args.ParseFromCobraCommand(cmd); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSecurityGroupGetArgsFromCobraCommand parses and validates args for get.
func NewNetworkSecurityGroupGetArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSecurityGroupGetArgs, error) {
	args := &NetworkSecurityGroupGetArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSecurityGroupUpdateArgsFromCobraCommand parses and validates args for update.
func NewNetworkSecurityGroupUpdateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSecurityGroupUpdateArgs, error) {
	args := &NetworkSecurityGroupUpdateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSecurityGroupDeleteArgsFromCobraCommand parses and validates args for delete.
func NewNetworkSecurityGroupDeleteArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkSecurityGroupDeleteArgs, error) {
	args := &NetworkSecurityGroupDeleteArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkSecurityGroupListArgsFromCobraCommand parses and validates args for list.
func NewNetworkSecurityGroupListArgsFromCobraCommand(cmd *cobra.Command) (*NetworkSecurityGroupListArgs, error) {
	args := &NetworkSecurityGroupListArgs{}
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
func (a *NetworkSecurityGroupCreateArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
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
	if a.Tags, err = cmd.Flags().GetStringSlice("tags"); err != nil {
		errs = append(errs, err)
	}
	if a.Wait, err = cmd.Flags().GetBool("wait"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the get args struct.
func (a *NetworkSecurityGroupGetArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var err error
	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		return err
	}
	if len(cobraArgs) > 0 {
		a.SGID = cobraArgs[0]
	}
	return nil
}

// ParseFromCobraCommand reads Cobra flags and positional args into the update args struct.
func (a *NetworkSecurityGroupUpdateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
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
func (a *NetworkSecurityGroupDeleteArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
	var errs []error
	var err error

	if a.ProjectID, err = GetProjectID(cmd); err != nil {
		errs = append(errs, err)
	}
	if len(cobraArgs) > 0 {
		a.SGID = cobraArgs[0]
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
func (a *NetworkSecurityGroupListArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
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
func (a *NetworkSecurityGroupCreateArgs) Validate() error {
	var errs []error
	if err := validateNetworkV2Name(a.Name); err != nil {
		errs = append(errs, err)
	}
	if err := validateNetworkV2Region(a.Region); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// Validate checks the get args for correctness.
func (a *NetworkSecurityGroupGetArgs) Validate() error {
	if a.SGID == "" {
		return errors.New("securitygroup-id argument is required")
	}
	return nil
}

// Validate checks the update args for correctness.
func (a *NetworkSecurityGroupUpdateArgs) Validate() error {
	var errs []error
	if a.SGID == "" {
		errs = append(errs, errors.New("securitygroup-id argument is required"))
	}
	if a.Name == "" && !a.TagsChanged {
		errs = append(errs, errors.New("at least one of --name or --tags must be provided"))
	}
	if a.Name != "" {
		if err := validateNetworkV2Name(a.Name); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Validate checks the delete args for correctness.
func (a *NetworkSecurityGroupDeleteArgs) Validate() error {
	if a.SGID == "" {
		return errors.New("securitygroup-id argument is required")
	}
	return nil
}

// Validate checks the list args for correctness.
func (a *NetworkSecurityGroupListArgs) Validate() error {
	if a.ProjectID == "" {
		return errors.New("project ID is required")
	}
	return nil
}

// =============================================================================
// Operation functions
// =============================================================================

// NetworkSecurityGroupCreate creates a security group using the provided args and client.
func NetworkSecurityGroupCreate(ctx context.Context, client aruba.Client, args NetworkSecurityGroupCreateArgs) error {
	sg := aruba.NewSecurityGroupV2().
		InProject(projectRef(args.ProjectID)).
		Named(args.Name).
		RetaggedAs(args.Tags...)
	if args.Region != "" {
		sg.InRegion(args.Region)
	}

	created, err := client.FromNetworkV2().SecurityGroups().Create(ctx, sg)
	if err != nil {
		return fmt.Errorf("creating security group: %w", apiErrFromV2(err))
	}
	if created == nil || created.Raw() == nil {
		fmt.Println(msgCreatedAsync("Security group", args.Name))
		return nil
	}
	fmt.Printf("\n%s\n", msgCreated("Security group", args.Name))
	printNetworkV2Summary(created)
	if args.Wait && created.ID() != "" {
		ref := securityGroupRef(args.ProjectID, created.ID())
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.SecurityGroupV2, error) {
			return client.FromNetworkV2().SecurityGroups().Get(ctx, ref)
		}, "Security group", args.Name)
	}
	return nil
}

// NetworkSecurityGroupGet retrieves and displays a security group's details.
func NetworkSecurityGroupGet(ctx context.Context, client aruba.Client, args NetworkSecurityGroupGetArgs) error {
	sg, err := client.FromNetworkV2().SecurityGroups().Get(ctx, securityGroupRef(args.ProjectID, args.SGID))
	if err != nil {
		return fmt.Errorf("getting security group details: %w", apiErrFromV2(err))
	}
	if sg == nil || sg.Raw() == nil {
		fmt.Println("Security group not found or no data returned.")
		return nil
	}
	format := resolveOutputFormat()
	if format == OutputFormatJSON || format == OutputFormatYAML {
		PrintOutput(sg, nil, nil)
		return nil
	}
	return renderGet(securityGroupGetTmpl, securityGroupGetView{
		networkV2View: newNetworkV2View(sg),
		Stateful:      fmt.Sprintf("%t", sg.IsStateful()),
	})
}

// NetworkSecurityGroupUpdate updates the name and/or tags of a security group (GET, modify, PUT).
func NetworkSecurityGroupUpdate(ctx context.Context, client aruba.Client, args NetworkSecurityGroupUpdateArgs) error {
	ref := securityGroupRef(args.ProjectID, args.SGID)
	sg, err := client.FromNetworkV2().SecurityGroups().Get(ctx, ref)
	if err != nil {
		return fmt.Errorf("getting security group details: %w", apiErrFromV2(err))
	}
	if sg == nil || sg.Raw() == nil {
		return fmt.Errorf("security group not found")
	}
	if sg.State() == StateInCreation {
		return fmt.Errorf("cannot update security group while it is in 'InCreation' state. Please wait until the security group is fully created")
	}
	if args.Name != "" {
		sg.Named(args.Name)
	}
	if args.TagsChanged {
		sg.RetaggedAs(args.Tags...)
	}

	updated, err := client.FromNetworkV2().SecurityGroups().Update(ctx, sg)
	if err != nil {
		return fmt.Errorf("updating security group: %w", apiErrFromV2(err))
	}
	if updated == nil || updated.Raw() == nil {
		fmt.Println(msgUpdatedAsync("Security group", args.SGID))
		return nil
	}
	fmt.Printf("\n%s\n", msgUpdated("Security group", args.SGID))
	printNetworkV2Summary(updated)
	if args.Wait {
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.SecurityGroupV2, error) {
			return client.FromNetworkV2().SecurityGroups().Get(ctx, ref)
		}, "Security group", args.SGID)
	}
	return nil
}

// NetworkSecurityGroupDelete deletes a security group.
func NetworkSecurityGroupDelete(ctx context.Context, client aruba.Client, args NetworkSecurityGroupDeleteArgs) error {
	if err := client.FromNetworkV2().SecurityGroups().Delete(ctx, securityGroupRef(args.ProjectID, args.SGID)); err != nil {
		return fmt.Errorf("deleting security group: %w", apiErrFromV2(err))
	}
	fmt.Println(msgDeleted("Security group", args.SGID))
	return nil
}

// NetworkSecurityGroupList lists the security groups of a project.
func NetworkSecurityGroupList(ctx context.Context, client aruba.Client, args NetworkSecurityGroupListArgs) error {
	list, err := client.FromNetworkV2().SecurityGroups().List(ctx, projectRef(args.ProjectID), args.CallOpts...)
	if err != nil {
		return fmt.Errorf("listing security groups: %w", apiErrFromV2(err))
	}
	if list == nil || len(list.Items()) == 0 {
		fmt.Println("No security groups found")
		return nil
	}
	renderList(list, networkV2Columns(
		ListColumn[*aruba.SecurityGroupV2]{TableColumn: TableColumn{Header: "REGION", Width: 15}, Value: func(g *aruba.SecurityGroupV2) string { return string(g.Region()) }},
	), list.Items(), func(g *aruba.SecurityGroupV2) bool { return g.Raw() != nil })
	return nil
}

// =============================================================================
// Run wiring functions
// =============================================================================

// NetworkSecurityGroupCreateRun is the Cobra RunE handler for security group create.
func NetworkSecurityGroupCreateRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkSecurityGroupCreateArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSecurityGroupCreate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSecurityGroupGetRun is the Cobra RunE handler for security group get.
func NetworkSecurityGroupGetRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSecurityGroupGetArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSecurityGroupGet(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSecurityGroupUpdateRun is the Cobra RunE handler for security group update.
func NetworkSecurityGroupUpdateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSecurityGroupUpdateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSecurityGroupUpdate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSecurityGroupDeleteRun is the Cobra RunE handler for security group delete.
// confirmDelete and --dry-run live here; the operation function is I/O-pure.
func NetworkSecurityGroupDeleteRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkSecurityGroupDeleteArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	if !args.SkipConfirm {
		ok, err := confirmDelete("security group", args.SGID)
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
		if _, err := client.FromNetworkV2().SecurityGroups().Get(ctx, securityGroupRef(args.ProjectID, args.SGID)); err != nil {
			return fmt.Errorf("dry-run: security group not found or inaccessible: %w", apiErrFromV2(err))
		}
		fmt.Println(msgDryRun("security group", args.SGID))
		return nil
	}

	if err := NetworkSecurityGroupDelete(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkSecurityGroupListRun is the Cobra RunE handler for security group list.
func NetworkSecurityGroupListRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkSecurityGroupListArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkSecurityGroupList(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}
