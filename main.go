package main

import (
	"encoding/xml"
	"flag" // Added for command-line argument parsing
	"fmt"
	"os"            // For file system operations and program exit
	"path/filepath" // Added for cross-platform path joining
	"strings"
	"time"
	// Using laurent22/go-trash for recycle bin functionality
)

func main() {
	// The main flag set is used for global flags or to parse the subcommand itself.
	// For this example, we'll just parse the subcommand directly from flag.Args().
	flag.Usage = printGlobalUsage // Set custom usage function for the main program
	flag.Parse()

	if len(flag.Args()) == 0 {
		fmt.Println("Please provide a command.")
		printGlobalUsage()
		os.Exit(1)
	}

	command := flag.Args()[0] // The first non-flag argument is our subcommand

	switch command {
	case "clarity": // Renamed from "edit" to "clarity" as per request
		handleClarityCommand(flag.Args()[1:]) // Pass remaining arguments to the subcommand handler
	case "delete-raw":
		handleDeleteRawCommand(flag.Args()[1:]) // Pass remaining arguments to the subcommand handler
	case "list":
		handleListCommand(flag.Args()[1:]) // Pass remaining arguments to the subcommand handler
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printGlobalUsage()
		os.Exit(1)
	}
}

// handleClarityCommand processes the 'clarity' subcommand.
func handleClarityCommand(args []string) {
	clarityFlagSet := flag.NewFlagSet("clarity", flag.ExitOnError)
	clarityFlagSet.Usage = func() {
		fmt.Fprintf(clarityFlagSet.Output(), "Usage of %s clarity:\n", os.Args[0])
		fmt.Fprintf(clarityFlagSet.Output(), "  %s clarity --clarity <value> --dir <path>\n", os.Args[0])
		clarityFlagSet.PrintDefaults()
	}

	clarityValuePtr := clarityFlagSet.Int("clarity", -999, "Set clarity value (integer between -4 and 4)")
	dirPtr := clarityFlagSet.String("dir", "", "Directory to apply clarity changes to (e.g., containing .FP2 files)")

	clarityFlagSet.Parse(args)

	// Validate required flags
	if *clarityValuePtr == -999 {
		fmt.Println("Error: The 'clarity' command requires the --clarity flag.")
		clarityFlagSet.Usage()
		os.Exit(1)
	}
	if *dirPtr == "" {
		fmt.Println("Error: The 'clarity' command requires the --dir flag.")
		clarityFlagSet.Usage()
		os.Exit(1)
	}

	// Validate clarity value range
	clarity := *clarityValuePtr
	if clarity < -4 || clarity > 4 {
		fmt.Printf("Error: Clarity value must be an integer between -4 and 4. Got %d\n", clarity)
		clarityFlagSet.Usage()
		os.Exit(1)
	}

	editClarity(*dirPtr, fmt.Sprintf("%d", clarity))
}

// handleDeleteRawCommand processes the 'delete-raw' subcommand.
func handleDeleteRawCommand(args []string) {
	deleteFlagSet := flag.NewFlagSet("delete-raw", flag.ExitOnError)
	deleteFlagSet.Usage = func() {
		fmt.Fprintf(deleteFlagSet.Output(), "Usage of %s delete-raw:\n", os.Args[0])
		fmt.Fprintf(deleteFlagSet.Output(), "  %s delete-raw --dir <path> [--delete]\n", os.Args[0])
		deleteFlagSet.PrintDefaults()
	}

	dirPtr := deleteFlagSet.String("dir", "", "Directory to scan for .RAF & .JPG files")
	performDeletePtr := deleteFlagSet.Bool("delete", false, "If true, the created DELETE_ME folder will be sent to the system recycle bin. Otherwise, it will be left in the directory.")

	deleteFlagSet.Parse(args)

	// Validate required flags
	if *dirPtr == "" {
		fmt.Println("Error: The 'delete-raw' command requires the --dir flag.")
		deleteFlagSet.Usage()
		os.Exit(1)
	}

	// Call the core logic function with the parsed directory and delete flag
	deleteRAWIfJPGDoesntExist(*dirPtr, *performDeletePtr)
}

// handleListCommand processes the 'list' subcommand.
func handleListCommand(args []string) {
	// Placeholder for the list command logic
	// This function would typically parse its own flags and then call a listing function.
	fmt.Println("List command not yet implemented.")

}

