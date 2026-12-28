package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

func init() {
	// Network Interface
	networkCmd.AddCommand(networkinterfaceCmd)
	networkinterfaceCmd.AddCommand(networkinterfaceCreateCmd)
	networkinterfaceCmd.AddCommand(networkinterfaceGetCmd)
	networkinterfaceCmd.AddCommand(networkinterfaceUpdateCmd)
	networkinterfaceCmd.AddCommand(networkinterfaceDeleteCmd)
	networkinterfaceCmd.AddCommand(networkinterfaceListCmd)

	networkinterfaceCreateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	networkinterfaceCreateCmd.Flags().String("name", "", "Network Interface name (required)")
	networkinterfaceCreateCmd.Flags().String("region", "", "Region code (e.g., ITBG-Bergamo)")
	networkinterfaceCreateCmd.Flags().String("vpc-id", "", "ID of the VPC of the subnet (required)")
	networkinterfaceCreateCmd.Flags().String("subnet-id", "", "ID of the subnet (required, immutable)")
	networkinterfaceCreateCmd.Flags().String("private-ip", "", "Private IP (assigned by the server when omitted; immutable)")
	networkinterfaceCreateCmd.Flags().StringSlice("security-group-id", []string{}, "Security Group ID(s) (comma-separated)")
	networkinterfaceCreateCmd.Flags().Bool("port-security", true, "Port security (Security Groups and anti-spoofing); --port-security=false requires a dedicated permission")
	networkinterfaceCreateCmd.Flags().StringSlice("tags", []string{}, "Tags (comma-separated)")
	networkinterfaceCreateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	networkinterfaceCreateCmd.MarkFlagRequired("name")
	networkinterfaceCreateCmd.MarkFlagRequired("vpc-id")
	networkinterfaceCreateCmd.MarkFlagRequired("subnet-id")
	networkinterfaceGetCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	networkinterfaceUpdateCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	networkinterfaceUpdateCmd.Flags().StringSlice("tags", []string{}, "New tags (comma-separated, replaces the current tags)")
	networkinterfaceUpdateCmd.Flags().StringSlice("security-group-id", []string{}, "Security Group ID(s) (comma-separated, replaces the current list)")
	networkinterfaceUpdateCmd.Flags().Bool("clear-security-groups", false, "Remove all the Security Groups")
	networkinterfaceUpdateCmd.Flags().Bool("port-security", true, "Port security (Security Groups and anti-spoofing)")
	networkinterfaceUpdateCmd.Flags().Bool("wait", false, "Wait until the resource becomes Active (use --timeout to control the deadline)")
	networkinterfaceDeleteCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	networkinterfaceDeleteCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
	networkinterfaceDeleteCmd.Flags().Bool("dry-run", false, "Validate resource exists without deleting")
	networkinterfaceListCmd.Flags().String("project-id", "", "Project ID (uses context if not specified)")
	networkinterfaceListCmd.Flags().Int32("limit", 0, "Maximum number of results to return (0 = no limit)")
	networkinterfaceListCmd.Flags().Int32("offset", 0, "Number of results to skip")

	networkinterfaceGetCmd.ValidArgsFunction = completeNetworkInterfaceID
	networkinterfaceUpdateCmd.ValidArgsFunction = completeNetworkInterfaceID
	networkinterfaceDeleteCmd.ValidArgsFunction = completeNetworkInterfaceID
}

// networkInterfaceRef returns the Ref of a Network V2 Network Interface.
func networkInterfaceRef(projectID, interfaceID string) aruba.Ref {
	return aruba.URI(networkV2Path(projectID, "networkInterfaces", interfaceID))
}

func completeNetworkInterfaceID(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	projectID, err := GetProjectID(cmd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeNetworkV2IDs(cacheKey("networkinterface2", projectID), toComplete, func(ctx context.Context, c aruba.Client) ([]*aruba.NetworkInterfaceV2, error) {
		return listItems(c.FromNetworkV2().NetworkInterfaces().List(ctx, projectRef(projectID)))
	})
}

type networkInterfaceGetView struct {
	networkV2View
	Subnet, PrivateIP, PortSecurity, SecurityGroups string
}

var networkinterfaceCmd = &cobra.Command{
	Use:   "networkinterface",
	Short: "Manage Network Interfaces",
	Long:  `Perform CRUD operations on Network V2 Network Interfaces (virtual NICs) in Aruba Cloud.`,
}

var networkinterfaceCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new Network Interface",
	Long: `Create a Network V2 Network Interface (virtual NIC) in a subnet.

The subnet and the private IP are immutable; name, tags, Security Groups and
port security can be updated. Disabling port security (--port-security=false)
requires a dedicated permission.`,
	Example: `  acloud network networkinterface create --name web-nic --vpc-id <vpc-id> --subnet-id <subnet-id>
  acloud network networkinterface create --name web-nic --vpc-id <vpc-id> --subnet-id <subnet-id> \
    --private-ip 10.20.10.50 --security-group-id <sg-id-1>,<sg-id-2>`,
	Args: cobra.NoArgs,
	RunE: NetworkNetworkInterfaceCreateRun,
}

