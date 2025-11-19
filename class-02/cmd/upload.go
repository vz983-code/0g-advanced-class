package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

type uploadArgument struct {
	file string
}

var (
	uploadArgs uploadArgument

	uploadCmd = &cobra.Command{
		Use:   "upload",
		Short: "Upload a file",
		Long:  `Upload a file to the 0g storage network`,
		Run:   upload,
	}
)

func bindUploadFlags(cmd *cobra.Command, args *uploadArgument) {
	cmd.Flags().StringVar(&args.file, "file", "", "Specify the file to upload")
	cmd.MarkFlagRequired("file")
}

func init() {
	bindUploadFlags(uploadCmd, &uploadArgs)

	rootCmd.AddCommand(uploadCmd)
}

func upload(cmd *cobra.Command, args []string) {
	fmt.Printf("Uploading file: %s\n", uploadArgs.file)

	// TODOVZ - upload file.
}