// printGlobalUsage prints the overall usage instructions for the program.
func printGlobalUsage() {
	fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s <command> [options]\n", os.Args[0])
	fmt.Println("\nCommands:") // Updated description for clarity command
	fmt.Println("  clarity Set clarity for an FP2 file(s) in a directory")
	fmt.Println("  list    List .FP2 files in a directory") // Kept "list" command as is
	fmt.Println("\nUse '%s <command> --help' for command-specific options.\n", os.Args[0])
}

type FP2 struct {
	XMLName       xml.Name `xml:"ConversionProfile"`
	PropertyGroup struct {
		Device                string    `xml:"device,attr"`
		Version               string    `xml:"version,attr"`
		Label                 string    `xml:"label,attr"`
		SerialNumber          string    `xml:"SerialNumber"`
		TetherRAWConditonCode string    `xml:"TetherRAWConditonCode"`
		Editable              string    `xml:"Editable"`
		SourceFileName        string    `xml:"SourceFileName"`
		Fileerror             string    `xml:"Fileerror"`
		RotationAngle         string    `xml:"RotationAngle"`
		StructVer             string    `xml:"StructVer"`
		IOPCode               string    `xml:"IOPCode"`
		ShootingCondition     string    `xml:"ShootingCondition"`
		FileType              string    `xml:"FileType"`
		ImageSize             string    `xml:"ImageSize"`
		ImageQuality          string    `xml:"ImageQuality"`
		ExposureBias          string    `xml:"ExposureBias"`
		DynamicRange          string    `xml:"DynamicRange"`
		WideDRange            string    `xml:"WideDRange"`
		FilmSimulation        string    `xml:"FilmSimulation"`
		BlackImageTone        string    `xml:"BlackImageTone"`
		MonochromaticColorRG  string    `xml:"MonochromaticColor_RG"`
		GrainEffect           string    `xml:"GrainEffect"`
		GrainEffectSize       string    `xml:"GrainEffectSize"`
		ChromeEffect          string    `xml:"ChromeEffect"`
		ColorChromeBlue       string    `xml:"ColorChromeBlue"`
		SmoothSkinEffect      string    `xml:"SmoothSkinEffect"`
		WBShootCond           string    `xml:"WBShootCond"`
		WhiteBalance          string    `xml:"WhiteBalance"`
		WBShiftR              string    `xml:"WBShiftR"`
		WBShiftB              string    `xml:"WBShiftB"`
		WBColorTemp           string    `xml:"WBColorTemp"`
		HighlightTone         string    `xml:"HighlightTone"`
		ShadowTone            string    `xml:"ShadowTone"`
		Color                 string    `xml:"Color"`
		Sharpness             string    `xml:"Sharpness"`
		NoisReduction         string    `xml:"NoisReduction"`
		Clarity               string    `xml:"Clarity"`
		LensModulationOpt     string    `xml:"LensModulationOpt"`
		ColorSpace            string    `xml:"ColorSpace"`
		HDR                   *struct{} `xml:"HDR"` // Changed to *struct{} for self-closing tag
		DigitalTeleConv       string    `xml:"DigitalTeleConv"`
		PortraitEnhancer      *struct{} `xml:"PortraitEnhancer"` // Changed to *struct{} for self-closing tag
	} `xml:"PropertyGroup"`
}