var networkinterfaceGetCmd = &cobra.Command{
	Use:   "get <network-interface-id>",
	Short: "Get Network Interface details",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkNetworkInterfaceGetRun,
}

var networkinterfaceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all Network Interfaces",
	Args:  cobra.NoArgs,
	RunE:  NetworkNetworkInterfaceListRun,
}

var networkinterfaceUpdateCmd = &cobra.Command{
	Use:   "update <network-interface-id>",
	Short: "Update a Network Interface",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkNetworkInterfaceUpdateRun,
}

var networkinterfaceDeleteCmd = &cobra.Command{
	Use:   "delete <network-interface-id>",
	Short: "Delete a Network Interface",
	Args:  cobra.ExactArgs(1),
	RunE:  NetworkNetworkInterfaceDeleteRun,
}

// =============================================================================
// Args structs
// =============================================================================

// NetworkNetworkInterfaceCreateArgs holds the typed arguments for creating a Network Interface.
type NetworkNetworkInterfaceCreateArgs struct {
	ProjectID           string
	Name                string
	Region              aruba.Region
	VPCID               string
	SubnetID            string
	PrivateIP           string
	SecurityGroupIDs    []string
	PortSecurity        bool
	PortSecurityChanged bool
	Tags                []string
	Wait                bool
}

// NetworkNetworkInterfaceGetArgs holds the typed arguments for getting a Network Interface.
type NetworkNetworkInterfaceGetArgs struct {
	ProjectID string
	ID        string
}

// NetworkNetworkInterfaceUpdateArgs holds the typed arguments for updating a Network Interface.
type NetworkNetworkInterfaceUpdateArgs struct {
	ProjectID             string
	ID                    string
	Tags                  []string
	TagsChanged           bool
	SecurityGroupIDs      []string
	SecurityGroupsChanged bool
	ClearSecurityGroups   bool
	PortSecurity          bool
	PortSecurityChanged   bool
	Wait                  bool
}

// NetworkNetworkInterfaceDeleteArgs holds the typed arguments for deleting a Network Interface.
type NetworkNetworkInterfaceDeleteArgs struct {
	ProjectID   string
	ID          string
	DryRun      bool
	SkipConfirm bool
}

// NetworkNetworkInterfaceListArgs holds the typed arguments for listing Network Interfaces.
type NetworkNetworkInterfaceListArgs struct {
	ProjectID string
	CallOpts  []aruba.CallOption
}

// =============================================================================
// Constructors
// =============================================================================

// NewNetworkNetworkInterfaceCreateArgsFromCobraCommand parses and validates args for create.
func NewNetworkNetworkInterfaceCreateArgsFromCobraCommand(cmd *cobra.Command) (*NetworkNetworkInterfaceCreateArgs, error) {
	args := &NetworkNetworkInterfaceCreateArgs{}
	if err := args.ParseFromCobraCommand(cmd); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkNetworkInterfaceGetArgsFromCobraCommand parses and validates args for get.
func NewNetworkNetworkInterfaceGetArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkNetworkInterfaceGetArgs, error) {
	args := &NetworkNetworkInterfaceGetArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkNetworkInterfaceUpdateArgsFromCobraCommand parses and validates args for update.
func NewNetworkNetworkInterfaceUpdateArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkNetworkInterfaceUpdateArgs, error) {
	args := &NetworkNetworkInterfaceUpdateArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkNetworkInterfaceDeleteArgsFromCobraCommand parses and validates args for delete.
func NewNetworkNetworkInterfaceDeleteArgsFromCobraCommand(cmd *cobra.Command, cobraArgs []string) (*NetworkNetworkInterfaceDeleteArgs, error) {
	args := &NetworkNetworkInterfaceDeleteArgs{}
	if err := args.ParseFromCobraCommand(cmd, cobraArgs); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrParsingFailed, err)
	}
	if err := args.Validate(); err != nil {
		return nil, fmt.Errorf("%w: [%w]", ErrValidationFailed, err)
	}
	return args, nil
}

