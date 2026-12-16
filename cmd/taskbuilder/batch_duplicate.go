package taskbuilder

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/prolific-oss/cli/client"
	"github.com/spf13/cobra"
)

// BatchDuplicateOptions is the options for the batch duplicate command.
type BatchDuplicateOptions struct {
	BatchID          string
	Name             string
	UploadNewDataset bool
}

// NewBatchDuplicateCommand creates a new `batch duplicate` command to copy an
// existing Task Builder batch.
func NewBatchDuplicateCommand(c client.API, w io.Writer) *cobra.Command {
	var opts BatchDuplicateOptions

	cmd := &cobra.Command{
		Use:   "duplicate",
		Short: "Duplicate a batch",
		Long: `Duplicate a batch

This command copies a Task Builder batch into the same workspace, with its
instructions and content blocks. Tasks and responses are not copied.

By default the copy shares the original's dataset. Use --upload-new-dataset to
create the copy without a dataset, so you can upload a new one.

The copy is named "<original name> (Copy)" unless you pass --name.

The ID of the new batch is printed, so you can use it in scripts.`,
		Example: `
Duplicate a batch:
$ prolific taskbuilder batch duplicate -b <batch-id>

Duplicate a batch with your own name for the copy:
$ prolific taskbuilder batch duplicate -b <batch-id> --name "Round two"

Duplicate a batch without its dataset:
$ prolific taskbuilder batch duplicate -b <batch-id> --upload-new-dataset
`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.BatchID == "" {
				return errors.New(ErrBatchIDRequired)
			}

			batch, err := c.DuplicateAITaskBuilderBatch(opts.BatchID, strings.TrimSpace(opts.Name), opts.UploadNewDataset)
			if err != nil {
				return fmt.Errorf("error: %s", err.Error())
			}

			fmt.Fprintln(w, batch.ID)

			return nil
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&opts.BatchID, "batch-id", "b", "", "Batch ID (required) - The ID of the batch to duplicate.")
	flags.StringVarP(&opts.Name, "name", "n", "", `Name for the copy (defaults to "<original name> (Copy)")`)
	flags.BoolVar(&opts.UploadNewDataset, "upload-new-dataset", false, "Create the copy without a dataset, so a new one can be uploaded")

	_ = cmd.MarkFlagRequired("batch-id")

	return cmd
}
