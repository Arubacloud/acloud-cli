package cmd

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Arubacloud/sdk-go/pkg/aruba"
	"github.com/spf13/cobra"
)

var networkCmd = &cobra.Command{
	Use:   "network",
	Short: "Manage networks",
	Long: `Manage network resources in Aruba Cloud.

The vpc, subnet, router, internetgateway, networkinterface, securitygroup,
securityrule, elasticip and vpcpeering commands use Network V2
(api-version 2.0). Network V1 resources are managed with acloud 1.x.`,
}

func init() {
	rootCmd.AddCommand(networkCmd)
}

// =============================================================================
// Network V2 shared helpers
// =============================================================================

// networkV2Path builds the URI of a Network V2 resource from the project ID and
// the alternating collection/ID segments below Aruba.Network, e.g.
// networkV2Path("p1", "vpcs", "v1", "subnets", "s1").
func networkV2Path(projectID string, segments ...string) string {
	return "/projects/" + projectID + "/providers/Aruba.Network/" + strings.Join(segments, "/")
}

// networkV2Resource is the read surface shared by every Network V2 wrapper
// (*aruba.VPCV2, *aruba.SubnetV2, ...).
type networkV2Resource interface {
	ID() string
	URI() string
	Name() string
	Region() aruba.Region
	Tags() []string
	State() aruba.State
	CreatedAt() time.Time
	CreatedBy() string
}

// networkV2View holds the fields rendered by every Network V2 get template.
// Resource views embed it and add their own fields.
type networkV2View struct {
	ID, URI, Name, Region, CreatedAt, CreatedBy, Tags, Status string
}

func newNetworkV2View(w networkV2Resource) networkV2View {
	return networkV2View{
		ID:        w.ID(),
		URI:       w.URI(),
		Name:      w.Name(),
		Region:    string(w.Region()),
		CreatedAt: formatNetworkV2Time(w.CreatedAt()),
		CreatedBy: w.CreatedBy(),
		Tags:      formatNetworkV2List(w.Tags()),
		Status:    string(w.State()),
	}
}

func formatNetworkV2Time(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(DateLayout)
}

// formatNetworkV2List renders a string slice as "[a b]", "[]" when empty.
func formatNetworkV2List(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	return fmt.Sprintf("%v", values)
}

// printNetworkV2Summary prints the short block shown after create/update.
func printNetworkV2Summary(w networkV2Resource) {
	if id := w.ID(); id != "" {
		fmt.Printf("ID:      %s\n", id)
	}
	if name := w.Name(); name != "" {
		fmt.Printf("Name:    %s\n", name)
	}
	if tags := w.Tags(); len(tags) > 0 {
		fmt.Printf("Tags:    %v\n", tags)
	}
	if state := w.State(); state != "" {
		fmt.Printf("Status:  %s\n", state)
	}
}

// waitNetworkV2 polls get until the resource is Active (or fails / times out).
func waitNetworkV2[W networkV2Resource](ctx context.Context, get func(context.Context) (W, error), kind, name string) error {
	getter := func(ctx context.Context) (string, error) {
		w, err := get(ctx)
		if err != nil {
			return "", apiErrFromV2(err)
		}
		return string(w.State()), nil
	}
	return WaitUntilActive(ctx, getter, kind, name)
}

// networkV2Columns returns the NAME and ID columns, the resource-specific
// columns, then STATUS.
func networkV2Columns[T networkV2Resource](extra ...ListColumn[T]) []ListColumn[T] {
	cols := []ListColumn[T]{
		{TableColumn: TableColumn{Header: "NAME", Width: 30}, Value: func(w T) string { return w.Name() }},
		{TableColumn: TableColumn{Header: "ID", Width: 26}, Value: func(w T) string { return w.ID() }},
	}
	cols = append(cols, extra...)
	return append(cols, ListColumn[T]{
		TableColumn: TableColumn{Header: "STATUS", Width: 15},
		Value:       func(w T) string { return string(w.State()) },
	})
}

// validateNetworkV2Name checks the name length rule shared by the network commands.
func validateNetworkV2Name(name string) error {
	if len(name) < 3 {
		return errors.New("--name must be at least 3 characters")
	}
	if len(name) > 64 {
		return errors.New("--name must be at most 64 characters")
	}
	return nil
}

// validateNetworkV2Region checks an optional --region value. Network V2
// resources accept an empty location (the platform default is used).
func validateNetworkV2Region(region aruba.Region) error {
	if region != "" && !slices.Contains(validRegions, region) {
		return fmt.Errorf("--region %q: must be one of %v", region, validRegions)
	}
	return nil
}

// validateNetworkV2BillingPeriod checks --billing-period.
func validateNetworkV2BillingPeriod(period aruba.BillingPeriod) error {
	if !slices.Contains(validBillingPeriods, period) {
		return fmt.Errorf("--billing-period %q: must be one of %v", period, validBillingPeriods)
	}
	return nil
}

// completeNetworkV2IDs lists resources through list and returns "id\tname"
// completions, cached under key. Errors degrade silently to no completions.
func completeNetworkV2IDs[T networkV2Resource](key, toComplete string, list func(context.Context, aruba.Client) ([]T, error)) ([]string, cobra.ShellCompDirective) {
	if cached, _ := completionCacheGet(key); cached != nil {
		return filterCompletions(cached, toComplete), cobra.ShellCompDirectiveNoFileComp
	}
	client, err := GetArubaClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	items, err := list(context.Background(), client)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	var completions []string
	for _, w := range items {
		if id := w.ID(); id != "" {
			completions = append(completions, fmt.Sprintf("%s\t%s", id, w.Name()))
		}
	}
	completionCachePut(key, completions)
	return filterCompletions(completions, toComplete), cobra.ShellCompDirectiveNoFileComp
}

// listItems unwraps an SDK list, tolerating a nil list.
func listItems[T aruba.Wrapper](list *aruba.List[T], err error) ([]T, error) {
	if err != nil || list == nil {
		return nil, err
	}
	return list.Items(), nil
}
