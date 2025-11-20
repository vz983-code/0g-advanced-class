package cmd

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/0gfoundation/0g-storage-client/common/blockchain"
	"github.com/0gfoundation/0g-storage-client/indexer"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

type downloadArgument struct {
	file string
}

var (
	downloadArgs downloadArgument

	downloadCmd = &cobra.Command{
		Use:   "download",
		Short: "Download a file",
		Long:  `Download a file from the 0g storage network`,
		Run:   download,
	}
)

func bindDownloadFlags(cmd *cobra.Command, args *downloadArgument) {
	cmd.Flags().StringVar(&args.file, "file", "", "Specify the file to download to")
	cmd.MarkFlagRequired("file")
}

func init() {
	bindDownloadFlags(downloadCmd, &downloadArgs)

	rootCmd.AddCommand(downloadCmd)
}

// Entry for downloading.
func download(*cobra.Command, []string) {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Failed to load .env file, error: %v", err)
	}

	// Create Web3 client.
	w3client := blockchain.MustNewWeb3(os.Getenv("EVM_RPC"), os.Getenv("PRIVATE_KEY"))
	defer w3client.Close()

	// Create indexer client.
	indexerClient, err := indexer.NewClient(os.Getenv("INDEXER_RPC"))
	if err != nil {
		log.Fatalf("Failed to create indexer client, error: %v", err)
	}

	// Parse root hashes.
	roots := strings.Split(os.Getenv("ROOTS"), "-")

	// Download.
	log.Println("Started downloading file...")
	ctx := context.Background()
	if err := indexerClient.DownloadFragments(ctx, roots, downloadArgs.file, false); err != nil {
		log.Fatalf("Failed to download file, err: %v", err)
	}
	log.Println("Finished downloading file.")
}
