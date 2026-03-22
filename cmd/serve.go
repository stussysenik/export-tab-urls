package cmd

import (
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/s3nik/export-tab-urls/internal/native"
)

var serveCmd = &cobra.Command{
	Use:    "serve",
	Short:  "Run as native messaging host (stdin/stdout)",
	Long:   "Start the native messaging host loop. This is invoked by the browser, not by users directly.",
	Hidden: true, // users shouldn't call this directly
	RunE:   runServe,
}

func init() {
	rootCmd.AddCommand(serveCmd)
}

func runServe(cmd *cobra.Command, args []string) error {
	for {
		msg, err := native.Read(os.Stdin)
		if err != nil {
			if err == io.EOF {
				return nil // browser closed the connection
			}
			return err
		}

		resp := native.Handle(msg)

		if err := native.Write(os.Stdout, resp); err != nil {
			return err
		}
	}
}
