package template

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/prolific-oss/cli/docs/examples"
	"github.com/spf13/cobra"
)

// NewListCommand creates the `template list` subcommand.
func NewListCommand(w io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all available templates",
		Long:  `List all bundled study and collection templates with their ID, category, and format.`,
		Example: `
List all templates
$ prolific template list`,
		RunE: func(cmd *cobra.Command, args []string) error {
			templates := examples.Templates()

			tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "ID\tCategory\tFormat")

			for _, t := range templates {
				fmt.Fprintf(tw, "%s\t%s\t%s\n", t.ID, t.Category, t.Format)
			}

			return tw.Flush()
		},
	}

	return cmd
}