// NewNetworkNetworkInterfaceListArgsFromCobraCommand parses and validates args for list.
func NewNetworkNetworkInterfaceListArgsFromCobraCommand(cmd *cobra.Command) (*NetworkNetworkInterfaceListArgs, error) {
	args := &NetworkNetworkInterfaceListArgs{}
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
func (a *NetworkNetworkInterfaceCreateArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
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
	if a.SubnetID, err = cmd.Flags().GetString("subnet-id"); err != nil {
		errs = append(errs, err)
	}
	if a.PrivateIP, err = cmd.Flags().GetString("private-ip"); err != nil {
		errs = append(errs, err)
	}
	if a.SecurityGroupIDs, err = cmd.Flags().GetStringSlice("security-group-id"); err != nil {
		errs = append(errs, err)
	}
	if a.PortSecurity, err = cmd.Flags().GetBool("port-security"); err != nil {
		errs = append(errs, err)
	}
	a.PortSecurityChanged = cmd.Flags().Changed("port-security")
	if a.Tags, err = cmd.Flags().GetStringSlice("tags"); err != nil {
		errs = append(errs, err)
	}
	if a.Wait, err = cmd.Flags().GetBool("wait"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the get args struct.
func (a *NetworkNetworkInterfaceGetArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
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
func (a *NetworkNetworkInterfaceUpdateArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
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
	if a.SecurityGroupIDs, err = cmd.Flags().GetStringSlice("security-group-id"); err != nil {
		errs = append(errs, err)
	}
	a.SecurityGroupsChanged = cmd.Flags().Changed("security-group-id")
	if a.ClearSecurityGroups, err = cmd.Flags().GetBool("clear-security-groups"); err != nil {
		errs = append(errs, err)
	}
	if a.PortSecurity, err = cmd.Flags().GetBool("port-security"); err != nil {
		errs = append(errs, err)
	}
	a.PortSecurityChanged = cmd.Flags().Changed("port-security")
	if a.Wait, err = cmd.Flags().GetBool("wait"); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ParseFromCobraCommand reads Cobra flags and positional args into the delete args struct.
func (a *NetworkNetworkInterfaceDeleteArgs) ParseFromCobraCommand(cmd *cobra.Command, cobraArgs []string) error {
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
func (a *NetworkNetworkInterfaceListArgs) ParseFromCobraCommand(cmd *cobra.Command) error {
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
func (a *NetworkNetworkInterfaceCreateArgs) Validate() error {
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
	if a.SubnetID == "" {
		errs = append(errs, errors.New("--subnet-id is required"))
	}
	return errors.Join(errs...)
}

// Validate checks the get args for correctness.
func (a *NetworkNetworkInterfaceGetArgs) Validate() error {
	if a.ID == "" {
		return errors.New("network interface ID is required")
	}
	return nil
}

// Validate checks the update args for correctness.
func (a *NetworkNetworkInterfaceUpdateArgs) Validate() error {
	var errs []error
	if a.ID == "" {
		errs = append(errs, errors.New("network interface ID is required"))
	}
	if !a.TagsChanged && !a.SecurityGroupsChanged && !a.ClearSecurityGroups && !a.PortSecurityChanged {
		errs = append(errs, errors.New("at least one of --tags, --security-group-id, --clear-security-groups or --port-security must be provided"))
	}
	if a.SecurityGroupsChanged && a.ClearSecurityGroups {
		errs = append(errs, errors.New("--security-group-id and --clear-security-groups are mutually exclusive"))
	}
	return errors.Join(errs...)
}

// Validate checks the delete args for correctness.
func (a *NetworkNetworkInterfaceDeleteArgs) Validate() error {
	if a.ID == "" {
		return errors.New("network interface ID is required")
	}
	return nil
}

// Validate checks the list args for correctness.
func (a *NetworkNetworkInterfaceListArgs) Validate() error {
	if a.ProjectID == "" {
		return errors.New("project ID is required")
	}
	return nil
}

// =============================================================================
// Operation functions
// =============================================================================

// securityGroupRefs converts Security Group IDs into Network V2 Refs.
func securityGroupRefs(projectID string, ids []string) []aruba.Ref {
	refs := make([]aruba.Ref, 0, len(ids))
	for _, id := range ids {
		refs = append(refs, securityGroupRef(projectID, id))
	}
	return refs
}

// NetworkNetworkInterfaceCreate creates a Network Interface using the provided args and client.
func NetworkNetworkInterfaceCreate(ctx context.Context, client aruba.Client, args NetworkNetworkInterfaceCreateArgs) error {
	nic := aruba.NewNetworkInterfaceV2().
		InProject(projectRef(args.ProjectID)).
		Named(args.Name).
		OnSubnet(subnetRef(args.ProjectID, args.VPCID, args.SubnetID)).
		RetaggedAs(args.Tags...)
	if args.Region != "" {
		nic.InRegion(args.Region)
	}
	if args.PrivateIP != "" {
		nic.WithPrivateIP(args.PrivateIP)
	}
	if len(args.SecurityGroupIDs) > 0 {
		nic.WithSecurityGroups(securityGroupRefs(args.ProjectID, args.SecurityGroupIDs)...)
	}
	if args.PortSecurityChanged {
		if args.PortSecurity {
			nic.WithPortSecurity()
		} else {
			nic.WithoutPortSecurity()
		}
	}

	created, err := client.FromNetworkV2().NetworkInterfaces().Create(ctx, nic)
	if err != nil {
		return fmt.Errorf("creating network interface: %w", apiErrFromV2(err))
	}
	if created == nil || created.Raw() == nil {
		fmt.Println(msgCreatedAsync("Network Interface", args.Name))
		return nil
	}
	fmt.Printf("\n%s\n", msgCreated("Network Interface", args.Name))
	printNetworkV2Summary(created)
	if ip := created.PrivateIP(); ip != "" {
		fmt.Printf("IP:      %s\n", ip)
	}
	if args.Wait && created.ID() != "" {
		ref := networkInterfaceRef(args.ProjectID, created.ID())
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.NetworkInterfaceV2, error) {
			return client.FromNetworkV2().NetworkInterfaces().Get(ctx, ref)
		}, "Network Interface", args.Name)
	}
	return nil
}

// NetworkNetworkInterfaceGet retrieves and displays a Network Interface's details.
func NetworkNetworkInterfaceGet(ctx context.Context, client aruba.Client, args NetworkNetworkInterfaceGetArgs) error {
	nic, err := client.FromNetworkV2().NetworkInterfaces().Get(ctx, networkInterfaceRef(args.ProjectID, args.ID))
	if err != nil {
		return fmt.Errorf("getting network interface details: %w", apiErrFromV2(err))
	}
	if nic == nil || nic.Raw() == nil {
		fmt.Println("Network Interface not found or no data returned.")
		return nil
	}
	format := resolveOutputFormat()
	if format == OutputFormatJSON || format == OutputFormatYAML {
		PrintOutput(nic, nil, nil)
		return nil
	}
	return renderGet(networkInterfaceGetTmpl, networkInterfaceGetView{
		networkV2View:  newNetworkV2View(nic),
		Subnet:         nic.SubnetURI(),
		PrivateIP:      nic.PrivateIP(),
		PortSecurity:   fmt.Sprintf("%t", nic.IsPortSecurityEnabled()),
		SecurityGroups: formatNetworkV2List(nic.SecurityGroupURIs()),
	})
}

// NetworkNetworkInterfaceUpdate updates the modifiable fields of a Network
// Interface (GET, modify, PUT of the full body).
func NetworkNetworkInterfaceUpdate(ctx context.Context, client aruba.Client, args NetworkNetworkInterfaceUpdateArgs) error {
	ref := networkInterfaceRef(args.ProjectID, args.ID)
	nic, err := client.FromNetworkV2().NetworkInterfaces().Get(ctx, ref)
	if err != nil {
		return fmt.Errorf("getting network interface details: %w", apiErrFromV2(err))
	}
	if nic == nil || nic.Raw() == nil {
		return fmt.Errorf("network interface not found")
	}
	if args.TagsChanged {
		nic.RetaggedAs(args.Tags...)
	}
	switch {
	case args.ClearSecurityGroups:
		nic.WithoutSecurityGroups()
	case args.SecurityGroupsChanged:
		nic.ReplaceSecurityGroups(securityGroupRefs(args.ProjectID, args.SecurityGroupIDs)...)
	}
	if args.PortSecurityChanged {
		if args.PortSecurity {
			nic.WithPortSecurity()
		} else {
			nic.WithoutPortSecurity()
		}
	}

	updated, err := client.FromNetworkV2().NetworkInterfaces().Update(ctx, nic)
	if err != nil {
		return fmt.Errorf("updating network interface: %w", apiErrFromV2(err))
	}
	if updated == nil || updated.Raw() == nil {
		fmt.Println(msgUpdatedAsync("Network Interface", args.ID))
		return nil
	}
	fmt.Printf("\n%s\n", msgUpdated("Network Interface", args.ID))
	printNetworkV2Summary(updated)
	if args.Wait {
		return waitNetworkV2(ctx, func(ctx context.Context) (*aruba.NetworkInterfaceV2, error) {
			return client.FromNetworkV2().NetworkInterfaces().Get(ctx, ref)
		}, "Network Interface", args.ID)
	}
	return nil
}

// NetworkNetworkInterfaceDelete deletes a Network Interface.
func NetworkNetworkInterfaceDelete(ctx context.Context, client aruba.Client, args NetworkNetworkInterfaceDeleteArgs) error {
	if err := client.FromNetworkV2().NetworkInterfaces().Delete(ctx, networkInterfaceRef(args.ProjectID, args.ID)); err != nil {
		return fmt.Errorf("deleting network interface: %w", apiErrFromV2(err))
	}
	fmt.Println(msgDeleted("Network Interface", args.ID))
	return nil
}

// NetworkNetworkInterfaceList lists the Network Interfaces of a project.
func NetworkNetworkInterfaceList(ctx context.Context, client aruba.Client, args NetworkNetworkInterfaceListArgs) error {
	list, err := client.FromNetworkV2().NetworkInterfaces().List(ctx, projectRef(args.ProjectID), args.CallOpts...)
	if err != nil {
		return fmt.Errorf("listing network interfaces: %w", apiErrFromV2(err))
	}
	if list == nil || len(list.Items()) == 0 {
		fmt.Println("No network interfaces found")
		return nil
	}
	renderList(list, networkV2Columns(
		ListColumn[*aruba.NetworkInterfaceV2]{TableColumn: TableColumn{Header: "PRIVATE IP", Width: 16}, Value: func(n *aruba.NetworkInterfaceV2) string { return n.PrivateIP() }},
		ListColumn[*aruba.NetworkInterfaceV2]{TableColumn: TableColumn{Header: "SUBNET", Width: 26}, Value: func(n *aruba.NetworkInterfaceV2) string {
			return extractIDFromURI(n.SubnetURI())
		}},
	), list.Items(), func(n *aruba.NetworkInterfaceV2) bool { return n.Raw() != nil })
	return nil
}

// =============================================================================
// Run wiring functions
// =============================================================================

// NetworkNetworkInterfaceCreateRun is the Cobra RunE handler for Network Interface create.
func NetworkNetworkInterfaceCreateRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkNetworkInterfaceCreateArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkNetworkInterfaceCreate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkNetworkInterfaceGetRun is the Cobra RunE handler for Network Interface get.
func NetworkNetworkInterfaceGetRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkNetworkInterfaceGetArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkNetworkInterfaceGet(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkNetworkInterfaceUpdateRun is the Cobra RunE handler for Network Interface update.
func NetworkNetworkInterfaceUpdateRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkNetworkInterfaceUpdateArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkNetworkInterfaceUpdate(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkNetworkInterfaceDeleteRun is the Cobra RunE handler for Network Interface delete.
// confirmDelete and --dry-run live here; the operation function is I/O-pure.
func NetworkNetworkInterfaceDeleteRun(cmd *cobra.Command, cobraArgs []string) error {
	args, err := NewNetworkNetworkInterfaceDeleteArgsFromCobraCommand(cmd, cobraArgs)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	if !args.SkipConfirm {
		ok, err := confirmDelete("network interface", args.ID)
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
		if _, err := client.FromNetworkV2().NetworkInterfaces().Get(ctx, networkInterfaceRef(args.ProjectID, args.ID)); err != nil {
			return fmt.Errorf("dry-run: network interface not found or inaccessible: %w", apiErrFromV2(err))
		}
		fmt.Println(msgDryRun("network interface", args.ID))
		return nil
	}

	if err := NetworkNetworkInterfaceDelete(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}

// NetworkNetworkInterfaceListRun is the Cobra RunE handler for Network Interface list.
func NetworkNetworkInterfaceListRun(cmd *cobra.Command, _ []string) error {
	args, err := NewNetworkNetworkInterfaceListArgsFromCobraCommand(cmd)
	if err != nil {
		return fmt.Errorf("checking args: %w", err)
	}

	client, err := GetArubaClient()
	if err != nil {
		return fmt.Errorf("initializing client: %w", err)
	}

	ctx, cancel := newCtx()
	defer cancel()

	if err := NetworkNetworkInterfaceList(ctx, client, *args); err != nil {
		return fmt.Errorf("running command: %w", err)
	}
	return nil
}
