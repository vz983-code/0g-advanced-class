package cmd

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/0gfoundation/0g-storage-client/common/blockchain"
	"github.com/0gfoundation/0g-storage-client/core"
	"github.com/0gfoundation/0g-storage-client/indexer"
	"github.com/0gfoundation/0g-storage-client/transfer"
	"github.com/joho/godotenv"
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

// Entry for uploading.
func upload(*cobra.Command, []string) {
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

	// Parse dropped nodes.
	droppedNodes := strings.Split(os.Getenv("DROPPED_NODES"), ";")

	// Select nodes.
	ctx := context.Background()
	nodes, err := indexerClient.SelectNodes(ctx, 1, droppedNodes, "max", true)
	if err != nil {
		log.Fatalf("Failed to select nodes, error: %v", err)
	}

	// Create uploader.
	uploader, err := transfer.NewUploader(ctx, w3client, nodes)
	if err != nil {
		log.Fatalf("Failed to create uploader, error: %v", err)
	}

	// Open the file to be uploaded.
	fileToBeUploaded, err := core.Open(uploadArgs.file)
	if err != nil {
		log.Fatalf("Failed to open file, error: %v", err)
	}
	defer fileToBeUploaded.Close()

	// Parse fragment size.
	fragmentSize, err := strconv.ParseInt(os.Getenv("FRAGMENT_SIZE"), 10, 64)
	if err != nil {
		log.Fatalf("Failed to parse fragment size, error: %v", err)
	}

	// Prepare upload option.
	uploadOption := transfer.UploadOption{
		SkipTx:           true,
		FinalityRequired: transfer.FileFinalized,
		FullTrusted:      false,
		NRetries:         10,
		TaskSize:         10,
		Method:           "10",
	}

	// Upload.
	log.Println("Started uploading file...")
	_, roots, err := uploader.SplitableUpload(ctx, fileToBeUploaded, fragmentSize, uploadOption)
	if err != nil {
		log.Fatalf("Failed to upload file, error: %v", err)
	}
	log.Println("Finished uploading file.")
	log.Printf("Roots length: %d\n", len(roots))

	// Print roots for downloading.
	strs := make([]string, len(roots))
	for i, root := range roots {
		strs[i] = root.String()
	}
	log.Printf("Roots %v", strings.Join(strs, "-"))
}
