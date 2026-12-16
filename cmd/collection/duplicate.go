package collection

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/prolific-oss/cli/client"
	"github.com/prolific-oss/cli/cmd/shared"
	"github.com/prolific-oss/cli/ui"
	"github.com/spf13/cobra"
)

// DuplicateOptions is the options for the duplicate collection command.
type DuplicateOptions struct {
	Name string
}

// NewDuplicateCommand creates a new `collection duplicate` command to copy an
// existing collection.
func NewDuplicateCommand(c client.API, w io.Writer) *cobra.Command {
	var opts DuplicateOptions

	cmd := &cobra.Command{
		Use:   "duplicate <collection-id>",
		Args:  cobra.ExactArgs(1),
		Short: "Duplicate a collection",
		Long: `Duplicate a collection

This command copies a Task Builder or Survey Builder collection into the same
workspace. The copy has the same type, task details, pages, questions and
content blocks as the original, each with a new ID. Responses, exports and
summaries are not copied, and the copy is not attached to any study.

The copy is named "<original name> (Copy)" unless you pass --name.

Custom HTML is copied as it is, so a video uploaded for the original is shared
with the copy. Custom HTML and live recording need to be enabled for your
workspace, the same as when you create a collection.

The ID of the new collection is printed, so you can use it in scripts.`,
		Example: `
Duplicate a collection:

$ prolific collection duplicate 67890abcdef

Duplicate a collection with your own name for the copy:

$ prolific collection duplicate 67890abcdef --name "Round two"
`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] == "" {
				return errors.New("please provide a collection ID")
			}

			copied, err := c.DuplicateCollection(args[0], strings.TrimSpace(opts.Name))
			if err != nil {
				if shared.IsFeatureNotEnabledError(err) {
					ui.RenderFeatureAccessMessage(FeatureNameAITBCollection, FeatureContactURLAITBCollection)
					return nil
				}
				if shared.IsCustomHTMLNotEnabledError(err) {
					return fmt.Errorf("error: %s", shared.ErrCustomHTMLNotEnabled)
				}
				return fmt.Errorf("error: %s", err.Error())
			}

			fmt.Fprintln(w, copied.ID)

			return nil
		},
	}

	cmd.Flags().StringVarP(&opts.Name, "name", "n", "", `Name for the copy (defaults to "<original name> (Copy)")`)

	return cmd
}