// editClarity updates the Clarity field within the PropertyGroup of an FP2 struct.
func editClarity(dir string, clarityValue string) {
	filePaths, err := getFPSFilePaths(dir)
	if err != nil {
		fmt.Printf("Error getting .FP2 file paths: %v\n", err)
		return
	}

	for _, filePath := range filePaths {
		fmt.Printf("Processing file for clarity update: %s\n", filePath)

		// 1. Read the file
		content, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Printf("Warning: Could not read file %s: %v\n", filePath, err)
			continue // Skip to the next file
		}

		var fp2 FP2
		// 2. Unmarshal the XML content into an FP2 struct.
		err = xml.Unmarshal(content, &fp2)
		if err != nil {
			// If it isn't the same XML structure then output a warning that the file is not compatible and continue
			fmt.Printf("Warning: File %s is not a compatible FP2 XML structure: %v\n", filePath, err)
			continue // Skip to the next file
		}

		// 3. Edit the read file to update the "Clarity" field
		originalClarity := fp2.PropertyGroup.Clarity
		fp2.PropertyGroup.Clarity = clarityValue

		// Marshal the modified struct back to XML, using indent for readability
		updatedContent, err := xml.MarshalIndent(fp2, "", "  ")
		if err != nil {
			fmt.Printf("Warning: Could not marshal updated XML for file %s: %v\n", filePath, err)
			continue // Skip to the next file
		}

		// Write the updated content back to the file
		err = os.WriteFile(filePath, updatedContent, 0644) // 0644 is standard file permissions
		if err != nil {
			fmt.Printf("Error: Could not write updated content to file %s: %v\n", filePath, err)
			continue // Skip to the next file
		}

		// Output that the file was changed.
		fmt.Printf("Updated clarity for file: %s from '%s' to '%s'\n", filePath, originalClarity, clarityValue)
	}
}

func getFPSFilePaths(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("error reading directory %s: %w", dir, err)
	}

	filePaths := []string{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue // Skip directories
		}
		if strings.HasSuffix(entry.Name(), ".FP2") {
			filePath := filepath.Join(dir, entry.Name())
			fmt.Printf("Found FPS2 file: %s\n", filePath)
			filePaths = append(filePaths, filePath)
		}
	}
	if len(filePaths) == 0 {
		return nil, fmt.Errorf("no valid .FP2 files found in directory %s", dir)
	}
	return filePaths, nil
}

func deleteRAWIfJPGDoesntExist(dir string, performDeletion bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Printf("Error reading directory %s: %v\n", dir, err)
		return
	}

	// Map to quickly check for JPG existence (case-insensitive base name)
	jpgFiles := make(map[string]bool)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(strings.ToLower(name), ".jpg") {
			baseName := strings.TrimSuffix(strings.ToLower(name), ".jpg")
			jpgFiles[baseName] = true
		}
	}

	var tombStones []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(strings.ToLower(name), ".raf") {
			rafBaseName := strings.TrimSuffix(strings.ToLower(name), ".raf")
			if _, exists := jpgFiles[rafBaseName]; !exists {
				tombStones = append(tombStones, filepath.Join(dir, name))
			}
		}
	}

	if len(tombStones) == 0 {
		fmt.Println("No .RAF files found without a corresponding .JPG file. No action taken.")
		return
	}

	// Create a folder and name it "<date-time>DELETE_ME"
	dateTime := time.Now().Format("20060102_150405")
	newFolderName := fmt.Sprintf("%s_DELETE_ME", dateTime)
	newFolderPath := filepath.Join(dir, newFolderName)

	if err := os.Mkdir(newFolderPath, 0755); err != nil {
		fmt.Printf("Error creating directory %s: %v\n", newFolderPath, err)
		return
	}
	fmt.Printf("Created staging directory: %s\n", newFolderPath)

	// Move all the files listed in tombStones into this folder.
	for _, filePath := range tombStones {
		destPath := filepath.Join(newFolderPath, filepath.Base(filePath))
		if err := os.Rename(filePath, destPath); err != nil {
			fmt.Printf("Error moving file %s to %s: %v\n", filePath, destPath, err)
		} else {
			fmt.Printf("Moved %s to %s\n", filePath, destPath)
		}
	}

	// Now, handle the final disposition of the staging folder based on performDeletion
	if performDeletion {
		fmt.Printf("The --delete flag was provided. Sending the staging directory '%s' to the system recycle bin...\n", newFolderPath)
		err := gotrash.Trash(newFolderPath) // Using gotrash.Trash for recycle bin functionality
		if err != nil {
			fmt.Printf("Error sending directory %s to recycle bin: %v\n", newFolderPath, err)
			fmt.Println("The directory and its contents remain at the specified path. Please delete manually if desired.")
		} else {
			fmt.Printf("Successfully sent directory '%s' to recycle bin.\n", newFolderPath)
		}
	} else {
		fmt.Printf("No --delete flag provided. The identified .RAF files have been moved to the staging directory: %s\n", newFolderPath)
		fmt.Println("Review the contents of this folder. You can manually delete it or run the command again with --delete to send it to the recycle bin.")
	}
}
